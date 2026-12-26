# Usage

Start the shell:

```bash
yupsh
```

Or drive it non-interactively with a script:

```bash
yupsh < script.txt
```

## Input

- The first program reads the files that you name, or the standard input.
- Each other program reads the output of the one before it. Use `-` to put that output beside a file: `seq 3 | cat - more.txt`.
- If a program does not read the output before it, the shell writes a message. The programs before it do not run. Example: `seq 3 | echo x`.
- In a script, the lines after a program are its standard input, as in `sh`.

## Quotes and expansion

- **Patterns:** `*`, `?` and `[…]` without quotes stand for the files that match. A pattern without a match stays as it is.
- **Home:** `~` and `~/…` at the start of a word stand for the home directory.
- **Single quotes:** each character stands for itself.
- **Double quotes:** a backslash quotes `"`, `\`, `$` and a backquote. Before any other character it stands for itself.
- **Backslash:** without quotes it quotes the next character.
- The shell does not expand a word that has a quote or a backslash.

```text
yup> ls *.go
yup> wc -l *.md
yup> cat ~/notes.txt | grep TODO
```

## Keys

- **Ctrl-C** drops the line that you edit, or stops the pipeline that runs. The shell goes on.
- **Ctrl-D** ends the standard input of a program. In an empty line it ends the shell.
- **Up and down** show the lines before.

## Examples

```text
# sources
yup> echo hello world
yup> seq 1 10

# pipelines
yup> seq 1 10 | grep -v 5 | head -n 3
yup> seq 1 100 | wc -l
yup> echo HELLO | tr A-Z a-z

# files and globs
yup> wc -l *.go
yup> cat data.txt | sort | uniq

# subprocess escape hatches
yup> echo hi | exec cat
yup> echo hello | perl -p 's/l/L/g'
```

## Built-ins

- `help`: list the commands
- `version`: show the version
- `clear`: clear the screen
- `exit` or `quit`: leave the shell
- A line that starts with `#` has no effect.
