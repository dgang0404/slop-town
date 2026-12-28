// SPDX-License-Identifier: GPL-3.0-or-later
//go:build js && wasm

// The Underslop engine as the browser runs it. After changing this or the
// engine, rebuild it with: go run ./internal/underslop/page/build
package main

import (
	"syscall/js"
	"unsafe"

	"github.com/dgang0404/slop-town/internal/underslop"
)

func main() {
	world, err := underslop.NewWorld(underslop.TestRoom())
	if err != nil {
		panic(err)
	}
	var (
		clock  *underslop.Clock
		pen    underslop.Renderer
		screen = underslop.NewFrame(1, 1)
	)
	// begin() starts a new go.
	begin := js.FuncOf(func(js.Value, []js.Value) any {
		game, err := underslop.NewGame(world, 1, 1)
		if err != nil {
			panic(err)
		}
		clock = underslop.NewClock(game, 0)
		return nil
	})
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
		pen.Draw(world, clock.Others(), clock.Camera(), screen)
		return int(uintptr(unsafe.Pointer(unsafe.SliceData(screen.Dots))))
	})
	js.Global().Set("underslop", js.ValueOf(map[string]any{"begin": begin, "size": size, "frame": frame}))
	js.Global().Call("underslopReady")
	select {}
}
