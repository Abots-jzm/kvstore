package protocol

import (
	"errors"
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	tests := []struct {
		line string
		want []string
	}{
		{"SET key value", []string{"SET", "key", "value"}},
		{"  GET   key  ", []string{"GET", "key"}},
		{"GET key\r", []string{"GET", "key"}},
		{"\tSET\tk\tv", []string{"SET", "k", "v"}},
		{`RANGE "" c`, []string{"RANGE", "", "c"}},
		{`RANGE d ""`, []string{"RANGE", "d", ""}},
		{`SET greeting "hello world"`, []string{"SET", "greeting", "hello world"}},
		{`SET q "say \"hi\""`, []string{"SET", "q", `say "hi"`}},
		{`SET k va"lue`, []string{"SET", "k", `va"lue`}},
		{"", nil},
		{"   ", nil},
	}
	for _, tt := range tests {
		got, err := Split(tt.line)
		if err != nil {
			t.Errorf("Split(%q) error: %v", tt.line, err)
			continue
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Split(%q) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

func TestSplitErrors(t *testing.T) {
	tests := []struct {
		line string
		want error
	}{
		{`SET k "unterminated`, ErrUnterminatedQuote},
		{`SET k "ends with backslash\"`, ErrUnterminatedQuote},
		{`SET k "a"b`, ErrBadQuote},
		{`SET k "\q"`, ErrBadQuote},
	}
	for _, tt := range tests {
		if _, err := Split(tt.line); !errors.Is(err, tt.want) {
			t.Errorf("Split(%q) error = %v, want %v", tt.line, err, tt.want)
		}
	}
}

func TestJoinRoundTrip(t *testing.T) {
	cases := [][]string{
		{"SET", "k", "v"},
		{"SET", "", ""},
		{"SET", "with space", "tab\there"},
		{"SET", `quote"s`, `back\slash`},
		{"SET", "new\nline", "ünïcödé"},
	}
	for _, tokens := range cases {
		got, err := Split(Join(tokens))
		if err != nil {
			t.Errorf("Split(Join(%q)) error: %v", tokens, err)
			continue
		}
		if !slices.Equal(got, tokens) {
			t.Errorf("round trip of %q gave %q", tokens, got)
		}
	}
}
