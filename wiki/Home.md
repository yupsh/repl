# Yup Shell (yupsh)

An interactive shell that runs pipelines of the [`yup-*`](https://github.com/yupsh) programs in one process. The programs are Go commands on the [gloo-foo/framework](https://github.com/gloo-foo/framework), so the shell starts no other process for them.

The prompt is `yup>`; the program is `yupsh` (Yup **Sh**ell, like `bash`/`fish`).

## Pages

- **[Usage](Usage)** — running the shell, the input model, examples
- **[Commands](Commands)** — the command catalogue and what is/isn't wired
- **[Architecture](Architecture)** — how a line becomes a pipeline; adding a command
- **[Development](Development)** — the quality gate, integration tests, contributing

## Features

- **Pipelines:** connect programs with `|`. Output appears while the pipeline runs.
- **Same flags:** a program has the same flags in the shell and as `yup-NAME`.
- **Expansion:** `*`, `?`, `[…]` and `~`, with the quotes of a POSIX shell.
- **Two inputs:** `comm`, `diff`, `join` and `paste` take `-` for the output before them.
- **Editing:** a terminal has a history and line editing.

## Install

```bash
go install github.com/yupsh/repl/cmd/yupsh@latest
```

Installs a `yupsh` binary to `$GOPATH/bin` (or `$HOME/go/bin`).

## Quick start

```text
yupsh 0.2.0
Yup Shell: pipelines of the yup programs in one process.
Type 'help' for commands, 'exit' to quit.

yup> echo hello world
hello world
yup> seq 1 10 | grep -v 5 | head -n 3
1
2
3
yup> wc -l *.go
```
