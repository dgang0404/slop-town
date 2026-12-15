// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func tableTown(t *testing.T, level string) *Coordinator {
	t.Helper()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, SecondTable: true, MinuteClock: true, Difficulty: level}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fullTableTown is tableTown on a full town (full-town-cleanup.md); tableTown keeps the
// practice town for the tests not moved yet.
func fullTableTown(t *testing.T, level string) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{Difficulty: level}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Everyone's emotional endurance comes from the seed, from 3 to 8, the
// player's too (nudged by their role afterwards), at every level.
func TestEmotionalEnduranceStartsByLevel(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Easy, Medium, Hard, SuperHard, SuperDuperHard, SuperDuperDuperDuperHard} {
		b := fullTableTown(t, level).town
		for _, id := range b.idsOfKind(Actor) {
			got, low, high := b.Entities[id].EmotionalEndurance, 3, 8
			if id == b.playerID() {
				low, high = 1, maxEmotionalEndurance
			}
			if got < low || got > high {
				t.Fatal(level, id, got)
			}
		}
	}
}

// Being spoken to costs a point; a complaint or being talked over costs a
// point more. At the level, the character is worn out: they warm to nobody,
// are a step less ready to speak, and the player is told.
func TestPeopleWearYouOut(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullTableTown(t, Medium)
	b := c.town
	spoken := Event{Kind: "actors_conversed", ActorID: guest, Payload: EventPayload{Target: player}}
	b.advanceEmotionalEndurance(c.scope, []Event{spoken})
	if p := b.Entities[player]; p.SocialWear != 1 || p.SocialWearFade != socialStepMinutes {
		t.Fatal(p.SocialWear, p.SocialWearFade)
	}
	complaint := spoken
	complaint.Payload.Dialogue.Complaint = true
	b.advanceEmotionalEndurance(c.scope, []Event{complaint})
	if got := b.Entities[player].SocialWear; got != 3 {
		t.Fatal("a complaint should cost two", got)
	}
	over := Event{Kind: "actors_conversed", ActorID: clerk, Payload: EventPayload{Target: guest, Dialogue: Exchange{TalkedOverBy: guest}}}
	before := b.Entities[clerk].SocialWear
	b.advanceEmotionalEndurance(c.scope, []Event{over})
	if got := b.Entities[clerk].SocialWear; got != before+1 {
		t.Fatal("being talked over costs a point", before, got)
	}
	// Wear the player out.
	for b.Entities[player].SocialWear < b.Entities[player].EmotionalEndurance {
		b.advanceEmotionalEndurance(c.scope, []Event{spoken})
	}
	p := b.Entities[player]
	if !b.wornOut(p) || !p.SocialWornOut {
		t.Fatal("not worn out", p.SocialWear)
	}
	scene, _ := c.Scene(player)
	if scene.Self.Social != HadEnoughOfPeople || !strings.Contains(scene.Text, "You've had enough of people for now.") {
		t.Fatal(scene.Text)
	}
	b.warmTo(player, guest)
	if b.Entities[player].Affection != nil {
		t.Fatal("warmed to someone while worn out")
	}
	worn := b.readinessIn(player, b.tableCircle())
	p.SocialWear = 0
	p.SocialWearFade = 0
	p.SocialWornOut = false
	b.Entities[player] = p
	if fresh := b.readinessIn(player, b.tableCircle()); fresh != worn+1 && fresh != maxOutgoing {
		t.Fatal("being worn out didn't lower readiness", worn, fresh)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Strain eases a point every half hour. Introverts recover only alone;
// outgoing people recover twice as fast in company. Recovering fully from
// being worn out raises the level by one. A night's sleep clears it.
func TestRecoveringFromPeople(t *testing.T) {
	t.Parallel()
	step := socialStepMinutes
	for _, tc := range []struct {
		name     string
		outgoing int
		company  bool
		minutes  int
	}{
		{"introvert alone", 2, false, step},
		{"introvert in company", 2, true, -1},
		{"middle in company", 5, true, step},
		{"outgoing alone", 8, false, step},
		{"outgoing in company", 8, true, step / 2},
	} {
		e := SpatialEntity{Kind: Actor, Outgoing: tc.outgoing, EmotionalEndurance: 5, SocialWear: 1, SocialWearFade: step}
		rate := recoveryRate(e, tc.company)
		minutes := -1
		for m := 1; m <= 2*step; m++ {
			e.recoverSocially(rate, step)
			if e.SocialWear == 0 {
				minutes = m
				break
			}
		}
		if minutes != tc.minutes {
			t.Fatal(tc.name, minutes, tc.minutes)
		}
	}
	trained := SpatialEntity{Kind: Actor, EmotionalEndurance: 4, SocialWear: 1, SocialWearFade: 1, SocialWornOut: true}
	trained.recoverSocially(1, step)
	if trained.EmotionalEndurance != 5 || trained.SocialWornOut {
		t.Fatal("recovering didn't train", trained.EmotionalEndurance)
	}
	slept := SpatialEntity{Kind: Actor, EmotionalEndurance: 4, SocialWear: 4, SocialWearFade: step, SocialWornOut: true}
	slept.restSocially()
	if slept.SocialWear != 0 || slept.SocialWearFade != 0 || slept.EmotionalEndurance != 5 {
		t.Fatal("sleep didn't clear the strain", slept)
	}
}

// In play, an introvert sitting with company stays strained, while one on
// their own recovers.
func TestIntrovertsRecoverAlone(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	// A given person keeps the player company where they start.
	c, err := fullTown(TownSetup{Difficulty: Medium, Given: []GivenPerson{{Key: "company", With: player, Seated: true}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	p := b.Entities[player]
	p.Outgoing, p.SocialWear, p.SocialWearFade = 2, 1, socialStepMinutes
	b.Entities[player] = p
	view, _ := b.sightOf(c.scope, player)
	if !view.hasTarget(b.GivenID("company")) {
		t.Fatal("the player starts alone; this check needs company")
	}
	for range 2 * socialStepMinutes {
		b.advanceEmotionalEndurance(c.scope, nil)
	}
	if b.Entities[player].SocialWear != 1 {
		t.Fatal("an introvert recovered in company")
	}
	goHome(t, c, ActionGoHome) // Home is private.
	b = c.town
	for range 2 * socialStepMinutes {
		b.advanceEmotionalEndurance(c.scope, nil)
	}
	if b.Entities[player].SocialWear != 0 {
		t.Fatal("an introvert didn't recover alone at home")
	}
}

// Saved strain must fit within the level, with a timer while there is any.
func TestSavedEmotionalEnduranceIsChecked(t *testing.T) {
	t.Parallel()
	for name, damage := range map[string]func(*SpatialEntity){
		"over the level":     func(e *SpatialEntity) { e.SocialWear, e.SocialWearFade = e.EmotionalEndurance+1, 5 },
		"no timer":           func(e *SpatialEntity) { e.SocialWear = 1 },
		"level too high":     func(e *SpatialEntity) { e.EmotionalEndurance = 11 },
		"worn out with none": func(e *SpatialEntity) { e.SocialWornOut = true },
	} {
		b := fullTableTown(t, Medium).town
		e := b.Entities["town/guest"]
		damage(&e)
		b.Entities["town/guest"] = e
		if b.Validate() == nil {
			t.Fatal("accepted", name)
		}
	}
}
