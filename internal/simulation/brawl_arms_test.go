// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func giveArm(b *Town, who, name string) string {
	id := "town/test-" + strings.ReplaceAll(name, " ", "-") + "-" + strings.ReplaceAll(who, "/", "-")
	b.Entities[id] = SpatialEntity{Name: name, Kind: Item, Portable: true, Placement: Placement{HolderID: who}}
	return id
}

// Each era's shop sells its own, and no weapon is ever a gun.
func TestAShopSellsTheErasWeapons(t *testing.T) {
	t.Parallel()
	for _, era := range []string{eraHistorical, eraPresent, eraFuture} {
		var has []string
		for _, a := range arms {
			if slices.Contains(a.eras, era) {
				has = append(has, a.name)
			}
			if strings.Contains(a.name, "gun") || strings.Contains(a.name, "pistol") || strings.Contains(a.name, "rifle") {
				t.Error("a gun:", a.name)
			}
		}
		if slices.Contains(has, "blaster") != (era == eraFuture) || slices.Contains(has, "sword") != (era == eraHistorical) {
			t.Error(era, has)
		}
	}
	b := townWith(t, 42, TownTown, 0, -1, brawlPack(t)).town
	sold := 0
	for i := range b.Businesses {
		here := 0
		for _, w := range b.waresOf(&b.Businesses[i]) {
			if a, ok := armOf(w.Name); ok {
				if here++; !slices.Contains(a.eras, b.Era) || b.priceOf(&b.Businesses[i], w.Name, 1) <= 0 {
					t.Error("sold in the wrong era, or for nothing", w, b.Era)
				}
			}
		}
		if here > 0 {
			sold++
		}
	}
	if sold == 0 {
		t.Error("nobody sells any")
	}
	if plain := townWith(t, 42, TownTown, 0, -1, nil).town; slices.ContainsFunc(plain.Businesses, func(bz Business) bool {
		for _, w := range plain.waresOf(&bz) {
			if _, ok := armOf(w.Name); ok {
				return true
			}
		}
		return false
	}) {
		t.Error("weapons sold without the pack")
	}
}

// Getting one out, striking with it, a bow from a distance and never in a bout.
func TestWeaponsInAFight(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, victim := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	knife, bow, shield := giveArm(b, player, "hunting knife"), giveArm(b, player, "bow"), giveArm(b, player, "wooden shield")
	if r := submit(ActionPutAway, ActionArgs{Target: knife}); r.Status == "accepted" {
		t.Fatal("put away what wasn't out")
	}
	options, err := c.AvailableActions(player)
	if err == nil && !slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionReady && o.Args.Target == "hunting knife" }) {
		t.Error("not offered")
	}
	r := submit(ActionReady, ActionArgs{Target: knife})
	if r.Status != "accepted" || !strings.Contains(r.Message, "hunting knife") {
		t.Fatal(r)
	}
	if again := submit(ActionReady, ActionArgs{Target: knife}); again.Status == "accepted" {
		t.Fatal("got it out twice")
	}
	b = c.town
	b.now = c.clock.Tick()
	if a, ok := b.inHand(player); !ok || a.name != "hunting knife" {
		t.Fatal("not in hand", a)
	}
	with, bare := 0, 0
	hits := func() (all int) {
		for n := range 200 {
			b.now = c.clock.Tick() + int64(n)
			withTraits(b, victim, func(e *SpatialEntity) { e.Fighter, e.Hurt = nil, 0 })
			all += int(b.brawlAttack(player, b.Entities[player], victim, false).payload.Delta)
		}
		return all
	}
	with = hits()
	held := b.Entities[player]
	withTraits(b, player, func(e *SpatialEntity) { f := *e.Fighter; f.Held = ""; e.Fighter = &f })
	if bare = hits(); with <= bare {
		t.Error("a knife does no more than a fist", with, bare)
	}
	b.Entities[player] = held
	b.now = c.clock.Tick()

	// A shield only helps a guard, from in front; a bow needs the other hand.
	if r := submit(ActionReady, ActionArgs{Target: shield}); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	b.now = c.clock.Tick()
	if b.covered(player, true, false) != 0 {
		t.Error("a shield helps someone who isn't defending")
	}
	withTraits(b, player, func(e *SpatialEntity) { f := *e.Fighter; f.Guard = b.now; e.Fighter = &f })
	if b.covered(player, true, false) != shieldGuard || b.covered(player, true, true) != 0 {
		t.Error("the shield's cover", b.covered(player, true, false), b.covered(player, true, true))
	}
	if r := submit(ActionReady, ActionArgs{Target: bow}); r.Status != "accepted" || !strings.Contains(r.Message, "both hands") {
		t.Fatal(r)
	}
	b = c.town
	b.now = c.clock.Tick()
	if f := b.Entities[player].Fighter; f.Board != "" || f.Held != bow {
		t.Error("a bow and a shield at once", *f)
	}
	for _, how := range []string{blowMiss, blowGlance, blowClean, blowDouble} {
		for _, pair := range [][2]string{{"you", victim}, {victim, "you"}, {victim, b.TownsfolkID(1)}} {
			line := b.blowTold(Blow{How: how, Shot: true, Thing: "bow"}, pair[0], pair[1], 0, Fighter{Health: 20})
			if line == "" || strings.ContainsAny(line, "{}") {
				t.Error("shot line", how, pair, line)
			}
		}
	}
	at := b.Entities[player].Placement.Cell
	there := at
	for _, step := range []int{2, 3, -2, -3} {
		next := CellPosition{FloorID: at.FloorID, X: at.X + step, Y: at.Y}
		if b.opaqueCells(at.FloorID).canSee(at.X, at.Y, next.X, next.Y) && b.building(next) == b.building(at) {
			there = next
			break
		}
	}
	if there == at {
		t.Skip("no room for a shot here")
	}
	moveTo(b, victim, Placement{Cell: there})
	if !b.shoots(player, victim) {
		t.Fatal("can't shoot across a room")
	}
	if r := submit(ActionAttack, ActionArgs{Target: victim}); r.Status != "accepted" || !strings.Contains(r.Message, "bow") && !strings.Contains(r.Message, "graz") {
		t.Error("the shot", r)
	}
	if err := c.town.validFighter(player, c.town.Entities[player]); err != nil {
		t.Error(err)
	}
}

// Arrows and blasters do the same harm, and are better against different
// kinds; a hand's the same against them all.
func TestArrowsAndBlastersAgainstTheKinds(t *testing.T) {
	t.Parallel()
	bow, _ := armOf("bow")
	blaster, _ := armOf(blasterName)
	if bow.harm != blaster.harm || bow.roll != blaster.roll {
		t.Error("one's better than the other", bow, blaster)
	}
	c, _, _ := magicTown(t, Fighter{Health: 10, Kind: kindFire}, Fighter{Health: 10, Kind: kindFire})
	b := c.town
	arrows, bolts := 0, 0
	for _, kind := range append(slices.Clone(magicKinds), kindSlop) {
		f := Fighter{Health: 10, Kind: kind}
		hit := func(blow Blow) (int, string) {
			through := b.shielded(&blow, 4, "town/player", f)
			return through, b.blowTold(blow, "you", b.TownsfolkID(1), through, f)
		}
		arrow, one := hit(Blow{How: blowClean, Shot: true, Thing: "bow"})
		bolt, two := hit(Blow{How: blowClean, Shot: true, Thing: blasterName})
		fist, _ := hit(Blow{How: blowClean})
		arrows, bolts = arrows+arrow, bolts+bolt
		if fist != 4 {
			t.Error("a hand isn't even against", kind, fist)
		}
		if (arrow > 4) != (bolt < 4) || (arrow < 4) != (bolt > 4) {
			t.Error("not mirrored against", kind, arrow, bolt)
		}
		if strings.ContainsAny(one+two, "{}") || strings.Contains(one+two, "  ") {
			t.Error(one, two)
		}
		t.Log(kind, arrow, bolt, one, "/", two)
	}
	if arrows != bolts {
		t.Error("one does more overall", arrows, bolts)
	}
}

// One in the hand is noticed and told of, and the law asks once and then
// takes it, except in the past.
func TestAWeaponOutIsNoticed(t *testing.T) {
	t.Parallel()
	for _, era := range []string{eraPresent, eraHistorical} {
		const player = "town/player"
		c, submit, seer := brawlTown(t)
		b := c.town
		b.now = c.clock.Tick()
		b.Era = era
		b.Fights = nil
		officer := staffOf(b.station())[0]
		withTraits(b, officer, func(e *SpatialEntity) { e.Asleep = false })
		knife := giveArm(b, player, "hunting knife")
		moveTo(b, officer, b.Entities[player].Placement)
		said := submit(ActionReady, ActionArgs{Target: knife}).Message
		for range 12 {
			moveTo(c.town, officer, c.town.Entities[player].Placement)
			moveTo(c.town, seer, c.town.Entities[player].Placement)
			said += "\n" + submit(ActionWait, ActionArgs{}).Message
		}
		b = c.town
		at := slices.IndexFunc(b.Notebooks[seer], func(e NotebookEntry) bool { return e.Action == SightArmed && e.Subject == player })
		if at < 0 {
			t.Fatal(era, "nobody noticed")
		}
		if phrase := b.crimePhrase(b.Notebooks[seer][at], "Ana Lopez", seer, player, seer); !strings.Contains(phrase, "a hunting knife") || strings.ContainsAny(phrase, "{}") {
			t.Error("told as", phrase)
		}
		if n := len(slices.DeleteFunc(slices.Clone(b.Notebooks[seer]), func(e NotebookEntry) bool { return e.Action != SightArmed })); n != 1 {
			t.Error("noticed more than once in a day", n)
		}
		taken := b.Entities[knife].Gone
		if taken != (era == eraPresent) || strings.Contains(said, "Put that away") != (era == eraPresent) {
			t.Error(era, "taken", taken, said)
		}
		if err := b.validateNotebooks(c.clock.Tick()); err != nil {
			t.Error(err)
		}
		if b.Entities[player].HeldUntil != 0 {
			t.Error("arrested for it")
		}
	}
}

// Townsfolk get theirs out in a fight and put it away when it's over, and
// one of a gang with none wants one.
func TestTownsfolkAndTheirWeapons(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, foe := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	for item, e := range b.Entities {
		if _, ok := armOf(e.wareName()); ok && e.Placement.HolderID == foe {
			b.makeGone(item)
		}
	}
	giveArm(b, foe, "cudgel")
	withTraits(b, foe, func(e *SpatialEntity) { e.Warm = 1 })
	b.Fights = []Fight{{Attacker: player, Victim: foe, At: b.Entities[foe].Placement.Cell, Tick: b.now, Harm: 1}}
	drew := false
	for n := range 30 {
		b.now = c.clock.Tick() + int64(n)
		b.Fights[0].Tick = b.now
		if p := b.brawlMove(foe, player); p.Action == ActionReady {
			effect, failure := b.planReady(foe, b.Entities[foe], p.Args.Target)
			if failure != nil {
				t.Fatal(failure)
			}
			b.Entities[foe], drew = effect.entity, true
			break
		}
	}
	if !drew {
		t.Fatal("never got it out")
	}
	if b.armsLook(foe) == "" {
		t.Error("nothing to see in their hand")
	}
	if b.watchArms(b.now); b.Entities[foe].Fighter.Held == "" {
		t.Error("put it away in the middle of a fight")
	}
	if b.watchArms(b.now + 10); b.Entities[foe].Fighter.Held == "" {
		t.Error("put it away before the fight was over")
	}
	b.now += 10
	if b.watchArms(b.now); b.Entities[foe].Fighter.Held != "" {
		t.Error("still out after the fight")
	}
	b.Gangs = []Gang{{Turf: b.gangTurfs()[0]}}
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != foe && !b.isChild(id) && !b.isOfficer(id) && b.carriesArm(id) == "" {
			b.Gangs[0].Members = append(b.Gangs[0].Members, id)
		}
	}
	wants := 0
	for _, id := range b.Gangs[0].Members {
		if name := b.likesArm(id); b.wantsArm(id, name) {
			wants++
			if giveArm(b, id, name); b.wantsArm(id, name) {
				t.Error("wants a second")
			}
		}
	}
	if of := len(b.Gangs[0].Members); wants == 0 || wants == of {
		t.Error("wanting a weapon:", wants, "of", of)
	}
	b.armGangs()
	for id, e := range b.Entities {
		if a, ok := armOf(e.wareName()); ok && e.ForSale == "" && !e.Gone && (a.shield || !slices.Contains(a.eras, b.Era)) {
			t.Error("armed with", id, a.name)
		}
	}
}
