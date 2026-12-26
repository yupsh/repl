// Command yupsh is a shell. It runs pipelines of the yup programs in one process.
package main

import (
	"context"
	"fmt"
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
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("yupsh version %s\n", version)
		return
	}
	if err := run(context.Background()); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "yupsh: %v\n", err)
		os.Exit(1)
	}
}

// run connects the shell to the process.
func run(ctx context.Context) error {
	// Without a home directory, "~" stands for itself.
	home, _ := os.UserHomeDir()
	stdin := console.New(os.Stdin)
	session := app.Session{
		Lines:      console.Script{In: stdin.Reader(ctx), Out: os.Stdout},
		Stdin:      stdin.Reader,
		Out:        os.Stdout,
		Err:        os.Stderr,
		Fs:         afero.NewOsFs(),
		Interrupts: context.WithCancel,
		Tick:       time.Tick,
		Version:    version,
		Shell:      line.Shell{Programs: command.Programs(), Home: expansion.Home(home)},
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return interactive(ctx, session, stdin)
	}
	return session.Run(ctx)
}

// interactive runs a session at a terminal. The shell itself ignores the signals that
// stop a program, as other shells do. The programs that it starts do not inherit this.
func interactive(ctx context.Context, session app.Session, stdin *console.Console) error {
	ignored := make(chan os.Signal, 1)
	signal.Notify(ignored, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(ignored)
	session.Lines = console.NewTerminal(stdin.Reader(ctx), os.Stdout, raw)
	session.Interrupts = func(ctx context.Context) (context.Context, context.CancelFunc) {
		return signal.NotifyContext(ctx, os.Interrupt)
	}
	return session.Run(ctx)
}

// raw switches the terminal of the process to the raw mode.
func raw() (restore func(), err error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	return func() { _ = term.Restore(fd, state) }, err
}
