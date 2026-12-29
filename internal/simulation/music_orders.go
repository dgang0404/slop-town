// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// New music at the shop (docs/plans/sound.md; the owner's answers, 28 December 2026: "a
// few new ones each week, ask them to order one, people tell you about them"). Each week
// a few pieces come in, common ones often and rare ones now and then, and the oldest
// make room. Any piece there is can be ordered there: it's paid for, and comes in after
// a few days. People who like music and have been in lately talk of what they saw.

const (
	musicOrder    = "order" // An ActionMusic's Stream.
	musicOrdered  = "music_ordered"
	musicOrderIn  = "in"   // It's come: whoever ordered it is told.
	musicOrderGot = "got"  // And is handed it, next time they're there.
	newMusicTalk  = 4      // One thread in this many, from somebody who's seen a new piece.
	newMusicFor   = 10     // Days a piece is new for.
	scoresKept    = 20     // Scores the shop has at once, at most,
	recordsKept   = 12     // and records.
	arrivesAt     = 8 * 60 // When a morning's music comes in, before the shops open.
	threadMusic   = "newmusic"
)

var (
	newMusicWeekly = seededNumber{"new pieces each week", 2, 4}
	orderTakes     = seededNumber{"days an order takes", 2, 5}
	ordersMusic    = seededNumber{"orders some music", 3, 9} // Out of a hundred, for a townsperson who plays, each time they're in the music shop.
)

var musicOrderIDs = []string{"music-order", "music-order-in", "music-order-got", "fail-music-order-where", "fail-music-order-what", "fail-music-order-had", "fail-music-order-here", "fail-music-order-play", "fail-music-order-money"}

// NewMusic is a piece that's lately come in.
type NewMusic struct {
	Song   Song
	Record bool `json:",omitempty"`
	Day    int64
	Seen   []string `json:",omitempty"` // Who's seen it there.
}

// MusicOrder is a piece somebody's waiting for.
type MusicOrder struct {
	Who    string
	Song   Song
	Record bool  `json:",omitempty"`
	Day    int64 // When it comes.
	Told   bool  `json:",omitempty"`
}

// tradeList is every piece there is on one line each, so a save is small and quick to write.
func tradeList(all []Song) string {
	var out strings.Builder
	for _, s := range all {
		fmt.Fprintf(&out, "%s\t%s\t%s\t%d\t%s\t%s\t%d\n", s.ID, s.Title, s.Composer, s.Minutes, s.For, s.Parts, s.Hard)
	}
	return out.String()
}

// everyPiece reads it back.
func (b *Town) everyPiece() (all []Song) {
	for line := range strings.Lines(b.Music.Trade) {
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(f) != 7 {
			continue
		}
		minutes, _ := strconv.ParseInt(f[3], 10, 64)
		hard, _ := strconv.Atoi(f[6])
		all = append(all, Song{ID: f[0], Title: f[1], Composer: f[2], Minutes: minutes, For: f[4], Parts: f[5], Hard: hard})
	}
	return all
}

// pieceRarity is how often a piece turns up in this town.
func (b *Town) pieceRarity(id string) string {
	switch n := seededSample(b.Seed, "music/rarity/"+id, 0) % 10; {
	case n < 6:
		return rarityCommon
	case n < 9:
		return rarityUncommon
	}
	return rarityRare
}

// musicShop is the shop that sells music, or nil.
func (b *Town) musicShop() *Business {
	if b.Music.Seller == "" {
		return nil
	}
	if i := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == b.Music.Seller }); i >= 0 {
		return &b.Businesses[i]
	}
	return nil
}

// recordWord is what the town's music is kept on.
func (b *Town) recordWord() string {
	if b.Home != nil {
		if machine := b.Entities[songPlayerID(b.Home.FloorID)]; machine.Songs != nil {
			return machine.Songs.Holds
		}
	}
	return "record"
}

// musicPrices are the least and most a piece costs.
func musicPrices(song Song, record bool) (least, most int64) {
	if record {
		return 6, 12
	}
	return 3 + int64(song.Hard)/3, 6 + int64(song.Hard)
}

func (b *Town) wareFor(song Song, record bool) string {
	if record {
		return b.recordWord() + " of " + song.Title
	}
	return scoreOf + song.Title
}

// orderPrice is what the shop asks for a piece it has to send for: what it would cost there.
func (b *Town) orderPrice(bz *Business, song Song, record bool) int64 {
	least, most := musicPrices(song, record)
	return b.coinsBetween("shop/price/"+bz.FloorID+"/"+b.wareFor(song, record), 0, least, most)
}

// newMusicRounds is each minute's (changes.go).
func (b *Town) newMusicRounds(tick int64) {
	bz := b.musicShop()
	if bz == nil {
		return
	}
	day := townDay(tick)
	if b.ClockMinute(tick) == arrivesAt {
		if day > 0 && day%weekLength == 0 {
			b.newMusicIn(bz, day)
		}
		for i, o := range b.Music.Orders {
			if day >= o.Day && !o.Told {
				b.Music.Orders = slices.Clone(b.Music.Orders)
				b.Music.Orders[i].Told = true
				b.noteOrder(o, bz, musicOrderIn)
			}
		}
	}
	open := false
	for _, id := range b.peopleOn(bz.FloorID) {
		if e := b.Entities[id]; !e.aware() || e.Kind != Actor {
			continue
		}
		for i := range b.Music.New {
			if n := b.Music.New[i]; day-n.Day < newMusicFor && !slices.Contains(n.Seen, id) {
				b.Music.New = slices.Clone(b.Music.New)
				b.Music.New[i].Seen = append(slices.Clone(n.Seen), id)
			}
		}
		if !slices.ContainsFunc(b.Music.Orders, func(o MusicOrder) bool { return o.Who == id && o.Told }) {
			continue
		}
		if open = open || slices.ContainsFunc(b.peopleOn(bz.FloorID), func(who string) bool { return b.serves(bz, who, tick) }); open {
			b.handOverOrders(bz, id)
		}
	}
}

// newMusicIn is a week's new pieces, and the oldest making room for them.
func (b *Town) newMusicIn(bz *Business, day int64) {
	var fit []Song
	for _, s := range b.everyPiece() {
		if s.For != "" || s.Parts != "" || s.Minutes >= seededSong[0] && s.Minutes <= seededSong[1] {
			fit = append(fit, s)
		}
	}
	b.Music.New = slices.DeleteFunc(slices.Clone(b.Music.New), func(n NewMusic) bool { return day-n.Day >= newMusicFor })
	b.CatalogWares, b.Scores, b.Records = slices.Clone(b.CatalogWares), slices.Clone(b.Scores), slices.Clone(b.Records)
	key := fmt.Sprintf("music/new/%d", day)
	for n, tries := 0, uint64(0); n < b.rangeFor(key, newMusicWeekly.least, newMusicWeekly.most) && tries < 200 && len(fit) > 0; tries++ {
		song := fit[seededSample(b.Seed, key+"/which", tries)%uint64(len(fit))]
		if seededSample(b.Seed, key+"/rarity", tries)%rarityWeight[rarityCommon] >= rarityWeight[b.pieceRarity(song.ID)] {
			continue // Rare ones come now and then.
		}
		listen := song.Minutes >= seededSong[0] && song.Minutes <= seededSong[1] && b.Home != nil
		record := listen && (song.For == "" && song.Parts == "" || seededSample(b.Seed, key+"/kind", tries)%2 == 0)
		list, most := &b.Scores, scoresKept
		if record {
			list, most = &b.Records, recordsKept
		}
		if !record && song.For == "" && song.Parts == "" || slices.ContainsFunc(*list, func(s Song) bool { return s.ID == song.ID || s.Title == song.Title }) {
			continue
		}
		for len(*list) >= most {
			b.sellNoMore(bz, b.wareFor((*list)[0], record))
			*list = slices.Delete(*list, 0, 1)
		}
		*list = append(*list, song)
		least, dearest := musicPrices(song, record)
		b.CatalogWares = append(b.CatalogWares, catalog.Ware{Kind: bz.Kind, Name: b.wareFor(song, record), Least: least, Most: dearest, Use: wareHobby, Hobby: "music"})
		b.Music.New = append(b.Music.New, NewMusic{Song: song, Record: record, Day: day})
		n++
	}
}

// sellNoMore takes a ware off a shop's list and its counter.
func (b *Town) sellNoMore(bz *Business, name string) {
	b.CatalogWares = slices.DeleteFunc(b.CatalogWares, func(w catalog.Ware) bool { return w.Kind == bz.Kind && w.Name == name })
	for _, id := range b.stockOf(bz)[name] {
		b.makeGone(id)
	}
}

// planOrder is asking the shop to send for a piece.
func (b *Town) planOrder(id string, actor SpatialEntity, said string, record bool) (spatialEffect, *actionFailure) {
	bz := b.musicShop()
	if bz == nil || actor.Placement.Cell.FloorID != bz.FloorID {
		where := "shop"
		if bz != nil {
			where = b.shopName(bz)
		}
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-music-order-where", "Order music at the {shop}.", map[string]string{"shop": where})}
	}
	if b.barred(id, bz, b.now) {
		return spatialEffect{}, b.turnedAway(id)
	}
	if !b.staffedNow(bz) {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-nobody-to-pay", "There's nobody here to pay.")
	}
	all := b.everyPiece()
	i := songNamed(all, said)
	if i < 0 {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-music-order-what", "They look through the big book, and there's no such piece in it.")
	}
	song := all[i]
	words := map[string]string{"music": b.musicWords(song, record), "title": song.Title, "money": b.amount(actor.Money)}
	fail := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	if !record && song.For == "" && song.Parts == "" || record && (id != b.playerID() || b.Home == nil) {
		return fail("fail-music-order-play", "There's nothing printed to play {title} from.")
	}
	if _, have := b.pieceIn(id, song.ID, record); have || slices.ContainsFunc(b.Music.Orders, func(o MusicOrder) bool { return o.Who == id && o.Song.ID == song.ID && o.Record == record }) {
		return fail("fail-music-order-had", "You've got {music}, or it's on its way.")
	}
	if len(b.stockOf(bz)[b.wareFor(song, record)]) > 0 {
		return fail("fail-music-order-here", "There's no need: {music} is on the shelf, for sale.")
	}
	price := b.orderPrice(bz, song, record)
	words["price"] = b.amount(price)
	if actor.Money < price {
		return fail("fail-music-order-money", "It's {price}, and you have only {money}.")
	}
	payload := EventPayload{Target: id, Body: song.ID, Verdict: musicOrder, Delta: price, Shop: bz.FloorID}
	if record {
		payload.Stream = musicRecord
	}
	return spatialEffect{kind: musicOrdered, entityID: id, entity: actor, payload: payload,
		message: b.fillPhrase("music-order", "You order {music}, and pay {price}. “It'll be a few days,” they say.", words)}, nil
}

// orderMade takes the money and sends for the piece (notebook.go).
func (b *Town) orderMade(event Event) {
	p := event.Payload
	bz := b.musicShop()
	if event.Kind != musicOrdered || p.Verdict != musicOrder || bz == nil {
		return
	}
	all := b.everyPiece()
	i := songNamed(all, p.Body)
	if i < 0 {
		return
	}
	e := b.Entities[event.ActorID]
	e.Money -= p.Delta
	b.Entities[event.ActorID] = e
	b.takeSale(bz, p.Delta) // taxes.go
	b.Music.Orders = append(slices.Clone(b.Music.Orders), MusicOrder{Who: event.ActorID, Song: all[i], Record: p.Stream == musicRecord,
		Day: townDay(event.Tick) + int64(b.rangeFor(fmt.Sprintf("music/order/%s/%s/%d", event.ActorID, p.Body, event.Tick), orderTakes.least, orderTakes.most))})
}

// handOverOrders gives somebody in the shop what's come in for them.
func (b *Town) handOverOrders(bz *Business, id string) {
	for i := 0; i < len(b.Music.Orders); i++ {
		o := b.Music.Orders[i]
		if o.Who != id || !o.Told {
			continue
		}
		b.Music.Orders = slices.Delete(slices.Clone(b.Music.Orders), i, i+1)
		i--
		if o.Record {
			b.keepRecord(o.Song)
		} else {
			b.keepScore(id, o.Song)
		}
		b.noteOrder(o, bz, musicOrderGot)
	}
}

func (b *Town) noteOrder(o MusicOrder, bz *Business, verdict string) {
	payload := EventPayload{Target: o.Who, Body: o.Song.ID, Verdict: verdict, Shop: bz.FloorID}
	if o.Record {
		payload.Stream = musicRecord
	}
	b.note(o.Who, musicOrdered, payload)
}

// ordersOne is a townsperson who plays ordering something for what they play, while
// they're in the shop (shops.go).
func (b *Town) ordersOne(bz *Business, id string, tick int64) {
	if bz.Kind != b.Music.Seller || b.Music.Trade == "" || slices.ContainsFunc(b.Music.Orders, func(o MusicOrder) bool { return o.Who == id }) {
		return
	}
	plays := b.instrumentsOf(id)
	if len(plays) == 0 || !b.chance("music/orders/"+id, uint64(tick), 100, int64(b.numberOf(id, ordersMusic))) {
		return
	}
	fit := slices.DeleteFunc(b.everyPiece(), func(s Song) bool {
		_, have := b.pieceIn(id, s.ID, false)
		return have || !slices.ContainsFunc(plays, s.playable) || slices.ContainsFunc(b.Scores, func(o Song) bool { return o.ID == s.ID })
	})
	if len(fit) == 0 {
		return
	}
	song := fit[seededSample(b.Seed, "music/orders/what/"+id, uint64(tick))%uint64(len(fit))]
	price := b.orderPrice(bz, song, false)
	if b.Entities[id].Money-price < b.moneyKeptBack(id) {
		return
	}
	b.note(id, musicOrdered, EventPayload{Target: id, Body: song.ID, Verdict: musicOrder, Delta: price, Shop: bz.FloorID})
}

// musicOrderLine is what the player's told of their own order.
func (b *Town) musicOrderLine(viewer string, event Event) string {
	p := event.Payload
	if event.Kind != musicOrdered || event.ActorID != viewer || p.Verdict == musicOrder {
		return ""
	}
	all := b.everyPiece()
	i := songNamed(all, p.Body)
	bz := b.businessOn(p.Shop)
	if i < 0 || bz == nil {
		return ""
	}
	words := map[string]string{"music": b.musicWords(all[i], p.Stream == musicRecord), "shop": b.shopName(bz)}
	if p.Verdict == musicOrderGot {
		return b.fillPhrase("music-order-got", "“This came for you,” they say, and hand you {music}.", words)
	}
	return b.fillPhrase("music-order-in", "There's a note from the {shop}: {music} has come in.", words)
}

// PieceToOrder is a piece the shop could send for.
type PieceToOrder struct {
	Song
	Price  string
	Record bool
}

// MusicToOrder is every piece that could be ordered where somebody is, what a record's
// called, and what's new in.
func (b *Town) MusicToOrder(scene Scene) (pieces []PieceToOrder, holds string, fresh []string) {
	id := scene.ObserverID
	bz := b.musicShop()
	if bz == nil || b.Music.Trade == "" || b.Entities[id].Placement.Cell.FloorID != bz.FloorID {
		return nil, "", nil
	}
	here := b.stockOf(bz)
	for _, s := range b.everyPiece() {
		for _, record := range []bool{false, true} {
			if _, have := b.pieceIn(id, s.ID, record); have || !record && s.For == "" && s.Parts == "" || record && b.Home == nil || len(here[b.wareFor(s, record)]) > 0 ||
				slices.ContainsFunc(b.Music.Orders, func(o MusicOrder) bool { return o.Who == id && o.Song.ID == s.ID && o.Record == record }) {
				continue
			}
			pieces = append(pieces, PieceToOrder{Song: s, Price: b.amount(b.orderPrice(bz, s, record)), Record: record})
		}
	}
	for _, n := range b.Music.New {
		if townDay(scene.tick)-n.Day < weekLength {
			fresh = append(fresh, b.wareFor(n.Song, n.Record))
		}
	}
	return pieces, b.recordWord(), fresh
}

// musicThread is a thread about a new piece its speaker has seen in the shop
// (threads.go), and the words it keeps, or "".
func (b *Town) musicThread(id, key string) (string, map[string]string) {
	bz := b.musicShop()
	if bz == nil || !b.hasHobby(id, "music") && len(b.instrumentsOf(id)) == 0 || !b.chance("thread/music/"+key, 0, newMusicTalk, 1) || !b.hasWordList("thread_"+threadMusic+"_open") {
		return "", nil
	}
	var seen []Song
	for _, n := range b.Music.New {
		if townDay(b.now)-n.Day < newMusicFor && slices.Contains(n.Seen, id) {
			seen = append(seen, n.Song)
		}
	}
	if len(seen) == 0 {
		return "", nil
	}
	song := seen[seededSample(b.Seed, "thread/music/which/"+key, 0)%uint64(len(seen))]
	return threadMusic, map[string]string{"music_new": song.Title, "music_by": song.Composer, "music_shop": b.shopName(bz)}
}

// musicThreadLists are its word lists.
func musicThreadLists() []string {
	ids := []string{"words-music_new", "words-music_by", "words-music_shop"}
	for _, part := range threadParts {
		ids = append(ids, "words-thread_"+threadMusic+"_"+part)
	}
	return ids
}

func (b *Town) validMusicOrders() error {
	for _, o := range b.Music.Orders {
		if b.Entities[o.Who].Kind != Actor || o.Song.ID == "" || o.Day < 0 {
			return fmt.Errorf("invalid order for music by %q", o.Who)
		}
	}
	for _, n := range b.Music.New {
		if n.Song.ID == "" || n.Day < 0 {
			return fmt.Errorf("invalid new piece %q", n.Song.Title)
		}
	}
	return nil
}
