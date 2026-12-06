package store

import "strconv"

// TTL results that are not a number of seconds, matching Redis.
const (
	TTLMissing  = -2 // the key does not exist (or has expired)
	TTLNoExpiry = -1 // the key exists but has no expiry
)

// Expire sets a time-to-live of seconds on key. It returns false if the key
// does not exist. A non-positive TTL deletes the key immediately.
//
// The expiry is logged as an absolute timestamp (PEXPIREAT), so replaying
// the log later does not restart the countdown.
func (s *Store) Expire(key string, seconds int64) (bool, error) {
	at := s.nowMS()
	if _, ok := s.lookup(key, at); !ok {
		return false, nil
	}
	if seconds <= 0 {
		return true, s.exec("DEL", key)
	}
	deadline := at + seconds*1000
	return true, s.exec("PEXPIREAT", key, strconv.FormatInt(deadline, 10))
}

// TTL returns the remaining time-to-live of key in whole seconds (rounded
// up), or TTLMissing / TTLNoExpiry.
func (s *Store) TTL(key string) int64 {
	at := s.nowMS()
	v, ok := s.lookup(key, at)
	switch {
	case !ok:
		return TTLMissing
	case v.expireAt == 0:
		return TTLNoExpiry
	default:
		remaining := v.expireAt - at
		return (remaining + 999) / 1000
	}
}
