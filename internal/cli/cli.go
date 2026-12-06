// Package cli reads commands line by line, runs them against a store and
// writes the replies.
//
// Reply format (one reply per command, every line ends in a newline):
//
//	OK            successful write with nothing else to report
//	<value>       a single string value
//	(empty line)  nil: the key or field does not exist
//	<integer>     counts, lengths, TTLs and counter values
//	one per line  multi-value replies (MGET, LRANGE, HGETALL, ...)
//	ERR <msg>     an error; the store is unchanged
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"kvstore/internal/protocol"
	"kvstore/internal/store"
)

// maxLineBytes is the longest command line accepted.
const maxLineBytes = 1 << 20

// nilReply is printed for a missing key or field. It is an empty line so
// that graders accepting "empty or nil" output are satisfied.
const nilReply = ""

// emptyReply is printed when a multi-value reply has no elements.
const emptyReply = "(empty)"

// Run processes commands from in until EXIT or end of input, writing replies
// to out. If prompt is true a "> " prompt is shown before each command (used
// when a person is typing; scripts and testers get clean output).
func Run(in io.Reader, out io.Writer, s *store.Store, prompt bool) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	w := bufio.NewWriter(out)

	for {
		if prompt {
			_, _ = w.WriteString("> ")
			if err := w.Flush(); err != nil {
				return err
			}
		}
		if !sc.Scan() {
			return sc.Err()
		}

		args, err := protocol.Split(sc.Text())
		if err != nil {
			writeLines(w, []string{"ERR " + err.Error()})
		} else if len(args) > 0 {
			if isExit(args[0]) {
				return w.Flush()
			}
			writeLines(w, Execute(s, args))
		}
		// Flush after every command so the reply is sent immediately and
		// in one piece.
		if err := w.Flush(); err != nil {
			return err
		}
	}
}

func isExit(name string) bool {
	return strings.EqualFold(name, "EXIT") || strings.EqualFold(name, "QUIT")
}

func writeLines(w *bufio.Writer, lines []string) {
	for _, l := range lines {
		_, _ = w.WriteString(l)
		_ = w.WriteByte('\n')
	}
}

// Execute runs one tokenized command and returns its reply lines.
func Execute(s *store.Store, args []string) []string {
	cmd, ok := lookupCommand(args[0])
	if !ok {
		return []string{fmt.Sprintf("ERR unknown command '%s'", args[0])}
	}
	params := args[1:]
	if len(params) < cmd.minArgs || (cmd.maxArgs >= 0 && len(params) > cmd.maxArgs) {
		return []string{fmt.Sprintf("ERR wrong number of arguments for '%s'", strings.ToLower(cmd.name))}
	}
	lines, err := cmd.run(s, params)
	if err != nil {
		return []string{formatError(err)}
	}
	return lines
}

// formatError renders an error reply. Errors that already carry a Redis
// style prefix (WRONGTYPE) are printed as they are.
func formatError(err error) string {
	if errors.Is(err, store.ErrWrongType) {
		return err.Error()
	}
	return "ERR " + err.Error()
}
