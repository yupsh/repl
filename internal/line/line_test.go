package line_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/gloo-foo/cli"
	"github.com/spf13/afero"

	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/constants"
	"github.com/yupsh/repl/internal/line"
	"github.com/yupsh/repl/internal/token"
)

func TestOutput(t *testing.T) {
	fs := afero.NewMemMapFs()
	for _, name := range []string{"/d/a.txt", "/d/b.txt", "/home/u/c"} {
		if err := afero.WriteFile(fs, name, []byte(name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	shell := line.Shell{Programs: command.Programs(), Home: "/home/u"}
	for _, tt := range []struct {
		input token.Line
		want  string
	}{
		{input: "cat ~/c /d/*.txt | sort -r", want: "/home/u/c\n/d/b.txt\n/d/a.txt\n"},
		{input: `echo '/d/*.txt' "~" /d/*.go`, want: "/d/*.txt ~ /d/*.go\n"},
		{input: `echo a.b | sed 's/\./-/'`, want: "a-b\n"},
	} {
		source, err := shell.Output(tt.input, cli.Call{Stdin: cli.Words(nil), Fs: fs})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := (cli.Output{Writer: &out}).Write(t.Context(), source); err != nil || out.String() != tt.want {
			t.Errorf("%s: got %q, %v", tt.input, out.String(), err)
		}
	}
	if _, err := shell.Output(`echo "`, cli.Call{}); !errors.Is(err, constants.ErrUnterminatedQuote) {
		t.Errorf("got %v", err)
	}
}
