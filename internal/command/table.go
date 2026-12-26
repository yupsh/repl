// Package command holds the programs of the shell, and runs one by its name.
package command

import (
	"context"

	"github.com/gloo-foo/cli"
	run "github.com/gloo-foo/cmd-exec"
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	base64 "github.com/yupsh/yup-base64/program"
	basename "github.com/yupsh/yup-basename/program"
	cat "github.com/yupsh/yup-cat/program"
	comm "github.com/yupsh/yup-comm/program"
	cut "github.com/yupsh/yup-cut/program"
	diff "github.com/yupsh/yup-diff/program"
	dirname "github.com/yupsh/yup-dirname/program"
	echo "github.com/yupsh/yup-echo/program"
	exec "github.com/yupsh/yup-exec/program"
	find "github.com/yupsh/yup-find/program"
	git "github.com/yupsh/yup-git/program"
	grep "github.com/yupsh/yup-grep/program"
	head "github.com/yupsh/yup-head/program"
	hexdump "github.com/yupsh/yup-hexdump/program"
	join "github.com/yupsh/yup-join/program"
	ls "github.com/yupsh/yup-ls/program"
	nl "github.com/yupsh/yup-nl/program"
	paste "github.com/yupsh/yup-paste/program"
	perl "github.com/yupsh/yup-perl/program"
	rev "github.com/yupsh/yup-rev/program"
	sed "github.com/yupsh/yup-sed/program"
	seq "github.com/yupsh/yup-seq/program"
	shuf "github.com/yupsh/yup-shuf/program"
	sort "github.com/yupsh/yup-sort/program"
	split "github.com/yupsh/yup-split/program"
	tac "github.com/yupsh/yup-tac/program"
	tail "github.com/yupsh/yup-tail/program"
	tee "github.com/yupsh/yup-tee/program"
	tr "github.com/yupsh/yup-tr/program"
	uniq "github.com/yupsh/yup-uniq/program"
	wc "github.com/yupsh/yup-wc/program"
	while "github.com/yupsh/yup-while/program"
	xargs "github.com/yupsh/yup-xargs/program"
	yes "github.com/yupsh/yup-yes/program"

	"github.com/yupsh/repl/internal/constants"
)

// Table is the programs that a line can call, by name.
type Table map[cli.Name]cli.Entry

// Programs returns the programs of the shell. Each one is the program yup-NAME, so
// its flags are the same in both. Only emit and json have no program of their own.
func Programs() Table {
	return tableOf(
		base64.New().Entry(),
		basename.New().Entry(),
		cat.New().Entry(),
		comm.New().Entry(),
		cut.New().Entry(),
		diff.New().Entry(),
		dirname.New().Entry(),
		echo.New().Entry(),
		exec.New().Entry(),
		find.New().Entry(),
		git.New().Entry(),
		grep.New().Entry(),
		head.New().Entry(),
		hexdump.New().Entry(),
		join.New().Entry(),
		ls.New().Entry(),
		nl.New().Entry(),
		paste.New().Entry(),
		perl.New().Entry(),
		rev.New().Entry(),
		sed.New().Entry(),
		seq.New().Entry(),
		shuf.New().Entry(),
		sort.New().Entry(),
		split.New().Entry(),
		tac.New().Entry(),
		tail.New().Entry(),
		tee.New().Entry(),
		tr.New().Entry(),
		uniq.New().Entry(),
		wc.New().Entry(),
		while.New().Entry(),
		xargs.New().Entry(),
		yes.New().Entry(),
		emitProgram().Entry(),
		jsonProgram().Entry(),
	)
}

// tableOf returns the table of the entries.
func tableOf(entries ...cli.Entry) Table {
	table := make(Table, len(entries))
	for _, entry := range entries {
		table[entry.Name] = entry
	}
	return table
}

// Stage returns the output of the program that argv calls: its name and its
// arguments. The Args and the Exec of call have no effect. These are the rules:
//
//   - T1: An empty argv fails with ErrEmptyCommand, and a name that is not in the
//     table with ErrUnknownCommand.
//   - T2: A program that runs other programs, as xargs does, runs those of the table.
//     A name that is not in the table is a program of the system.
func (t Table) Stage(argv []string, call cli.Call) (cli.Source, error) {
	if len(argv) == 0 {
		return nil, constants.ErrEmptyCommand
	}
	entry, isKnown := t[cli.Name(argv[0])]
	if !isKnown {
		return nil, constants.ErrUnknownCommand.With(nil, argv[0])
	}
	call.Args = argv[1:]
	call.Exec = func(argv []string) cli.Command { return t.command(argv, call) }
	return entry.Stage(call)
}

// command returns the program that argv calls, as a command.
func (t Table) command(argv []string, call cli.Call) cli.Command {
	if _, isKnown := t[cli.Name(argv[0])]; !isKnown {
		return run.Exec(argv)
	}
	return child{table: t, argv: argv, call: call}
}

// child is a program that another program runs.
type child struct {
	table Table
	argv  []string
	call  cli.Call
}

func (c child) Execute(ctx context.Context, in gloo.Stream[[]byte]) gloo.Stream[[]byte] {
	c.call.Stdin = input{lines: in}
	source, err := c.table.Stage(c.argv, c.call)
	if err != nil {
		return patterns.Fail[[]byte](err).Execute(ctx, in)
	}
	return gloo.GenerateFrom(ctx, in, func(ctx context.Context, send func([]byte) bool, _ func(error)) {
		for item := range source.Stream(ctx).Chan() {
			send(item.Value)
		}
	})
}

// input is a stream as a source for one reader.
type input struct{ lines gloo.Stream[[]byte] }

func (i input) Stream(context.Context) gloo.Stream[[]byte] { return i.lines }
