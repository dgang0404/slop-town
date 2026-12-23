// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The squares a character sees hold exactly the observation's targets, with
// stable kinds and states: nothing on an unseen square, a closed container
// keeping its contents to itself, several things sharing a square, and a
// door's state as it changes.
func TestSquaresHoldWhatIsSeen(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	check := func() SquareView {
		t.Helper()
		v, err := c.Squares(player)
		if err != nil {
			t.Fatal(err)
		}
		if err := v.validSquareView(); err != nil {
			t.Fatal(err)
		}
		obs, err := c.Observe(player)
		if err != nil {
			t.Fatal(err)
		}
		var refs []string
		for _, row := range v.Squares {
			for _, sq := range row {
				for _, th := range sq.Things {
					if th.Kind == "" {
						t.Fatal("no kind for", th.Ref)
					}
					refs = append(refs, th.Ref)
				}
			}
		}
		for _, th := range v.Carried {
			refs = append(refs, th.Ref)
		}
		var want []string
		for _, target := range obs.Targets {
			want = append(want, target.Ref)
		}
		want = append(want, player)
		slices.Sort(refs)
		slices.Sort(want)
		if !slices.Equal(refs, want) {
			t.Fatalf("squares hold %v, the observation sees %v", refs, want)
		}
		if me := v.Squares[v.You.Y][v.You.X].Things[0]; me.Ref != player || me.Detail != DetailYou {
			t.Fatal("the character isn't on their own square", me)
		}
		return v
	}
	v := check()
	unseen, shared := false, false
	for _, row := range v.Squares {
		for _, sq := range row {
			unseen = unseen || !sq.InSight
			shared = shared || len(sq.Things) > 1
			if sq.InSight && sq.Ground != GroundFloor && sq.Ground != GroundWall {
				t.Fatal("ground", sq.Ground)
			}
		}
	}
	if !unseen || !shared {
		t.Fatal("the opening look has no unseen square, or no shared square", unseen, shared)
	}

	// A container with something in it: closed, its contents stay hidden; open, they're seen in it.
	var box, inside string
	for id, e := range b.Entities {
		if e.Kind == Item && e.Placement.HolderID != "" && b.Entities[e.Placement.HolderID].Kind == Container {
			if box == "" || id < inside {
				box, inside = e.Placement.HolderID, id
			}
		}
	}
	if box == "" {
		t.Fatal("no container with contents")
	}
	moveTo(b, player, Placement{Cell: b.Entities[box].Placement.Cell})
	setOpen := func(id string, open bool) {
		e := b.Entities[id]
		e.Open = open
		b.Entities[id] = e
	}
	find := func(v SquareView, ref string) (ObservedThing, bool) {
		for _, row := range v.Squares {
			for _, sq := range row {
				for _, th := range sq.Things {
					if th.Ref == ref {
						return th, true
					}
				}
			}
		}
		return ObservedThing{}, false
	}
	setOpen(box, false)
	v = check()
	if th, ok := find(v, box); !ok || th.State != StateClosed || th.Kind != string(Container) {
		t.Fatal("the closed container", th, ok)
	}
	if _, ok := find(v, inside); ok {
		t.Fatal("a closed container's contents were seen")
	}
	setOpen(box, true)
	v = check()
	if th, ok := find(v, box); !ok || th.State != StateOpen {
		t.Fatal("the opened container", th)
	}
	if th, ok := find(v, inside); !ok || th.In != box {
		t.Fatal("an open container's contents weren't seen in it", th, ok)
	}
	for _, row := range v.Squares { // A door seen changes state with it.
		for _, sq := range row {
			for _, th := range sq.Things {
				if th.Kind != string(Door) {
					continue
				}
				setOpen(th.Ref, th.State != StateOpen)
				if now, _ := find(check(), th.Ref); now.State == th.State {
					t.Fatal("a door's state didn't change", th, now)
				}
				setOpen(th.Ref, th.State == StateOpen)
			}
		}
	}
	if b.Entities[inside].Egg != "" {
		if th, _ := find(v, inside); th.Detail != DetailEgg {
			t.Fatal("an egg isn't drawn as an egg", th)
		}
	}
}

// Indoors, the map shows the way out: the square by the door, the one place
// marked, and only once it's in sight (owner, 22 December 2026).
func TestTheMapShowsTheWayOut(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	atHomeAwake(t, c)
	entry := c.town.homeOf(player).Entry
	v, err := c.Squares(player)
	if err != nil {
		t.Fatal(err)
	}
	var ways []CellPosition
	for y, row := range v.Squares {
		for x, sq := range row {
			if sq.WayOut {
				ways = append(ways, CellPosition{FloorID: v.Floor, X: x, Y: y})
			}
		}
	}
	if len(ways) != 1 || ways[0] != entry {
		t.Fatal(ways, entry)
	}
	if out := c.Submit(player, spatialProposal(c, "out", ActionGoOut, ActionArgs{})); out.Status != "accepted" {
		t.Fatal(out)
	}
	v, _ = c.Squares(player)
	for _, row := range v.Squares {
		for _, sq := range row {
			if sq.WayOut {
				t.Fatal("a way out marked on the street")
			}
		}
	}
}
