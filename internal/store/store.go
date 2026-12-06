// Package store implements the key-value store: an in-memory index of typed
// values backed by an append-only log file.
//
// Every mutating command follows the same path:
//
//  1. the public method validates its arguments against the current state;
//  2. it builds a log record describing the change (see record);
//  3. exec writes the record to the log (or to the open transaction) and only
//     then applies it to memory with apply.
//
// On startup the log is replayed through the same apply function, so the
// in-memory state after a restart is rebuilt from exactly the same records.
package store

import (
	"errors"
	"time"

	"kvstore/internal/index"
)

// Errors returned by store operations.
var (
	ErrWrongType  = errors.New("WRONGTYPE Operation against a key holding the wrong kind of value")
	ErrNotInteger = errors.New("value is not an integer or out of range")
	ErrTxActive   = errors.New("transaction already in progress")
	ErrNoTx       = errors.New("no transaction in progress")
)

// Store is a persistent key-value store. It is not safe for concurrent use;
// the CLI processes one command at a time.
type Store struct {
	data *valueIndex
	log  *appendLog // nil for a purely in-memory store
	now  func() time.Time
	tx   *txState // non-nil while a transaction is open
}

// valueIndex is the main index: key -> value.
type valueIndex = index.Index[*value]

// Option configures a Store.
type Option func(*Store)

// WithClock replaces the clock used for expiry. Tests use it to control time.
func WithClock(now func() time.Time) Option {
	return func(s *Store) { s.now = now }
}

// Open opens the store backed by the log file at path, creating the file if
// it does not exist, and replays the log to rebuild the in-memory index.
func Open(path string, opts ...Option) (*Store, error) {
	lg, err := openLog(path)
	if err != nil {
		return nil, err
	}
	s := newStore(lg, opts...)
	err = lg.replay(func(r record) {
		// Records were validated before they were logged, so apply cannot
		// fail on a well-formed log; malformed records are ignored.
		_ = s.apply(r)
	})
	if err != nil {
		_ = lg.close()
		return nil, err
	}
	return s, nil
}

// NewMemory returns a store that keeps everything in memory only.
func NewMemory(opts ...Option) *Store {
	return newStore(nil, opts...)
}

func newStore(lg *appendLog, opts ...Option) *Store {
	s := &Store{data: index.New[*value](), log: lg, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Close closes the log file. An open transaction is discarded, since it was
// never committed.
func (s *Store) Close() error {
	if s.tx != nil {
		_ = s.Abort()
	}
	if s.log == nil {
		return nil
	}
	return s.log.close()
}

// nowMS returns the current time in unix milliseconds.
func (s *Store) nowMS() int64 {
	return s.now().UnixMilli()
}

// exec persists a mutation and then applies it to memory. Inside a
// transaction the record is buffered instead of written, and is flushed to
// the log by Commit.
func (s *Store) exec(args ...string) error {
	r := record{At: s.nowMS(), Args: args}
	switch {
	case s.tx != nil:
		s.tx.pending = append(s.tx.pending, r)
	case s.log != nil:
		if err := s.log.append(false, r); err != nil {
			return err
		}
	}
	return s.apply(r)
}

// lookup returns the live value stored at key as of time at (unix ms).
// Expired keys are removed lazily here, the first time they are touched.
func (s *Store) lookup(key string, at int64) (*value, bool) {
	v, ok := s.data.Get(key)
	if !ok {
		return nil, false
	}
	if v.expired(at) {
		s.data.Delete(key)
		return nil, false
	}
	return v, true
}

// lookupKind is lookup plus a type check. It returns ErrWrongType if the key
// holds a value of a different kind.
func (s *Store) lookupKind(key string, k kind) (*value, bool, error) {
	v, ok := s.lookup(key, s.nowMS())
	if !ok {
		return nil, false, nil
	}
	if v.kind != k {
		return nil, false, ErrWrongType
	}
	return v, true, nil
}

// Set stores a string value, replacing any existing value and its TTL.
func (s *Store) Set(key, val string) error {
	return s.exec("SET", key, val)
}

// MSet stores several key/value pairs at once. pairs alternates key, value.
func (s *Store) MSet(pairs ...string) error {
	if len(pairs) == 0 || len(pairs)%2 != 0 {
		return errors.New("MSET requires key/value pairs")
	}
	return s.exec(append([]string{"MSET"}, pairs...)...)
}

// Get returns the string stored at key, and false if the key does not exist.
func (s *Store) Get(key string) (string, bool, error) {
	v, ok, err := s.lookupKind(key, kindString)
	if !ok || err != nil {
		return "", false, err
	}
	return v.str, true, nil
}

// Del removes the given keys and returns how many existed.
func (s *Store) Del(keys ...string) (int, error) {
	at := s.nowMS()
	var existing []string
	for _, k := range keys {
		if _, ok := s.lookup(k, at); ok {
			existing = append(existing, k)
		}
	}
	if len(existing) == 0 {
		return 0, nil
	}
	return len(existing), s.exec(append([]string{"DEL"}, existing...)...)
}

// FlushDB deletes every key. The log stays append-only: a FLUSHDB record is
// appended, and replay clears everything written before it.
func (s *Store) FlushDB() error {
	return s.exec("FLUSHDB")
}

// Exists returns how many of the given keys exist.
func (s *Store) Exists(keys ...string) int {
	at := s.nowMS()
	n := 0
	for _, k := range keys {
		if _, ok := s.lookup(k, at); ok {
			n++
		}
	}
	return n
}
