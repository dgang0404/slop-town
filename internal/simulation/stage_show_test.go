// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func showPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"show-pack", 1},
		Themes: []string{ThemeCloseCompany, ThemeStageShow},
		Rules: ActivityRules{Activities: map[string]Activity{
			"show": {Label: "the show", Minutes: 8},
		}},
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

func TestTheBaseTownHasNoStageShow(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	b.tookShow(b.playerID(), "activity-show")
	if b.stageShow() || b.StageDay != 0 {
		t.Fatal("the base town put on a show")
	}
}

func TestAShowGoesWellOrBadly(t *testing.T) {
	well, badly := 0, 0
	for seed := int64(1); seed <= 24; seed++ {
		b := showTown(t, seed)
		id := b.playerID()
		e := b.Entities[id]
		e.Asleep = false
		b.Entities[id] = e
		b.tookShow(id, "activity-show")
		if b.StageDay == 0 {
			t.Fatal("the show was not judged", seed)
		}
		if b.StageWell {
			well++
		} else {
			badly++
		}
		line := b.showLine()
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
			b.tookShow(id, "activity-show")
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
	b.tookShow(performer, "activity-show")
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

func TestTownsfolkCanPerform(t *testing.T) {
	saw := false
	for seed := int64(1); seed <= 20; seed++ {
		b := showTown(t, seed)
		for _, id := range b.closeGrown() {
			if id == b.playerID() || !b.wantsShow(id) {
				continue
			}
			e := b.Entities[id]
			e.Asleep = false
			b.Entities[id] = e
			effect, ok := b.showTurn(id, b.Entities[id], func(p Proposal) spatialEffect {
				p.Scope = Scope{"town", "main"}
				got, failure := b.resolveSpatial(id, p)
				if failure != nil {
					return spatialEffect{}
				}
				return got
			})
			if ok && effect.kind != "" {
				b.tookShow(id, "activity-show")
				if b.StageDay != 0 {
					saw = true
				}
			}
			break
		}
	}
	if !saw {
		t.Fatal("no townsperson performed")
	}
}
