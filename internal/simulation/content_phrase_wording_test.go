// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestAPacksQuotesAreKeptButNotCatalogued(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"murder", 1}, Epigraphs: &ListEdit[Epigraph]{
		Mode:    ListAdd,
		Entries: []Epigraph{{"murder-most-foul", "Murder most foul, as in the best it is.", "Hamlet, Act 1, Scene 5"}},
	}}})
	if err != nil || len(lists.Epigraphs) != 1 {
		t.Fatal(err, lists.Epigraphs) // The base game has none of its own (narrator.go, Epigraph).
	}
	b := townWith(t, 42, TownVillage, 0, 0, lists).town
	if b.Phrases["epigraph-murder-most-foul-text"] != "" {
		t.Fatal("a pack's quote was catalogued")
	}
}

func TestPackGoalPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"hedge", 1}, Goals: &ListEdit[Goal]{
		Entries: []Goal{{
			ID: "old-charms", Name: "learning the old charms",
			Hope:  "I'd like to learn the old charms my grandmother knew.",
			Pull:  "You find yourself wondering what charms this town keeps, and who would teach you.",
			Done:  "I learned the old charms at last.",
			Lines: []string{"course-of-true-love"}, Touches: []string{BeatMet}, Play: "twelfth-night",
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 7, TownVillage, 0, 0, lists).town
	g := b.catalogGoal(Goal{ID: "old-charms", Hope: "fallback"})
	if g.Hope != "I'd like to learn the old charms my grandmother knew." {
		t.Fatal(g.Hope)
	}
}
