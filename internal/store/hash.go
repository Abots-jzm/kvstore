package store

// HSet sets field in the hash stored at key, creating the hash if needed.
// It returns true if the field is new and false if it was overwritten.
func (s *Store) HSet(key, field, val string) (bool, error) {
	v, ok, err := s.lookupKind(key, kindHash)
	if err != nil {
		return false, err
	}
	isNew := true
	if ok {
		_, exists := v.hash.Get(field)
		isNew = !exists
	}
	return isNew, s.exec("HSET", key, field, val)
}

// HGet returns the value of field in the hash stored at key, and false if
// the key or field does not exist.
func (s *Store) HGet(key, field string) (string, bool, error) {
	v, ok, err := s.lookupKind(key, kindHash)
	if !ok || err != nil {
		return "", false, err
	}
	val, found := v.hash.Get(field)
	return val, found, nil
}

// HGetAll returns every field and value of the hash at key as a flat list
// (field1, value1, field2, value2, ...), ordered by field name.
func (s *Store) HGetAll(key string) ([]string, error) {
	v, ok, err := s.lookupKind(key, kindHash)
	if !ok || err != nil {
		return nil, err
	}
	out := make([]string, 0, 2*v.hash.Len())
	v.hash.Each(func(field, val string) bool {
		out = append(out, field, val)
		return true
	})
	return out, nil
}
