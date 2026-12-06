package cli

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kvstore/internal/store"
)

// session runs a script of commands through Run and returns the output
// lines. Each script line is one command.
func session(t *testing.T, s *store.Store, script ...string) []string {
	t.Helper()
	var out strings.Builder
	in := strings.NewReader(strings.Join(script, "\n") + "\n")
	if err := Run(in, &out, s, false); err != nil {
		t.Fatalf("Run: %v", err)
	}
	text := strings.TrimSuffix(out.String(), "\n")
	if text == "" && out.Len() == 0 {
		return nil
	}
	return strings.Split(text, "\n")
}

// expect compares output lines with the expected lines.
func expect(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("output mismatch\n got: %q\nwant: %q", got, want)
	}
}

func TestBasicCommands(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s,
		"SET key1 value1",
		"GET key1",
		"SET key1 value2",
		"GET key1",
		"GET doesnotexist",
		"EXISTS key1",
		"DEL key1",
		"EXISTS key1",
		"GET key1",
	)
	expect(t, got, "OK", "value1", "OK", "value2", "", "1", "1", "0", "")
}

func TestCaseInsensitiveCommands(t *testing.T) {
	s := store.NewMemory()
	expect(t, session(t, s, "set k v", "Get k"), "OK", "v")
}

func TestMSetMGet(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s, "MSET a 1 b 2 x 3", "MGET b a z")
	expect(t, got, "OK", "2", "1", "")
}

func TestRangeCommand(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s,
		"FLUSHDB",
		"MSET a 1 b 2 c 3 d 4 e 5",
		"RANGE b d",
		`RANGE "" c`,
		`RANGE d ""`,
		"RANGE x z",
	)
	expect(t, got,
		"OK", "OK",
		"b", "c", "d", "END",
		"a", "b", "c", "END",
		"d", "e", "END",
		"END",
	)
}

func TestTTLCommands(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := store.NewMemory(store.WithClock(func() time.Time { return now }))

	expect(t, session(t, s, "SET k v", "TTL k", "EXPIRE k 1", "TTL k", "GET k"),
		"OK", "-1", "1", "1", "v")

	now = now.Add(1100 * time.Millisecond)
	expect(t, session(t, s, "GET k", "TTL k", "EXPIRE k 5"), "", "-2", "0")
}

func TestTransactionCommands(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s,
		"BEGIN", "SET t1 v1", "GET t1", "ABORT", "GET t1",
		"BEGIN", "SET t2 v2", "COMMIT", "GET t2",
		"COMMIT",
	)
	expect(t, got,
		"OK", "OK", "v1", "OK", "",
		"OK", "OK", "OK", "v2",
		"ERR no transaction in progress",
	)
}

func TestHashCommands(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s,
		"HSET h field1 hashval1",
		"HSET h field2 hashval2",
		"HGET h field1",
		"HGET h nope",
		"HGETALL h",
		"HGETALL missing",
	)
	expect(t, got, "1", "1", "hashval1", "", "field1", "hashval1", "field2", "hashval2", "(empty)")
}

func TestListCommands(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s,
		"LPUSH l item1",
		"RPUSH l item2",
		"LPUSH l item3",
		"LRANGE l 0 -1",
		"LPOP l",
		"RPOP l",
		"LRANGE l 0 -1",
		"LPOP missing",
	)
	expect(t, got, "1", "2", "3", "item3", "item1", "item2", "item3", "item2", "item1", "")
}

func TestCounterCommands(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s, "INCR n", "INCR n", "DECR n", "SET w abc", "INCR w")
	expect(t, got, "1", "2", "1", "OK", "ERR value is not an integer or out of range")
}

func TestFlushDBCommand(t *testing.T) {
	s := store.NewMemory()
	expect(t, session(t, s, "SET a 1", "SET b 2", "FLUSHDB", "GET a", "RANGE \"\" \"\""),
		"OK", "OK", "OK", "", "END")
}

func TestErrors(t *testing.T) {
	s := store.NewMemory()
	got := session(t, s,
		"BOGUS",
		"SET onlykey",
		"MSET a 1 b",
		"EXPIRE k abc",
		`SET k "unterminated`,
		"HSET h f v",
		"GET h",
	)
	expect(t, got,
		"ERR unknown command 'BOGUS'",
		"ERR wrong number of arguments for 'set'",
		"ERR MSET requires key/value pairs",
		"ERR value is not an integer or out of range",
		"ERR unterminated quoted string",
		"1",
		"WRONGTYPE Operation against a key holding the wrong kind of value",
	)
}

func TestBlankLinesAndExit(t *testing.T) {
	s := store.NewMemory()
	// Blank lines produce no output; nothing after EXIT is run.
	expect(t, session(t, s, "", "SET a 1", "   ", "EXIT", "SET b 2"), "OK")
	if n := s.Exists("b"); n != 0 {
		t.Error("command after EXIT was executed")
	}
}

func TestQuotedValues(t *testing.T) {
	s := store.NewMemory()
	expect(t, session(t, s, `SET greeting "hello world"`, "GET greeting"), "OK", "hello world")
}

func TestPromptMode(t *testing.T) {
	s := store.NewMemory()
	var out strings.Builder
	if err := Run(strings.NewReader("SET a 1\n"), &out, s, true); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "> OK\n> " {
		t.Errorf("prompt output = %q", got)
	}
}

func TestPersistenceAcrossSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")

	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	session(t, s, "SET k persisted", "BEGIN", "SET t committed", "COMMIT", "BEGIN", "SET u lost")
	_ = s.Close()

	s, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	expect(t, session(t, s, "GET k", "GET t", "GET u"), "persisted", "committed", "")
}
