// Package line makes the pipeline of one input line.
package line

import (
	"github.com/gloo-foo/cli"

	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/expansion"
	"github.com/yupsh/repl/internal/pipeline"
	"github.com/yupsh/repl/internal/token"
)

// Shell is what a line needs of the shell.
type Shell struct {
	Programs command.Table
	Home     expansion.Home
}

// Output returns the output of a line. It reads the words, expands them against the
// file system of call, and connects the programs.
func (s Shell) Output(line token.Line, call cli.Call) (cli.Source, error) {
	segments, err := token.Parse(line)
	if err != nil {
		return nil, err
	}
	argvs := make([][]string, len(segments))
	for i, segment := range segments {
		argvs[i] = expansion.Expand(call.Fs, s.Home, segment)
	}
	return pipeline.New(s.Programs, argvs, call)
}
