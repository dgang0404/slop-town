// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Made weapons and shields, with the brawler's pack (docs/plans/mods.md,
// "Crafted weapons"). They're things like any other: a shop sells what the
// town's era has, and anyone can carry, give, sell or lose one. Getting one
// out takes a turn. A weapon helps blows and does nothing for a spell. A bow,
// a crossbow or, in a town of the future, a blaster strikes from a distance,
// by fighting and not by magic. Never guns. A shield, or a sword, helps
// whoever's defending, against what comes from in front.
//
// One in the hand is noticed: whoever sees it may tell people, and in a town
// of the present or the future the law tells them once to put it away, and
// then takes it. Townsfolk buy them, get them out in a fight and put them
// away after, by the same rules.
const (
	ActionReady   ActionKind = "ready"
	ActionPutAway ActionKind = "put_away"
	SightArmed    ActionKind = "go_armed" // Its Target is the weapon.

	wareArms = "arms" // What such a ware is for (shop_needs.go).

	closeShot   = 2  // Off the roll for a shot at someone within a hand's reach.
	shotReach   = 12 // Squares: sixty feet.
	shieldGuard = 2  // To the defence of someone defending behind a shield,
	swordGuard  = 2  // or with a sword up, against a blow and not a shot.
	armsNoticed = 10 // Squares someone notices a weapon from.
	armsNeed    = 4  // How much one presses on someone who wants it, as a hobby's things do.
)

// arm is a made weapon or shield: what it adds to a blow's harm and to the
// roll, what it costs, and the eras that have it.
type arm struct {
	name        string // The ware.
	harm, roll  int
	far, shield bool
	guard       int // Against a blow, while defending.
	least, most int64
	eras        []string
}

var arms = []arm{
	{name: "cudgel", harm: 3, least: 6, most: 12, eras: []string{eraHistorical, eraPresent}},
	{name: "hunting knife", harm: 2, roll: 1, least: 10, most: 20, eras: []string{eraHistorical, eraPresent, eraFuture}},
	{name: "sword", harm: 4, guard: swordGuard, least: 60, most: 120, eras: []string{eraHistorical}},
	{name: "bow", harm: 3, far: true, least: 40, most: 80, eras: []string{eraHistorical, eraPresent}},
	{name: "crossbow", harm: 4, roll: -1, far: true, least: 60, most: 120, eras: []string{eraHistorical, eraPresent}},
	{name: blasterName, harm: 3, far: true, least: 90, most: 160, eras: []string{eraFuture}},
	{name: "wooden shield", shield: true, guard: shieldGuard, least: 20, most: 40, eras: []string{eraHistorical, eraPresent}},
	{name: "light shield", shield: true, guard: shieldGuard, least: 30, most: 60, eras: []string{eraFuture}},
}

// Seeded: each draws its own (seeded_number.go).
var (
	gangArmed = seededNumber{"gang armed", 20, 50}     // Out of a hundred in a gang who have something already.
	wantsArms = seededNumber{"wants arms", 20, 60}     // Out of a hundred, in a gang or lately robbed, who'd buy something.
	drawsOut  = seededNumber{"draws a weapon", 30, 80} // Out of a hundred: how readily the rashest get it out, each turn.
	toldAgain = seededNumber{"told to put away", 3, 6} // Minutes the law gives someone.
)

func armOf(name string) (arm, bool) {
	i := slices.IndexFunc(arms, func(a arm) bool { return a.name == name })
	if i < 0 {
		return arm{}, false
	}
	return arms[i], true
}

// stockArms has one of the street's shops sell what the era has: the smithy or
// the hardware shop if there is one, or else one that sells no food.
func (b *Town) stockArms() {
	if !b.brawls() {
		return
	}
	var shops, dry []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		wares := b.waresOf(bz)
		if b.notShop(bz) || len(wares) == 0 {
			continue
		}
		shops = append(shops, bz.Kind)
		if !slices.ContainsFunc(wares, func(w catalog.Ware) bool { return w.Food }) {
			dry = append(dry, bz.Kind)
		}
	}
	if len(shops) == 0 {
		return
	}
	if len(dry) > 0 {
		shops = dry
	}
	at := shops[seededSample(b.Seed, "arms/shop", 0)%uint64(len(shops))]
	for _, kind := range []string{"smithy", "hardware-shop"} {
		if slices.Contains(shops, kind) {
			at = kind
			break
		}
	}
	wares := slices.Clip(b.CatalogWares)
	for _, a := range arms {
		if slices.Contains(a.eras, cmp.Or(b.Era, eraPresent)) {
			wares = append(wares, catalog.Ware{Kind: at, Name: a.name, Least: a.least, Most: a.most, Use: wareArms})
		}
	}
	b.CatalogWares = wares
	b.stockLockpicks()
}

// Arrows and blasters do the same harm, and each is better against some of
// the kinds (owner, 27 December 2026): half as much again through the two it's
// strong against, half through the two it's weak against, and as it is
// through the fifth and through slop. The two are mirrored, so neither is
// better overall. Hand to hand is even against every kind.
var (
	arrowBeats   = []string{kindWater, kindElectric} // A blaster's weak against these,
	blasterBeats = []string{kindGas, kindIce}        // and an arrow against these.
)

const blasterName = "blaster"

// shotAgainst is whether a shot is strong (1), weak (-1) or neither against a kind.
func shotAgainst(thing, kind string) int {
	strong, weak := arrowBeats, blasterBeats
	if thing == blasterName {
		strong, weak = weak, strong
	}
	switch {
	case slices.Contains(strong, kind):
		return 1
	case slices.Contains(weak, kind):
		return -1
	}
	return 0
}

// shotThrough is the harm of a shot that reaches the health of someone of a kind.
func shotThrough(harm int, thing, kind string) int {
	switch shotAgainst(thing, kind) {
	case 1:
		return harm * 3 / 2
	case -1:
		return max(1, harm/2)
	}
	return harm
}

// likesArm is the weapon someone would go for, of what the era has.
func (b *Town) likesArm(id string) string {
	var fits []string
	for _, a := range arms {
		if !a.shield && slices.Contains(a.eras, cmp.Or(b.Era, eraPresent)) {
			fits = append(fits, a.name)
		}
	}
	return fits[seededSample(b.Seed, "arms/likes/"+id, 0)%uint64(len(fits))]
}

// armGangs gives some of those in the gangs what they'd have bought before
// the story starts.
func (b *Town) armGangs() {
	for _, g := range b.Gangs {
		for _, id := range g.Members {
			if id == b.playerID() || !b.chance("arms/start/"+id, 0, 100, int64(b.numberOf(id, gangArmed))) {
				continue
			}
			item := SpatialEntity{Name: b.likesArm(id), Kind: Item, Portable: true, Placement: Placement{HolderID: id}}
			if b.canCarryThing(id, fmt.Sprintf("%s/ware-%d", url.PathEscape(b.WorldID), b.WaresMade+1), item, false) != nil {
				continue
			}
			b.WaresMade++
			b.Entities[fmt.Sprintf("%s/ware-%d", url.PathEscape(b.WorldID), b.WaresMade)] = item
		}
	}
}

// carriesArm is a weapon someone has on them, or "".
func (b *Town) carriesArm(id string) (best string) {
	for item, e := range b.Entities {
		if e.Placement.HolderID != id || e.Gone {
			continue
		}
		if a, ok := armOf(e.wareName()); ok && !a.shield && (best == "" || item < best) {
			best = item
		}
	}
	return best
}

// wantsArm is whether a shop's weapon presses on someone: one of a gang, or
// someone robbed lately, with a mind to it and none of their own.
func (b *Town) wantsArm(id, name string) bool {
	if !b.brawls() || b.isChild(id) || b.isOfficer(id) || name != b.likesArm(id) || !b.chance("arms/wants/"+id, 0, 100, int64(b.numberOf(id, wantsArms))) {
		return false
	}
	if lost, _ := b.robbedLately(id); lost == "" && b.gangOf(id) < 0 {
		return false
	}
	return b.carriesArm(id) == ""
}

// checkHands clears what's no longer someone's to hold.
func (b *Town) checkHands(id string, e SpatialEntity, f *Fighter) {
	gone := func(item string) bool {
		it := b.Entities[item]
		return item != "" && (it.Placement.HolderID != id || it.Gone) || e.down() || e.HeldUntil != 0
	}
	if gone(f.Held) {
		f.Held, f.WarnedAt = "", 0
	}
	if gone(f.Board) {
		f.Board = ""
	}
}

// inHand is the weapon someone has out, if any.
func (b *Town) inHand(id string) (arm, bool) {
	if e := b.Entities[id]; e.Fighter != nil {
		if f := b.fighter(id, e); f.Held != "" {
			return armOf(b.Entities[f.Held].wareName())
		}
	}
	return arm{}, false
}

// covered is what a shield or a sword adds to someone's guard, from in front:
// a shield against anything, a sword against a blow and not a shot or a spell.
func (b *Town) covered(id string, fromAfar, flanked bool) int {
	if flanked || !b.guarding(id) || b.inBout(id) {
		return 0
	}
	most := 0
	if f := b.fighter(id, b.Entities[id]); f.Board != "" {
		most = shieldGuard
	}
	if a, ok := b.inHand(id); ok && !fromAfar {
		most = max(most, a.guard)
	}
	return most
}

// shoots is whether someone could strike another from where they stand.
func (b *Town) shoots(id, target string) bool {
	a, ok := b.inHand(id)
	at, there := b.Entities[id].Placement.Cell, b.Entities[target].Placement.Cell
	return ok && a.far && !b.inBout(id) && !b.Entities[target].down() && at.FloorID == there.FloorID && b.building(at) == b.building(there) &&
		chebyshev(at, there) <= shotReach && b.opaqueCells(at.FloorID).canSee(at.X, at.Y, there.X, there.Y)
}

// canReady is whether someone could get this out now.
func (b *Town) canReady(id, item string) bool {
	e, it := b.Entities[id], b.Entities[item]
	a, ok := armOf(it.wareName())
	if !b.brawls() || !ok || it.Placement.HolderID != id || it.Gone || !e.aware() || e.HeldUntil != 0 || b.inBout(id) {
		return false
	}
	f := b.fighter(id, e)
	if a.shield {
		return f.Board != item
	}
	return f.Held != item
}

func (b *Town) planReady(id string, actor SpatialEntity, item string) (spatialEffect, *actionFailure) {
	it := b.Entities[item]
	a, ok := armOf(it.wareName())
	if !b.brawls() || !ok || it.Placement.HolderID != id {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ready-what", "Ready a weapon or a shield you're carrying.")}
	}
	if b.inBout(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ready-bout", "It's fists only in a bout.")}
	}
	if !b.canReady(id, item) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ready-again", "You've got it in your hand already.")}
	}
	f := b.fighter(id, actor)
	line, away := b.packLine("brawl-ready", "You get {thing} out."), ""
	switch {
	case a.shield:
		line, f.Board = b.packLine("brawl-ready-shield", "You get {thing} on your arm."), item
		if held, ok := b.inHand(id); ok && held.far { // It takes both hands.
			away, f.Held = held.name, ""
		}
	default:
		f.Held, f.Thing = item, ""
		if a.far && f.Board != "" {
			away, f.Board = b.Entities[f.Board].wareName(), ""
		}
	}
	if away != "" {
		line += " " + fillVars(b.packLine("brawl-ready-away", "The {other} has to go away for it: it takes both hands."), map[string]string{"other": away})
	}
	actor.Fighter = &f
	return spatialEffect{kind: "arm_readied", payload: EventPayload{Target: item}, entityID: id, entity: actor,
		message: fillVars(line, map[string]string{"thing": "the " + it.Name})}, nil
}

func (b *Town) planPutAway(id string, actor SpatialEntity, item string) (spatialEffect, *actionFailure) {
	f := b.fighter(id, actor)
	if !b.brawls() || item == "" || f.Held != item && f.Board != item {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-away-what", "That isn't in your hand.")}
	}
	if f.Held == item {
		f.Held, f.WarnedAt = "", 0
	} else {
		f.Board = ""
	}
	actor.Fighter = &f
	return spatialEffect{kind: "arm_put_away", payload: EventPayload{Target: item}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-away", "You put the {thing} away."), map[string]string{"thing": b.Entities[item].Name})}, nil
}

// armsMove is a townsperson in a fight getting out what they carry.
func (b *Town) armsMove(id string) (Proposal, bool) {
	e := b.Entities[id]
	if !b.brawls() || b.isOfficer(id) {
		return Proposal{}, false
	}
	if _, out := b.inHand(id); out {
		return Proposal{}, false
	}
	item := b.carriesArm(id)
	if item == "" || !b.canReady(id, item) || !b.chance("arms/draws/"+id, uint64(b.now), 1000, int64(b.numberOf(id, drawsOut)*atLeastOne(e.Quick()))) {
		return Proposal{}, false
	}
	return Proposal{Action: ActionReady, Args: ActionArgs{Target: item}}, true
}

// lawful is whether a weapon in the hand is nobody's business in this town.
func (b *Town) lawful() bool { return b.Era == eraHistorical }

// noticeArms is those who see someone with a weapon out, once a day each, on
// whatever that person did just now: they remember it, and most think a
// little less of them.
func (b *Town) noticeArms(event Event) {
	if !b.brawls() || b.Entities[event.ActorID].Fighter == nil || b.underAttack(event.ActorID) {
		return
	}
	id := event.ActorID
	e := b.Entities[id]
	f := b.fighter(id, e)
	if f.Held == "" {
		return
	}
	if day := townDay(event.Tick); f.NoticedDay != day {
		f.NoticedDay, f.Noticed = day, nil
	}
	seen := slices.Clone(f.Noticed)
	for _, who := range b.onlookers(id) {
		if slices.Contains(seen, who) || b.sameGang(who, id) || b.isFamily(who, id) {
			continue
		}
		if notes := b.Notebooks[who]; len(notes) > 0 && notes[len(notes)-1].SourceSequence >= event.Sequence {
			continue // They've noted something else of this moment. The next will do.
		}
		seen = append(seen, who)
		b.appendSighting(who, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: id, Target: f.Held, Action: SightArmed})
		if !b.lawful() && who != b.playerID() {
			b.trustLess(who, id, 1)
		}
	}
	if len(seen) == len(f.Noticed) && e.Fighter.NoticedDay == f.NoticedDay {
		return
	}
	e = b.Entities[id]
	f.Noticed = seen
	e.Fighter = &f
	b.Entities[id] = e
}

// onlookers is everyone awake who can see someone from near by.
func (b *Town) onlookers(id string) (all []string) {
	at := b.Entities[id].Placement.Cell
	for _, who := range b.sortedActors() {
		e := b.Entities[who]
		if c := e.Placement.Cell; who != id && e.aware() && !e.Dead && c.FloorID == at.FloorID && chebyshev(c, at) <= armsNoticed && b.opaqueCells(at.FloorID).canSee(c.X, c.Y, at.X, at.Y) {
			all = append(all, who)
		}
	}
	return all
}

// watchArms is each minute's look at who has something in their hand: the
// townsfolk put it away once the fight's over, and the law has its say.
func (b *Town) watchArms(tick int64) {
	if !b.brawls() {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.Fighter == nil || e.Fighter.Held == "" && e.Fighter.Board == "" || b.underAttack(id) {
			continue
		}
		f := b.fighter(id, e)
		if id != b.playerID() {
			f.Held, f.Board, f.WarnedAt = "", "", 0
		} else if f.Held != "" && !b.lawful() && !b.isOfficer(id) {
			i := slices.IndexFunc(b.onlookers(id), b.isOfficer)
			switch {
			case i < 0 || f.WarnedAt > 0 && tick < f.WarnedAt+int64(b.number(toldAgain)):
			case f.WarnedAt == 0:
				f.WarnedAt, f.WarnedBy = tick, b.onlookers(id)[i]
			default:
				f.TakenAt, f.Taken, f.WarnedBy = tick, b.Entities[f.Held].Name, b.onlookers(id)[i]
				b.makeGone(f.Held)
				f.Held, f.WarnedAt = "", 0
			}
		}
		e.Fighter = &f
		b.Entities[id] = e
	}
}

// armsTold is what the law says to someone about it this minute, if anything.
func (b *Town) armsTold(id string, tick int64) string {
	f := b.Entities[id].Fighter
	if f == nil || f.WarnedBy == "" {
		return ""
	}
	name := map[string]string{"Name": capitalize(b.theName(f.WarnedBy))}
	switch tick {
	case f.TakenAt:
		name["thing"] = f.Taken
		return fillVars(b.packLine("brawl-arms-taken", "“I did tell you.” {Name} holds out a hand for the {thing}, and that's the last you'll see of it."), name)
	case f.WarnedAt:
		name["thing"] = b.Entities[f.Held].Name
		return fillVars(b.packLine("brawl-arms-warned", "{Name} looks at the {thing}. “Put that away, please, or I'll be taking it off you.”"), name)
	}
	return ""
}

// armsLook is what looking at someone shows of what's in their hands.
func (b *Town) armsLook(id string) string {
	e := b.Entities[id]
	if e.Fighter == nil {
		return ""
	}
	f, line := b.fighter(id, e), ""
	name := map[string]string{"Name": capitalize(b.theName(id))}
	if f.Held != "" {
		name["thing"] = withArticle(b.Entities[f.Held].Name)
		line = fillVars(b.packLine("brawl-arms-look", "{Name} has {thing} out."), name)
	}
	if f.Board != "" {
		name["thing"] = withArticle(b.Entities[f.Board].Name)
		line += " " + fillVars(b.packLine("brawl-arms-look-shield", "{Name} has {thing} on one arm."), name)
	}
	return line
}

func (b *Town) validArms(id string, f *Fighter) error {
	for _, item := range []string{f.Held, f.Board} {
		if item == "" {
			continue
		}
		if a, ok := armOf(b.Entities[item].wareName()); !ok || a.shield != (item == f.Board) {
			return fmt.Errorf("invalid weapon in hand for %q", id)
		}
	}
	if f.WarnedAt < 0 || f.TakenAt < 0 || f.WarnedBy != "" && b.Entities[f.WarnedBy].Kind != Actor {
		return fmt.Errorf("invalid warning about a weapon for %q", id)
	}
	return nil
}
