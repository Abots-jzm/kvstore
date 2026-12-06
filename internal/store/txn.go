package store

// txState holds an open transaction.
//
// Commands inside a transaction are applied to the live index immediately,
// so later reads in the same transaction see them ("read your writes"), but
// their log records are held in pending instead of being written. Commit
// writes all pending records to the log as one block; Abort throws them away
// and restores the snapshot taken at Begin.
type txState struct {
	snapshot *valueIndex // deep copy of the index taken at Begin
	pending  []record    // records to write on Commit
}

// Begin starts a transaction. Nested transactions are not supported.
func (s *Store) Begin() error {
	if s.tx != nil {
		return ErrTxActive
	}
	s.tx = &txState{snapshot: s.data.Clone((*value).clone)}
	return nil
}

// Commit writes every change made since Begin to the log and ends the
// transaction. The changes are already visible in memory.
func (s *Store) Commit() error {
	if s.tx == nil {
		return ErrNoTx
	}
	tx := s.tx
	if s.log != nil {
		if err := s.log.append(true, tx.pending...); err != nil {
			// Nothing reached the log, so undo the in-memory changes too.
			s.data = tx.snapshot
			s.tx = nil
			return err
		}
	}
	s.tx = nil
	return nil
}

// Abort discards every change made since Begin and ends the transaction.
func (s *Store) Abort() error {
	if s.tx == nil {
		return ErrNoTx
	}
	s.data = s.tx.snapshot
	s.tx = nil
	return nil
}

// InTx reports whether a transaction is open.
func (s *Store) InTx() bool {
	return s.tx != nil
}
