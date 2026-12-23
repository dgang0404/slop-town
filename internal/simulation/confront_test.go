// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// foundAlibiLie plays a found mystery town until the player has the culprit's
// alibi and its witness's denial, standing beside the culprit.
func foundAlibiLie(t *testing.T, seed int64) (*Coordinator, bool) {
	t.Helper()
	c, found := untilFound(t, seed)
	if !found || !c.town.Entities[c.town.Mystery.Culprit].aware() {
		return nil, false
	}
	m := c.town.Mystery
	w := c.town.alibiWitness(player)
	if w == "" || !c.town.Entities[w].aware() {
		return nil, false
	}
	if r := ask(t, c, m.Culprit, "ask-culprit", LastNightLine); r.Status != "accepted" {
		t.Fatal(seed, r)
	}
	moveTo(c.town, player, Placement{Cell: c.town.Entities[w].Placement.Cell})
	choices, _ := c.town.DialogueChoices(c.scope, player, w)
	i := slices.IndexFunc(choices, func(d DialogueChoice) bool { return d.Line.Intent == "ask_witness" })
	if i < 0 {
		return nil, false
	}
	if r := ask(t, c, w, "check", choices[i].Line); !saysAny(c.town, r.Message, "reply-witness-denied") {
		return nil, false
	}
	moveTo(c.town, player, Placement{Cell: c.town.Entities[m.Culprit].Placement.Cell})
	return c, true
}

func confrontChoice(t *testing.T, c *Coordinator, who string) (DialogueChoice, bool) {
	t.Helper()
	choices, err := c.town.DialogueChoices(c.scope, player, who)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(choices, func(d DialogueChoice) bool { return d.Line.Intent == confrontIntent })
	if i < 0 {
		return DialogueChoice{}, false
	}
	return choices[i], true
}

// Having found out the culprit's alibi, the player can tell them so, once.
// The culprit answers by their nature, the confrontation is kept in both
// notebooks and the player's story, and the town restores from its save.
func TestConfrontingALie(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := range int64(16) {
		c, ok := foundAlibiLie(t, seed)
		if !ok {
			continue
		}
		b := c.town
		m := b.Mystery
		choice, ok := confrontChoice(t, c, m.Culprit)
		lie := b.liesToConfront(player, m.Culprit)[0]
		if !ok || choice.Words != b.confrontWords(lie, m.Culprit) {
			t.Fatal(seed, "no way to confront the culprit", choice)
		}
		want := b.confrontResponse(lie, player, m.Culprit)
		r := ask(t, c, m.Culprit, "confront", choice.Line)
		if r.Status != "accepted" || !saysReply(c.town, confrontReplyID(want, true), r.Message) {
			t.Fatal(seed, r, want)
		}
		seen[want] = true
		after := c.town
		if _, again := confrontChoice(t, c, m.Culprit); again {
			t.Fatal(seed, "the same lie could be confronted twice")
		}
		if !slices.ContainsFunc(after.Notebooks[m.Culprit], func(n NotebookEntry) bool { return n.ConfrontedBy && n.Subject == player && n.Response == want }) {
			t.Fatal(seed, "the culprit doesn't remember being confronted")
		}
		beats, err := c.StoryBeats(player)
		if err != nil {
			t.Fatal(err)
		}
		kind := BeatConfront
		if want == confessed {
			kind = BeatConfessed
		}
		if !slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind == kind && x.With == m.Culprit }) {
			t.Fatal(seed, "the confrontation isn't in the player's story", beats)
		}
		if !restores(t, after, c) {
			t.Fatal(seed, after.Validate())
		}
	}
	if len(seen) == 0 {
		t.Fatal("no culprit could be confronted in 16 towns")
	}
	t.Log("responses seen:", seen)
}

// A nervous culprit confesses when the confronter has more on them, here
// having seen their face slip; without it, they don't.
func TestANervousCulpritConfesses(t *testing.T) {
	t.Parallel()
	for seed := range int64(16) {
		c, ok := foundAlibiLie(t, seed)
		if !ok {
			continue
		}
		b := c.town
		culprit := b.Mystery.Culprit
		e := b.Entities[culprit]
		e.Nerves = focusedLevel + 1
		b.Entities[culprit] = e
		lie := b.liesToConfront(player, culprit)[0]
		bare := *b
		bare.Notebooks = map[string][]NotebookEntry{player: slices.DeleteFunc(slices.Clone(b.Notebooks[player]), func(n NotebookEntry) bool {
			return n.Subject == culprit && (n.Action == SightExpression || eveningAction(n.Action))
		})}
		if got := bare.confrontResponse(lie, player, culprit); got == confessed {
			t.Fatal(seed, "confessed with nothing more against them")
		}
		slipped := *b
		slipped.Notebooks = map[string][]NotebookEntry{player: append(slices.Clone(b.Notebooks[player]),
			NotebookEntry{Tick: lie.check.Tick, Subject: culprit, Action: SightExpression, Expression: glancedAway})}
		if got := slipped.confrontResponse(lie, player, culprit); got != confessed {
			t.Fatal(seed, "a nervous culprit whose face slipped didn't confess:", got)
		}
		return
	}
	t.Fatal("no culprit could be confronted in 16 towns")
}

// Townsfolk confront by the same rule: whoever found out a lie tells its
// teller, and someone who made up a rumor owns up or insists by their nature.
func TestEveryoneConfrontsAlike(t *testing.T) {
	t.Parallel()
	c, ok := foundAlibiLie(t, 0)
	for seed := int64(1); !ok && seed < 16; seed++ {
		c, ok = foundAlibiLie(t, seed)
	}
	if !ok {
		t.Fatal("no culprit could be confronted")
	}
	b := c.town
	culprit := b.Mystery.Culprit
	if fx := b.residentConfront(player, culprit); fx.kind != "actors_conversed" || fx.payload.Dialogue.Statement.Intent != confrontIntent {
		t.Fatal("the shared rule offered no confrontation", fx)
	}
	lie := b.liesToConfront(player, culprit)[0]
	rumor := lie
	rumor.claim.Alibi = false
	for _, warmth := range []int{1, 9} {
		e := b.Entities[culprit]
		e.Warm, e.Nerves = warmth, 1
		b.Entities[culprit] = e
		want := insisted
		if b.warm(culprit) {
			want = admitted
		}
		if got := b.confrontResponse(rumor, player, culprit); got != want {
			t.Fatal("warmth", warmth, "answered", got)
		}
	}
}

// A tampered confrontation is rejected: an unknown response, and one that
// names a claim the person never made.
func TestBrokenConfrontationsAreRejected(t *testing.T) {
	t.Parallel()
	c, ok := foundAlibiLie(t, 0)
	for seed := int64(1); !ok && seed < 16; seed++ {
		c, ok = foundAlibiLie(t, seed)
	}
	if !ok {
		t.Fatal("no culprit could be confronted")
	}
	culprit := c.town.Mystery.Culprit
	choice, _ := confrontChoice(t, c, culprit)
	ask(t, c, culprit, "confront", choice.Line)
	for _, tamper := range []func(*NotebookEntry){
		func(n *NotebookEntry) { n.Response = "shrugged" },
		func(n *NotebookEntry) { n.Confronted = 1 },
	} {
		b := *c.town
		notes := slices.Clone(b.Notebooks[player])
		i := slices.IndexFunc(notes, func(n NotebookEntry) bool { return n.Confronted != 0 })
		tamper(&notes[i])
		b.Notebooks = map[string][]NotebookEntry{}
		for id, n := range c.town.Notebooks {
			b.Notebooks[id] = n
		}
		b.Notebooks[player] = notes
		if restores(t, &b, c) {
			t.Fatal("a tampered confrontation was accepted", notes[i])
		}
	}
}

// saysReply reports whether any quoted part of a message is the catalog line,
// in any of its words.
func saysReply(b *Town, id, message string) bool {
	for _, part := range strings.Split(message, "“")[1:] {
		said, _, _ := strings.Cut(part, "”")
		if b.saidAs(id, said) || said == b.phrase(id, "") {
			return true
		}
	}
	return false
}
