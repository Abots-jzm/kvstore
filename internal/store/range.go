package store

// Range returns the keys k with start <= k <= end in lexicographic order.
// An empty start or end leaves that side of the range open. Keys of every
// type are included; expired keys are skipped (and removed).
func (s *Store) Range(start, end string) []string {
	at := s.nowMS()
	var keys, expired []string
	s.data.Range(start, end, func(k string, v *value) bool {
		if v.expired(at) {
			expired = append(expired, k)
		} else {
			keys = append(keys, k)
		}
		return true
	})
	// The index must not be modified while it is being iterated, so
	// expired keys are removed afterwards.
	for _, k := range expired {
		s.data.Delete(k)
	}
	return keys
}
