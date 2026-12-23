// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Residents' feelings show as expressions (group-talk-feelings.md §6). Anyone
// who can see a person sees their face while a feeling lasts. Someone who sees
// it change remembers what they saw, never the feeling itself, and a change
// nobody was looking at stays missed.
const SightExpression ActionKind = "expression"

const (
	flushed = "flushed" // Embarrassed.
	setJaw  = "set_jaw" // Irritated.
	smiling = "smiling" // Pleased.
)

// sceneExpression is how a person's face looks to someone else now.
func (b *Town) sceneExpression(id string, e SpatialEntity) string {
	if e.Kind != Actor {
		return ""
	}
	if e.Comic != nil && e.Comic.Tick == b.now && e.Comic.Reaction == "escape" {
		return b.socialLine(id, id, "snort")
	}
	name := e.Name
	the := "The " + name
	if e.Embarrassed > 0 || e.Irritated > 0 || e.Pleased > 0 {
		kind := b.visibleFaceKind(id, e)
		if kind == "" {
			return ""
		}
		form, _ := personalExpression(kind)
		if kind == flushed && e.Embarrassed >= 2 {
			return b.fillPhrase("scene-red-face", the+" is red in the face and looking down.", map[string]string{"name": name})
		}
		fallback := the + form.look
		return b.fillPhrase("scene-face-look", fallback, map[string]string{"name": name, "look": form.look})
	}
	switch {
	case e.Embarrassed >= 2:
		return b.fillPhrase("scene-red-face", the+" is red in the face and looking down.", map[string]string{"name": name})
	case e.Embarrassed == 1:
		return b.fillPhrase("scene-flushed", the+"'s face is flushed.", map[string]string{"name": name})
	case e.Irritated > 0:
		return b.fillPhrase("scene-jaw-set", the+"'s jaw is set.", map[string]string{"name": name})
	case e.Pleased > 0:
		return b.fillPhrase("scene-smiling", the+" is smiling.", map[string]string{"name": name})
	case e.Occupied:
		return b.fillPhrase("scene-preoccupied", the+" looks preoccupied.", map[string]string{"name": name})
	}
	return ""
}

var expressionMemory = map[string]string{flushed: "'s face redden.", setJaw: "'s jaw tighten.", smiling: " smile.",
	glancedAway: " glance away."} // A liar's face slipping (slips.go).

func (b *Town) expressionWords(s NotebookEntry) string {
	if s.Expression == "snort" {
		return b.socialLine(s.Subject, s.Subject, "saw-snort")
	}
	who := b.theName(s.Subject)
	detail := b.expressionMemoryPhrase(s.Expression)
	fallback := "I saw " + who + detail
	return b.fillPhrase("account-expression-saw", fallback, map[string]string{"who": who, "detail": detail})
}

type face struct{ embarrassed, irritated, pleased, mood int }

// faces records how everyone looks before this turn's feelings are applied.
func (b *Town) faces() map[string]face {
	faces := make(map[string]face)
	for id, e := range b.Entities {
		if e.Kind == Actor {
			faces[id] = face{e.Embarrassed, e.Irritated, e.Pleased, e.Mood}
		}
	}
	return faces
}

// noticeExpressions gives everyone who can see a person whose feeling started
// or grew this turn a memory of the change in their face.
func (b *Town) noticeExpressions(before map[string]face, events []Event) []Event {
	if before == nil || len(events) < 2 {
		return events
	}
	people := make([]string, 0, len(before))
	for id := range before {
		people = append(people, id)
	}
	slices.Sort(people)
	cause := events[1]
	for _, person := range people {
		was, e := before[person], b.Entities[person]
		kind := ""
		switch {
		case e.Embarrassed > was.embarrassed:
			kind = flushed
		case e.Irritated > was.irritated:
			kind = setJaw
		case e.Pleased > was.pleased:
			kind = smiling
		}
		if kind == "" {
			continue
		}

		kind = b.expressionKindFor(person, kind)
		if kind == "" || kind != b.visibleFaceKind(person, e) {
			continue
		}

		for _, observer := range people {
			if observer == person {
				continue
			}
			view, err := b.sightOf(cause.Scope, observer)
			if err != nil || !view.hasTarget(person) || !b.faceTold(observer, person, e) {
				continue
			}
			memory := cause.child(events[len(events)-1].Sequence+1, observer, "perception", "expression_seen", EventPayload{Target: person, Expression: kind})
			events = append(events, memory)
			b.appendSighting(observer, NotebookEntry{Tick: memory.Tick, SourceSequence: memory.Sequence, Subject: person, Action: SightExpression, Expression: kind})
		}
	}
	return events
}

func validExpression(kind string) bool {
	if kind == "snort" {
		return true
	}
	_, ok := expressionMemory[kind]
	if !ok {
		_, ok = personalExpression(kind)
	}
	return ok && !strings.Contains(kind, " ")
}
