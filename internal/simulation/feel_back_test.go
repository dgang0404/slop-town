// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Someone told they were having a hard time asks after them an hour or
// more later, once; the answer is true to how they feel now (feel_back.go).
func TestAskingAfterSomeone(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	a, z := b.TownsfolkID(1), ""
	for _, id := range b.townsfolkIDs() {
		if id != a && b.knowsForTalk(a, id) {
			z = id
			break
		}
	}
	if z == "" {
		t.Skip("they know nobody")
	}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[a] = append(slices.Clone(b.Notebooks[a]), NotebookEntry{Tick: b.now, Subject: z, Action: ActionSpeak, Condition: shaken})
	if _, ok := b.feelBackChoice(a, z); ok {
		t.Fatal("asked after them straight away")
	}
	b.now += feelBackAfter
	c, ok := b.feelBackChoice(a, z)
	if !ok || !strings.Contains(c.Words, "earlier") || strings.Contains(c.Words, "{") {
		t.Fatal("didn't ask after them:", c.Words)
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Mood = 0 })
	x := b.feelBack(a, z, c).payload.Dialogue
	better := slices.Contains(b.wordList("feel_back_better"), x.Reply)
	if (b.conditionOf(z) == doingFine || b.feelsGood(b.Entities[z])) != better || x.ThreadOn == "" {
		t.Fatalf("the answer isn't true to how they are: %+v", x)
	}
	t.Log(x.Words, "/", x.Reply, "/", x.ThreadOn)
	if _, again := b.feelBackChoice(a, z); again {
		t.Fatal("asked after them twice for the one telling")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// A townsperson asks after the player, who answers in their own words.
func TestATownspersonAsksAfterThePlayer(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	me := b.playerID()
	a := ""
	for _, id := range b.townsfolkIDs() {
		if b.knowsForTalk(id, me) && !b.isChild(id) {
			a = id
			break
		}
	}
	if a == "" {
		t.Skip("nobody knows the player")
	}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[a] = append(slices.Clone(b.Notebooks[a]), NotebookEntry{Tick: b.now, Subject: me, Action: ActionSpeak, Condition: needsSeat})
	b.now += feelBackAfter
	c, ok := b.feelBackChoice(a, me)
	if !ok {
		t.Fatal("didn't ask after the player")
	}
	if x := b.feelBack(a, me, c).payload.Dialogue; x.Reply != "" {
		t.Fatal("answered for the player:", x.Reply)
	}
	answers := b.feelAnswers(me, a)
	if len(answers) != 2 || answers[0].Line != FeelBetterLine {
		t.Fatal("no answer to choose:", answers)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	x := b.feelAnswer(me, a, answers[1]).payload.Dialogue
	if x.Words == "" || x.Reply == "" || b.Entities[me].Thread != nil {
		t.Fatalf("the answer didn't close it: %+v", x)
	}
	t.Log(c.Words, "/", x.Words, "/", x.Reply)
}
