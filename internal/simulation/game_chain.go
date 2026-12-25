// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Games as a chain (supply chains, "chains beyond goods", games fourth;
// owner, 24 December 2026): a game needs someone to get it up, players who
// turn up, and a place. A kickabout already needs someone to start it, so it
// falls through when nobody does (football.go). New:
//   - The regular. Whoever has got a seeded few games up becomes the
//     street's regular: they try twice as often, and those they ask say yes
//     more readily. When the regular's away or busy, there are fewer games.
// The same for the player, who counts as anyone does.

var (
	regularGames = seededNumber{"regular games", 3, 5}  // Games got up before someone is the regular.
	regularPull  = seededNumber{"regular pull", 20, 35} // In a hundred: a second chance of yes when the regular asks.
)

// footballRegular reports whether someone is the regular who gets games up.
func (b *Town) footballRegular(id string) bool {
	return b.Entities[id].GamesGotUp >= b.numberOf(id, regularGames)
}

// gotGameUp counts a finished game for whoever got it up.
func (b *Town) gotGameUp(g *Kickabout) {
	if len(g.Sides[0]) == 0 || len(g.players()) < 2 {
		return
	}
	lead := g.Sides[0][0]
	if e, ok := b.Entities[lead]; ok && e.Kind == Actor {
		e.GamesGotUp++
		b.Entities[lead] = e
	}
}

// regularYes is a second chance of yes for someone the regular asks.
func (b *Town) regularYes(organiser, id string, tick int64) bool {
	return b.footballRegular(organiser) && b.chance("football/regular/"+id, uint64(townDay(tick)), uint64(100), int64(b.numberOf(organiser, regularPull)))
}
