// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Every ready-made layout, at every size, can be walked right through, and the
// sizes grow.
func TestReadyMadeRooms(t *testing.T) {
	t.Parallel()
	was := 0
	for rooms := fewestRooms; rooms <= mostRoom; rooms++ {
		p := BuildPlan{Rooms: rooms}
		wide, deep := p.insideSize()
		if wide*deep <= was {
			t.Fatal("no bigger with another room")
		}
		was = wide * deep
		looks := map[string]bool{}
		for _, kind := range insideKinds {
			inside := p.layout(kind)
			if !p.validInside(inside) {
				t.Fatalf("%d rooms, %s:\n%s", rooms, kind, strings.ReplaceAll(inside, "/", "\n"))
			}
			looks[inside] = true
			if rooms == 4 {
				t.Logf("%s\n%s", kind, strings.ReplaceAll(inside, "/", "\n"))
			}
		}
		if rooms > 2 && len(looks) != len(insideKinds) {
			t.Fatal("two layouts alike with", rooms)
		}
	}
	p := BuildPlan{Rooms: 3}
	open := p.layout(insideOpen)
	for _, bad := range []struct{ x, y int }{{0, 0}, {1, 0}, {-1, 0}, {9, 9}} {
		if now, line, _ := p.flipped(open, bad.x, bad.y); now != "" || line == "" {
			t.Fatal("drew on", bad)
		}
	}
	// A corner shut off a square at a time: the last one's refused.
	now, _, _ := p.flipped(open, 1, 5)
	if again, line, _ := p.flipped(now, 0, 4); again != "" || line != "fail-inside-cut" {
		t.Fatal("shut a corner off", line)
	}
	if back, _, _ := p.flipped(now, 1, 5); back != open {
		t.Fatal("not put back")
	}
}

// Drawn on the plot, built as drawn, and changed an hour at a time once it stands.
func TestYourOwnRooms(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	at := b.freePlots()[0]
	plan := BuildPlan{Walls: b.wallsHere()[0], Rooms: 4}
	set := func(change func(x *Build)) {
		cl := b.Council.clone()
		change(&cl.Builds[0])
		b.Council = cl
	}
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: player, Door: at.door, Plan: plan, Asked: 1, Given: 1}}
	b.Council = cl
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	draw := func(what string) string {
		t.Helper()
		effect, no := b.planCouncil(player, "plan "+what)
		if no != nil {
			return no.message
		}
		b.installCouncil(effect.payload)
		return effect.message
	}
	board := b.insideBoard(player)
	if board == nil || len(board.Rows) != insideDeep+4 || !strings.HasPrefix(board.Rows[0], "e u ") {
		t.Fatal("no drawing at the plot", board)
	}
	t.Log(draw("open"), draw("4 3"), draw("4 4"), draw("4 3"), draw("1 1"), draw("90 2"))
	if got := strings.Split(b.buildOf(player).Plan.Inside, "/"); got[3] != "...#...." || strings.Count(strings.Join(got, ""), "#") != 1 {
		t.Fatal("drawn wrong", got)
	}
	for _, move := range b.insideBoard(player).Moves {
		var x, y int
		fmt.Sscan(move, &x, &y)
		if now, _, _ := plan.flipped(b.buildOf(player).Plan.inside(), x-1, y-1); now == "" {
			t.Fatal("offered", move)
		}
	}
	if !restores(t, b, c) {
		t.Fatal("the drawing doesn't save", b.Validate())
	}
	// Once the walls are going up, it's settled.
	drawn := b.buildOf(player).Plan.Inside
	set(func(x *Build) { x.Goes = x.Plan.goes() - 1 })
	if b.insideBoard(player) != nil || draw("hall") == "" || b.buildOf(player).Plan.Inside != drawn {
		t.Fatal("still drawing with the walls up")
	}
	set(func(x *Build) { x.Goes, x.Done = x.Plan.goes(), 3 })
	b.raiseHouse(player)
	h := b.builtBy(player)
	if h == nil || h.Inside != drawn || len(h.Cells) != insideDeep+4 || len(h.Cells[0]) != insideWide+4 || !h.Cells[3][3].Wall {
		t.Fatal("not as drawn", h)
	}
	if !restores(t, b, c) {
		t.Fatal("the house doesn't save", b.Validate())
	}
	// Beside the one wall inside.
	stand := func(x, y int) {
		withTraits(b, player, func(e *SpatialEntity) {
			e.Placement, e.BusyWith, e.BusyUntil = Placement{Cell: CellPosition{FloorID: h.FloorID, X: x, Y: y}}, "", 0
		})
	}
	work := func(what string) {
		t.Helper()
		effect, no := b.planBuild(player, b.Entities[player], what)
		if no != nil {
			t.Fatal(what, no.message, b.insideWork(player))
		}
		if effect.entity.BusyUntil <= b.now {
			t.Fatal("took no time")
		}
		b.changeInside(effect.payload.Target, effect.payload.Body)
	}
	stand(2, 3)
	t.Log(b.insideWork(player), b.homePlace(b.Entities[player].Placement.Cell))
	work(knockWork + "east")
	work(screenWork + "south")
	if h = b.builtBy(player); h.Cells[3][3].Wall || !h.Cells[4][2].Wall || b.buildOf(player).Plan.Inside != drawn {
		t.Fatal("not changed", h.Inside)
	}
	if _, err := b.Observe(Scope{WorldID: b.WorldID, TimelineID: "main"}, player); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("the changed house doesn't save", b.Validate())
	}
	if _, no := b.planBuild(player, b.Entities[player], knockWork+"north"); no == nil {
		t.Fatal("knocked through thin air")
	}
	stand(0, 0)
	for _, w := range b.insideWork(player) {
		if strings.HasSuffix(w, "east") {
			t.Fatal("a wall across the stairs", w)
		}
	}
	// A cellar's dug from outside the door, and has a stair and shelves.
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: h.Outside} })
	b.moveIn(player, "")
	if h = b.builtBy(player); b.homeOf(player) != h {
		t.Fatal("not moved in")
	}
	if line, _ := b.noCellar(h); line != "" && line != "fail-cellar-wet" {
		t.Fatal(line)
	}
	for i := range b.Homes {
		if other := &b.Homes[i]; !other.built() {
			if line, _ := b.noCellar(other); line != "fail-cellar-house" {
				t.Fatal("a cellar under", other.Kind)
			}
			break
		}
	}
	t.Log(b.tooWet(h), b.extraWork(player))
	b.keepExtras(h.Door, HomeExtras{Has: []string{extraCellar}})
	b.raiseCellar(h.Door)
	h = b.builtBy(player)
	foot := CellPosition{FloorID: cellarID(h)}
	if h.Cellar == nil || b.homeAt(foot) != h || b.larderOn(cellarID(h)) == "" && len(b.onFloor(Container, cellarID(h))) == 0 {
		t.Fatal("no cellar")
	}
	if up, ok := b.stairStep(foot, Up); !ok || up.FloorID != h.FloorID || h.Cells[up.Y][up.X].Wall {
		t.Fatal("no stair up", up)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: foot} })
	if _, err := b.Observe(Scope{WorldID: b.WorldID, TimelineID: "main"}, player); err != nil || b.roomLook(foot) == "" {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("the cellar doesn't save", b.Validate())
	}
	// A room on the end goes the whole way across, and can be got to.
	h.Room = roomStudy
	if rows := h.planRows(h.Kind); !wholeFloor(rows) || len(rows) != insideDeep+4+roomRows+1 {
		t.Fatal(rows)
	}
}
