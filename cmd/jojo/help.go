package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// usage prints what jojo does, how to start it, and where the rest of the keys are, with the flags
// read from fs so the text cannot drift from the parser.
func usage(w io.Writer, fs *flag.FlagSet) error {
	var flags strings.Builder

	fs.VisitAll(func(f *flag.Flag) {
		arg, what := flag.UnquoteUsage(f)

		name := flagSpelling(f.Name)
		if arg != "" && arg != "value" {
			name += " <" + arg + ">"
		}

		if f.DefValue != "" && f.DefValue != "false" {
			what += fmt.Sprintf(" (default %q)", f.DefValue)
		}

		fmt.Fprintf(&flags, "  %-16s %s\n", name, what)
	})

	_, err := fmt.Fprintf(w, `jojo: a terminal UI for Jujutsu

Usage:
  jojo [flags] [%[1]s]

Commands:
  %-16s %s

Flags:
%s
Press ? in the app for every key.
`, keysCommand, keysCommand, "report which keys you use and which you never press", flags.String())

	return err //nolint:wrapcheck // a failed write to the terminal has nothing to add
}
