// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestPokerHandsRank(t *testing.T) {
	t.Parallel()
	pair := pokerBest([]string{"KH", "KD", "2C", "5S", "9H"})
	high := pokerBest([]string{"AH", "KD", "2C", "5S", "9H"})
	two := pokerBest([]string{"KH", "KD", "5C", "5S", "9H"})
	trips := pokerBest([]string{"7H", "7D", "7C", "5S", "9H"})
	straight := pokerBest([]string{"5H", "6D", "7C", "8S", "9H"})
	wheel := pokerBest([]string{"AH", "2D", "3C", "4S", "5H"})
	flush := pokerBest([]string{"2H", "5H", "7H", "9H", "KH"})
	full := pokerBest([]string{"KH", "KD", "KC", "5S", "5H"})
	four := pokerBest([]string{"7H", "7D", "7C", "7S", "9H"})
	straightFlush := pokerBest([]string{"5H", "6H", "7H", "8H", "9H"})
	order := []pokerScore{high, pair, two, trips, wheel, straight, flush, full, four, straightFlush}
	for i := 1; i < len(order); i++ {
		if !pokerBeats(order[i], order[i-1]) {
			t.Fatal("rank", order[i].name, order[i-1].name)
		}
	}
	if wheel.cat != 4 || straightFlush.cat != 8 || !strings.Contains(pair.name, "kings") {
		t.Fatal(wheel, straightFlush, pair.name)
	}
	best := pokerBest([]string{"AS", "KS", "2H", "2D", "2C", "9S", "3S"})
	if best.cat < 1 {
		t.Fatal("seven cards", best)
	}
}

func TestCareerLeanIsSeededAndWorkersStay(t *testing.T) {
	t.Parallel()
	var sawZero, sawExtra bool
	for seed := int64(1); seed <= 40 && (!sawZero || !sawExtra); seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for id, e := range b.Entities {
			if id == b.playerID() || b.careerJob(id) != "bookseller" {
				continue
			}
			base := 2 + int(seededSample(b.Seed, "intellect/"+id, 0)%7)
			extra := int(seededSample(b.Seed, "lean/intellect/"+id, 0) % 3)
			want := base
			if extra > 0 && base < 8 {
				want = base + extra
				if want > 8 {
					want = 8
				}
			}
			if e.WeakEyes > 0 && !e.squints() {
				want = min(maxIntellect, want+glassesBonus) // Glasses on (spectacles.go).
			}
			if e.Intellect != want {
				t.Fatal(seed, id, e.Intellect, want)
			}
			if extra == 0 || base >= 8 {
				sawZero = true
			} else {
				sawExtra = true
			}
		}
	}
	if !sawZero || !sawExtra {
		t.Fatal("seed never varied the bookseller's lean", sawZero, sawExtra)
	}
	b := townOf(t, 42, TownVillage, 0, nil).town
	for id, e := range b.Entities {
		if !b.experiencedAt(id, "intellect") {
			continue
		}
		band := 4 + int(seededSample(b.Seed, "intellect/"+id, 0)%4)
		if e.WeakEyes > 0 && !e.squints() {
			band = min(maxIntellect, band+glassesBonus)
		}
		if e.Intellect != band {
			t.Fatal("catalog band moved", id, e.Intellect, band)
		}
	}
}

func TestCricketFollowsNature(t *testing.T) {
	t.Parallel()
	b := townOf(t, 4, TownVillage, 0, nil).town
	id := b.TownsfolkID(1)
	swings := func(careful int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Careful = careful })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.cricketSwings(id, salt) {
				n++
			}
		}
		return n
	}
	if swings(9) >= swings(2) {
		t.Fatal("a careful batter swings as often as an easygoing one")
	}
	kept := func(coord int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Coordination, e.CricketSkill = coord, 0 })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.cricketKept(id, salt) {
				n++
			}
		}
		return n
	}
	if kept(1) >= kept(10) || kept(1) == 0 || kept(10) == 40 {
		t.Fatal("block", kept(1), kept(10))
	}
	fours := func(strength int) int {
		withTraits(b, id, func(e *SpatialEntity) { e.Strength, e.CricketSkill = strength, 0 })
		n := 0
		for salt := uint64(1); salt <= 40; salt++ {
			if b.cricketBoundary(id, salt) {
				n++
			}
		}
		return n
	}
	if fours(1) >= fours(10) {
		t.Fatal("boundary", fours(1), fours(10))
	}
}

func TestCricketSoloWicket(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	g := &CricketMatch{Sides: [2][]string{{player}, {"town/guest"}}}
	b.beginCricket(g, 1)
	b.cricketNextBatter(g)
	if g.Striker != "town/guest" || g.Bowler != player {
		t.Fatal("a wicket should change ends")
	}
	balls := 0
	for g.Phase == "play" && balls <= cricketBallsMax {
		g = b.cricketBall(g, g.Next).payload.Cricket
		balls++
	}
	if balls < cricketBallsMin || balls > cricketBallsMax || g.Phase != "over" {
		t.Fatal("balls", balls)
	}
}

// An invitation is optional. Both answers have to be offered by the menu.
func TestCricketMenuAnswers(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{"yes", "no"} {
		c := townOf(t, 42, TownVillage, 0, nil)
		b := c.town
		end, _ := b.sportsField()
		other := b.TownsfolkID(1)
		for _, id := range []string{player, other} {
			moveTo(b, id, Placement{Cell: end})
		}
		b.Cricket = &CricketMatch{Place: "field", Cell: end, Phase: "ask", Asked: player, AskUntil: 4, Sides: [2][]string{{other}, nil}}
		options, err := c.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, option := range options {
			if option.Action == ActionCricket && option.Args.Body == answer {
				found = true
				r := c.Submit(player, spatialProposal(c, "reply", option.Action, option.Args))
				if r.Status != "accepted" || c.town.inCricket(player) != (answer == "yes") || !restores(t, c.town, c) {
					t.Fatal(answer, r.Message, c.town.Validate())
				}
			}
		}
		if !found {
			t.Fatal("missing cricket answer", answer)
		}
	}
}

func TestPokerKeepsAReserveAndHidesCards(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	upAndAbout(t, b)
	player := b.playerID()
	other := "town/guest" // A seated adult at the second table.
	for id, e := range b.Entities {
		if e.Spare != 0 {
			t.Fatal("an allowance in a town with money", id, e.Spare) // Stakes come from money (money.go).
		}
	}
	stake, reserve := b.pokerStake(), b.pokerReserve()
	withTraits(b, other, func(e *SpatialEntity) { e.Money = int64(reserve + 4*stake) })
	withTraits(b, player, func(e *SpatialEntity) { e.Money = int64(reserve + 4*stake) })
	total := func() int64 {
		n := int64(0)
		for _, e := range b.Entities {
			n += e.Money
		}
		if b.Poker != nil {
			n += int64(b.Poker.Pot)
		}
		return n
	}
	start := total()
	at := b.Entities[other].Placement.Cell
	moveTo(b, player, Placement{Cell: at})

	if _, _, ok := b.cardTable(player); !ok {
		t.Fatal("missing second table")
	}
	for b.now < 100 && !b.acceptsEuchre(other) {
		b.now++
	}
	before := b.Entities[player].Money
	effect, fail := b.planPoker(player, "")
	if fail != nil || effect.payload.Poker == nil {
		t.Fatal(fail, effect.message)
	}
	g := effect.payload.Poker
	if g.seatOf(player) < 0 || g.seatOf(other) < 0 || strings.Contains(effect.message, cardWord(g.Hole[g.seatOf(other)][0])) {
		t.Fatal("the other hand is on the page", effect.message)
	}
	for i := range g.Purse {
		if g.Purse[i] < reserve || g.Stake != stake {
			t.Fatal("reserve", i, g.Purse[i])
		}
	}
	b.installPoker(g, b.now)
	if b.Entities[player].Money != before-int64(stake) || total() != start {
		t.Fatal("the ante did not leave the purse for the pot", before, b.Entities[player].Money)
	}
	if data, err := b.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	for range 12 {
		if b.Poker == nil || b.Poker.Phase == "over" {
			break
		}
		seat := b.Poker.seatOf(player)
		body := "check"
		if b.Poker.Turn == seat {
			choices := b.pokerChoices(b.Poker, seat)
			body = choices[0].Token
		}
		effect, fail = b.planPoker(player, body)
		if fail != nil {
			t.Fatal(fail.message)
		}
		b.installPoker(effect.payload.Poker, b.now)
	}
	if b.Poker != nil {
		t.Fatal("hand did not finish")
	}
	if b.Entities[player].Money < int64(reserve) || b.Entities[other].Money < int64(reserve) {
		t.Fatal("someone was spent out", b.Entities[player].Money, b.Entities[other].Money)
	}
	if total() != start {
		t.Fatal("the hand made or lost money", start, total())
	}
}

// Someone may buy lunch in the middle of a hand. The table knows what it
// cost them, or the town would no longer open (validPoker).
func TestLunchDuringAPokerHand(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	upAndAbout(t, b)
	player, other := b.playerID(), "town/guest"
	for _, id := range []string{player, other} {
		withTraits(b, id, func(e *SpatialEntity) { e.Money = int64(b.pokerReserve() + 100*b.pokerStake()) })
	}
	moveTo(b, player, Placement{Cell: b.Entities[other].Placement.Cell})
	for b.now < 100 && !b.acceptsEuchre(other) {
		b.now++
	}
	effect, fail := b.planPoker(player, "")
	if fail != nil || effect.payload.Poker == nil {
		t.Fatal(fail, effect.message)
	}
	b.installPoker(effect.payload.Poker, b.now)

	for id, food := range b.Entities {
		if food.Food && food.Placement.HolderID == other {
			b.makeGone(id)
		}
	}
	ate := false
	for i := range b.Businesses { // Something to eat on every counter.
		bz := &b.Businesses[i]
		if wares := b.waresOf(bz); len(wares) > 0 {
			b.Entities[bz.FloorID+"/lunch"] = SpatialEntity{Name: wares[0].Name, Kind: Item, Food: true, ForSale: bz.FloorID, Placement: Placement{Cell: bz.Entry}}
		}
	}
	for tick := b.now; tick < b.now+minutesPerDay && !ate; tick++ {
		for i := range b.Businesses {
			if ate {
				break
			}
			e := b.Entities[other]
			before, at := e.Money, e.Placement
			e.Placement = Placement{Cell: b.Businesses[i].Entry}
			b.lunch(other, &e, tick)
			e.Placement = at
			b.Entities[other] = e
			ate = e.Money < before
		}
	}
	if !ate {
		t.Fatal("nobody sold them lunch")
	}
	if err := b.validPoker(); err != nil {
		t.Fatal(err)
	}
}
