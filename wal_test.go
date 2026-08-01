package wal

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	frame := encodeRecord(kindPut, "user", "42")

	length := binary.BigEndian.Uint32(frame[:4])
	sum := binary.BigEndian.Uint32(frame[4:8])
	payload := frame[8:]

	if int(length) != len(payload) {
		t.Fatalf("length = %d, want %d", length, len(payload))
	}
	if crc32.ChecksumIEEE(payload) != sum {
		t.Fatal("crc does not match payload")
	}

	kind, key, value, err := decodePayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if kind != kindPut || key != "user" || value != "42" {
		t.Fatalf("decoded = %d %q %q", kind, key, value)
	}
}

func TestAppendAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.wal")
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(kindPut, "a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(kindDelete, "b", ""); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	type record struct {
		kind  byte
		key   string
		value string
	}
	var got []record
	err = reopened.Replay(func(kind byte, key, value string) error {
		got = append(got, record{kind, key, value})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].key != "a" || got[1].kind != kindDelete {
		t.Fatalf("replayed = %v", got)
	}
}

func TestReplayTruncatedTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.wal")
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(kindPut, "a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte{0, 0, 0}); err != nil { // partial header
		t.Fatal(err)
	}
	file.Close()

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	count := 0
	err = reopened.Replay(func(byte, string, string) error {
		count++
		return nil
	})
	if err != nil {
		t.Fatalf("Replay = %v, want a clean stop", err)
	}
	if count != 1 {
		t.Fatalf("replayed %d records, want 1", count)
	}
}

func TestReplayCorruptRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.wal")
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(kindPut, "a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[headerSize+2] ^= 0xff // flip a payload byte
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	err = reopened.Replay(func(byte, string, string) error { return nil })
	if !errors.Is(err, ErrCorrupt) {
		t.Fatalf("Replay = %v, want ErrCorrupt", err)
	}
}
