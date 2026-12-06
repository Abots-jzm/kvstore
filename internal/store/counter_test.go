package store

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestIncrDecr(t *testing.T) {
	s, path := openTemp(t)

	steps := []struct {
		op   func(string) (int64, error)
		want int64
	}{
		{s.Incr, 1}, {s.Incr, 2}, {s.Decr, 1}, {s.Decr, 0}, {s.Decr, -1},
	}
	for i, st := range steps {
		got, err := st.op("n")
		if err != nil || got != st.want {
			t.Fatalf("step %d = %d, %v; want %d", i, got, err, st.want)
		}
	}
	_ = s.Close()

	s = reopen(t, path)
	mustGet(t, s, "n", "-1")
}

func TestIncrExistingValue(t *testing.T) {
	s := NewMemory()
	_ = s.Set("n", "41")
	if got, _ := s.Incr("n"); got != 42 {
		t.Errorf("Incr = %d, want 42", got)
	}
}

func TestIncrKeepsTTL(t *testing.T) {
	clk := newClock()
	s := NewMemory(WithClock(clk.now))
	_ = s.Set("n", "1")
	_, _ = s.Expire("n", 10)
	_, _ = s.Incr("n")
	if got := s.TTL("n"); got != 10 {
		t.Errorf("TTL after Incr = %d, want 10", got)
	}
}

func TestIncrErrors(t *testing.T) {
	s := NewMemory()
	_ = s.Set("word", "abc")
	if _, err := s.Incr("word"); !errors.Is(err, ErrNotInteger) {
		t.Errorf("Incr on non-integer: %v", err)
	}
	_ = s.Set("big", strconv.FormatInt(math.MaxInt64, 10))
	if _, err := s.Incr("big"); !errors.Is(err, ErrNotInteger) {
		t.Errorf("Incr overflow: %v", err)
	}
	_, _ = s.LPush("list", "x")
	if _, err := s.Incr("list"); !errors.Is(err, ErrWrongType) {
		t.Errorf("Incr on list: %v", err)
	}
}
