// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestPackEpigraphPhrasesLoadFromCatalog(t *testing.T) {
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"murder", 1}, Epigraphs: &ListEdit[Epigraph]{
		Mode:    ListAdd,
		Entries: []Epigraph{{"murder-most-foul", "Murder most foul, as in the best it is.", "Hamlet, Act 1, Scene 5"}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 42, TownVillage, 0, 0, lists).town
	if b.ContentVersion < contentPhraseWordingVersion {
		t.Fatal("content version", b.ContentVersion)
	}
	if b.Phrases["epigraph-murder-most-foul-text"] == "" {
		t.Fatal("missing pack epigraph phrase")
	}
	var found Epigraph
	for _, e := range b.epigraphList() {
		if e.ID == "murder-most-foul" {
			found = b.catalogEpigraph(e)
			break
		}
	}
	if found.Text != "Murder most foul, as in the best it is." {
		t.Fatal(found.Text)
	}
}

func TestPackGoalPhrasesLoadFromCatalog(t *testing.T) {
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
