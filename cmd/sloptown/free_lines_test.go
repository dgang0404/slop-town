// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestSayingAFreeLine(t *testing.T) {
	for input, want := range map[string]simulation.ActionArgs{
		"say to Kai Tanaka: Lovely weather, isn't it?": {Target: "kai tanaka", Speech: simulation.SpeechLine{Intent: simulation.FreeIntent}, Said: "Lovely weather, isn't it?"},
		"say ask to the porter: Where's Kai?":          {Target: "porter", Speech: simulation.SpeechLine{Intent: simulation.FreeIntent, Topic: "ask"}, Said: "Where's Kai?"},
		"say warm thank to Kai:  Thanks, really.":      {Target: "kai", Speech: simulation.SpeechLine{Intent: simulation.FreeIntent, Topic: "thank", Tone: "warm"}, Said: "Thanks, really."},
	} {
		action, args, err := parsePlayAction(input, typedLine(input))
		if err != nil || action != simulation.ActionSpeak || args != want {
			t.Errorf("%q: %v %+v %v", input, action, args, err)
		}
	}
	for _, bad := range []string{"say to Kai:", "say conquer to Kai: hi", "say to: hello", "say warm cross to Kai: hi"} {
		if _, _, err := parsePlayAction(bad, typedLine(bad)); err == nil {
			t.Errorf("%q taken", bad)
		}
	}
}

func typedLine(typed string) string {
	return strings.TrimSuffix(strings.Join(strings.Fields(strings.ToLower(typed)), " "), ".")
}
