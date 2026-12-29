// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Music to buy (docs/plans/sound.md; owner, 28 December 2026: "a place to get more").
// The music shop, or another shop in a town without one, sells some instruments, the
// scores of some pieces to play on them, and some to listen to on what the town plays
// its music on. Which ones are the seed's. Whoever buys a score has the music from
// then on, a townsperson as much as the player.

const (
	musicShopKind = "music-shop"
	scoreOf       = "score of "
)

var (
	shopInstruments = seededNumber{"instruments in the shop", 3, 5}
	shopScores      = seededNumber{"scores in the shop", 7, 11}
	shopTogether    = seededNumber{"scores for two or more in the shop", 3, 6}
	shopRecords     = seededNumber{"records in the shop", 4, 7}
)

// instrumentPrices are the least and most each costs.
var instrumentPrices = map[string][2]int64{"guitar": {30, 55}, "koto": {45, 80}, "violin": {45, 80}, "cello": {70, 110}, "flute": {25, 45}, "clarinet": {30, 55}, "trumpet": {35, 60}}

// stockMusic gives a shop the town's music to sell.
func (b *Town) stockMusic(all []Song) {
	at := b.musicSeller()
	if at == "" || len(all) == 0 {
		return
	}
	wares := slices.Clip(b.CatalogWares)
	sell := func(name string, least, most int64) {
		wares = append(wares, catalog.Ware{Kind: at, Name: name, Least: least, Most: most, Use: wareHobby, Hobby: "music"})
	}
	pick := func(from []Song, key string, n int) (out []Song) {
		from = slices.Clone(from)
		for i := 0; len(out) < n && len(from) > 0; i++ {
			j := int(seededSample(b.Seed, key, uint64(i)) % uint64(len(from)))
			out, from = append(out, from[j]), slices.Delete(from, j, j+1)
		}
		return out
	}
	names := slices.DeleteFunc(slices.Clone(Instruments), func(name string) bool { return instrumentWeights[name] == 0 }) // Not a piano.
	for i := range b.number(shopInstruments) {
		j := int(seededSample(b.Seed, "music shop/instrument", uint64(i)) % uint64(len(names)))
		sell(names[j], instrumentPrices[names[j]][0], instrumentPrices[names[j]][1])
		names = slices.Delete(names, j, j+1)
	}
	var alone, parts, short []Song
	for _, s := range all {
		if s.For != "" {
			alone = append(alone, s)
		}
		if s.Parts != "" {
			parts = append(parts, s) // playing_together.go
		}
		if s.Minutes >= seededSong[0] && s.Minutes <= seededSong[1] {
			short = append(short, s)
		}
	}
	b.Scores = pick(alone, "music shop/score", b.number(shopScores))
	b.Scores = append(b.Scores, pick(parts, "music shop/together", b.number(shopTogether))...)
	for _, s := range b.Scores {
		sell(scoreOf+s.Title, 3+int64(s.Hard)/3, 6+int64(s.Hard))
	}
	if b.Home != nil {
		_, holds := b.songPlayerWords(b.Home)
		b.Records = pick(short, "music shop/record", b.number(shopRecords))
		for _, s := range b.Records {
			sell(holds+" of "+s.Title, 6, 12)
		}
	}
	b.CatalogWares = append(wares, b.stockCarried(at)...) // carried_music.go
	b.Music.Seller, b.Music.Trade = at, tradeList(all)    // music_orders.go
}

// musicSeller is the kind of shop that sells music here, sooner one with no food.
func (b *Town) musicSeller() string {
	var shops, dry []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Kind == musicShopKind {
			return bz.Kind
		}
		wares := b.waresOf(bz)
		if b.notShop(bz) || bz.Kind == villageHallKind || bz.Kind == marketKind || len(wares) == 0 {
			continue
		}
		shops = append(shops, bz.Kind)
		if !slices.ContainsFunc(wares, func(w catalog.Ware) bool { return w.Food }) {
			dry = append(dry, bz.Kind)
		}
	}
	if len(dry) > 0 {
		shops = dry
	}
	if len(shops) == 0 {
		return ""
	}
	return shops[seededSample(b.Seed, "music shop/instead", 0)%uint64(len(shops))]
}

// gotMusic is somebody buying a piece, to play or, for the player, to listen to.
func (b *Town) gotMusic(id, ware string) {
	if title, ok := strings.CutPrefix(ware, scoreOf); ok {
		if i := slices.IndexFunc(b.Scores, func(s Song) bool { return s.Title == title }); i >= 0 {
			b.keepScore(id, b.Scores[i])
		}
		return
	}
	if id != b.playerID() || b.Home == nil {
		return
	}
	holds := b.Entities[songPlayerID(b.Home.FloorID)].Songs
	if holds == nil {
		return
	}
	if i := slices.IndexFunc(b.Records, func(s Song) bool { return holds.Holds+" of "+s.Title == ware }); i >= 0 {
		b.keepRecord(b.Records[i])
	}
}

// keepScore gives somebody the music for a piece, to play from.
func (b *Town) keepScore(id string, song Song) {
	e := b.Entities[id]
	if slices.ContainsFunc(e.Sheets, func(s Sheet) bool { return s.ID == song.ID }) {
		return
	}
	e.Sheets = append(slices.Clone(e.Sheets), Sheet{Song: song})
	b.Entities[id] = e
}

// keepRecord puts a piece with the player's own, at home.
func (b *Town) keepRecord(song Song) {
	if b.Home == nil {
		return
	}
	ref := songPlayerID(b.Home.FloorID)
	machine, ok := b.Entities[ref]
	if !ok || machine.Songs == nil {
		return
	}
	if slices.ContainsFunc(machine.Songs.Songs, func(s Song) bool { return s.ID == song.ID }) {
		return
	}
	music := *machine.Songs // A copy: a staged town shares it.
	music.Songs = append(slices.Clone(music.Songs), song)
	machine.Songs = &music
	b.Entities[ref] = machine
}

// wantsMusic reports whether a townsperson would buy this: an instrument only with
// none at home, and a score only for something they can play it on and haven't got.
// Anything else isn't its business.
func (b *Town) wantsMusic(id, ware string) bool {
	e := b.Entities[id]
	if slices.Contains(Instruments, ware) {
		return len(b.instrumentsOf(id)) == 0
	}
	if _, plays := b.carriedPlayer(ware); plays {
		return b.hasHobby(id, "music") && !slices.ContainsFunc(b.Music.Players, func(ref string) bool { return b.Entities[ref].Placement.HolderID == id })
	}
	title, score := strings.CutPrefix(ware, scoreOf)
	if !score {
		return true
	}
	i := slices.IndexFunc(b.Scores, func(s Song) bool { return s.Title == title })
	return i >= 0 && !slices.ContainsFunc(e.Sheets, func(s Sheet) bool { return s.ID == b.Scores[i].ID }) &&
		slices.ContainsFunc(b.instrumentsOf(id), b.Scores[i].playable)
}

// instrumentsOf is what somebody has to play: carried, or in their home.
func (b *Town) instrumentsOf(id string) (names []string) {
	home := b.homeOf(id)
	for _, e := range b.Entities {
		if e.Kind != Actor && !e.Gone && slices.Contains(Instruments, e.Name) &&
			(e.Placement.HolderID == id || e.Placement.HolderID == "" && home != nil && b.homeAt(e.Placement.Cell) == home) {
			names = append(names, e.Name)
		}
	}
	slices.Sort(names) // A map's order changes from run to run.
	return names
}

// musicKept is what music is kept on or in, in every setting (songs.sql has the
// same words), and the score to play it from.
var musicKept = []string{"score", "record", "CD", "music chip"}

// HoldsMusic reports whether a thing's name is one of those.
func HoldsMusic(name string) bool { return slices.Contains(musicKept, name) }
