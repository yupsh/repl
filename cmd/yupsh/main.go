// Command yupsh is a shell. It runs pipelines of the yup programs in one process.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/afero"
	"golang.org/x/term"

	"github.com/yupsh/repl/internal/app"
	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/console"
	"github.com/yupsh/repl/internal/expansion"
	"github.com/yupsh/repl/internal/line"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() {
	process{
		stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr, exit: os.Exit, args: os.Args,
	}.run(context.Background())
}

// process is all that the shell uses of its process.
type process struct {
	stdin  *os.File
	stdout io.Writer
	stderr io.Writer
	exit   func(status int)
	args   []string
}

// run prints the version, or runs the shell. A failure to read the
// input is an exit with the status 1.
func (p process) run(ctx context.Context) {
	if len(p.args) > 1 && p.args[1] == "--version" {
		_, _ = fmt.Fprintf(p.stdout, "yupsh version %s\n", version)
		return
	}
	if err := p.shell(ctx); err != nil {
		_, _ = fmt.Fprintf(p.stderr, "yupsh: %v\n", err)
		p.exit(1)
	}
}

// shell connects the shell to the process.
func (p process) shell(ctx context.Context) error {
	// Without a home directory, "~" stands for itself.
	home, _ := os.UserHomeDir()
	stdin := console.New(p.stdin)
	session := app.Session{
		Lines:      console.Script{In: stdin.Reader(ctx), Out: p.stdout},
		Stdin:      stdin.Reader,
		Out:        p.stdout,
		Err:        p.stderr,
		Fs:         afero.NewOsFs(),
		Interrupts: context.WithCancel,
		Tick:       time.Tick,
		Version:    version,
		Shell:      line.Shell{Programs: command.Programs(), Home: expansion.Home(home)},
	}
	if term.IsTerminal(int(p.stdin.Fd())) {
		return p.interactive(ctx, session, stdin)
	}
	return session.Run(ctx)
}

// interactive runs a session at a terminal. The shell itself ignores the signals that
// stop a program, as other shells do. The programs that it starts do not inherit this.
func (p process) interactive(ctx context.Context, session app.Session, stdin *console.Console) error {
	ignored := make(chan os.Signal, 1)
	signal.Notify(ignored, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(ignored)
	session.Lines = console.NewTerminal(stdin.Reader(ctx), p.stdout, p.raw)
	session.Interrupts = func(ctx context.Context) (context.Context, context.CancelFunc) {
		return signal.NotifyContext(ctx, os.Interrupt)
	}
	return session.Run(ctx)
}

// raw switches the terminal of the process to the raw mode.
func (p process) raw() (restore func(), err error) {
	fd := int(p.stdin.Fd())
	state, err := term.MakeRaw(fd)
	return func() { _ = term.Restore(fd, state) }, err
}
