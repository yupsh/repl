package console

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Prompt is the text before each input line.
const Prompt = "yup> "

// Script reads the lines of a script. It writes the prompt before each one.
type Script struct {
	In  io.Reader
	Out io.Writer
}

// ReadLine returns the next line without its end, or [io.EOF] after the last one. It
// reads no text after the line, so a program of the script can read the lines that
// follow, as in sh.
func (s Script) ReadLine() (string, error) {
	_, _ = fmt.Fprint(s.Out, Prompt)
	var line []byte
	next := make([]byte, 1)
	for {
		n, err := s.In.Read(next)
		if err != nil {
			return atEnd(line, err)
		}
		if n > 0 && next[0] == '\n' {
			return string(bytes.TrimSuffix(line, []byte{'\r'})), nil
		}
		line = append(line, next[:n]...)
	}
}

// atEnd returns a last line that has no newline, or the error.
func atEnd(line []byte, err error) (string, error) {
	if errors.Is(err, io.EOF) && len(line) > 0 {
		return string(line), nil
	}
	return "", err
}
