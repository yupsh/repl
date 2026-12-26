// Package pipeline connects the programs of a line.
package pipeline

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"

	"github.com/gloo-foo/cli"
	gloo "github.com/gloo-foo/framework"

	"github.com/yupsh/repl/internal/command"
	"github.com/yupsh/repl/internal/constants"
)

// New returns the output of a pipeline. Each argv is the name of a program and its
// arguments. The standard input of the first program is the one of call. These are
// the rules:
//
//   - L1: If one of the calls is not valid, New fails and no program runs.
//   - L2: The standard input of each other program is the output of the one before it.
//   - L3: A program that does not read the output before it gets a message with
//     ErrUnread, because the programs before it did not run. An example is
//     "seq 3 | echo x".
func New(programs command.Table, argvs [][]string, call cli.Call) (cli.Source, error) {
	first, err := programs.Stage(argvs[0], call)
	if err != nil {
		return nil, err
	}
	output := first
	for _, argv := range argvs[1:] {
		before := counted{source: output, isRead: &atomic.Bool{}}
		call.Stdin = before
		stage, err := programs.Stage(argv, call)
		if err != nil {
			return nil, err
		}
		output = joined{stage: stage, before: before, stderr: call.Stderr, name: argv[0]}
	}
	return output, nil
}

// counted is a source that knows whether a reader started it.
type counted struct {
	source cli.Source
	isRead *atomic.Bool
}

func (c counted) Stream(ctx context.Context) gloo.Stream[[]byte] {
	c.isRead.Store(true)
	return c.source.Stream(ctx)
}

// joined is the output of a program after another one.
type joined struct {
	stage  cli.Source
	stderr io.Writer
	before counted
	name   string
}

func (j joined) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(ctx context.Context, send func([]byte) bool, _ func(error)) {
		for item := range j.stage.Stream(ctx).Chan() {
			send(item.Value)
		}
		if ctx.Err() == nil && !j.before.isRead.Load() {
			_, _ = fmt.Fprintf(j.stderr, "yupsh: %v\n", constants.ErrUnread.With(nil, j.name))
		}
	})
}
