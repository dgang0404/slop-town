// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Magic is a kind of magic. Whoever has one in hand is that kind themselves.
type Magic int8

// The six kinds, in the order of their keys.
const (
	NoMagic Magic = iota
	Fire
	Water
	Ice
	Electric
	Gas
	Slop
	kindsOfMagic
)

var magicNames = [kindsOfMagic]string{"", "Fire", "Water", "Ice", "Electric", "Gas", "Slop"}

func (m Magic) String() string { return magicNames[m] }

// beats is the ring: ice freezes water, water drowns fire, fire blows up gas,
// gas smothers electric, and electric shatters ice. Slop is outside it.
func (m Magic) beats(o Magic) bool {
	return m == Ice && o == Water || m == Water && o == Fire || m == Fire && o == Gas || m == Gas && o == Electric || m == Electric && o == Ice
}

// Stats are the four stats and two skills everyone fights by.
type Stats struct{ Strength, Intellect, Coordination, Perception, Fighting, Magic int }

// The rules' numbers, from docs/plans/mods.md under the headings named.
const (
	playerHealth  = 10 // "Starting health": the arcade.
	playerShield  = 10
	healthPotions = 1 // The owner, 27 December 2026.
	shieldPotions = 2
	potionGives   = 4   // "Bottles and supplies": a standard bottle.
	drinkSteps    = 1   // In seconds, as are those below until made steps.
	giftShield    = 3   // "Powers and supplies": water and ice.
	spellCost     = 1   // "Attack speed and mana".
	attackEvery   = 60  // Steps: one attack a second.
	hurtDelay     = 180 // Steps before mana returns after a hit: 3 seconds.
	castPause     = 60  // Steps recovery waits after a spell.
	powerSteps    = 20 * StepsPerSecond
	runSteps      = 30 * StepsPerSecond // Fire's speed, in its first gear. Ours.
	flatOutUses   = 3                   // And this many times as fast in its second. Ours.
	footNear      = 4.0                 // Look at a wall lower than this and a teleport goes to its foot. Ours.
	powerWait     = 4 * StepsPerSecond
	teleportReach = 100.0
	climbSpeed    = 10.0 // "Movement and melee in both views".
	dodgeReach    = 6.0
	dodgeWait     = 2 * StepsPerSecond
	fistReach     = 3.0
	heavySteps    = StepsPerSecond / 2
	heavyMiss     = 2 // What a heavy blow gives up in accuracy.
	guardBonus    = 3 // "One attack in turns and in first person".
	swordBonus    = 2 // "Blocking with a sword".
	coverBonus    = 2
	flankBonus    = 2
	aimBonus      = 2
	blastGives    = 1
	effectSteps   = 3 * StepsPerSecond // "Powers and supplies": a chill or a soaking.
)

// The numbers the plan doesn't give. Ours, to change after playing it.
const (
	dodgeSteps = 15                 // A dodge takes a quarter of a second.
	swingWidth = Turn(65536 / 8)    // A blow lands up to 45 degrees either side.
	frontWidth = Turn(65536 / 6)    // Beyond 60 degrees either side is a flank.
	centralHit = bodyRadius / 3     // A shot this near the middle is well aimed.
	soakPart   = 3                  // A soaking takes a quarter off recovery, in quarters.
	dryFor     = StepsPerSecond / 2 // How long it shows that the shield's spent.
	swingSteps = 12                 // How long a blow is shown for.
	hurtSteps  = StepsPerSecond / 2 // How long the marks of a hit last.
	quickBlast = StepsPerSecond     // The wait between blasts when there's none by the rules.
	manaUnit   = 4 * 2 * StepsPerSecond
)

// arcadeStats are everyone's in the arcade: the plan's untrained fighter, with
// 5 in everything, who hits for 4.
var arcadeStats = Stats{Strength: 5, Intellect: 5, Coordination: 5, Perception: 5}

func upTo(level int, at ...int) int {
	n := 0
	for _, l := range at {
		if level >= l {
			n++
		}
	}
	return n
}

func damageOf(stat, skill int) int { return 2 + (stat-1)/2 + upTo(skill, 1, 4, 7, 10) }

// Combat is a fighter's side of the fight. Times are in steps.
type Combat struct {
	ID        int  // Different for everyone in a go.
	Slop      bool // One of the slops, and not a player.
	Grade     int  // A slop's, from 1 to 5.
	Stats     Stats
	Magic     Magic
	Health    int
	Shield    int // The shield is the mana too.
	MaxHealth int
	OwnShield int // The most shield before water's and ice's gift.
	Reach     float64
	Weapon    Weapon

	HealthPotions, ShieldPotions int

	attackWait int  // Before the next spell or blow.
	SwitchWait int  // It holds back only whoever has fired since they last changed.
	steady     bool // It casts at a slop's rate, and not a player's.
	Dry        int  // Counts down after the last of the shield is spent, or there's none to cast with.
	fired      bool // A spell, with the magic in hand.
	kept       int  // The mana they had when they turned to slop.
	powerWait  int  // In quarters of a step, since a soaking slows it.
	powerLeft  int
	FlatOut    bool // Fire's second gear.
	hurtWait   int
	castWait   int
	recovered  int
	dodging    int
	dodgeWait  int
	Drinking   int   // Steps left of a drink.
	drink      Magic // Slop for health, any other for shield.
	Held       int   // How long a blow has been held ready.
	again      int   // Steps that a press for another quick punch still counts.
	Left       bool  // The next punch is with the left hand.
	Swung      int   // Counts down after a blow, to show it.
	Heavy      bool  // The last blow was a heavy one.
	Guarding   bool
	Chilled    int
	Soaked     int
	// Landing is where a teleport would go, and CanLand whether it may.
	Aiming, CanLand bool
	InAir           bool // The landing is in the open air.
	Landing         Vec
	// HurtShield and HurtHealth fade after a hit from in front, the right,
	// behind and the left.
	HurtShield, HurtHealth [4]int
	Struck                 int // Counts down after being hit.
	Unseen                 int // And after striking someone who hadn't noticed them.
}

func (p *Fighter) arm(s Stats, health, shield int, m Magic) {
	p.Stats, p.Magic = s, m
	p.Health, p.MaxHealth, p.OwnShield = health, health, shield
	p.Shield = p.MaxShield()
	p.Reach = fistReach
}

// MaxShield is the most shield they can have with the magic in hand.
func (p *Fighter) MaxShield() int {
	switch p.Magic {
	case Slop:
		return 0
	case Water, Ice:
		return p.OwnShield + giftShield
	}
	return p.OwnShield
}

// low says whether mana is at or below so many hundredths.
// empty says whether there's no shield left to cast with. Slop needs none.
func (p *Fighter) empty() bool { return p.Magic != Slop && p.Shield < spellCost }

func (p *Fighter) low(hundredths int) bool { return p.Shield*100 <= p.MaxShield()*hundredths }

// Flying says whether gas is holding them up.
func (p *Fighter) Flying() bool { return p.Magic == Gas && p.powerLeft > 0 }

// PowerLeft is how many steps the power still lasts, as it's being used.
func (p *Fighter) PowerLeft() int {
	if p.racing() && p.FlatOut {
		return p.powerLeft / flatOutUses
	}
	return p.powerLeft
}

// PowerWait is how many steps there are before the next use of a power.
func (p *Fighter) PowerWait() int { return (p.powerWait + 3) / 4 }

// high is how far up they can be hit.
func (p *Fighter) high() float64 {
	if p.Height < p.Stand {
		return p.Height
	}
	return p.Tall
}

func (p *Fighter) eyeAt() Vec { return Vec{p.Feet.X, p.Feet.Y, p.Feet.Z + p.Eye} }

func (p *Fighter) aim() Vec {
	sf, cf := p.Face.sincos()
	st, ct := p.Tilt.sincos()
	return Vec{sf * ct, cf * ct, st}
}

func down(t *int) {
	if *t > 0 {
		*t--
	}
}

// fight is everything a fighter does with a step but move.
func (g *Game) fight(p *Fighter, in Input) {
	for _, t := range []*int{&p.attackWait, &p.Dry, &p.SwitchWait, &p.hurtWait, &p.castWait, &p.dodgeWait, &p.Swung, &p.Chilled, &p.Struck, &p.Unseen, &p.thud} {
		down(t)
	}
	for i := range 4 {
		down(&p.HurtShield[i])
		down(&p.HurtHealth[i])
	}
	quarters := 4
	if p.Soaked > 0 {
		quarters = soakPart
		p.Soaked--
	}
	p.powerWait = max(0, p.powerWait-quarters)
	if p.powerLeft > 0 {
		if p.powerLeft--; p.racing() && p.FlatOut {
			p.powerLeft = max(0, p.powerLeft-flatOutUses+1)
		}
		if p.powerLeft == 0 {
			p.endPower(false)
		}
	}
	if in.LetGo {
		p.Held, p.Aiming = 0, false
	}
	g.recover(p, quarters)
	g.switchMagic(p, in)

	// A drink takes a second, and nothing else can be done with the hands.
	if p.Drinking > 0 {
		if p.Drinking--; p.Drinking == 0 {
			if p.drink == Slop {
				p.HealthPotions--
				p.Health = min(p.MaxHealth, p.Health+potionGives)
			} else {
				p.ShieldPotions--
				p.Shield = min(p.MaxShield(), p.Shield+potionGives)
			}
		}
	} else if p.Held == 0 {
		if in.DrinkHealth && !p.last.DrinkHealth && p.HealthPotions > 0 && p.Health < p.MaxHealth {
			p.Drinking, p.drink = drinkSteps*StepsPerSecond, Slop
		} else if in.DrinkShield && !p.last.DrinkShield && p.ShieldPotions > 0 && p.Shield < p.MaxShield() {
			p.Drinking, p.drink = drinkSteps*StepsPerSecond, NoMagic
		}
	}

	busy := p.Drinking > 0
	if arms[p.Weapon].quick {
		// Quick hands go on for as long as the button's held, or for each press, and
		// ready no heavy blow. A press a little too soon is kept.
		if down(&p.again); in.Swing && !p.last.Swing {
			p.again = arms[p.Weapon].every
		}
		if (in.Swing || p.again > 0) && !busy && !in.Guard && (!in.Cast || p.empty()) && p.attackWait == 0 {
			g.strike(p)
			p.again, p.Left = 0, !p.Left
		}
		in.Swing = false
	}
	// A blow is readied while it's held and struck when it's let go. Guarding
	// waits for it.
	if in.Swing && !busy && (p.Held > 0 || !p.Guarding && !p.last.Swing && p.attackWait == 0) {
		p.Held++
	} else if p.Held > 0 {
		if !busy {
			g.strike(p)
		}
		p.Held = 0
	}
	p.Guarding = in.Guard && !busy && p.Held == 0
	if p.Guarding && p.Magic == Slop && p.powerWait == 0 {
		g.blast(p)
	}
	// Holding the button goes on casting, down to the last of the shield. Nothing
	// is kept back, and it's made plain when there's none left.
	if in.Cast && !busy && !p.Guarding && p.Held == 0 {
		if p.empty() {
			if !p.last.Cast {
				p.Dry = dryFor
			}
		} else if p.attackWait == 0 {
			if g.cast(p); p.empty() {
				p.Dry = dryFor
			}
		}
	}
	g.usePower(p, in)

	if in.Dodge && !p.last.Dodge && p.dodgeWait == 0 && p.Grounded && math.Hypot(p.Speed.X, p.Speed.Y) < dodgeReach/(dodgeSteps*dt) && (in.Forward != 0 || in.Side != 0) {
		f, s := float64(sign(in.Forward)), float64(sign(in.Side))
		sin, cos := p.Face.sincos()
		k := dodgeReach / (dodgeSteps * dt) / math.Sqrt(f*f+s*s)
		p.Speed.X, p.Speed.Y = (sin*f+cos*s)*k, (cos*f-sin*s)*k
		// One more, since the move that ends it doesn't count.
		p.dodging, p.dodgeWait, p.ping = dodgeSteps+1, dodgeWait, 0
	}
}

// recover brings mana back: 1 every 2 seconds, or every second while guarding.
func (g *Game) recover(p *Fighter, quarters int) {
	if p.hurtWait > 0 || p.Shield >= p.MaxShield() {
		p.recovered = 0
		return
	}
	if p.castWait > 0 {
		return
	}
	if p.Guarding {
		quarters *= 2
	}
	if p.recovered += quarters; p.recovered >= manaUnit {
		p.recovered = 0
		p.Shield++
	}
}

// switchMagic changes the magic in hand. It's free for whoever hasn't thrown a
// spell since they last changed ("if you don't shoot anything you shouldn't get
// a penalty switching", the owner, 27 December 2026). After a spell it starts a
// wait, by how much mana there was, and that holds back the change after it, once
// another spell has been thrown. Slop goes by the same rule as the rest: the
// mana it can't use is kept for when it's left, no more and no less.
func (g *Game) switchMagic(p *Fighter, in Input) {
	to := in.Magic
	if to == p.last.Magic {
		to = NoMagic
	}
	if in.Next && !p.last.Next {
		to = p.Magic%Slop + 1 // Through all six, and round again.
	}
	if p.Slop || to <= NoMagic || to >= kindsOfMagic || to == p.Magic || p.ChangeWait() > 0 {
		return
	}
	if p.powerLeft > 0 {
		p.endPower(true)
	}
	p.Aiming = false
	if p.Magic == Slop {
		p.Shield = p.kept
	}
	had, most := p.Shield, max(p.MaxShield(), p.OwnShield)
	p.Magic = to
	if p.fired {
		p.SwitchWait = 0
		switch {
		case had >= most:
			p.SwitchWait = 20 * StepsPerSecond
		case had*100 >= most*75:
			p.SwitchWait = 10 * StepsPerSecond
		case had*100 >= most*40:
			p.SwitchWait = 5 * StepsPerSecond
		}
	}
	p.fired = false
	if to == Slop {
		p.kept = had
	}
	p.Shield = min(p.Shield, p.MaxShield())
	p.recovered = 0
}

// ChangeWait is how many steps there are before the magic can be changed.
func (p *Fighter) ChangeWait() int {
	if !p.fired {
		return 0
	}
	return p.SwitchWait
}

// endPower ends a power and starts the wait for the next. Low mana lets them
// off the wait, unless they cut the power short by changing magic.
func (p *Fighter) endPower(cut bool) {
	p.powerLeft, p.FlatOut = 0, false
	if cut || !p.low(30) {
		p.powerWait = 4 * powerWait
	}
}

// usePower is fire's speed, gas's flight and electric's teleport.
func (g *Game) usePower(p *Fighter, in Input) {
	pressed := in.Power && !p.last.Power
	switch p.Magic {
	case Fire, Gas:
		switch {
		case !pressed:
		case p.racing(): // Up a gear, or back down to stretch out what's left.
			p.FlatOut = !p.FlatOut
		case p.Flying(): // Down they drop, going on as fast as they were, to bounce.
			p.endPower(false)
		case p.powerWait > 0:
		case p.Magic == Fire:
			p.powerLeft = runSteps
		default:
			p.powerLeft = powerSteps
			p.Grounded, p.Speed.Z, p.Peak, p.ping = false, 0, p.Feet.Z, 0
		}
	case Electric:
		if in.Power && p.powerWait == 0 && (pressed || p.Aiming) {
			p.Aiming = true
			p.Landing, p.CanLand, p.InAir = g.landing(p)
		} else if p.Aiming {
			p.Aiming = false
			if p.Landing, p.CanLand, p.InAir = g.landing(p); p.CanLand {
				g.show(sight{what: sightTeleport, magic: Electric, at: p.Feet.add(Vec{0, 0, 3})})
				p.Feet, p.Peak, p.Grounded, p.Bounces, p.dodging = p.Landing, p.Landing.Z, !p.InAir, 0, 0
				if !p.InAir { // In the air they go on as fast as they were.
					p.Speed, p.ping = Vec{}, 0
				}
				g.show(sight{what: sightTeleport, magic: Electric, at: p.Feet.add(Vec{0, 0, 3})})
				p.endPower(false)
			}
		}
	}
}

// landing works out where a teleport would go: the floor looked at, the ledge
// at the top of a wall looked at just below its edge, or the foot of it if it's
// looked at low down. Anywhere else it's the open air ("the player should be
// able to teleport into the air", the owner, 27 December 2026), and it says so.
func (g *Game) landing(p *Fighter) (at Vec, ok, air bool) {
	eye := p.eyeAt()
	end := eye.add(p.aim().scale(teleportReach + standEye))
	t, n, on := g.ray(eye, end, 0)
	hit := eye.toward(end, t)
	var tries []Vec
	if on == nil {
		t = teleportReach / (teleportReach + standEye)
	} else if n.Z > .5 {
		tries = append(tries, hit, g.eased(hit))
	} else if n.Z > -.5 {
		in := Vec{hit.X - n.X*bodyRadius, hit.Y - n.Y*bodyRadius, 0}
		if top := on.topAt(in.X, in.Y); top-hit.Z < jumpHeight && g.within(in) != nil {
			tries = append(tries, Vec{in.X, in.Y, top})
		}
		out := Vec{hit.X + n.X*(bodyRadius+.05), hit.Y + n.Y*(bodyRadius+.05), hit.Z}
		if down, _, _ := g.ray(out, out.sub(Vec{0, 0, teleportReach}), 0); down*teleportReach < footNear {
			out.Z -= down * teleportReach
			tries = append(tries, out)
		}
	}
	for _, v := range tries {
		v.Z += hair / 2
		if v.sub(p.Feet).length() <= teleportReach && g.fits(p, v.X, v.Y, v.Z, standHeight) && g.sees(eye, v.add(Vec{0, 0, .3})) {
			return v, true, false
		}
	}
	// The open air: as far along as there's room for all of them.
	long := end.sub(eye).length()
	for far := t * long; far > 2*bodyRadius; far -= .5 {
		v := eye.add(p.aim().scale(far))
		v.Z -= standHeight / 2
		if v.sub(p.Feet).length() <= teleportReach && g.openAir(p, v) {
			return v, true, true
		}
	}
	return hit, false, false
}

// openAir says whether somebody can appear at a place off the ground: with room
// round them, over ground that belongs to the map and isn't its outer wall, and
// no higher than the highest thing there, so that nobody goes over the edge of a
// place without a roof.
func (g *Game) openAir(p *Fighter, v Vec) bool {
	w := g.within(v)
	if w == nil || v.Z <= w.lowest || v.Z >= w.highest-standHeight || !g.fits(p, v.X, v.Y, v.Z, standHeight) {
		return false
	}
	_, _, on := g.ray(v, Vec{v.X, v.Y, w.lowest - 1}, 0)
	return on != nil
}

// within finds the area a place is in, leaving out the outer walls.
func (g *Game) within(v Vec) *World {
	const edge = 3
	for _, l := range g.ground {
		if w := l.world; v.X > w.x0+edge && v.X < w.x1-edge && v.Y > w.y0+edge && v.Y < w.y1-edge {
			return w
		}
	}
	return nil
}

// eased moves a place on the floor clear of any wall it's too close to.
func (g *Game) eased(v Vec) Vec {
	f := Fighter{Feet: v, Height: standHeight, Grounded: true}
	for range 4 {
		nx, ny, deep, _ := g.deepest(&f, v.X, v.Y)
		if deep <= 0 {
			break
		}
		v.X, v.Y = v.X+nx*(deep+1e-6), v.Y+ny*(deep+1e-6)
	}
	f.Feet = v
	if z, _ := g.floor(&f, stepUp); !math.IsInf(z, -1) && v.Z-z < stepUp {
		v.Z = z
	}
	return v
}

// roll is one seeded roll of a twenty-sided die.
func (g *Game) roll() int { return 1 + g.dice.IntN(20) }

// quality is how well an attack landed, in halves of a clean hit.
type quality int

const (
	missed quality = 0
	glance quality = 1
	clean  quality = 2
	double quality = 4
)

// judge rolls an attack against a defence.
func judge(roll, bonus, defence int) quality {
	over := roll + bonus - defence
	switch {
	case roll == 1:
		return missed
	case roll == 20 || over >= 10:
		return double
	case over < 0:
		return missed
	case over <= 2:
		return glance
	}
	return clean
}

func (p *Fighter) toHit(skill int) int { return p.Stats.Coordination/2 + upTo(skill, 2, 5, 8) }

func (p *Fighter) defence(skill int) int {
	d := 8 + (p.Stats.Coordination+p.Stats.Perception)/4 + upTo(skill, 3, 6, 9)
	return d + p.guard()
}

func (p *Fighter) guard() int {
	if p.Guarding {
		return guardBonus
	}
	return 0
}

// bearing is which way something lies from a fighter: 0 dead ahead, up to half a
// turn either side.
func (p *Fighter) bearing(from Vec) Turn {
	a := Turn(math.Round(math.Atan2(from.X-p.Feet.X, from.Y-p.Feet.Y)/(2*math.Pi)*float64(fullTurn))) - p.Face
	return (a+fullTurn/2)&(fullTurn-1) - fullTurn/2
}

func within(a, most Turn) bool { return a >= -most && a <= most }

// strike lands a blow on whoever is in reach and nearest the middle of the view.
func (g *Game) strike(p *Fighter) {
	p.Heavy = p.Held >= heavySteps
	p.attackWait, p.Swung = p.chilled(arms[p.Weapon].every), swingSteps
	var best *Fighter
	var off Turn
	for _, o := range g.bodies {
		if o == p || o.Slop == p.Slop || o.Health <= 0 || o.Feet.sub(p.Feet).length() > p.Reach+o.Girth-bodyRadius {
			continue
		}
		b := p.bearing(o.Feet)
		if b < 0 {
			b = -b
		}
		if b <= swingWidth && (best == nil || b < off) && g.sees(p.eyeAt(), o.eyeAt()) {
			best, off = o, b
		}
	}
	if best == nil {
		return
	}
	bonus, defence := p.toHit(p.Stats.Fighting), best.defence(best.Stats.Fighting)
	if p.Heavy {
		bonus += arms[p.Weapon].surer - heavyMiss
	}
	unseen := p.Sneaking() && g.unnoticed(best, g.Steps)
	if unseen {
		defence -= best.guard()
		p.Unseen = hurtSteps * 3
	}
	if front := within(best.bearing(p.Feet), frontWidth); !front || unseen {
		bonus += flankBonus
	} else if best.Guarding && arms[best.Weapon].guards {
		defence += swordBonus
	}
	q := judge(g.roll(), bonus, defence)
	damage := damageOf(p.Stats.Strength, p.Stats.Fighting) + arms[p.Weapon].damage
	if arms[p.Weapon].quick { // Half as hard with the right hand, and a little less with the left.
		if damage /= 2; p.Left {
			damage--
		}
		damage = max(1, damage)
	}
	damage *= int(q)
	if p.Heavy {
		damage = damage * 3 / 2
	}
	if unseen {
		damage = damage * unseenHarder / 2
	}
	at := best.Feet.add(Vec{0, 0, best.high() * .6})
	if damage /= 2; damage == 0 && q == glance && arms[p.Weapon].quick {
		damage = 1
	}
	if damage == 0 {
		g.show(sight{what: sightMiss, magic: best.Magic, at: at})
		return
	}
	g.show(sight{what: sightBlow, magic: best.Magic, at: at})
	g.hurt(best, damage, 0, NoMagic, p.Feet)
}

// chilled is a wait between attacks, a quarter slower under a chill.
func (p *Fighter) chilled(wait int) int {
	if p.Chilled > 0 {
		return wait * 4 / 3
	}
	return wait
}

// hurt takes damage off the shield first and then health, where the ring counts
// for a spell. Before is what the same spell has already taken from health, so
// that a spell in many parts is only rounded once. It gives how much reached
// health before the ring and after.
func (g *Game) hurt(o *Fighter, damage, before int, m Magic, from Vec) (raw, lost int) {
	if damage <= 0 || o.Health <= 0 {
		return 0, 0
	}
	side := int((o.bearing(from)+fullTurn+fullTurn/8)&(fullTurn-1)) / int(quarterTurn)
	took := min(o.Shield, damage)
	o.Shield -= took
	if took > 0 {
		o.HurtShield[side] = hurtSteps
	}
	raw = damage - took
	if raw > 0 {
		lost = ring(before+raw, m, o.Magic) - ring(before, m, o.Magic)
		if lost > 0 {
			o.HurtHealth[side] = hurtSteps
		}
		o.Health = max(0, o.Health-lost)
	}
	o.hurtWait, o.recovered, o.Struck = hurtDelay, 0, hurtSteps
	o.Drinking = 0 // The bottle is kept.
	if o.Health == 0 {
		g.burst(o)
	}
	return raw, lost
}

// ring is what damage does to the health of a kind of magic.
func ring(damage int, m, on Magic) int {
	if damage == 0 {
		return 0
	}
	quarters := 4
	switch {
	case m == NoMagic || m == Slop:
	case m == on:
		quarters = 1
	case m.beats(on):
		quarters = 6
	case on.beats(m):
		quarters = 2
	}
	return max(1, damage*quarters/4)
}

// burst is the end of someone's fight. Slops burst into slop; a player just
// drops out.
func (g *Game) burst(o *Fighter) {
	g.show(sight{what: sightBurst, magic: o.Magic, at: o.Feet.add(Vec{0, 0, o.high() / 2})})
	if o.Slop {
		g.Beaten++
		g.points += slopPoints << (o.Grade - 1)
		g.loseHeart(o)
		return
	}
	g.Over = true
	for i := range g.Players {
		if g.Players[i].Health > 0 {
			g.Over = false
		}
	}
}

// blastReach is how far defending as slop reaches all round, in feet. It was 15
// in docs/plans/mods.md, and the owner asked for it bigger (27 December 2026).
var blastReach = 25.0

// slopHeals is how much more each of slop's heals gives than in
// docs/plans/mods.md: defending gives 1, and a slop shot on somebody of slop
// gives 1 more than its harm. Three more was tried, and made slop fire slower than
// the rest to stay even (docs/plans/arcade-underslop.md).
var slopHeals = 0

// blast is what defending as slop lets out: a little healing for every slop
// type near, the one who made it too, and a little hurt for everyone else.
func (g *Game) blast(p *Fighter) {
	p.powerWait = 4 * powerWait
	if p.Health*10 <= p.MaxHealth {
		p.powerWait = 4 * quickBlast
	}
	middle := p.Feet.add(Vec{0, 0, p.Height / 2})
	g.show(sight{what: sightBlast, magic: Slop, at: p.Feet.add(Vec{0, 0, .5})})
	for _, o := range g.bodies {
		if o.Health <= 0 {
			continue
		}
		there := o.Feet.add(Vec{0, 0, o.high() / 2})
		if o != p && (there.sub(middle).length() > blastReach || !g.sees(middle, there)) {
			continue
		}
		if o.Magic == Slop {
			o.Health = min(o.MaxHealth, o.Health+blastGives+slopHeals)
		} else {
			g.hurt(o, blastGives, 0, Slop, p.Feet)
		}
	}
}
