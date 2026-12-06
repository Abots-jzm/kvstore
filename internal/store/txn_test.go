package store

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestAbortRollsBack(t *testing.T) {
	s, path := openTemp(t)
	_ = s.Set("keep", "1")

	if err := s.Begin(); err != nil {
		t.Fatal(err)
	}
	_ = s.Set("new", "x")
	_ = s.Set("keep", "changed")
	_, _ = s.Del("keep")
	mustGet(t, s, "new", "x") // read your writes
	if err := s.Abort(); err != nil {
		t.Fatal(err)
	}

	mustMissing(t, s, "new")
	mustGet(t, s, "keep", "1")
	_ = s.Close()

	// Nothing from the aborted transaction may reach the log.
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "new") {
		t.Errorf("aborted write found in log:\n%s", data)
	}
}

func TestCommitPersists(t *testing.T) {
	s, path := openTemp(t)
	if err := s.Begin(); err != nil {
		t.Fatal(err)
	}
	_ = s.Set("a", "1")
	_ = s.MSet("b", "2", "c", "3")
	if err := s.Commit(); err != nil {
		t.Fatal(err)
	}
	mustGet(t, s, "a", "1")
	_ = s.Close()

	s = reopen(t, path)
	mustGet(t, s, "a", "1")
	mustGet(t, s, "b", "2")
	mustGet(t, s, "c", "3")
}

func TestTxStateErrors(t *testing.T) {
	s := NewMemory()
	if err := s.Commit(); !errors.Is(err, ErrNoTx) {
		t.Errorf("Commit without Begin: %v", err)
	}
	if err := s.Abort(); !errors.Is(err, ErrNoTx) {
		t.Errorf("Abort without Begin: %v", err)
	}
	_ = s.Begin()
	if !s.InTx() {
		t.Error("InTx() = false after Begin")
	}
	if err := s.Begin(); !errors.Is(err, ErrTxActive) {
		t.Errorf("nested Begin: %v", err)
	}
}

func TestUncommittedTxIgnoredOnReplay(t *testing.T) {
	// Simulate a crash in the middle of writing a transaction: the begin
	// marker and a record made it to disk but the end marker did not.
	s, path := openTemp(t)
	_ = s.Set("before", "1")
	_ = s.Close()

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("1 \"TXBEGIN\"\n1 \"SET\" \"partial\" \"x\"\n")
	_ = f.Close()

	s = reopen(t, path)
	mustGet(t, s, "before", "1")
	mustMissing(t, s, "partial")
}

func TestCloseDiscardsOpenTx(t *testing.T) {
	s, path := openTemp(t)
	_ = s.Begin()
	_ = s.Set("k", "v")
	_ = s.Close()

	s = reopen(t, path)
	mustMissing(t, s, "k")
}
