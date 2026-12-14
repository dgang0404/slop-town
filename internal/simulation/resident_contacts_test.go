// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestResidentContactsWithoutFixtureJobs(t *testing.T) {
	t.Parallel()
	setup := townCatalog(TownSetup{SecondTable: true, MinuteClock: true, Difficulty: SuperHard, Town: TownCustom, Population: 12,
		Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food,
		Workplace: func(draw func(string) uint64) (catalog.Workplace, error) {
			w, err := lexicon.Workplace(draw)
			if err == nil {
				w.Jobs = map[string]catalog.Job{"cook": w.Jobs["baker"]}
				for i := range w.Staff {
					w.Staff[i].Role = "cook"
				}
			}
			return w, err
		}})
	scope := Scope{"contacts", "main"}
	c, err := setup.NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	h := b.Home
	if h == nil || !b.isTownsfolk(h.Host) || b.isChild(h.Host) || b.homeOf(h.Host).Outside != h.Outside || !b.recognizes(b.playerID(), h.Host) {
		t.Fatal("expected a home with an adult host and a shared street address", h)
	}
	if story := b.HomeStory(b.playerID()); !strings.Contains(story, b.Entities[h.Host].Name) {
		t.Fatal(story)
	}
	moveTo(b, b.playerID(), Placement{Cell: h.Outside})
	r := c.Submit(b.playerID(), spatialProposal(c, "home", ActionGoHome, ActionArgs{}))
	if r.Status != "accepted" || c.town.Entities[b.playerID()].Placement.Cell != h.Entry {
		t.Fatal(r)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	b, err = RestoreTown(data, scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	out, failure := b.goOut(b.playerID(), b.Entities[b.playerID()])
	if failure != nil || out.entity.Placement.Cell != h.Outside || b.homeStyle().place != InHostedBasement {
		t.Fatal(out, failure)
	}
	b.Home.Host = b.playerID()
	if b.validHome() == nil {
		t.Fatal("accepted player as their own host")
	}
	b.Home.Host = h.Host

	first, second := scope.WorldID+"/"+b.Staff[0].PersonID, scope.WorldID+"/"+b.Staff[1].PersonID
	tick := int64(2)
	at, station := b.shiftStation(first, tick)
	if station == "" {
		t.Fatal("test needs an open shift")
	}
	for _, id := range []string{first, second} {
		e := b.Entities[id]
		e.Placement, e.BusyWith, e.Fatigue, e.Seated = Placement{Cell: at}, "", 0, false
		b.Entities[id] = e
	}
	b.Notebooks = map[string][]NotebookEntry{first: {{Action: ActionIntroduce, Subject: second}}}
	event := Event{Scope: scope, Tick: tick, ActorID: b.playerID()}
	if talk := b.residentConversation(event); talk.entityID != first || talk.payload.Target != second {
		t.Fatal("coworkers missed each other", talk)
	}
	moveTo(b, second, Placement{Cell: h.Entry})
	if talk := b.residentConversation(event); talk.kind != "" {
		t.Fatal("conversation crossed a floor", talk)
	}
}

func TestRequestFromNamedResident(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		b := townOf(t, seed, TownCustom, 12, nil).town
		q := &b.Quests[0]
		if !b.isTownsfolk(q.Giver) {
			continue
		}
		if q.Giver != b.Entities[q.Reward].Placement.HolderID {
			t.Fatal("wrong reward holder")
		}
		q.Told = []string{b.playerID()}
		if tasks := b.OpenTasks(b.playerID()); len(tasks) != 1 || !strings.HasPrefix(tasks[0], "Bring "+b.Entities[q.Giver].Name+" ") {
			t.Fatal(tasks)
		}
		q.Giver = b.playerID()
		moveTo(b, q.Reward, Placement{HolderID: q.Giver})
		q.Told = nil
		if b.validQuests() == nil {
			t.Fatal("accepted player as town request giver")
		}
		return
	}
	t.Fatal("no named resident received a request")
}

func TestKeepsakeLeavesRoomForAssignedItem(t *testing.T) {
	t.Parallel()
	b := mysteryTown(t, 129).town
	m := b.Mystery
	if b.canCarry(m.Culprit, b.Entities[m.Weapon], false) != nil {
		t.Fatal("the assigned keepsake prevents the resident from fetching their item")
	}
}
