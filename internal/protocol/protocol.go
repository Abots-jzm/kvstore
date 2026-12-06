// Package protocol splits command lines into tokens and encodes tokens back
// into a line. The same format is used for user input on STDIN and for
// records in the append-only log, so anything a user can type can be stored
// and replayed exactly.
//
// Tokens are separated by spaces or tabs. A token wrapped in double quotes
// may contain spaces and Go-style escapes (\" \\ \n ...), and "" is an empty
// token. Unquoted tokens are taken literally.
package protocol

import (
	"errors"
	"strconv"
	"strings"
)

// ErrUnterminatedQuote is returned when a quoted token has no closing quote.
var ErrUnterminatedQuote = errors.New("unterminated quoted string")

// ErrBadQuote is returned when a closing quote is followed by a non-space
// character, or the quoted text contains an invalid escape sequence.
var ErrBadQuote = errors.New("invalid quoted string")

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// Split breaks line into tokens.
func Split(line string) ([]string, error) {
	var tokens []string
	i := 0
	for {
		// Skip separators between tokens.
		for i < len(line) && isSpace(line[i]) {
			i++
		}
		if i >= len(line) {
			return tokens, nil
		}

		if line[i] != '"' {
			start := i
			for i < len(line) && !isSpace(line[i]) {
				i++
			}
			tokens = append(tokens, line[start:i])
			continue
		}

		// Quoted token: find the closing quote, skipping escaped characters.
		start := i
		i++
		for i < len(line) && line[i] != '"' {
			if line[i] == '\\' {
				i++ // skip the escaped character
			}
			i++
		}
		if i >= len(line) {
			return nil, ErrUnterminatedQuote
		}
		i++ // past the closing quote
		if i < len(line) && !isSpace(line[i]) {
			return nil, ErrBadQuote
		}
		tok, err := strconv.Unquote(line[start:i])
		if err != nil {
			return nil, ErrBadQuote
		}
		tokens = append(tokens, tok)
	}
}

// Join encodes tokens into a single line such that Split(Join(t)) returns t.
// Every token is quoted, so it is safe for empty strings, spaces, quotes and
// newlines.
func Join(tokens []string) string {
	var b strings.Builder
	for i, t := range tokens {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.Quote(t))
	}
	return b.String()
}
