package events

import (
	"testing"
	"time"
)

func TestJoinedRecently(t *testing.T) {
	now := time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)
	if joinedRecently(time.Time{}, now) {
		t.Fatal("zero joined_at is the startup payload, not a new guild")
	}
	if joinedRecently(now.Add(-48*time.Hour), now) {
		t.Fatal("guild the bot already belonged to")
	}
	if !joinedRecently(now.Add(-30*time.Second), now) {
		t.Fatal("bot just joined")
	}
	if !joinedRecently(now.Add(20*time.Second), now) {
		t.Fatal("small clock skew still counts as a new join")
	}
	if joinedRecently(now.Add(2*time.Minute), now) {
		t.Fatal("joined_at far in the future")
	}
}
