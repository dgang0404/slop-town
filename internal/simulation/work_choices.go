// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

type TaskChoice struct {
	Cell                         CellPosition
	Task, Mode, Answer, Question string
	Step, Total, Bonus           int
	Options                      []string  `json:",omitempty"` // The two things to do, as offered: “work 1” and “work 2”.
	Began                        int64     `json:",omitempty"` // The minute it began, which picks its moments.
	Game                         *TaskGame `json:",omitempty"` // A job's mini-game, played with “work game” (job_games.go).
}

var taskModes = append([]string{"", "easy", "hard", "choices", "sort", "check", "press", "left", "right", "auto"}, jobGameMoves...)

// taskAnswers are the ones that answer the work's question.
var taskAnswers = []string{"check", "press", "left", "right", "1", "2"}

// sortedWork is the kinds of work with things to sort, in a game begun before
// each task had its own moments (moments.sql).
var sortedWork = []string{"making", "keeping", "carrying"}

// sorts reports whether a task is played as two trays: only work that's
// really putting things in order.
func sorts(d catalog.Duty, m catalog.TaskWords) bool {
	return m.Sorting || len(m.Moments) == 0 && slices.Contains(sortedWork, d.Kind)
}

// wordsFor is the words of a task someone does where they stand.
func (b *Town) wordsFor(id, action string) catalog.TaskWords {
	if t, ok := b.contractedTask(id); ok && t.Duty.Action == action {
		return t.Words
	}
	return b.Tasks[action]
}

// moment is what comes up at this step of the work, and whether the better
// thing to do about it is offered first. The seed and the minute the work
// began pick them, so none comes up twice in one go.
func (b *Town) moment(id string, q TaskChoice, m catalog.TaskWords) (catalog.Moment, bool) {
	key := fmt.Sprintf("moments/%s/%s/%d", id, q.Task, q.Began)
	order := make([]string, len(m.Moments))
	for i := range order {
		order[i] = fmt.Sprint(i)
	}
	shuffle(b.Seed, key, order)
	i, _ := strconv.Atoi(order[q.Step%len(order)])
	return m.Moments[i], b.rangeFor(fmt.Sprintf("%s/side/%d", key, q.Step), 0, 1) == 0
}

// Two trays, one for earlier orders and one for later orders. The dividing
// ticket changes each round. No timing requirement or reward for dexterity.
func (b *Town) taskChoice(id string, e *SpatialEntity, d catalog.Duty, m catalog.TaskWords, mode string) (int, string, string) {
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
		if mode == "sort" && !sorts(d, m) {
			mode = "choices"
		}
		q = TaskChoice{Cell: e.Placement.Cell, Task: d.Action, Mode: mode, Total: b.rangeFor("rounds/"+id+"/"+d.Action, 2, 4), Began: b.now}
		if mode == "choices" && len(m.Moments) > 0 {
			q.Total = min(q.Total, len(m.Moments))
		}
	} else {
		if mode == q.Answer {
			q.Bonus++
			said = b.choiceTold(id, q, m, true)
		} else if slices.Contains(taskAnswers, mode) {
			q.Bonus--
			said = b.choiceTold(id, q, m, false)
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
	} else if len(m.Moments) > 0 {
		now, first := b.moment(id, q, m)
		one, two := now.Better, now.Worse
		q.Answer = "1"
		if !first {
			one, two, q.Answer = two, one, "2"
		}
		q.Options = []string{one, two}
		q.Question = b.lineAt("job-moment", "{said} Work 1: {one}. Work 2: {two}. ({step} of {total})",
			map[string]string{"said": now.Said, "one": one, "two": two, "step": fmt.Sprint(q.Step + 1), "total": fmt.Sprint(q.Total)}, wordMoment{person: id, key: "moment", tick: b.now})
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
func (b *Town) choiceTold(id string, q TaskChoice, m catalog.TaskWords, right bool) string {
	if q.Mode == "choices" && len(q.Options) > 0 && len(m.Moments) > 0 {
		now, _ := b.moment(id, q, m)
		if right {
			return now.BetterTold
		}
		return now.WorseTold
	}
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

// TaskOption is one answer to the work's question: how it reads in a menu, and
// what to say for it.
type TaskOption struct{ Label, Say string }

func (b *Town) TaskOptions(id string) []TaskOption {
	if two := b.makingChoices(id); two != nil { // crafting.go
		return []TaskOption{{"1. " + two[0], "make 1"}, {"2. " + two[1], "make 2"}, {"let my character finish it", "make auto"}}
	}
	q := b.Entities[id].Choice
	if q.Task == "" || notWorkGame(q.Task) { // A treatment's or the papers' game has its own moves.
		return nil
	}
	if q.Game != nil {
		return b.jobGameOptions(id)
	}
	auto := TaskOption{"let my character do it", "let my character do it"}
	switch {
	case len(q.Options) == 2:
		return []TaskOption{{"1. " + q.Options[0], "work 1"}, {"2. " + q.Options[1], "work 2"}, auto}
	case q.Mode == "sort":
		return []TaskOption{{"work left", "work left"}, {"work right", "work right"}, auto}
	}
	return []TaskOption{{"work check", "work check"}, {"work press", "work press"}, auto}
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
	return b.socialEffect(id, other, Exchange{Statement: SpeechLine{Topic: "serve", Intent: "personal", Tone: "plain"}, Words: b.servingLine(id, "serve"), Reply: b.servingLine(other, "order")})
}

func validTaskMode(mode string) bool { return slices.Contains(taskModes, mode) }

// servingTalk is where serving someone isn't selling them something, and whose
// lines they use there.
var servingTalk = map[string]string{"school": "school", "surgery": "surgery", "vet": "surgery", "optician": "optician", "museum": "museum",
	"cafe": "table", "tea-room": "table", "restaurant": "table", "cookhouse": "table", "pub": "pub", townInnKind: "table"}

// servingLine is what's said when someone's served, to fit the place.
func (b *Town) servingLine(id, key string) string {
	if bz := b.businessAt(b.Entities[id].Placement.Cell); bz != nil {
		kind := bz.Kind
		if b.isWorkplace(bz) {
			kind = b.workplaceKind()
		}
		if set := servingTalk[kind]; set != "" && b.Phrases["job-"+key+"-"+set] != "" {
			return b.jobLine(id, key+"-"+set, nil)
		}
	}
	return b.jobLine(id, key, nil)
}
