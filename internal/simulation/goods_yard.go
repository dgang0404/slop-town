// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
	"strings"
)

// The goods yard (docs/plans/workplaces-and-economy.md: "a dispatcher who
// keeps the supply chains coordinated"). A big town's yard stands on its
// street, kept by a dispatcher, with carters to send (goods_yard.sql). It's
// added like the allotments, so no town loses another place to it, and it's
// never the player's starting workplace. While someone is at the yard to
// see to it:
//   - A held-up round. A delivery set aside at its supplier, its carrier late
//     or off (supply_chains.go), is seen at once, and a free carter sent for
//     it. They fetch and carry it like any helper (chain_helpers.go).
//   - A shop that would go short. When its supplier has nothing to send, the
//     dispatcher finds another place in town with some to spare: one that
//     gets the same goods, or else another that could supply the shop. A
//     carter takes it round, and the shop pays the place it came from.
//   - With no carter free, or the yard shut, things go as they always did:
//     neighbours lend a hand, or the shop goes without.
//   - Carriage. A shop pays the yard a small part of what each delivery its
//     carters bring is worth.
//   - Asking. The yard's people say what's late and who has gone for it, and
//     the board by the door shows the same. Someone the dispatcher trusts, or
//     who works there, can ask to help and be given a round. With the player
//     on shift, the dispatcher keeps a late round for them a while.

const goodsYardKind = "goods-yard"

var (
	yardCarriage = seededNumber{"yard carriage", 15, 35} // In a hundred of what a delivery is worth, paid to the yard for bringing it.
	yardKeeps    = seededNumber{"yard keeps", 15, 30}    // Minutes a late round is kept for the player, on shift there.
)

var goodsYardIDs = []string{"yard-board-clear", "yard-board-late", "yard-board-out", "yard-late", "yard-sent", "yard-redirected", "yard-mine", "yard-ask"}

// addedApart is whether a kind of place is added to a big town on its own,
// out of the street's draw, and is never the player's starting workplace.
func addedApart(kind string) bool {
	return ownPlotKind(kind) || kind == goodsYardKind || kind == villageHallKind || kind == bathsKind || kind == observatoryKind || kind == iceParlourKind || kind == townInnKind || kind == marketKind || kind == laundryKind || kind == dentistKind || kind == musicShopKind || kind == gymKind || diningRoomKind(kind) || len(taughtAt(kind)) > 0
}

// goodsYard is the town's goods yard, unless it's closed for good or a while.
func (b *Town) goodsYard() *Business {
	i := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == goodsYardKind })
	if i < 0 || b.Businesses[i].Shut || b.closedForAWhile(&b.Businesses[i]) {
		return nil
	}
	return &b.Businesses[i]
}

// yardCrew is who is seeing to the yard just now, its keeper if they're
// there, and the others on shift there; "" with nobody.
func (b *Town) yardCrew() (dispatcher string, carters []string) {
	yard := b.goodsYard()
	if yard == nil {
		return "", nil
	}
	for _, id := range b.peopleOn(yard.FloorID) {
		switch {
		case !b.onShiftHere(id):
		case id == yard.Worker:
			dispatcher = id
		default:
			carters = append(carters, id)
		}
	}
	if dispatcher == "" { // Another sees to it while the keeper's away; never the player, who isn't made to.
		if i := slices.IndexFunc(carters, func(id string) bool { return id != b.playerID() }); i >= 0 {
			dispatcher, carters = carters[i], slices.Delete(carters, i, i+1)
		}
	}
	return dispatcher, carters
}

// setNow makes this tick the town's now, for the minute's own rounds, and
// returns what puts it back.
func (b *Town) setNow(tick int64) func() {
	saved := b.now
	b.now = tick
	return func() { b.now = saved }
}

// freeCarter is a carter the dispatcher can send now, by the seed, or "".
// Nobody is sent without someone to send them.
func (b *Town) freeCarter(day int64) string {
	dispatcher, carters := b.yardCrew()
	if dispatcher == "" {
		return ""
	}
	carters = slices.DeleteFunc(carters, func(id string) bool {
		e := b.Entities[id]
		return id == b.playerID() || e.Carrying != "" || e.HeldUntil > 0 || e.PausedUntil > b.now ||
			slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.Helper == id || d.Carrier == id && !d.Waiting })
	})
	if len(carters) == 0 {
		return ""
	}
	return carters[seededSample(b.Seed, "yard/carter", uint64(day))%uint64(len(carters))]
}

// sendCarter has the dispatcher send a carter for a delivery that waits at
// its supplier. Called each minute with it (supplyRounds).
func (b *Town) sendCarter(d *Delivery, c supplyChain, tick, minute, day int64) {
	if d.Helper != "" || b.Entities[d.Item].Placement.HolderID != "" {
		return
	}
	defer b.setNow(tick)()
	if dispatcher, carters := b.yardCrew(); dispatcher != "" && slices.Contains(carters, b.playerID()) && minute < c.expected+b.minutes(yardKeeps) {
		b.askForDelivery(c, d.Item, day) // Word is sent to the shop, and the round is kept for the player to ask for.
		return
	}
	d.Helper = b.freeCarter(day)
}

// redirect has the dispatcher move goods to a shop whose supplier ran
// short, from another place with some to spare, and reports whether it did.
func (b *Town) redirect(c supplyChain, id string, tick, minute, day int64) bool {
	defer b.setNow(tick)()
	carter := b.freeCarter(day)
	if carter == "" {
		return false
	}
	from, goods, ok := b.spareFrom(c, day)
	if !ok {
		return false
	}
	c.supplier, c.goods, c.carrier = from, goods, carter
	if !b.setAside(c, id, tick, minute) {
		return false
	}
	d := &b.Deliveries[len(b.Deliveries)-1]
	d.Helper, d.From = carter, from.floor
	return true
}

// sameGoods reports whether two deliveries are of the same thing, however
// they're packed: a box of nails and a keg of nails.
func sameGoods(a, b string) bool {
	last := func(s string) string { return s[strings.LastIndexByte(s, ' ')+1:] }
	return a != "" && last(a) == last(b)
}

// spareFrom is another place in town with something for a shop whose
// supplier ran short: one with the same goods in, or else one that could
// supply it with something else it uses.
func (b *Town) spareFrom(c supplyChain, day int64) (supplySource, string, bool) {
	has := func(bz *Business) bool { // Open, and not short itself.
		return !bz.Shut && !b.notShop(bz) && bz.FloorID != c.customer.FloorID && bz.FloorID != c.supplier.floor && b.openAt(bz, b.now) &&
			!slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == bz.FloorID })
	}
	var same, other []supplyOption
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !has(bz) || b.breakOn(bz, day) != "" {
			continue
		}
		if _, goods, ok := b.supplierOn(bz, day); ok && sameGoods(goods, c.goods) {
			same = append(same, supplyOption{supplySource{bz.FloorID, bz.Kind, bz.Helpers}, goods})
		}
	}
	for _, o := range b.supplierOptions(c.customer) {
		bz := b.businessOn(o.from.floor)
		if bz == nil || !has(bz) {
			continue
		}
		if farmSource(o.from.kind) {
			if o.goods, _ = b.cropDelivery(o.from.kind, c.customer.Kind, day); o.goods == "" {
				continue // Nothing ripe there either.
			}
		}
		if sameGoods(o.goods, c.goods) {
			same = append(same, o)
		} else {
			other = append(other, o)
		}
	}
	if len(same) == 0 {
		same = other
	}
	if len(same) == 0 {
		return supplySource{}, "", false
	}
	o := same[seededSample(b.Seed, "yard/spare/"+c.customer.FloorID, uint64(day))%uint64(len(same))]
	return o.from, o.goods, true
}

// payCarriage pays the yard for a delivery its carter brought: a part of
// what it was worth, from whoever paid for it.
func (b *Town) payCarriage(d Delivery, payer *int64, worth int64) {
	yard := b.goodsYard()
	if yard == nil || !b.worksThere(d.Carrier, yard) {
		return
	}
	fee := min(*payer, worth*int64(b.number(yardCarriage))/100)
	*payer -= fee
	yard.Money += fee
}

// worksThere reports whether someone works at a place, on its staff or by
// a contract for today.
func (b *Town) worksThere(id string, bz *Business) bool {
	place, _, _, _, ok := b.workShiftOf(id)
	return worksAt(bz, id) || ok && place == bz.FloorID
}

// lateRound is the round the yard is seeing to: one someone has gone for
// first, or else one still waiting. Nil with none.
func (b *Town) lateRound(yard *Business) *Delivery {
	var waits *Delivery
	for i := range b.Deliveries {
		d := &b.Deliveries[i]
		switch {
		case d.Helper != "" && !d.Dropped && b.worksThere(d.Helper, yard):
			return d
		case d.Waiting && d.Helper == "" && waits == nil:
			waits = d
		}
	}
	return waits
}

// roundVars are the words for a late round.
func (b *Town) roundVars(d *Delivery) map[string]string {
	name := b.Entities[d.Item].Name
	vars := map[string]string{"goods": name, "a": indefinite(name), "place": b.placeName(d.To)}
	if d.Helper != "" {
		vars["carter"] = b.theName(d.Helper)
	}
	from := d.From
	if from == "" {
		if bz := b.chainCustomer(d.To); bz != nil {
			s, _, _ := b.supplierOn(bz, townDay(b.now))
			from = s.floor
		}
	}
	vars["from"] = b.placeName(from)
	return vars
}

// yardWords is what someone who works at the yard says, asked what's up:
// what's late, and who has gone for it.
func (b *Town) yardWords(id string) (string, bool) {
	yard := b.goodsYard()
	if yard == nil || !b.worksThere(id, yard) {
		return "", false
	}
	d := b.lateRound(yard)
	if d == nil {
		return "", false
	}
	vars := b.roundVars(d)
	switch {
	case d.Helper == "":
		return b.fillPhrase("yard-late", "The {goods} for {place} is late, and I've nobody to send for it.", vars), true
	case d.Helper == id:
		return b.fillPhrase("yard-mine", "I'm taking the {goods} from {from} to {place}. They'd have gone without.", vars), true
	case d.From != "":
		return b.fillPhrase("yard-redirected", "There was nothing to send {place} today, so {carter} is taking them {a} {goods} from {from}.", vars), true
	}
	return b.fillPhrase("yard-sent", "The {goods} for {place} was held up, so I've sent {carter} for it.", vars), true
}

// yardBoard is the board by the yard's door, as anyone there can read it.
func (b *Town) yardBoard(yard *Business) string {
	d := b.lateRound(yard)
	if d == nil {
		return b.phrase("yard-board-clear", "The day's rounds are chalked on a board by the door, and none is marked late.")
	}
	vars := b.roundVars(d)
	if d.Helper == "" {
		return b.fillPhrase("yard-board-late", "On the board by the door, the {goods} for {place} is marked late, with no name beside it.", vars)
	}
	vars["carter"] = cmp.Or(b.Entities[d.Helper].Name, vars["carter"])
	return b.fillPhrase("yard-board-out", "On the board by the door, the {goods} for {place} is marked late, with {carter} chalked beside it.", vars)
}

// yardAsk is the round the dispatcher gives someone who asks if they can
// help: one that's late with nobody sent, its shop waiting, to someone who
// works there or whom they trust. It returns the words and the request's ID.
func (b *Town) yardAsk(speaker, listener string) (string, string) {
	day := townDay(b.now)
	yard := b.goodsYard()
	if yard == nil {
		return "", ""
	}
	if dispatcher, _ := b.yardCrew(); dispatcher != listener {
		return "", ""
	}
	if e := b.Entities[speaker]; !b.worksThere(speaker, yard) && (!b.freeToCarry(speaker, day) || b.Entities[listener].Trust[speaker] < trustedLevel) || e.Carrying != "" {
		return "", ""
	}
	for i := range b.Deliveries {
		d := &b.Deliveries[i]
		if !d.Waiting || d.Helper != "" || b.Entities[d.Item].Placement.HolderID != "" {
			continue
		}
		q := slices.IndexFunc(b.Quests, func(q Quest) bool { return q.ID == deliveryRequestID(d.To, day) && q.DoneBy == "" && !q.Dropped })
		if q < 0 {
			continue
		}
		return b.fillPhrase("yard-ask", "The {goods} for {place} is late. It's waiting at {from}. Would you take it round?", b.roundVars(d)), b.Quests[q].ID
	}
	return "", ""
}
