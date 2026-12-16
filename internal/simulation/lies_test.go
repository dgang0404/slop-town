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

// Residents make up rumors at the table about the person they're talking to.
// On seed 109 the clerk tells the guest that a townsperson saw them sit
// down. Someone who overheard it asks that townsperson later. They didn't
// see it, so the asker trusts the clerk less. The player, by the table, has
// it as an open lead. Who is named, and who asks, the seed decides.
func TestResidentsMakeUpRumors(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := rumorDay(t, 109) // Seed 48 while the workers sat by the table, 140 before the table kept their rhythm (workplace_floor.go).
	b := c.town
	told, checked := rumorsIn(c)
	if len(checked) != 1 {
		t.Fatal(checked)
	}
	check := checked[0]
	witness, asker := check.Payload.Target, check.ActorID
	var tl Event
	for _, e := range told {
		if e.ActorID == clerk && e.Payload.Target == guest && e.Payload.Dialogue.RumorWitness == witness && e.Tick < check.Tick {
			tl = e
		}
	}
	name := b.Entities[witness].Name
	t.Logf("%s, %s, is named; told at %d, checked at %d by %s", name, witness, tl.Tick, check.Tick, asker)
	if tl.Sequence == 0 || tl.Payload.Dialogue.Words != name+" told me "+b.pronounSubject(witness)+" saw you sit down." {
		t.Fatal(told)
	}
	if !isAny(b, check.Payload.Dialogue.Reply, "reply-witness-denied") || check.Payload.Dialogue.Words != named(c.town, "The clerk said you saw the guest sit down. Is that right?") {
		t.Fatal(check)
	}
	if b.Entities[asker].Trust[clerk] != -b.lieCost(asker, "") || b.distrusts(asker, clerk) {
		t.Fatal(b.Entities[asker].Trust)
	}
	for _, open := range b.openRumors(asker) {
		if open.Witness == witness {
			t.Fatal("the checked rumor is still open", open)
		}
	}
	accounts, err := b.Accounts(player)
	found := false
	for _, a := range accounts {
		found = found || a.Witness == name && a.Act == named(c.town, "the guest sit down") && a.AwaitingWitness() && a.Tellings[0].Teller == b.Entities[clerk].Name
	}
	if err != nil || !found {
		t.Fatal(accounts, err)
	}
	// Each person at the table remembers it in their own words.
	var clerkNote, guestNote, playerNote NotebookEntry
	for owner, note := range map[string]*NotebookEntry{clerk: &clerkNote, guest: &guestNote, player: &playerNote} {
		for _, e := range b.Notebooks[owner] {
			if e.Witness == witness && e.SourceSequence == tl.Sequence {
				*note = e
			}
		}
	}
	them := b.pronounObject(guest)
	if w := b.tableWords(clerkNote, clerk, ""); w != named(c.town, "I told the guest that ")+name+" saw "+them+" sit down." {
		t.Fatal(w)
	}
	if w := b.tableWords(guestNote, guest, ""); w != named(c.town, "The clerk told me that ")+name+" saw me sit down." {
		t.Fatal(w)
	}
	if w := b.asideWords(playerNote); w != named(c.town, "I heard the clerk tell the guest that ")+name+" saw "+them+" sit down." {
		t.Fatal(w)
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// Someone who overhears a rumor naming them knows at once whether they saw
// it. On seed 398 the guest names a townsperson within their hearing, who
// saw none of it and trusts the guest less for it, though one lie isn't
// enough to distrust them.
func TestTheNamedWitnessKnows(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	c := rumorDay(t, 398) // Seed 161 while the workers sat by the table, 123 before the table kept their rhythm (workplace_floor.go).
	b := c.town
	told, _ := rumorsIn(c)
	var named string
	for _, e := range told {
		w := e.Payload.Dialogue.RumorWitness
		if heard, ok := b.entryAt(w, e.Sequence); ok && heard.Witness == w && e.ActorID == guest && w != "town/player" {
			named = w
		}
	}
	if named == "" {
		t.Fatal("nobody named overheard it", told)
	}
	t.Log(named, b.Entities[named].Trust)
	if b.Entities[named].Trust[guest] != -b.lieCost(named, "") || b.distrusts(named, guest) {
		t.Fatal(b.Entities[named].Trust)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// The player can make up a rumor too. The guest checks it with the clerk at
// the table, the clerk didn't see the guest sit down, and the guest trusts
// the player less.
func TestThePlayerLies(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 42)
	walkTo(t, c, South, South)
	choices, err := c.DialogueChoices(player, guest)
	if err != nil {
		t.Fatal(err)
	}
	var lie *DialogueChoice
	for i := range choices {
		if choices[i].Line.Intent == rumorIntent && choices[i].Line.Topic == clerk {
			lie = &choices[i]
		}
	}
	// Each person's own pronouns (speech_pronouns.go).
	said := named(c.town, "The clerk told me ") + c.town.pronounSubject(clerk) + " saw you sit down."
	if lie == nil || lie.Words != "Make up: “"+said+"”" {
		t.Fatal(choices)
	}
	r := c.Submit(player, spatialProposal(c, "lie", ActionSpeak, ActionArgs{Target: guest, Speech: lie.Line}))
	if r.Status != "accepted" || r.Message != named(c.town, "You tell the guest, “")+said+named(c.town, "”\nThe guest replies, “Oh? Did ")+c.town.pronounSubject(clerk)+"?”" {
		t.Fatal(r)
	}
	if open := c.town.openRumors(guest); len(open) != 1 || open[0].Subject != player || open[0].Witness != clerk || open[0].About != guest {
		t.Fatal(open)
	}
	for c.clock.Tick() < 660 { // When they next talk, in the workers' rhythm (resident.go).
		if _, checked := rumorsIn(c); len(checked) > 0 {
			break
		}
		waitUntilTick(t, c, c.clock.Tick()+1)
	}
	_, checked := rumorsIn(c)
	if len(checked) != 1 || checked[0].ActorID != guest || checked[0].Payload.Target != clerk || !isAny(c.town, checked[0].Payload.Dialogue.Reply, "reply-witness-denied") {
		t.Fatal(checked)
	}
	t.Logf("checked at tick %d", checked[0].Tick)
	b := c.town
	if b.Entities[guest].Trust[player] != -lieCost {
		t.Fatal(b.Entities[guest].Trust)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range pages {
		if p.Conversation.Words == said && p.Conversation.IStarted {
			found = true
		}
	}
	if !found {
		t.Fatal("the lie isn't in the journal")
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// The player can follow up a rumor with its witness. A witness who saw it
// confirms it, and the teller is trusted more; one who didn't denies it, and
// the teller is trusted less.
func TestThePlayerChecksARumor(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	for _, saw := range []bool{false, true} {
		b := fullFeelingsTown(t, 42).town
		baker := workerID(t, b, 0)
		b.Notebooks = map[string][]NotebookEntry{
			player: {{Tick: 5, SourceSequence: 50, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk}},
		}
		if saw {
			b.Notebooks[baker] = []NotebookEntry{{Tick: 3, SourceSequence: 30, Subject: clerk, Action: ActionRest}}
		}
		questions := b.rumorQuestions(player, baker)
		if len(questions) != 1 || questions[0].Words != named(b, "The guest said you saw the clerk sit down. Is that right?") || len(b.rumorQuestions(player, guest)) != 0 {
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
