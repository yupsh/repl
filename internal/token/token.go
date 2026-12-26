// Package token cuts an input line into the words of each program.
package token

import (
	"strings"

	"github.com/yupsh/repl/internal/constants"
)

// Line is one line of input.
type Line string

// Token is one word. IsQuoted is true if a part of it has a quote or a backslash. The
// shell does not expand such a word.
type Token struct {
	Text     string
	IsQuoted bool
}

// Segment is the words of one program.
type Segment []Token

// Parse returns the words of a line, for each program of its pipeline. The rules are
// those of a POSIX shell:
//
//   - Q1: Spaces and tabs separate the words, and "|" separates the programs. A program
//     without words is an empty segment.
//   - Q2: In single quotes each character stands for itself.
//   - Q3: In double quotes a backslash quotes the characters ", \, $ and `. Before any
//     other character it stands for itself.
//   - Q4: Without quotes a backslash quotes each character.
//   - Q5: A line that ends in a quote or after a backslash fails with
//     ErrUnterminatedQuote.
func Parse(line Line) ([]Segment, error) {
	t := &tokenizer{}
	for _, ch := range string(line) {
		t.feed(ch)
	}
	if t.quote != 0 || t.isEscaped {
		return nil, constants.ErrUnterminatedQuote
	}
	t.endSegment()
	return t.segments, nil
}

const (
	singleQuote = '\''
	doubleQuote = '"'
	backslash   = '\\'
)

// tokenizer is the state between two characters. It has a pointer receiver, because
// it collects the words.
type tokenizer struct {
	text     strings.Builder
	segments []Segment
	current  Segment
	// quote is the quote that is open, or 0.
	quote     rune
	hasToken  bool
	isQuoted  bool
	isEscaped bool
}

// feed reads one character.
func (t *tokenizer) feed(ch rune) {
	switch {
	case t.isEscaped:
		t.escaped(ch)
	case t.quote != 0:
		t.quoted(ch)
	default:
		t.bare(ch)
	}
}

// add adds a character to the word.
func (t *tokenizer) add(ch rune) {
	_, _ = t.text.WriteRune(ch)
	t.hasToken = true
}

// escaped reads the character after a backslash.
func (t *tokenizer) escaped(ch rune) {
	if t.quote == doubleQuote && !strings.ContainsRune("\"\\$`", ch) {
		t.add(backslash)
	}
	t.add(ch)
	t.isEscaped = false
}

// quoted reads a character in quotes.
func (t *tokenizer) quoted(ch rune) {
	switch {
	case ch == t.quote:
		t.quote = 0
	case ch == backslash && t.quote == doubleQuote:
		t.isEscaped = true
	default:
		t.add(ch)
	}
}

// bare reads a character without quotes.
func (t *tokenizer) bare(ch rune) {
	switch ch {
	case singleQuote, doubleQuote:
		t.quote, t.hasToken, t.isQuoted = ch, true, true
	case backslash:
		t.isEscaped, t.isQuoted = true, true
	case ' ', '\t':
		t.endToken()
	case '|':
		t.endSegment()
	default:
		t.add(ch)
	}
}

// endToken ends the word, if there is one.
func (t *tokenizer) endToken() {
	if t.hasToken {
		t.current = append(t.current, Token{Text: t.text.String(), IsQuoted: t.isQuoted})
	}
	t.text.Reset()
	t.hasToken, t.isQuoted = false, false
}

// endSegment ends the words of a program.
func (t *tokenizer) endSegment() {
	t.endToken()
	t.segments = append(t.segments, t.current)
	t.current = nil
}
