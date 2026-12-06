package store

import (
	"errors"
	"slices"
	"testing"
)

func mustLRange(t *testing.T, s *Store, key string, start, stop int, want []string) {
	t.Helper()
	got, err := s.LRange(key, start, stop)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("LRange(%q, %d, %d) = %v, %v; want %v", key, start, stop, got, err, want)
	}
}

func TestListPushRange(t *testing.T) {
	s, path := openTemp(t)

	// Same sequence Gradebot uses: the list becomes item3, item1, item2.
	if n, _ := s.LPush("l", "item1"); n != 1 {
		t.Errorf("LPush length = %d, want 1", n)
	}
	if n, _ := s.RPush("l", "item2"); n != 2 {
		t.Errorf("RPush length = %d, want 2", n)
	}
	_, _ = s.LPush("l", "item3")
	all := []string{"item3", "item1", "item2"}
	mustLRange(t, s, "l", 0, -1, all)
	_ = s.Close()

	s = reopen(t, path)
	mustLRange(t, s, "l", 0, -1, all)
}

func TestLRangeIndexes(t *testing.T) {
	s := NewMemory()
	_, _ = s.RPush("l", "a", "b", "c", "d")

	mustLRange(t, s, "l", 1, 2, []string{"b", "c"})
	mustLRange(t, s, "l", -2, -1, []string{"c", "d"})
	mustLRange(t, s, "l", -100, 100, []string{"a", "b", "c", "d"})
	mustLRange(t, s, "l", 3, 1, nil)
	mustLRange(t, s, "l", 10, 20, nil)
	mustLRange(t, s, "missing", 0, -1, nil)
}

func TestLPushMultipleOrder(t *testing.T) {
	s := NewMemory()
	_, _ = s.LPush("l", "a", "b", "c")
	mustLRange(t, s, "l", 0, -1, []string{"c", "b", "a"})
}

func TestPop(t *testing.T) {
	s, path := openTemp(t)
	_, _ = s.RPush("l", "a", "b", "c")

	if got, ok, _ := s.LPop("l"); !ok || got != "a" {
		t.Errorf("LPop = %q, %v; want a", got, ok)
	}
	if got, ok, _ := s.RPop("l"); !ok || got != "c" {
		t.Errorf("RPop = %q, %v; want c", got, ok)
	}
	_ = s.Close()

	s = reopen(t, path)
	mustLRange(t, s, "l", 0, -1, []string{"b"})
	_, _, _ = s.LPop("l")
	if n := s.Exists("l"); n != 0 {
		t.Error("empty list was not removed")
	}
	if _, ok, _ := s.LPop("l"); ok {
		t.Error("LPop on missing list returned a value")
	}
}

func TestListWrongType(t *testing.T) {
	s := NewMemory()
	_ = s.Set("str", "x")
	if _, err := s.LPush("str", "v"); !errors.Is(err, ErrWrongType) {
		t.Errorf("LPush on string: %v", err)
	}
	if _, err := s.LRange("str", 0, -1); !errors.Is(err, ErrWrongType) {
		t.Errorf("LRange on string: %v", err)
	}
}
