// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func touchPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"grown-up", 1},
		Themes: []string{ThemeCloseCompany},
		Adult:  true,
		Rules: ActivityRules{Activities: map[string]Activity{
			"hand":    {Label: "by hand", Minutes: 8},
			"fingers": {Label: "with fingers", Minutes: 8},
			"thigh":   {Label: "against a thigh", Minutes: 8},
			"toy":     {Label: "with a toy", Minutes: 10},
		}},
		Lines: map[string]string{
			"touch-public":     "Not here. Somewhere private, and alone.",
			"touch-start-hand": "You take yourself in hand.",
			"touch-self":       "I'm going to touch myself.",
			"touch-both":       "Let's both.",
		},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func touchTown(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	return townWith(t, seed, TownVillage, 0, -1, touchPack())
}

func aloneAtHome(t *testing.T, b *Town, id string) {
	t.Helper()
	h := b.homeOf(id)
	if h == nil {
		t.Fatal("no home for", id)
	}
	e := b.Entities[id]
	e.Placement, e.Asleep, e.WakeAt = Placement{Cell: h.Entry}, false, 0
	b.Entities[id] = e
	for other, o := range b.Entities {
		if other == id || o.Kind != Actor || o.Dead || o.Gone {
			continue
		}
		if o.Placement.HolderID == "" && (o.Placement.Cell.FloorID == h.FloorID || b.isChild(other) && b.withinEarshot(other, h.Entry, childFar)) {
			o.Placement.Cell.X += 40
			o.Placement.Cell.Y += 40
			b.Entities[other] = o
		}
	}
}

func TestTheBaseTownHasNoTouchingOneself(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.selfTouch() || b.touchAlone(b.playerID()) {
		t.Fatal("the base town allowed touching oneself")
	}
	if _, fail := b.planTouch(b.playerID(), b.Entities[b.playerID()], "hand"); fail == nil {
		t.Fatal("the base town started it")
	}
}

func TestTouchingOneselfIsAloneAndPrivate(t *testing.T) {
	c := touchTown(t, 42)
	b := c.town
	id := b.playerID()
	aloneAtHome(t, b, id)
	if !b.touchAlone(id) {
		t.Fatal("alone at home was refused")
	}
	for _, way := range []string{"hand", "fingers", "thigh"} {
		if _, fail := b.planTouch(id, b.Entities[id], way); fail != nil {
			t.Fatal(way, fail)
		}
	}
	if _, fail := b.planTouch(id, b.Entities[id], "toy"); fail == nil {
		t.Fatal("a toy was used with none in hand")
	}
	toys, err := ComposeContent([]Pack{{
		Ref:    PackRef{"grown-up", 1},
		Themes: []string{ThemeCloseCompany},
		Adult:  true,
		Rules: ActivityRules{Activities: map[string]Activity{
			"hand": {Label: "by hand", Minutes: 8},
			"toy":  {Label: "with a toy", Minutes: 10},
		}},
	}, {
		Ref:    PackRef{"toys", 1},
		Themes: []string{ThemeSexToys},
		Adult:  true,
		Wares: &ListEdit[PackWare]{Entries: []PackWare{
			{ID: "vibrator", Kind: "sex-shop", Name: "vibrator", Least: 12, Most: 22, Use: wareToy},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	tb := townWith(t, 42, TownVillage, 0, -1, toys).town
	aloneAtHome(t, tb, tb.playerID())
	tb.giveToy(tb.playerID(), "vibrator")
	if _, fail := tb.planTouch(tb.playerID(), tb.Entities[tb.playerID()], "toy"); fail != nil {
		t.Fatal("a toy in hand was refused", fail)
	}
	e := b.Entities[id]
	e.Placement = Placement{Cell: b.homeOf(id).Outside}
	b.Entities[id] = e
	if b.touchAlone(id) {
		t.Fatal("the street allowed it")
	}
	if _, fail := b.planTouch(id, b.Entities[id], "hand"); fail == nil {
		t.Fatal("the street started it")
	}
}

func TestAChildNearStopsTouchingOneself(t *testing.T) {
	for seed := int64(1); seed <= 24; seed++ {
		b := touchTown(t, seed).town
		id := b.playerID()
		aloneAtHome(t, b, id)
		child := aChild(b)
		if child == "" {
			continue
		}
		putBy(b, child, b.Entities[id].Placement.Cell)
		if b.touchAlone(id) {
			t.Fatal("a child on the same floor allowed it", seed)
		}
		if _, fail := b.planTouch(id, b.Entities[id], "hand"); fail == nil {
			t.Fatal("it started with a child near", seed)
		}
		return
	}
	t.Fatal("no child")
}

func TestTouchingWithSomeoneStaysInAPrivateEvening(t *testing.T) {
	for seed := int64(1); seed <= 16; seed++ {
		b := touchTown(t, seed).town
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		aloneAtHome(t, b, a)
		o := b.Entities[z]
		o.Placement = b.Entities[a].Placement
		o.Asleep = false
		b.Entities[z] = o
		if !b.closeReady(a, z) {
			continue
		}
		b.finishCloseAsk(a, z, true, b.now)
		b.Closes[0].Full = true
		if !b.touchPlace(a) {
			// The pair may have been staged off home: put them there.
			aloneAtHome(t, b, a)
			o = b.Entities[z]
			o.Placement = b.Entities[a].Placement
			b.Entities[z] = o
		}
		if len(b.touchLines(a, z)) == 0 {
			t.Fatal("a private evening at home offered no touching", seed)
		}
		if !slices.ContainsFunc(b.closeSceneLines(a, z), func(c DialogueChoice) bool { return c.Line.Topic == touchSelf }) {
			t.Fatal("the evening's lines left touching out", seed)
		}
		step := b.closeOf(a, z).Step
		b.noteCloseTalk(a, z, touchSelf)
		if b.closeOf(a, z).Step != step {
			t.Fatal("touching moved the evening on", seed)
		}
		w := aGrownWitness(b, a, z)
		if w != "" {
			putBy(b, w, b.Entities[a].Placement.Cell)
			if len(b.touchLines(a, z)) != 0 {
				t.Fatal("touching was offered with someone else there", seed)
			}
		}
		return
	}
	t.Fatal("no town with a pair")
}

func TestOpenCompanyStillKeepsTouchingPrivate(t *testing.T) {
	for seed := int64(1); seed <= 16; seed++ {
		c, err := ComposeContent([]Pack{{
			Ref:    PackRef{"grown-up", 1},
			Themes: []string{ThemeCloseCompany},
			Adult:  true,
			Rules: ActivityRules{Activities: map[string]Activity{
				"hand": {Label: "by hand", Minutes: 8},
			}},
		}, {
			Ref:    PackRef{"public", 1},
			Themes: []string{ThemeOpenCompany},
			Adult:  true,
		}})
		if err != nil {
			t.Fatal(err)
		}
		b := townWith(t, seed, TownVillage, 0, -1, c).town
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		aloneAtHome(t, b, a)
		o := b.Entities[z]
		o.Placement = b.Entities[a].Placement
		b.Entities[z] = o
		b.finishCloseAsk(a, z, true, b.now)
		b.Closes[0].Full = true
		w := aGrownWitness(b, a, z)
		if w == "" {
			continue
		}
		putBy(b, w, b.Entities[a].Placement.Cell)
		if !b.closeClear(a, z) {
			t.Fatal("open company refused a grown-up nearby", seed)
		}
		if len(b.touchLines(a, z)) != 0 {
			t.Fatal("open company allowed touching with someone nearby", seed)
		}
		return
	}
	t.Fatal("no town with a pair and a witness")
}

func TestTownsfolkTouchThemselvesAloneAtHome(t *testing.T) {
	for seed := int64(1); seed <= 24; seed++ {
		b := touchTown(t, seed).town
		b.now = 21 * 60
		var who string
		for _, id := range b.closeGrown() {
			if id == b.playerID() || b.homeOf(id) == nil {
				continue
			}
			e := b.Entities[id]
			e.Curious, e.Outgoing, e.Careful = 10, 10, 1
			b.Entities[id] = e
			if b.wantsTouch(id) {
				who = id
				break
			}
		}
		if who == "" {
			continue
		}
		aloneAtHome(t, b, who)
		if !b.touchAlone(who) {
			continue
		}
		for minute := int64(0); minute < 3*minutesPerDay; minute++ {
			if b.ClockMinute(minute) < 20*60 || b.ClockMinute(minute) >= 23*60 {
				continue
			}
			b.touchRounds(minute)
			if b.SelfUsedDay[who] == townDay(minute)+1 {
				return
			}
		}
	}
	t.Fatal("a grown-up alone at home never touched themselves")
}

func TestRepeatingATouchActivityCarriesOn(t *testing.T) {
	c := touchTown(t, 42)
	id := c.town.playerID()
	aloneAtHome(t, c.town, id)
	first := c.Submit(id, spatialProposal(c, "hand-1", "activity-hand", ActionArgs{}))
	if first.Status != "accepted" {
		t.Fatal(first.Code, first.Message)
	}
	if c.town.Entities[id].BusyWith != "activity-hand" {
		t.Fatal("the first minute did not start it", c.town.Entities[id].BusyWith, first.Message)
	}
	second := c.Submit(id, spatialProposal(c, "hand-2", "activity-hand", ActionArgs{}))
	if second.Status != "accepted" || second.Message == first.Message {
		t.Fatal("repeating it started again:", second.Message)
	}
}

func TestAChildCannotTouchThemselves(t *testing.T) {
	for seed := int64(1); seed <= 24; seed++ {
		b := touchTown(t, seed).town
		child := aChild(b)
		if child == "" {
			continue
		}
		if b.touchAlone(child) || b.drinkGrown(child) {
			t.Fatal("a child was allowed to touch themselves", seed)
		}
		return
	}
	t.Fatal("no child")
}
