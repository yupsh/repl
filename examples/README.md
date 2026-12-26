# yupsh examples

A full suite of runnable yupsh sessions, one file per theme, plus a single runner that executes them all.

Each `*.yup` file is a script for `yupsh`. The shell ignores comment lines (`#`) and blank lines. Give a script to the shell as its standard input:

```sh
go build -o yupsh ./cmd/yupsh
./yupsh < examples/01-sources.yup
```

The runner runs all of them. It builds the shell and makes the files that the examples read. It fails if an example writes to the standard error:

```sh
examples/run.sh          # or: make examples
YUPSH=./bin/yupsh examples/run.sh   # reuse an existing binary instead of building
```

## The suite

| File | Shows |
| --- | --- |
| [`01-sources.yup`](01-sources.yup) | `echo`, `emit`, `seq` (flags), `yes` bounded by `head` |
| [`02-pipelines.yup`](02-pipelines.yup) | multi-stage `\|` composition, `tee`, `tr`, extended-regexp `grep` |
| [`03-text.yup`](03-text.yup) | `rev`, `tr`, `sed`, `nl`, `cat -n`, `sort`, `uniq -c` |
| [`04-encoding.yup`](04-encoding.yup) | `base64` round-trip, `hexdump`, `json` |
| [`05-fields-and-sets.yup`](05-fields-and-sets.yup) | `cut`, `paste`, `split`, `xargs`, `comm`, `diff`, `join` |
| [`06-paths.yup`](06-paths.yup) | `basename`, `dirname` |
| [`07-search-and-sample.yup`](07-search-and-sample.yup) | `grep` flags, `head`/`tail` `-NUM`, seeded `shuf` |
| [`08-files-and-globs.yup`](08-files-and-globs.yup) | `ls`, `find`, globbing, `~` expansion, file input |
| [`09-external.yup`](09-external.yup) | `exec`, `git` |
| [`10-perl.yup`](10-perl.yup) | `perl` one-liners (the runner skips this if `perl` is absent) |

## Why every line starts with a source

A script is the standard input of the shell. The lines after a program are the standard input of that program, as in `sh`. A pipeline without a source or a file reads the rest of the script. Each example starts with a source (`echo`, `emit`, `seq`, `ls`, `find`, `yes`) or names a file.
