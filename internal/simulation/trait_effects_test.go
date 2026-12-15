// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// withTraits sets one character's traits for a check.
func withTraits(b *Town, id string, set func(*SpatialEntity)) {
	e := b.Entities[id]
	set(&e)
	b.Entities[id] = e
}

// A warm person is liked sooner: whoever warms to them warms an extra step.
func TestAWarmPersonIsLikedSooner(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	for warmth, want := range map[int]int{9: 2, 5: 1, 2: 1} {
		b := feelingsTown(t, 42).town
		withTraits(b, guest, func(e *SpatialEntity) { e.Warm = warmth })
		b.warmTo(clerk, guest)
		if got := b.Entities[clerk].Affection[guest]; got != want {
			t.Fatal(warmth, got, want)
		}
	}
}

// A prickly person is honest: they never make up a rumor, resident or player.
func TestAPricklyPersonNeverLies(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := feelingsTown(t, 42).town
	lied := func() bool {
		for tick := int64(1); tick <= 300; tick++ {
			if b.residentRumor(guest, clerk, tick) != "" {
				return true
			}
		}
		return false
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Warm = 5 })
	if !lied() {
		t.Fatal("this check needs a guest who sometimes lies")
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Warm = 2 })
	if lied() {
		t.Fatal("a prickly guest made up a rumor")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 2 })
	if lines := b.rumorLines(player, clerk); lines != nil {
		t.Fatal("a prickly player was offered lies", lines)
	}
}

// Someone set in their ways never passes on a rumor they haven't checked;
// someone more open does.
func TestSomeoneSetInTheirWaysDoesntSpreadRumors(t *testing.T) {
	t.Parallel()
	const guest, clerk, baker, porter = "town/guest", "town/clerk", "town/baker", "town/porter"
	b := feelingsTown(t, 42).town
	b.Notebooks = map[string][]NotebookEntry{
		porter: {{Tick: 5, SourceSequence: 50, Subject: guest, Action: ActionSpeak, Witness: clerk, About: guest}},
	}
	withTraits(b, porter, func(e *SpatialEntity) { e.Curious = 6 })
	if len(b.passable(porter, baker)) != 1 {
		t.Fatal("an open porter had nothing to pass on")
	}
	withTraits(b, porter, func(e *SpatialEntity) { e.Curious = 3 })
	if len(b.passable(porter, baker)) != 0 {
		t.Fatal("a porter set in their ways passed a rumor on")
	}
}

// A curious person hears a conversation from a square farther away.
func TestACuriousPersonHearsFarther(t *testing.T) {
	t.Parallel()
	const porter = "town/porter"
	b := feelingsTown(t, 42).town
	at := b.Entities[porter].Placement.Cell
	reach := 0
	for d := 1; d <= 6; d++ {
		for _, source := range []CellPosition{{at.FloorID, at.X, at.Y - d}, {at.FloorID, at.X + d, at.Y}, {at.FloorID, at.X - d, at.Y}} {
			if b.isFloorCell(source) && b.soundReaches(source, at, 99) && manhattanDistance(source, at) == d {
				withTraits(b, porter, func(e *SpatialEntity) { e.Curious = 5 })
				plain := b.withinEarshot(porter, source, d-1)
				withTraits(b, porter, func(e *SpatialEntity) { e.Curious = 8 })
				if curious := b.withinEarshot(porter, source, d-1); curious && !plain {
					reach = d
				}
			}
		}
	}
	if reach == 0 {
		t.Fatal("a curious porter heard no farther than anyone")
	}
}

// An easygoing person shrugs off conflict; a careful one gets more from
// recovering after being worn out.
func TestEasygoingAndCareful(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := feelingsTown(t, 42)
	b := c.town
	complaint := Event{Kind: "actors_conversed", ActorID: guest, Payload: EventPayload{Target: clerk, Dialogue: Exchange{Complaint: true}}}
	withTraits(b, clerk, func(e *SpatialEntity) { e.Careful, e.SocialWear, e.SocialWearFade, e.EmotionalEndurance = 2, 0, 0, 8 })
	b.advanceEmotionalEndurance(c.scope, []Event{complaint})
	if got := b.Entities[clerk].SocialWear; got != 1 {
		t.Fatal("an easygoing clerk felt the complaint as conflict", got)
	}
	withTraits(b, clerk, func(e *SpatialEntity) { e.Careful, e.SocialWear, e.SocialWearFade = 5, 0, 0 })
	b.advanceEmotionalEndurance(c.scope, []Event{complaint})
	if got := b.Entities[clerk].SocialWear; got != 2 {
		t.Fatal("a middling clerk didn't feel the conflict", got)
	}
	for careful, want := range map[int]int{8: 6, 5: 5} {
		b := feelingsTown(t, 42).town
		withTraits(b, player, func(e *SpatialEntity) {
			e.Careful, e.EmotionalEndurance, e.SocialWear, e.SocialWearFade, e.SocialWornOut = careful, 4, 1, 1, true
		})
		b.advanceEmotionalEndurance(Scope{"town", "main"}, nil)
		if got := b.Entities[player].EmotionalEndurance; got != want {
			t.Fatal(careful, got, want)
		}
	}
}

// None of this happens before its version.
func TestTraitEffectsWaitForTheirVersion(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	b := feelingsTown(t, 42).town
	b.ContentVersion = workerOutgoingVersion
	withTraits(b, guest, func(e *SpatialEntity) { e.Warm = 10 })
	b.warmTo(clerk, guest)
	if got := b.Entities[clerk].Affection[guest]; got != 1 {
		t.Fatal("warmth counted before its version", got)
	}
}
