package publish

import (
	"strings"
	"testing"
)

func TestFormatMessage(t *testing.T) {
	got := FormatMessage("My Server", "Описание", "123", "eighteen,anime,games")
	want := "Дискорд Сервер \"My Server\"\n" +
		"Описание\n\n" +
		"https://server-discord.com/123\n\n" +
		"#anime #аниме #games #игры #discord #дискорд #дискордсервера #серверадискорд"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestFormatMessageEmptyTags(t *testing.T) {
	got := FormatMessage("N", "", "1", "")
	want := "Дискорд Сервер \"N\"\n\n\nhttps://server-discord.com/1\n\n" + fixedHashtags
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestFormatMessageUnknownTag(t *testing.T) {
	got := FormatMessage("N", "d", "1", "custom")
	if want := "#custom " + fixedHashtags; !strings.Contains(got, want) {
		t.Fatalf("got %q, want substring %q", got, want)
	}
}

func TestClipMessageKeepsLink(t *testing.T) {
	desc := strings.Repeat("я", 5000)
	got := ClipMessage("Name", desc, "42", "music", 200)
	if !strings.Contains(got, "https://server-discord.com/42") {
		t.Fatalf("link dropped: %q", got)
	}
	if !strings.Contains(got, fixedHashtags) {
		t.Fatalf("tags dropped: %q", got)
	}
	if runeCount(got) > 200 {
		t.Fatalf("len %d", runeCount(got))
	}
	if !strings.Contains(got, "…") {
		t.Fatal("expected ellipsis")
	}
}

func TestClipRunes(t *testing.T) {
	if got := clipRunes("абвгд", 3); got != "аб…" {
		t.Fatalf("got %q", got)
	}
	if got := clipRunes("аб", 10); got != "аб" {
		t.Fatalf("short: got %q", got)
	}
}
