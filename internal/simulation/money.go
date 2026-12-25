// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
)

// Money (docs/plans/money.md, step 1; owner decisions of 13 December 2026:
// a whole town economy, exact amounts when counted, a currency picked by the
// seed from a list). In a sized town on the minute clock:
//   - The currency. Real money by region in the past and present, pounds
//     or dollars; the seed picks from a made-up list in the future
//     settings, which packs can add to or replace (currencyList).
//   - Who holds it. Every adult starts with a purse from the seed; a child
//     has a little pocket money. Each business, and the workplace, starts with
//     money of its own for wages and supplies. Nothing is made from nothing
//     after that.
//   - Wages. At the end of a shift, whoever worked it is paid by their
//     business: a day's wage for that job there, from the seed. A business
//     that can't pay in full pays what it has. Nobody is paid for a day off.
//   - Counting. Each person knows exactly what they have; the player counts
//     it with "count money", which takes no game time. Others' money stays
//     hidden.
//
// Buying and selling come next (step 2); until then money only moves as
// wages. Nobody goes hungry or homeless for want of it in the base game.

// Currency is one a town can use, as its single and plural names.
type Currency struct {
	ID   string `json:"id"`
	One  string `json:"one"`
	Many string `json:"many"`
}

var currencies = []Currency{
	{"tally", "tally", "tallies"},
	{"bobbin", "bobbin", "bobbins"},
	{"thimble", "thimble", "thimbles"},
	{"pip", "pip", "pips"},
	{"chit", "chit", "chits"},
	{"acorn", "acorn", "acorns"},
}

const (
	purseLeast, purseMost   = 40, 240    // An adult's starting purse.
	pocketLeast, pocketMost = 0, 12      // A child's pocket money.
	fundLeast, fundMost     = 3000, 8000 // A business's money to start with.
	wageLeast, wageMost     = 30, 70     // A day's wage, for each job at each place.
	workplaceFund           = "workplace"
)

var moneyPhraseIDs = []string{"money-count", "money-count-none"}

// hasMoney reports whether this town keeps money.
func (b *Town) hasMoney() bool { return b.MinuteClock }

// currencyList is the money the town can count in. Real money by region
// (owner, 24 December 2026): a town of the past or present counts in its
// region's own money, pounds in England and dollars in the Midwest; the
// made-up money (tallies and the rest) is for the future settings, such as
// the garden town, and for packs, whose added money stays on the list.
func (b *Town) currencyList() []Currency {
	list := currencies
	if b.Content != nil && len(b.Content.Currencies) > 0 {
		list = b.Content.Currencies
	}
	if b.Era == eraFuture {
		return list
	}
	real := pounds
	if b.region() == regionMidwest {
		real = dollars
	}
	var out []Currency
	base := false
	for _, c := range list {
		if slices.Contains(currencies, c) {
			base = true
		} else {
			out = append(out, c)
		}
	}
	if base {
		out = append(out, real)
	}
	if len(out) == 0 {
		return list
	}
	return out
}

// pounds are an English town's money.
var pounds = Currency{"pound", "pound", "pounds"}

// currency is the town's, picked by the seed.
func (b *Town) currency() Currency {
	list := b.currencyList()
	return list[seededSample(b.Seed, "currency", 0)%uint64(len(list))]
}

// amount says a sum in the town's currency: "1 tally", "47 tallies".
func (b *Town) amount(n int64) string {
	c := b.currency()
	if n == 1 {
		return "1 " + c.One
	}
	return strconv.FormatInt(n, 10) + " " + c.Many
}

// giveMoney gives a new town its purses and the businesses their funds.
func (b *Town) giveMoney() {
	if !b.hasMoney() {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		least, most := int64(purseLeast), int64(purseMost)
		if b.isChild(id) {
			least, most = pocketLeast, pocketMost
		}
		if id == b.playerID() {
			least, most = b.askedPurse(least, most) // self.go
		}
		e.Money = least + int64(seededSample(b.Seed, "money/purse/"+id, 0)%uint64(most-least+1))
		b.Entities[id] = e
	}
	for i := range b.Businesses {
		if b.isWorkplace(&b.Businesses[i]) {
			continue // Its money is its own (WorkplaceMoney).
		}
		b.Businesses[i].Money = fundLeast + int64(seededSample(b.Seed, "money/fund/"+b.Businesses[i].FloorID, 0)%(fundMost-fundLeast+1))
	}
	b.WorkplaceMoney = fundLeast + int64(seededSample(b.Seed, "money/fund/"+workplaceFund, 0)%(fundMost-fundLeast+1))
}

// wageOf is a day's wage for this person's job at this place.
func (b *Town) wageOf(place, id string) int64 {
	job := b.role(id)
	if j := b.contractOn(id, townDay(b.now)); j != nil {
		job = j.Role
	}
	if job == "" {
		if h := b.handOf(id); h != nil {
			job = h.Role
		}
	}
	wage := wageLeast + int64(seededSample(b.Seed, "money/wage/"+place+"/"+job, 0)%(wageMost-wageLeast+1))
	if b.standing(id) == BeyondSatisfactory {
		wage += max(1, wage/int64(b.rangeFor("raise/"+id, 4, 9)))
	}
	return b.councilWage(wage) // As the council has set it (council_meeting.go).
}

// payWages pays everyone whose shift ends this minute and who worked today.
func (b *Town) payWages(tick int64) {
	if !b.hasMoney() {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	day, minute := townDay(tick), b.ClockMinute(tick)
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if j := b.contractOn(id, day); j != nil && !e.Dead {
			b.shiftPay(id, *j, tick)
			continue
		}
		if e.Kind != Actor || e.Dead || id == b.playerID() {
			continue
		}
		place, _, _, end, ok := b.workShiftOf(id)
		if !ok || end != minute || b.offWork(id, day) {
			continue
		}
		fund, wage := &b.WorkplaceMoney, b.wageOf(place, id)
		if bz := b.businessOn(place); bz != nil {
			fund, wage = b.wageFund(bz), b.troubleWage(bz, wage) // public_pay.go, trouble.go
		}
		b.pay(id, fund, wage)
	}
	if minute == closingMinute {
		prefix := url.PathEscape(b.WorldID) + "/"
		for _, post := range b.staffPosts() { // The workplace's own staff, at closing.
			if id := prefix + post.LocalID(); b.Entities[id].Kind == Actor && !b.Entities[id].Dead && !b.offWork(id, day) {
				b.pay(id, &b.WorkplaceMoney, b.wageOf(b.InteriorID, id))
			}
		}
	}
}

// pay moves a wage from a fund to someone, as much of it as the fund holds.
func (b *Town) pay(id string, fund *int64, wage int64) {
	pay := min(wage, *fund)
	if pay <= 0 {
		return
	}
	*fund -= pay
	if budget := b.budget(); budget != nil && budget != fund {
		tax := b.taxOn(pay) // taxes.go
		*budget += tax
		pay -= tax
	}
	e := b.Entities[id]
	e.Money += pay
	b.Entities[id] = e
	b.keepPokerPurse(id, pay)
}

// moneyTotal is all the money in town: people's, businesses', and any on a
// poker table. It never changes: money only goes round.
func (b *Town) moneyTotal() int64 {
	n := b.WorkplaceMoney
	for _, e := range b.Entities {
		n += e.Money + e.Savings // bank.go
	}
	for _, bz := range b.Businesses {
		n += bz.Money
	}
	if b.Poker != nil {
		n += int64(b.Poker.Pot)
	}
	if b.Bingo != nil {
		n += int64(b.Bingo.Pot)
	}
	return n
}

// keepPokerPurse keeps a hand of poker's purse in step with someone's money
// when it changes during the hand (holdem.go).
func (b *Town) keepPokerPurse(id string, delta int64) {
	seat := b.Poker.seatOf(id)
	if seat < 0 || delta == 0 || !b.hasMoney() {
		return
	}
	g := b.Poker.clone()
	g.Purse[seat] += int(delta)
	b.Poker = g
}

// MoneyWords is what someone knows they have, counted: the exact amount.
func (b *Town) MoneyWords(id string) string {
	if !b.hasMoney() {
		return ""
	}
	n := b.Entities[id].Money
	if n == 0 {
		return b.fillPhrase("money-count-none", "You count your money. You have no {currency} at all.", map[string]string{"currency": b.currency().Many})
	}
	return b.fillPhrase("money-count", "You count your money: {amount}.", map[string]string{"amount": b.amount(n)})
}

func (b *Town) validMoney() error {
	for id, e := range b.Entities {
		if e.Money < 0 || e.Money != 0 && (!b.hasMoney() || e.Kind != Actor) {
			return fmt.Errorf("invalid money for %q", id)
		}
	}
	for _, bz := range b.Businesses {
		if bz.Money < 0 || bz.Money != 0 && !b.hasMoney() {
			return fmt.Errorf("invalid money at %q", bz.FloorID)
		}
	}
	if b.WorkplaceMoney < 0 || b.WorkplaceMoney != 0 && !b.hasMoney() {
		return fmt.Errorf("invalid money at the workplace")
	}
	return nil
}
