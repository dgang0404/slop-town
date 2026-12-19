// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"testing"
)

func TestAccountsKeepDistinctWitnessesAndSightings(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "other"}}}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	player, baker, porter, other := "town/player", workerID(t, b, 0), workerID(t, b, 1), b.GivenID("other")
	pn, bn := b.Entities[porter].Name, b.Entities[baker].Name
	withTraits(b, other, func(e *SpatialEntity) { e.Name = pn }) // Two witnesses with the same visible name.
	rest := NotebookEntry{Tick: 1, SourceSequence: 2, Action: ActionRest, Subject: player}
	again := rest
	again.Tick, again.SourceSequence = 2, 4
	report := func(sequence uint64, tick int64, teller string, source uint64) NotebookEntry {
		return NotebookEntry{Tick: tick, SourceSequence: sequence, Subject: teller, Reported: source, Action: ActionSpeak}
	}
	b.Notebooks = map[string][]NotebookEntry{
		porter: {rest, again},
		other:  {rest},
		baker:  {report(6, 3, porter, 2), report(8, 4, other, 2), report(10, 5, porter, 4)},
		player: {
			report(12, 6, porter, 2), // Heard directly before the baker mentioned it.
			report(48, 24, baker, 6), report(50, 25, baker, 8), report(52, 26, baker, 10),
			report(54, 27, baker, 6), // A repeat of the first story.
		},
	}
	if err := b.validateNotebooks(27); err != nil {
		t.Fatal(err)
	}
	first := AccountTelling{Teller: pn, FromWitness: true, Date: b.dateAt(6)}
	later := AccountTelling{Teller: bn, Date: b.dateAt(24)}
	want := []HeardAccount{
		{Witness: pn, Act: "me sit down", Tellings: []AccountTelling{first, later}},
		{Witness: pn, Act: "me sit down", Tellings: []AccountTelling{later}},
		{Witness: pn, Act: "me sit down", Tellings: []AccountTelling{later}},
	}
	got, err := c.Accounts(player)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("accounts: %+v, %v", got, err)
	}
	if got[0].AwaitingWitness() || !got[1].AwaitingWitness() || !got[2].AwaitingWitness() {
		t.Fatal("hearing the porter should settle only that witness's first sighting")
	}
	// The most recent retelling is about the settled sighting. Its words
	// match an open question about a later rest witnessed by the same porter.
	if choices := b.witnessQuestions(player, porter, 11); len(choices) != 1 || choices[0].Line.Source != 52 {
		t.Fatalf("offered a settled report instead of the open lead: %+v", choices)
	}

	// Someone can repeat a witness's own account back to them.
	b.appendSighting(porter, report(56, 28, baker, 6))
	got, err = c.Accounts(porter)
	if err != nil || len(got) != 1 || !got[0].OwnSighting || got[0].AwaitingWitness() || got[0].Act != b.Entities[player].IdentityName+" sit down" { // The porter knows the player by name.
		t.Fatalf("witness as reader: %+v, %v", got, err)
	}
}
