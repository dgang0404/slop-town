// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// JobGame names the little game a kind of work has: every job of that kind
// plays the same one, in its own place's words.
func JobGame(kind string) string {
	switch {
	case kind == "serving":
		return "talk"
	case slices.Contains(sortedWork, kind):
		return "sort"
	}
	return "choices"
}

// JobSample plays a task's little game through for the developers, from the
// player's place, and changes nothing: each question, the answer given, and
// what was said of it. The first answer is wrong, so both are seen.
func (b *Town) JobSample(duty catalog.Duty, mode string) []string {
	id := b.playerID()
	e := b.Entities[id]
	e.Choice = TaskChoice{}
	_, prompt, _ := b.taskChoice(id, &e, duty, mode)
	var lines []string
	for step := 0; prompt != ""; step++ {
		answer := e.Choice.Answer
		if step == 0 {
			answer = map[string]string{"left": "right", "right": "left", "check": "press", "press": "check"}[answer]
		}
		lines = append(lines, prompt, "> work "+answer)
		var said string
		var score int
		if score, prompt, said = b.taskChoice(id, &e, duty, answer); prompt == "" {
			lines = append(lines, said, fmt.Sprintf("(%+d to how well the work goes)", score))
		}
	}
	return lines
}
