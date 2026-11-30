package uplog

import (
	"math"
	"sort"
	"time"
)

type Strength string

const (
	StrengthWeak    Strength = "weak"
	StrengthWatch   Strength = "watch"
	StrengthInspect Strength = "inspect"
)

type Identity struct {
	ID    string
	Name  string
	Count int
	First time.Time
	Last  time.Time
}

type Pair struct {
	UserID    string
	Username  string
	ChannelID string
	Count     int
	First     time.Time
	Last      time.Time
}

type Growth struct {
	At           time.Time
	Kind         string
	ID           string
	Name         string
	PoolUsers    int
	PoolChannels int
}

type Phase struct {
	Start     time.Time
	End       time.Time
	Duration  time.Duration
	Bumps     int
	Users     []Identity
	Channels  []Identity
}

type DelayStats struct {
	N        int
	Min      int64
	Max      int64
	Avg      float64
	P50      int64
	P95      int64
	StdDev   float64
	Under1s  int
	Under2s  int
	Under10s int
}

type GuildPattern struct {
	GuildID         string
	GuildName       string
	Bumps           int
	First           time.Time
	Last            time.Time
	FreezeStart     time.Time
	FreezeDuration  time.Duration
	FreezeBumps     int
	TightStart      time.Time
	TightDuration   time.Duration
	TightBumps      int
	TightDelay      DelayStats
	Strength        Strength
	Users           []Identity
	Channels        []Identity
	Pairs           []Pair
	Growth          []Growth
	Phases          []Phase
	Delay           DelayStats
	FreezeDelay     DelayStats
	CycleUsers      []string
	CyclePairs      []string
	Timeline        []Event
}

func Analyze(events []Event) []GuildPattern {
	byGuild := make(map[string][]Event)
	for _, e := range events {
		byGuild[e.GuildID] = append(byGuild[e.GuildID], e)
	}
	out := make([]GuildPattern, 0, len(byGuild))
	for _, evs := range byGuild {
		out = append(out, AnalyzeGuild(evs))
	}
	sort.Slice(out, func(i, j int) bool {
		if ri, rj := strengthRank(out[i].Strength), strengthRank(out[j].Strength); ri != rj {
			return ri > rj
		}
		if out[i].TightDuration != out[j].TightDuration {
			return out[i].TightDuration > out[j].TightDuration
		}
		if out[i].TightBumps != out[j].TightBumps {
			return out[i].TightBumps > out[j].TightBumps
		}
		return out[i].GuildName < out[j].GuildName
	})
	return out
}

func AnalyzeGuild(events []Event) GuildPattern {
	sorted := append([]Event(nil), events...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].UpAtMs == sorted[j].UpAtMs {
			return sorted[i].ID < sorted[j].ID
		}
		return sorted[i].UpAtMs < sorted[j].UpAtMs
	})

	p := GuildPattern{Bumps: len(sorted)}
	if len(sorted) == 0 {
		p.Strength = StrengthWeak
		return p
	}

	p.GuildID = sorted[0].GuildID
	p.GuildName = sorted[len(sorted)-1].GuildName
	p.First = sorted[0].UpAt()
	p.Last = sorted[len(sorted)-1].UpAt()
	p.Delay = delayStats(sorted)

	seenUsers := map[string]struct{}{}
	seenChans := map[string]struct{}{}
	var growth []Growth
	growthIdx := make([]int, 0, 8)

	for i, e := range sorted {
		grew := false
		if _, ok := seenUsers[e.UserID]; !ok {
			seenUsers[e.UserID] = struct{}{}
			growth = append(growth, Growth{
				At: e.UpAt(), Kind: "user", ID: e.UserID, Name: e.Username,
				PoolUsers: len(seenUsers), PoolChannels: len(seenChans),
			})
			grew = true
		}
		if _, ok := seenChans[e.ChannelID]; !ok {
			seenChans[e.ChannelID] = struct{}{}
			growth = append(growth, Growth{
				At: e.UpAt(), Kind: "channel", ID: e.ChannelID, Name: e.ChannelID,
				PoolUsers: len(seenUsers), PoolChannels: len(seenChans),
			})
			grew = true
		}
		if grew {
			growthIdx = append(growthIdx, i)
		}
	}
	p.Growth = growth
	p.Phases = buildPhases(sorted, growthIdx)
	p.Users = identities(sorted, func(e Event) (string, string) { return e.UserID, e.Username })
	p.Channels = identities(sorted, func(e Event) (string, string) { return e.ChannelID, e.ChannelID })
	p.Pairs = pairs(sorted)

	freezeStartIdx := 0
	if len(growthIdx) > 0 {
		freezeStartIdx = growthIdx[len(growthIdx)-1]
	}
	freeze := sorted[freezeStartIdx:]
	p.FreezeStart = sorted[freezeStartIdx].UpAt()
	p.FreezeDuration = p.Last.Sub(p.FreezeStart)
	p.FreezeBumps = len(freeze)
	p.FreezeDelay = delayStats(freeze)

	tight := longestTight(sorted)
	p.TightDelay = delayStats(tight)
	p.TightBumps = p.TightDelay.N
	if len(tight) > 0 {
		p.TightStart = tight[0].UpAt()
		p.TightDuration = tight[len(tight)-1].UpAt().Sub(p.TightStart)
	}
	p.Strength = classify(p.TightDuration, p.TightBumps)

	userSeq := make([]string, len(freeze))
	pairSeq := make([]string, len(freeze))
	for i, e := range freeze {
		userSeq[i] = e.UserID
		pairSeq[i] = e.UserID + " · " + e.ChannelID
	}
	p.CycleUsers = findCycle(userSeq)
	p.CyclePairs = findCycle(pairSeq)

	const timelineCap = 120
	if len(sorted) > timelineCap {
		p.Timeline = sorted[len(sorted)-timelineCap:]
	} else {
		p.Timeline = sorted
	}
	return p
}

const tightDelayMs int64 = 1000

func isTight(ms int64) bool {
	if ms < 0 {
		ms = -ms
	}
	return ms < tightDelayMs
}

func strengthRank(s Strength) int {
	switch s {
	case StrengthInspect:
		return 2
	case StrengthWatch:
		return 1
	default:
		return 0
	}
}

func classify(d time.Duration, n int) Strength {
	if n < 8 || d < 3*24*time.Hour {
		return StrengthWeak
	}
	if d >= 14*24*time.Hour {
		return StrengthInspect
	}
	return StrengthWatch
}

func longestTight(events []Event) []Event {
	var best, cur []Event
	flush := func() {
		if delayCount(cur) > delayCount(best) {
			best = cur
		} else if delayCount(cur) == delayCount(best) && len(cur) > 0 && len(best) > 0 {
			if cur[len(cur)-1].UpAt().Sub(cur[0].UpAt()) > best[len(best)-1].UpAt().Sub(best[0].UpAt()) {
				best = cur
			}
		}
		cur = nil
	}
	for _, e := range events {
		if e.DelayMs == nil {
			if len(cur) > 0 {
				cur = append(cur, e)
			}
			continue
		}
		if isTight(*e.DelayMs) {
			cur = append(cur, e)
			continue
		}
		flush()
	}
	flush()
	return best
}

func delayCount(events []Event) int {
	n := 0
	for _, e := range events {
		if e.DelayMs != nil {
			n++
		}
	}
	return n
}

func buildPhases(events []Event, growthIdx []int) []Phase {
	if len(events) == 0 {
		return nil
	}
	starts := uniqueSorted(growthIdx)
	if len(starts) == 0 || starts[0] != 0 {
		starts = append([]int{0}, starts...)
	}
	out := make([]Phase, 0, len(starts))
	for i, s := range starts {
		end := len(events)
		if i+1 < len(starts) {
			end = starts[i+1]
		}
		chunk := events[s:end]
		if len(chunk) == 0 {
			continue
		}
		last := chunk[len(chunk)-1]
		ph := Phase{
			Start:    chunk[0].UpAt(),
			End:      last.UpAt(),
			Duration: last.UpAt().Sub(chunk[0].UpAt()),
			Bumps:    len(chunk),
			Users:    identities(chunk, func(e Event) (string, string) { return e.UserID, e.Username }),
			Channels: identities(chunk, func(e Event) (string, string) { return e.ChannelID, e.ChannelID }),
		}
		out = append(out, ph)
	}
	return out
}

func uniqueSorted(in []int) []int {
	if len(in) == 0 {
		return nil
	}
	seen := map[int]struct{}{}
	out := make([]int, 0, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

func identities(events []Event, key func(Event) (id, name string)) []Identity {
	type acc struct {
		id, name       string
		count          int
		first, last    int64
	}
	order := make([]string, 0)
	m := map[string]*acc{}
	for _, e := range events {
		id, name := key(e)
		a, ok := m[id]
		if !ok {
			a = &acc{id: id, name: name, first: e.UpAtMs, last: e.UpAtMs}
			m[id] = a
			order = append(order, id)
		}
		a.count++
		a.last = e.UpAtMs
		if name != "" {
			a.name = name
		}
	}
	out := make([]Identity, 0, len(order))
	for _, id := range order {
		a := m[id]
		out = append(out, Identity{
			ID: a.id, Name: a.name, Count: a.count,
			First: time.UnixMilli(a.first), Last: time.UnixMilli(a.last),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

func pairs(events []Event) []Pair {
	type acc struct {
		userID, username, channelID string
		count                       int
		first, last                 int64
	}
	order := make([]string, 0)
	m := map[string]*acc{}
	for _, e := range events {
		k := e.UserID + "\x1f" + e.ChannelID
		a, ok := m[k]
		if !ok {
			a = &acc{userID: e.UserID, username: e.Username, channelID: e.ChannelID, first: e.UpAtMs, last: e.UpAtMs}
			m[k] = a
			order = append(order, k)
		}
		a.count++
		a.last = e.UpAtMs
		if e.Username != "" {
			a.username = e.Username
		}
	}
	out := make([]Pair, 0, len(order))
	for _, k := range order {
		a := m[k]
		out = append(out, Pair{
			UserID: a.userID, Username: a.username, ChannelID: a.channelID, Count: a.count,
			First: time.UnixMilli(a.first), Last: time.UnixMilli(a.last),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

func delayStats(events []Event) DelayStats {
	vals := make([]int64, 0, len(events))
	for _, e := range events {
		if e.DelayMs == nil {
			continue
		}
		vals = append(vals, *e.DelayMs)
	}
	s := DelayStats{N: len(vals)}
	if len(vals) == 0 {
		return s
	}
	sorted := append([]int64(nil), vals...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	s.Min, s.Max = sorted[0], sorted[len(sorted)-1]
	var sum float64
	for _, v := range vals {
		sum += float64(v)
		if isTight(v) {
			s.Under1s++
		}
		av := v
		if av < 0 {
			av = -av
		}
		if av < 2000 {
			s.Under2s++
		}
		if av < 10000 {
			s.Under10s++
		}
	}
	s.Avg = sum / float64(len(vals))
	s.P50 = percentile(sorted, 50)
	s.P95 = percentile(sorted, 95)
	var sq float64
	for _, v := range vals {
		d := float64(v) - s.Avg
		sq += d * d
	}
	s.StdDev = math.Sqrt(sq / float64(len(vals)))
	return s
}

func percentile(sorted []int64, p int) int64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	idx := int(math.Ceil(float64(p)/100*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// findCycle returns the shortest repeating period (at least 2 distinct labels,
// at least two full cycles). Random rotation inside a closed pool yields nil.
func findCycle(labels []string) []string {
	n := len(labels)
	if n < 6 {
		return nil
	}
	for p := 2; p <= n/2; p++ {
		if n < p*2 {
			continue
		}
		ok := true
		for i := p; i < n; i++ {
			if labels[i] != labels[i-p] {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		uniq := map[string]struct{}{}
		for _, x := range labels[:p] {
			uniq[x] = struct{}{}
		}
		if len(uniq) < 2 {
			continue
		}
		return labels[:p]
	}
	return nil
}
