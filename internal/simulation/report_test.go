// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// eyewitness is a full town where the miller (a given townsperson) opens
// and closes the workplace's cupboard behind the shut painted door. The porter,
// inside, sees it; the baker and the player, out on the street, don't.
type eyewitness struct {
	c                                  *Coordinator
	player, baker, porter, miller, box string // box is the cupboard's ID.
	sight                              NotebookEntry
	inside, outside                    Placement
}

func fullEyewitness(t *testing.T) eyewitness {
	t.Helper()
	c, err := fullTown(TownSetup{Town: TownTown, Given: []GivenPerson{{Key: "miller"}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	w := eyewitness{c: c, player: "town/player", baker: workerID(t, b, 0), porter: workerID(t, b, 1), miller: b.GivenID("miller"), box: b.supplyHolderID()}
	w.inside, w.outside = b.Entities[w.box].Placement, b.Entities[w.player].Placement
	if door := b.Entities["town/door"]; door.Open {
		t.Fatal("the painted door starts open")
	}
	w.place(w.miller, w.inside)
	w.place(w.porter, w.inside)
	w.place(w.baker, w.outside)
	for _, action := range []ActionKind{ActionOpen, ActionClose} {
		w.place(w.miller, w.inside)
		if r := c.Submit(w.miller, spatialProposal(c, string(action), action, ActionArgs{Target: w.box})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	b = c.town
	ok := false
	for _, e := range b.Notebooks[w.porter] {
		if e.Reported == 0 && e.Subject == w.miller && e.Action == ActionOpen && e.Target == w.box {
			w.sight, ok = e, true
		}
	}
	if !ok || b.Entities[w.box].Open {
		t.Fatal("the porter didn't see the miller open the cupboard", b.Notebooks[w.porter])
	}
	if _, saw := b.firsthandAt(w.baker, w.sight.SourceSequence); saw {
		t.Fatal("baker saw through the closed door")
	}
	return w
}

// place puts someone on a square, as if they had walked there.
func (w eyewitness) place(id string, at Placement) {
	putAt(w.c, id, at, false)
}

// words fills in a line about who saw the miller open the cupboard: {porter},
// {they} (the porter's pronoun), {miller}, {box}, {baker}.
func (w eyewitness) words(line string) string {
	b := w.c.town
	return strings.NewReplacer("{Porter}", b.theWhoCap(b.Entities[w.porter].Name), "{porter}", b.theWho(b.Entities[w.porter].Name),
		"{Baker}", b.theWhoCap(b.Entities[w.baker].Name), "{they}", b.pronounSubject(w.porter),
		"{miller}", b.theWho(b.Entities[w.miller].Name), "{box}", b.Entities[w.box].Name).Replace(line)
}
