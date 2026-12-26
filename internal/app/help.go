package app

import (
	"maps"
	"slices"
)

const helpHead = `yupsh, a shell with typed pipelines

Commands of the shell:
  help              show this message
  version           show the version
  clear             clear the screen
  exit, quit        leave the shell

Programs (NAME --help shows the flags):
`

const helpTail = `
Pipelines: program1 | program2 | program3
Examples:
  echo hello world
  seq 1 10 | grep 5
  seq 1 100 | wc -l

`

// help writes the commands of the shell and its programs.
func (s Session) help() {
	s.print("%s", helpHead)
	for _, name := range slices.Sorted(maps.Keys(s.Shell.Programs)) {
		s.print("  %-9s %s\n", name, s.Shell.Programs[name].Summary)
	}
	s.print("%s", helpTail)
}
