// Package wal implements a tiny write-ahead log for a key value store.
package wal

import (
	"bufio"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
)

// Record kinds stored in the log.
const (
	kindPut    byte = 1
	kindDelete byte = 2
)

// headerSize is the length and crc prefix of every record.
const headerSize = 8

// ErrCorrupt is returned when a record fails its checksum.
var ErrCorrupt = errors.New("wal: corrupt record")

var errShortPayload = errors.New("wal: short payload")

// encodeRecord frames a mutation as [length][crc][kind][keyLen][key][valLen][value].
func encodeRecord(kind byte, key, value string) []byte {
	payload := make([]byte, 0, 9+len(key)+len(value))
	payload = append(payload, kind)
	payload = binary.BigEndian.AppendUint32(payload, uint32(len(key)))
	payload = append(payload, key...)
	payload = binary.BigEndian.AppendUint32(payload, uint32(len(value)))
	payload = append(payload, value...)

	frame := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	frame = binary.BigEndian.AppendUint32(frame, crc32.ChecksumIEEE(payload))
	return append(frame, payload...)
}

// decodePayload parses the payload of a framed record.
func decodePayload(payload []byte) (byte, string, string, error) {
	if len(payload) < 9 {
		return 0, "", "", errShortPayload
	}
	kind := payload[0]
	keyLen := int(binary.BigEndian.Uint32(payload[1:5]))
	if len(payload) < 5+keyLen+4 {
		return 0, "", "", errShortPayload
	}
	key := string(payload[5 : 5+keyLen])
	valueLen := int(binary.BigEndian.Uint32(payload[5+keyLen : 9+keyLen]))
	if len(payload) != 9+keyLen+valueLen {
		return 0, "", "", errShortPayload
	}
	return kind, key, string(payload[9+keyLen:]), nil
}

// Log is an append-only file of framed records.
type Log struct {
	file *os.File
	path string
	buf  *bufio.Writer
}

// Open opens (creating if needed) the log file at path.
func Open(path string) (*Log, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &Log{file: file, path: path, buf: bufio.NewWriter(file)}, nil
}

// Append writes one record and flushes it to the OS.
func (l *Log) Append(kind byte, key, value string) error {
	if _, err := l.buf.Write(encodeRecord(kind, key, value)); err != nil {
		return err
	}
	return l.buf.Flush()
}

// Sync fsyncs the log file.
func (l *Log) Sync() error {
	return l.file.Sync()
}

// Close flushes and closes the log.
func (l *Log) Close() error {
	if err := l.buf.Flush(); err != nil {
		l.file.Close()
		return err
	}
	return l.file.Close()
}

// Replay calls fn for every valid record until the tail is truncated or
// corrupt. It returns nil for a clean end of file.
func (l *Log) Replay(fn func(kind byte, key, value string) error) error {
	if _, err := l.file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	reader := bufio.NewReader(l.file)
	for {
		header := make([]byte, headerSize)
		if _, err := io.ReadFull(reader, header); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			return err
		}
		length := binary.BigEndian.Uint32(header[:4])
		sum := binary.BigEndian.Uint32(header[4:])

		payload := make([]byte, length)
		if _, err := io.ReadFull(reader, payload); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			return err
		}

		if crc32.ChecksumIEEE(payload) != sum {
			return ErrCorrupt
		}

		kind, key, value, err := decodePayload(payload)
		if err != nil {
			return err
		}
		if err := fn(kind, key, value); err != nil {
			return err
		}
	}
}
