package store

import (
	"slices"
	"testing"
	"time"
)

func TestRange(t *testing.T) {
	s := NewMemory()
	_ = s.MSet("e", "5", "c", "3", "a", "1", "d", "4", "b", "2")

	tests := []struct {
		start, end string
		want       []string
	}{
		{"b", "d", []string{"b", "c", "d"}},
		{"", "c", []string{"a", "b", "c"}},
		{"d", "", []string{"d", "e"}},
		{"", "", []string{"a", "b", "c", "d", "e"}},
		{"f", "z", nil},
	}
	for _, tt := range tests {
		if got := s.Range(tt.start, tt.end); !slices.Equal(got, tt.want) {
			t.Errorf("Range(%q, %q) = %v, want %v", tt.start, tt.end, got, tt.want)
		}
	}
}

func TestRangeSkipsExpired(t *testing.T) {
	clk := newClock()
	s := NewMemory(WithClock(clk.now))
	_ = s.MSet("a", "1", "b", "2", "c", "3")
	_, _ = s.Expire("b", 1)
	clk.advance(2 * time.Second)

	if got := s.Range("", ""); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("Range = %v, want [a c]", got)
	}
}
