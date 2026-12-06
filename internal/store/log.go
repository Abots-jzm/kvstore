package store

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"kvstore/internal/protocol"
)

// Markers that bracket a committed transaction in the log. A transaction is
// written with a single write call, but if the process dies part-way through
// that write the end marker will be missing and replay skips the whole block,
// so a transaction is applied either fully or not at all.
const (
	txBeginMarker = "TXBEGIN"
	txEndMarker   = "TXEND"
)

// record is one mutation in the log: the time it happened (unix ms) and the
// operation with its arguments, e.g. {At: 1700000000000, Args: ["SET","k","v"]}.
//
// The timestamp lets replay evaluate key expiry exactly as it was when the
// operation originally ran, so the rebuilt state matches the original.
type record struct {
	At   int64
	Args []string
}

// encode renders r as one log line (without the trailing newline):
// the timestamp followed by the quoted arguments.
func (r record) encode() string {
	return strconv.FormatInt(r.At, 10) + " " + protocol.Join(r.Args)
}

// decodeRecord parses a line written by encode.
func decodeRecord(line string) (record, error) {
	tsText, rest, ok := strings.Cut(line, " ")
	if !ok {
		return record{}, errors.New("missing timestamp")
	}
	at, err := strconv.ParseInt(tsText, 10, 64)
	if err != nil {
		return record{}, fmt.Errorf("bad timestamp: %w", err)
	}
	args, err := protocol.Split(rest)
	if err != nil {
		return record{}, err
	}
	if len(args) == 0 {
		return record{}, errors.New("empty record")
	}
	return record{At: at, Args: args}, nil
}

// appendLog is the append-only data file. Every write goes to the end of the
// file and is flushed to disk (fsync) before the caller continues.
type appendLog struct {
	f *os.File
}

// openLog opens (creating if needed) the log file at path for appending.
func openLog(path string) (*appendLog, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &appendLog{f: f}, nil
}

// replay reads the log from the beginning and calls apply for every record,
// in order. Records inside a transaction block are only applied once the
// block's end marker has been read. A torn final line (no newline, left by a
// crash mid-write) and lines that fail to parse are skipped.
func (l *appendLog) replay(apply func(record)) error {
	if _, err := l.f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	r := bufio.NewReader(l.f)

	var pending []record // records of an open transaction block
	inTx := false
	for {
		line, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			// Anything left without a newline is an incomplete write.
			return nil
		}
		if err != nil {
			return err
		}

		rec, decErr := decodeRecord(strings.TrimRight(line, "\r\n"))
		if decErr != nil {
			continue // corrupt line: skip it
		}

		switch rec.Args[0] {
		case txBeginMarker:
			inTx, pending = true, nil
		case txEndMarker:
			for _, p := range pending {
				apply(p)
			}
			inTx, pending = false, nil
		default:
			if inTx {
				pending = append(pending, rec)
			} else {
				apply(rec)
			}
		}
	}
}

// append writes records to the end of the log and syncs them to disk. When
// tx is true they are wrapped in transaction markers. All lines go out in a
// single write call.
func (l *appendLog) append(tx bool, recs ...record) error {
	if len(recs) == 0 {
		return nil
	}
	var b strings.Builder
	if tx {
		b.WriteString(record{At: recs[0].At, Args: []string{txBeginMarker}}.encode())
		b.WriteByte('\n')
	}
	for _, r := range recs {
		b.WriteString(r.encode())
		b.WriteByte('\n')
	}
	if tx {
		b.WriteString(record{At: recs[len(recs)-1].At, Args: []string{txEndMarker}}.encode())
		b.WriteByte('\n')
	}

	if _, err := l.f.WriteString(b.String()); err != nil {
		return err
	}
	return l.f.Sync()
}

// close closes the underlying file.
func (l *appendLog) close() error {
	return l.f.Close()
}
