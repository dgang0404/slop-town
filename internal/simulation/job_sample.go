// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// JobGame names the little game a kind of work has: work that's
// really sorting has the two trays, serving is talk, and the rest has moments
// of its own (moments.sql).
func JobGame(d catalog.Duty, m catalog.TaskWords) string {
	switch {
	case d.Kind == "serving":
		return "talk"
	case sorts(d, m):
		return "sort"
	}
	return "choices"
}

// JobSample plays a task's little game through for the developers, from the
// player's place, and changes nothing: each question, the answer given, and
// what was said of it. The first answer is wrong, so both are seen.
func (b *Town) JobSample(duty catalog.Duty, m catalog.TaskWords, mode string) []string {
	id := b.playerID()
	e := b.Entities[id]
	e.Choice = TaskChoice{}
	_, prompt, _ := b.taskChoice(id, &e, duty, m, mode)
	var lines []string
	for step := 0; prompt != ""; step++ {
		answer := e.Choice.Answer
		if step == 0 {
			answer = map[string]string{"left": "right", "right": "left", "check": "press", "press": "check", "1": "2", "2": "1"}[answer]
		}
		lines = append(lines, prompt, "> work "+answer)
		var said string
		var score int
		if score, prompt, said = b.taskChoice(id, &e, duty, m, answer); prompt == "" {
			lines = append(lines, said, fmt.Sprintf("(%+d to how well the work goes)", score))
		}
	}
	return lines
}
