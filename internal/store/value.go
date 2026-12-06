package store

import (
	"slices"

	"kvstore/internal/index"
)

// kind identifies the type of value stored under a key.
type kind int

const (
	kindString kind = iota
	kindHash
	kindList
)

// value is what the main index stores for each key. Only the field that
// matches kind is used.
type value struct {
	kind     kind
	str      string               // kindString
	hash     *index.Index[string] // kindHash: field -> value
	list     []string             // kindList
	expireAt int64                // unix ms; 0 means the key never expires
}

// expired reports whether the value's TTL has passed at time at (unix ms).
func (v *value) expired(at int64) bool {
	return v.expireAt != 0 && at >= v.expireAt
}

// clone returns a deep copy, so a transaction snapshot is not affected by
// later changes to the live value.
func (v *value) clone() *value {
	cp := *v
	if v.hash != nil {
		cp.hash = v.hash.Clone(nil)
	}
	cp.list = slices.Clone(v.list)
	return &cp
}
