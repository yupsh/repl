package console_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"testing/synctest"

	"github.com/yupsh/repl/internal/console"
)

func TestReader(t *testing.T) {
	c := console.New(io.MultiReader(strings.NewReader("abcd"), strings.NewReader("ef")))
	first, second := c.Reader(t.Context()), c.Reader(t.Context())
	two := make([]byte, 2)
	if n, err := first.Read(two); n != 2 || err != nil || string(two) != "ab" {
		t.Fatalf("got %d, %v, %q", n, err, two)
	}
	if rest, err := io.ReadAll(second); err != nil || string(rest) != "cdef" {
		t.Errorf("got %q, %v", rest, err)
	}
}

// starts is an input without text that closes a channel when a reader starts.
type starts struct{ started chan struct{} }

func (s starts) Read([]byte) (int, error) {
	close(s.started)
	return 0, io.EOF
}

// TestReader_Stopped checks that no text is lost when a reader stops.
func TestReader_Stopped(t *testing.T) {
	in, keyboard := io.Pipe()
	started := make(chan struct{})
	c := console.New(io.MultiReader(starts{started: started}, in))
	ctx, cancel := context.WithCancel(t.Context())
	failure := make(chan error)
	go func() {
		_, err := c.Reader(ctx).Read(make([]byte, 9))
		failure <- err
	}()
	<-started
	waiting := make(chan error)
	other, stopOther := context.WithCancel(t.Context())
	stopOther()
	go func() {
		_, err := c.Reader(other).Read(make([]byte, 9))
		waiting <- err
	}()
	if err := <-waiting; !errors.Is(err, context.Canceled) {
		t.Errorf("the reader without a turn: got %v", err)
	}
	cancel()
	if err := <-failure; !errors.Is(err, context.Canceled) {
		t.Errorf("the reader with the turn: got %v", err)
	}
	go func() { _, _ = keyboard.Write([]byte("text")) }()
	text := make([]byte, 9)
	if n, err := c.Reader(t.Context()).Read(text); err != nil || string(text[:n]) != "text" {
		t.Errorf("the next reader: got %q, %v", text[:n], err)
	}
}

// slow is an input that counts its reads. Each one waits for a text.
type slow struct {
	texts chan string
	reads *atomic.Int32
}

func (s slow) Read(p []byte) (int, error) {
	s.reads.Add(1)
	return copy(p, <-s.texts), nil
}

// Given a reader that stopped and left a read behind,
// when the next reader starts,
// then it waits for that read and does not start another one, which could overtake it.
func TestReader_OneReadAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := slow{texts: make(chan string), reads: new(atomic.Int32)}
		c := console.New(in)
		ctx, stop := context.WithCancel(t.Context())
		go func() { _, _ = c.Reader(ctx).Read(make([]byte, 9)) }()
		synctest.Wait()
		stop()
		got := make(chan string)
		go func() {
			text := make([]byte, 9)
			n, _ := c.Reader(t.Context()).Read(text)
			got <- string(text[:n])
		}()
		synctest.Wait()
		if reads := in.reads.Load(); reads != 1 {
			t.Errorf("got %d reads, want 1", reads)
		}
		for range in.reads.Load() {
			in.texts <- "text"
		}
		if text := <-got; text != "text" {
			t.Errorf("got %q, want the text of the first read", text)
		}
	})
}

// pressed is an input that ends after each of its texts, as a terminal does at Ctrl-D.
type pressed struct{ texts []string }

func (p *pressed) Read(b []byte) (int, error) {
	text := p.texts[0]
	p.texts = p.texts[1:]
	return copy(b, text), io.EOF
}

func TestReader_End(t *testing.T) {
	c := console.New(&pressed{texts: []string{"a", "", "b"}})
	for _, want := range []string{"a", "", "b"} {
		if got, err := io.ReadAll(c.Reader(t.Context())); err != nil || string(got) != want {
			t.Errorf("got %q, %v, want %q", got, err, want)
		}
	}
}

func TestScript(t *testing.T) {
	c := console.New(strings.NewReader("one\r\n\ntwo\nrest\nlast"))
	var out bytes.Buffer
	script := console.Script{In: c.Reader(t.Context()), Out: &out}
	for _, want := range []string{"one", "", "two"} {
		if got, err := script.ReadLine(); err != nil || got != want {
			t.Errorf("got %q, %v, want %q", got, err, want)
		}
	}
	five := make([]byte, 5)
	if _, err := io.ReadFull(c.Reader(t.Context()), five); err != nil || string(five) != "rest\n" {
		t.Errorf("the program of the script: got %q, %v", five, err)
	}
	if got, err := script.ReadLine(); err != nil || got != "last" {
		t.Errorf("without a newline: got %q, %v", got, err)
	}
	if got, err := script.ReadLine(); got != "" || !errors.Is(err, io.EOF) {
		t.Errorf("at the end: got %q, %v", got, err)
	}
	if got := out.String(); got != strings.Repeat(console.Prompt, 5) {
		t.Errorf("got the prompts %q", got)
	}
}

func TestScript_Error(t *testing.T) {
	broken := errors.New("broken")
	in := io.MultiReader(strings.NewReader("a"), iotest.ErrReader(broken))
	if got, err := (console.Script{In: in, Out: io.Discard}).ReadLine(); got != "" || !errors.Is(err, broken) {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestTerminal(t *testing.T) {
	const ctrlC, ctrlD, left = "\x03", "\x04", "\x1b[D"
	var modes []string
	raw := func() (func(), error) {
		modes = append(modes, "raw")
		return func() { modes = append(modes, "normal") }, nil
	}
	in := strings.NewReader("one\rabc" + left + ctrlC + "two\r" + ctrlD)
	terminal := console.NewTerminal(in, io.Discard, raw)
	for _, want := range []string{"one", "", "two"} {
		if got, err := terminal.ReadLine(); err != nil || got != want {
			t.Errorf("got %q, %v, want %q", got, err, want)
		}
	}
	if _, err := terminal.ReadLine(); !errors.Is(err, io.EOF) {
		t.Errorf("got %v", err)
	}
	if got := strings.Join(modes, " "); got != strings.TrimSpace(strings.Repeat("raw normal ", 4)) {
		t.Errorf("got the modes %q", got)
	}
}

// TestTerminal_Small checks that no key is lost if a read takes only a part of them.
func TestTerminal_Small(t *testing.T) {
	in := strings.NewReader(strings.Repeat("a\x03", 300) + "b\r")
	terminal := console.NewTerminal(in, io.Discard, func() (func(), error) { return func() {}, nil })
	for range 300 {
		if got, err := terminal.ReadLine(); err != nil || got != "" {
			t.Fatalf("got %q, %v", got, err)
		}
	}
	if got, err := terminal.ReadLine(); err != nil || got != "b" {
		t.Errorf("got %q, %v", got, err)
	}
}

// TestTerminal_Closed checks a terminal that ends without Ctrl-D.
func TestTerminal_Closed(t *testing.T) {
	terminal := console.NewTerminal(
		strings.NewReader("a"),
		io.Discard,
		func() (func(), error) { return func() {}, nil },
	)
	if got, err := terminal.ReadLine(); !errors.Is(err, io.EOF) {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestTerminal_NoRawMode(t *testing.T) {
	broken := errors.New("broken")
	terminal := console.NewTerminal(strings.NewReader(""), io.Discard, func() (func(), error) { return nil, broken })
	if _, err := terminal.ReadLine(); !errors.Is(err, broken) {
		t.Errorf("got %v", err)
	}
}
