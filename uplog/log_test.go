package uplog

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenInsertAll(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "uplog.sqlite")
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	d := int64(250)
	ctx := context.Background()
	if err := l.Insert(ctx, Event{
		GuildID: "1", GuildName: "Test", UserID: "u", Username: "bob",
		ChannelID: "c", UpAtMs: time.Now().UnixMilli(), PrevUpAtMs: 1, DelayMs: &d,
		Boost: 2, HadCaptcha: false, Delta: 3,
	}); err != nil {
		t.Fatal(err)
	}
	all, err := l.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("len=%d", len(all))
	}
	if all[0].GuildID != "1" || all[0].DelayMs == nil || *all[0].DelayMs != 250 || all[0].Boost != 2 {
		t.Fatalf("row=%+v", all[0])
	}
	by, err := l.ByGuild(ctx, "1")
	if err != nil || len(by) != 1 {
		t.Fatalf("ByGuild: %v n=%d", err, len(by))
	}
}

func TestNilLogInsert(t *testing.T) {
	var l *Log
	if err := l.Insert(context.Background(), Event{GuildID: "x"}); err != nil {
		t.Fatal(err)
	}
}
