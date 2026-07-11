package cliio

import (
	"io"
	"os"

	"golang.org/x/term"
)

func IsTerminalWriter(w io.Writer) bool {
	if os.Getenv("PLAIDLY_CLI_FORCE_TTY") == "1" {
		return true
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}
