// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Asking for a plot at the hall, planning it, and what a meeting's answer does.
func TestAPlotFromTheCouncil(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	h := b.hall()
	if h == nil {
		t.Fatal("no hall")
	}
	for day := int64(1); day < 8 && !b.openAt(h, b.now); day++ {
		b.now = tickAt(day, 11*60)
	}
	do := func(body string) string {
		t.Helper()
		effect, no := b.planCouncil(player, body)
		if no != nil {
			return "no: " + no.message
		}
		b.installCouncil(effect.payload)
		return effect.message
	}
	if b.PlotDesigns(player) != nil {
		t.Fatal("saw drawings from outside")
	}
	if said := do("plot 1"); !strings.HasPrefix(said, "no: ") {
		t.Fatal("asked from the street", said)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: h.Entry} })
	free := len(b.freePlots())
	if free < 3 {
		t.Fatal("only", free, "free plots")
	}
	if got := b.PlotDesigns(player); len(got) != len(b.designs()) || got["plot 2"] != b.planWords(b.designs()[1]) || b.buildOf(player) != nil {
		t.Fatal("reading drawings", got)
	}
	scene := Scene{Observation: mustObserve(t, b, player), tick: b.now - 1}
	now := b.now
	b.now = 0
	if v := b.BuildingVisit(scene); !v.Open || !v.Inside || v.Designs["plot 2"] != b.planWords(b.designs()[1]) || b.now != 0 {
		t.Fatal("lost drawings between turns", v)
	}
	b.now = now
	t.Log(do("plot"))
	if got := b.buildOptions(player); !slices.Equal(got, []string{"plot 1", "plot 2", "plot 3"}) {
		t.Fatal(got)
	}
	if said := do("plot 2"); !strings.Contains(said, " "+b.wallWord(b.designs()[1].Walls)+" house") {
		t.Fatal(said)
	}
	if v := b.BuildingVisit(scene); !v.Pending || v.Meeting.Weekday == "" || v.Granted {
		t.Fatal("missing pending application", v)
	}
	if len(b.freePlots()) != free-1 || !strings.HasPrefix(do("plot 1"), "no: ") {
		t.Fatal("asked twice, or the plot isn't kept for them")
	}
	matters := b.councilMattersFor(townDay(b.now))
	if !slices.ContainsFunc(matters, func(x CouncilMatter) bool { return x.Kind == "plot" && x.Subject == player }) {
		t.Fatal("the meeting won't hear of it", matters)
	}
	t.Log(b.matterWords(CouncilMatter{Kind: "plot", Subject: player}))
	if said := do("plan bigger"); !strings.HasPrefix(said, "no: ") {
		t.Fatal("planned what isn't theirs", said)
	}

	// A no frees the plot, and can be asked again another day.
	plotDecided(b.Council, player, false, townDay(b.now))
	if v := b.BuildingVisit(scene); !v.RefusedToday || v.Pending {
		t.Fatal("missing refusal", v)
	}
	if len(b.freePlots()) != free || b.buildOptions(player) != nil {
		t.Fatal("a no kept the plot, or could be asked again at once")
	}
	b.now += minutesPerDay
	for !b.openAt(h, b.now) {
		b.now += minutesPerDay
	}
	t.Log(do("plot 1"))
	plotDecided(b.Council, player, true, townDay(b.now))
	was := b.buildOf(player).Plan
	if !slices.Contains(b.buildOptions(player), "plan") || b.PlotDesigns(player) != nil {
		t.Fatal("expected the approved plan instead of new applications")
	}
	for _, body := range b.buildOptions(player) {
		if said := do(body); strings.HasPrefix(said, "no: ") {
			t.Fatal(body, said)
		} else {
			t.Log(body, "→", said)
		}
	}
	if b.buildOf(player).Plan == was {
		t.Fatal("nothing changed")
	}
	if !restores(t, b, c) {
		t.Fatal("the save lost it", b.Validate())
	}
	// Members don't all lean one way.
	for_, against := 0, 0
	for _, id := range b.grownTownsfolk() {
		if b.matterLean(id, CouncilMatter{Kind: "plot", Subject: player}, 3) > 0 {
			for_++
		} else {
			against++
		}
	}
	t.Log("for", for_, "against", against)
	if for_ == 0 || against == 0 {
		t.Fatal("everybody agrees")
	}
}
