# Commands

Run `help` in the shell for the list. Run `NAME --help` for the flags of a program.

- **Sources:** `echo`, `emit`, `find`, `ls`, `seq`, `yes`
- **Paths:** `basename`, `dirname`
- **Select:** `cut`, `grep`, `head`, `tail`, `uniq`
- **Change:** `base64`, `cat`, `hexdump`, `json`, `nl`, `perl`, `rev`, `sed`, `split`, `tr`
- **Order:** `shuf`, `sort`, `tac`
- **Two inputs:** `comm`, `diff`, `join`, `paste`
- **Count:** `wc`
- **Run other programs:** `exec`, `git`, `while`, `xargs`
- **Write files:** `tee`

Each one except `emit` and `json` is also a program of its own, `yup-NAME`, with the same flags.

`xargs` and `while` run the programs of the shell. A name that the shell does not have is a program of the system. `exec` runs a program of the system.

`awk` and `capture` are not in the shell, because they take Go values and not text.
