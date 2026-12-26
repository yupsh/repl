package console

import (
	"bytes"
	"io"

	"golang.org/x/term"
)

// Raw switches the terminal to the raw mode. The result switches it back.
type Raw func() (restore func(), err error)

// Terminal reads lines from a terminal, with editing and a history. The terminal is in
// the raw mode only while the user edits a line. Outside of it, Ctrl-C is a signal that
// can stop a program.
type Terminal struct {
	editor *term.Terminal
	raw    Raw
}

// NewTerminal returns a terminal that reads in and shows the line on out.
func NewTerminal(in io.Reader, out io.Writer, raw Raw) Terminal {
	return Terminal{editor: term.NewTerminal(screen{Reader: &keys{in: in}, Writer: out}, Prompt), raw: raw}
}

// ReadLine returns the line that the user enters, or [io.EOF] after Ctrl-D in an empty
// line. Ctrl-C drops the line, and the result is an empty one.
func (t Terminal) ReadLine() (string, error) {
	restore, err := t.raw()
	if err != nil {
		return "", err
	}
	defer restore()
	return t.editor.ReadLine()
}

// screen is the two directions of a terminal.
type screen struct {
	io.Reader
	io.Writer
}

// The keys that the editor of the terminal knows.
const (
	ctrlC = "\x03"
	// dropLine is End, Ctrl-U and Enter: go to the end, delete the line, enter it.
	dropLine = "\x05\x15\r"
)

// keys reads the keys of a user. It replaces Ctrl-C, because the editor takes it for
// the end of the input. It has a pointer receiver, because it keeps the text that does
// not fit in one read.
type keys struct {
	in   io.Reader
	rest []byte
}

// Read returns the next keys.
func (k *keys) Read(p []byte) (int, error) {
	if len(k.rest) == 0 {
		n, err := k.in.Read(p)
		if n == 0 {
			return 0, err
		}
		k.rest = bytes.ReplaceAll(p[:n], []byte(ctrlC), []byte(dropLine))
	}
	n := copy(p, k.rest)
	k.rest = k.rest[n:]
	return n, nil
}
