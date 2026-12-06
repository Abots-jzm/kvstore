package store

import (
	"errors"
	"slices"
)

// LPush prepends vals to the list at key (creating it if needed) and returns
// the new length. Like Redis, LPUSH k a b leaves the list as [b a ...].
func (s *Store) LPush(key string, vals ...string) (int, error) {
	return s.push("LPUSH", key, vals)
}

// RPush appends vals to the list at key (creating it if needed) and returns
// the new length.
func (s *Store) RPush(key string, vals ...string) (int, error) {
	return s.push("RPUSH", key, vals)
}

func (s *Store) push(op, key string, vals []string) (int, error) {
	if len(vals) == 0 {
		return 0, errors.New(op + " requires at least one value")
	}
	v, ok, err := s.lookupKind(key, kindList)
	if err != nil {
		return 0, err
	}
	n := len(vals)
	if ok {
		n += len(v.list)
	}
	return n, s.exec(append([]string{op, key}, vals...)...)
}

// LPop removes and returns the first element of the list at key.
func (s *Store) LPop(key string) (string, bool, error) {
	return s.pop("LPOP", key, func(l []string) string { return l[0] })
}

// RPop removes and returns the last element of the list at key.
func (s *Store) RPop(key string) (string, bool, error) {
	return s.pop("RPOP", key, func(l []string) string { return l[len(l)-1] })
}

func (s *Store) pop(op, key string, pick func([]string) string) (string, bool, error) {
	v, ok, err := s.lookupKind(key, kindList)
	if !ok || err != nil {
		return "", false, err
	}
	elem := pick(v.list)
	return elem, true, s.exec(op, key)
}

// LRange returns the elements of the list at key from start to stop
// (inclusive). Negative indexes count from the end, so 0 -1 is the whole
// list. Out-of-range indexes are clamped, as in Redis.
func (s *Store) LRange(key string, start, stop int) ([]string, error) {
	v, ok, err := s.lookupKind(key, kindList)
	if !ok || err != nil {
		return nil, err
	}
	n := len(v.list)
	if start < 0 {
		start = max(start+n, 0)
	}
	if stop < 0 {
		stop += n
	}
	stop = min(stop, n-1)
	if start > stop {
		return nil, nil
	}
	return slices.Clone(v.list[start : stop+1]), nil
}

// applyPush and applyPop perform list mutations for apply.

func (s *Store) applyPush(op, key string, vals []string, at int64) error {
	v, err := s.valueOfKind(key, kindList, at)
	if err != nil {
		return err
	}
	for _, val := range vals {
		if op == "LPUSH" {
			v.list = slices.Insert(v.list, 0, val)
		} else {
			v.list = append(v.list, val)
		}
	}
	return nil
}

func (s *Store) applyPop(op, key string, at int64) error {
	v, ok := s.lookup(key, at)
	if !ok || v.kind != kindList || len(v.list) == 0 {
		return errMalformed
	}
	if op == "LPOP" {
		v.list = v.list[1:]
	} else {
		v.list = v.list[:len(v.list)-1]
	}
	// An empty list is removed, as in Redis.
	if len(v.list) == 0 {
		s.data.Delete(key)
	}
	return nil
}
