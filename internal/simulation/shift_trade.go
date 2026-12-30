// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Trading shifts (docs/plans/town-calendar.md, "Trading shifts"; owner, 28 December 2026:
// "you should be able to give people stuff for taking your shift, and get things for
// taking other people's"). Two people who are near each other agree that one works the
// other's shift, for money, a thing, a favour, a shift in return, or nothing. Whoever
// works it does the work, and gets its pay and its practice. What was agreed changes hands
// afterwards, when they next meet, or it's left at the door a couple of days on. Somebody
// who doesn't turn up is thought less of, by whoever they let down and by the place.
//
// It's the same for townsfolk among themselves and with the player. A shift can only be
// taken on a day that's free, so nobody has two at once.
const (
	ActionShiftTrade ActionKind = "shift_trade" // Stream is one of the words below; Target who with; Body the day, as it's said; Place what's offered for it.
	shiftTraded                 = "shift_traded"

	coverAsk  = "ask"  // Somebody else takes yours.
	coverTake = "take" // You take somebody else's.
	coverYes  = "yes"  // To a townsperson who's asked.
	coverNo   = "no"
	coverOff  = "off" // Called off after all.

	coverAsked   = "asked"   // A townsperson asks the player.
	coverWorked  = "worked"  // By whoever covered, once it's done.
	coverMissed  = "missed"  // By whoever didn't turn up.
	coverSettled = "settled" // By whoever owed something for it.
	coverShort   = "short"   // And by whoever hadn't got it any more.

	offerMoney  = "money"
	offerThing  = "thing"
	offerFavour = "favour" // One owed from now on,
	offerOwed   = "owed"   // and one that was owed, called in.
	offerShift  = "shift"  // A shift of theirs in return.
	offerReturn = "return" // That shift, already paid for with the first.

	mostWorth     = 6   // What the best offer adds to a check.
	coverAhead    = 7   // Days ahead a shift can be traded.
	coverAskFor   = 30  // Minutes a townsperson waits for the player's answer.
	coverLeftDoor = 2   // Days until what's owed is left at the door.
	mostCovered   = 5   // The most a place's opinion of somebody's covering counts for.
	coverRecordTo = 3   // And the most of it that helps them get taken on.
	fullWage      = 100 // Percent.
)

var (
	coverMinds  = seededNumber{"covering a shift", 10, 15}
	keepsShift  = seededNumber{"giving up a shift", 9, 14}
	coverSkips  = seededNumber{"not turning up to cover", 2, 7}  // In a hundred, for most people.
	coverWishes = seededNumber{"wanting a shift covered", 3, 10} // In a hundred, on a day somebody could ask.
	coverNewPay = seededNumber{"a beginner's pay", 60, 85}       // Percent of the wage.
	coverOffers = seededNumber{"offered for a shift", 15, 50}    // Percent of its wage.
	shiftIDs    = []string{"job-days", "fail-jobs-three", "fail-job-here", "cover-ask-yes", "cover-ask-even", "cover-ask-more", "cover-ask-no", "cover-take-yes", "cover-take-no", "cover-said-yes", "cover-said-no", "cover-off", "cover-asked",
		"cover-for-money", "cover-for-thing", "cover-for-favour", "cover-for-owed", "cover-for-shift", "cover-for-nothing",
		"cover-worked", "cover-missed", "cover-missed-you", "cover-settled-money", "cover-settled-thing", "cover-paid-money", "cover-paid-thing", "cover-short", "cover-yours", "cover-theirs", "cover-owes-you", "cover-you-owe",
		"fail-cover-args", "fail-cover-stranger", "fail-cover-child", "fail-cover-asleep", "fail-cover-not-yours", "fail-cover-not-theirs", "fail-cover-you-busy", "fail-cover-they-busy", "fail-cover-they-off", "fail-cover-they-barred", "fail-cover-they-fixed", "cover-could", "fail-cover-trained", "fail-cover-they-trained",
		"fail-cover-offer", "fail-cover-offer-shift", "fail-cover-nothing", "fail-cover-nothing-agreed", "fail-cover-unasked", "fail-cover-late"}
)

// CoverOffer is what's given for having a shift covered.
type CoverOffer struct {
	Kind  string `json:",omitempty"`
	Money int64  `json:",omitempty"`
	Thing string `json:",omitempty"`
	Day   int64  `json:",omitempty"` // The day of the shift that's worked in return.
}

// ShiftCover is a shift of For's that By has agreed to work.
type ShiftCover struct {
	Day          int64
	For, By      string
	Job          Contract
	Start, End   int64
	Offer        CoverOffer
	Done, Missed bool `json:",omitempty"`
}

// CoverAsk is a townsperson asking the player to take a shift.
type CoverAsk struct {
	Who   string
	Day   int64
	Offer CoverOffer
	Until int64
}

// ShiftTrades is what's agreed about shifts in town.
type ShiftTrades struct {
	Covers []ShiftCover `json:",omitempty"`
	Ask    CoverAsk     `json:",omitzero"`
}

// covering is the shift of somebody else's that a person's working on a day, or nil.
func (b *Town) covering(id string, day int64) *ShiftCover {
	for i := range b.Shifts.Covers {
		if c := &b.Shifts.Covers[i]; c.By == id && c.Day == day {
			return c
		}
	}
	return nil
}

// coveredOn is the agreement by which somebody else works a person's shift on a day, or nil.
func (b *Town) coveredOn(id string, day int64) *ShiftCover {
	for i := range b.Shifts.Covers {
		if c := &b.Shifts.Covers[i]; c.For == id && c.Day == day {
			return c
		}
	}
	return nil
}

// coverSkipped is whether a townsperson won't turn up for a shift they've agreed to.
func (b *Town) coverSkipped(c *ShiftCover) bool {
	return c.By != b.playerID() && b.chance("cover/skips/"+c.By, uint64(c.Day), 100, int64(max(1, b.numberOf(c.By, coverSkips)-2*modifier(b.Entities[c.By].Careful))))
}

// shiftOn is somebody's own shift on a day: what the work is, and when.
func (b *Town) shiftOn(id string, day int64) (j Contract, start, end int64, ok bool) {
	saved := b.now
	b.now = tickAt(day, 12*60)
	defer func() { b.now = saved }()
	if day < 1 || b.covering(id, day) != nil || b.coveredOn(id, day) != nil || b.offWork(id, day) {
		return Contract{}, 0, 0, false
	}
	floor, _, start, end, ok := b.workShiftOf(id)
	if !ok || end <= start {
		return Contract{}, 0, 0, false
	}
	j, ok = b.postAt(id, floor)
	return j, start, end, ok
}

// ownPost is the job somebody has now, as one that could be handed on.
func (b *Town) ownPost(id string) (Contract, bool) {
	floor, _, _, _, ok := b.workShiftOf(id)
	if !ok {
		return Contract{}, false
	}
	return b.postAt(id, floor)
}

func (b *Town) postAt(id, floor string) (Contract, bool) {
	if own := b.contractOn(id, townDay(b.now)); own != nil {
		return *own, true
	}
	role := b.role(id)
	if h := b.handOf(id); h != nil {
		role = h.Role
	}
	z := b.businessOn(floor)
	if z != nil && role == "" {
		role = cmp.Or(roleOf(z, id), b.kindOf(z).Job)
	}
	j := Contract{Floor: floor, Role: role}
	for _, p := range b.Postings {
		if p.Floor == floor && p.Role == role {
			return p, true
		}
	}
	if z != nil {
		if t, has := b.roleTask(z, id); has {
			j.Duty = t.Duty
		}
	}
	return j, j.Duty.Action != "" || b.trainedPlace(z)
}

// trainedPlace is where only somebody already trained can stand in: the police and the hospital.
func (b *Town) trainedPlace(z *Business) bool {
	return z != nil && (z == b.station() || z.Service != nil && z.Kind == "hospital")
}

// trainedFor is whether somebody may do a job for a day.
func (b *Town) trainedFor(id string, j Contract) bool {
	z := b.businessOn(j.Floor)
	return !b.trainedPlace(z) || worksAt(z, id) && cmp.Or(roleOf(z, id), b.kindOf(z).Job) == j.Role
}

// freeToCover is whether somebody could work on a day: it's a free one of theirs, or they
// haven't a job, or somebody else has their own shift.
func (b *Town) freeToCover(id string, day int64) bool {
	e := b.Entities[id]
	if id != b.playerID() && !b.isTownsfolk(id) || e.Dead || e.HeldUntil != 0 || b.isChild(id) || b.isStaffMember(id) || b.covering(id, day) != nil || b.wantsOff(id, day) {
		return false // The workplace's own staff and its regulars keep their own hours.
	}
	saved := b.now
	b.now = tickAt(day, 12*60)
	defer func() { b.now = saved }()
	return !b.worksShifts(id) || b.offWork(id, day)
}

// couldCover is whether one person could work another's shift on a day, and it hasn't begun.
func (b *Town) couldCover(by, who string, day int64) bool {
	j, start, _, ok := b.shiftOn(who, day)
	today := townDay(b.now)
	return ok && by != who && day >= today && day <= today+coverAhead && (day > today || b.ClockMinute(b.now) < start) &&
		b.trainedFor(by, j) && !b.barred(by, b.businessOn(j.Floor), b.now) && b.freeToCover(by, day)
}

// coverWage is what a day of a job would pay.
func (b *Town) coverWage(j Contract) int64 {
	return max(1, b.councilWage(b.coinsBetween("money/wage/"+j.Floor+"/"+j.Role, 0, wageLeast, wageMost)))
}

// coverPay is a day's wage for whoever's standing in: less, if they've never done the work.
func (b *Town) coverPay(id string, j Contract, wage int64) int64 {
	if b.covering(id, townDay(b.now)) == nil || j.Duty.Kind == "" || b.Entities[id].Record.Skills[j.Duty.Kind].Skill > 0 {
		return wage
	}
	return max(1, wage*int64(b.numberOf(j.Floor, coverNewPay))/fullWage)
}

// worthOf is what an offer adds to a check, to somebody who'd be given it.
func (b *Town) worthOf(o CoverOffer, wage int64) int {
	switch o.Kind {
	case offerMoney:
		return int(min(mostWorth, mostWorth*o.Money/max(1, wage)))
	case offerFavour, offerThing:
		return 2
	case offerShift:
		return 3
	case offerOwed:
		return 4
	}
	return 0
}

// shiftNear is whether two people are near enough to talk about work: beside each other,
// or in the same shop or home.
func (b *Town) shiftNear(x, y CellPosition) bool {
	return x.FloorID == y.FloorID && b.businessOn(x.FloorID) != nil || b.playNear(x, y)
}

// cantCover is why somebody can't work a shift on a day, and the days they could.
func (b *Town) cantCover(by, who string, day int64) string {
	line, fallback := "fail-cover-they-busy", "“I can't {day},” says {name}. “I'm working then.”"
	switch j, _, _, _ := b.shiftOn(who, day); {
	case b.isStaffMember(by) || by != b.playerID() && !b.isTownsfolk(by):
		line, fallback = "fail-cover-they-fixed", "“Sorry, I never take extra shifts,” says {name}."
	case b.wantsOff(by, day):
		line, fallback = "fail-cover-they-off", "“I can't {day},” says {name}. “That's my time off.”"
	case b.barred(by, b.businessOn(j.Floor), b.now):
		line, fallback = "fail-cover-they-barred", "“I can't {day},” says {name}. “They won't have me in there.”"
	}
	words := map[string]string{"name": b.theName(by), "day": b.dayWords(day)}
	said := b.fillPhrase(line, fallback, words)
	var days []string
	for d := townDay(b.now); d < townDay(b.now)+coverAhead; d++ {
		if b.couldCover(by, who, d) {
			days = append(days, b.dayWords(d))
		}
	}
	if len(days) > 0 {
		words["days"] = strings.Join(days, " or ")
		said += " " + b.fillPhrase("cover-could", "They could do {days}.", words)
	}
	return said
}

// takesShift is whether somebody agrees to work another's shift: a check on how they feel
// about them, how tired they are, whether they need the money, and what's offered. The
// roll belongs to the shift, so asking again only helps with a better offer.
func (b *Town) takesShift(id, who string, day int64, worth int) bool {
	e := b.Entities[id]
	if b.distrusts(id, who) {
		return false
	}
	need, tired := 0, 0
	if b.hasMoney() && e.Money < b.moneyKeptBack(id) {
		need = 2 // The wage would help.
	}
	if b.tooTired(e) {
		tired = -2
	}
	return b.check("cover/takes/"+id+"/"+who, uint64(day), b.numberOf(id, coverMinds), min(4, e.Affection[who]/2), min(1, e.Trust[who]), modifier(e.Warm), need, tired, worth)
}

// givesShift is whether somebody lets another work a shift of theirs.
func (b *Town) givesShift(id, who string, day int64, j Contract, costs int) bool {
	e := b.Entities[id]
	if b.distrusts(id, who) {
		return false
	}
	wants, tired, able := 0, 0, 0
	if b.wantsOff(id, day) {
		wants = 4
	}
	if b.tooTired(e) {
		tired = 2
	}
	if b.Entities[who].Record.Skills[j.Duty.Kind].Skill > 0 {
		able = 2
	}
	if e.Money < b.moneyKeptBack(id) {
		wants -= 2
	}
	return b.check("cover/gives/"+id+"/"+who, uint64(day), b.numberOf(id, keepsShift), min(4, e.Affection[who]/2), min(1, e.Trust[who]), modifier(e.Curious), wants, tired, able, b.Entities[who].Covered[j.Floor], -costs)
}

// coverOffer is what a townsperson offers for a shift of theirs, by the seed and what they've got.
func (b *Town) coverOffer(id, by string, day int64, j Contract) CoverOffer {
	key := "cover/offer/" + id + "/" + by
	e := b.Entities[id]
	if e.Bonds[by].Owed > 0 {
		return CoverOffer{Kind: offerOwed} // By owes them one.
	}
	switch b.rangeFor(fmt.Sprintf("%s/%d", key, day), 0, 3) {
	case 0:
		return CoverOffer{Kind: offerFavour}
	case 1:
		for d := townDay(b.now) + 1; d <= townDay(b.now)+coverAhead; d++ {
			if d != day && b.couldCover(id, by, d) {
				return CoverOffer{Kind: offerShift, Day: d}
			}
		}
	}
	if m := b.coverWage(j) * int64(b.numberOf(id, coverOffers)) / fullWage; m > 0 && b.hasMoney() && e.Money-m >= b.moneyKeptBack(id) {
		return CoverOffer{Kind: offerMoney, Money: m}
	}
	return CoverOffer{Kind: offerFavour}
}

// readOffer reads what's said to be given for a shift: giver is whoever's having it
// covered, by whoever's working it. The second result is a failure's line.
func (b *Town) readOffer(said, giver, by string, day int64) (CoverOffer, *actionFailure) {
	said = strings.ToLower(strings.TrimSpace(said))
	bad := b.actionFail("action_unavailable", "fail-cover-offer", "Offer some money, a thing you're carrying, a favour, or a shift in return.")
	for _, article := range []string{"a ", "the ", "my ", "your ", "their "} {
		said = strings.TrimPrefix(said, article)
	}
	switch said {
	case "":
		return CoverOffer{}, nil
	case "favour", "favor":
		return CoverOffer{Kind: offerFavour}, nil
	case "favour owed", "favor owed", "favour you owe me", "what you owe me", "favour i owe you", "what i owe you":
		if b.Entities[giver].Bonds[by].Owed < 1 {
			return CoverOffer{}, b.actionFail("action_unavailable", "fail-cover-nothing", "There's no favour owed.")
		}
		return CoverOffer{Kind: offerOwed}, nil
	}
	if strings.HasPrefix(said, "shift ") || strings.HasSuffix(said, " shift") {
		back := b.dayNamed(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(said, "shift "), " shift")))
		if back == 0 || back == day && !b.couldSwapSameDay(giver, by, day) || back != day && !b.couldCover(giver, by, back) {
			return CoverOffer{}, b.actionFail("action_unavailable", "fail-cover-offer-shift", "That shift can't be worked in return.")
		}
		return CoverOffer{Kind: offerShift, Day: back}, nil
	}
	if sum, ok := b.typedSum(strings.Fields(said)[0]); ok {
		if !b.hasMoney() || sum < 1 || sum > b.Entities[giver].Money {
			return CoverOffer{}, bad
		}
		return CoverOffer{Kind: offerMoney, Money: sum}, nil
	}
	for _, ref := range b.sortedRefs(func(e SpatialEntity) bool { return e.Placement.HolderID == giver && !e.Gone }) {
		if ref == said || strings.EqualFold(b.Entities[ref].Name, said) {
			return CoverOffer{Kind: offerThing, Thing: ref}, nil
		}
	}
	return CoverOffer{}, bad
}

// couldSwapSameDay is whether two people could each work the other's shift on one day: an
// early for a late, say.
func (b *Town) couldSwapSameDay(one, two string, day int64) bool {
	x, startX, _, okX := b.shiftOn(one, day)
	y, startY, _, okY := b.shiftOn(two, day)
	today := townDay(b.now)
	soon := day == today && b.ClockMinute(b.now) >= min(startX, startY)
	return okX && okY && (x.Floor != y.Floor || startX != startY) && day >= today && day <= today+coverAhead && !soon && !b.isStaffMember(one) && !b.isStaffMember(two) &&
		b.trainedFor(one, y) && b.trainedFor(two, x) && !b.barred(one, b.businessOn(y.Floor), b.now) && !b.barred(two, b.businessOn(x.Floor), b.now)
}

// offerWords are what's offered, as it's said by whoever's giving it, or being given it.
func (b *Town) offerWords(o CoverOffer) string {
	words := map[string]string{"amount": b.amount(o.Money)}
	switch o.Kind {
	case offerMoney:
		return b.fillPhrase("cover-for-money", "for {amount}", words)
	case offerThing:
		words["thing"] = b.Entities[o.Thing].Name
		return b.fillPhrase("cover-for-thing", "for the {thing}", words)
	case offerFavour:
		return b.phrase("cover-for-favour", "for a favour")
	case offerOwed:
		return b.phrase("cover-for-owed", "for the favour that's owed")
	case offerShift:
		words["day"] = b.dayWords(o.Day)
		return b.fillPhrase("cover-for-shift", "for a shift in return, {day}", words)
	}
	return b.phrase("cover-for-nothing", "as a kindness")
}

func (b *Town) coverWords(who string, day, start, end int64, j Contract) map[string]string {
	clock := func(m int64) string { return fmt.Sprintf("%02d:%02d", m/60%24, m%60) }
	title := j.Role
	if j.Floor != "" {
		title = b.jobTitle(j)
	}
	return map[string]string{"name": b.theName(who), "Name": capitalize(b.theName(who)), "day": b.dayWords(day), "start": clock(start), "end": clock(end), "role": title}
}

func coverPayload(verdict, who string, day int64, o CoverOffer) EventPayload {
	return EventPayload{Verdict: verdict, Target: who, Value: uint64(day), Body: o.Kind, Delta: o.Money, ItemID: o.Thing, Stream: fmt.Sprint(o.Day)}
}

func coverFrom(p EventPayload) (day int64, o CoverOffer) {
	fmt.Sscan(p.Stream, &o.Day)
	o.Kind, o.Money, o.Thing = p.Body, p.Delta, p.ItemID
	return int64(p.Value), o
}

// planShiftTrade is the asking, face to face, and the answer.
func (b *Town) planShiftTrade(view Observation, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	id, who := view.ObserverID, args.Target
	words := map[string]string{"name": b.theName(who), "Name": capitalize(b.theName(who))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	done := func(payload EventPayload, line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{kind: shiftTraded, entityID: id, entity: actor, payload: payload, message: b.fillPhrase(line, fallback, words)}, nil
	}
	if args.Stream == coverOff {
		day := b.dayNamed(args.Body)
		c := b.coveredOn(id, day)
		if c == nil {
			c = b.covering(id, day)
		}
		if c == nil || c.Offer.Kind == offerReturn || c.Offer.Kind == offerShift && b.covering(c.For, c.Offer.Day) == nil {
			return no("fail-cover-nothing-agreed", "You haven't agreed anything for then.")
		}
		if day == townDay(b.now) && b.ClockMinute(b.now) >= c.Start {
			return no("fail-cover-late", "It's too late for that: the shift's begun.")
		}
		other := c.By
		if other == id {
			other = c.For
		}
		words = b.coverWords(other, day, c.Start, c.End, c.Job)
		return done(coverPayload(coverOff, other, day, c.Offer), "cover-off", "You send word to {name} that it's off, {day}. They'll have to manage.")
	}
	ask := b.Shifts.Ask
	if args.Stream == coverYes || args.Stream == coverNo {
		if id != b.playerID() || ask.Who == "" || b.now >= ask.Until {
			return no("fail-cover-unasked", "Nobody's asking you to take a shift.")
		}
		who = ask.Who
		j, start, end, ok := b.shiftOn(who, ask.Day)
		words = b.coverWords(who, ask.Day, start, end, j)
		if args.Stream == coverNo {
			return done(coverPayload(coverNo, who, ask.Day, ask.Offer), "cover-said-no", "“Sorry, I can't,” you tell {name}.")
		}
		if !ok || !b.couldCover(id, who, ask.Day) {
			return no("fail-cover-you-busy", "You can't work then: you're working already, or it's your time off.")
		}
		return done(coverPayload(coverTake, who, ask.Day, ask.Offer), "cover-said-yes", "“I'll do it,” you say. It's {day}, from {start} to {end}, as {role}.")
	}
	them := b.Entities[who]
	day := b.dayNamed(args.Body)
	switch {
	case them.Kind != Actor || who == id || day == 0 || args.Stream != coverAsk && args.Stream != coverTake:
		return no("fail-cover-args", "Say who, and which day: ask them to take my shift Thursday for 5, or take their shift Thursday.")
	case b.isChild(who) || b.isChild(id):
		return no("fail-cover-child", "{Name} is too young for that.")
	case !b.knowsForTalk(id, who):
		return no("fail-cover-stranger", "You don't know {name} yet.")
	case !b.shiftNear(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, who)
	case !them.aware():
		return no("fail-cover-asleep", "{Name} is asleep.")
	}
	giver, by := id, who
	if args.Stream == coverTake {
		giver, by = who, id
	}
	j, start, end, works := b.shiftOn(giver, day)
	words = b.coverWords(who, day, start, end, j)
	offer, bad := b.readOffer(args.Place, giver, by, day)
	sameDay := bad == nil && offer.Kind == offerShift && offer.Day == day
	switch {
	case !works && giver == id:
		return no("fail-cover-not-yours", "You've no shift {day} for anybody to take.")
	case !works:
		return no("fail-cover-not-theirs", "{Name} has no shift {day} that you could take.")
	case day == townDay(b.now) && b.ClockMinute(b.now) >= start:
		return no("fail-cover-late", "It's too late for that: the shift's begun.")
	case !b.trainedFor(by, j) && by == id:
		return no("fail-cover-trained", "That work needs training you haven't got.")
	case !b.trainedFor(by, j):
		return no("fail-cover-they-trained", "Your work needs training {name} hasn't got.")
	case bad != nil:
		return spatialEffect{}, bad
	case !sameDay && !b.couldCover(by, giver, day) && by == id:
		return no("fail-cover-you-busy", "You can't work then: you're working already, or it's your time off.")
	case !sameDay && !b.couldCover(by, giver, day):
		return spatialEffect{}, &actionFailure{"action_unavailable", b.cantCover(who, id, day)}
	}
	wage := b.coverWage(j)
	if args.Stream == coverAsk {
		words["offer"] = b.offerWords(offer)
		if b.takesShift(who, id, day, b.worthOf(offer, wage)) {
			if offer.Kind == offerOwed {
				return done(coverPayload(coverAsk, who, day, offer), "cover-ask-even", "“All right,” says {name}. “I owed you one. That's us even.” They'll do it {day}, from {start} to {end}.")
			}
			return done(coverPayload(coverAsk, who, day, offer), "cover-ask-yes", "“All right, I'll do it,” says {name}, {offer}. That's {day}, from {start} to {end}.")
		}
		for worth := b.worthOf(offer, wage) + 1; worth <= mostWorth && b.hasMoney(); worth++ {
			if b.takesShift(who, id, day, worth) {
				words["amount"] = b.amount((wage*int64(worth) + mostWorth - 1) / mostWorth)
				return done(coverPayload(coverAsk+"/more", who, day, offer), "cover-ask-more", "“I'd want {amount} for it,” says {name}.")
			}
		}
		return done(coverPayload(coverAsk+"/no", who, day, offer), "cover-ask-no", "“Not {day}, sorry,” says {name}.")
	}
	if args.Place == "" {
		offer = b.coverOffer(who, id, day, j)
	}
	words["offer"] = b.offerWords(offer)
	costs := 0
	if args.Place != "" {
		costs = b.worthOf(offer, wage)
	}
	if !b.givesShift(who, id, day, j, costs) {
		return done(coverPayload(coverTake+"/no", who, day, offer), "cover-take-no", "“Thanks, but I'll do it myself,” says {name}.")
	}
	return done(coverPayload(coverTake, who, day, offer), "cover-take-yes", "“Would you? Thank you,” says {name}. It's {day}, from {start} to {end}, as {role}, {offer}.")
}

// shiftsAgreed is what came of it (notebook.go).
func (b *Town) shiftsAgreed(event Event) {
	if event.Kind != shiftTraded {
		return
	}
	id, who := event.ActorID, event.Payload.Target
	day, offer := coverFrom(event.Payload)
	saved := b.now
	b.now = event.Tick
	defer func() { b.now = saved }()
	switch event.Payload.Verdict {
	case coverAsk:
		b.agreeCover(id, who, day, offer)
	case coverTake:
		b.agreeCover(who, id, day, offer)
		if b.Shifts.Ask.Who == who {
			b.Shifts.Ask = CoverAsk{}
		}
	case coverNo:
		b.Shifts.Ask = CoverAsk{}
	case coverAsked:
		b.Shifts.Ask = CoverAsk{Who: id, Day: day, Offer: offer, Until: event.Tick + coverAskFor}
	case coverOff:
		b.Shifts.Covers = slices.DeleteFunc(slices.Clone(b.Shifts.Covers), func(c ShiftCover) bool {
			pair := c.For == id && c.By == who || c.For == who && c.By == id
			return pair && !c.Done && (c.Day == day || offer.Kind == offerShift && c.Day == offer.Day)
		})
		if offer.Kind == offerOwed {
			b.owesFavour(id, who, 1)
		}
		e := b.Entities[who]
		b.irritate(&e, who, 1) // Let down, but told in time.
		b.Entities[who] = e
	}
}

// owesFavour changes how many favours by owes id.
func (b *Town) owesFavour(id, by string, n int) {
	b.changeBond(id, by, func(r *Bond) { r.Owed = max(0, r.Owed+n) })
}

// agreeCover writes an agreement down, and the shift in return if there's one.
func (b *Town) agreeCover(who, by string, day int64, offer CoverOffer) {
	first, startA, endA, ok := b.shiftOn(who, day)
	if !ok {
		return
	}
	covers := []ShiftCover{{Day: day, For: who, By: by, Job: first, Start: startA, End: endA, Offer: offer}}
	if offer.Kind == offerShift {
		second, startB, endB, works := b.shiftOn(by, offer.Day)
		if !works {
			return
		}
		covers = append(covers, ShiftCover{Day: offer.Day, For: by, By: who, Job: second, Start: startB, End: endB, Offer: CoverOffer{Kind: offerReturn}})
	}
	if offer.Kind == offerOwed {
		b.owesFavour(who, by, -1)
	}
	b.Shifts.Covers = append(slices.Clone(b.Shifts.Covers), covers...)
}

// shiftRounds is each minute's (changes.go): what became of the shifts that end now, and
// what's still owed for them.
func (b *Town) shiftRounds(tick int64) {
	if a := b.Shifts.Ask; a.Who != "" && tick >= a.Until {
		b.Shifts.Ask = CoverAsk{}
	}
	if len(b.Shifts.Covers) == 0 {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	day, minute := townDay(tick), b.ClockMinute(tick)
	var kept []ShiftCover
	let := map[string]int64{} // Whoever was let down doesn't work the shift in return.
	for _, c := range slices.Clone(b.Shifts.Covers) {
		over := day > c.Day || day == c.Day && minute >= c.End
		switch z := b.businessOn(c.Job.Floor); {
		case b.Entities[c.For].Dead || b.Entities[c.By].Dead || !over && (z == nil || z.Shut || b.closedForAWhile(z)):
			continue // It comes to nothing, and nobody's to blame.
		case over && !c.Done && !c.Missed:
			c.Done = b.Entities[c.By].Attendance.Worked == c.Day
			c.Missed = !c.Done
			b.coverOver(c, tick)
			if c.Missed && c.Offer.Kind == offerShift {
				let[c.For] = c.Offer.Day
			}
		}
		if c.Done && c.owes() && b.settleCover(c, tick) {
			c.Offer = CoverOffer{}
		}
		if day <= c.Day || c.Done && c.owes() {
			kept = append(kept, c)
		}
	}
	b.Shifts.Covers = slices.DeleteFunc(kept, func(c ShiftCover) bool {
		return c.Offer.Kind == offerReturn && let[c.By] == c.Day && !c.Done && !(day == c.Day && minute >= c.Start)
	})
}

// owes is whether there's money or a thing still to hand over.
func (c ShiftCover) owes() bool { return c.Offer.Kind == offerMoney || c.Offer.Kind == offerThing }

// coverOver is what people think of it, once the shift's over.
func (b *Town) coverOver(c ShiftCover, tick int64) {
	step, verdict := 1, coverWorked
	if c.Missed {
		step, verdict = -2, coverMissed
	}
	e := b.Entities[c.By]
	covered := map[string]int{}
	for floor, n := range e.Covered {
		covered[floor] = n
	}
	if covered[c.Job.Floor] = min(mostCovered, max(-mostCovered, covered[c.Job.Floor]+step)); covered[c.Job.Floor] == 0 {
		delete(covered, c.Job.Floor)
	}
	if e.Covered = covered; len(covered) == 0 {
		e.Covered = nil
	}
	if c.Missed && e.worksOn(c.Job.Floor) {
		e.Attendance.Notices++ // And it's their own place.
	}
	b.Entities[c.By] = e
	if c.Missed {
		them := b.Entities[c.For]
		b.irritate(&them, c.For, 2)
		b.Entities[c.For] = them
		b.trustLess(c.For, c.By, 2)
		b.coolTo(c.For, c.By)
	} else {
		b.trustMore(c.For, c.By)
		b.warmTo(c.For, c.By)
		b.kindnessDone(c.For, c.By, kindHand, tick)
		if c.Offer.Kind == offerFavour {
			b.owesFavour(c.By, c.For, 1)
		}
	}
	b.note(c.By, shiftTraded, coverPayload(verdict, c.For, c.Day, c.Offer))
}

// settleCover hands over what was agreed when the two are near each other, or leaves it at
// the door a couple of days on. Without it to give, whoever worked thinks less of them.
func (b *Town) settleCover(c ShiftCover, tick int64) bool {
	giver, by := b.Entities[c.For], b.Entities[c.By]
	if !(b.shiftNear(giver.Placement.Cell, by.Placement.Cell) && giver.aware() && by.aware()) && townDay(tick) < c.Day+coverLeftDoor {
		return false
	}
	paid := false
	switch c.Offer.Kind {
	case offerMoney:
		if sum := min(giver.Money, c.Offer.Money); sum > 0 {
			paid = sum == c.Offer.Money
			giver.Money -= sum
			by.Money += sum
			b.Entities[c.For], b.Entities[c.By] = giver, by
			b.keepPokerPurse(c.For, -sum)
			b.keepPokerPurse(c.By, sum)
		}
	case offerThing:
		thing := b.Entities[c.Offer.Thing]
		if thing.Placement.HolderID == c.For && !thing.Gone && b.canCarryThing(c.By, c.Offer.Thing, thing, false) == nil {
			thing.Placement.HolderID, paid = c.By, true
			b.Entities[c.Offer.Thing] = thing
		}
	}
	verdict := coverSettled
	if !paid {
		verdict = coverShort
		e := b.Entities[c.By]
		b.irritate(&e, c.By, 1)
		b.Entities[c.By] = e
		b.trustLess(c.By, c.For, 1)
	}
	b.note(c.For, shiftTraded, coverPayload(verdict, c.By, c.Day, c.Offer))
	return true
}

// shiftTurn is a townsperson with a shift they'd sooner not work, asking somebody near who
// could: the player, or anybody they know. Once a day at most.
func (b *Town) shiftTurn(id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	today := townDay(tick)
	if e.CoverTried == today || id == b.playerID() || !b.worksShifts(id) || !e.aware() || b.isChild(id) || e.away(tick) {
		return spatialEffect{}, false
	}
	day := today + int64(b.rangeFor(fmt.Sprintf("cover/day/%s/%d", id, today), 1, coverAhead-1))
	odds := int64(b.numberOf(id, coverWishes) + 2*modifier(e.Curious))
	if b.wantsOff(id, day) && !b.coverFor(id, day) {
		odds = fullWage / 2 // The only way they'll get it.
	}
	if !b.chance("cover/wants/"+id, uint64(today), 100, max(1, odds)) {
		e.CoverTried = today
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	j, _, _, ok := b.shiftOn(id, day)
	if !ok {
		e.CoverTried = today
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	for _, by := range b.sortedActors() {
		them := b.Entities[by]
		if by == id || !them.aware() || !b.shiftNear(e.Placement.Cell, them.Placement.Cell) || !b.knowsForTalk(id, by) || b.distrusts(id, by) || !b.couldCover(by, id, day) {
			continue
		}
		offer := b.coverOffer(id, by, day, j)
		verdict := coverAsk
		switch {
		case by == b.playerID():
			if b.Shifts.Ask.Who != "" {
				continue
			}
			verdict = coverAsked
		case !b.takesShift(by, id, day, b.worthOf(offer, b.coverWage(j))):
			verdict = coverAsk + "/no"
		}
		e.CoverTried = today
		return spatialEffect{kind: shiftTraded, entityID: id, entity: e, payload: coverPayload(verdict, by, day, offer)}, true
	}
	return spatialEffect{}, false
}

// shiftTradeLine is what the player's told of a shift of theirs, or one they've been asked to
// take. The second result is whether it's theirs to answer.
func (b *Town) shiftTradeLine(viewer string, event Event) (line string, asks bool) {
	if event.Kind != shiftTraded {
		return "", false
	}
	id, who := event.ActorID, event.Payload.Target
	day, offer := coverFrom(event.Payload)
	other := id
	if id == viewer {
		other = who
	}
	if id != viewer && who != viewer {
		return "", false
	}
	saved := b.now
	b.now = event.Tick
	defer func() { b.now = saved }()
	words := b.coverWords(other, day, 0, 0, Contract{})
	words["amount"], words["thing"] = b.amount(offer.Money), b.Entities[offer.Thing].Name
	switch v := event.Payload.Verdict; {
	case v == coverAsked && who == viewer:
		j, start, end, ok := b.shiftOn(id, day)
		if !ok {
			return "", false
		}
		words = b.coverWords(id, day, start, end, j)
		words["offer"] = b.offerWords(offer)
		return b.fillPhrase("cover-asked", "“Would you take my shift {day}, {offer}?” asks {name}. It's {start} to {end}, as {role}.", words), true
	case v == coverWorked && who == viewer:
		return b.fillPhrase("cover-worked", "{Name} has done your shift for you.", words), false
	case v == coverMissed && who == viewer:
		return b.fillPhrase("cover-missed", "Word reaches you that {name} never turned up for your shift.", words), false
	case v == coverMissed:
		return b.fillPhrase("cover-missed-you", "You said you'd work {name}'s shift, and you didn't. They've heard, and so has the place.", words), false
	case v == coverSettled && who == viewer && offer.Kind == offerThing:
		return b.fillPhrase("cover-settled-thing", "You have the {thing} from {name}, for the shift you took.", words), false
	case v == coverSettled && who == viewer:
		return b.fillPhrase("cover-settled-money", "You have {amount} from {name}, for the shift you took.", words), false
	case v == coverSettled && offer.Kind == offerThing:
		return b.fillPhrase("cover-paid-thing", "{Name} has the {thing} you promised for the shift.", words), false
	case v == coverSettled:
		return b.fillPhrase("cover-paid-money", "{Name} has the {amount} you promised for the shift.", words), false
	case v == coverShort && who == viewer:
		return b.fillPhrase("cover-short", "{Name} hasn't got what they promised you for the shift.", words), false
	}
	return "", false
}

// ShiftsAgreed is what's been agreed about the observer's shifts, a line each, and the
// days they could call off.
func (b Town) ShiftsAgreed(scene Scene) (lines, days []string) {
	b.now = scene.tick
	id := scene.ObserverID
	for _, c := range b.Shifts.Covers {
		if c.Done || c.Missed || c.For != id && c.By != id {
			continue
		}
		other, line, fallback := c.By, "cover-yours", "{Name} is working your shift {day}, {start} to {end}."
		if c.By == id {
			other, line, fallback = c.For, "cover-theirs", "You're working {name}'s shift {day}, {start} to {end}, as {role}."
		}
		lines = append(lines, b.fillPhrase(line, fallback, b.coverWords(other, c.Day, c.Start, c.End, c.Job)))
		if c.Offer.Kind != offerReturn && (c.Day > townDay(b.now) || b.ClockMinute(b.now) < c.Start) {
			days = append(days, b.dayWords(c.Day))
		}
	}
	for _, who := range b.sortedActors() {
		words := map[string]string{"name": b.theName(who), "Name": capitalize(b.theName(who))}
		if b.Entities[id].Bonds[who].Owed > 0 {
			lines = append(lines, b.fillPhrase("cover-owes-you", "{Name} owes you a favour.", words))
		}
		if b.Entities[who].Bonds[id].Owed > 0 {
			lines = append(lines, b.fillPhrase("cover-you-owe", "You owe {name} a favour.", words))
		}
	}
	return lines, days
}

// AskedForShift is who's asking the player to take a shift, or "".
func (b *Town) AskedForShift() string {
	if b.Shifts.Ask.Who == "" {
		return ""
	}
	return b.theName(b.Shifts.Ask.Who)
}

// shiftOffers are the shifts somebody could trade with whoever's near.
func (b *Town) shiftOffers(id string, near []string, offer func(ActionKind, ActionArgs)) {
	if b.Shifts.Ask.Who != "" && id == b.playerID() {
		if b.couldCover(id, b.Shifts.Ask.Who, b.Shifts.Ask.Day) {
			offer(ActionShiftTrade, ActionArgs{Stream: coverYes})
		}
		offer(ActionShiftTrade, ActionArgs{Stream: coverNo})
	}
	if b.isChild(id) {
		return
	}
	today := townDay(b.now)
	for _, who := range near {
		e := b.Entities[who]
		if e.Kind != Actor || who == id || b.isChild(who) || !e.aware() || !b.knowsForTalk(id, who) || !b.shiftNear(b.Entities[id].Placement.Cell, e.Placement.Cell) {
			continue
		}
		for day := today; day < today+coverAhead; day++ {
			said := b.dayWords(day)
			if b.couldCover(who, id, day) {
				ask := func(place string) {
					offer(ActionShiftTrade, ActionArgs{Target: who, Stream: coverAsk, Body: said, Place: place})
				}
				ask("")
				ask("a favour")
				if b.Entities[id].Bonds[who].Owed > 0 {
					ask("what you owe me")
				}
				if half := b.coverWageOn(id, day) / 2; b.hasMoney() && half > 0 && b.Entities[id].Money >= half {
					ask(b.sumTyped(half))
				}
				for back := today + 1; back < today+coverAhead; back++ {
					if back != day && b.couldCover(id, who, back) {
						ask("your shift " + b.dayWords(back))
						break
					}
				}
			} else if b.couldSwapSameDay(id, who, day) {
				offer(ActionShiftTrade, ActionArgs{Target: who, Stream: coverAsk, Body: said, Place: "your shift " + said})
			}
			if b.couldCover(id, who, day) {
				offer(ActionShiftTrade, ActionArgs{Target: who, Stream: coverTake, Body: said})
			}
		}
	}
}

// coverWageOn is what somebody's shift on a day would pay.
func (b *Town) coverWageOn(id string, day int64) int64 {
	j, _, _, ok := b.shiftOn(id, day)
	if !ok {
		return 0
	}
	return b.coverWage(j)
}

// ShiftTradeWords reads what's said about trading shifts. Target is a name as it was said.
func ShiftTradeWords(said string) (args ActionArgs, ok bool) {
	said = strings.TrimSpace(strings.ReplaceAll(said, "’", "'"))
	lower := strings.ToLower(said)
	switch lower {
	case "take the shift", "yes to the shift":
		return ActionArgs{Stream: coverYes}, true
	case "turn down the shift", "no to the shift":
		return ActionArgs{Stream: coverNo}, true
	}
	if day, is := strings.CutPrefix(lower, "call off the shift"); is {
		return ActionArgs{Stream: coverOff, Body: strings.TrimSpace(day)}, true
	}
	rest := ""
	if strings.HasPrefix(lower, "ask ") {
		i := strings.Index(lower, " to take my shift")
		if i < len("ask ") {
			return ActionArgs{}, false
		}
		args.Stream, args.Target, rest = coverAsk, said[len("ask "):i], lower[i+len(" to take my shift"):]
	} else if strings.HasPrefix(lower, "take ") {
		i := strings.Index(lower, "'s shift")
		if i < len("take ") {
			return ActionArgs{}, false
		}
		args.Stream, args.Target, rest = coverTake, said[len("take "):i], lower[i+len("'s shift"):]
	} else {
		return ActionArgs{}, false
	}
	day, place, _ := strings.Cut(rest+" ", " for ")
	args.Body, args.Place = strings.TrimSpace(day), strings.TrimSpace(place)
	if args.Body == "" {
		args.Body = "tomorrow"
	}
	return args, args.Target != ""
}

func (b *Town) validShifts() error {
	for _, c := range b.Shifts.Covers {
		if b.Entities[c.For].Kind != Actor || b.Entities[c.By].Kind != Actor || c.For == c.By || c.Day < 1 || c.Job.Floor == "" || c.Start < 0 || c.End <= c.Start || c.Offer.Money < 0 || c.Done && c.Missed {
			return fmt.Errorf("invalid shift traded by %q", c.For)
		}
	}
	if a := b.Shifts.Ask; a.Who != "" && (b.Entities[a.Who].Kind != Actor || a.Day < 1 || a.Until <= 0) {
		return fmt.Errorf("invalid ask to cover by %q", a.Who)
	}
	return nil
}
