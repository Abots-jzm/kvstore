package store

import (
	"errors"
	"slices"
	"testing"
)

func TestHashCommands(t *testing.T) {
	s, path := openTemp(t)

	if isNew, err := s.HSet("h", "f1", "v1"); !isNew || err != nil {
		t.Fatalf("HSet new field = %v, %v", isNew, err)
	}
	_, _ = s.HSet("h", "f2", "v2")
	if isNew, _ := s.HSet("h", "f1", "v1b"); isNew {
		t.Error("HSet of existing field reported new")
	}

	if got, ok, _ := s.HGet("h", "f1"); !ok || got != "v1b" {
		t.Errorf("HGet(f1) = %q, %v", got, ok)
	}
	if _, ok, _ := s.HGet("h", "nope"); ok {
		t.Error("HGet of missing field found a value")
	}
	if _, ok, _ := s.HGet("nohash", "f"); ok {
		t.Error("HGet of missing hash found a value")
	}

	want := []string{"f1", "v1b", "f2", "v2"}
	if got, _ := s.HGetAll("h"); !slices.Equal(got, want) {
		t.Errorf("HGetAll = %v, want %v", got, want)
	}
	_ = s.Close()

	s = reopen(t, path)
	if got, _ := s.HGetAll("h"); !slices.Equal(got, want) {
		t.Errorf("HGetAll after restart = %v, want %v", got, want)
	}
}

func TestHashWrongType(t *testing.T) {
	s := NewMemory()
	_ = s.Set("str", "x")
	if _, err := s.HSet("str", "f", "v"); !errors.Is(err, ErrWrongType) {
		t.Errorf("HSet on string: %v", err)
	}
	_, _ = s.HSet("h", "f", "v")
	if _, _, err := s.Get("h"); !errors.Is(err, ErrWrongType) {
		t.Errorf("Get on hash: %v", err)
	}
}

func TestHashAbortRestoresFields(t *testing.T) {
	s := NewMemory()
	_, _ = s.HSet("h", "f", "before")
	_ = s.Begin()
	_, _ = s.HSet("h", "f", "during")
	_ = s.Abort()
	if got, _, _ := s.HGet("h", "f"); got != "before" {
		t.Errorf("HGet after abort = %q, want before", got)
	}
}
