package publish

import (
	"context"
	"path/filepath"
	"testing"

	"sdc/store"
)

type fakeChannel struct {
	name string
	err  error
	got  []string
}

func (f *fakeChannel) Name() string { return f.name }

func (f *fakeChannel) Send(_ context.Context, item store.PublishCandidate, message string) error {
	f.got = append(f.got, item.ID+":"+message)
	return f.err
}

func TestEnqueueSkipsSentAndDuplicates(t *testing.T) {
	j := &Job{
		sent:  map[string]struct{}{"1": {}},
		queue: map[string]store.PublishCandidate{},
	}
	n := j.enqueue([]store.PublishCandidate{
		{ID: "1", Name: "sent"},
		{ID: "2", Name: "new"},
		{ID: "2", Name: "dup"},
		{ID: "", Name: "empty"},
	})
	if n != 1 {
		t.Fatalf("added %d", n)
	}
	if len(j.order) != 1 || j.order[0] != "2" {
		t.Fatalf("order %#v", j.order)
	}
}

func TestSendOnceMarksSent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	ch := &fakeChannel{name: "VK"}
	j := &Job{
		dataFile: path,
		channels: []Channel{ch},
		sent:     map[string]struct{}{},
		queue: map[string]store.PublishCandidate{
			"9": {ID: "9", Name: "Guild", Description: "hi", LegacyTags: "music"},
		},
		order: []string{"9"},
	}
	j.sendOnce()

	if len(ch.got) != 1 {
		t.Fatalf("sends %d", len(ch.got))
	}
	if _, ok := j.sent["9"]; !ok {
		t.Fatal("not marked sent")
	}
	if len(j.order) != 0 {
		t.Fatalf("order %#v", j.order)
	}
	loaded, err := LoadSent(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded["9"]; !ok {
		t.Fatal("file missing 9")
	}
}

func TestSendOnceRequeuesWhenAllFail(t *testing.T) {
	j := &Job{
		channels: []Channel{&fakeChannel{name: "VK", err: errFail}},
		sent:     map[string]struct{}{},
		queue: map[string]store.PublishCandidate{
			"9": {ID: "9", Name: "Guild"},
		},
		order: []string{"9"},
	}
	j.sendOnce()
	if _, ok := j.sent["9"]; ok {
		t.Fatal("marked sent after total failure")
	}
	if len(j.order) != 1 || j.order[0] != "9" {
		t.Fatalf("order %#v", j.order)
	}
}

type fakeSource struct {
	all     []store.PublishCandidate
	byID    map[string]*store.PublishCandidate
	batch   []store.PublishCandidate
	idHits  int
	batches int
}

func (f *fakeSource) PublishCandidates(context.Context) ([]store.PublishCandidate, error) {
	return f.all, nil
}

func (f *fakeSource) PublishCandidate(_ context.Context, id string) (*store.PublishCandidate, error) {
	f.idHits++
	if f.byID == nil {
		return nil, nil
	}
	return f.byID[id], nil
}

func (f *fakeSource) PublishCandidatesByIDs(context.Context, []string) ([]store.PublishCandidate, error) {
	f.batches++
	return f.batch, nil
}

func TestOnGuildAddedBuffersUntilLive(t *testing.T) {
	src := &fakeSource{}
	j := &Job{
		store:    src,
		channels: []Channel{&fakeChannel{name: "VK"}},
		sent:     map[string]struct{}{},
		queue:    map[string]store.PublishCandidate{},
	}
	j.OnGuildAdded(context.Background(), "5", 50)
	j.OnGuildAdded(context.Background(), "5", 150)
	j.OnGuildAdded(context.Background(), "5", 180)
	if src.idHits != 0 || src.batches != 0 {
		t.Fatalf("db hits before live: id=%d batch=%d", src.idHits, src.batches)
	}
	if _, ok := j.pending["5"]; !ok {
		t.Fatal("expected pending id")
	}

	src.batch = []store.PublishCandidate{{ID: "5", Name: "G", Description: "d", LegacyTags: "music"}}
	j.activate()
	if src.batches != 1 {
		t.Fatalf("batches %d", src.batches)
	}
	if src.idHits != 0 {
		t.Fatalf("per-id hits %d", src.idHits)
	}
	if _, ok := j.queue["5"]; !ok {
		t.Fatal("not queued")
	}
	if !j.live {
		t.Fatal("not live")
	}

	src.byID = map[string]*store.PublishCandidate{
		"8": {ID: "8", Name: "New", Description: "x", LegacyTags: "games"},
	}
	j.OnGuildAdded(context.Background(), "5", 200)
	j.OnGuildAdded(context.Background(), "8", 120)
	if src.idHits != 1 {
		t.Fatalf("id hits %d", src.idHits)
	}
	if _, ok := j.queue["8"]; !ok {
		t.Fatal("new guild not queued")
	}
}

type failError struct{}

func (failError) Error() string { return "fail" }

var errFail = failError{}
