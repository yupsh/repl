package token_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/yupsh/repl/internal/constants"
	"github.com/yupsh/repl/internal/token"
)

func TestParse(t *testing.T) {
	plain := func(text string) token.Token { return token.Token{Text: text} }
	quoted := func(text string) token.Token { return token.Token{Text: text, IsQuoted: true} }
	for _, tt := range []struct {
		line token.Line
		want []token.Segment
	}{
		{line: "", want: []token.Segment{nil}},
		{line: " a \t b ", want: []token.Segment{{plain("a"), plain("b")}}},
		{line: "a|b | c", want: []token.Segment{{plain("a")}, {plain("b")}, {plain("c")}}},
		{line: "a |", want: []token.Segment{{plain("a")}, nil}},
		{line: `'a "|\' b`, want: []token.Segment{{quoted(`a "|\`), plain("b")}}},
		{line: `"a '| b"c d`, want: []token.Segment{{quoted(`a '| bc`), plain("d")}}},
		{line: "\"\\\"\\\\\\$\\`\\n\"", want: []token.Segment{{quoted("\"\\$`\\n")}}},
		{line: `a\ \|\'\n b`, want: []token.Segment{{quoted(`a |'n`), plain("b")}}},
		{line: `'' ""`, want: []token.Segment{{quoted(""), quoted("")}}},
		{line: "é|☃", want: []token.Segment{{plain("é")}, {plain("☃")}}},
	} {
		got, err := token.Parse(tt.line)
		if err != nil || !slices.EqualFunc(got, tt.want, slices.Equal) {
			t.Errorf("%q: got %+v, %v", tt.line, got, err)
		}
	}
}

func TestParse_Unterminated(t *testing.T) {
	for _, line := range []token.Line{`a "b`, `a 'b`, `a \`, `"a\`, `'a\"`} {
		if got, err := token.Parse(line); !errors.Is(err, constants.ErrUnterminatedQuote) {
			t.Errorf("%q: got %+v, %v", line, got, err)
		}
	}
}

// FuzzParse checks that a word in single quotes stays as it is.
func FuzzParse(f *testing.F) {
	for _, text := range []string{"", "a b", `\"|$`, "é"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		_, _ = token.Parse(token.Line(text))
		text = string([]rune(text))
		if slices.Contains([]rune(text), '\'') {
			return
		}
		got, err := token.Parse(token.Line("'" + text + "'"))
		want := []token.Segment{{{Text: text, IsQuoted: true}}}
		if err != nil || !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("%q: got %+v, %v", text, got, err)
		}
	})
}
