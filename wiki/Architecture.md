# Architecture

The shell turns an input line into a pipeline of the `yup-*` programs. It runs the pipeline in its own process.

| Package | What it does |
| --- | --- |
| [`cmd/yupsh`](../cmd/yupsh/main.go) | Connects the shell to the process: standard streams, terminal, file system, signals, clock. |
| [`internal/app`](../internal/app/session.go) | Reads lines, runs the commands of the shell, runs pipelines. |
| [`internal/line`](../internal/line/line.go) | Makes the pipeline of one line: words, then expansion, then programs. |
| [`internal/token`](../internal/token/token.go) | Cuts a line into words and programs, with the quotes of a POSIX shell. |
| [`internal/expansion`](../internal/expansion/expansion.go) | Expands `~` and file patterns. |
| [`internal/pipeline`](../internal/pipeline/pipeline.go) | Connects the output of each program to the next one. |
| [`internal/command`](../internal/command/table.go) | Holds the table of the programs. |
| [`internal/console`](../internal/console/console.go) | Shares the standard input between the shell and its programs, and edits lines. |
| [`internal/constants`](../internal/constants/errors.go) | Holds the errors. |

The numbered rules in the comments of these packages are their contract. The tests check the rules.

## One description for each program

A `yup-NAME` repository describes its program one time, in its package `program`: the name, the flags, the help text and the pipeline. The program and the shell both use this description. The shell has no flags of its own.

**Why:** the shell had its own copy of each flag. The two copies differed, and a fix in one did not reach the other.

## How to add a program

1. Describe the program in a `yup-NAME` repository, with [`gloo-foo/cli`](https://github.com/gloo-foo/cli).
2. Import that package as `NAME`. Then add `NAME.New().Entry()` to `Programs` in [`internal/command/table.go`](../internal/command/table.go).

## Quality gate

Run `make check`. Each `internal` package has 100% statement coverage. `cmd/yupsh` only connects parts, so the integration tests cover it.
