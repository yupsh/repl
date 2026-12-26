// Package app is the shell: it reads lines, and runs them.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/gloo-foo/cli"
	"github.com/spf13/afero"

	"github.com/yupsh/repl/internal/line"
	"github.com/yupsh/repl/internal/token"
)

// The commands of the shell itself.
const (
	builtinExit    = "exit"
	builtinQuit    = "quit"
	builtinHelp    = "help"
	builtinVersion = "version"
	builtinClear   = "clear"
)

// LineReader returns the input lines, and [io.EOF] after the last one.
type LineReader interface {
	ReadLine() (string, error)
}

// Session is one run of the shell. All that it uses of its process is in the fields.
type Session struct {
	Lines LineReader
	Out   io.Writer
	Err   io.Writer
	Fs    afero.Fs
	// Stdin returns the standard input of a pipeline. It fails after the end of the
	// context.
	Stdin func(context.Context) io.Reader
	// Interrupts returns a context that ends when the user stops a pipeline.
	Interrupts func(context.Context) (context.Context, context.CancelFunc)
	// Tick is [time.Tick].
	Tick    func(time.Duration) <-chan time.Time
	Version cli.Version
	Shell   line.Shell
}

// Run runs the lines until exit, or until the end of the input. These are the rules:
//
//   - R1: An empty line and a line that starts with "#" have no effect.
//   - R2: exit and quit end the shell. help, version and clear are the other commands
//     of the shell. Each other line is a pipeline.
//   - R3: The error of a pipeline goes to Err, and the shell goes on.
//   - R4: An interrupt ends the pipeline that runs, and the shell goes on.
//   - R5: A failure to read a line ends the shell with that error.
func (s Session) Run(ctx context.Context) error {
	s.banner()
	for {
		raw, err := s.Lines.ReadLine()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if s.dispatch(ctx, token.Line(strings.TrimSpace(raw))) {
			return nil
		}
	}
}

// dispatch runs one line. It returns true if the line ends the shell.
func (s Session) dispatch(ctx context.Context, input token.Line) (isStop bool) {
	name, _, _ := strings.Cut(strings.ReplaceAll(string(input), "\t", " "), " ")
	switch name {
	case builtinExit, builtinQuit:
		s.print("Goodbye!\n")
		return true
	case builtinHelp:
		s.help()
	case builtinVersion:
		s.print("yupsh %s\n", s.Version)
	case builtinClear:
		s.print("\033[H\033[2J")
	default:
		s.pipeline(ctx, input)
	}
	return false
}

// pipeline runs a line that is not a command of the shell.
func (s Session) pipeline(ctx context.Context, input token.Line) {
	if input == "" || input[0] == '#' {
		return
	}
	running, stop := s.Interrupts(ctx)
	defer stop()
	stderr := &shared{out: s.Err}
	report := func(err error) {
		if running.Err() == nil {
			_, _ = fmt.Fprintf(stderr, "yupsh: %v\n", err)
		}
	}
	output, err := s.Shell.Output(input, cli.Call{
		Stdin: cli.Lines(s.Stdin(running)), Stderr: stderr, Fs: s.Fs, Version: s.Version,
	})
	if err == nil {
		err = cli.Output{Writer: s.Out, Report: report, Tick: s.Tick}.Write(running, output)
	}
	if err != nil {
		report(err)
	}
	if running.Err() != nil {
		s.print("\n")
	}
}

// banner writes the text at the start.
func (s Session) banner() {
	s.print("yupsh %s\n", s.Version)
	s.print("Yup Shell: pipelines of the yup programs in one process.\n")
	s.print("Type 'help' for commands, 'exit' to quit.\n\n")
}

// format is a format of [fmt.Fprintf].
type format string

// print writes to Out. A failure of its own output has no place to go.
func (s Session) print(text format, values ...any) {
	_, _ = fmt.Fprintf(s.Out, string(text), values...)
}

// shared is an output for programs that run at the same time. It has a pointer
// receiver, because it has a lock.
type shared struct {
	out  io.Writer
	lock sync.Mutex
}

func (s *shared) Write(p []byte) (int, error) {
	s.lock.Lock()
	defer s.lock.Unlock()
	return s.out.Write(p)
}
