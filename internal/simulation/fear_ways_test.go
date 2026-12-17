// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"slices"
	"testing"
)

func TestFearWaysDifferByPerson(t *testing.T) {
	t.Parallel()
	modes, tell, shut := map[string]bool{}, map[bool]bool{}, map[bool]bool{}
	var calm, nervous []int
	for seed := range int64(100) {
		b := &Town{WorldID: "town", Seed: seed, ContentVersion: latestContentVersion}
		for _, id := range []string{player, "town/guest", "town/clerk"} {
			w := b.fearWayOf(id)
			modes[w.disposal], tell[w.confides], shut[w.shutsOut] = true, true, true
			if w != b.fearWayOf(id) {
				t.Fatal("fear rerolled")
			}
			pace := map[string]int{fearAtOnce: 0, fearTonight: 1, fearNextNight: 2}[w.disposal]
			n := b.startingTrait(id, "nerves")
			if n <= calmLevel {
				calm = append(calm, pace)
			}
			if n >= focusedLevel {
				nervous = append(nervous, pace)
			}
		}
	}
	if len(modes) != 3 || len(tell) != 2 || len(shut) != 2 || mean(nervous) >= mean(calm) {
		t.Fatal("fear doesn't differ by nature and seed", modes, tell, shut, mean(nervous), mean(calm))
	}
}

func TestFearOnsetIsSharedAndSurvivesRestart(t *testing.T) {
	t.Parallel()
	c, found := untilFound(t, 1)
	if !found {
		t.Fatal("no crime")
	}
	b := c.town
	culprit := b.Mystery.Culprit
	if r := ask(t, c, culprit, "first-question", LastNightLine); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	first := b.Mystery.FearTick
	if first != c.clock.Tick() || !slices.Equal(b.Mystery.Feared, []string{player}) {
		t.Fatal(b.Mystery)
	}
	if r := ask(t, c, culprit, "repeat-question", LastNightLine); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	const resident = "town/guest"
	moveTo(b, resident, b.Entities[culprit].Placement)
	if r := c.Submit(resident, spatialProposal(c, "resident-question", ActionSpeak, ActionArgs{Target: culprit, Speech: LastNightLine})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	if b.Mystery.FearTick != first || !slices.Equal(b.Mystery.Feared, []string{player, resident}) {
		t.Fatal("fear reset or duplicated", b.Mystery)
	}
	way := b.FearWayOf(culprit)
	withTraits(b, culprit, func(e *SpatialEntity) { e.Nerves, e.Warm, e.Careful = 10, 10, 10 })
	if !reflect.DeepEqual(way, b.FearWayOf(culprit)) {
		t.Fatal("fear rerolled with personality drift")
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	data, _ := b.Snapshot()
	restored, err := RestoreTown(data, b.WorldID, c.clock)
	if err != nil || restored.Mystery.FearTick != first || !reflect.DeepEqual(way, restored.FearWayOf(culprit)) {
		t.Fatal("fear changed on reload", err)
	}
	withMystery(b, func(m *Mystery) { m.FearTick = c.clock.Tick() + 1 })
	data, _ = b.Snapshot()
	if _, err := RestoreTown(data, b.WorldID, c.clock); err == nil {
		t.Fatal("future fear onset restored")
	}
	withMystery(b, func(m *Mystery) { m.FearTick = 0 })
	if b.Validate() == nil {
		t.Fatal("fear without an onset was accepted")
	}
}
