// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// People name others in reports as they would anyone: townsfolk without
// “the”, the player by their own name, and workers by what they do.
func TestReportsNamePeopleProperly(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	guest, lina := "town/guest", b.TownsfolkID(1)
	me, linaName, porter := b.Entities[player].IdentityName, b.Entities[lina].Name, b.staffPosts()[1].LocalID()
	porter = "town/" + porter
	utensil := b.startingUtensilID()
	utensilName := b.Entities[utensil].Name
	self := b.reflexiveFrom(narrationPronounVersion, lina)
	cases := []struct{ got, want string }{
		{b.sightingWords(NotebookEntry{Subject: player, Action: ActionRest}, guest, false), "I saw " + me + " sit down."},
		{b.sightingWords(NotebookEntry{Subject: player, Action: ActionTake, Target: utensil}, guest, false), "I saw " + me + " take the " + utensilName + "."},
		{b.sightingWords(NotebookEntry{Subject: lina, Action: ActionIntroduce, Target: guest}, player, false), linaName + " introduced " + self + " to me."},
		{b.sightingWords(NotebookEntry{Subject: lina, Action: ActionIntroduce, Target: guest}, player, true), "So " + linaName + " introduced " + self + " to you?"},
		{b.journalWitnessLine(b.witnessedAction(NotebookEntry{Subject: lina, Action: ActionRest})), "I saw " + linaName + " sit down."},
		{b.journalWitnessLine(b.witnessedAction(NotebookEntry{Subject: lina, Action: ActionIntroduce, Target: player})), linaName + " introduced " + self + " to me."},
		{b.sightingWords(NotebookEntry{Subject: porter, Action: ActionRest}, guest, false), "I saw the " + b.Entities[porter].Name + " sit down."},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
	b.ContentVersion = handTaskVersion
	if got := b.sightingWords(NotebookEntry{Subject: player, Action: ActionRest}, guest, false); got != "I saw the player sit down." {
		t.Fatal("older town changed its wording", got)
	}
}
