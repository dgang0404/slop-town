// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func TestTheRing(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		from, to string
		want     int
	}{{kindWater, kindFire, 6}, {kindWater, kindGas, 4}, {kindFire, kindWater, 2}, {kindFire, kindFire, 1},
		{kindIce, kindWater, 6}, {kindFire, kindGas, 6}, {kindGas, kindElectric, 6}, {kindElectric, kindIce, 8},
		{kindSlop, kindFire, 4}, {kindFire, kindSlop, 4}} {
		if got := ringed(4, c.from, c.to); got != c.want {
			t.Error(c, got)
		}
	}
	if ringed(1, kindFire, kindFire) != 1 || ringed(0, kindWater, kindFire) != 0 {
		t.Error("the least that gets through is 1, and nothing is nothing")
	}
	for _, k := range magicKinds {
		if ringed(4, beatenBy(k), k) < 6 {
			t.Error(k, "isn't beaten by", beatenBy(k))
		}
	}
}

// magicTown is a brawlTown with the magical mod on too, its player and the
// person beside them standing as given.
func magicTown(t *testing.T, mine, theirs Fighter) (*Coordinator, func(ActionKind, ActionArgs) Result, string) {
	t.Helper()
	pack := brawlPack(t)
	pack.Themes = append(pack.Themes, ThemeMagic)
	const player = "town/player"
	c := townWith(t, 42, TownTown, 0, -1, pack)
	turn := 0
	submit := func(action ActionKind, args ActionArgs) Result {
		turn++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("turn-", turn), action, args))
	}
	for range 2*60 + 20 {
		submit(ActionWait, ActionArgs{})
	}
	b := c.town
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if e := b.Entities[id]; e.aware() && !b.isOfficer(id) {
			street := b.homeOf(id).Outside
			moveTo(b, id, Placement{Cell: street})
			moveTo(b, player, Placement{Cell: street})
			for who, f := range map[string]Fighter{player: mine, id: theirs} {
				e, f := b.Entities[who], f
				f.ShieldAt = c.clock.Tick()
				e.Hurt, f.Hurt, e.Fighter = woundsFor(f.Health, spellHealth), woundsFor(f.Health, spellHealth), &f
				b.Entities[who] = e
			}
			return c, submit, id
		}
	}
	t.Fatal("nobody about")
	return nil, nil, ""
}

// What beats what counts on the shield as it does on the health, and is said to; a
// fist and slop take no notice of it.
func TestTheRingCountsOnShields(t *testing.T) {
	t.Parallel()
	c, _, other := magicTown(t, Fighter{Health: 10, Kind: kindFire, Shield: 10}, Fighter{Health: 10, Kind: kindFire, Shield: 10})
	b := c.town
	for _, k := range []struct {
		kind            string
		shield          int
		stopped, health int
	}{
		{kindWater, 10, 6, 0}, {kindWater, 2, 2, 4}, {kindWater, 0, 0, 6}, {kindIce, 10, 4, 0}, {kindIce, 1, 1, 3},
		{kindGas, 10, 2, 0}, {kindFire, 10, 1, 0}, {kindSlop, 10, 4, 0}, {"", 10, 4, 0}, {"", 3, 3, 1},
	} {
		blow := Blow{Kind: k.kind, How: blowClean}
		f := Fighter{Health: 10, Kind: kindFire, Shield: k.shield}
		through := b.shielded(&blow, 4, other, f)
		if through != k.health || blow.Shield != k.stopped {
			t.Errorf("%q on %d of shield: %d stopped and %d through, not %d and %d", k.kind, k.shield, blow.Shield, through, k.stopped, k.health)
		}
		told := b.shieldTold(blow, "you", through, f)
		if strings.Contains(told, "drowns") != (k.kind == kindWater) || strings.Contains(told, "hardly bites") != (k.kind == kindGas || k.kind == kindFire) {
			t.Errorf("%q: %s", k.kind, told)
		}
	}
}

// Casting costs a point of the shield, a change of kind can go with it, and
// slop is free.
func TestCasting(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	full := Fighter{Health: 10, Kind: kindFire, Shield: 10}
	c, submit, other := magicTown(t, full, full)
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	r := submit(ActionCast, ActionArgs{Target: other})
	if r.Status != "accepted" || strings.ContainsAny(r.Message, "{}~") || !strings.Contains(r.Message, "Health ") || !strings.Contains(r.Message, "Fire, shield ") {
		t.Fatal(r.Status, r.Message)
	}
	t.Log(r.Message)
	b := c.town
	if told := b.shieldTold(Blow{Kind: kindFire, Shield: 1}, "you", 1, Fighter{Kind: kindFire}); !strings.Contains(told, "through. Against") {
		t.Error("two sentences run together:", told)
	}
	withTraits(b, player, func(e *SpatialEntity) { // Whatever that turn cost them, enough mana for the next.
		f := *e.Fighter
		f.Shield, f.ShieldAt = 10, c.clock.Tick()
		e.Fighter = &f
	})
	r = submit(ActionCast, ActionArgs{Target: other, Body: kindWater})
	if c.town.Entities[player].Fighter.Kind != kindWater {
		t.Fatal("no change of kind with a spell", r.Status, r.Message)
	}
	t.Log(r.Message)
	if r := submit(ActionCast, ActionArgs{Target: other, Body: "cheese"}); r.Status == "accepted" {
		t.Fatal("cast cheese")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestChangingKind(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, func() *TownContent {
		p := brawlPack(t)
		p.Themes = append(p.Themes, ThemeMagic)
		return p
	}())
	b := c.town
	b.now = 100
	for _, k := range []struct {
		from   string
		shield int
		to     string
		ok     bool
		left   int
		wait   int64
	}{{kindFire, 10, kindIce, true, 10, 0}, {kindFire, 8, kindGas, true, 8, 0}, {kindIce, 13, kindFire, true, 10, 0},
		{kindFire, 9, kindSlop, true, 0, 0}, {kindFire, 10, kindSlop, true, 0, 0}, {kindSlop, 0, kindFire, true, 0, 0}, {kindFire, 10, kindFire, false, 10, 0}} {
		f := Fighter{Health: 10, Kind: k.from, Shield: k.shield, ShieldAt: 100}
		failure := b.changeKind(&f, k.to)
		if (failure == nil) != k.ok || f.Shield != k.left || max(0, f.SwitchFrom-100) != k.wait {
			t.Error(k, failure, f)
		}
	}
	// Only a change after casting starts a wait, and Slop keeps the old mana.
	caster := Fighter{Kind: kindFire, Shield: 6, Fired: true}
	if b.changeKind(&caster, kindSlop) != nil || caster.SwitchFrom != 104 || caster.Shield != 0 || caster.SavedMana != 6 {
		t.Fatal(caster)
	}
	if b.changeKind(&caster, kindWater) != nil || caster.Shield != 6 {
		t.Fatal(caster)
	}
	caster.Fired = true
	if b.changeKind(&caster, kindIce) == nil {
		t.Fatal("changed early after two casts")
	}
	b.now = 104
	if b.changeKind(&caster, kindIce) != nil {
		t.Fatal("still waiting")
	}
	// A guard trebles recovery once the delay is up.
	for wait, want := range map[int64]int{1: 2, 3: 2, 4: 4} {
		b.now = 100 + wait
		f := Fighter{Health: 10, Kind: kindFire, Shield: 2, ShieldAt: 100, HitAt: 100}
		b.recoverShield(&f)
		if b.guardMagic(&f); f.Shield != want {
			t.Errorf("on guard %d turns after a hit the shield is %d not %d", wait, f.Shield, want)
		}
	}
	// The shield comes back at three points per four turns, after a three-turn delay.
	for wait, want := range map[int64]int{1: 2, 2: 2, 3: 2, 4: 2, 5: 3, 7: 5, 40: 10} {
		f := Fighter{Health: 10, Kind: kindFire, Shield: 2, ShieldAt: 100, HitAt: 100}
		b.now = 100 + wait
		if b.recoverShield(&f); f.Shield != want {
			t.Error("after", wait, "turns the shield is", f.Shield, "not", want)
		}
	}
	// Cutting a flight short starts the wait.
	b.now = 100
	f := Fighter{Health: 10, Kind: kindGas, Shield: 5, ShieldAt: 100, PowerUntil: 113, PowerFrom: 117}
	if b.changeKind(&f, kindElectric); f.PowerUntil != 0 || f.PowerFrom != 104 {
		t.Error("flight cut short", f)
	}
}

func TestPowers(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, other := magicTown(t, Fighter{Health: 10, Kind: kindGas, Shield: 10}, Fighter{Health: 10, Kind: kindWater, Shield: 13})
	if r := submit(ActionPower, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r)
	}
	c.town.now = c.clock.Tick()
	if !c.town.flying(player) {
		t.Fatal("not flying")
	}
	moveTo(c.town, player, Placement{Cell: c.town.Entities[other].Placement.Cell})
	if r := submit(ActionAttack, ActionArgs{Target: other}); r.Status == "accepted" || !strings.Contains(r.Message, "in the air") {
		t.Fatal("a blow from the air", r.Message)
	}
	if r := submit(ActionLand, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := submit(ActionPower, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("up again without a wait")
	}
	set := func(f Fighter) {
		e := c.town.Entities[player]
		f.ShieldAt = c.clock.Tick()
		e.Hurt, f.Hurt, e.Fighter = woundsFor(f.Health, spellHealth), woundsFor(f.Health, spellHealth), &f
		c.town.Entities[player] = e
	}
	set(Fighter{Health: 10, Kind: kindFire, Shield: 10})
	if r := submit(ActionPower, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r)
	}
	c.town.now = c.clock.Tick()
	if n := c.town.strides(player); n != 2 {
		t.Fatal("quick feet cover", n)
	}
	if r := submit(ActionPower, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r)
	}
	c.town.now = c.clock.Tick()
	if c.town.strides(player) != 3 {
		t.Fatal("second fire speed")
	}
	if r := submit(ActionPower, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r)
	}
	if f := c.town.Entities[player].Fighter; f.PowerUntil-c.clock.Tick() != fireLasts-1-flatCost {
		t.Fatal("lost fire", f)
	}
	set(Fighter{Health: 10, Kind: kindElectric, Shield: 10})
	c.town.now = c.clock.Tick()
	from := c.town.Entities[player].Placement.Cell
	far := from
	for _, at := range c.town.landings(from) {
		if manhattanDistance(at, from) > manhattanDistance(far, from) {
			far = at
		}
	}
	if r := submit(ActionPower, ActionArgs{Target: SquareRef(far.X, far.Y)}); r.Status != "accepted" || c.town.Entities[player].Placement.Cell != far {
		t.Fatal("teleport", from, far, c.town.Entities[player].Placement.Cell, r.Message)
	}
	if manhattanDistance(from, far) < 3 {
		t.Fatal("hardly a jump", from, far)
	}
	set(Fighter{Health: 5, Kind: kindSlop})
	moveTo(c.town, player, Placement{Cell: c.town.Entities[other].Placement.Cell})
	before := *c.town.Entities[other].Fighter
	r := submit(ActionDefend, ActionArgs{})
	if f := c.town.Entities[player].Fighter; r.Status != "accepted" || f.PowerFrom == 0 || f.Health != 7 {
		t.Fatal("no blast", r.Message)
	}
	if after := *c.town.Entities[other].Fighter; after.Shield >= before.Shield {
		t.Fatal("the blast missed them", before, after, r.Message)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Slop mends slop, and is no attack.
func TestSlopMendsSlop(t *testing.T) {
	t.Parallel()
	c, submit, other := magicTown(t, Fighter{Health: 10, Kind: kindSlop}, Fighter{Health: 4, Kind: kindSlop})
	for range 12 {
		moveTo(c.town, "town/player", Placement{Cell: c.town.Entities[other].Placement.Cell})
		submit(ActionCast, ActionArgs{Target: other})
	}
	if f := c.town.Entities[other].Fighter; f.Health <= 4 || len(c.town.Fights) > 0 {
		t.Fatal("not mended, or a fight", *f, c.town.Fights)
	}
}

func TestHardMagicChoices(t *testing.T) {
	pack := brawlPack(t)
	pack.Themes = append(pack.Themes, ThemeMagic)
	c := townWith(t, 42, TownVillage, 0, -1, pack)
	scene, err := c.Scene(player)
	if err != nil {
		t.Fatal(err)
	}
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{c.town.MagicInHand(scene): true}
	for _, o := range options {
		if o.Action == ActionSwitch {
			seen[o.Args.Body] = true
		}
	}
	if len(seen) != 6 {
		t.Fatal("kinds available before fighting", seen)
	}
	f := Fighter{Kind: kindSlop, Health: spellHealth}
	if harm := c.town.shielded(&Blow{}, spellHealth+1, player, f); harm != spellHealth-1 {
		t.Fatal("single blow", harm)
	}
	f.Health--
	if harm := c.town.shielded(&Blow{}, spellHealth, player, f); harm != spellHealth {
		t.Fatal("second blow", harm)
	}
}

func TestFirePursuit(t *testing.T) {
	t.Parallel()
	c, _, id := magicTown(t, Fighter{Health: 10, Kind: kindWater, Shield: 10}, Fighter{Health: 10, Kind: kindFire, Shield: 10})
	b := c.town
	player := b.playerID()
	e := b.Entities[id]
	e.Outing, e.Running, e.Fighting = "", false, e.Magic
	e.Pause.Until = 0 // Start the chase off break.
	b.Entities[id] = e
	start := e.Placement.Cell
	b.Reactions = []Reaction{{Who: id, Attacker: player, Victim: id, How: stepIn, Since: b.now}}
	for _, dir := range []Direction{North, East, South, West} {
		end := start
		for range 3 {
			end, _ = end.neighbor(dir)
		}
		if !b.isFloorCell(end) || !b.outdoors(end) || !b.opaqueCells(start.FloorID).canSee(start.X, start.Y, end.X, end.Y) {
			continue
		}
		moveTo(b, player, Placement{Cell: end})
		for _, fast := range []bool{false, true} {
			e.Fighter.PowerUntil = b.now + fireLasts
			if fast {
				e.Fighter.FastSince = b.now
			}
			got := b.townsfolkTurn(Scope{"town", "main"}, id, b.now)
			if got.kind != "actor_moved" || manhattanDistance(got.entity.Placement.Cell, end) != 1 {
				t.Fatalf("flat out %v: from %v towards %v got %s at %v", fast, start, end, got.kind, got.entity.Placement.Cell)
			}
		}
		return
	}
	t.Fatal("no open stretch of street")
}

func TestTownsfolkChooseDistance(t *testing.T) {
	t.Parallel()
	c, _, id := magicTown(t, Fighter{Health: 10, Kind: kindWater, Shield: 10}, Fighter{Health: 10, Kind: kindElectric, Shield: 10})
	b := c.town
	foe := b.playerID()
	e := b.Entities[id]
	e.Outing, e.Running, e.Pause.Until = "", false, 0
	e.Magic, e.Fighting = 3, 1
	b.Entities[id] = e
	move := func(near bool) spatialEffect {
		t.Helper()
		p, ok := b.castMove(id, foe, near)
		if !ok {
			t.Fatal("expected a magical move")
		}
		p.Scope = c.scope
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			t.Fatal(p, failure)
		}
		return effect
	}
	from := e.Placement.Cell
	away := move(true)
	far := away.entity.Placement.Cell
	if away.kind != "magic_power" || inReach(far, from) || away.entity.Fighter.PowerFrom <= b.now {
		t.Fatal("caster did not get clear", far, from)
	}
	e.Fighter.PowerFrom = b.now + powerWaits
	if got := move(true); got.kind == "magic_power" {
		t.Fatal("teleported during cooldown")
	}
	e.Fighter.PowerFrom = 0
	e.Fighter.Kind = kindGas
	flight := move(true)
	if flight.kind != "magic_power" || flight.entity.Fighter.PowerUntil <= b.now {
		t.Fatal("grounded within punching distance")
	}
	b.Entities[id] = flight.entity
	if next := move(true); next.kind != "actor_attacked" || next.entity.Fighter.Kind != kindGas {
		t.Fatal("gave up flight", next.kind)
	}
	e.Magic, e.Fighting = 1, 3
	e.Fighter.Kind = kindElectric
	b.Entities[id] = e
	moveTo(b, foe, Placement{Cell: far})
	close := move(false)
	if close.kind != "magic_power" || !inReach(close.entity.Placement.Cell, far) {
		t.Fatal("fighter did not close", far, close.kind)
	}
}

func TestFireChaseTiming(t *testing.T) {
	for _, tc := range []struct {
		steps, stride int
		heat, wait    int64
		want          bool
	}{
		{3, 1, 0, 0, false}, {4, 1, 0, 0, true}, {4, 1, 0, 2, false},
		{6, 2, 0, 0, false}, {7, 2, 0, 0, true},
		{8, 2, 29, 30, false}, {9, 2, 29, 30, true}, {9, 2, 6, 7, false},
	} {
		f := Fighter{PowerUntil: 100 + tc.heat, PowerFrom: 100 + tc.wait}
		if fasterPursuit(f, 100, tc.steps, tc.stride) != tc.want {
			t.Errorf("wrong speed choice %+v", tc)
		}
	}
}
