package pipeline_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gloo-foo/cli"
	"github.com/spf13/afero"

	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/constants"
	"github.com/yupsh/repl/internal/pipeline"
)

// argvs returns the words of the programs of a line without quotes.
func argvs(line string) [][]string {
	var programs [][]string
	for part := range strings.SplitSeq(line, "|") {
		programs = append(programs, strings.Fields(part))
	}
	return programs
}

func TestNew(t *testing.T) {
	for _, tt := range []struct{ line, want, stderr string }{
		{line: "sort", want: "1\n2\n"},
		{line: "sort | rev | head -1", want: "1\n"},
		{line: "seq 5 | tac | head -n 2", want: "5\n4\n"},
		{line: "yes | head -n 2", want: "y\ny\n"},
		{line: "seq 2 | cat - f", want: "1\n2\nfile\n"},
		{line: "seq 2 | comm - f", want: "1\n2\n\tfile\n"},
		{line: "cat /none f | wc -l", want: "1\n", stderr: "cat: open /none: file does not exist\n"},
		{line: "seq 2 | echo x", want: "x\n", stderr: "yupsh: " + constants.ErrUnread.Error() + ": echo\n"},
		{line: "seq 2 | echo x | cat", want: "x\n", stderr: "yupsh: " + constants.ErrUnread.Error() + ": echo\n"},
		{line: "seq 2 | head -n 0"},
		{line: "sort --version | cat", want: "sort version v7\n"},
	} {
		t.Run(tt.line, func(t *testing.T) {
			fs := afero.NewMemMapFs()
			if err := afero.WriteFile(fs, "f", []byte("file\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			source, err := pipeline.New(command.Programs(), argvs(tt.line), cli.Call{
				Stdin: cli.Words([]string{"2", "1"}), Stderr: &stderr, Fs: fs, Version: "v7",
			})
			if err != nil {
				t.Fatal(err)
			}
			err = cli.Output{Writer: &stdout, Report: func(err error) { t.Error(err) }}.Write(t.Context(), source)
			if err != nil || stdout.String() != tt.want || stderr.String() != tt.stderr {
				t.Errorf("got %q, %q, %v", stdout.String(), stderr.String(), err)
			}
		})
	}
}

func TestNew_Errors(t *testing.T) {
	for _, tt := range []struct {
		want error
		line string
	}{
		{line: "none | cat", want: constants.ErrUnknownCommand},
		{line: "cat | none", want: constants.ErrUnknownCommand},
		{line: "cat |", want: constants.ErrEmptyCommand},
		{line: "cat | sort --none", want: cli.ErrUnknownFlag},
	} {
		source, err := pipeline.New(command.Programs(), argvs(tt.line), cli.Call{Stdin: cli.Words(nil)})
		if source != nil || !errors.Is(err, tt.want) {
			t.Errorf("%q: got %v, %v", tt.line, source, err)
		}
	}
}

// TestNew_Stopped checks that a pipeline that the user stops writes no message.
func TestNew_Stopped(t *testing.T) {
	var stderr bytes.Buffer
	source, err := pipeline.New(
		command.Programs(),
		argvs("seq 2 | yes"),
		cli.Call{Stdin: cli.Words(nil), Stderr: &stderr},
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	lines := source.Stream(ctx)
	<-lines.Chan()
	cancel()
	lines.Discard()
	if stderr.Len() > 0 {
		t.Errorf("got %q", stderr.String())
	}
}
