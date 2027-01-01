// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"testing"
)

func TestFightPosition(t *testing.T) {
	at := simulation.CellPosition{FloorID: "street", X: 1, Y: 1}
	for dest, want := range map[simulation.CellPosition]string{
		at:                              "on your square",
		{FloorID: "street", X: 2, Y: 1}: "5 ft east",
		{FloorID: "street", X: 0, Y: 0}: "7 ft northwest",
		{FloorID: "upstairs"}:           "",
	} {
		if got := fightPosition(at, dest); got != want {
			t.Fatalf("%v: got %q want %q", dest, got, want)
		}
	}
}
