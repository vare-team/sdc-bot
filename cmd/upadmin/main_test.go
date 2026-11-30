package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sdc/uplog"
)

func TestAdminPages(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "uplog.sqlite")
	ul, err := uplog.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ul.Close() })

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d := int64(90)
	ctx := context.Background()
	users := []string{"u1", "u2"}
	for i := 0; i < 20; i++ {
		if err := ul.Insert(ctx, uplog.Event{
			GuildID: "99", GuildName: "Alpha", UserID: users[i%2], Username: users[i%2],
			ChannelID: "c1", UpAtMs: start.Add(time.Duration(i)*4*time.Hour).UnixMilli(),
			DelayMs: &d, Boost: 1, Delta: 2,
		}); err != nil {
			t.Fatal(err)
		}
	}

	indexT, guildT, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	s := &server{log: ul, index: indexT, guild: guildT, path: path}

	w := httptest.NewRecorder()
	s.indexPage(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("index %d %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, "Alpha") {
		t.Fatalf("index missing guild: %s", body)
	}

	w = httptest.NewRecorder()
	s.guildPage(w, httptest.NewRequest(http.MethodGet, "/g/99", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("guild %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "delay") && !strings.Contains(w.Body.String(), "1с") {
		t.Fatalf("guild page: %s", w.Body.String())
	}
}
