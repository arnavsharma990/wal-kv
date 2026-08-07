package wal

import (
	"sync"
)

// Store is a key value store persisted through a write-ahead log.
type Store struct {
	mu   sync.Mutex
	path string
	log  *Log
	data map[string]string
}

// OpenStore opens path and replays its log into memory.
func OpenStore(path string) (*Store, error) {
	log, err := Open(path)
	if err != nil {
		return nil, err
	}
	store := &Store{path: path, log: log, data: make(map[string]string)}
	if err := log.Replay(store.apply); err != nil {
		log.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) apply(kind byte, key, value string) error {
	switch kind {
	case kindPut:
		s.data[key] = value
	}
	return nil
}

// Close flushes and closes the underlying log.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.log.Close()
}

