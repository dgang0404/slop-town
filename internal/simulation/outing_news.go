// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// News from a day or an evening out (docs/plans/pastimes.md). A race at the
// baths, a dive that went well or didn't, a dance, something rare through
// the telescope, and a good story or song at the inn are seen by whoever's there, and worth telling to somebody who
// wasn't, by the rules for all news (worth_telling.go). It's written down once
// an evening for the same two people, so two who dance all night are one piece
// of news. Nobody's own doings are their news about themselves.
const (
	SightRace    ActionKind = "raced_home"      // Subject won, and Target lost.
	SightDive    ActionKind = "dived_well"      // Subject went in clean.
	SightFlop    ActionKind = "dived_badly"     // Subject didn't.
	SightDancing ActionKind = "danced_with"     // Subject and Target.
	SightRareSky ActionKind = "saw_rare_sky"    // Subject found Sky through the telescope.
	SightStory   ActionKind = "told_story"      // Subject told a good one by the inn's fire (fireside.go),
	SightSong    ActionKind = "sang_song"       // or sang one.
	SightHouseUp ActionKind = "finished_house"  // Subject did the last of a new house (building_site.go),
	SightDown    ActionKind = "brought_it_down" // or the last of taking a building down (building_ruin.go).
)

var outingNewsIDs = []string{"observed-race", "observed-dive", "observed-flop", "observed-dancing", "observed-rare-sky", "observed-house-up", "observed-brought-down"}

// outingLines are the phrase for each, and what to say with no catalog.
var outingLines = map[ActionKind][2]string{
	SightRace:    {"observed-race", "{who} beat {other} in a race at the baths"},
	SightDive:    {"observed-dive", "{who} dive in with hardly a splash"},
	SightFlop:    {"observed-flop", "{who} dive in stomach first"},
	SightDancing: {"observed-dancing", "{who} dancing with {other}"},
	SightRareSky: {"observed-rare-sky", "{who} find {thing} through the telescope"},
	SightStory:   {"observed-fireside-story", "{who} hold the whole inn still with a story"},
	SightSong:    {"observed-fireside-song", "{who} sing at the inn, and sing well"},
	SightHouseUp: {"observed-house-up", "{who} finish off a new house"},
	SightDown:    {"observed-brought-down", "{who} bring the last of a building down"},
}

func outingSight(a ActionKind) bool { return outingLines[a][0] != "" }

// outingSeen is what an event looked like to somebody there, if it's any news.
func outingSeen(event Event) (NotebookEntry, bool) {
	p := event.Payload
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID}
	switch event.Kind {
	case racedKind:
		entry.Action, entry.Target = SightRace, p.Target
		if p.Verdict == "lost" {
			entry.Subject, entry.Target = p.Target, event.ActorID
		}
	case dancedKind:
		entry.Action, entry.Target = SightDancing, p.Target
	case swamKind:
		if p.Body != diveBody {
			return entry, false // Swimming lengths is nobody's news.
		}
		entry.Action = SightDive
		if p.Verdict == "badly" {
			entry.Action = SightFlop
		}
	case stargazedKind:
		s, ok := skySightOf(p.Verdict)
		if !ok || rarityWeight[s.rarity] > rarityWeight[rarityRare] {
			return entry, false
		}
		entry.Action, entry.Sky = SightRareSky, s.key
	case firesideKind:
		if p.Verdict != fireWell {
			return entry, false // One that fell flat is nobody's news.
		}
		entry.Action = SightStory
		if ActionKind(p.Body) == ActionSong {
			entry.Action = SightSong
		}
	case siteWorked:
		if p.Council == nil || !slices.ContainsFunc(p.Council.Builds, func(x Build) bool { return x.Asker == p.Target && x.finished() && len(x.Fitted) == 0 }) {
			return entry, false // The rest of the days it takes are nobody's news.
		}
		entry.Action = SightHouseUp
	case ruinWorked:
		if p.Ruin == nil || p.Ruin.By != event.ActorID || p.Ruin.Up > 0 || p.Ruin.Down != townDay(event.Tick) {
			return entry, false
		}
		entry.Action = SightDown
	default:
		return entry, false
	}
	return entry, p.Verdict != "no"
}

// noteOuting writes it down for everyone who saw it.
func (b *Town) noteOuting(event Event) {
	seen, ok := outingSeen(event)
	if !ok {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor || !e.aware() || id == seen.Subject || id == seen.Target || b.notedOutingToday(id, seen) {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(seen.Subject) || seen.Target != "" && !view.hasTarget(seen.Target) {
			continue
		}
		b.appendSighting(id, seen)
	}
}

// notedOutingToday reports whether they've this down already today.
func (b *Town) notedOutingToday(owner string, seen NotebookEntry) bool {
	entries := b.Notebooks[owner]
	for i := len(entries) - 1; i >= 0 && townDay(entries[i].Tick) == townDay(seen.Tick); i-- {
		e := entries[i]
		if e.Action != seen.Action || e.Sky != seen.Sky || e.Reported != 0 {
			continue
		}
		if e.Subject == seen.Subject && e.Target == seen.Target || seen.Action == SightDancing && e.Subject == seen.Target && e.Target == seen.Subject {
			return true
		}
	}
	return false
}

// outingPhrase is what somebody says they saw.
func (b *Town) outingPhrase(fact NotebookEntry, who, me, you, teller string) string {
	vars := map[string]string{"who": who}
	if fact.Target != "" {
		other := b.theName(fact.Target)
		if first := b.closeName(teller, fact.Target); first != "" {
			other = first
		}
		switch fact.Target {
		case me:
			other = "me"
		case you:
			other = "you"
		}
		vars["other"] = other
	}
	if s, ok := skySightOf(fact.Sky); ok {
		vars["thing"] = s.name
	}
	line := outingLines[fact.Action]
	return b.fillPhrase(line[0], fillVars(line[1], vars), vars)
}

// validOutingSeen checks a note of one: somebody in Target where it takes two,
// and something rare where it's the sky.
func (b *Town) validOutingSeen(e NotebookEntry) error {
	two := slices.Contains([]ActionKind{SightRace, SightDancing}, e.Action)
	if two != (e.Target != "") || two && b.Entities[e.Target].Kind != Actor {
		return fmt.Errorf("invalid company in a sighting of %q", e.Action)
	}
	if _, ok := skySightOf(e.Sky); ok != (e.Action == SightRareSky) {
		return fmt.Errorf("invalid sky in a sighting of %q", e.Action)
	}
	return nil
}
