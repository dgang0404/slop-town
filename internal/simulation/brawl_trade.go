// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// The quiet trade, with the brawler's pack and the grown-up pack together
// (owner, 26 December 2026; docs/plans/mods.md, "A brawler's pack"). A supply
// chain like any other, against the law, and nothing shown says who's in it.
//
//   - The source. A hidden maker, busy at it at home some days. What
//     that's like is told, the smell and the nerves of it, and never how it's
//     done: a few household things named, and no amounts, steps or timings.
//   - The carry. One of a gang fetches it from the maker's door and takes it
//     to the dealer. Down in a fight, they can be robbed of it.
//   - The hand-out. The dealer sells it, a packet at a time, to anyone they
//     don't distrust. With none to sell, those with a habit go without.
//   - Seen at it by one of the law, they have the law to answer to. Somebody
//     careful who sees it may fetch them, and anyone who knows for certain can
//     inform. Taken away, they lose what they had on them.
//   - A gang with bad blood may lie in wait for the runner.
//
// With both packs a dose comes out of a packet; with the grown-up pack alone
// it's as it was. The player can go in with a maker or a dealer who trusts
// them, and carries for a gang by being in one.
const (
	ActionGoIn     ActionKind = "go_in_with"
	ActionGetOn    ActionKind = "get_on_with_it"
	ActionFetch    ActionKind = "fetch_packets"
	ActionHandOver ActionKind = "hand_over_packets"
	ActionBuyQuiet ActionKind = "buy_quietly"
	ActionInform   ActionKind = "inform"

	quietSold, quietTold, quietRefused = "sold", "told", "refused"

	seesDealFrom = 13 // What an onlooker has to beat to see what changed hands.
	informHarm   = 2  // Hours more in the cell for it.
	mostPackets  = 60 // More than this at the maker's, and they leave it be.
)

// Seeded: each draws its own (seeded_number.go).
var (
	makerBusy    = seededNumber{"maker busy", 2, 4}        // Days, on average, between one lot and the next.
	makerLot     = seededNumber{"maker lot", 8, 16}        // Packets in a lot.
	makerFrom    = seededNumber{"maker from", 600, 900}    // The minute of the day they start.
	runnerLoad   = seededNumber{"runner load", 6, 12}      // Packets carried at once.
	packetPrice  = seededNumber{"packet price", 30, 60}    // Out of a hundred of a middling day's pay.
	dealerShare  = seededNumber{"dealer share", 30, 50}    // Out of a hundred of the price, the dealer's own.
	triesFirst   = seededNumber{"tries first", 10, 25}     // Days, on average, before someone inclined to it tries.
	ambush       = seededNumber{"ambush", 3, 8}            // Chances in a hundred a day, for each point of bad blood.
	findsOut     = seededNumber{"finds out", 25, 60}       // Chances in a hundred they learn who informed.
	quietAnswers = seededNumber{"quiet answers", 660, 780} // The minute of the day from which the trade's people go about it.
)

// tradeWork and tradeFetch are the maker's work, and their door, a different
// one each time. The pack has the words; these stand in for it.
var (
	tradeWork  = [6]string{"You draw the curtains and get on with it. There's more put by when you stop."}
	tradeFetch = [3]string{"{Name} hands you something wrapped in newspaper, and shuts the door."}
)

// tradeLine is which of a pack line's few is told now.
func (b *Town) tradeLine(line, id string, of int) string {
	return fmt.Sprint(line, "-", 1+seededSample(b.Seed, line+"/"+id, uint64(b.now))%uint64(of))
}

// Trade is who's in it, and what's waiting at the maker's.
type Trade struct {
	Makers, Dealers []string
	Turf            string // The gang that carries it, by its place.
	Ready           int    `json:",omitempty"`
}

// trades reports whether the town has the quiet trade.
func (b *Town) trades() bool { return b.Trade != nil && b.brawls() && b.closeCompany() }

// isDose reports whether an activity of a pack's is a dose.
func (b *Town) isDose(action ActionKind) bool {
	key, ok := strings.CutPrefix(string(action), "activity-")
	if !ok {
		return false
	}
	_, dose := b.Rules.Needs["dose-"+key]
	return dose
}

// seedTrade picks a maker and a dealer, neither in a gang or the law, and the
// gang that carries between them.
func (b *Town) seedTrade() {
	if !b.brawls() || !b.closeCompany() || len(b.Gangs) == 0 {
		return
	}
	dose := false
	for key := range b.Rules.Activities {
		dose = dose || b.isDose(ActionKind("activity-"+key))
	}
	var could []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if e := b.Entities[id]; !e.Dead && e.Crook == "" && !b.isChild(id) && !b.isOfficer(id) && id != b.Guide && b.gangOf(id) < 0 && b.homeOf(id) != nil {
			could = append(could, id)
		}
	}
	if !dose || len(could) < 2 {
		return
	}
	shuffle(b.Seed, "trade/people", could)
	slices.SortStableFunc(could, func(x, y string) int { return b.Entities[x].Careful - b.Entities[y].Careful })
	turf := b.Gangs[seededSample(b.Seed, "trade/gang", 0)%uint64(len(b.Gangs))].Turf
	b.Trade = &Trade{Makers: could[:1:1], Dealers: could[1:2:2], Turf: turf, Ready: b.numberOf(could[0], makerLot)}
}

func (b *Town) setTrade(change func(*Trade)) {
	t := *b.Trade
	t.Makers, t.Dealers = slices.Clone(t.Makers), slices.Clone(t.Dealers)
	change(&t)
	b.Trade = &t
}

func (b *Town) makes(id string) bool { return b.trades() && slices.Contains(b.Trade.Makers, id) }
func (b *Town) deals(id string) bool { return b.trades() && slices.Contains(b.Trade.Dealers, id) }

// runsPackets reports whether someone's one of the gang that carries it.
func (b *Town) runsPackets(id string) bool {
	g := b.gangOf(id)
	return b.trades() && g >= 0 && b.Gangs[g].Turf == b.Trade.Turf
}

// knowsTrade is whether someone could say who sells.
func (b *Town) knowsTrade(id string) bool {
	if b.makes(id) || b.deals(id) || b.gangOf(id) >= 0 || b.Entities[id].Crook != "" {
		return true
	}
	for key, at := range b.Entities[id].ReliefAt {
		if at != 0 && strings.HasPrefix(key, "habit-") {
			return true
		}
	}
	return false
}

// atTheirDoor reports whether someone could be handed something by another:
// beside them, or on their step while they're in.
func (b *Town) atTheirDoor(id, other string) bool {
	at, them := b.Entities[id].Placement.Cell, b.Entities[other]
	if !them.aware() || id == other {
		return false
	}
	if inReach(at, them.Placement.Cell) {
		return true
	}
	h := b.homeOf(other)
	return h != nil && h.onFloor(them.Placement.Cell.FloorID) && inReach(at, h.Outside)
}

func (b *Town) priceOfPacket() int64 {
	who := b.Trade.Dealers[0]
	return max(1, b.coinsBetween("packet/"+who, 0, wageLeast, wageMost)*int64(b.numberOf(who, packetPrice))/100)
}

// planTrade is any of the trade's own acts.
func (b *Town) planTrade(id string, actor SpatialEntity, action ActionKind, target string) (spatialEffect, *actionFailure) {
	if !b.trades() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	them := b.Entities[target]
	vars := map[string]string{}
	if them.Kind == Actor {
		vars["name"], vars["Name"] = b.theName(target), capitalize(b.theName(target))
	}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	yes := func(kind, body string, value int64, line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{kind: kind, payload: EventPayload{Target: target, Body: body, Value: uint64(value), Destination: actor.Placement.Cell},
			entityID: id, entity: actor, message: fillVars(b.packLine(line, fallback), vars)}, nil
	}
	if action == ActionGetOn {
		h := b.homeOf(id)
		switch {
		case !b.makes(id):
			return no("fail-trade-not-yours", "That isn't your line of work.")
		case h == nil || !h.onFloor(actor.Placement.Cell.FloorID):
			return no("fail-trade-home", "Not here. At home, with the door shut.")
		case actor.MadeDay == townDay(b.now) || b.Trade.Ready >= mostPackets:
			return no("fail-trade-enough", "There's enough put by for now.")
		}
		actor.MadeDay = townDay(b.now)
		return yes("trade_worked", "", int64(b.numberOf(id, makerLot)), b.tradeLine("trade-worked", id, len(tradeWork)), tradeWork[0])
	}
	if them.Kind != Actor || target == id || b.isChild(target) {
		return no("fail-trade-who", "Not with them.")
	}
	if action == ActionInform {
		officer := b.officerBeside(id)
		switch {
		case officer == "":
			return no("fail-trade-no-law", "There's nobody from the law beside you to tell.")
		case !slices.Contains(actor.KnowsInTrade, target):
			return no("fail-trade-no-proof", "You'd need to know it for certain about somebody, not just guess.")
		case them.HeldUntil > 0 || slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Offender == target }):
			return no("fail-trade-told-already", "They know about {name}.")
		}
		vars["officer"] = capitalize(b.theName(officer))
		return yes("trade_informed", "", 0, "trade-informed", "You say it quietly, and you say it once. {officer} writes down {name}'s name and shuts the notebook.")
	}
	if !b.atTheirDoor(id, target) {
		return no("fail-trade-far", "You'd have to be beside {name}, and them awake.")
	}
	switch action {
	case ActionGoIn:
		switch {
		case b.makes(id) || b.deals(id):
			return no("fail-trade-in", "You're in it already.")
		case b.isOfficer(id) || !b.makes(target) && !b.deals(target) || !b.trusts(target, id):
			return no("fail-trade-go-in", "{Name} looks at you blankly. “In on what?”")
		}
		return yes("trade_joined", "", 0, "trade-joined", "{Name} thinks about it for longer than you'd like. “All right. You never heard it from me.”")
	case ActionFetch:
		switch {
		case !b.makes(target) || !b.runsPackets(id):
			return no("fail-trade-fetch", "{Name} has nothing for you.")
		case b.Trade.Ready == 0:
			return no("fail-trade-none", "“Nothing today,” says {name}. “Come back.”")
		case actor.Packets > 0:
			return no("fail-trade-carrying", "You're carrying some already.")
		}
		return yes("packets_fetched", "", int64(min(b.Trade.Ready, b.numberOf(id, runnerLoad))), b.tradeLine("trade-fetched", id, len(tradeFetch)), tradeFetch[0])
	case ActionHandOver:
		if !b.deals(target) || !b.runsPackets(id) || actor.Packets == 0 {
			return no("fail-trade-hand", "There's nothing to hand over to {name}.")
		}
		return yes("packets_handed_over", "", int64(actor.Packets), "trade-handed", "It goes from your coat to {name}'s without either of you looking down.")
	}
	// ActionBuyQuiet.
	if !b.deals(target) {
		if actor.AskedQuiet == target {
			return no("fail-trade-asked", "You've had your answer from {name}.")
		}
		actor.AskedQuiet = target
		if b.knowsTrade(target) && !b.distrusts(target, id) {
			vars["dealer"] = b.theName(b.Trade.Dealers[0])
			return yes("quiet_asked", quietTold, 0, "trade-told", "{Name} glances over your shoulder. “Not me. {dealer} might. I didn't say so.”")
		}
		return yes("quiet_asked", quietRefused, 0, "trade-refused", "{Name} stares at you. “I don't know what you take me for.”")
	}
	price := b.priceOfPacket()
	vars["amount"] = b.amount(price)
	switch {
	case b.distrusts(target, id) || b.isOfficer(id):
		return no("fail-trade-trust", "{Name} has no idea what you mean, and says so twice.")
	case them.Packets == 0:
		return no("fail-trade-out", "“I've nothing,” says {name}. “Nobody has.”")
	case actor.Money < price:
		return no("fail-trade-money", "It's {amount}, and you haven't got it.")
	}
	return yes("quiet_sold", quietSold, price, "trade-sold", "You shake hands with {name}. You're {amount} lighter, and there's a small packet in your palm.")
}

// traded is any of it, on the town.
func (b *Town) traded(event Event) {
	if !b.trades() {
		return
	}
	who, target, n := event.ActorID, event.Payload.Target, int(event.Payload.Value)
	e, them := b.Entities[who], b.Entities[target]
	know := func(id string, whom ...string) {
		o := b.Entities[id]
		for _, w := range whom {
			if w != id && !slices.Contains(o.KnowsInTrade, w) {
				o.KnowsInTrade = append(slices.Clone(o.KnowsInTrade), w)
			}
		}
		b.Entities[id] = o
	}
	switch event.Kind {
	case "trade_informed":
		if bz := b.station(); bz != nil {
			c := Callout{Caller: who, At: them.Placement.Cell, Since: event.Tick, Offender: target, Harm: informHarm}
			for _, id := range staffOf(bz) {
				if id != target && b.Entities[id].aware() && b.Entities[id].HeldUntil == 0 {
					b.endCallout(id)
					c.Officer = id
					b.Callouts = append(slices.Clip(b.Callouts), c)
				}
			}
			c.Officer = ""
			b.recruitCallouts(c) // join_law.go
		}
		if b.chance("finds-out/"+target+"/"+who, uint64(event.Tick), 100, int64(b.numberOf(target, findsOut))) {
			b.trustLess(target, who, 3)
			b.coolTo(target, who)
		}
		return
	case "trade_worked":
		b.setTrade(func(t *Trade) { t.Ready += n })
		return
	case "trade_joined":
		b.setTrade(func(t *Trade) {
			if slices.Contains(t.Makers, target) {
				t.Makers = append(t.Makers, who)
			} else {
				t.Dealers = append(t.Dealers, who)
			}
		})
		know(who, target)
		know(target, who)
		return
	case "quiet_asked":
		if event.Payload.Body == quietRefused {
			b.trustLess(target, who, 1)
			b.coolTo(target, who)
		}
		return
	case "packets_fetched":
		n = min(n, b.Trade.Ready)
		e.Packets += n
		b.setTrade(func(t *Trade) { t.Ready -= n })
	case "packets_handed_over":
		n = min(n, e.Packets)
		owed := min(max(0, them.Money), int64(n)*b.priceOfPacket()*int64(100-b.numberOf(b.Trade.Dealers[0], dealerShare))/100)
		e.Packets, them.Packets, them.Money = e.Packets-n, them.Packets+n, them.Money-owed
		e.Money += owed / 3 // Theirs for carrying it; as much for the gang, and the rest for the maker.
		if g := b.gangOf(who); g >= 0 {
			b.Gangs = slices.Clone(b.Gangs)
			b.Gangs[g].Pot += owed / 3
		} else {
			e.Money += owed / 3
		}
		defer func() {
			m := b.Entities[b.Trade.Makers[0]]
			m.Money += owed - 2*(owed/3)
			b.Entities[b.Trade.Makers[0]] = m
		}()
	case "quiet_sold":
		price := min(int64(event.Payload.Value), max(0, e.Money))
		e.Money, them.Money = e.Money-price, them.Money+price
		e.Packets, them.Packets = e.Packets+1, max(0, them.Packets-1)
	default:
		return
	}
	e.WrongAt = event.Tick // Weighs on their night (sleep_quality.go).
	b.Entities[who], b.Entities[target] = e, them
	know(who, target)
	know(target, who)
	at := event.Payload.Destination
	for _, id := range b.sortedActors() { // Whoever's close enough to see what it was.
		o := b.Entities[id]
		if id == who || id == target || o.Kind != Actor || b.isChild(id) || b.sameGang(id, who) || b.makes(id) || b.deals(id) || !o.aware() || o.Placement.Cell.FloorID != at.FloorID || chebyshev(o.Placement.Cell, at) > pickSight ||
			!b.opaqueCells(at.FloorID).canSee(o.Placement.Cell.X, o.Placement.Cell.Y, at.X, at.Y) {
			continue
		}
		if !b.isOfficer(id) && !b.check("sees-deal/"+id, uint64(event.Tick), seesDealFrom, modifier(o.Perception)) {
			continue
		}
		know(id, who, target)
		if id == b.playerID() || !b.isOfficer(id) && !b.check("tells-deal/"+id+"/"+who, uint64(event.Tick), b.numberOf(id, tellsAnyway), modifier(o.Careful), modifier(o.Outgoing)) {
			continue
		}
		b.trustLess(id, who, 2)
		b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: who, Victim: id, At: at, Tick: event.Tick, Harm: 1})
		b.fetchLaw(at, id, event.Tick)
		break
	}
}

// tradeTurn is a townsperson's part in it: the maker's work, the carrying,
// and going to buy.
func (b *Town) tradeTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.trades() || b.isChild(id) || !e.aware() || e.HeldUntil != 0 || b.grieving(id) {
		return spatialEffect{}, false
	}
	if effect, ok := b.ambushTurn(id, e, act); ok {
		return effect, true
	}
	if b.underAttack(id) {
		return spatialEffect{}, false
	}
	day, minute := townDay(b.now), b.ClockMinute(b.now)
	done := func(p Proposal) (spatialEffect, bool) {
		effect := act(p)
		return effect, effect.kind != ""
	}
	if b.makes(id) {
		if h := b.homeOf(id); h != nil && h.onFloor(e.Placement.Cell.FloorID) && e.MadeDay != day && minute >= b.minutesOf(id, makerFrom) &&
			b.chance("makes/"+id, uint64(day), uint64(b.numberOf(id, makerBusy)), 1) {
			return done(Proposal{Action: ActionGetOn})
		}
		return spatialEffect{}, false
	}
	if b.deals(id) || minute < b.minutesOf(id, quietAnswers) || minute >= tripFrom || !b.freeForTrip(id) {
		return spatialEffect{}, false
	}
	visit := func(who string, action ActionKind) (spatialEffect, bool) {
		if b.atTheirDoor(id, who) {
			return done(Proposal{Action: action, Args: ActionArgs{Target: who}})
		}
		return b.towardsThem(id, e, who, done)
	}
	if b.runsPackets(id) {
		if e.Packets > 0 {
			return visit(b.Trade.Dealers[0], ActionHandOver)
		}
		if b.Trade.Ready > 0 && b.runner(day) == id {
			return visit(b.Trade.Makers[0], ActionFetch)
		}
	}
	if dealer := b.Trade.Dealers[0]; b.wantsPacket(id, e, day) && b.Entities[dealer].Packets > 0 && e.Money >= b.priceOfPacket() && !b.distrusts(dealer, id) {
		return visit(dealer, ActionBuyQuiet)
	}
	return spatialEffect{}, false
}

// ambushTurn is one of a rival gang going for whoever's carrying: at them,
// and through their pockets once they're down.
func (b *Town) ambushTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if b.gangOf(id) < 0 || b.runsPackets(id) || woundWord(e.Hurt) != "" || !b.freeForTrip(id) || !b.outdoors(e.Placement.Cell) {
		return spatialEffect{}, false
	}
	at, day := e.Placement.Cell, townDay(b.now)
	for _, foe := range b.sortedActors() {
		them := b.Entities[foe]
		if them.Packets == 0 || !b.runsPackets(foe) || them.Placement.Cell.FloorID != at.FloorID || chebyshev(at, them.Placement.Cell) > pickSight ||
			!b.chance("ambush/"+id, uint64(day), 100, int64(b.badBlood(id, foe)*b.numberOf(id, ambush))) {
			continue
		}
		p := Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe}}
		if them.down() {
			if p.Action = ActionRob; !b.canRob(id, foe) {
				return spatialEffect{}, false
			}
		}
		if inReach(at, them.Placement.Cell) {
			effect := act(p)
			return effect, effect.kind != ""
		}
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, them.Placement.Cell) })
		if !ok || next == at {
			return spatialEffect{}, false
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		return effect, failure == nil
	}
	return spatialEffect{}, false
}

// officerBeside is one of the law within reach, or "".
func (b *Town) officerBeside(id string) string {
	for _, o := range b.sortedActors() {
		if e := b.Entities[o]; o != id && b.isOfficer(o) && e.aware() && inReach(b.Entities[id].Placement.Cell, e.Placement.Cell) {
			return o
		}
	}
	return ""
}

// runner is who of the gang carries it today, or "" when nobody's about.
func (b *Town) runner(day int64) string {
	for _, g := range b.Gangs {
		if g.Turf != b.Trade.Turf {
			continue
		}
		var could []string
		for _, m := range g.Members {
			if e := b.Entities[m]; m != b.playerID() && !e.Dead && e.HeldUntil == 0 {
				could = append(could, m)
			}
		}
		slices.Sort(could)
		if len(could) > 0 {
			return could[seededSample(b.Seed, "trade/runner", uint64(day))%uint64(len(could))]
		}
	}
	return ""
}

// wantsPacket is a habit that's pressing, or someone inclined to it trying it.
func (b *Town) wantsPacket(id string, e SpatialEntity, day int64) bool {
	if e.Packets > 0 || !b.drinkGrown(id) {
		return false
	}
	for key := range b.Rules.Activities {
		habit := "habit-" + key
		if _, ok := b.Rules.Needs[habit]; !ok || !b.wantsDose(id, key) {
			continue
		}
		if b.needStage(e, habit, b.now).After != 0 || e.ReliefAt[habit] == 0 && b.chance("tries/"+key+"/"+id, uint64(day), uint64(b.numberOf(id, triesFirst)), 1) {
			return true
		}
	}
	return false
}

// towardsThem is a step to where someone is: along the street, into a shop
// that's open, or to their own front step.
func (b *Town) towardsThem(id string, e SpatialEntity, who string, done func(Proposal) (spatialEffect, bool)) (spatialEffect, bool) {
	at, there := e.Placement.Cell, b.Entities[who].Placement.Cell
	if !b.Entities[who].aware() {
		return spatialEffect{}, false
	}
	if at.FloorID != there.FloorID {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return done(Proposal{Action: ActionGoOut})
		}
		if bz := b.businessAt(there); bz != nil {
			if bz.FloorID != there.FloorID || !b.openAt(bz, b.now) {
				return spatialEffect{}, false
			}
			return done(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}})
		}
		h := b.homeOf(who)
		if h == nil || !h.onFloor(there.FloorID) {
			return spatialEffect{}, false
		}
		there = h.Outside
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, there) })
	if !ok || next == at {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

func (b *Town) validTrade() error {
	for id, e := range b.Entities {
		if e.Packets < 0 || e.MadeDay < 0 || (e.Packets != 0 || e.MadeDay != 0 || len(e.KnowsInTrade) != 0) && (b.Trade == nil || e.Kind != Actor) {
			return fmt.Errorf("invalid packets on %q", id)
		}
	}
	t := b.Trade
	if t == nil {
		return nil
	}
	if !b.brawls() || len(t.Makers) == 0 || len(t.Dealers) == 0 || t.Ready < 0 || !slices.ContainsFunc(b.Gangs, func(g Gang) bool { return g.Turf == t.Turf }) {
		return fmt.Errorf("invalid quiet trade")
	}
	for _, id := range slices.Concat(t.Makers, t.Dealers) {
		if b.Entities[id].Kind != Actor || b.isChild(id) {
			return fmt.Errorf("invalid person in the quiet trade: %q", id)
		}
	}
	return nil
}

// knownInTrade is who a name or reference means, of those someone knows for
// certain are in it, or "".
func (b *Town) knownInTrade(id, named string) string {
	for _, who := range b.Entities[id].KnowsInTrade {
		if who == named || strings.EqualFold(b.Entities[who].Name, strings.TrimSpace(named)) {
			return who
		}
	}
	return ""
}

// offerTrade is what the menu has of it: only what someone would know to ask.
func (b *Town) offerTrade(id string, args ActionArgs, offer func(ActionKind, ActionArgs)) {
	if !b.trades() {
		return
	}
	if b.runsPackets(id) {
		offer(ActionFetch, args)
		offer(ActionHandOver, args)
	}
	if b.knowsTrade(id) && b.deals(args.Target) {
		offer(ActionBuyQuiet, args)
	}
}
