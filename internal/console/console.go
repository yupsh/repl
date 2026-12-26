// Package console reads the standard input for the shell and its programs.
package console

import (
	"context"
	"io"
)

// Console shares one input between readers that stop. A read of a terminal goes on
// until there is text, so a reader that stops leaves a read behind. Console gives the result
// of that read to the next reader, and no text is lost.
//
// A Console has a pointer receiver, because all its readers share the state.
type Console struct {
	in io.Reader
	// turn holds a value while a reader uses the fields below.
	turn chan struct{}
	// results gets the result of the read that isReading reports.
	results   chan result
	err       error
	rest      []byte
	isReading bool
}

// result is the result of one read.
type result struct {
	err  error
	text []byte
}

// chunkSize is the most bytes of one read.
const chunkSize = 4096

// New returns a console that reads in.
func New(in io.Reader) *Console {
	return &Console{in: in, turn: make(chan struct{}, 1), results: make(chan result, 1)}
}

// Reader returns a reader of the console that fails after the end of ctx. The end of
// the input is an [io.EOF] for one read. The next read tries again, because a terminal
// goes on after Ctrl-D.
func (c *Console) Reader(ctx context.Context) io.Reader { return reader{console: c, ctx: ctx} }

type reader struct {
	console *Console
	ctx     context.Context
}

// Read returns the text that is there, or waits for more.
func (r reader) Read(p []byte) (int, error) {
	select {
	case r.console.turn <- struct{}{}:
		defer func() { <-r.console.turn }()
		return r.console.read(r.ctx, p)
	case <-r.ctx.Done():
		return 0, r.ctx.Err()
	}
}

// read is Read for the reader whose turn it is.
func (c *Console) read(ctx context.Context, p []byte) (int, error) {
	if len(c.rest) == 0 && c.err == nil {
		if err := c.fill(ctx); err != nil {
			return 0, err
		}
	}
	n := copy(p, c.rest)
	c.rest = c.rest[n:]
	if n > 0 {
		return n, nil
	}
	err := c.err
	c.err = nil
	return 0, err
}

// fill waits for the result of a read. It starts one if there is none.
func (c *Console) fill(ctx context.Context) error {
	if !c.isReading {
		c.isReading = true
		go func() {
			chunk := make([]byte, chunkSize)
			n, err := c.in.Read(chunk)
			c.results <- result{text: chunk[:n], err: err}
		}()
	}
	select {
	case r := <-c.results:
		c.isReading, c.rest, c.err = false, r.text, r.err
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
