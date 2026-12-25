// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func showPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"show-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeStageShow},
		Rules: ActivityRules{Activities: map[string]Activity{
			"show": {Label: "the show", Minutes: 8},
		}},
		Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{{ID: "music-hall", Name: "music hall", Job: "host", Opens: 17, Closes: 22}}},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func showTown(t *testing.T, seed int64) *Town {
	t.Helper()
	b := townWith(t, seed, TownVillage, 0, -1, showPack()).town
	b.now = 14 * 60 // 19:00 on the town clock.
	return b
}

// takeStage puts someone at the stage, awake, and has them give the show.
func takeStage(t *testing.T, b *Town, id string) bool {
	t.Helper()
	bz := b.stagePlace()
	if bz == nil {
		return false
	}
	e := b.Entities[id]
	e.Asleep = false
	e.Placement = Placement{Cell: b.Entities[stageID(bz)].Placement.Cell}
	b.tookShow(id, &e, "activity-show")
	b.Entities[id] = e
	return true
}

func TestTheBaseTownHasNoStageShow(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	e := b.Entities[b.playerID()]
	b.tookShow(b.playerID(), &e, "activity-show")
	if b.stagePlace() != nil || b.stageShow() || b.StageDay != 0 {
		t.Fatal("the base town put on a show")
	}
}

func TestAShowGoesWellOrBadly(t *testing.T) {
	well, badly := 0, 0
	for seed := int64(1); seed <= 24; seed++ {
		b := showTown(t, seed)
		id := b.playerID()
		if !takeStage(t, b, id) {
			continue
		}
		if b.StageDay == 0 {
			t.Fatal("the show was not judged", seed)
		}
		if b.StageWell {
			well++
		} else {
			badly++
		}
		line := b.showLine(b.StageWell)
		if line == "" {
			t.Fatal("no line for the night", seed)
		}
	}
	if well == 0 || badly == 0 {
		t.Fatal("every night went the same way", well, badly)
	}
}

func TestAChildDoesNotPerform(t *testing.T) {
	saw := false
	for seed := int64(1); seed <= 16; seed++ {
		b := showTown(t, seed)
		for id := range b.Entities {
			if !b.isChild(id) {
				continue
			}
			if !takeStage(t, b, id) {
				break
			}
			if b.StageDay != 0 || b.wantsShow(id) {
				t.Fatal("a child performed", seed, id)
			}
			saw = true
			break
		}
	}
	if !saw {
		t.Fatal("no child")
	}
}

func TestAPerformerIsNotConsent(t *testing.T) {
	b := showTown(t, 7)
	for seed := int64(8); b.stagePlace() == nil; seed++ {
		b = showTown(t, seed) // The smallest villages have no stage.
	}
	var performer, other string
	for _, id := range b.closeGrown() {
		if id == b.playerID() {
			continue
		}
		if performer == "" {
			performer = id
			continue
		}
		other = id
		break
	}
	if performer == "" || other == "" {
		t.Fatal("no two grown-ups")
	}
	if !takeStage(t, b, performer) {
		t.Fatal("no stage")
	}
	// Clear any liking, so the only tie would be the show.
	for _, pair := range [][2]string{{performer, other}, {other, performer}} {
		e := b.Entities[pair[0]]
		e.DrawnTo = map[string]int{}
		e.Partner = ""
		b.Entities[pair[0]] = e
	}
	if b.closeReady(other, performer) || b.closeReady(performer, other) {
		t.Fatal("being on the stage was treated as consent")
	}
}

// A performer goes to the stage and gives the show as part of the job, once
// an evening. It's not given anywhere else, or before the evening.
func TestTheShowIsAJobOnTheStage(t *testing.T) {
	shows := 0
	for seed := int64(1); seed <= 12; seed++ {
		c := townWith(t, seed, TownTown, 0, -1, showPack())
		b := c.town
		bz := b.stagePlace()
		if bz == nil || len(bz.Helpers) == 0 {
			continue
		}
		id := bz.Helpers[0]
		if !b.performs(id) || b.Career(id) != "performer at the music hall" {
			t.Fatal(seed, b.Career(id))
		}
		act := func(p Proposal) spatialEffect {
			p.Scope = c.scope
			got, failure := b.resolveSpatial(id, p)
			if failure != nil {
				return spatialEffect{}
			}
			return got
		}
		e := b.Entities[id]
		e.Asleep = false
		b.now = 20*60 - dayStartMinute
		if _, failure := b.planShow(id, e); failure == nil {
			t.Fatal(seed, "a show away from the stage")
		}
		e.Placement = Placement{Cell: bz.Entry}
		b.Entities[id] = e
		b.now = 12*60 - dayStartMinute
		if _, ok := b.showTurn(id, e, act); ok {
			t.Fatal(seed, "a show at noon")
		}
		for b.now = 20*60 - dayStartMinute; b.StageDay == 0 && b.now < 21*60-dayStartMinute; b.now++ {
			effect, ok := b.showTurn(id, b.Entities[id], act)
			if !ok {
				t.Fatal(seed, "the performer didn't go on")
			}
			b.Entities[id] = effect.entity
			if effect.kind == "actor_waited" {
				e := effect.entity
				b.tookShow(id, &e, "activity-show")
				b.Entities[id] = e
			}
		}
		if b.StageDay != 1 || b.StageBy != id {
			t.Fatal(seed, "no show", b.StageDay, b.StageBy)
		}
		if _, ok := b.showTurn(id, b.Entities[id], act); ok {
			t.Fatal(seed, "a second show in one evening")
		}
		shows++
	}
	if shows == 0 {
		t.Fatal("no town had a performer")
	}
}

// Whoever is on the floor sees the show. A child doesn't.
func TestAShowIsWatched(t *testing.T) {
	b := showTown(t, 5)
	performer := b.closeGrown()[1]
	before := *b
	if !takeStage(t, b, performer) {
		t.Fatal("no stage")
	}
	player := b.playerID()
	if b.showWatched(&before, player) != "" {
		t.Fatal("seen from somewhere else")
	}
	e := b.Entities[player]
	e.Asleep, e.Placement = false, Placement{Cell: b.stagePlace().Entry}
	b.Entities[player] = e
	if line := b.showWatched(&before, player); !strings.Contains(line, "takes the stage") {
		t.Fatal(line)
	}
	if b.showWatched(b, player) != "" {
		t.Fatal("told twice")
	}
}

// A good show cheers the blushing too. It eases the blush, and never leaves
// someone both embarrassed and pleased, which no town will open with.
func TestAShowEasesABlush(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 24; seed++ {
		b := showTown(t, seed)
		grown := b.closeGrown()
		if b.stagePlace() == nil || len(grown) < 3 {
			continue
		}
		performer, watcher := grown[1], grown[2]
		for _, id := range []string{performer, watcher} {
			e := b.Entities[id]
			e.Pleased, e.PleasedFade = 0, 0
			e.Embarrassed, e.EmbarrassedFade = 1, 1
			if id == watcher {
				e.Asleep, e.Placement = false, Placement{Cell: b.stagePlace().Entry}
			}
			b.Entities[id] = e
		}
		if !takeStage(t, b, performer) || !b.StageWell {
			continue
		}
		for _, id := range []string{performer, watcher} {
			if e := b.Entities[id]; e.Embarrassed != 0 || !b.validateGroupFeelings(id, e) {
				t.Fatal(seed, id, e.Embarrassed, e.EmbarrassedFade, e.Pleased, e.PleasedFade)
			}
		}
		return
	}
	t.Fatal("no show went well")
}

// A guest who's come to the room with the stage on a show night waits for
// the act instead of wandering off, and not once it's been on.
func TestAGuestWaitsForTheAct(t *testing.T) {
	b := showTown(t, 5)
	bz := b.stagePlace()
	if bz == nil {
		t.Fatal("no stage")
	}
	guest := ""
	for _, id := range b.closeGrown() {
		if b.isTownsfolk(id) && !b.isStaffMember(id) && !b.performs(id) && !b.wantsShow(id) && !b.onShift(id) {
			guest = id
			break
		}
	}
	if guest == "" {
		t.Fatal("no guest")
	}
	e := b.Entities[guest]
	if b.waitsForAct(guest, b.now) {
		t.Fatal("waits for an act somewhere else")
	}
	e.Asleep, e.Placement = false, Placement{Cell: bz.Entry}
	b.Entities[guest] = e
	if !b.waitsForAct(guest, b.now) {
		t.Fatal("wanders off before the act")
	}
	if b.waitsForAct(guest, b.now-5*60) {
		t.Fatal("waits in the afternoon")
	}
	performer := ""
	for _, id := range b.closeGrown() {
		if id != guest {
			performer = id
			break
		}
	}
	takeStage(t, b, performer)
	if b.waitsForAct(guest, b.now) {
		t.Fatal("still waiting once the act has been on")
	}
}
