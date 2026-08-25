package wal

import (
	"os"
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

func TestPutGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.Put("k", "v"); err != nil {
		t.Fatal(err)
	}
	if value, ok := store.Get("k"); !ok || value != "v" {
		t.Fatalf("Get(k) = %q, %v", value, ok)
	}
	if _, ok := store.Get("missing"); ok {
		t.Fatal("missing key reported present")
	}
}

func TestDeleteReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Put("k", "v"); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete("k"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, ok := reopened.Get("k"); ok {
		t.Fatal("deleted key came back after replay")
	}
}

func TestReopenAfterWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")
	store, err := OpenStore(path, WithSync(true))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put("durable", "yes"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if value, ok := reopened.Get("durable"); !ok || value != "yes" {
		t.Fatalf("Get(durable) = %q, %v", value, ok)
	}
}

func TestCompactShrinksLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	for i := 0; i < 100; i++ {
		if err := store.Put("hot", "value"); err != nil {
			t.Fatal(err)
		}
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Compact(); err != nil {
		t.Fatal(err)
	}

	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() >= before.Size() {
		t.Fatalf("size %d -> %d, want a shrink", before.Size(), after.Size())
	}
}

func TestReopenAfterCompaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put("a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("b", "2"); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if err := store.Compact(); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, ok := reopened.Get("a"); ok {
		t.Fatal("deleted key survived compaction")
	}
	if value, ok := reopened.Get("b"); !ok || value != "2" {
		t.Fatalf("Get(b) = %q, %v", value, ok)
	}
}

func TestReopenWithTruncatedTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.wal")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put("a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte{0, 0, 0, 9, 1, 2}); err != nil {
		t.Fatal(err)
	}
	file.Close()

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore = %v, want the truncated tail tolerated", err)
	}
	defer reopened.Close()
	if value, ok := reopened.Get("a"); !ok || value != "1" {
		t.Fatalf("Get(a) = %q, %v", value, ok)
	}
}
