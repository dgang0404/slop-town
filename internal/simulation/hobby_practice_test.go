// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestLearningAHobby(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	e := b.Entities[player]
	e.Hobbies = []Hobby{{Kind: "painting", Skill: 1}}
	p := Proposal{Scope: c.scope, Action: hobbyAction("painting")}
	durations := map[int64]bool{}
	gains := map[int]bool{}
	for hour := int64(0); hour < 160; hour++ {
		b.now = 1 + 60*hour
		old := e.Hobbies[0]
		effect, fail := b.planHobby(player, e, p, "painting")
		if fail != nil {
			t.Fatal(fail)
		}
		e = effect.entity
		h := e.Hobbies[0]
		durations[e.BusyUntil-b.now+1] = true
		if old.Skill < 10 {
			gain := h.Sessions - old.Sessions
			if h.Skill != old.Skill {
				gain += b.sessionsFor(old.Skill)
			}
			if gain < 0 || gain > 1 {
				t.Fatal(h, old)
			}
			gains[gain] = true
		}
		b.now += 40
		again, _ := b.planHobby(player, e, p, "painting")
		if again.entity.Hobbies[0] != h {
			t.Fatal("twice in one hour", h, again.entity.Hobbies)
		}
	}
	if e.Hobbies[0].Skill != 10 || len(durations) < 2 || len(gains) != 2 {
		t.Fatal(e.Hobbies, durations, gains)
	}
}
