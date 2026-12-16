// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestPracticeInAVillage(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	me := b.Entities[player]
	me.Hobbies = []Hobby{{Kind: "painting", Skill: 1}, {Kind: "music", Skill: 3}}
	b.Entities[player] = me
	neighbour := freeTownsperson(b)
	moveTo(b, neighbour, Placement{Cell: me.Placement.Cell})
	opts, err := c.AvailableActions(player)
	if err != nil || !slices.Contains(opts, ActionOption{Action: hobbyAction("painting")}) || me.Hobbies[0].LastPractice != 0 {
		t.Fatal(opts, err, me.Hobbies)
	}
	submit := func(actor, kind string) Result {
		return c.Submit(actor, spatialProposal(c, fmt.Sprintf("practice-%d-%s", c.clock.Tick(), kind), hobbyAction(kind), ActionArgs{}))
	}
	if r := submit(player, "whittling"); r.Status != "rejected" {
		t.Fatal(r)
	}
	r := submit(player, "painting")
	if r.Status != "accepted" || !r.ContinueWalk || !strings.Contains(r.Message, "practising painting") {
		t.Fatal(r)
	}
	b = c.town
	duration := b.Entities[player].BusyUntil - c.clock.Tick() + 1
	if duration < 8 || duration > 25 {
		t.Fatal(duration)
	}
	entries := b.Notebooks[neighbour]
	i := slices.IndexFunc(entries, func(n NotebookEntry) bool { return n.Subject == player && n.Action == hobbyAction("painting") })
	if i < 0 {
		t.Fatal("neighbour did not see the painting", entries)
	}
	if line := b.journalWitnessLine(b.witnessedAction(entries[i])); !strings.HasPrefix(line, "I saw ") || !strings.HasSuffix(line, " practising painting.") {
		t.Fatal(line)
	}
	moveTo(b, neighbour, Placement{Cell: b.Entities[player].Placement.Cell})
	if r := submit(player, "music"); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	if !slices.ContainsFunc(b.Notebooks[neighbour], func(n NotebookEntry) bool { return n.Sound == Music && n.Subject == "" }) {
		t.Fatal("anonymous music missing", b.Notebooks[neighbour])
	}
	if b.Entities[player].Hobbies[1].LastPractice != 0 {
		t.Fatal("switching hobbies counted twice in an hour")
	}
	if got := JournalObservationPhrase(b, Music, ""); got != "I heard music." {
		t.Fatal(got)
	}
	scene, err := c.Scene(player)
	if err != nil || !reflect.DeepEqual(scene.Hobbies, []string{"You enjoy painting.", "You enjoy playing music."}) {
		t.Fatal(scene.Hobbies, err)
	}
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || !reflect.DeepEqual(restored.Entities[player].Hobbies, b.Entities[player].Hobbies) {
		t.Fatal("restore", err)
	}
}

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

func TestSpareEvenings(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	id := freeTownsperson(b)
	moveTo(b, id, Placement{Cell: b.homeOf(id).Entry})
	count := func(curiosity int) int {
		e := b.Entities[id]
		e.Curious = curiosity
		b.Entities[id] = e
		n := 0
		for day := int64(0); day < 32; day++ {
			for minute := int64(18 * 60); minute < 20*60; minute++ {
				b.now = day*minutesPerDay + minute - dayStartMinute
				if effect := b.eveningPractice(c.scope, id, b.now, spatialEffect{}); effect.kind == "hobby_practised" {
					n++
				}
			}
		}
		return n
	}
	quiet, curious := count(1), count(10)
	if quiet == 0 || curious <= quiet || curious >= 32 || count(10) != curious {
		t.Fatal(quiet, curious)
	}
}
