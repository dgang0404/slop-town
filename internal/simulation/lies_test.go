// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"strings"
	"testing"
)

func rumorsIn(c *Coordinator) (told, checked []Event) {
	for _, e := range c.History() {
		x := e.Payload.Dialogue
		if e.Kind != "actors_conversed" {
			continue
		}
		if x.RumorWitness != "" {
			told = append(told, e)
		}
		if x.Statement.Intent == "ask_witness" {
			checked = append(checked, e)
		}
	}
	return told, checked
}

// rumorDay runs a seeded day with the player standing by the table.
func rumorDay(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c := fullFeelingsTown(t, seed)
	moveTo(c.town, "town/player", c.town.Entities["town/guest"].Placement)
	waitUntilTick(t, c, 660)
	return c
}

// The player can follow up a rumor with its witness. A witness who saw it
// confirms it, and the teller is trusted more; one who didn't denies it, and
// the teller is trusted less. Only sitting down can be seen that way: a
// rumor of something worth a dispute (rumorAct) was made up, and its
// witness denies it even having seen the person sit down.
func TestThePlayerChecksARumor(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	for _, c := range []struct{ sighting, sitting bool }{{false, false}, {true, true}, {true, false}} {
		saw := c.sighting && c.sitting
		b := fullFeelingsTown(t, 42).town
		if c.sitting {
			b.Phrases = maps.Clone(b.Phrases) // A town without the list: every rumor is sitting down.
			delete(b.Phrases, "words-rumor_act")
		}
		baker := workerID(t, b, 0)
		b.Notebooks = map[string][]NotebookEntry{
			player: {{Tick: 5, SourceSequence: 50, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk}},
		}
		if c.sighting {
			b.Notebooks[baker] = []NotebookEntry{{Tick: 3, SourceSequence: 30, Subject: clerk, Action: ActionRest}}
		}
		questions := b.rumorQuestions(player, baker)
		if len(questions) != 1 || questions[0].Words != named(b, "The guest said you saw the clerk"+b.rumorAct(clerk, baker)+". Is that right?") || len(b.rumorQuestions(player, guest)) != 0 {
			t.Fatal(questions)
		}
		view := Observation{ObserverID: baker, Scope: Scope{"town", "main"}}
		x := b.answer(player, view, questions[0])
		want, trust := b.witnessDeniedReply(baker), -lieCost
		if saw {
			want, trust = named(b, "I saw the clerk sit down."), 1
		}
		if !strings.HasPrefix(x.Reply, strings.TrimSuffix(want, ".")) {
			t.Fatal(saw, x.Reply)
		}
		e := Event{Kind: "actors_conversed", Tick: 6, Sequence: 60, ActorID: player, Payload: EventPayload{Target: baker, Dialogue: x}}
		if !b.recordRumor(e) {
			t.Fatal("not recorded")
		}
		b.advanceTrust([]Event{e})
		if b.Entities[player].Trust[guest] != trust || len(b.openRumors(player)) != 0 {
			t.Fatal(saw, b.Entities[player].Trust, b.openRumors(player))
		}
		if accounts, _ := b.Accounts(player); saw == (len(accounts) == 0) {
			t.Fatal("after checking", saw, accounts)
		}
		if err := b.validateNotebooks(6); err != nil {
			t.Fatal(saw, err)
		}
	}
}

// Distrust lowers the company shift, and makes a resident more ready to lie.
func TestDistrust(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := fullFeelingsTown(t, 1).town
	circle := []string{guest, clerk, player}
	count := func() (n int) {
		for tick := int64(1); tick <= 1200; tick++ {
			if b.residentRumor(guest, clerk, tick) != "" {
				n++
			}
		}
		return n
	}
	before, calm := b.companyShift(guest, circle), count()
	b.trustLess(guest, clerk, 1)
	if b.Entities[guest].Trust[clerk] != -1 || b.distrusts(guest, clerk) || b.companyShift(guest, circle) != before {
		t.Fatal(b.Entities[guest].Trust)
	}
	b.trustLess(guest, clerk, 2)
	if !b.distrusts(guest, clerk) || b.companyShift(guest, circle) != before-1 {
		t.Fatal(b.companyShift(guest, circle), before)
	}
	wary := count()
	if calm == 0 || wary <= calm {
		t.Fatal(calm, wary)
	}
	t.Logf("rumors in 1200 ticks: %d, distrusting: %d", calm, wary)
	// Never to someone trusted, and trust climbs back through zero.
	g := b.Entities[guest]
	g.Trust = map[string]int{clerk: trustedLevel}
	b.Entities[guest] = g
	if count() != 0 {
		t.Fatal("lied to someone trusted")
	}
	b.trustLess(guest, clerk, trustedLevel)
	if b.Entities[guest].Trust != nil {
		t.Fatal(b.Entities[guest].Trust)
	}
	b.trustLess(guest, clerk, 20)
	if b.Entities[guest].Trust[clerk] != -maxAffection {
		t.Fatal(b.Entities[guest].Trust)
	}
}

func TestSavedRumorsAreChecked(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 42)
	baker := workerID(t, c.town, 0)
	waitUntilTick(t, c, 2)
	good := NotebookEntry{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, Witness: baker, About: player}
	for _, tc := range []struct {
		name  string
		notes []NotebookEntry
		trust map[string]int
		ok    bool
	}{
		{"rumor", []NotebookEntry{good}, nil, true},
		{"distrust", nil, map[string]int{guest: -4}, true},
		{"about the witness", []NotebookEntry{{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, Witness: baker, About: baker}}, nil, false},
		{"no witness", []NotebookEntry{{Tick: 1, SourceSequence: 5, Subject: guest, Action: ActionSpeak, About: player}}, nil, false},
		{"denied", []NotebookEntry{good, {Tick: 1, SourceSequence: 6, Subject: baker, Action: ActionSpeak, Checked: 5, Denied: true}}, nil, true},
		{"wrong witness", []NotebookEntry{good, {Tick: 1, SourceSequence: 6, Subject: clerk, Action: ActionSpeak, Checked: 5, Denied: true}}, nil, false},
		{"nothing checked", []NotebookEntry{{Tick: 1, SourceSequence: 6, Subject: baker, Action: ActionSpeak, Checked: 5, Denied: true}}, nil, false},
	} {
		b := *c.town
		b.Entities = maps.Clone(c.town.Entities)
		b.Notebooks = map[string][]NotebookEntry{}
		if tc.notes != nil {
			b.Notebooks[player] = tc.notes
		}
		me := b.Entities[player]
		me.Trust, me.TrustFade = tc.trust, nil
		for who := range tc.trust {
			me.TrustFade = map[string]int{who: b.trustStepOf(player)} // Each level fades in its own time (fading.go).
		}
		b.Entities[player] = me
		if got := restores(t, &b, c); got != tc.ok {
			t.Fatal(tc.name, got)
		}
	}
}
