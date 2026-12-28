// SPDX-License-Identifier: GPL-3.0-or-later
//go:build js && wasm

// The Underslop engine as the browser runs it. After changing this or the
// engine, rebuild it with: go run ./internal/underslop/page/build
package main

import (
	"strconv"
	"syscall/js"
	"unsafe"

	"github.com/dgang0404/slop-town/internal/underslop"
	"github.com/dgang0404/slop-town/internal/underslop/maps"
)

func main() {
	var (
		clock  *underslop.Clock
		pen    underslop.Renderer
		screen = underslop.NewFrame(1, 1)
	)
	// begin(map, seed) starts a new go. The seed comes as words, since it can be
	// a bigger number than the page can hold.
	begin := js.FuncOf(func(_ js.Value, a []js.Value) any {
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
		clock.Calm = pen.Calm
		return nil
	})
	// state is what the page shows round the picture, in the order below. The
	// page reads it straight from the game's memory, as it does the picture.
	var state [24]int32
	tell := func() {
		g := clock.Game
		p := &g.Players[clock.Me]
		sneaking := 0
		if p.Sneaking() {
			sneaking = 1
		}
		over := 0
		if g.Over {
			over = 1
		}
		for i, v := range []int{p.Health, p.MaxHealth, p.Shield, p.MaxShield(), int(p.Magic), p.SwitchWait, p.PowerLeft(), p.PowerWait(),
			p.HealthPotions, p.ShieldPotions, g.Score(), g.Reached, g.Beaten, over, p.Drinking, p.Chilled, p.Soaked, sneaking, p.Unseen, g.Notice(clock.Me)} {
			state[i] = int32(v)
		}
	}
	where := js.FuncOf(func(js.Value, []js.Value) any { return int(uintptr(unsafe.Pointer(&state))) })
	// size(width, height) sets the picture's size in dots.
	size := js.FuncOf(func(_ js.Value, a []js.Value) any {
		screen = underslop.NewFrame(a[0].Int(), a[1].Int())
		return nil
	})
	// frame(seconds, keys, magic, look, tilt) plays on by that long, draws, and
	// says where in the game's memory the picture is, so the page needn't copy
	// it. Keys has a bit for each, in the page's order. Look and tilt are whole
	// 65536ths of a turn.
	frame := js.FuncOf(func(_ js.Value, a []js.Value) any {
		keys := a[1].Int()
		key := func(n int) bool { return keys>>n&1 == 1 }
		way := func(more, less int) int8 { return int8(keys>>more&1 - keys>>less&1) }
		clock.Advance(a[0].Float(), underslop.Input{
			Forward: way(0, 1), Side: way(2, 3), Run: key(4), Jump: key(5), Duck: key(6),
			Cast: key(7), Swing: key(8), Guard: key(9), Dodge: key(10), Power: key(11), Next: key(12),
			DrinkHealth: key(13), DrinkShield: key(14), LetGo: key(15), Sneak: key(16), Magic: underslop.Magic(a[2].Int()),
			Look: underslop.Turn(a[3].Int()), Tilt: underslop.Turn(a[4].Int()),
		})
		if clock.Game.Err != nil {
			panic(clock.Game.Err)
		}
		pen.Draw(clock.Game.Worlds(), clock.Scene(), clock.Camera(), screen)
		pen.Overlay(&clock.Game.Players[clock.Me], clock.Game.Steps)
		tell()
		return int(uintptr(unsafe.Pointer(unsafe.SliceData(screen.Dots))))
	})
	// calm(yes) leaves out what's there only for the feeling of speed.
	calm := js.FuncOf(func(_ js.Value, a []js.Value) any {
		pen.Calm = a[0].Bool()
		if clock != nil {
			clock.Calm = pen.Calm
		}
		return nil
	})
	js.Global().Set("underslop", js.ValueOf(map[string]any{"calm": calm, "begin": begin, "state": where, "size": size, "frame": frame}))
	js.Global().Call("underslopReady")
	select {}
}
