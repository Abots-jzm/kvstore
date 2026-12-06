package store

import (
	"errors"
	"fmt"
	"strconv"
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

	case "PEXPIREAT":
		if len(args) != 2 {
			return errMalformed
		}
		deadline, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return errMalformed
		}
		if v, ok := s.lookup(args[0], r.At); ok {
			v.expireAt = deadline
		}

	default:
		return fmt.Errorf("%w: unknown operation %q", errMalformed, r.Args[0])
	}
	return nil
}
