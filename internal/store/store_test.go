package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeClock is a controllable clock for TTL tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

// openTemp opens a store backed by a fresh file in a temp directory and
// returns it together with the file path, so tests can reopen it.
func openTemp(t *testing.T, opts ...Option) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.db")
	return reopen(t, path, opts...), path
}

// reopen opens the store at path, simulating a program restart.
func reopen(t *testing.T, path string, opts ...Option) *Store {
	t.Helper()
	s, err := Open(path, opts...)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// mustGet fails the test unless key holds want.
func mustGet(t *testing.T, s *Store, key, want string) {
	t.Helper()
	got, ok, err := s.Get(key)
	if err != nil || !ok || got != want {
		t.Fatalf("Get(%q) = %q, %v, %v; want %q", key, got, ok, err, want)
	}
}

// mustMissing fails the test if key exists.
func mustMissing(t *testing.T, s *Store, key string) {
	t.Helper()
	if got, ok, _ := s.Get(key); ok {
		t.Fatalf("Get(%q) = %q, want missing", key, got)
	}
}

func TestSetGetOverwrite(t *testing.T) {
	s := NewMemory()
	mustMissing(t, s, "k")
	if err := s.Set("k", "v1"); err != nil {
		t.Fatal(err)
	}
	mustGet(t, s, "k", "v1")
	if err := s.Set("k", "v2"); err != nil {
		t.Fatal(err)
	}
	mustGet(t, s, "k", "v2")
}

func TestDataFileCreated(t *testing.T) {
	s, path := openTemp(t)
	if err := s.Set("k", "v"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("data file missing: %v", err)
	}
	if info.Size() == 0 {
		t.Error("data file is empty after SET")
	}
}

func TestPersistenceAcrossRestart(t *testing.T) {
	s, path := openTemp(t)
	if err := s.Set("a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("a", "2"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("b", "with space"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Del("b"); err != nil {
		t.Fatal(err)
	}
	if err := s.MSet("c", "3", "d", ""); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	s = reopen(t, path)
	mustGet(t, s, "a", "2") // last write wins after replay
	mustMissing(t, s, "b")
	mustGet(t, s, "c", "3")
	mustGet(t, s, "d", "")
}

func TestDelExists(t *testing.T) {
	s := NewMemory()
	_ = s.MSet("a", "1", "b", "2")

	if n := s.Exists("a", "b", "c"); n != 2 {
		t.Errorf("Exists = %d, want 2", n)
	}
	n, err := s.Del("a", "c")
	if err != nil || n != 1 {
		t.Errorf("Del = %d, %v; want 1", n, err)
	}
	if n := s.Exists("a"); n != 0 {
		t.Errorf("Exists(a) after Del = %d, want 0", n)
	}
	if n, _ := s.Del("a"); n != 0 {
		t.Errorf("Del of missing key = %d, want 0", n)
	}
}

func TestFlushDB(t *testing.T) {
	s, path := openTemp(t)
	_ = s.MSet("a", "1", "b", "2")
	_, _ = s.HSet("h", "f", "v")
	if err := s.FlushDB(); err != nil {
		t.Fatal(err)
	}
	_ = s.Set("after", "x")
	if got := s.Range("", ""); len(got) != 1 {
		t.Errorf("keys after FlushDB = %v, want [after]", got)
	}
	_ = s.Close()

	s = reopen(t, path)
	mustMissing(t, s, "a")
	mustGet(t, s, "after", "x")
}

func TestMSetRejectsOddArgs(t *testing.T) {
	s := NewMemory()
	if err := s.MSet("a", "1", "b"); err == nil {
		t.Error("MSet with odd args succeeded")
	}
}

func TestReplaySkipsTornAndCorruptLines(t *testing.T) {
	s, path := openTemp(t)
	_ = s.Set("good", "1")
	_ = s.Close()

	// Simulate a corrupt line and a crash in the middle of a write.
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("not a record\n")
	_, _ = f.WriteString(`123 "SET" "torn" "val`) // no newline
	_ = f.Close()

	s = reopen(t, path)
	mustGet(t, s, "good", "1")
	mustMissing(t, s, "torn")
}
