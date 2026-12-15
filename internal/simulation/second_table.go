// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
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

var tableRoles = []string{"guest", "clerk"}

func seededOutgoing(draw uint64) int { return 1 + int(draw%maxOutgoing) }

// The guest and the clerk sit around the corner from the shop, out of sight of
// the inside station even with the door open.
func (b *Town) addSecondTable(prefix string) error {
	door := b.Entities[prefix+"door"].Placement
	inside := door.Cell
	inside.X++
	walls := b.maskFor(b.FloorID)
	for y, row := range b.Cells {
		for x, cell := range row {
			walls[y][x] = cell.Wall
		}
	}
	for _, y := range []int{roomHeight - 1, 0} {
		at := door
		at.Cell.X, at.Cell.Y = 0, y
		if !b.isFloorCell(at.Cell) || b.Cells[y][0].SpaceID != b.StreetID || walls.canSee(0, y, inside.X, inside.Y) {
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

// Someone at the table speaks to the other during the workers' check-in,
// unless either of them is busy with this turn's action. At first the guest
// always opened. From tableOpenerVersion each might, and a seeded roll for the
// turn weighted by their outgoing level decides who does.
func (b *Town) tableTalk(primary Event) spatialEffect {
	if b.ContentVersion < secondTableVersion {
		return spatialEffect{}
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	guest, clerk := prefix+"guest", prefix+"clerk"
	g, c := b.Entities[guest], b.Entities[clerk]
	if g.Kind != Actor || c.Kind != Actor || g.Placement.Cell != c.Placement.Cell ||
		primary.ActorID == guest || primary.ActorID == clerk || primary.Payload.Target == guest || primary.Payload.Target == clerk {
		return spatialEffect{}
	}
	speaker, listener := guest, clerk
	if b.ContentVersion >= tableOpenerVersion && !opensTable(b.Seed, primary.Tick, b.readinessIn(guest, b.tableCircle()), b.readinessIn(clerk, b.tableCircle())) {
		speaker, listener = clerk, guest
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
		x.Words, x.Reply, x.RumorWitness = b.rumorWords(witness), b.rumorReplyFor(witness), witness
	} else if effect, ok := b.tableFollowUp(primary, speaker, listener); ok {
		return effect // What's on their mind, and the thread from it (resident_follow_up.go).
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

// opensTable reports whether the first person (outgoing first) speaks before
// the second (outgoing second) on this tick. A person twice as outgoing is
// twice as likely to open.
func opensTable(seed int64, tick int64, first, second int) bool {
	total := first + second
	if first <= 0 || second <= 0 {
		return first >= second
	}
	return int(seededSample(seed, "table-opener", uint64(tick))%uint64(total)) < first
}

// Someone who sat at the table retells their own exchange in the first person.
func (b *Town) tableWords(fact NotebookEntry, owner, asker string) string {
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
