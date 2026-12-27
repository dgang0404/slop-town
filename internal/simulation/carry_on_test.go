// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSwappingTwoNames(t *testing.T) {
	t.Parallel()
	in := `{"town/player":{"With":"town/townsfolk-1"},"town/player-door":1,"town/townsfolk-12":"bond/town/townsfolk-1/town/player"}`
	want := `{"town/townsfolk-1":{"With":"town/player"},"town/player-door":1,"town/townsfolk-12":"bond/town/player/town/townsfolk-1"}`
	if got := string(swapNames([]byte(in), "town/player", "town/townsfolk-1")); got != want {
		t.Fatal(got)
	}
}

// The player dies, and goes on as a neighbour, a shopkeeper and someone with
// a family: in their own home, with their own name and what they knew, while
// the one they were is mourned like anyone.
func TestCarryingOnAsSomeoneElse(t *testing.T) {
	for _, which := range []string{"neighbour", "keeper", "family"} {
		t.Run(which, func(t *testing.T) {
			t.Parallel()
			c := dyingTown(t, Hard)
			b := c.town
			if r := c.Submit(player, spatialProposal(c, "too soon", ActionCarryOn, ActionArgs{Target: someone(b, 1)[0]})); r.Status == "accepted" || !strings.Contains(r.Message, "alive") {
				t.Fatal(r)
			}
			late := b.Entities[player].IdentityName
			tick := c.clock.Tick()
			withTraits(b, player, func(e *SpatialEntity) {
				e.Hurt, e.HurtTick, e.Sinking = downAt, tick, &Sinking{From: tick, Until: tick + 1}
			})
			r := c.Submit(player, spatialProposal(c, "last", ActionWait, ActionArgs{}))
			b = c.town
			if !b.Entities[player].Dead || !strings.Contains(r.Message, "carry on as") {
				t.Fatal(b.Entities[player].Dead, r.Message)
			}
			if r := c.Submit(player, spatialProposal(c, "dead", ActionWait, ActionArgs{})); r.Status == "accepted" || !strings.Contains(r.Message, "carry on as") {
				t.Fatal(r)
			}
			options, err := c.AvailableActions(player)
			if err != nil || len(options) == 0 || slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action != ActionCarryOn }) {
				t.Fatal(options, err)
			}
			id := ""
			for _, who := range b.CarryOnChoices() {
				keeps, family := b.keepsAShop(who), len(b.homeOf(who).household()) > 1
				if which == "keeper" && keeps || which == "family" && family || which == "neighbour" && !family && !keeps {
					id = who
					break
				}
			}
			if id == "" {
				t.Skip("nobody like that in this village")
			}
			name, home, notes := b.Entities[id].Name, b.homeOf(id).FloorID, len(b.Notebooks[id])
			p := spatialProposal(c, "on", ActionCarryOn, ActionArgs{Target: strings.ToUpper(name)})
			p.ByName = true
			p.Observed = NameBindings{Target: name}
			r = c.Submit(player, p)
			if r.Status != "accepted" {
				back, err := b.liveAs(id, c.clock)
				if err == nil {
					err = back.Validate()
				}
				t.Fatal(r.Message, err)
			}
			t.Log(r.Message)
			b = c.town
			me, was := b.Entities[player], b.Entities[id]
			if me.Dead || me.IdentityName != name || b.ownHome() == nil || b.ownHome().FloorID != home || len(b.Notebooks[player]) != notes {
				t.Fatal(me.Dead, me.IdentityName, b.ownHome())
			}
			if !was.Dead || was.Name != late {
				t.Fatal(was.Dead, was.Name, late)
			}
			if _, ok := b.deathOf(id); !ok || !restores(t, b, c) {
				t.Fatal("not the one who died", b.Validate())
			}
			for n := range 3 * minutesPerDay { // Until they're found, and a while after.
				if r := c.Submit(player, spatialProposal(c, fmt.Sprint("on-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
					t.Fatal(n, r)
				}
				if n > minutesPerDay/2 && c.town.deathKnown(id) {
					break
				}
			}
			if !c.town.deathKnown(id) || !restores(t, c.town, c) {
				t.Fatal("later on:", c.town.deathKnown(id), c.town.Validate())
			}
			// And a second time.
			b = c.town
			b.die(player, "", "", c.clock.Tick())
			again := b.CarryOnChoices()
			if len(again) == 0 || slices.Contains(again, id) {
				t.Fatal("nobody left to be, or the dead:", again)
			}
			for _, who := range again {
				back, err := b.liveAs(who, c.clock)
				if err == nil {
					err = back.Validate()
				}
				if err != nil {
					t.Errorf("a second time, as %s: %v", b.Entities[who].Name, err)
				} else if len(back.Lives) != 2 || back.Entities[player].Dead {
					t.Error("a second time:", back.Lives)
				}
			}
		})
	}
}

// Anybody offered can be carried on as, whatever they were in the middle of,
// in a village and in a bigger town.
func TestAnyoneOfferedCanBeCarriedOnAs(t *testing.T) {
	for _, at := range []struct {
		size  string
		hours int
	}{{TownVillage, 0}, {TownVillage, 3}, {TownVillage, 11}, {TownTown, 0}, {TownTown, 2}} {
		t.Run(fmt.Sprint(at.size, at.hours), func(t *testing.T) {
			t.Parallel()
			setup := fullTown(TownSetup{Town: at.size, Content: brawlPack(t), Difficulty: Hard})
			c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			for n := range at.hours * 60 {
				if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
					t.Fatal(n, r)
				}
			}
			b := c.town
			b.die(player, "", "", c.clock.Tick())
			if err := b.Validate(); err != nil {
				t.Fatal("dead:", err)
			}
			left := map[string]int{}
			for _, id := range b.sortedActors() {
				switch {
				case !b.isTownsfolk(id):
					left["not townsfolk"]++
				case b.isChild(id):
					left["child"]++
				case b.isStaffMember(id) || b.staffPerson(id):
					left["staff"]++
				case b.isOfficer(id):
					left["law"]++
				case !b.carriesOn(id):
					left["other"]++
				}
			}
			families, keepers, choices := 0, 0, b.CarryOnChoices()
			seen := map[string]bool{}
			for _, id := range choices[:min(len(choices), 40)] {
				if len(b.homeOf(id).household()) > 1 {
					families++
				}
				if b.keepsAShop(id) {
					keepers++
				}
				back, err := b.liveAs(id, c.clock)
				if err == nil {
					err = back.Validate()
				}
				if err != nil && !seen[err.Error()] {
					seen[err.Error()] = true
					t.Errorf("%s (%s, household of %d): %v", b.Entities[id].Name, b.livedRole(id), len(b.homeOf(id).household()), err)
				}
			}
			t.Log(b.Population, "live here;", len(choices), "could be played;", families, "with a family and", keepers, "keepers tried; left out:", left)
			if at.size == TownTown && (families == 0 || keepers == 0) {
				t.Error("nobody with a family, or no keeper, tried")
			}
		})
	}
}
