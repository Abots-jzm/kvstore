package store

import (
	"math"
	"strconv"
)

// Incr adds 1 to the integer stored at key and returns the new value.
func (s *Store) Incr(key string) (int64, error) { return s.IncrBy(key, 1) }

// Decr subtracts 1 from the integer stored at key and returns the new value.
func (s *Store) Decr(key string) (int64, error) { return s.IncrBy(key, -1) }

// IncrBy adds delta to the integer stored at key and returns the new value.
// A missing key counts as 0. The key's TTL, if any, is kept.
func (s *Store) IncrBy(key string, delta int64) (int64, error) {
	v, ok, err := s.lookupKind(key, kindString)
	if err != nil {
		return 0, err
	}
	var cur int64
	if ok {
		cur, err = strconv.ParseInt(v.str, 10, 64)
		if err != nil {
			return 0, ErrNotInteger
		}
	}
	next, ok := addInt64(cur, delta)
	if !ok {
		return 0, ErrNotInteger
	}
	return next, s.exec("INCRBY", key, strconv.FormatInt(delta, 10))
}

// addInt64 returns a+b and false if the sum overflows.
func addInt64(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
}

// applyIncrBy performs an INCRBY record for apply.
func (s *Store) applyIncrBy(key, deltaText string, at int64) error {
	delta, err := strconv.ParseInt(deltaText, 10, 64)
	if err != nil {
		return errMalformed
	}
	v, ok := s.lookup(key, at)
	if !ok {
		s.data.Set(key, &value{kind: kindString, str: deltaText})
		return nil
	}
	if v.kind != kindString {
		return ErrWrongType
	}
	cur, err := strconv.ParseInt(v.str, 10, 64)
	if err != nil {
		return ErrNotInteger
	}
	next, ok := addInt64(cur, delta)
	if !ok {
		return ErrNotInteger
	}
	v.str = strconv.FormatInt(next, 10)
	return nil
}
