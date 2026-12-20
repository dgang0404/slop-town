// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"io"
	"os"
	"strings"
)

// properNames writes the townsfolk's names as names: “Hazel Thistlewood”, not
// “the Hazel Thistlewood”. The simulation writes everyone as “the baker”, which
// suits a role; a townsperson has a name of their own (docs/plans/procedural-towns.md).
type properNames struct {
	io.Writer
	names *strings.Replacer
}

func withProperNames(out io.Writer, names []string) io.Writer {
	if len(names) == 0 {
		return out
	}
	return properNames{out, personNames(names)}
}

func personNames(names []string) *strings.Replacer {
	var pairs []string
	for _, name := range names {
		pairs = append(pairs, "the "+name, name, "The "+name, name)
	}
	return strings.NewReplacer(pairs...)
}

func (p properNames) Write(b []byte) (int, error) {
	if _, err := io.WriteString(p.Writer, p.names.Replace(string(b))); err != nil {
		return 0, err
	}
	return len(b), nil
}

// terminalFile is the terminal the output goes to, if it goes to one.
func terminalFile(out io.Writer) (*os.File, bool) {
	for {
		switch w := out.(type) {
		case painter:
			out = w.Writer
		case clockWriter:
			out = w.Writer
		case slotWriter:
			out = w.Writer
		case properNames:
			out = w.Writer
		case *mapOutput:
			out = w.physical
		case *screenRows:
			out = w.Writer
		default:
			f, ok := out.(*os.File)
			return f, ok
		}
	}
}
