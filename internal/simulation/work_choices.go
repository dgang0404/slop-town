// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"slices"
)

type TaskChoice struct {
	Cell                         CellPosition
	Task, Mode, Answer, Question string
	Step, Total, Bonus           int
}

var taskModes = []string{"", "easy", "hard", "choices", "sort", "check", "press", "left", "right", "auto"}

// sortedWork is the kinds of work with things to sort.
var sortedWork = []string{"making", "keeping", "carrying"}

// Two trays, one for earlier orders and one for later orders. The dividing
// ticket changes each round. No timing requirement or reward for dexterity.
func (b *Town) taskChoice(id string, e *SpatialEntity, d catalog.Duty, mode string) (int, string) {
	q := e.Choice
	if q.Cell != e.Placement.Cell || q.Task != d.Action || mode == "auto" || mode == "" {
		q = TaskChoice{}
	}
	if d.Kind == "serving" {
		e.Choice = TaskChoice{}
		return 0, ""
	}
	if q.Task == "" {
		if mode != "choices" && mode != "sort" {
			e.Choice = q
			return 0, ""
		}
		if mode == "sort" && !slices.Contains(sortedWork, d.Kind) {
			mode = "choices"
		}
		q = TaskChoice{Cell: e.Placement.Cell, Task: d.Action, Mode: mode, Total: b.rangeFor("rounds/"+id+"/"+d.Action, 2, 4)}
	} else {
		if mode == q.Answer {
			q.Bonus++
		} else if mode == "check" || mode == "press" || mode == "left" || mode == "right" {
			q.Bonus--
		} else {
			return 0, q.Question
		}
		q.Step++
		if q.Step == q.Total {
			e.Choice = TaskChoice{}
			return q.Bonus, ""
		}
	}
	salt := fmt.Sprintf("orders/%s/%d/%d", id, b.now, q.Step)
	if q.Mode == "sort" {
		pivot := b.rangeFor(salt, 10, 90)
		delta := b.rangeFor(salt+"/gap", 1, 9)
		q.Answer = "right"
		if b.rangeFor(salt+"/side", 0, 1) == 0 {
			delta = -delta
			q.Answer = "left"
		}
		q.Question = b.jobLine(id, "sort", map[string]string{"ticket": fmt.Sprint(pivot + delta), "split": fmt.Sprint(pivot)})
	} else {
		q.Answer = "check"
		key := "check"
		if b.rangeFor(salt, 0, 1) == 1 {
			q.Answer = "press"
			key = "press"
		}
		q.Question = b.jobLine(id, key, nil)
	}
	q.Question += " " + b.jobLine(id, "auto", nil)
	e.Choice = q
	return 0, q.Question
}

func (b *Town) TaskOptions(id string) []string {
	q := b.Entities[id].Choice
	if q.Task == "" {
		return nil
	}
	if q.Mode == "sort" {
		return []string{"work left", "work right", "let my character do it"}
	}
	return []string{"work check", "work press", "let my character do it"}
}
func (b *Town) serving(id, other string) bool {
	e, o := b.Entities[id], b.Entities[other]
	if !e.aware() || !o.aware() || e.away(b.now) || o.away(b.now) || !inReach(e.Placement.Cell, o.Placement.Cell) {
		return false
	}
	z := b.businessAt(e.Placement.Cell)
	return z != nil && b.employedAt(z, id) && !b.employedAt(z, other)
}
func (b *Town) serveTalk(id, other string) spatialEffect {
	return b.socialEffect(id, other, Exchange{Statement: SpeechLine{Topic: "serve", Intent: "personal", Tone: "plain"}, Words: b.jobLine(id, "serve", nil), Reply: b.jobLine(other, "order", nil)})
}

func validTaskMode(mode string) bool { return slices.Contains(taskModes, mode) }
