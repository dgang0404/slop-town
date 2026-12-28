// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Every town with a shop sells music, the music shop where there is one; a score
// bought is music somebody can play, and a record goes with the player's own.
func TestBuyingMusic(t *testing.T) {
	t.Parallel()
	c := townWithSongs(t, "")
	b := c.town
	at := b.musicSeller()
	if at == "" || len(b.Scores) < shopScores.least || len(b.Records) < shopRecords.least {
		t.Fatal(at, len(b.Scores), len(b.Records))
	}
	bz := &b.Businesses[slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == at })]
	instruments, scores := 0, 0
	for _, w := range b.waresOf(bz) {
		if slices.Contains(Instruments, w.Name) {
			instruments++
			b.putOut(bz, w, 1)
			if thing := b.Entities[b.stockOf(bz)[w.Name][0]]; thing.Weight != instrumentWeights[w.Name] {
				t.Error(w.Name, "weighs", thing.Weight)
			}
		}
		if strings.HasPrefix(w.Name, scoreOf) {
			scores++
		}
		if b.priceOf(bz, w.Name, 1) <= 0 {
			t.Error("no price for", w.Name)
		}
	}
	if instruments < shopInstruments.least || scores != len(b.Scores) {
		t.Fatal(instruments, scores)
	}
	var other string
	for _, id := range b.sortedActors() {
		if id != player && !b.isChild(id) {
			other = id
			break
		}
	}
	// Nobody buys an instrument they've no use for, nor a score they can't play.
	if len(b.instrumentsOf(player)) == 0 && !b.wantsMusic(player, "violin") || b.wantsMusic(other, scoreOf+"Nothing") || !b.wantsMusic(other, "tuning fork") {
		t.Error("who wants music")
	}
	fiddle := SpatialEntity{Name: "violin", Kind: Item, Portable: true, Placement: Placement{HolderID: other}}
	b.Entities["fiddle"] = fiddle
	for _, s := range b.Scores {
		if b.wantsMusic(other, "violin") || s.suits("violin") && !slices.ContainsFunc(b.Entities[other].Sheets, func(o Sheet) bool { return o.ID == s.ID }) && !b.wantsMusic(other, scoreOf+s.Title) {
			t.Error("a fiddler and", s.Title)
		}
	}
	delete(b.Entities, "fiddle")
	for _, id := range []string{player, other} {
		had := len(b.Entities[id].Sheets)
		piece := b.Scores[slices.IndexFunc(b.Scores, func(s Song) bool {
			return !slices.ContainsFunc(b.Entities[id].Sheets, func(o Sheet) bool { return o.ID == s.ID })
		})]
		b.gotMusic(id, scoreOf+piece.Title)
		b.gotMusic(id, scoreOf+piece.Title) // Twice is once.
		if now := b.Entities[id].Sheets; len(now) != had+1 || now[had].ID != piece.ID {
			t.Error(id, had, now)
		}
	}
	machine := b.Entities[songPlayerID(b.Home.FloorID)].Songs
	if !HoldsMusic(machine.Holds) {
		t.Error("what music is on isn't listed:", machine.Holds)
	}
	had := len(machine.Songs)
	for _, s := range b.Records {
		b.gotMusic(player, machine.Holds+" of "+s.Title)
	}
	if now := b.Entities[songPlayerID(b.Home.FloorID)].Songs; len(now.Songs) <= had || len(machine.Songs) != had {
		t.Error("records", had, len(now.Songs), len(machine.Songs))
	}
	if !restores(t, b, c) {
		t.Error("it doesn't restore")
	}
}
