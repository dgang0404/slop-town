// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// untilFound plays a mystery town with the player at home until the body has
// been found and the town is up and about (9:00), or gives up.
func untilFound(t *testing.T, seed int64) (*Coordinator, bool) {
	t.Helper()
	c := mysteryTown(t, seed)
	awayFromIt(c)
	for minute := range 3 * minutesPerDay {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(seed, minute, r)
		}
		if c.town.Mystery.Found && c.town.ClockMinute(c.clock.Tick()) >= 9*60 {
			return c, true
		}
	}
	return c, false
}

// foundSomewhere is untilFound in the first town where the crime comes off, so that
// a test about what follows doesn't hang on one town's people.
func foundSomewhere(t *testing.T) *Coordinator {
	t.Helper()
	for seed := range int64(6) {
		if c, found := untilFound(t, seed+1); found {
			return c
		}
	}
	t.Fatal("no crime in six towns")
	return nil
}

// ask has the player, beside them, ask someone a line, and returns the reply.
func ask(t *testing.T, c *Coordinator, id, request string, line SpeechLine) Result {
	t.Helper()
	moveTo(c.town, "town/player", Placement{Cell: c.town.Entities[id].Placement.Cell})
	return c.Submit("town/player", spatialProposal(c, request, ActionSpeak, ActionArgs{Target: id, Speech: line}))
}

// nightSightings are someone's own sightings and sounds from the night.
func nightSightings(b *Town, id string) []NotebookEntry {
	var out []NotebookEntry
	for _, e := range b.Notebooks[id] {
		if e.Tick >= b.nightStart() && (!b.sized() || e.Tick < b.nightEnd()) && e.Reported == 0 && e.isObservation() {
			out = append(out, e)
		}
	}
	return out
}

// The evening is seen: housemates see someone go out and come home, people
// out on the street see who passes close by, and the culprit doesn't hear
// their own blow. Nothing is remembered on the street from afar.
func TestEveningSightings(t *testing.T) {
	t.Parallel()
	sawCulprit := 0
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		for id, notes := range b.Notebooks {
			for _, e := range notes {
				if !eveningAction(e.Action) {
					continue
				}
				if e.Tick < m.Evening-minutesPerDay || e.Target != "" {
					t.Fatal(seed, "a sighting outside the mystery's evening", e)
				}
				if e.Subject == m.Culprit && e.Action == ActionGoOut && b.homeOf(m.Culprit).livesIn(id) {
					sawCulprit++
				}
			}
			if id == m.Culprit && slices.ContainsFunc(notes, func(e NotebookEntry) bool { return e.Sound == Thud }) {
				t.Fatal(seed, "the culprit heard their own blow")
			}
		}
		if !restores(t, b, c) {
			t.Fatal(seed, b.Validate())
		}
	}
	if sawCulprit == 0 {
		t.Fatal("no housemate saw a culprit go out in 12 towns")
	}
}

// Asked “What did you see last night?”, a witness tells what they saw or
// heard, one thing at a time with the time, until they have told it all; the
// player keeps each as an account. Before the body is found, nobody is asked.
func TestAskingAboutLastNight(t *testing.T) {
	t.Parallel()
	early := mysteryTown(t, 0)
	m := early.town.Mystery
	var someone string
	for n := 1; n <= early.town.townsfolkCount(); n++ {
		if id := early.town.TownsfolkID(n); id != m.Victim && id != m.Culprit {
			someone = id
			break
		}
	}
	if r := ask(t, early, someone, "too-soon", LastNightLine); r.Status == "accepted" {
		t.Fatal("asked about last night before anything happened", r)
	}
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		for n := 1; n <= b.townsfolkCount(); n++ {
			w := b.TownsfolkID(n)
			saw := nightSightings(b, w)
			if w == m.Victim || w == m.Culprit || len(saw) == 0 || !b.Entities[w].aware() {
				continue
			}
			if b.keepsToThemselves(w, "town/player") {
				continue // They won't say, whatever they saw (values.go).
			}
			for i, fact := range saw {
				r := ask(t, c, w, fmt.Sprint("ask-", i), LastNightLine)
				want := "At " + b.spokenClock(b.ClockMinute(fact.Tick)) + ", I " + b.perceivedActTold(fact, w, "town/player") + "." // As said (spoken_time.go).
				if r.Status != "accepted" || !strings.Contains(r.Message, want) {
					t.Fatal(seed, w, i, r, want)
				}
			}
			if r := ask(t, c, w, "ask-again", LastNightLine); !b.saidAs("clue-last-night-done", replyIn(r.Message)) {
				t.Fatal(seed, "they went on", r)
			}
			accounts, _ := c.Accounts("town/player")
			if !slices.ContainsFunc(accounts, func(a HeardAccount) bool { return a.Witness == b.Entities[w].Name }) {
				t.Fatal(seed, "no account kept", accounts)
			}
			if !restores(t, c.town, c) {
				t.Fatal(seed, c.town.Validate())
			}
			return
		}
	}
	t.Fatal("nobody saw anything in 12 towns")
}

// The culprit says they were at home all evening and names someone who saw
// them there. Asking that person finds the lie out: the player and the
// witness both trust the culprit less.
func TestTheCulpritLies(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found || !c.town.Entities[c.town.Mystery.Culprit].aware() {
			continue
		}
		b := c.town
		m := b.Mystery
		w := b.alibiWitness("town/player")
		if w == "" || !b.Entities[w].aware() {
			continue
		}
		r := ask(t, c, m.Culprit, "ask-culprit", LastNightLine)
		want := " Ask " + b.Entities[w].Name + ". " + capitalize(b.pronounSubject(w)) + " saw me there."
		if r.Status != "accepted" || !strings.HasSuffix(replyIn(r.Message), want) || !b.saidAs("clue-alibi", strings.TrimSuffix(replyIn(r.Message), want)) {
			t.Fatal(seed, r, want)
		}
		accounts, _ := c.Accounts("town/player")
		if !slices.ContainsFunc(accounts, func(a HeardAccount) bool {
			return a.Witness == b.Entities[w].Name && a.Act == c.town.Entities[m.Culprit].Name+alibiAct && a.AwaitingWitness()
		}) {
			t.Fatal(seed, "the lie wasn't kept as an account to check", accounts)
		}
		playerTrust, witnessTrust := c.town.Entities["town/player"].Trust[m.Culprit], c.town.Entities[w].Trust[m.Culprit]
		moveTo(c.town, "town/player", Placement{Cell: c.town.Entities[w].Placement.Cell})
		choices, _ := c.town.DialogueChoices(c.scope, "town/player", w)
		question := "Said you saw " + b.pronounObject(m.Culprit) + alibiAct + ". Is that right?" // An alibi is about its teller.
		i := slices.IndexFunc(choices, func(d DialogueChoice) bool { return strings.HasSuffix(d.Words, question[len("Said"):]) })
		if i < 0 {
			t.Fatal(seed, "no way to check it", choices)
		}
		r = ask(t, c, w, "check", choices[i].Line)
		if !saysAny(c.town, r.Message, "reply-witness-denied") {
			t.Fatal(seed, "the witness vouched for them", r)
		}
		after := c.town
		if after.Entities["town/player"].Trust[m.Culprit] != playerTrust-lieCost || after.Entities[w].Trust[m.Culprit] >= witnessTrust {
			t.Fatal(seed, "the lie cost nothing", after.Entities["town/player"].Trust, after.Entities[w].Trust)
		}
		if !restores(t, after, c) {
			t.Fatal(seed, after.Validate())
		}
		return
	}
	t.Fatal("no culprit could be asked in 12 towns")
}

// Tampered clues are rejected: an alibi from someone who isn't the culprit,
// and an evening sighting in a town without a mystery.
func TestBrokenCluesAreRejected(t *testing.T) {
	t.Parallel()
	c := foundSomewhere(t)
	b := c.town
	m := b.Mystery
	b.Notebooks["town/player"] = append(b.Notebooks["town/player"], NotebookEntry{Tick: c.clock.Tick(), SourceSequence: 1 << 40,
		Subject: m.Victim, Action: ActionSpeak, Witness: m.Culprit, About: m.Victim, Alibi: true})
	if b.validateNotebooks(c.clock.Tick()) == nil {
		t.Fatal("an alibi from the victim was accepted")
	}
	plain := townWith(t, 1, TownTown, 0, -1, nil).town
	someone := plain.TownsfolkID(1)
	plain.Notebooks = map[string][]NotebookEntry{}
	plain.Notebooks[someone] = append(plain.Notebooks[someone], NotebookEntry{Tick: 1, SourceSequence: 1 << 40, Subject: plain.TownsfolkID(2), Action: ActionGoOut})
	if plain.validateNotebooks(1) == nil {
		t.Fatal("an evening sighting without a mystery was accepted")
	}
}

// replyIn is the words of the first reply in a message ("… replies, “…”").
func replyIn(message string) string {
	_, rest, _ := strings.Cut(message, "replies, “")
	reply, _, _ := strings.Cut(rest, "”")
	return reply
}
