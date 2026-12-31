// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// The other table talks while the workers check in with each other, so a
// listener in the right spot can hear both circles. Nobody is told to listen.
const (
	tableTalkWords   = "Shall we come back after closing?" // fallback when catalog unavailable
	tableTopic       = "table"
	maxOutgoing      = 10 // Placeholder scale from master design §13.1.
	introvertedLevel = 3  // At or below this, someone is introverted in the moment and lets others answer for the table.
	outgoingLevel    = 7  // At or above this, someone is outgoing in the moment.
	middleOutgoing   = 5  // Where the player starts, in the middle of the scale.
)

// Seeded: each draws its own (seeded_number.go).
var tableAsksEvery = seededNumber{"table asks every", 40, 90} // Minutes, or so, between one stock question at the street's table and the next.

var tableRoles = []string{"guest", "clerk"}

func seededOutgoing(draw uint64) int { return 1 + int(draw%maxOutgoing) }

// The guest and the clerk sit at a table on a corner of the street. The
// workplace is a building of its own now (workplace_floor.go), so no corner
// is in sight of its inside.
func (b *Town) addSecondTable(prefix string) error {
	for _, y := range []int{roomHeight - 1, 0} {
		at := Placement{Cell: CellPosition{FloorID: b.FloorID, X: 0, Y: y}}
		if !b.isFloorCell(at.Cell) || b.Cells[y][0].SpaceID != b.StreetID {
			continue
		}
		b.Entities[prefix+"guest"] = SpatialEntity{Name: "guest", Kind: Actor, Placement: at, Seated: true}
		b.Entities[prefix+"clerk"] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: at, Seated: true}
		return nil
	}
	return fmt.Errorf("no street corner hides the second table")
}

func (b *Town) validSecondTable(prefix string) bool {
	guest, clerk := b.Entities[prefix+"guest"], b.Entities[prefix+"clerk"]
	return guest.Kind == Actor && clerk.Kind == Actor
}

// Two of the people sitting at the table talk during the workers' check-in,
// unless either is busy with this turn's action. Whoever sits there talks:
// the two who keep the table, or anyone else who sat down (step 3, part 2).
// A seeded roll for the turn, weighted by how outgoing each is, decides who
// opens.
func (b *Town) tableTalk(primary Event, t table) spatialEffect {
	first, second, ok := b.tablePair(primary, t)
	if !ok {
		return spatialEffect{}
	}
	// Sitting down together must not bypass a recent chat in the street.
	if b.isTownsfolk(first) && b.isTownsfolk(second) {
		if last, ok := b.Entities[first].SmallTalked[second]; ok && primary.Tick-last < b.smallTalkGap(first, second, primary.Tick) && !b.sawTogether(first, second, last, primary.Tick) {
			return spatialEffect{}
		}
	}
	speaker, listener := first, second
	circle := b.circleAt(t)
	if !opensTable(b.Seed, b.tableKey(t, primary.Tick), b.readinessIn(first, circle), b.readinessIn(second, circle)) {
		speaker, listener = second, first
	}
	x := Exchange{Words: b.tableTalkQuestion(), Statement: SpeechLine{Topic: tableTopic, Intent: "aside"}}
	if b.talksOverAtTable(listener, speaker, primary.Tick) {
		// The irritated listener talks over the one who started, and asks it themselves.
		x.CutIn = speaker
		speaker, listener = listener, speaker
	} else if b.complains(speaker) {
		// Someone irritated complains instead of the usual question.
		x.Words, x.Reply, x.Complaint = b.complaintBody(), b.complaintHearReply(), true
	} else if s, l, ok := b.residentConsoles(speaker, listener); ok {
		// A warm resident consoles the other, whose feeling shows (ways.go).
		speaker, listener = s, l
		x.Words, x.Reply, x.Consoled = b.consoleWords(), b.consoleReply(), true
	} else if check := b.followUpRumor(primary.Scope, speaker, listener); check.kind != "" {
		// A rumor naming the other person as its witness gets checked first.
		return check
	} else if check := b.followUpRumor(primary.Scope, listener, speaker); check.kind != "" {
		return check
	} else if fix := b.residentCorrection(speaker, listener); fix.kind != "" {
		// Someone named in a rumor the other heard sets the record straight.
		return fix
	} else if fix := b.residentCorrection(listener, speaker); fix.kind != "" {
		return fix
	} else if confront := b.residentConfront(speaker, listener); confront.kind != "" {
		// Someone who found out the other's lie tells them so (confront.go).
		return confront
	} else if confront := b.residentConfront(listener, speaker); confront.kind != "" {
		return confront
	} else if pass, ok := b.residentPassRumor(speaker, listener, primary.Tick); ok {
		b.fillPassedRumor(&x, pass, speaker, listener)
	} else if witness := b.residentRumor(speaker, listener, primary.Tick); witness != "" {
		x.Words, x.Reply, x.RumorWitness = b.rumorWords(witness, listener), b.rumorReplyFor(witness), witness
	} else if effect, ok := b.tableFollowUp(primary, speaker, listener); ok {
		return effect // What's on their mind, and the thread from it (resident_follow_up.go).
	} else if b.MinuteClock && !(b.isTownsfolk(speaker) && b.isTownsfolk(listener)) &&
		!b.chance("table/question", b.tableKey(t, primary.Tick), uint64(b.number(tableAsksEvery)), 1) {
		return spatialEffect{} // The two who keep the table don't ask it every minute.
	}
	if b.isTownsfolk(speaker) && b.isTownsfolk(listener) {
		b.markChat(speaker, listener, primary.Tick) // They've talked: no small talk straight after.
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

// tablePair is the two at the table who talk this turn: of those sitting
// there, not the player and not part of this turn's action, the two who
// keep the table first, then the rest in a seeded order for the turn.
func (b *Town) tablePair(primary Event, t table) (string, string, bool) {
	prefix := url.PathEscape(b.WorldID) + "/"
	var keepers, others []string
	for _, id := range b.circleAt(t) {
		if id == b.playerID() || id == primary.ActorID || id == primary.Payload.Target {
			continue
		}
		if slices.Contains(tableRoles, strings.TrimPrefix(id, prefix)) {
			keepers = append(keepers, id)
		} else {
			others = append(others, id)
		}
	}
	slices.SortFunc(keepers, func(x, y string) int { // The guest, then the clerk.
		return slices.Index(tableRoles, strings.TrimPrefix(x, prefix)) - slices.Index(tableRoles, strings.TrimPrefix(y, prefix))
	})
	if len(others) > 1 {
		i := int(seededSample(b.Seed, "table-pair", b.tableKey(t, primary.Tick)) % uint64(len(others)))
		others = append(others[i:], others[:i]...)
	}
	talkers := append(keepers, others...)
	if len(talkers) < 2 {
		return "", "", false
	}
	return talkers[0], talkers[1], true
}

// tableKey is the turn's draw for one table: the street's keeps the tick, so
// its talk goes as before; each café's and pub's has its own.
func (b *Town) tableKey(t table, tick int64) uint64 {
	if t.street {
		return uint64(tick)
	}
	return uint64(tick) ^ seededSample(b.Seed, "table/"+t.floor, 0)
}

// opensTable reports whether the first person (outgoing first) speaks before
// the second (outgoing second) on this tick. A person twice as outgoing is
// twice as likely to open.
func opensTable(seed int64, key uint64, first, second int) bool {
	total := first + second
	if first <= 0 || second <= 0 {
		return first >= second
	}
	return int(seededSample(seed, "table-opener", key)%uint64(total)) < first
}

// Someone who sat at the table retells their own exchange in the first person.
func (b *Town) tableWords(fact NotebookEntry, owner, asker string) string {
	if fact.GroupQuestion != "" {
		if asker == fact.Subject {
			return b.askLineMessage(fact.GroupQuestion)
		}
		return b.theWhoCap(b.Entities[fact.Subject].Name) + ": “" + fact.GroupQuestion + "”"
	}
	if fact.Complaint {
		return b.complaintTableWords(fact, owner, asker)
	}
	if fact.Witness != "" {
		return b.rumorTableWords(fact, owner, asker)
	}
	other := b.theWho(b.Entities[fact.Subject].Name)
	if asker == fact.Subject {
		other = "you"
	}
	question := b.phrase("table-retell-question", " whether we should come back after closing.")
	if fact.Target != owner && fact.Target != fact.Subject {
		// This owner sat with them while one asked the other.
		speaker, addressed := b.theWho(b.Entities[fact.Subject].Name), b.theWho(b.Entities[fact.Target].Name)
		if asker == fact.Subject {
			speaker = "you"
		}
		if asker == fact.Target {
			addressed = "you"
		}
		fallback := "At the table, " + speaker + " asked " + addressed + question
		return b.fillPeoplePhrase("table-retell-at", fallback, map[string]string{"speaker": speaker, "addressed": addressed, "question": question})
	}
	if fact.Target == owner {
		fallback := "I asked " + other + question
		return b.fillPeoplePhrase("table-retell-i-asked", fallback, map[string]string{"other": other, "question": question})
	}
	if other == "you" {
		return b.fillPeoplePhrase("table-retell-you-asked-me", "You asked me"+question, map[string]string{"question": question})
	}
	name := b.Entities[fact.Subject].Name
	fallback := b.theWhoCap(name) + " asked me" + question
	return b.fillPeoplePhrase("table-retell-they-asked-me", fallback, map[string]string{"name": name, "question": question})
}

func (b *Town) tableTalkQuestion() string {
	return b.phrase("table-talk-question", tableTalkWords)
}
