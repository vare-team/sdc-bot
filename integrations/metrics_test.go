package integrations

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetricsPut(t *testing.T) {
	var gotMethod, gotPath, gotBody, gotType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m := NewMetrics(srv.URL)
	if err := m.Post("/sdc/added", 12); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPut {
		t.Fatalf("method %s", gotMethod)
	}
	if gotPath != "/sdc/added" {
		t.Fatalf("path %s", gotPath)
	}
	if gotType != "application/json" {
		t.Fatalf("content-type %s", gotType)
	}
	if gotBody != `{"guilds":12}` {
		t.Fatalf("body %s", gotBody)
	}

	if err := m.Post("/ups", nil); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPut || gotPath != "/ups" || gotBody != `{"guilds":null}` {
		t.Fatalf("ups method=%s path=%s body=%s", gotMethod, gotPath, gotBody)
	}
}

func TestMetricsDisabled(t *testing.T) {
	m := NewMetrics("")
	if err := m.Post("/ups", nil); err != nil {
		t.Fatal(err)
	}
}

func TestMetricsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method %s", r.Method)
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	m := NewMetrics(srv.URL + "/")
	if err := m.Post("/ups", nil); err == nil {
		t.Fatal("expected error")
	}
}
