package publish

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSentRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")

	sent := map[string]struct{}{
		"200": {},
		"100": {},
	}
	if err := SaveSent(path, sent); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSent(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len %d", len(got))
	}
	if _, ok := got["100"]; !ok {
		t.Fatal("missing 100")
	}
	if _, ok := got["200"]; !ok {
		t.Fatal("missing 200")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "[\n  \"100\",\n  \"200\"\n]\n"
	if string(raw) != want {
		t.Fatalf("file %q", raw)
	}
}

func TestLoadSentMissing(t *testing.T) {
	got, err := LoadSent(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("len %d", len(got))
	}
}

func TestLoadSentPublishBotFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	body := "[\n  \"1000119077815201883\",\n  \"1000296957434155078\"\n]\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSent(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["1000119077815201883"]; !ok {
		t.Fatalf("ids: %#v", got)
	}
}
