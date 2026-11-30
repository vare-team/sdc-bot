package domain

import (
	"strings"
	"testing"
	"time"
)

func TestPublishEligibility(t *testing.T) {
	if PublishEligible(100) || !PublishEligible(101) {
		t.Fatal("threshold is members > 100")
	}
	if PublishOnGrowth(150, 150, true) {
		t.Fatal("already above threshold")
	}
	if !PublishOnGrowth(150, 40, true) {
		t.Fatal("crossed threshold")
	}
	if PublishOnGrowth(40, 10, true) {
		t.Fatal("still small")
	}
	if !PublishOnGrowth(150, 0, false) {
		t.Fatal("first sight of a large guild")
	}
}

func TestDiscordTime(t *testing.T) {
	sec := time.Unix(1543392060, 0)
	if got := DiscordTime(sec); got != "<t:1543392060:T>" {
		t.Fatalf("whole second: got %q", got)
	}

	withMs := time.Unix(1543392060, 750*int64(time.Millisecond))
	if got := DiscordTime(withMs); got != "<t:1543392060:T>.750" {
		t.Fatalf("with ms: got %q", got)
	}
}

func TestFormatUpCooldown(t *testing.T) {
	ends := time.Unix(1543392060, 750*int64(time.Millisecond))

	got := FormatUpCooldown(ends, ends.Add(-2*time.Second))
	want := "Up <t:1543392060:R>: <t:1543392060:T>.750"
	if got != want {
		t.Fatalf("leftover >= 1s: got %q want %q", got, want)
	}
	if !strings.Contains(got, ":R>") {
		t.Fatalf("leftover >= 1s should keep :R: %q", got)
	}

	got = FormatUpCooldown(ends, ends.Add(-750*time.Millisecond))
	want = "Up ещё 750мс: <t:1543392060:T>.750"
	if got != want {
		t.Fatalf("leftover 750ms: got %q want %q", got, want)
	}
	if strings.Contains(got, ":R>") {
		t.Fatalf("last second must not use :R: %q", got)
	}
}
