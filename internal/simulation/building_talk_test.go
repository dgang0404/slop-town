// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Townsfolk talk of a house that's going up and one that's falling down, by
// their real streets, and of neither when there's none.
func TestTalkOfBuildings(t *testing.T) {
	t.Parallel()
	_, b, h := buildingTown(t, 42)
	all := b.townsfolkCount()
	heard := func() map[string]int {
		out, shown := map[string]int{}, map[string]bool{}
		for n := 1; n <= all; n++ {
			id, other := b.TownsfolkID(n), b.TownsfolkID(1+n%all)
			for day := range int64(6) {
				b.now = (day + 3) * 1440
				kind, words, keep := b.threadOpener(id, other)
				if kind != threadGoingUp && kind != threadEyesore {
					continue
				}
				out[kind]++
				for _, part := range threadParts {
					line := b.threadLine(kind, part, b.threadKey(id, other), keep)
					if strings.ContainsAny(line, "{_") || strings.Contains(line, "  ") {
						t.Fatal("unfilled:", line)
					}
				}
				if !shown[kind] {
					shown[kind] = true
					t.Log(words, "/", b.threadLine(kind, "reply_warm", id, keep))
				}
			}
		}
		return out
	}
	b.Parts, b.Council.Builds = nil, nil
	if got := heard(); len(got) != 0 {
		t.Fatal("talk of nothing", got)
	}
	at := b.freePlots()[0]
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: b.TownsfolkID(2), Door: at.door, Plan: BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}, Asked: 1, Given: 1, Goes: 4}}
	b.Council = cl
	for i := range b.Homes {
		if b.Homes[i].Door == h.Door {
			b.Homes[i].Members, b.Homes[i].Vacant, b.Homes[i].Left = nil, true, 1
		}
	}
	b.residentIndex = nil
	b.keepPart(h.Door, "window", BrokenPart{Condition: conditionBroken})
	got := heard()
	t.Log(got, "of", all*6)
	if got[threadGoingUp] == 0 || b.unlookedAfter(h.Door) && got[threadEyesore] == 0 {
		t.Fatal("nobody mentions it", got)
	}
	for n := 1; n <= all; n++ {
		b.SetBuildTalk(b.TownsfolkID(n), false) // Asked not to: nobody brings it up.
	}
	if got := heard(); len(got) != 0 {
		t.Fatal("brought up all the same", got)
	}
}
