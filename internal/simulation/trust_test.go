// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"testing"
)

// trustTown has the porter sit down at sequence 100, seen by the player and
// the baker. The guest, who didn't see it, heard it from the player at 110.
func trustTown(t *testing.T) *Town {
	t.Helper()
	const player, guest = "town/player", "town/guest"
	b := fullFeelingsTown(t, 42).town
	baker, porter := workerID(t, b, 0), workerID(t, b, 1)
	sat := NotebookEntry{Tick: 3, SourceSequence: 100, Subject: porter, Action: ActionRest}
	b.Notebooks = map[string][]NotebookEntry{
		player: {sat},
		baker:  {sat},
		guest:  {{Tick: 4, SourceSequence: 110, Subject: player, Action: ActionSpeak, Reported: 100}},
	}
	return b
}

func told(teller, listener string, source uint64, intent string) Event {
	return Event{Kind: "actors_conversed", ActorID: teller, Payload: EventPayload{Target: listener,
		Dialogue: Exchange{SpeakerSource: source, Statement: SpeechLine{Intent: intent, Source: source}}}}
}

// Telling someone what they saw themselves makes them trust your word a step
// more. Telling someone who didn't see it proves nothing.
func TestAMatchingAccountEarnsTrust(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := trustTown(t)
	baker := workerID(t, b, 0)
	b.advanceTrust([]Event{told(player, baker, 100, "share"), told(player, clerk, 100, "share")})
	if b.Entities[baker].Trust[player] != 1 || b.Entities[clerk].Trust != nil || b.Entities[player].Trust != nil {
		t.Fatal(b.Entities[baker].Trust, b.Entities[clerk].Trust, b.Entities[player].Trust)
	}
	// Passing on what you heard counts too, if the listener saw it: the guest
	// retells the player's account to the baker.
	b.advanceTrust([]Event{told(guest, baker, 110, "relay")})
	if b.Entities[baker].Trust[guest] != 1 {
		t.Fatal(b.Entities[baker].Trust)
	}
	// Trust and affection move separately.
	if b.Entities[baker].Affection != nil {
		t.Fatal(b.Entities[baker].Affection)
	}
}

// Asking the witness about an account and hearing it confirmed makes you
// trust whoever passed it on.
func TestACheckedLeadEarnsTrust(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	b := trustTown(t)
	porter := workerID(t, b, 1)
	// The porter told the player they sat down, and the player passed it on
	// to the guest. The guest asks the porter, the witness.
	b.Notebooks[porter] = []NotebookEntry{{Tick: 3, SourceSequence: 100, Subject: porter, Action: ActionRest}}
	b.Notebooks[player] = append(b.Notebooks[player], NotebookEntry{Tick: 3, SourceSequence: 105, Subject: porter, Action: ActionSpeak, Reported: 100})
	b.Notebooks[guest] = []NotebookEntry{{Tick: 4, SourceSequence: 110, Subject: player, Action: ActionSpeak, Reported: 105}}
	line := SpeechLine{Topic: porter, Intent: "ask_witness", Source: 110}
	view := Observation{ObserverID: porter, Scope: Scope{"town", "main"}}
	x := b.answer(guest, view, DialogueChoice{Line: line, Words: "Did you sit down, as the player said?"})
	if x.Statement != line || x.ReplySource != 100 {
		t.Fatal("the witness should confirm, and version 51 keeps the account on the question", x)
	}
	confirmed := Event{Kind: "actors_conversed", ActorID: guest, Payload: EventPayload{Target: porter, Dialogue: x}}
	unconfirmed := confirmed
	unconfirmed.Payload.Dialogue.ReplySource = 0
	b.advanceTrust([]Event{unconfirmed})
	if b.Entities[guest].Trust != nil {
		t.Fatal("trust without a confirmation", b.Entities[guest].Trust)
	}
	b.advanceTrust([]Event{confirmed})
	if b.Entities[guest].Trust[player] != 1 || b.Entities[guest].Trust[porter] != 0 {
		t.Fatal(b.Entities[guest].Trust)
	}
}

// A trusted person at the table makes someone readier to speak, on top of a
// liked one. The shift still stops at +3.
func TestTrustedCompany(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := trustTown(t)
	circle := []string{guest, clerk, player}
	if got := b.companyShift(guest, circle); got != 0 {
		t.Fatal(got)
	}
	g := b.Entities[guest]
	g.Trust = map[string]int{player: trustedLevel - 1}
	b.Entities[guest] = g
	if got := b.companyShift(guest, circle); got != 0 {
		t.Fatal("trusted too soon", got)
	}
	g.Trust = map[string]int{player: trustedLevel}
	b.Entities[guest] = g
	if got := b.companyShift(guest, circle); got != 1 {
		t.Fatal(got)
	}
	g.Affection = map[string]int{clerk: likedLevel}
	b.Entities[guest] = g
	if got := b.companyShift(guest, circle); got != 2 {
		t.Fatal(got)
	}
	// Most familiar too: +3, and no more.
	b.Notebooks[guest] = append(b.Notebooks[guest], NotebookEntry{Action: ActionIntroduce, Subject: player, Target: guest})
	if got := b.companyShift(guest, circle); got != 3 {
		t.Fatal(got)
	}
}

func TestSavedTrustIsChecked(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 42)
	for _, tc := range []struct {
		name  string
		trust map[string]int
		ok    bool
	}{
		{"trusted", map[string]int{guest: 3}, true},
		{"self", map[string]int{player: 1}, false},
		{"thing", map[string]int{"town/workplace-1/supplies": 1}, false},
		{"zero", map[string]int{guest: 0}, false},
		{"too much", map[string]int{guest: 11}, false},
	} {
		b := *c.town
		b.Entities = maps.Clone(c.town.Entities)
		me := b.Entities[player]
		me.Trust, me.TrustFade = tc.trust, map[string]int{}
		for who := range tc.trust {
			me.TrustFade[who] = b.trustStepOf(player) // Each level fades in its own time (fading.go).
		}
		b.Entities[player] = me
		if got := restores(t, &b, c); got != tc.ok {
			t.Fatal(tc.name, got)
		}
	}
}
