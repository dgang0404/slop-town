// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"testing"
)

func TestHobbiesInTown(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	if r := c.Submit(player, spatialProposal(c, "one-wait", ActionWait, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	saved, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	b, err := RestoreTown(saved, "town", c.clock)
	if err != nil {
		t.Fatal(err)
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			if len(e.Hobbies) != 0 {
				t.Fatal(id)
			}
			continue
		}
		if len(e.Hobbies) == 0 || !reflect.DeepEqual(e.Hobbies, c.town.Entities[id].Hobbies) {
			t.Fatal(id, e.Hobbies)
		}
		scene, err := c.Scene(id)
		if err != nil {
			t.Fatal(err)
		}
		if len(scene.Hobbies) != len(e.Hobbies) {
			t.Fatal(id, scene.Hobbies, e.Hobbies)
		}
		for i, h := range e.Hobbies {
			if !c.town.saidAs("hobby-"+h.Kind, scene.Hobbies[i]) {
				t.Fatal(id, scene.Hobbies[i], b.Phrases["hobby-"+h.Kind])
			}
		}
	}
	e := b.Entities[player] // No hobbies loads: a save from before them, or someone given from outside.
	e.Hobbies = nil
	b.Entities[player] = e
	if saved, err = b.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(saved, "town", c.clock); err != nil {
		t.Fatal("no hobbies didn't load:", err)
	}
	for _, bad := range [][]Hobby{{{Kind: "dancing", Skill: 2}, {Kind: "dancing", Skill: 3}}, {{Kind: "unknown", Skill: 2}}, {{Kind: "music", Skill: 0}}, {{Kind: "music", Skill: 11}}, {{Kind: "music", Skill: 2}, {Kind: "dancing", Skill: 2}, {Kind: "painting", Skill: 2}, {Kind: "yo-yo", Skill: 2}}} {
		e := b.Entities[player]
		e.Hobbies = bad
		b.Entities[player] = e
		saved, err = b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(saved, "town", c.clock); err == nil {
			t.Fatal("loaded", bad)
		}
	}
}

func TestHobbiesFromSeedAndNature(t *testing.T) {
	t.Parallel()
	// The same external actor, supplied by a host without a generated town.
	person := SpatialEntity{Kind: Actor, Outgoing: 1, Careful: 10, Warm: 5, Curious: 5, Nerves: 5}
	other := person
	other.Outgoing, other.Careful = 10, 1
	kinds := func(hs []Hobby) string {
		var s string
		for _, h := range hs {
			s += "/" + h.Kind
		}
		return s
	}
	selections := map[string]bool{}
	counts := map[int]bool{}
	var natureChangesChoice, natureChangesSkill bool
	for seed := range int64(64) {
		a := StartingHobbies(seed, "guest-57", person)
		b := StartingHobbies(seed, "guest-57", other)
		if !reflect.DeepEqual(a, StartingHobbies(seed, "guest-57", person)) {
			t.Fatal("unstable draw")
		}
		selections[kinds(a)] = true
		counts[len(a)] = true
		if kinds(a) != kinds(b) {
			natureChangesChoice = true
		}
		for _, x := range a {
			for _, y := range b {
				if x.Kind == y.Kind && x.Skill != y.Skill {
					natureChangesSkill = true
				}
			}
		}
	}
	if len(selections) < 2 || len(counts) != 3 || !natureChangesChoice || !natureChangesSkill {
		t.Fatal(selections, counts, natureChangesChoice, natureChangesSkill)
	}
}
