// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"strings"
)

// Accusing (docs/plans/murder-mystery.md, step 6). Once the body has been
// found, anyone can accuse someone within reach, saying aloud who did it,
// where and with what: “accuse NAME in PLACE with WEAPON”.
//   - Right on all three, the mystery is solved, and the mod's “solved” line
//     tells how it ends.
//   - Wrong, the mod's “wrong” line follows. The person accused trusts the
//     accuser two steps less and likes them a step less, and anyone else
//     close enough to hear trusts the accuser a step less.
//   - Each accuser has as many wrong guesses as the difficulty allows: any
//     number on easy, three on medium, two on hard, one from super hard up.
//     After their last, the culprit gets away and the mod's “escaped” line
//     tells it. The mystery is over either way.
//
// Nothing forces it: nobody has to accuse anyone. The same rule holds for
// everyone, though for now only the player accuses.
const (
	accuseVersion = 82

	ActionAccuse ActionKind = "accuse"

	wrongCost      = 2 // Trust the accused loses in a wrong accuser.
	overheardWrong = 1 // Trust anyone who heard it loses.
)

// WrongGuesses is how many wrong accusations a level allows, or 0 for any number.
func WrongGuesses(level string) int {
	switch LevelName(level) {
	case Easy:
		return 0
	case "", Medium:
		return 3
	case Hard:
		return 2
	}
	return 1
}

// accusation verdicts.
const (
	verdictSolved  = "solved"
	verdictWrong   = "wrong"
	verdictEscaped = "escaped" // Wrong, and the accuser's last guess.
)

func (b *Town) accuse(view Observation, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	m := b.Mystery
	switch {
	case b.ContentVersion < accuseVersion || m == nil || !m.Found:
		return spatialEffect{}, b.actionUnavailable("fail-accuse-nothing", "There's nothing to accuse anyone of.")
	case m.Solved != "" || m.Escaped || m.Outcome != "":
		return spatialEffect{}, b.actionUnavailable("fail-accuse-ended", "It's over now.")
	case args.Place != PlaceStreet && args.Place != PlaceHome:
		return spatialEffect{}, b.invalidRequest("fail-accuse-place", "Say where it happened: on the street, or at home.")
	}
	accused := b.Entities[args.Target]
	if accused.Kind != Actor || !accused.aware() || !inReach(actor.Placement.Cell, accused.Placement.Cell) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-accuse-face", "Accuse someone to their face, within reach.")
	}
	weapon := ""
	for id, e := range b.Entities {
		if e.Weapon != "" && strings.EqualFold(e.Name, strings.TrimPrefix(strings.ToLower(args.Weapon), "the ")) {
			weapon = id
		}
	}
	if weapon == "" {
		return spatialEffect{}, b.invalidRequest("fail-accuse-weapon", "Name the weapon: something in town.")
	}
	where := "on the street"
	if args.Place == PlaceHome {
		where = "at home"
	}
	message := b.accuseLineMessage(b.theName(args.Target), where, b.Entities[weapon].Name)
	verdict := verdictWrong
	switch {
	case args.Target == m.Culprit && args.Place == m.Place && weapon == m.Weapon:
		verdict = verdictSolved
		message += "\n" + b.narration("solved", map[string]string{"{culprit}": b.Entities[m.Culprit].Name, "{victim}": b.Entities[m.Victim].Name,
			"{place}": b.crimePlace(), "{weapon}": b.Entities[m.Weapon].Name, "{motive}": b.motiveText()})
	default:
		message += "\n" + b.narration("wrong", map[string]string{"{accused}": capitalize(b.theName(args.Target))})
		if limit := WrongGuesses(b.Difficulty); limit > 0 && m.Wrong[view.ObserverID]+1 >= limit {
			verdict = verdictEscaped
			message += "\n" + b.narration("escaped", map[string]string{"{culprit}": b.Entities[m.Culprit].Name, "{motive}": b.motiveText()})
		}
	}
	return spatialEffect{kind: "mystery_accused", payload: EventPayload{Target: args.Target, ItemID: weapon, Body: args.Place, Verdict: verdict},
		message: message, entityID: view.ObserverID, entity: actor}, nil
}

// recordAccusation applies an accusation's outcome.
func (b *Town) recordAccusation(event Event) {
	m := *b.Mystery
	accuser, accused := event.ActorID, event.Payload.Target
	switch event.Payload.Verdict {
	case verdictSolved:
		m.Solved = accuser
		b.Mystery = &m
		return
	case verdictEscaped:
		m.Escaped = true
	}
	m.Wrong = maps.Clone(m.Wrong)
	if m.Wrong == nil {
		m.Wrong = map[string]int{}
	}
	m.Wrong[accuser]++
	b.Mystery = &m
	b.trustLess(accused, accuser, wrongCost)
	b.coolTo(accused, accuser)
	at := b.Entities[accuser].Placement.Cell
	for id, e := range b.Entities {
		if id == accuser || id == accused || e.Kind != Actor || !e.aware() || !b.withinEarshot(id, at, conversationReach) {
			continue
		}
		if s, err := b.sightOf(event.Scope, id); err == nil && s.hasTarget(accuser) {
			b.trustLess(id, accuser, overheardWrong)
		}
	}
}

// accusationLine tells an accusation in the chronicle.
func (b *Town) accusationLine(e Event) string {
	p := e.Payload
	where := "on the street"
	if p.Body == PlaceHome {
		where = "at home"
	}
	who := capitalize(b.called(e.ActorID))
	target := b.called(p.Target)
	weapon := b.Entities[p.ItemID].Name
	vars := map[string]string{"who": who, "target": target, "where": where, "weapon": weapon}
	line := b.chroniclePhrase("chronicle-accuse", "{who} accuses {target}, {where}, with the {weapon}.", vars)
	switch p.Verdict {
	case verdictSolved:
		return line + b.chroniclePhrase("chronicle-accuse-truth", " It's the truth.", nil)
	case verdictEscaped:
		culprit := b.called(b.Mystery.Culprit)
		return line + b.chroniclePhrase("chronicle-accuse-escaped", " It's wrong, and {culprit} gets away.", map[string]string{"culprit": culprit})
	}
	return line + b.chroniclePhrase("chronicle-accuse-wrong", " It's wrong.", nil)
}

func (b *Town) validAccusations() error {
	m := b.Mystery
	if m == nil || (m.Solved == "" && !m.Escaped && len(m.Wrong) == 0) {
		return nil
	}
	if b.ContentVersion < accuseVersion || !m.Found || (m.Solved != "" && m.Escaped) || (m.Solved != "" && b.Entities[m.Solved].Kind != Actor) {
		return fmt.Errorf("invalid accusation")
	}
	limit, spent := WrongGuesses(b.Difficulty), false
	for id, n := range m.Wrong {
		if b.Entities[id].Kind != Actor || n < 1 || (limit > 0 && n > limit) {
			return fmt.Errorf("invalid wrong accusations")
		}
		spent = spent || (limit > 0 && n == limit)
	}
	if m.Escaped != spent && m.Outcome != outcomeGotAway { // Never named, three days on (mystery_law.go).
		return fmt.Errorf("invalid escape")
	}
	return nil
}

// motiveText is why the culprit did it, in the pack's words with the victim
// named: “owed Alder Teacombe more money than they could ever pay back”. It
// is told only when the mystery ends, in the solved and escaped lines.
func (b *Town) motiveText() string {
	m := b.Mystery
	for _, x := range b.Content.Motives {
		if x.ID == m.Motive {
			return b.catalogMotiveText(x.ID, x.Text, b.Entities[m.Victim].Name)
		}
	}
	return ""
}

// journalAccuseLine tells the player's accusation in the journal in their
// own voice, from mysteryLawVersion: “I told Caspian Osei, “It was you…””.
func journalAccuseLine(b *Town, sentence string) (string, bool) {
	rest, ok := strings.CutPrefix(sentence, "You tell ")
	if !ok || b.ContentVersion < mysteryLawVersion || !strings.Contains(rest, ", “It was you, ") {
		return "", false
	}
	return "I told " + rest, true
}
