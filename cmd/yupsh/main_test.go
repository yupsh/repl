package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/creack/pty"
	"golang.org/x/term"
)

const banner = "yupsh dev\nYup Shell: pipelines of the yup programs in one process.\n" +
	"Type 'help' for commands, 'exit' to quit.\n\n"

// result is what a process leaves behind. The status is -1 if it did not call exit.
type result struct {
	stdout, stderr string
	status         int
}

// call runs the shell with stdin as its input.
func call(ctx context.Context, stdin *os.File, args ...string) result {
	var stdout, stderr bytes.Buffer
	status := -1
	process{
		stdin: stdin, stdout: &stdout, stderr: &stderr,
		exit: func(s int) { status = s }, args: append([]string{"yupsh"}, args...),
	}.run(ctx)
	return result{stdout: stdout.String(), stderr: stderr.String(), status: status}
}

// script returns an open file with text.
func script(t *testing.T, text string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	return file
}

func TestProcess(t *testing.T) {
	t.Setenv("HOME", "/nowhere")
	closed := script(t, "")
	_ = closed.Close()
	for _, tt := range []struct {
		stdin *os.File
		name  string
		args  []string
		want  result
	}{
		{name: "the version", args: []string{"--version"}, want: result{stdout: "yupsh version dev\n", status: -1}},
		{name: "another argument", args: []string{"x"}, stdin: script(t, ""), want: result{stdout: banner + "yup> ", status: -1}},
		{
			name: "a script", stdin: script(t, "echo ~ a\nversion\n"),
			want: result{stdout: banner + "yup> /nowhere a\nyup> yupsh dev\nyup> ", status: -1},
		},
		{
			name: "an error of a program", stdin: script(t, "cat /none/x\n"),
			want: result{
				stdout: banner + "yup> yup> ", status: -1,
				stderr: "cat: open /none/x: no such file or directory\n",
			},
		},
		{
			name: "no input", stdin: closed,
			want: result{
				stdout: banner + "yup> ", status: 1,
				stderr: "yupsh: read " + closed.Name() + ": file already closed\n",
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := call(t.Context(), tt.stdin, tt.args...); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// user is a person at a terminal, who types on keyboard and sees screen.
type user struct {
	screen   io.Reader
	keyboard io.Writer
}

// sees waits until the screen shows text.
func (u user) sees(t *testing.T, text string) {
	t.Helper()
	var shown []byte
	for next := make([]byte, 1); !strings.HasSuffix(string(shown), text); shown = append(shown, next...) {
		if _, err := io.ReadFull(u.screen, next); err != nil {
			t.Fatalf("got %q, %v, want %q", shown, err, text)
		}
	}
}

func (u user) types(t *testing.T, text string) {
	t.Helper()
	if _, err := io.WriteString(u.keyboard, text); err != nil {
		t.Fatal(err)
	}
}

// signals sends a signal to this process, as the terminal does for Ctrl-C.
func signals(t *testing.T, s syscall.Signal) {
	t.Helper()
	if err := syscall.Kill(os.Getpid(), s); err != nil {
		t.Fatal(err)
	}
}

// Given a shell at a terminal,
// when the user interrupts it at the prompt and during a program,
// then only the program ends, and the terminal is as it was before.
func TestProcess_Terminal(t *testing.T) {
	keyboard, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = tty.Close(), keyboard.Close() })
	go func() { _, _ = io.Copy(io.Discard, keyboard) }() // the echo of the terminal
	before, err := term.GetState(int(tty.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	screen, stdout := io.Pipe()
	status := make(chan int, 1)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		process{
			stdin: tty, stdout: stdout, stderr: stdout, args: []string{"yupsh"},
			exit: func(s int) { status <- s },
		}.run(t.Context())
	}()
	at := user{screen: screen, keyboard: keyboard}

	at.sees(t, "yup> ")
	signals(t, syscall.SIGINT)
	signals(t, syscall.SIGTERM)
	at.types(t, "yes\r")
	at.sees(t, "y\ny\n")
	signals(t, syscall.SIGINT)
	at.sees(t, "yup> ")
	at.types(t, "echo after\r")
	at.sees(t, "after\n")
	at.sees(t, "yup> ")
	at.types(t, "\x1b[A\r") // the history of the editor
	at.sees(t, "after\n")
	at.sees(t, "yup> ")
	at.types(t, "exit\r")
	at.sees(t, "Goodbye!\n")
	<-ended

	after, err := term.GetState(int(tty.Fd()))
	if err != nil || !reflect.DeepEqual(after, before) || len(status) != 0 {
		t.Errorf("got the terminal %v, %v and %d exits, want %v and none", after, err, len(status), before)
	}
}

func TestMain_Version(t *testing.T) {
	args, stdout := os.Args, os.Stdout
	t.Cleanup(func() { os.Args, os.Stdout = args, stdout })
	path := filepath.Join(t.TempDir(), "stdout")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	os.Args, os.Stdout = []string{"yupsh", "--version"}, file
	main()
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "yupsh version dev\n" {
		t.Errorf("got %q, %v", got, err)
	}
}
