// Package index implements the in-memory index used by the key-value store.
//
// The project forbids relying on the language's built-in map type, so the
// index is a slice of entries kept sorted by key. Lookups use a hand-written
// binary search (O(log n)); inserts and deletes shift the slice (O(n)).
// Keeping keys sorted also makes lexicographic range queries trivial: find
// the first key >= start and walk forward until a key passes end.
package index

// entry is one key/value pair stored in the index.
type entry[V any] struct {
	key string
	val V
}

// Index is an ordered collection of unique string keys mapped to values.
// The zero value is an empty, ready-to-use index.
type Index[V any] struct {
	entries []entry[V]
}

// New returns an empty index.
func New[V any]() *Index[V] {
	return &Index[V]{}
}

// search returns the position of key in the sorted slice, or the position
// where it would be inserted, and whether the key is present.
func (ix *Index[V]) search(key string) (int, bool) {
	lo, hi := 0, len(ix.entries)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1) // unsigned shift avoids overflow
		if ix.entries[mid].key < key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, lo < len(ix.entries) && ix.entries[lo].key == key
}

// Get returns the value stored under key and whether it was found.
func (ix *Index[V]) Get(key string) (V, bool) {
	if i, ok := ix.search(key); ok {
		return ix.entries[i].val, true
	}
	var zero V
	return zero, false
}

// Set stores val under key. If the key already exists its value is
// replaced, which gives "last write wins" semantics.
func (ix *Index[V]) Set(key string, val V) {
	i, ok := ix.search(key)
	if ok {
		ix.entries[i].val = val
		return
	}
	// Grow by one and shift the tail right to open a slot at i.
	ix.entries = append(ix.entries, entry[V]{})
	copy(ix.entries[i+1:], ix.entries[i:])
	ix.entries[i] = entry[V]{key: key, val: val}
}

// Delete removes key and reports whether it was present.
func (ix *Index[V]) Delete(key string) bool {
	i, ok := ix.search(key)
	if !ok {
		return false
	}
	copy(ix.entries[i:], ix.entries[i+1:])
	ix.entries[len(ix.entries)-1] = entry[V]{} // drop reference for the GC
	ix.entries = ix.entries[:len(ix.entries)-1]
	return true
}

// Len returns the number of keys in the index.
func (ix *Index[V]) Len() int {
	return len(ix.entries)
}

// Clear removes every key.
func (ix *Index[V]) Clear() {
	ix.entries = nil
}

// Range calls fn for each key k with start <= k <= end, in ascending order.
// An empty start or end means that side of the range is unbounded.
// Iteration stops early if fn returns false. fn must not modify the index.
func (ix *Index[V]) Range(start, end string, fn func(key string, val V) bool) {
	i := 0
	if start != "" {
		i, _ = ix.search(start)
	}
	for ; i < len(ix.entries); i++ {
		e := ix.entries[i]
		if end != "" && e.key > end {
			return
		}
		if !fn(e.key, e.val) {
			return
		}
	}
}

// Each calls fn for every key in ascending order.
func (ix *Index[V]) Each(fn func(key string, val V) bool) {
	ix.Range("", "", fn)
}

// Clone returns an independent copy of the index. cloneVal is applied to
// each value so that callers can deep-copy mutable values; pass nil to copy
// values as-is.
func (ix *Index[V]) Clone(cloneVal func(V) V) *Index[V] {
	out := &Index[V]{entries: make([]entry[V], len(ix.entries))}
	for i, e := range ix.entries {
		if cloneVal != nil {
			e.val = cloneVal(e.val)
		}
		out.entries[i] = e
	}
	return out
}
