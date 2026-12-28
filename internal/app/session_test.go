package app_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/spf13/afero"

	"github.com/yupsh/repl/internal/app"
	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/console"
	"github.com/yupsh/repl/internal/line"
)

// session returns a shell that reads in, and its two outputs.
func session(in io.Reader) (s app.Session, stdout, stderr *bytes.Buffer) {
	stdout, stderr = &bytes.Buffer{}, &bytes.Buffer{}
	c := console.New(in)
	return app.Session{
		Lines: console.Script{In: c.Reader(context.Background()), Out: io.Discard}, Stdin: c.Reader,
		Out: stdout, Err: stderr, Fs: afero.NewMemMapFs(), Interrupts: context.WithCancel, Version: "v7",
		Shell: line.Shell{Programs: command.Programs(), Home: "/home"},
	}, stdout, stderr
}

const banner = "yupsh v7\nYup Shell: pipelines of the yup programs in one process.\n" +
	"Type 'help' for commands, 'exit' to quit.\n\n"

// run returns what the shell writes after the banner.
func run(t *testing.T, script string) (stdout, stderr string) {
	t.Helper()
	s, out, messages := session(strings.NewReader(script))
	if err := s.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	rest, isFound := strings.CutPrefix(out.String(), banner)
	if !isFound {
		t.Errorf("got %q, want the banner first", rest)
	}
	return rest, messages.String()
}

func TestRun(t *testing.T) {
	for _, tt := range []struct{ name, script, want, stderr string }{
		{name: "no lines"},
		{name: "blank and comment", script: "\n  \n# echo a\n  #b\n"},
		{name: "pipelines", script: "echo a b\nseq 3 | tac\n", want: "a b\n3\n2\n1\n"},
		{name: "exit", script: "exit\necho a\n", want: "Goodbye!\n"},
		{name: "quit", script: "quit\tnow\necho a\n", want: "Goodbye!\n"},
		{name: "version", script: "version\n", want: "yupsh v7\n"},
		{name: "clear", script: "clear\n", want: "\033[H\033[2J"},
		{name: "not a line of the shell", script: "exits\n", stderr: "yupsh: unknown command: exits\n"},
		{name: "error of a program", script: "cat /x\necho a\n", want: "a\n", stderr: "cat: open /x: file does not exist\n"},
		{name: "error of a flag", script: "cat -x\necho a\n", want: "a\n", stderr: "yupsh: cat: unknown flag: -x\n"},
		{name: "the rest of the script", script: "sort\nb\na\n", want: "a\nb\n"},
		{name: "one line of the script", script: "seq 1\necho b\n", want: "1\nb\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if stdout, stderr := run(t, tt.script); stdout != tt.want || stderr != tt.stderr {
				t.Errorf("got %q, %q", stdout, stderr)
			}
		})
	}
}

func TestRun_Help(t *testing.T) {
	stdout, _ := run(t, "help\n")
	for _, want := range []string{"  exit, quit ", "\n  base64    ", "\n  yes       ", "seq 1 10 | grep 5\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("no %q in %q", want, stdout)
		}
	}
	if strings.Index(stdout, "\n  base64 ") > strings.Index(stdout, "\n  yes ") {
		t.Error("the programs are not in order")
	}
}

func TestRun_ReadError(t *testing.T) {
	broken := errors.New("broken")
	s, _, _ := session(iotest.ErrReader(broken))
	if err := s.Run(t.Context()); !errors.Is(err, broken) {
		t.Errorf("got %v", err)
	}
}

// Two programs of one pipeline can write their errors at the same time.
func TestRun_ErrorsOfTwoPrograms(t *testing.T) {
	stdout, stderr := run(t, "cat /x | cat - /y\n")
	got := strings.SplitAfter(stderr, "\n")
	slices.Sort(got)
	want := []string{"", "cat: open /x: file does not exist\n", "cat: open /y: file does not exist\n"}
	if stdout != "" || !slices.Equal(got, want) {
		t.Errorf("got %q, %q, want the errors %q", stdout, got, want)
	}
}

// firstLine is an output that calls stop at the first line "y", and keeps all other
// text.
type firstLine struct {
	stop func()
	bytes.Buffer
}

func (f *firstLine) Write(p []byte) (int, error) {
	if bytes.HasPrefix(p, []byte("y\n")) {
		f.stop()
		return len(p), nil
	}
	return f.Buffer.Write(p)
}

// TestRun_Interrupt checks that an interrupt ends one pipeline, and not the shell.
func TestRun_Interrupt(t *testing.T) {
	s, _, stderr := session(strings.NewReader("yes\ncat /none\n"))
	out := &firstLine{}
	s.Out, s.Tick = out, time.Tick
	s.Interrupts = func(ctx context.Context) (context.Context, context.CancelFunc) {
		running, stop := context.WithCancel(ctx)
		out.stop = stop
		return running, stop
	}
	if err := s.Run(t.Context()); err != nil || stderr.String() != "cat: open /none: file does not exist\n" {
		t.Errorf("got %q, %v", stderr.String(), err)
	}
	if got := out.String(); got != banner+"\n" {
		t.Errorf("got %q, want a new line after the interrupt", got)
	}
}

// broken is an output that fails for the text "1".
type broken struct{ err error }

func (b broken) Write(p []byte) (int, error) {
	if string(p) == "1\n" {
		return 0, b.err
	}
	return len(p), nil
}

func TestRun_OutputError(t *testing.T) {
	s, _, stderr := session(strings.NewReader("seq 1\n"))
	s.Out = broken{err: errors.New("no space")}
	if err := s.Run(t.Context()); err != nil || stderr.String() != "yupsh: no space\n" {
		t.Errorf("got %q, %v", stderr.String(), err)
	}
}
