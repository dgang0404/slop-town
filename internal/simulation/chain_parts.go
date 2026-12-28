// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"maps"
	"slices"
)

// The three parts of a supply chain change hands every shift (owner, 27
// December 2026: "everyone chaning rolls will keep the game moving"; the
// details by the question tool). Most places both send goods and take them
// in, so somebody does every part without changing jobs:
//   - Packing up what's to go, at the place it comes from. Done well there's
//     more of it fit to sell at the other end, and done badly there's less.
//   - Carrying it there (supply_chains.go). One day the supplier's people take
//     it, and the next the shop it's for sends one of its own to fetch it.
//   - Putting it out, at the place it's for. Done well, more is on show.
// Each day every part moves one along the crew. The keeper minds the place,
// and does a part only where there's nobody else. Townsfolk do theirs as the
// goods set off and arrive. The player has theirs to do or leave: left, a
// colleague packs it, the carrying is offered round as any late round is,
// and nothing extra is put out.

const (
	ActionChainPart ActionKind = "chain_part"
	chainPartDone              = "chain_part_done"
	partPack                   = "pack"
	partCarry                  = "carry"
	partPutOut                 = "put out"
	partTarget                 = 10 // What packing or putting out has to beat: even odds for somebody ordinary.
	partsMost                  = 3  // The most parts anybody has in a shift (owner: "1-3").
)

var chainPartTakes = seededNumber{"a chain's part takes", 5, 15}

var chainPartIDs = []string{"chain-pack-well", "chain-pack-badly", "chain-put-well", "chain-put-badly", "fail-chain-part", "chain-part-pack", "chain-part-carry", "chain-part-put-out"}

func init() {
	longActionMinutes[ActionChainPart], longActionVerb[ActionChainPart] = int64(chainPartTakes.most), "working"
}

// ChainTurn is how a day's packing and putting out went for one place's
// delivery: 1 for well, -1 for badly, 0 for not done.
type ChainTurn struct {
	Day         int64
	Packed, Put int    `json:",omitempty"`
	PackedBy    string `json:",omitempty"`
	PutBy       string `json:",omitempty"`
	In          bool   `json:",omitempty"` // It's come, and can be put out.
}

// ChainPart is one part of one chain, for one person's shift.
type ChainPart struct {
	Part, Goods string
	From, To    string // Floors.
	Done, Ready bool
}

// withPlayer is a place's crew, with the player if they work there today.
func (b *Town) withPlayer(z *Business, crew []string) []string {
	if id := b.playerID(); z != nil && id != "" && !slices.Contains(crew, id) && b.employedAt(z, id) {
		return append(slices.Clip(crew), id)
	}
	return crew
}

// onRota is who has a part today, some places along from the day's carrier:
// the next of the crew who's at work, other than one with another part.
func (b *Town) onRota(key string, crew []string, day int64, along int, not string) string {
	first := b.rota(key, len(crew), day) + along
	for n := range crew {
		if id := crew[(first+n)%len(crew)]; id != not && b.Entities[id].Kind == Actor && !b.Entities[id].Dead && !b.offWork(id, day) {
			return id
		}
	}
	return ""
}

// rota moves one along the crew each day, from a place the seed picks.
func (b *Town) rota(key string, crew int, day int64) int {
	if crew == 0 {
		return 0
	}
	return int((seededSample(b.Seed, "chain/carrier/"+key, 0)%uint64(crew) + uint64(max(0, day))) % uint64(crew))
}

// fetchedToday gives a day's delivery to one of the shop's own helpers to
// fetch, at a time in their shift. The two ends take the carrying in turn,
// day about, so a place with one helper has more than one part for them. On
// a day something goes wrong it's the supplier's trouble, as before.
func (b *Town) fetchedToday(c *supplyChain, day, lo, end int64) {
	to := c.customer
	if c.broken != "" || b.isWorkplace(to) || b.rota(to.FloorID+"/ends", 2, day) == 0 {
		return
	}
	crew := b.withPlayer(to, to.Helpers)
	first := b.rota(to.FloorID+"/collect", len(crew), day)
	for n := range crew {
		who := crew[(first+n)%len(crew)]
		_, _, start, stop, ok := b.workShiftOf(who)
		earliest, latest := max(lo, start+b.minutes(deliveryShiftLead)), min(end, stop)-b.minutes(deliveryBeforeEnd)
		if !ok || b.Entities[who].Dead || b.offWork(who, day) || latest <= earliest {
			continue
		}
		c.collector, c.until = who, min(end, stop)
		c.minute = earliest + int64(seededSample(b.Seed, "chain/fetch/"+to.FloorID, uint64(day))%uint64(latest-earliest))
		c.expected = c.minute
		return
	}
}

// carrying is who has the carrying today, from whichever end.
func (c supplyChain) carrying() string { return cmp.Or(c.collector, c.carrier) }

// sendCollector puts a delivery by for whoever's fetching it, and sets a
// townsperson off, if they're at work with their hands free.
func (b *Town) sendCollector(c supplyChain, id string, tick, minute, day int64) bool {
	who := c.collector
	e := b.Entities[who]
	if who == "" || who != b.playerID() && (!e.aware() || e.Dead || e.Carrying != "" || e.HeldUntil > 0 || e.PausedUntil > tick || !b.seekThere(c.customer.FloorID, e.Placement.Cell) ||
		slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.Helper == who || d.Carrier == who })) {
		return false
	}
	if !b.setAside(c, id, tick, minute) {
		return false
	}
	b.packedUp(c, day, tick)
	if who != b.playerID() && b.canCarryThing(who, id, b.Entities[id], false) == nil {
		b.Deliveries[len(b.Deliveries)-1].Helper = who
	} // Too much for them: it waits, and goes round like any late one.
	return true
}

// packerOf is who packs a delivery: the next along from whoever carries it,
// or the keeper where there's nobody else.
func (b *Town) packerOf(c supplyChain, day int64) string {
	keeper := ""
	if s := b.businessOn(c.supplier.floor); s != nil {
		keeper = s.Worker
	}
	return cmp.Or(b.onRota(c.customer.FloorID, c.supplier.carriers, day, 1, c.carrying()), keeper)
}

// putterOf is who puts a delivery out, by the same rule.
func (b *Town) putterOf(c supplyChain, day int64) string {
	return cmp.Or(b.onRota(c.customer.FloorID, b.withPlayer(c.customer, c.customer.Helpers), day, 2, c.carrying()), c.customer.Worker)
}

// chainPartsOf are the parts somebody has today, no more than partsMost.
func (b *Town) chainPartsOf(id string, day int64) (parts []ChainPart) {
	if b.offWork(id, day) {
		return nil
	}
	for _, c := range b.supplyChainsOn(day) {
		if len(parts) == partsMost {
			break
		}
		turn := b.chainTurn(c.customer.FloorID, day)
		p := ChainPart{Goods: c.goods, From: c.supplier.floor, To: c.customer.FloorID}
		sent := slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.To == p.To && !d.Waiting })
		waits := slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.To == p.To && d.Waiting })
		switch id {
		case c.carrying():
			p.Part, p.Done, p.Ready = partCarry, turn.In, waits && !turn.In
		case b.packerOf(c, day):
			p.Part, p.Done, p.Ready = partPack, turn.PackedBy == id, turn.Packed == 0 && !sent && !turn.In
		case b.putterOf(c, day):
			p.Part, p.Done, p.Ready = partPutOut, turn.PutBy == id, turn.In && turn.Put == 0
		default:
			continue
		}
		parts = append(parts, p)
	}
	return parts
}

func (b *Town) chainTurn(to string, day int64) ChainTurn {
	if t := b.ChainTurns[to]; t.Day == day {
		return t
	}
	return ChainTurn{Day: day}
}

func (b *Town) keepChainTurn(to string, t ChainTurn) {
	next := maps.Clone(b.ChainTurns)
	if next == nil {
		next = map[string]ChainTurn{}
	}
	maps.DeleteFunc(next, func(_ string, was ChainTurn) bool { return was.Day < t.Day })
	next[to] = t
	b.ChainTurns = next
}

// partGoes is how well somebody does a part.
func (b *Town) partGoes(id, part, to string, tick int64) int {
	e := b.Entities[id]
	stat := e.Careful
	if part == partPutOut {
		stat = e.Outgoing // Knowing what makes people stop and look.
	}
	if b.check("chain-part/"+part+"/"+id+"/"+to, uint64(tick), partTarget, modifier(stat), b.BodyModifier(id, tick)) {
		return 1
	}
	return -1
}

// packedUp sees that a delivery about to go has been packed.
func (b *Town) packedUp(c supplyChain, day, tick int64) {
	to := c.customer.FloorID
	t := b.chainTurn(to, day)
	if t.Packed != 0 {
		return
	}
	who := b.packerOf(c, day)
	if who == b.playerID() || who == "" {
		who = c.carrying() // Left, so whoever's taking it packs it.
	}
	if who == b.playerID() {
		return // Neither done: it goes as it is.
	}
	t.Packed, t.PackedBy = b.partGoes(who, partPack, to, tick), who
	b.keepChainTurn(to, t)
}

// cameIn marks a delivery come, and has a townsperson put it out.
func (b *Town) cameIn(bz *Business, day, tick int64) ChainTurn {
	t := b.chainTurn(bz.FloorID, day)
	t.In = true
	chains := b.supplyChainsOn(day)
	i := slices.IndexFunc(chains, func(c supplyChain) bool { return c.customer.FloorID == bz.FloorID })
	if i < 0 {
		b.keepChainTurn(bz.FloorID, t)
		return t
	}
	if who := b.putterOf(chains[i], day); who != "" && who != b.playerID() {
		t.Put, t.PutBy = b.partGoes(who, partPutOut, bz.FloorID, tick), who
	}
	b.keepChainTurn(bz.FloorID, t)
	return t
}

// planChainPart is the player's own part: packing, or putting out.
func (b *Town) planChainPart(id string, actor SpatialEntity, part string) (spatialEffect, *actionFailure) {
	for _, p := range b.chainPartsOf(id, townDay(b.now)) {
		place := p.From
		if part == partPutOut {
			place = p.To
		}
		if p.Part != part || part == partCarry || !p.Ready || !b.seekThere(place, actor.Placement.Cell) || !b.onShiftHere(id) {
			continue
		}
		went, line, fallback := b.partGoes(id, part, p.To, b.now), "chain-pack-well", "Packed tight, with straw in the gaps. The {goods} could go down a flight of stairs."
		switch {
		case part == partPack && went < 0:
			line, fallback = "chain-pack-badly", "It's all in, but something shifts when you lift the {goods}."
		case part == partPutOut && went > 0:
			line, fallback = "chain-put-well", "You put the {goods} where the light falls, and stand back. You'd buy it."
		case part == partPutOut:
			line, fallback = "chain-put-badly", "The {goods} is out, more or less where there was room."
		}
		return spatialEffect{kind: chainPartDone, payload: EventPayload{Target: p.To, Body: part, Value: uint64(went + 1)}, entityID: id, entity: actor,
			message: b.fillPhrase(line, fallback, map[string]string{"goods": p.Goods})}, nil
	}
	return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase("fail-chain-part", "There's nothing of yours to do with that just now. “shift” says what's yours today.")}
}

// chainPartKept keeps a part done, from its event.
func (b *Town) chainPartKept(event Event) {
	to, went := event.Payload.Target, int(event.Payload.Value)-1
	day := townDay(event.Tick)
	t := b.chainTurn(to, day)
	if event.Payload.Body == partPack {
		t.Packed, t.PackedBy = went, event.ActorID
	} else {
		t.Put, t.PutBy = went, event.ActorID
		if bz := b.businessOn(to); bz != nil && went > 0 && b.hasMoney() {
			for _, w := range b.waresOf(bz) { // What the shop's own hand would have put out besides.
				if b.onMenu(bz, w, day) {
					b.putOut(bz, w, 1)
				}
			}
		}
	}
	b.keepChainTurn(to, t)
}

func (b *Town) validChainTurns() bool {
	for _, t := range b.ChainTurns {
		if t.Day < 0 || t.Packed < -1 || t.Packed > 1 || t.Put < -1 || t.Put > 1 {
			return false
		}
	}
	return true
}
