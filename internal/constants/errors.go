// Package constants holds the errors of the shell.
package constants

import errs "github.com/gomatic/go-error"

const (
	// ErrEmptyCommand reports a pipeline with a part that has no words, as "seq 3 |".
	ErrEmptyCommand errs.Const = "empty command"
	// ErrUnknownCommand reports a name that is not a program of the shell.
	ErrUnknownCommand errs.Const = "unknown command"
	// ErrUnread reports a program that does not read the output of the one before it.
	ErrUnread errs.Const = "the program does not read its input, so the programs before it did not run"
	// ErrUnterminatedQuote reports a line that ends in a quote or after a backslash.
	ErrUnterminatedQuote errs.Const = "unterminated quote"
)
