package command_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/gloo-foo/cli"
	"github.com/spf13/afero"

	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/constants"
)

// run returns the output and the messages of a call with the lines "b" and "a".
func run(t *testing.T, argv ...string) (stdout, stderr string) {
	t.Helper()
	var messages bytes.Buffer
	source, err := command.Programs().Stage(argv, cli.Call{
		Stdin: cli.Words([]string{"b", "a"}), Stderr: &messages, Fs: afero.NewMemMapFs(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = cli.Output{Writer: &out, Report: func(err error) { t.Error(err) }}.Write(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), messages.String()
}

func TestPrograms(t *testing.T) {
	programs := command.Programs()
	if len(programs) != 36 {
		t.Errorf("got %d programs", len(programs))
	}
	for name, entry := range programs {
		if entry.Name != name || entry.Summary == "" {
			t.Errorf("%s: got %+v", name, entry)
		}
	}
}

func TestStage(t *testing.T) {
	for _, tt := range []struct {
		want, stderr string
		argv         []string
	}{
		{argv: []string{"sort"}, want: "a\nb\n"},
		{argv: []string{"emit", "-x", " y"}, want: "-x  y\n"},
		{argv: []string{"json"}, stderr: "json: "},
		{argv: []string{"xargs", "echo", "<"}, want: "< b a\n"},
		{argv: []string{"xargs", "-n1", "/bin/echo", "<"}, want: "< b\n< a\n"},
		{argv: []string{"xargs", "sort", "--none"}, stderr: "xargs: sort: unknown flag: --none\n"},
		{argv: []string{"xargs", "cat"}, stderr: "cat: open /b: file does not exist\ncat: open /a: file does not exist\n"},
		{argv: []string{"xargs", "-n1"}, want: "b\na\n"},
		{argv: []string{"while", "rev"}, want: "b\na\n"},
		{argv: []string{"while", "echo", "x"}, want: "x\nx\n"},
		{argv: []string{"while", "xargs", "echo", "y"}, want: "y b\ny a\n"},
	} {
		t.Run(strings.Join(tt.argv, " "), func(t *testing.T) {
			stdout, stderr := run(t, tt.argv...)
			if stdout != tt.want || !strings.HasPrefix(stderr, tt.stderr) || (stderr == "") != (tt.stderr == "") {
				t.Errorf("got %q, %q", stdout, stderr)
			}
		})
	}
}

func TestStage_JSON(t *testing.T) {
	source, err := command.Programs().Stage([]string{"json"}, cli.Call{Stdin: cli.Words([]string{`{ "a": 1 }`, `[2]`})})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for item := range source.Stream(t.Context()).Chan() {
		got = append(got, string(item.Value))
	}
	if !slices.Equal(got, []string{`{"a":1}`, `[2]`}) {
		t.Errorf("got %q", got)
	}
}

func TestStage_Errors(t *testing.T) {
	programs := command.Programs()
	if _, err := programs.Stage(nil, cli.Call{}); !errors.Is(err, constants.ErrEmptyCommand) {
		t.Errorf("empty: got %v", err)
	}
	if _, err := programs.Stage([]string{"none"}, cli.Call{}); !errors.Is(err, constants.ErrUnknownCommand) {
		t.Errorf("unknown: got %v", err)
	}
}
