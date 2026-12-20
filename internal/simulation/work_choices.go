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
func (b *Town) taskChoice(id string, e *SpatialEntity, d catalog.Duty, mode string) (int, string, string) {
	q := e.Choice
	if q.Cell != e.Placement.Cell || q.Task != d.Action || mode == "auto" || mode == "" {
		q = TaskChoice{}
	}
	if d.Kind == "serving" {
		e.Choice = TaskChoice{}
		return 0, "", ""
	}
	said := ""
	if q.Task == "" {
		if mode != "choices" && mode != "sort" {
			e.Choice = q
			return 0, "", ""
		}
		if mode == "sort" && !slices.Contains(sortedWork, d.Kind) {
			mode = "choices"
		}
		q = TaskChoice{Cell: e.Placement.Cell, Task: d.Action, Mode: mode, Total: b.rangeFor("rounds/"+id+"/"+d.Action, 2, 4)}
	} else {
		if mode == q.Answer {
			q.Bonus++
			said = b.choiceTold(id, q, true)
		} else if mode == "check" || mode == "press" || mode == "left" || mode == "right" {
			q.Bonus--
			said = b.choiceTold(id, q, false)
		} else {
			return 0, q.Question, ""
		}
		q.Step++
		if q.Step == q.Total {
			e.Choice = TaskChoice{}
			return q.Bonus, "", said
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
		q.Question = b.lineAt("job-trays", "Orders go in two trays: numbers below {split} on the left, numbers above it on the right. This one is {ticket}. Work left or work right? ({step} of {total})",
			map[string]string{"ticket": fmt.Sprint(pivot + delta), "split": fmt.Sprint(pivot), "step": fmt.Sprint(q.Step + 1), "total": fmt.Sprint(q.Total)}, wordMoment{person: id, key: "trays", tick: b.now})
	} else {
		q.Answer = "check"
		key := "check"
		if b.rangeFor(salt, 0, 1) == 1 {
			q.Answer = "press"
			key = "press"
		}
		q.Question = b.jobLine(id, key, nil)
	}
	if q.Step == 0 {
		q.Question += " " + b.jobLine(id, "auto", nil) // Once, not every time.
	}
	e.Choice = q
	if said != "" {
		return 0, said + " " + q.Question, ""
	}
	return 0, q.Question, ""
}

// choiceTold says whether the last choice was the right one.
func (b *Town) choiceTold(id string, q TaskChoice, right bool) string {
	line, fallback := "job-choice-wrong", "That wasn't what it needed."
	switch {
	case q.Mode == "sort" && right:
		line, fallback = "job-trays-right", "Right tray."
	case q.Mode == "sort":
		line, fallback = "job-trays-wrong", "Wrong tray, so you fish it out again."
	case right:
		line, fallback = "job-choice-right", "Good call."
	}
	return b.lineAt(line, fallback, nil, wordMoment{person: id, key: fmt.Sprint(q.Step), tick: b.now})
}

// justLooking is how a customer who wants nothing puts it (jobs.sql). Nobody
// is served then, so the work isn't told as if someone was.
var justLooking = "just looking"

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
