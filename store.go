package wal

import (
	"os"
	"path/filepath"
	"sync"
)

// Store is a key value store persisted through a write-ahead log.
type Store struct {
	mu   sync.Mutex
	path string
	log  *Log
	data map[string]string
	opts Options
}

// OpenStore opens path and replays its log into memory.
func OpenStore(path string, opts ...Option) (*Store, error) {
	cfg := Options{SyncWrites: true}
	for _, opt := range opts {
		opt(&cfg)
	}

	log, err := Open(path)
	if err != nil {
		return nil, err
	}
	store := &Store{path: path, log: log, data: make(map[string]string), opts: cfg}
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
	case kindDelete:
		delete(s.data, key)
	}
	return nil
}

// Close flushes and closes the underlying log.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.log.Close()
}

// Put writes key=value to the log and applies it in memory.
func (s *Store) Put(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.log.Append(kindPut, key, value); err != nil {
		return err
	}
	if s.opts.SyncWrites {
		if err := s.log.Sync(); err != nil {
			return err
		}
	}
	s.data[key] = value
	return nil
}

// Get returns the current value for key.
func (s *Store) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	value, ok := s.data[key]
	return value, ok
}

// Delete removes key, logging a tombstone.
func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.log.Append(kindDelete, key, ""); err != nil {
		return err
	}
	if s.opts.SyncWrites {
		if err := s.log.Sync(); err != nil {
			return err
		}
	}
	delete(s.data, key)
	return nil
}

// Option configures the store.
type Option func(*Options)

// Options holds store settings.
type Options struct {
	SyncWrites bool
}

// WithSync controls fsync after every write.
func WithSync(enabled bool) Option {
	return func(o *Options) { o.SyncWrites = enabled }
}

// Compact rewrites the log with only the live records.
func (s *Store) Compact() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tmp := s.path + ".compact"
	log, err := Open(tmp)
	if err != nil {
		return err
	}
	for key, value := range s.data {
		if err := log.Append(kindPut, key, value); err != nil {
			log.Close()
			return err
		}
	}
	if err := log.Sync(); err != nil {
		log.Close()
		return err
	}
	if err := log.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	if dir, err := os.Open(filepath.Dir(s.path)); err == nil {
		dir.Sync()
		dir.Close()
	}
	if err := s.log.Close(); err != nil {
		return err
	}
	newLog, err := Open(s.path)
	if err != nil {
		return err
	}
	s.log = newLog
	return nil
}
