// SPDX-License-Identifier: GPL-3.0-or-later
//go:build js && wasm

// The Underslop engine as the browser runs it. After changing this or the
// engine, rebuild it with: go run ./internal/underslop/page/build
package main

import (
	"slices"
	"strconv"
	"syscall/js"
	"unsafe"

	"github.com/dgang0404/slop-town/internal/underslop"
	"github.com/dgang0404/slop-town/internal/underslop/maps"
)

func main() {
	var (
		clock *underslop.Clock
		calm  bool
		view  view
		// The worlds have a number each, so that the page can keep what it has of
		// them, and mesh is the last one it asked for.
		numbers       = map[*underslop.World]int32{}
		last          int32
		mesh          []underslop.Dot
		moving, front []underslop.Dot
		poses         []underslop.Pose
		homes         []underslop.Home
		air           [3]float64
	)
	// ready(map, seed) makes a new Underslop, with the view drifting about in it
	// until it's begun. The seed comes as words, since it can be a bigger number
	// than the page can hold.
	ready := js.FuncOf(func(_ js.Value, a []js.Value) any {
		seed, err := strconv.ParseInt(a[1].String(), 10, 64)
		if err != nil {
			panic(err)
		}
		land, ok := maps.Named(a[0].String(), seed)
		if !ok {
			panic("no such map")
		}
		game, err := underslop.NewGame(land, seed, 1)
		if err != nil {
			panic(err)
		}
		clock = underslop.NewClock(game, 0)
		clock.Calm = calm
		clock.Tour = underslop.NewTour(game, seed)
		clear(numbers)
		air = [3]float64{}
		return nil
	})
	// begin(weapon) starts the go in what was made ready.
	begin := js.FuncOf(func(_ js.Value, a []js.Value) any {
		clock.Tour = nil
		clock.Game.Players[clock.Me].Hold(underslop.Weapon(a[0].Int()))
		air = [3]float64{}
		return nil
	})
	// state is what the page shows round the picture, in the order below. The
	// page reads it straight from the game's memory, as it does the picture.
	var state [26]int32
	tell := func() {
		g := clock.Game
		p := &g.Players[clock.Me]
		sneaking := 0
		if p.Sneaking() {
			sneaking = 1
		}
		gear, flying := 0, 0
		if p.FlatOut {
			gear = 1
		}
		if p.Flying() {
			flying = 1
		}
		faces, struck := 0, 0
		if g.Faces(clock.Me) {
			faces = 1
		}
		if p.Struck > 0 {
			struck = 1
		}
		over := 0
		if g.Over {
			over = 1
		}
		for i, v := range []int{p.Health, p.MaxHealth, p.Shield, p.MaxShield(), int(p.Magic), p.ChangeWait(), p.PowerLeft(), p.PowerWait(),
			p.HealthPotions, p.ShieldPotions, g.Score(), g.Reached, g.Beaten, over, p.Drinking, p.Chilled, p.Soaked, sneaking, p.Unseen, g.Notice(clock.Me), gear, flying, faces, struck, p.Dry, clock.Named() + 1} {
			state[i] = int32(v)
		}
	}
	where := js.FuncOf(func(js.Value, []js.Value) any { return int(uintptr(unsafe.Pointer(&state))) })
	// paint(number) makes the triangles of a world, and says where they are and
	// how many corners there are. They stay there until the next call.
	paint := js.FuncOf(func(_ js.Value, a []js.Value) any {
		mesh = nil
		for w, n := range numbers {
			if int(n) == a[0].Int() {
				mesh = w.Paint()
			}
		}
		return []any{int(uintptr(unsafe.Pointer(unsafe.SliceData(mesh)))), len(mesh)}
	})
	// frame(seconds, keys, magic, look, tilt, aspect) plays on by that long, and
	// says where in the game's memory the view is, so the page needn't copy it.
	// Keys has a bit for each, in the page's order. Look and tilt are whole
	// 65536ths of a turn, and aspect the picture's width over its height.
	frame := js.FuncOf(func(_ js.Value, a []js.Value) any {
		keys := a[1].Int()
		key := func(n int) bool { return keys>>n&1 == 1 }
		way := func(more, less int) int8 { return int8(keys>>more&1 - keys>>less&1) }
		if clock.Tour != nil {
			clock.Tour.Advance(a[0].Float())
		} else {
			clock.Advance(a[0].Float(), underslop.Input{
				Forward: way(0, 1), Side: way(2, 3), Run: key(4), Jump: key(5), Duck: key(6),
				Cast: key(7), Swing: key(8), Guard: key(9), Dodge: key(10), Power: key(11), Next: key(12),
				DrinkHealth: key(13), DrinkShield: key(14), LetGo: key(15), Sneak: key(16), Follows: key(17), Magic: underslop.Magic(a[2].Int()),
				Look: underslop.Turn(a[3].Int()), Tilt: underslop.Turn(a[4].Int()),
			})
		}
		if clock.Game.Err != nil {
			panic(clock.Game.Err)
		}
		game, me, aspect := clock.Game, &clock.Game.Players[clock.Me], a[5].Float()
		cam := clock.Camera()
		view.matrix = cam.Matrix(aspect)
		scene := clock.Scene()
		moving = scene.Paint(moving[:0], cam.Eye)
		front = front[:0]
		if clock.Tour == nil {
			front = me.Front(front, game.Steps, aspect, calm)
		}
		view.moving, view.movingCount = place(moving)
		view.front, view.frontCount = place(front)
		poses = append(poses[:0], scene.Slops...)
		view.slops, view.slopsCount = int32(uintptr(unsafe.Pointer(unsafe.SliceData(poses)))), int32(len(poses))

		worlds := game.Worlds()
		view.worlds = int32(min(len(worlds), len(view.each)))
		inside := game.Inside(clock.Me)
		for i, w := range worlds[:view.worlds] {
			if numbers[w] == 0 {
				last++
				numbers[w] = last
			}
			from := w.Origin()
			view.each[i] = world{numbers[w], float32(from.X - cam.Eye.X), float32(from.Y - cam.Eye.Y), float32(from.Z - cam.Eye.Z)}
			if w == inside {
				c := w.Air()
				for k, v := range [3]uint8{c.R, c.G, c.B} { // It changes over a moment from one area to the next.
					if want := float64(v) / 255; air[k] == 0 {
						air[k] = want
					} else {
						air[k] += (want - air[k]) * min(1, 2*a[0].Float())
					}
					view.air[k] = float32(air[k])
				}
			}
		}
		for w := range numbers {
			if !slices.Contains(worlds, w) {
				delete(numbers, w)
			}
		}
		homes = game.Homes(homes, cam.Eye)
		view.homes = int32(len(homes))
		for i, h := range homes {
			view.homeAt[i] = [4]float32{float32(h.At.X - cam.Eye.X), float32(h.At.Y - cam.Eye.Y), float32(h.At.Z - cam.Eye.Z), float32(h.Reach)}
			view.homeColour[i] = [3]float32{float32(h.Colour.R) / 255, float32(h.Colour.G) / 255, float32(h.Colour.B) / 255}
		}
		tell()
		return int(uintptr(unsafe.Pointer(&view)))
	})
	// slops() lists the thirty, for the page that shows them.
	slops := js.FuncOf(func(js.Value, []js.Value) any {
		var all []any
		for i := range underslop.Breeds {
			b := &underslop.Breeds[i]
			all = append(all, map[string]any{"name": b.Name, "grade": b.Grade, "magic": int(b.Magic), "does": b.Does()})
		}
		return all
	})
	// gallery(steps, aspect, spots) is a picture of slops instead of the game, which
	// waits. Spots has six numbers for each: which, where its feet are, how wide and
	// high its room is, and how far round it's turned.
	var spots []underslop.Spot
	gallery := js.FuncOf(func(_ js.Value, a []js.Value) any {
		spots = spots[:0]
		for i := 0; i+5 < a[2].Length(); i += 6 {
			n := func(k int) float64 { return a[2].Index(i + k).Float() }
			spots = append(spots, underslop.Spot{Breed: int(n(0)), X: n(1), Y: n(2), Wide: n(3), High: n(4), Face: underslop.Turn(n(5))})
		}
		cam, scene := underslop.Gallery(spots, int64(a[0].Int()), a[1].Float())
		view.matrix = cam.Matrix(a[1].Float())
		moving = scene.Paint(moving[:0], cam.Eye)
		view.moving, view.movingCount = place(moving)
		view.frontCount, view.homes, view.worlds = 0, 0, 0
		poses = append(poses[:0], scene.Slops...)
		view.slops, view.slopsCount = int32(uintptr(unsafe.Pointer(unsafe.SliceData(poses)))), int32(len(poses))
		view.air = [3]float32{.09, .15, .13}
		return int(uintptr(unsafe.Pointer(&view)))
	})
	// model(n) gives where the corners of one of the slops' models are, and how
	// many, the first time it's needed.
	model := js.FuncOf(func(_ js.Value, a []js.Value) any {
		c := underslop.Model(a[0].Int())
		return []any{int(uintptr(unsafe.Pointer(unsafe.SliceData(c)))), len(c)}
	})
	// calm(yes) leaves out what's there only for the feeling of speed.
	still := js.FuncOf(func(_ js.Value, a []js.Value) any {
		calm = a[0].Bool()
		if clock != nil {
			clock.Calm = calm
		}
		return nil
	})
	js.Global().Set("underslop", js.ValueOf(map[string]any{"calm": still, "ready": ready, "begin": begin, "state": where, "paint": paint, "model": model, "frame": frame, "slops": slops, "gallery": gallery}))
	js.Global().Call("underslopReady")
	select {}
}

// view is what the page needs for one picture, read straight from memory by
// web/draw.js, which has the same list in the same order. Every part is 4 bytes.
type view struct {
	matrix              [16]float32
	air                 [3]float32
	moving, movingCount int32
	front, frontCount   int32
	slops, slopsCount   int32 // Poses, one for each slop near enough to see.
	homes               int32
	homeAt              [underslop.MostHomes][4]float32 // From the eye, and how far it reaches.
	homeColour          [underslop.MostHomes][3]float32
	worlds              int32
	each                [64]world
}

type world struct {
	number  int32
	x, y, z float32 // From the eye to its origin.
}

func place(dots []underslop.Dot) (at, count int32) {
	return int32(uintptr(unsafe.Pointer(unsafe.SliceData(dots)))), int32(len(dots))
}
