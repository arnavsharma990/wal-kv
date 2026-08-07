package wal

import (
	"path/filepath"
	"testing"
)

func TestReplayRestoresState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")

	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(kindPut, "a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(kindPut, "b", "2"); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if store.data["a"] != "1" || store.data["b"] != "2" {
		t.Fatalf("replayed data = %v", store.data)
	}
}

