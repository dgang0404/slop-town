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
		return nil
	})
	// reached() is how many areas have been come into.
	reached := js.FuncOf(func(js.Value, []js.Value) any { return clock.Game.Reached })
	// size(width, height) sets the picture's size in dots.
	size := js.FuncOf(func(_ js.Value, a []js.Value) any {
		screen = underslop.NewFrame(a[0].Int(), a[1].Int())
		return nil
	})
	// frame(seconds, forward, side, run, jump, duck, look, tilt) plays on by
	// that long, draws, and says where in the game's memory the picture is, so
	// the page needn't copy it. Look and tilt are whole 65536ths of a turn.
	frame := js.FuncOf(func(_ js.Value, a []js.Value) any {
		clock.Advance(a[0].Float(), underslop.Input{
			Forward: int8(a[1].Int()), Side: int8(a[2].Int()),
			Run: a[3].Bool(), Jump: a[4].Bool(), Duck: a[5].Bool(),
			Look: underslop.Turn(a[6].Int()), Tilt: underslop.Turn(a[7].Int()),
		})
		if clock.Game.Err != nil {
			panic(clock.Game.Err)
		}
		pen.Draw(clock.Game.Worlds(), clock.Others(), clock.Camera(), screen)
		return int(uintptr(unsafe.Pointer(unsafe.SliceData(screen.Dots))))
	})
	js.Global().Set("underslop", js.ValueOf(map[string]any{"begin": begin, "reached": reached, "size": size, "frame": frame}))
	js.Global().Call("underslopReady")
	select {}
}
