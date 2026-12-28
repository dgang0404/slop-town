// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

// TestRoom is one made-up room with a piece of everything in it: floors at
// different heights, a pit, walls at angles, doorways, ramps, stairs, ledges to
// fall from, pillars, low cover to jump, and a low beam to duck under. It's 100
// feet by 80. The seeded map takes its place in step 2 of the plan.
func TestRoom() Map {
	wall := Colour{0x3c, 0x84, 0x8c}
	floor := Colour{0x38, 0x5c, 0x4a}
	ramp := Colour{0xd8, 0xa0, 0x40}
	post := Colour{0x90, 0x58, 0x98}
	cover := Colour{0x6c, 0x98, 0x54}
	ledge := Colour{0x58, 0x70, 0xb0}
	line := Colour{0x28, 0x44, 0x36}

	const roof = 45
	m := Map{Name: "the test room"}
	add := func(s ...Solid) { m.Solids = append(m.Solids, s...) }

	// The shell.
	add(Box(-2, -2, 102, 0, -8, roof, wall), Box(-2, 80, 102, 82, -8, roof, wall),
		Box(-2, 0, 0, 80, -8, roof, wall), Box(100, 0, 102, 80, -8, roof, wall),
		Box(-2, -2, 102, 82, roof, roof+1, wall))

	// The floor, round a pit 6 feet deep with a ramp out of its west end.
	add(Box(0, 0, 100, 30, -8, 0, floor), Box(0, 46, 100, 80, -8, 0, floor),
		Box(0, 30, 34, 46, -8, 0, floor), Box(66, 30, 100, 46, -8, 0, floor),
		Box(34, 30, 66, 46, -8, -6, floor),
		RampEast(34, 30, 46, 36, -6, 0, -6, ramp))

	// The way up: a ramp along the south wall to 15 feet, a landing, and a
	// second ramp up the east wall to a perch 30 feet high.
	add(RampEast(40, 0, 70, 8, 0, 0, 15, ramp), Box(70, 0, 100, 8, 14, 15, ledge),
		RampNorth(92, 8, 100, 40, 0, 15, 30, ramp), Box(84, 40, 100, 52, 29, 30, ledge),
		Pillar(85.5, 50.5, 1, 6, 0, 29, post))

	// Stairs up to a balcony 10 feet high along the west wall.
	for i := range 10 {
		y := 40 + float64(i)*1.5
		add(Box(0, y, 8, y+1.5, 0, float64(i+1), ramp))
	}
	add(Box(0, 55, 8, 80, 9, 10, ledge), Box(8, 70, 30, 80, 9, 10, ledge),
		Pillar(28.5, 71.5, 1, 6, 0, 9, post))

	// A pillared corner, and a platform 5 feet up with a short ramp.
	for _, p := range []Point{{44, 56}, {56, 56}, {44, 68}, {56, 68}} {
		add(Pillar(p.X, p.Y, 2, 8, 0, roof, post))
	}
	add(Box(70, 62, 90, 80, 0, 5, ledge), RampEast(58, 74, 70, 80, 0, 0, 5, ramp))

	// Low cover, just low enough to jump on.
	add(Box(14, 26, 22, 28, 0, 3, cover), Box(70, 22, 72, 30, 0, 3, cover), Box(76, 54, 82, 56, 0, 3, cover))

	// A room in the corner: a doorway 4 feet wide, a wall at an angle, and a
	// gap 4 feet high to duck through.
	add(Box(0, 18, 8, 19, 0, 9, wall), Box(12, 18, 24, 19, 0, 9, wall), Box(8, 18, 12, 19, 7, 9, wall),
		Box(24, 0, 25, 8, 0, 9, wall), Box(24, 8, 25, 14, 4, 9, wall), Box(24, 14, 25, 19, 0, 9, wall),
		Wall(Point{6, 5}, Point{14, 10}, 1, 0, 6, wall))

	// Lines on the floor, to feel the speed by.
	for x := 10.0; x < 100; x += 10 {
		if x > 34 && x < 66 {
			m.Marks = append(m.Marks, Mark{Vec{x, 0, 0}, Vec{x, 30, 0}, line}, Mark{Vec{x, 46, 0}, Vec{x, 80, 0}, line},
				Mark{Vec{x, 30, -6}, Vec{x, 46, -6}, line})
			continue
		}
		m.Marks = append(m.Marks, Mark{Vec{x, 0, 0}, Vec{x, 80, 0}, line})
	}
	for y := 10.0; y < 80; y += 10 {
		if y == 40 {
			m.Marks = append(m.Marks, Mark{Vec{0, y, 0}, Vec{34, y, 0}, line}, Mark{Vec{34, y, -6}, Vec{66, y, -6}, line},
				Mark{Vec{66, y, 0}, Vec{100, y, 0}, line})
			continue
		}
		m.Marks = append(m.Marks, Mark{Vec{0, y, 0}, Vec{100, y, 0}, line})
	}

	m.Starts = []Start{
		{Vec{30, 38, 0}, Degrees(80)}, {Vec{30, 34, 0}, Degrees(80)},
		{Vec{30, 42, 0}, Degrees(80)}, {Vec{26, 38, 0}, Degrees(80)},
	}
	m.Lairs = []Lair{{Start{Vec{62, 14, 0}, Degrees(270)}, []string{"Pursuer"}}}
	return m
}
