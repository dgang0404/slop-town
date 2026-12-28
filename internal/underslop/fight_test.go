// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"testing"
)

// duel is a wide flat floor with one player and one slop so far east of them,
// which stands still unless asked to think.
func duel(t *testing.T, away float64, m Magic) (*Game, *Fighter, *Fighter) {
	t.Helper()
	g := game(t, quiet(flat(Vec{})), 1)
	g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: Vec{away, 0, 0}, Face: Degrees(270)}), Home: 9})
	o, p := &g.Creatures[0].Fighter, &g.Players[0]
	g.Creatures[0].become(5)
	o.arm(Breeds[5].Stats, 1000, 0, m)
	o.ID, o.Slop, o.Girth = 99, true, bodyRadius // Weapons' reaches are to a body of the usual size.
	p.Face = Degrees(90)
	g.gather()
	return g, p, o
}

// alone plays steps for the first player with the slop standing still.
func alone(g *Game, steps int, in Input) {
	for range steps {
		g.gather()
		g.act(&g.Players[0], in)
		g.fly()
		g.age()
		in.Look, in.Tilt = 0, 0
	}
}

func TestJudge(t *testing.T) {
	for _, c := range []struct {
		roll, bonus, defence int
		want                 quality
	}{{1, 50, 0, missed}, {20, 0, 99, double}, {7, 2, 10, missed}, {8, 2, 10, glance}, {10, 2, 10, glance}, {11, 2, 10, clean}, {17, 2, 10, clean}, {18, 2, 10, double}} {
		if got := judge(c.roll, c.bonus, c.defence); got != c.want {
			t.Errorf("%+v: got %d", c, got)
		}
	}
	p := newPlayer(Start{})
	if p.toHit(0) != 2 || p.defence(0) != 10 || damageOf(5, 0) != 4 {
		t.Errorf("a plain fighter: +%d to hit, defence %d, damage %d", p.toHit(0), p.defence(0), damageOf(5, 0))
	}
}

func TestShieldFirstThenTheRing(t *testing.T) {
	for _, c := range []struct {
		shield, damage int
		by, on         Magic
		want           int // Health lost.
	}{{5, 7, Fire, Gas, 3}, {0, 4, Fire, Water, 2}, {0, 4, Ice, Ice, 1}, {0, 1, Ice, Ice, 1}, {0, 4, Slop, Fire, 4}, {4, 4, Fire, Gas, 0}, {0, 4, NoMagic, Fire, 4}, {0, 4, Gas, Fire, 2}} {
		g, _, o := duel(t, 20, c.on)
		o.Shield = c.shield
		_, lost := g.hurt(o, c.damage, 0, c.by, Vec{})
		if lost != c.want || o.Health != 1000-c.want {
			t.Errorf("%+v: lost %d", c, lost)
		}
	}
	for m := Fire; m <= Gas; m++ {
		beats, beaten := 0, 0
		for o := Fire; o <= Slop; o++ {
			if m.beats(o) {
				beats++
			}
			if o.beats(m) {
				beaten++
			}
		}
		if beats != 1 || beaten != 1 {
			t.Errorf("%s beats %d and is beaten by %d", m, beats, beaten)
		}
	}
}

func TestManaComesBack(t *testing.T) {
	first := func(guard bool) (one, two int) {
		g, p, _ := duel(t, 40, Fire)
		p.Shield = 5
		g.hurt(p, 1, 0, Fire, Vec{})
		for n := 1; two == 0 && n < 9999; n++ {
			alone(g, 1, Input{Guard: guard})
			if p.Shield == 5 && one == 0 {
				one = n
			}
			if p.Shield == 6 {
				two = n
			}
		}
		return
	}
	// "First point at second 5, or 4 while defending", then every 2 or 1.
	if a, b := first(false); math.Abs(float64(a-300)) > 1 || b-a != 120 {
		t.Errorf("mana came back after %d and then %d steps", a, b)
	}
	if a, b := first(true); math.Abs(float64(a-240)) > 1 || b-a != 60 {
		t.Errorf("guarding, mana came back after %d and then %d steps", a, b)
	}
}

func TestCasting(t *testing.T) {
	g, p, _ := duel(t, 40, Fire)
	alone(g, castEvery[Fire]+1, Input{Cast: true})
	if p.Shield != 8 {
		t.Errorf("holding the button for two casts left %d mana", p.Shield)
	}
	g.shots = nil
	alone(g, 1, Input{Guard: true})
	alone(g, 1, Input{Guard: true, Cast: true})
	if p.Shield != 8 {
		t.Error("cast while guarding")
	}
	p.Shield = 0
	alone(g, 1, Input{})
	had := len(g.shots)
	alone(g, 1, Input{Cast: true})
	if len(g.shots) > had {
		t.Error("cast with no mana")
	}
	p.Magic, p.attackWait = Slop, 0
	alone(g, 1, Input{})
	alone(g, 1, Input{Cast: true})
	if len(g.shots) != had+1 {
		t.Error("slop should need no mana")
	}
}

// TestEachSpellArrives casts every kind at a slop across the floor.
func TestEachSpellArrives(t *testing.T) {
	t.Parallel()
	for m := Fire; m <= Slop; m++ {
		hits, most := 0, 0
		for n := range 60 {
			g, p, o := duel(t, 30, Fire)
			g.dice = newDice(int64(n))
			p.arm(arcadeStats, playerHealth, playerShield, m)
			alone(g, 1, Input{Cast: true, Tilt: -300})
			for i := 0; i < 400 && len(g.shots) > 0 && g.shots[0].gone < 40; i++ {
				alone(g, 1, Input{})
			}
			if o.Health < 1000 {
				hits++
				most = max(most, 1000-o.Health)
			}
			if len(g.shots) > 0 && g.shots[0].gone < 40 {
				t.Fatalf("%s only went %.1f feet", m, g.shots[0].gone)
			}
		}
		if hits < 20 || most > 16 {
			t.Errorf("%s: %d of 60 hit, %d the most", m, hits, most)
		}
	}
}

func TestSpellsStopAtWalls(t *testing.T) {
	for m := Fire; m <= Slop; m++ {
		g := game(t, quiet(flat(Vec{}, Box(20, -50, 21, 50, 0, 30, grey))), 1)
		p := &g.Players[0]
		p.arm(arcadeStats, playerHealth, playerShield, m)
		p.Face = Degrees(90)
		alone(g, 1, Input{Cast: true})
		for range 200 {
			alone(g, 1, Input{})
			for _, s := range g.shots {
				if s.at.X > 20 {
					t.Fatalf("%s went through a wall to %+v", m, s.at)
				}
				if m == Electric && s.gone > 25 && s.turns == 0 {
					t.Fatalf("electric didn't bounce")
				}
			}
		}
		if len(g.shots) != 0 {
			t.Errorf("%s was still going after 200 steps", m)
		}
	}
}

func TestBlows(t *testing.T) {
	t.Parallel()
	land := func(away float64, held int) (hits, most int, wait int) {
		for n := range 80 {
			g, p, o := duel(t, away, Fire)
			g.dice = newDice(int64(n))
			alone(g, held, Input{Swing: true})
			alone(g, 1, Input{})
			if o.Health < 1000 {
				hits, most = hits+1, max(most, 1000-o.Health)
			}
			wait = p.attackWait
		}
		return
	}
	quick, most, wait := land(4, 3)
	if quick < 40 || most != 10 || wait != attackEvery {
		t.Errorf("a quick blow: %d of 80 hit, %d the most, %d steps to the next", quick, most, wait)
	}
	heavy, most, _ := land(4, heavySteps)
	if heavy >= quick || most != 15 {
		t.Errorf("a heavy blow: %d of 80 hit against %d, %d the most", heavy, quick, most)
	}
	if far, _, _ := land(5.5, 3); far != 0 {
		t.Error("a blow landed out of reach")
	}
}

func TestDodge(t *testing.T) {
	g, p, _ := duel(t, 40, Fire)
	alone(g, 1, Input{Dodge: true})
	if p.dodging != 0 {
		t.Error("dodged without a direction")
	}
	alone(g, 1, Input{})
	alone(g, 1, Input{Side: 1, Dodge: true})
	alone(g, 30, Input{})
	near(t, "a dodge", -p.Feet.Y, dodgeReach, 1e-6)
	alone(g, 1, Input{Side: 1, Dodge: true})
	alone(g, 30, Input{})
	if math.Abs(p.Feet.Y) > 6.5 {
		t.Errorf("dodged again too soon, to %+v", p.Feet)
	}
	// A wall stops one.
	g = game(t, quiet(flat(Vec{}, Box(3, -5, 4, 5, 0, 10, grey))), 1)
	p = &g.Players[0]
	alone(g, 1, Input{Side: 1, Dodge: true})
	alone(g, 30, Input{})
	near(t, "a dodge into a wall", p.Feet.X, 2, 1e-3)
}

// Changing magic is free for whoever hasn't thrown a spell since they last did,
// and otherwise makes the next change wait, by how much mana there was. Slop is
// under the same rule as the other five, and nobody gets health or shield by it.
func TestSwitching(t *testing.T) {
	for from := Fire; from <= Slop; from++ {
		// With nothing thrown, through every kind and back, in no time.
		g, p, o := duel(t, 40, Fire)
		p.arm(arcadeStats, playerHealth, playerShield, from)
		p.Health = 7
		if from != Slop {
			p.Shield = 6
		}
		shield := p.Shield
		for range 3 {
			for step := range Slop {
				to := (from-Fire+step+1)%Slop + Fire
				alone(g, 1, Input{Magic: to})
				if p.Magic != to || p.ChangeWait() > 0 || p.attackWait > 0 || p.Health != 7 || to != Slop && p.Shield != shield {
					t.Fatalf("%s to %s with nothing thrown: %s in hand, %d and %d steps to wait, %d health, %d shield",
						from, to, p.Magic, p.ChangeWait(), p.attackWait, p.Health, p.Shield)
				}
			}
		}
		// A blow isn't a spell.
		alone(g, 1, Input{Swing: true})
		alone(g, attackEvery+1, Input{})
		alone(g, 1, Input{Magic: from%Slop + 1})
		if alone(g, 1, Input{Magic: from}); p.Magic != from {
			t.Errorf("a blow made %s wait", from)
		}
		// After a spell the change still goes, and starts the wait, which only the
		// next spell brings to bear.
		p.arm(arcadeStats, playerHealth, playerShield, from)
		o.Feet.Y += 200
		p.kept = playerShield / 2
		alone(g, 1, Input{Cast: true})
		to := from%Slop + 1
		alone(g, 1, Input{Magic: to})
		if p.Magic != to || p.SwitchWait == 0 || p.ChangeWait() > 0 {
			t.Errorf("%s to %s after a spell: %s, %d and %d steps", from, to, p.Magic, p.SwitchWait, p.ChangeWait())
		}
		alone(g, castEvery[Gas], Input{})
		alone(g, 1, Input{Cast: true})
		if p.ChangeWait() == 0 {
			t.Errorf("%s to %s, and another spell: no wait", from, to)
		}
		if alone(g, 1, Input{Magic: from}); p.Magic != to {
			t.Errorf("%s changed back at once after two spells", to)
		}
		alone(g, 20*StepsPerSecond, Input{})
		if alone(g, 1, Input{Magic: from}); p.Magic != from {
			t.Errorf("%s never got back", from)
		}
	}
	for _, c := range []struct{ mana, seconds int }{{11, 20}, {9, 10}, {8, 5}, {5, 5}, {4, 0}} {
		for _, to := range []Magic{Gas, Slop} { // One of it goes on the spell.
			g, p, _ := duel(t, 40, Fire)
			p.OwnShield = 10
			p.Shield = c.mana
			alone(g, 1, Input{Cast: true})
			alone(g, 1, Input{Magic: to})
			if p.Magic != to || p.SwitchWait != c.seconds*StepsPerSecond {
				t.Errorf("to %s with %d mana: %s, %d steps to wait", to, c.mana, p.Magic, p.SwitchWait)
			}
		}
	}
	// A power's wait goes on.
	g, p, _ := duel(t, 40, Gas)
	alone(g, 1, Input{Power: true})
	alone(g, 60, Input{})
	if alone(g, 1, Input{Magic: Electric}); p.Flying() || p.PowerWait() < powerWait-1 {
		t.Errorf("changing cleared a power's wait: %d", p.PowerWait())
	}
	alone(g, 1, Input{Magic: Gas})
	if p.PowerWait() < powerWait-2 {
		t.Error("changing back did")
	}
}

func TestPowers(t *testing.T) {
	// Fire's speed is for 30 seconds, then 4 to wait.
	g, p, _ := duel(t, -40, Fire)
	alone(g, 1, Input{Power: true})
	alone(g, runSteps, Input{})
	if p.powerLeft != 0 || p.PowerWait() == 0 {
		t.Error("fire's speed didn't end")
	}
	// Gas: up, and staying there; then down with a bounce and no harm.
	g, p, _ = duel(t, 40, Fire)
	p.Magic = Gas
	alone(g, 1, Input{Power: true})
	alone(g, 60, Input{Jump: true})
	near(t, "a second's climb", p.Feet.Z, 10, .2)
	z := p.Feet.Z
	alone(g, 60, Input{})
	near(t, "staying up", p.Feet.Z, z, 1e-9)
	alone(g, powerSteps, Input{})
	if p.Flying() || p.Health != playerHealth {
		t.Errorf("after the flight: %+v", p)
	}
	// Electric: looking down at the floor ahead.
	g, p, _ = duel(t, -40, Fire)
	p.Magic = Electric
	alone(g, 5, Input{Power: true, Tilt: -Degrees(10)})
	if !p.CanLand || p.Feet != (Vec{}) {
		t.Fatalf("the landing wasn't shown first: %+v", p)
	}
	alone(g, 1, Input{})
	near(t, "a teleport", p.Feet.X, standEye/math.Tan(10*math.Pi/180), .2)
	if p.PowerWait() == 0 {
		t.Error("no wait after a teleport")
	}
	// Not through a wall.
	g = game(t, quiet(flat(Vec{}, Box(20, -50, 21, 50, 0, 60, grey))), 1)
	p = &g.Players[0]
	p.Magic, p.Face = Electric, Degrees(90)
	alone(g, 2, Input{Power: true})
	alone(g, 1, Input{})
	if p.Feet.X > 19 {
		t.Errorf("teleported through a wall to %+v", p.Feet)
	}
}

// E ends a flight at once: they go on as fast as they were, drop, and bounce half
// as high. Coming down with Shift lands without a bounce.
func TestDroppingOutOfFlight(t *testing.T) {
	g := game(t, plain(), 1)
	p := &g.Players[0]
	p.Magic = Gas
	alone(g, 1, Input{Power: true})
	alone(g, 120, Input{Jump: true})
	alone(g, 10, Input{Forward: 1})
	high := p.Feet.Z
	alone(g, 1, Input{Forward: 1, Power: true})
	if p.Flying() || p.PowerWait() > powerWait {
		t.Fatalf("still flying, or a longer wait: %d", p.PowerWait())
	}
	top, was := 0.0, p.Feet.Y
	for p.Bounces == 0 {
		alone(g, 1, Input{})
	}
	if p.Feet.Y-was < 10 {
		t.Errorf("only went on %.1f feet", p.Feet.Y-was)
	}
	for range 120 {
		alone(g, 1, Input{})
		top = max(top, p.Feet.Z)
	}
	near(t, "the bounce", top, high/2, .3)

	g = game(t, plain(), 1)
	p = &g.Players[0]
	p.Magic = Gas
	alone(g, 1, Input{Power: true})
	alone(g, 60, Input{Jump: true})
	alone(g, 90, Input{Duck: true})
	if !p.Grounded || p.Bounces > 0 || p.Flying() {
		t.Errorf("coming down gently: %+v", p.Feet)
	}
}

// A teleport into the open air puts them where they look, still moving, and they
// fall and bounce as ever.
func TestTeleportingIntoTheAir(t *testing.T) {
	g := game(t, plain(Box(-300, -300, 300, 300, 80, 82, grey)), 1)
	p := &g.Players[0]
	p.Magic, p.Tilt = Electric, Degrees(40)
	alone(g, 30, Input{Forward: 1, Run: true})
	alone(g, 5, Input{Forward: 1, Run: true, Power: true})
	if !p.CanLand || !p.InAir {
		t.Fatalf("it wasn't shown first: %+v", p)
	}
	to, going := p.Landing, p.Speed.Y
	alone(g, 1, Input{Forward: 1, Run: true})
	if d := p.Feet.sub(to).length(); d > 1 || p.Grounded || p.Speed.Y != going {
		t.Errorf("%.1f feet from where it showed, on the ground %v, going at %.1f", d, p.Grounded, p.Speed.Y)
	}
	high, bounced, top := p.Peak, false, 0.0
	if high < 40 {
		t.Errorf("only %.1f feet up", high)
	}
	for range 6 * StepsPerSecond {
		alone(g, 1, Input{})
		if bounced = bounced || p.Bounces > 0; bounced {
			top = max(top, p.Feet.Z)
		}
	}
	near(t, "the bounce", top, high/2, .5)
}

// Wherever they look from and to, a teleport never ends inside anything or
// outside the map, in the test room and in the same room with no roof.
func TestTeleportsEndSomewhereGood(t *testing.T) {
	room := TestRoom()
	open := room
	open.Solids = append(append([]Solid(nil), room.Solids[:4]...), room.Solids[5:]...)
	r := newDice(4)
	for name, m := range map[string]Map{"the room": room, "with no roof": open} {
		g := game(t, m, 1)
		p := &g.Players[0]
		air, land := 0, 0
		for range 4000 {
			p.Feet, p.Magic, p.Aiming = Vec{r.Float64() * 100, r.Float64() * 80, r.Float64() * 30}, Electric, false
			g.gather()
			if !g.fits(p, p.Feet.X, p.Feet.Y, p.Feet.Z, standHeight) {
				continue
			}
			p.Face, p.Tilt = Turn(r.IntN(65536)), Degrees(r.Float64()*170-85)
			at, ok, up := g.landing(p)
			if !ok {
				continue
			}
			if up {
				air++
			} else {
				land++
			}
			if !g.fits(p, at.X, at.Y, at.Z, standHeight) || at.X < 1 || at.X > 99 || at.Y < 1 || at.Y > 79 || at.Z < -6.1 || at.Z > 45.1 || at.sub(p.Feet).length() > teleportReach {
				t.Fatalf("%s: from %+v to %+v", name, p.Feet, at)
			}
			if !g.sees(p.eyeAt(), at.add(Vec{0, 0, standHeight / 2})) && !g.sees(p.eyeAt(), at.add(Vec{0, 0, .3})) {
				t.Fatalf("%s: through a wall, from %+v to %+v", name, p.Feet, at)
			}
		}
		if air < 200 || land < 200 {
			t.Errorf("%s: %d in the air and %d on the ground", name, air, land)
		}
	}
	// Not into a slop.
	g, p, o := duel(t, 12, Fire)
	p.Magic = Electric
	alone(g, 2, Input{Power: true})
	alone(g, 1, Input{})
	if d := p.Feet.sub(o.Feet); math.Hypot(d.X, d.Y) < 2*bodyRadius && math.Abs(d.Z) < standHeight {
		t.Errorf("teleported into a slop: %+v", d)
	}
}

func TestWallsThrowBackOnlyFiresSpeed(t *testing.T) {
	for _, quick := range []bool{false, true} {
		g := game(t, quiet(flat(Vec{}, Box(20, -50, 21, 50, 0, 60, grey))), 1)
		p := &g.Players[0]
		p.Face = Degrees(90)
		if quick {
			flatOut(g)
		}
		back := false
		for range 180 {
			alone(g, 1, Input{Forward: 1, Run: true})
			if p.Speed.X < -raceSprint*pingBack-.001 {
				t.Fatalf("thrown back at %.1f", -p.Speed.X)
			}
			if p.ping > 0 {
				back = true
			}
		}
		if back != quick || p.Health != playerHealth {
			t.Errorf("with fire's speed %v: thrown back %v", quick, back)
		}
	}
}

func TestPotions(t *testing.T) {
	g, p, _ := duel(t, 40, Fire)
	alone(g, 70, Input{DrinkHealth: true})
	if p.HealthPotions != 1 {
		t.Error("drank at full health")
	}
	p.Health, p.Shield = 3, 3
	alone(g, 1, Input{})
	alone(g, 30, Input{DrinkHealth: true})
	g.hurt(p, 1, 0, Fire, Vec{})
	alone(g, 60, Input{})
	if p.Health != 3 || p.HealthPotions != 1 {
		t.Errorf("a drink cut short: %d health, %d bottles", p.Health, p.HealthPotions)
	}
	alone(g, 62, Input{DrinkHealth: true})
	if p.Health != 7 || p.HealthPotions != 0 {
		t.Errorf("a drink: %d health, %d bottles", p.Health, p.HealthPotions)
	}
	p.Shield = 0
	alone(g, 62, Input{DrinkShield: true})
	if p.Shield < 4 || p.ShieldPotions != 1 {
		t.Errorf("a drink: %d shield, %d bottles", p.Shield, p.ShieldPotions)
	}
}

func TestDefendingAsSlop(t *testing.T) {
	g, p, o := duel(t, 10, Fire)
	p.arm(arcadeStats, playerHealth, playerShield, Slop)
	p.Health = 5
	alone(g, 1, Input{Guard: true})
	if p.Health != 6 || o.Health != 999 || p.PowerWait() == 0 {
		t.Errorf("the blast: %d health, slop %d", p.Health, o.Health)
	}
}

// TestTheSlopFights leaves a player standing still in the test room: the slop
// comes, and the go ends. Then one who fights back should mostly win.
func TestTheSlopFights(t *testing.T) {
	t.Parallel()
	g := game(t, TestRoom(), 1)
	n := 0
	for ; !g.Over && n < 120*StepsPerSecond; n++ {
		g.Step(nil)
	}
	if !g.Over {
		c := g.Creatures[0]
		t.Fatalf("still going after two minutes: player %d health, slop at %+v awake %v", g.Players[0].Health, c.Feet, c.awake)
	}
	t.Logf("standing still lasts %d seconds", n/StepsPerSecond)

	won := 0
	for seed := range int64(20) {
		g, err := NewGame(Only(TestRoom()), seed, 1)
		if err != nil {
			t.Fatal(err)
		}
		p := &g.Players[0]
		for n := 0; !g.Over && len(g.Creatures) > 0 && n < 60*StepsPerSecond; n++ {
			o := g.Creatures[0].Feet
			d := o.sub(p.Feet)
			in := Input{Look: Turn(math.Atan2(d.X, d.Y)/(2*math.Pi)*float64(fullTurn)) - p.Face, Tilt: Turn(math.Atan2(d.Z-2.5, math.Hypot(d.X, d.Y))/(2*math.Pi)*float64(fullTurn)) - p.Tilt}
			if near := d.length() < p.Reach; near {
				in.Swing = n%2 == 0
			} else if p.Shield > 3 {
				in.Cast = n%2 == 0
			}
			g.Step([]Input{in})
		}
		if !g.Over && g.Beaten == 1 {
			won++
		}
	}
	t.Logf("%d of 20 fights won", won)
	if won < 14 {
		t.Errorf("only %d of 20 fights won", won)
	}
}

// TestTheSlopGoesRoundThePit puts the player across the room, with the pit
// between them and the slop, which can't jump out of it.
func TestTheSlopGoesRoundThePit(t *testing.T) {
	g := game(t, TestRoom(), 1)
	c := &g.Creatures[0].Fighter
	c.Feet, g.Players[0].Feet = Vec{32, 37, 0}, Vec{94, 48, 0}
	for range 15 * StepsPerSecond {
		g.Step(nil)
		if c.Feet.Z < -1 {
			t.Fatalf("it went into the pit at %+v", c.Feet)
		}
		if c.Feet.sub(g.Players[0].Feet).length() < 5 {
			return
		}
	}
	t.Errorf("after 15 seconds it had only got to %+v", c.Feet)
}

// A spell always leaves its caster behind at the same rate, however fast they
// go. It once flew at 50 feet a second whatever they did, and somebody racing at
// 60 overtook it.
func TestNobodyOvertakesTheirOwnSpell(t *testing.T) {
	t.Parallel()
	for m := Fire; m <= Slop; m++ {
		for _, racing := range []bool{false, true} {
			g := game(t, plain(), 1)
			p := &g.Players[0]
			p.Feet.Y = -300
			if racing {
				flatOut(g)
				alone(g, 90, Input{Forward: 1, Run: true})
			}
			alone(g, 5, Input{Forward: 1, Run: true})
			p.Magic = m // The race carries on for a while on its own speed.
			going := p.Speed.Y
			alone(g, 1, Input{Forward: 1, Run: true, Cast: true})
			if m == Fire && racing && going < 59 {
				t.Fatalf("only going at %.1f", going)
			}
			for n := 1; n <= 45 && len(g.shots) > 0; n++ {
				ahead := g.shots[0].at.Y - p.Feet.Y
				if want := flights[m].speed * dt * float64(n); racing && m == Fire && math.Abs(ahead-want) > 1.5 || ahead < 0 {
					t.Errorf("%s, racing %v: %.1f feet ahead after %d steps, not %.1f", m, racing, ahead, n, want)
					break
				}
				alone(g, 1, Input{Forward: 1, Run: true})
			}
		}
	}
}
