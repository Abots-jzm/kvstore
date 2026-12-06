package store

import (
	"testing"
	"time"
)

func TestExpireAndTTL(t *testing.T) {
	clk := newClock()
	s := NewMemory(WithClock(clk.now))

	if got := s.TTL("k"); got != TTLMissing {
		t.Errorf("TTL(missing) = %d, want %d", got, TTLMissing)
	}
	if ok, _ := s.Expire("k", 10); ok {
		t.Error("Expire on missing key returned true")
	}

	_ = s.Set("k", "v")
	if got := s.TTL("k"); got != TTLNoExpiry {
		t.Errorf("TTL(no expiry) = %d, want %d", got, TTLNoExpiry)
	}

	if ok, err := s.Expire("k", 10); !ok || err != nil {
		t.Fatalf("Expire = %v, %v", ok, err)
	}
	if got := s.TTL("k"); got != 10 {
		t.Errorf("TTL = %d, want 10", got)
	}

	clk.advance(3500 * time.Millisecond)
	if got := s.TTL("k"); got != 7 {
		t.Errorf("TTL after 3.5s = %d, want 7 (rounded up)", got)
	}
	mustGet(t, s, "k", "v")

	clk.advance(7 * time.Second)
	mustMissing(t, s, "k")
	if got := s.TTL("k"); got != TTLMissing {
		t.Errorf("TTL after expiry = %d, want %d", got, TTLMissing)
	}
	if n := s.Exists("k"); n != 0 {
		t.Errorf("Exists after expiry = %d", n)
	}
}

func TestSetClearsTTL(t *testing.T) {
	clk := newClock()
	s := NewMemory(WithClock(clk.now))
	_ = s.Set("k", "v")
	_, _ = s.Expire("k", 5)
	_ = s.Set("k", "v2")
	if got := s.TTL("k"); got != TTLNoExpiry {
		t.Errorf("TTL after SET = %d, want %d", got, TTLNoExpiry)
	}
}

func TestExpireNonPositiveDeletes(t *testing.T) {
	s := NewMemory()
	_ = s.Set("k", "v")
	if ok, _ := s.Expire("k", 0); !ok {
		t.Error("Expire(0) returned false")
	}
	mustMissing(t, s, "k")
}

func TestTTLSurvivesRestart(t *testing.T) {
	clk := newClock()
	s, path := openTemp(t, WithClock(clk.now))
	_ = s.Set("short", "1")
	_ = s.Set("long", "2")
	_, _ = s.Expire("short", 2)
	_, _ = s.Expire("long", 100)
	_ = s.Close()

	// Restart 5 seconds later: the short key is gone, the long one has
	// counted down instead of starting over.
	clk.advance(5 * time.Second)
	s = reopen(t, path, WithClock(clk.now))
	mustMissing(t, s, "short")
	mustGet(t, s, "long", "2")
	if got := s.TTL("long"); got != 95 {
		t.Errorf("TTL(long) after restart = %d, want 95", got)
	}
}

func TestReplayUsesRecordTime(t *testing.T) {
	// A key that expired and was then recreated must not be affected by
	// the old expiry when the log is replayed.
	clk := newClock()
	s, path := openTemp(t, WithClock(clk.now))
	_ = s.Set("k", "old")
	_, _ = s.Expire("k", 1)
	clk.advance(2 * time.Second)
	_ = s.Set("k", "new")
	_ = s.Close()

	s = reopen(t, path, WithClock(clk.now))
	mustGet(t, s, "k", "new")
	if got := s.TTL("k"); got != TTLNoExpiry {
		t.Errorf("TTL = %d, want %d", got, TTLNoExpiry)
	}
}
