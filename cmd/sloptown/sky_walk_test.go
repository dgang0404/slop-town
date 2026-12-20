package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Each street words the weather its own way. On a walk it's told again only
// when the weather or the time of day has changed.
func TestWeatherOnAWalkIsToldWhenItChanges(t *testing.T) {
	var out bytes.Buffer
	n := &turnNarrator{notices: &walkNotices{}, style: "brief"}
	step := func(sky, weather, part string) {
		var turn simulation.Turn
		turn.ContinueWalk = true
		turn.Scene.Self.Sky, turn.Scene.Self.Weather, turn.Scene.TimeOfDay = sky, weather, part
		n.write(&out, townCommand{Proposal: simulation.Proposal{Action: simulation.ActionGoHome}, continuation: true}, turn)
		n.previous = turn.Scene
	}
	step("Cold on Ash Lane.", "frost", "evening")
	step("Cold on Elm Lane.", "frost", "evening")
	step("Rain on Elm Lane.", "rain", "evening")
	step("Dark on Elm Lane.", "rain", "night")
	for line, told := range map[string]bool{"Cold on Ash Lane.": true, "Cold on Elm Lane.": false, "Rain on Elm Lane.": true, "Dark on Elm Lane.": true} {
		if strings.Contains(out.String(), line) != told {
			t.Fatalf("%q told: %v, want %v\n%s", line, !told, told, out.String())
		}
	}
}
