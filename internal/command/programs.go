package command

import (
	"strings"

	"github.com/gloo-foo/cli"
	emit "github.com/gloo-foo/cmd-emit"
	json "github.com/gloo-foo/cmd-json"
	gloo "github.com/gloo-foo/framework"
)

// emitProgram returns the description of emit, which writes a text.
func emitProgram() cli.Program[cli.None] {
	return cli.Program[cli.None]{
		Name:     "emit",
		Summary:  "write a text as it is",
		Synopsis: "emit [TEXT]...",
		Operands: cli.OperandsOnly,
		Build: func(inv cli.Invocation[cli.None]) (cli.Source, cli.Command, error) {
			return emit.Emit(emit.EmitStdout(strings.Join(inv.Operands, " "))), nil, nil
		},
	}
}

// jsonProgram returns the description of json, which writes the value of each line
// without blanks.
func jsonProgram() cli.Program[cli.None] {
	return cli.Program[cli.None]{
		Name:     "json",
		Summary:  "write the JSON value of each line without blanks",
		Synopsis: "json [FILE]...",
		Build:    cli.Filter(func(...gloo.Option[cli.None]) cli.Command { return json.JSON() }),
	}
}
