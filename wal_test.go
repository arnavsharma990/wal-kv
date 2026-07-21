package wal

import (
	"encoding/binary"
	"hash/crc32"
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

