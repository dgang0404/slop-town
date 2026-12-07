// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Pack-only play stages and lines use JSON text when SQLite has no optional row.
func TestPackOnlyPlayStageUsesJSONFallback(t *testing.T) {
	packPlay := Play{
		ID: "pack-proof-play", Name: "Pack Proof", Themes: []string{ThemeDeath},
		Stages: []Stage{{Title: "Pack-only stage", Beats: []string{BeatMet}, Lines: []Epigraph{
			{"pack-line", "Unique pack quote.", "Pack source"},
		}}},
	}
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"proof", 1}, Plays: &ListEdit[Play]{Entries: []Play{packPlay}}}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 1, TownVillage, 0, -1, lists).town
	if b.ContentVersion < playStageWordingVersion {
		t.Fatal("content version", b.ContentVersion)
	}
	titleID := playStageTitleID(packPlay.ID, 0)
	if body := b.Phrases[titleID]; body != "" {
		t.Fatal("pack-only title should not load from base catalog", titleID, body)
	}
	if got := b.playStageTitle(packPlay, 0); got != "Pack-only stage" {
		t.Fatal("stage title", got)
	}
	line := packPlay.Stages[0].Lines[0]
	if got := b.playStageLineQuoted(line); got != "“Unique pack quote.” — Pack source" {
		t.Fatal("stage line", got)
	}
}
