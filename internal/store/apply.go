package store

import (
	"errors"
	"fmt"
)

// errMalformed is returned by apply for a record it cannot interpret. This
// only happens when replaying a damaged log; such records are skipped.
var errMalformed = errors.New("malformed log record")

// apply performs the mutation described by r on the in-memory index.
//
// apply is the only code that changes s.data (apart from lazy expiry and
// transaction rollback), and it is used both for live commands and for
// replaying the log. Expiry checks use the record's own timestamp so replay
// sees keys exactly as they were when the command originally ran.
func (s *Store) apply(r record) error {
	args := r.Args[1:]
	switch r.Args[0] {
	case "SET":
		if len(args) != 2 {
			return errMalformed
		}
		s.data.Set(args[0], &value{kind: kindString, str: args[1]})

	case "MSET":
		if len(args) == 0 || len(args)%2 != 0 {
			return errMalformed
		}
		for i := 0; i < len(args); i += 2 {
			s.data.Set(args[i], &value{kind: kindString, str: args[i+1]})
		}

	case "DEL":
		for _, k := range args {
			s.data.Delete(k)
		}

	default:
		return fmt.Errorf("%w: unknown operation %q", errMalformed, r.Args[0])
	}
	return nil
}
