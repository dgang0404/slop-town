// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Shared events (the owner's decision, 13 December 2026). Trust grows when
// someone tells you about something you saw or heard yourself (trust.go),
// but friends who met at the café had nothing in common to tell: out and
// about, people noted only doors and someone sitting down. Now a game of
// cards or a kickabout that is played to the end is noted by everyone who
// played and everyone who could see a player, and a show by everyone who
// watched it (hobby_show.go). Each of these can be passed on, so "I saw Hana
// and Ravi playing cards" checks out with anyone else who was there, and
// trust can grow between people outside a family. The same rules hold for
// the player and for townsfolk, and nobody notes what they couldn't see.

var gameNotedAgain = seededNumber{"game noted again", 2 * 60, 4 * 60} // Minutes before the same game counts as news again for someone.

// noteGameWitnesses notes a game that has just been played to the end.
func (b *Town) noteGameWitnesses(event Event) {
	var players []string
	var action ActionKind
	switch p := event.Payload; {
	case p.Euchre != nil && p.Euchre.Phase == "over":
		players, action = seated(p.Euchre.Seats[:]), ActionCards
	case p.Bridge != nil && p.Bridge.Phase == "over":
		players, action = seated(p.Bridge.Seats[:]), ActionCards
	case p.Football != nil && p.Football.Phase == "over" && p.Football.Practice:
		players, action = append(seated(p.Football.Sides[0]), seated(p.Football.Sides[1])...), ActionFootball
	case p.Cricket != nil && p.Cricket.Phase == "over" && p.Cricket.Practice:
		players, action = append(seated(p.Cricket.Sides[0]), seated(p.Cricket.Sides[1])...), ActionCricket
	case p.Poker != nil && p.Poker.Phase == "over" && p.Poker.Practice:
		players, action = seated(p.Poker.Seats), ActionPoker
	default:
		return
	}
	if len(players) < 2 {
		return
	}
	for id, e := range b.Entities {
		if !e.aware() || b.notedGameLately(id, action, event.Tick) {
			continue
		}
		played := false
		for _, p := range players {
			played = played || p == id
		}
		if !played {
			view, err := b.sightOf(event.Scope, id)
			if err != nil {
				continue
			}
			seen := false
			for _, p := range players {
				seen = seen || view.hasTarget(p)
			}
			if !seen {
				continue
			}
		}
		// Named by two of the others, so the words fit whoever tells it.
		var others []string
		for _, p := range players {
			if p != id {
				others = append(others, p)
			}
		}
		entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: others[0], Action: action, Joined: played}
		if len(others) > 1 {
			entry.Target = others[1]
		}
		b.appendSighting(id, entry)
	}
}

func seated(seats []string) []string {
	var out []string
	for _, s := range seats {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// notedGameLately reports whether id already noted a game of this kind a
// little while ago: the same game, seen through its last few turns.
func (b *Town) notedGameLately(id string, action ActionKind, tick int64) bool {
	entries := b.Notebooks[id]
	for i := len(entries) - 1; i >= 0 && tick-entries[i].Tick < b.minutes(gameNotedAgain); i-- {
		if entries[i].Action == action {
			return true
		}
	}
	return false
}

func sharedGame(action ActionKind) bool {
	return action == ActionCards || action == ActionFootball || action == ActionCricket || action == ActionPoker
}

// gameAct is how a game reads when it's told: "Hana and Ravi playing cards",
// or for someone who played, "played cards with Hana and Ravi".
func (b *Town) gameAct(fact NotebookEntry, who, teller string) string {
	what := "cards"
	switch fact.Action {
	case ActionFootball:
		what = "football"
	case ActionCricket:
		what = "cricket"
	case ActionPoker:
		what = "poker"
	}
	named := who
	if fact.Target != "" {
		other := b.theName(fact.Target)
		if first := b.closeName(teller, fact.Target); first != "" {
			other = first
		}
		named = b.fillPhrase("observed-game-pair", who+" and "+other, map[string]string{"who": who, "other": other})
	}
	if fact.Joined {
		return b.fillPhrase("observed-game-played", "played "+what+" with "+named, map[string]string{"what": what, "named": named})
	}
	return b.fillPhrase("observed-game", named+" playing "+what, map[string]string{"what": what, "named": named})
}
