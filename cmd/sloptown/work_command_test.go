// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestMultiwordWorkCommands(t *testing.T) {
	const music = "copy out a tune for a beginner"
	found := false
	for verb, things := range taskVerbs {
		if !strings.Contains(verb, " ") {
			continue
		}
		for _, thing := range things {
			line := verb + " " + thing
			found = found || line == music
			action, args, err := parsePlayAction(line, line)
			if err != nil || action != simulation.ActionWork || args.Body != line {
				t.Errorf("%q: %v %v %v", line, action, args.Body, err)
			}
		}
	}
	if !found {
		t.Fatal("music room task missing from the parser")
	}
	if action, _, _ := parsePlayAction("copy out rubbish", "copy out rubbish"); action == simulation.ActionWork {
		t.Fatal("accepted an unknown task")
	}
}
