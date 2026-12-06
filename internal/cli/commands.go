package cli

import (
	"errors"
	"strconv"
	"strings"

	"kvstore/internal/store"
)

// command describes one CLI command: its name, how many arguments it takes
// (maxArgs < 0 means no upper limit) and the function that runs it.
type command struct {
	name    string
	minArgs int
	maxArgs int
	run     func(s *store.Store, args []string) ([]string, error)
}

// commands is the command table. It is a plain slice searched linearly; with
// a couple of dozen entries this is as fast as anything else, and it avoids
// the built-in map type.
var commands = []command{
	{"SET", 2, 2, cmdSet},
	{"GET", 1, 1, cmdGet},
	{"DEL", 1, -1, cmdDel},
	{"EXISTS", 1, -1, cmdExists},
	{"MSET", 2, -1, cmdMSet},
	{"MGET", 1, -1, cmdMGet},
	{"EXPIRE", 2, 2, cmdExpire},
	{"TTL", 1, 1, cmdTTL},
	{"RANGE", 2, 2, cmdRange},
	{"BEGIN", 0, 0, cmdBegin},
	{"COMMIT", 0, 0, cmdCommit},
	{"ABORT", 0, 0, cmdAbort},
	{"HSET", 3, 3, cmdHSet},
	{"HGET", 2, 2, cmdHGet},
	{"HGETALL", 1, 1, cmdHGetAll},
	{"LPUSH", 2, -1, cmdLPush},
	{"RPUSH", 2, -1, cmdRPush},
	{"LPOP", 1, 1, cmdLPop},
	{"RPOP", 1, 1, cmdRPop},
	{"LRANGE", 3, 3, cmdLRange},
	{"INCR", 1, 1, cmdIncr},
	{"DECR", 1, 1, cmdDecr},
	{"FLUSHDB", 0, 0, cmdFlushDB},
}

// lookupCommand finds a command by name, ignoring case.
func lookupCommand(name string) (command, bool) {
	for _, c := range commands {
		if strings.EqualFold(c.name, name) {
			return c, true
		}
	}
	return command{}, false
}

// Reply helpers.

func okReply() ([]string, error) { return []string{"OK"}, nil }

func integer(n int64) []string { return []string{strconv.FormatInt(n, 10)} }

func boolInt(b bool) []string {
	if b {
		return integer(1)
	}
	return integer(0)
}

// optional renders a value that may be missing.
func optional(v string, found bool) []string {
	if !found {
		return []string{nilReply}
	}
	return []string{v}
}

// list renders a multi-value reply.
func list(vals []string) []string {
	if len(vals) == 0 {
		return []string{emptyReply}
	}
	return vals
}

func parseInt(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, store.ErrNotInteger
	}
	return n, nil
}

// Basic commands.

func cmdSet(s *store.Store, a []string) ([]string, error) {
	if err := s.Set(a[0], a[1]); err != nil {
		return nil, err
	}
	return okReply()
}

func cmdGet(s *store.Store, a []string) ([]string, error) {
	v, found, err := s.Get(a[0])
	if err != nil {
		return nil, err
	}
	return optional(v, found), nil
}

func cmdDel(s *store.Store, a []string) ([]string, error) {
	n, err := s.Del(a...)
	if err != nil {
		return nil, err
	}
	return integer(int64(n)), nil
}

func cmdExists(s *store.Store, a []string) ([]string, error) {
	return integer(int64(s.Exists(a...))), nil
}

// Multi-key commands.

func cmdMSet(s *store.Store, a []string) ([]string, error) {
	if len(a)%2 != 0 {
		return nil, errors.New("MSET requires key/value pairs")
	}
	if err := s.MSet(a...); err != nil {
		return nil, err
	}
	return okReply()
}

// cmdMGet prints one line per requested key; keys that are missing or hold
// a non-string value print as nil, as in Redis.
func cmdMGet(s *store.Store, a []string) ([]string, error) {
	out := make([]string, len(a))
	for i, k := range a {
		v, found, err := s.Get(k)
		out[i] = optional(v, found && err == nil)[0]
	}
	return out, nil
}

// Expiration.

func cmdExpire(s *store.Store, a []string) ([]string, error) {
	secs, err := parseInt(a[1])
	if err != nil {
		return nil, err
	}
	set, err := s.Expire(a[0], secs)
	if err != nil {
		return nil, err
	}
	return boolInt(set), nil
}

func cmdTTL(s *store.Store, a []string) ([]string, error) {
	return integer(s.TTL(a[0])), nil
}

// cmdRange prints the matching keys, one per line, followed by END.
func cmdRange(s *store.Store, a []string) ([]string, error) {
	return append(s.Range(a[0], a[1]), "END"), nil
}

// Transactions.

func cmdBegin(s *store.Store, _ []string) ([]string, error) {
	if err := s.Begin(); err != nil {
		return nil, err
	}
	return okReply()
}

func cmdCommit(s *store.Store, _ []string) ([]string, error) {
	if err := s.Commit(); err != nil {
		return nil, err
	}
	return okReply()
}

func cmdAbort(s *store.Store, _ []string) ([]string, error) {
	if err := s.Abort(); err != nil {
		return nil, err
	}
	return okReply()
}

// Hashes.

func cmdHSet(s *store.Store, a []string) ([]string, error) {
	isNew, err := s.HSet(a[0], a[1], a[2])
	if err != nil {
		return nil, err
	}
	return boolInt(isNew), nil
}

func cmdHGet(s *store.Store, a []string) ([]string, error) {
	v, found, err := s.HGet(a[0], a[1])
	if err != nil {
		return nil, err
	}
	return optional(v, found), nil
}

// cmdHGetAll prints field and value on alternating lines.
func cmdHGetAll(s *store.Store, a []string) ([]string, error) {
	pairs, err := s.HGetAll(a[0])
	if err != nil {
		return nil, err
	}
	return list(pairs), nil
}

// Lists.

func cmdLPush(s *store.Store, a []string) ([]string, error) {
	n, err := s.LPush(a[0], a[1:]...)
	if err != nil {
		return nil, err
	}
	return integer(int64(n)), nil
}

func cmdRPush(s *store.Store, a []string) ([]string, error) {
	n, err := s.RPush(a[0], a[1:]...)
	if err != nil {
		return nil, err
	}
	return integer(int64(n)), nil
}

func cmdLPop(s *store.Store, a []string) ([]string, error) {
	v, found, err := s.LPop(a[0])
	if err != nil {
		return nil, err
	}
	return optional(v, found), nil
}

func cmdRPop(s *store.Store, a []string) ([]string, error) {
	v, found, err := s.RPop(a[0])
	if err != nil {
		return nil, err
	}
	return optional(v, found), nil
}

func cmdLRange(s *store.Store, a []string) ([]string, error) {
	start, err := parseInt(a[1])
	if err != nil {
		return nil, err
	}
	stop, err := parseInt(a[2])
	if err != nil {
		return nil, err
	}
	vals, err := s.LRange(a[0], int(start), int(stop))
	if err != nil {
		return nil, err
	}
	return list(vals), nil
}

// Counters.

func cmdIncr(s *store.Store, a []string) ([]string, error) {
	n, err := s.Incr(a[0])
	if err != nil {
		return nil, err
	}
	return integer(n), nil
}

func cmdDecr(s *store.Store, a []string) ([]string, error) {
	n, err := s.Decr(a[0])
	if err != nil {
		return nil, err
	}
	return integer(n), nil
}

// Management.

func cmdFlushDB(s *store.Store, _ []string) ([]string, error) {
	if err := s.FlushDB(); err != nil {
		return nil, err
	}
	return okReply()
}
