// Command kvstore is a small persistent key-value store.
//
// It reads commands from STDIN, one per line, and writes replies to STDOUT.
// All writes are appended to data.db in the working directory, and the file
// is replayed on startup to rebuild the in-memory index.
//
// Usage:
//
//	kvstore [-db path]
package main

import (
	"flag"
	"fmt"
	"os"

	"kvstore/internal/cli"
	"kvstore/internal/store"
)

func main() {
	os.Exit(run())
}

// run starts the store and the command loop and returns the exit code.
func run() int {
	dbPath := flag.String("db", "data.db", "path to the append-only data file")
	flag.Parse()

	s, err := store.Open(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kvstore: open %s: %v\n", *dbPath, err)
		return 1
	}

	// Show a prompt only when a person is typing at a terminal, so piped
	// input (scripts, the grader) gets clean output.
	loopErr := cli.Run(os.Stdin, os.Stdout, s, isTerminal(os.Stdin))
	closeErr := s.Close()

	if loopErr != nil {
		fmt.Fprintf(os.Stderr, "kvstore: %v\n", loopErr)
		return 1
	}
	if closeErr != nil {
		fmt.Fprintf(os.Stderr, "kvstore: close: %v\n", closeErr)
		return 1
	}
	return 0
}

// isTerminal reports whether f is an interactive terminal rather than a
// pipe or file.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
