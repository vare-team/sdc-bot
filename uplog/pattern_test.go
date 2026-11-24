package uplog

import (
	"testing"
	"time"
)

func ev(guild, user, channel string, t time.Time, delay *int64) Event {
	return Event{
		GuildID:   guild,
		GuildName: "G",
		UserID:    user,
		Username:  user,
		ChannelID: channel,
		UpAtMs:    t.UnixMilli(),
		DelayMs:   delay,
	}
}

func TestDelayMs(t *testing.T) {
	prev := time.Unix(1000, 0)
	cd := 4 * time.Hour
	bump := prev.Add(cd + 150*time.Millisecond)
	got := DelayMs(bump, prev, cd)
	if got == nil || *got != 150 {
		t.Fatalf("DelayMs=%v want 150", got)
	}
	if DelayMs(bump, time.Time{}, cd) != nil {
		t.Fatal("expected nil delay without prev")
	}
	season := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	sentinel := time.Date(2018, 9, 1, 7, 0, 0, 0, time.UTC)
	after := season.Add(16 * time.Minute)
	if DelayMsSince(after, sentinel, cd, season) != nil {
		t.Fatal("expected nil delay across season reset")
	}
	prev = season.Add(20 * time.Minute)
	next := prev.Add(cd + 80*time.Millisecond)
	got = DelayMsSince(next, prev, cd, season)
	if got == nil || *got != 80 {
		t.Fatalf("same-season DelayMsSince=%v want 80", got)
	}
}

func TestAnalyzeClosedPoolFreeze(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	step := 4 * time.Hour
	users := []string{"u1", "u2", "u3"}
	chans := []string{"c1", "c2"}
	var events []Event
	// 3 new identities in the first few bumps, then 14 days of rotation.
	n := 6*14 + 6 // ~14.5 days of 4h bumps plus warmup
	for i := 0; i < n; i++ {
		u := users[i%len(users)]
		c := chans[i%len(chans)]
		d := int64(80 + i%40)
		events = append(events, ev("g1", u, c, start.Add(time.Duration(i)*step), &d))
	}
	p := AnalyzeGuild(events)
	if p.Strength != StrengthInspect {
		t.Fatalf("strength=%s want inspect (tight=%s n=%d)", p.Strength, p.TightDuration, p.TightBumps)
	}
	if p.TightDuration < 13*24*time.Hour {
		t.Fatalf("tight %s too short", p.TightDuration)
	}
	if p.FreezeDuration < 13*24*time.Hour {
		t.Fatalf("freeze %s too short", p.FreezeDuration)
	}
	if len(p.Users) != 3 || len(p.Channels) != 2 {
		t.Fatalf("pool users=%d channels=%d", len(p.Users), len(p.Channels))
	}
}

func TestAnalyzeShortWindowIsWeak(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var events []Event
	d := int64(50)
	for i := 0; i < 10; i++ {
		events = append(events, ev("g1", "u1", "c1", start.Add(time.Duration(i)*4*time.Hour), &d))
	}
	p := AnalyzeGuild(events)
	if p.Strength != StrengthWeak {
		t.Fatalf("strength=%s want weak (freeze=%s)", p.Strength, p.FreezeDuration)
	}
}

func TestAnalyzeNewActorResetsFreeze(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var events []Event
	d := int64(100)
	for i := 0; i < 40; i++ {
		events = append(events, ev("g1", "u1", "c1", start.Add(time.Duration(i)*4*time.Hour), &d))
	}
	events = append(events, ev("g1", "u2", "c1", start.Add(40*4*time.Hour), &d))
	p := AnalyzeGuild(events)
	if p.FreezeBumps != 1 {
		t.Fatalf("freeze bumps=%d want 1 after new user", p.FreezeBumps)
	}
	if p.Strength != StrengthWatch {
		t.Fatalf("strength=%s want watch (tight delay ~6.5d, pool freeze is extra)", p.Strength)
	}
	if len(p.Growth) < 3 {
		t.Fatalf("growth events=%d", len(p.Growth))
	}
}

func TestLateDelaysStayWeak(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d := int64(3 * 60 * 1000) // +3 minutes — human, not a race
	var events []Event
	for i := 0; i < 90; i++ {
		events = append(events, ev("g1", "u1", "c1", start.Add(time.Duration(i)*4*time.Hour), &d))
	}
	p := AnalyzeGuild(events)
	if p.Strength != StrengthWeak {
		t.Fatalf("strength=%s want weak (closed pool but delay >> 1s)", p.Strength)
	}
	if p.TightBumps != 0 {
		t.Fatalf("tight bumps=%d want 0", p.TightBumps)
	}
}

func TestAnalyzeSortsByTightDelay(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tight := int64(10)
	late := int64(5 * 60 * 1000)
	var longTight []Event
	for i := 0; i < 90; i++ {
		longTight = append(longTight, ev("tight", "u1", "c1", start.Add(time.Duration(i)*4*time.Hour), &tight))
	}
	var longLate []Event
	for i := 0; i < 90; i++ {
		longLate = append(longLate, ev("late", "u9", "c9", start.Add(time.Duration(i)*4*time.Hour), &late))
	}
	out := Analyze(append(longLate, longTight...))
	if len(out) != 2 || out[0].GuildID != "tight" {
		t.Fatalf("order=%v want tight first", []string{out[0].GuildID, out[1].GuildID})
	}
}

func TestFindCycleABAB(t *testing.T) {
	labels := []string{"a", "b", "a", "b", "a", "b", "a", "b"}
	got := findCycle(labels)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("cycle=%v want [a b]", got)
	}
}

func TestFindCycleRandomNoMatch(t *testing.T) {
	labels := []string{"a", "c", "b", "a", "b", "c", "b", "a"}
	if got := findCycle(labels); got != nil {
		t.Fatalf("cycle=%v want nil", got)
	}
}

func TestAnalyzeSortsByFreeze(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d := int64(10)
	var long []Event
	for i := 0; i < 90; i++ {
		long = append(long, ev("long", "u1", "c1", start.Add(time.Duration(i)*4*time.Hour), &d))
	}
	var short []Event
	for i := 0; i < 5; i++ {
		short = append(short, ev("short", "u9", "c9", start.Add(time.Duration(i)*4*time.Hour), &d))
	}
	out := Analyze(append(short, long...))
	if len(out) != 2 || out[0].GuildID != "long" {
		t.Fatalf("order=%v", []string{out[0].GuildID, out[1].GuildID})
	}
}
