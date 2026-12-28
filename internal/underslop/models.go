// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	_ "embed"
	"encoding/binary"
	"math"
)

// The shapes of the slops are Quaternius's free models, listed in
// models/SOURCES.txt and turned into models.bin by models/convert. A model's
// height is 1; places are ahead, to the right and up, from the middle of its
// feet. Each goes to the graphics chip once, and after that only where each slop
// is and how it's moving.

//go:embed models/models.bin
var modelFile []byte

// form is one of the models, in the order of names in models/convert.
type form int

const (
	alien form = iota
	smallBat
	bee
	chicken
	crab
	tentacles
	deer
	demon
	ghost
	panda
	penguin
	pig
	skull
	hornedDragon
	yeti
	dragon
	skeleton
	slime
	cat
	hornedAlien
	spikyMushroom
	orc
	armedAlien
	greenBlob
	littleMushroom
	alpaking
	mushroomKing
	wizard
	spikyBlob
	glub
	forms // How many are in the file.
)

const (
	shield = forms + iota // Made here (see shieldModel).
	shapes
)

// tone is what a face of a model is.
type tone uint8

const (
	toneBody tone = iota
	toneDark
	tonePale
	toneEye
	tonePupil
)

// Corner is one of the three corners of a model's face, as the graphics chip
// wants it: its place, the way the skin faces there, what it is, the way its own
// face faces, and how light it is.
type Corner struct {
	X, Y, Z float32
	Out     [3]int8
	Tone    tone
	Face    [3]int8
	Shade   uint8 // In hundredths.
}

// Models is how many there are: each as it is, and then each again in fewer faces
// for far away.
const Models = 2 * int(shapes)

// Model is all the corners of one of them, three to a face.
func Model(n int) []Corner { return models[n] }

const (
	farModel = 70.0 // How far off, in feet, a slop has fewer faces. Ours, for speed.
	farCells = 10.0 // They're made by moving corners together, so many to its height,
	farFaces = 1000 // or fewer if that leaves more faces than this.
)

var models = readModels(modelFile)

func readModels(data []byte) (all [Models][]Corner) {
	for n := range int(forms) {
		places, faces := int(binary.LittleEndian.Uint16(data)), int(binary.LittleEndian.Uint16(data[2:]))
		data = data[4:]
		at := data
		data = data[places*9:]
		all[n] = make([]Corner, 0, faces*3)
		for range faces {
			var c [3]Corner
			for k := range c {
				p := at[9*int(binary.LittleEndian.Uint16(data[2*k:])):]
				size := func(i int) float32 { return float32(int16(binary.LittleEndian.Uint16(p[2*i:]))) / 16384 }
				c[k] = Corner{X: size(0), Y: size(1), Z: size(2), Out: [3]int8{int8(p[6]), int8(p[7]), int8(p[8])}, Tone: tone(data[6]), Shade: data[7] / 2}
			}
			// This way round is anticlockwise from outside, and ahead, right and up are
			// left-handed, so it's the other way about from usual.
			u, v := c[1].at().sub(c[0].at()), c[2].at().sub(c[0].at())
			f := cross(v, u)
			f = f.scale(127 / max(f.length(), 1e-12))
			for k := range c {
				c[k].Face = [3]int8{int8(f.X), int8(f.Y), int8(f.Z)}
			}
			all[n] = append(all[n], c[0], c[1], c[2])
			data = data[8:]
		}
		far := simpler(all[n], farCells)
		for cells := farCells - 1; len(far) > 3*farFaces; cells-- {
			far = simpler(all[n], cells)
		}
		all[n+int(shapes)] = far
	}
	all[shield] = shieldModel()
	all[shield+shapes] = all[shield]
	return all
}

// simpler moves all the corners in each small box of a model to one place, and
// leaves out the faces that shrink to nothing. Eyes keep more of their shape.
func simpler(from []Corner, most float64) (out []Corner) {
	type box struct {
		x, y, z int
		eye     bool
	}
	type middle struct {
		at  Vec
		out Vec
		n   float64
	}
	in := func(c *Corner) box {
		cells, eye := most, c.Tone >= toneEye
		if eye {
			cells *= 2
		}
		f := func(v float32) int { return int(math.Floor(float64(v) * cells)) }
		return box{f(c.X), f(c.Y), f(c.Z), eye}
	}
	boxes := map[box]middle{}
	for i := range from {
		c := &from[i]
		b := boxes[in(c)]
		b.at, b.out, b.n = b.at.add(c.at()), b.out.add(Vec{float64(c.Out[0]), float64(c.Out[1]), float64(c.Out[2])}), b.n+1
		boxes[in(c)] = b
	}
	for i := 0; i < len(from); i += 3 {
		face := [3]Corner(from[i : i+3])
		a, b, c := in(&face[0]), in(&face[1]), in(&face[2])
		if a == b || b == c || a == c {
			continue
		}
		for k, at := range [3]box{a, b, c} {
			m := boxes[at]
			p, o := m.at.scale(1/m.n), m.out.scale(127/max(m.out.length(), 1e-9))
			face[k].X, face[k].Y, face[k].Z = float32(p.X), float32(p.Y), float32(p.Z)
			face[k].Out = [3]int8{int8(o.X), int8(o.Y), int8(o.Z)}
		}
		out = append(out, face[:]...)
	}
	return out
}

func (c *Corner) at() Vec { return Vec{float64(c.X), float64(c.Y), float64(c.Z)} }

// Pose is where a slop's model stands and how it's moving, for one picture. The
// page reads it straight from memory, so everything in it is 4 bytes.
type Pose struct {
	Model int32
	// Turn takes a place in the model to one measured from the eye: three rows of
	// how much of ahead, right and up, and how far to add.
	Turn [12]float32
	// Flap lifts what's further out to the side than Wing, by so much for each foot.
	Flap, Wing float32
	Colour     [3]float32
	Lit        float32 // 1 while it flashes from a hit.
}

// place is where a corner of its model goes, as the graphics chip works it out.
func (p *Pose) place(c *Corner) Vec {
	x, y, z := float64(c.X), float64(c.Y), float64(c.Z)
	z += float64(p.Flap) * max(0, math.Abs(y)-float64(p.Wing))
	var v [3]float64
	for i := range v {
		v[i] = float64(p.Turn[i*4])*x + float64(p.Turn[i*4+1])*y + float64(p.Turn[i*4+2])*z + float64(p.Turn[i*4+3])
	}
	return Vec{v[0], v[1], v[2]}
}

// pose works out how a slop stands: nobody ever keeps quite still.
func pose(c *Creature, at Vec, step int64, eye Vec) Pose {
	p, k := &c.Fighter, &kinds[c.Breed]
	tall := c.Tall
	time := float64(step)*dt + float64(c.ID)*1.7
	speed := math.Hypot(p.Speed.X, p.Speed.Y)
	going := min(1, speed/10)
	stride := time * (3 + min(speed, 16)*.55)
	flying := p.Flying() || k.moves == hovers

	squash := 1 + .035*math.Sin(time*3.1) // It breathes.
	up, pitch, roll := 0.0, 0.0, .05*math.Sin(time*1.7)
	sin, cos := p.Face.sincos()
	if ahead := p.Speed.X*sin + p.Speed.Y*cos; speed > 0 {
		pitch = .22 * ahead / 20 // It leans into it.
	}
	switch k.moves {
	case waddles:
		roll += .17 * going * math.Sin(stride)
		up = .06 * tall * going * math.Abs(math.Cos(stride))
	case bounces:
		hop := math.Abs(math.Sin(stride * .8))
		up, squash = .3*tall*going*hop, squash*(1+.22*going*(hop-.6))
	case stomps:
		roll += .08 * going * math.Sin(stride*.6)
		up = .03 * tall * going * math.Abs(math.Cos(stride*.6))
	case hovers:
		up = .06 * tall * (1 + math.Sin(time*2.6))
	}
	if !p.Grounded && !flying {
		squash *= 1.08
	}
	if p.Held > 0 { // Back for a blow, and forward with it.
		pitch -= .35 * min(1, float64(p.Held)/heavySteps)
	} else if p.Swung > 0 {
		pitch += .6 * float64(p.Swung) / swingSteps
	}
	if p.Ducking || p.Height < p.Stand {
		squash *= .8
	}
	flap := .12 * math.Sin(time*2)
	if k.flaps > 0 {
		flap = k.flaps * math.Sin(time*k.beat)
	}

	high := tall * squash
	wide := Breeds[c.Breed].Tall * k.wide * c.Girth / Breeds[c.Breed].Girth / math.Sqrt(squash)
	sp, cp := math.Sincos(pitch)
	sr, cr := math.Sincos(roll)
	// Ahead, right and up of the model, once it has leaned and rolled.
	ahead, right, over := Vec{cp, 0, -sp}, Vec{sp * sr, cr, cp * sr}, Vec{sp * cr, -sr, cp * cr}
	world := func(v Vec) Vec { return Vec{sin*v.X + cos*v.Y, cos*v.X - sin*v.Y, v.Z} }
	a, r, u := world(ahead).scale(wide), world(right).scale(wide), world(over).scale(high)
	to := at.sub(eye).add(Vec{0, 0, up})
	colour := p.Magic.Colour()
	out := Pose{Model: int32(k.form), Flap: float32(flap), Wing: float32(k.wing),
		Turn:   [12]float32{float32(a.X), float32(r.X), float32(u.X), float32(to.X), float32(a.Y), float32(r.Y), float32(u.Y), float32(to.Y), float32(a.Z), float32(r.Z), float32(u.Z), float32(to.Z)},
		Colour: [3]float32{float32(colour.R) / 255, float32(colour.G) / 255, float32(colour.B) / 255}}
	if to.length() > farModel {
		out.Model += int32(shapes)
	}
	if p.Struck > 0 && p.Struck/4%2 == 0 {
		out.Lit = 1
	}
	return out
}

// carried is what a slop has with it that is a model too: the Sentry's shield,
// and the Broodmaster's little ones.
func carried(out []Pose, c *Creature, at Vec, step int64, eye Vec) []Pose {
	p := &c.Fighter
	time := float64(step)*dt + float64(c.ID)*1.7
	sin, cos := p.Face.sincos()
	put := func(f form, ahead, side, up, wide, high, lean float64, turn Turn, colour Colour) {
		to := at.sub(eye).add(Vec{sin*ahead + cos*side, cos*ahead - sin*side, up})
		s, k := (p.Face + turn).sincos()
		sl, cl := math.Sincos(lean)
		w, h := float32(wide), float32(high)
		o := Pose{Model: int32(f), Wing: 9, Colour: [3]float32{float32(colour.R) / 255, float32(colour.G) / 255, float32(colour.B) / 255},
			Turn: [12]float32{
				float32(s*cl) * w, float32(k) * w, float32(-s*sl) * h, float32(to.X),
				float32(k*cl) * w, float32(-s) * w, float32(-k*sl) * h, float32(to.Y),
				float32(sl) * w, 0, float32(cl) * h, float32(to.Z)}}
		if to.length() > farModel {
			o.Model += int32(shapes)
		}
		if p.Struck > 0 && p.Struck/4%2 == 0 {
			o.Lit = 1
		}
		out = append(out, o)
	}
	switch kinds[c.Breed].form {
	case panda:
		ahead, side, up := 1.5, 2.2, .3+.06*math.Sin(time*2)
		if p.Guarding { // In front of its body, and still under its face.
			ahead, side = 2.3, .9
		}
		if p.Held > 0 {
			up += .8 * min(1, float64(p.Held)/heavySteps)
		} else if p.Swung > 0 {
			ahead += 1.2 * float64(p.Swung) / swingSteps
		}
		put(shield, ahead, side, up, 2.3, 2.5, .1, 1500, shieldColour)
	case spikyBlob: // Little slimes hop round it.
		near := c.Girth/Breeds[c.Breed].Girth*4.9 + .3
		for n := range 4 {
			round := time*.5 + float64(n)*math.Pi/2 + .3*math.Sin(float64(n)*2)
			s, k := math.Sincos(round)
			hop := math.Abs(math.Sin(time*4 + float64(n)*1.3))
			high := [4]float64{1.5, 1.1, 1.7, 1.2}[n]
			// It looks the way it's going.
			put(slime, near*k, near*s, .7*hop, high*(1-.15*hop), high*(.85+.25*hop), 0, Turn(math.Round((round/(2*math.Pi)+.25)*float64(fullTurn)))&(fullTurn-1), c.Magic.Colour())
		}
	}
	return out
}

// shieldColour is dark wood, which no magic is.
var shieldColour = Colour{0x9a, 0x50, 0x28}

// shieldModel is a shield, as wide and as high as 1: flat across the top and
// coming to a point, with a pale rim and a boss. It faces ahead.
func shieldModel() (out []Corner) {
	face := func(t tone, shade uint8, at ...Vec) {
		n := cross(at[2].sub(at[0]), at[1].sub(at[0]))
		n = n.scale(127 / max(n.length(), 1e-12))
		f := [3]int8{int8(n.X), int8(n.Y), int8(n.Z)}
		for i := 2; i < len(at); i++ {
			for _, v := range [3]Vec{at[0], at[i-1], at[i]} {
				out = append(out, Corner{float32(v.X), float32(v.Y), float32(v.Z), f, t, f, shade})
			}
		}
	}
	// Round its edge from the middle of the top, by its right side to the point.
	half := [][2]float64{{0, 1}, {.25, .96}, {.5, 1}, {.5, .62}, {.45, .4}, {.32, .2}, {.16, .07}, {0, 0}}
	edge := append([][2]float64{}, half...)
	for i := len(half) - 2; i > 0; i-- {
		edge = append(edge, [2]float64{-half[i][0], half[i][1]})
	}
	const mid = .56
	put := func(e [2]float64, in, ahead float64) Vec { return Vec{ahead, e[0] * in, mid + (e[1]-mid)*in} }
	for i, a := range edge {
		b := edge[(i+1)%len(edge)]
		face(toneBody, 100, Vec{.1, 0, mid}, put(a, .84, .05), put(b, .84, .05))                // The front, bulging.
		face(tonePale, 100, put(a, .84, .08), put(a, 1, .05), put(b, 1, .05), put(b, .84, .08)) // The rim,
		face(tonePale, 100, put(a, .84, .05), put(a, .84, .08), put(b, .84, .08), put(b, .84, .05))
		face(tonePale, 100, put(a, 1, .05), put(a, 1, -.03), put(b, 1, -.03), put(b, 1, .05))
		face(toneBody, 60, Vec{-.03, 0, mid}, put(b, 1, -.03), put(a, 1, -.03)) // and the back.
	}
	for i := range 8 { // The boss.
		ring := func(n int, r, ahead float64) Vec {
			s, k := math.Sincos(float64(n) * math.Pi / 4)
			return Vec{ahead, r * s, mid + r*k}
		}
		face(tonePale, 100, ring(i, .16, .08), ring(i+1, .16, .08), ring(i+1, .1, .19), ring(i, .1, .19))
		face(tonePale, 100, Vec{.22, 0, mid}, ring(i, .1, .19), ring(i+1, .1, .19))
	}
	return out
}

func cross(a, b Vec) Vec {
	return Vec{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
