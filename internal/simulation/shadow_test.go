// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestSevenLeans(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	seen := map[shadowMix]bool{}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		if len(b.ShadowProfile(id)) != shadowCount || b.shadowMix(id) != b.shadowMix(id) {
			t.Fatal(id)
		}
		seen[b.shadowMix(id)] = true
	}
	if len(seen) < 2 {
		t.Fatal(seen)
	}
	rates := *b.Shadow
	rates.Pool = slices.Clone(rates.Pool[1:])
	if rates.validate() == nil {
		t.Fatal("accepted missing key")
	}
}

func TestShadowAwakens(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id, other := b.playerID(), b.TownsfolkID(1)
	b.Shadow.Counts = []int{shadowCount}
	calm := b.ShadowAt(id, other)
	withTraits(b, id, func(a *SpatialEntity) { a.Irritated = 1; a.Mood = -1 })
	upset := b.ShadowAt(id, other)
	if upset != b.ShadowAt(id, other) || upset[fault].OutOf >= calm[fault].OutOf {
		t.Fatal(calm, upset)
	}
	for b.now++; b.now < 1000; b.now++ {
		if upset[fault].Shows != b.ShadowAt(id, other)[fault].Shows {
			return
		}
	}
	t.Fatal("a trigger always had the same result")
}

func TestDramaAndFault(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	moveTo(b, other, b.Entities[id].Placement)
	withTraits(b, other, func(e *SpatialEntity) { e.WakeAt = 0; e.Asleep = false; e.Seated = false })
	b.Shadow.Counts = []int{shadowCount}
	b.Shadow.Rest, b.Shadow.Triggered = 1, 1
	seen := map[string]bool{}
	for b.now = 1; b.now < 80; b.now++ {
		view := currentView(t, c, id)
		a := b.asideFor(id, other)
		effect, fail := b.speak(view, other, a.Line)
		if fail != nil || effect.payload.Dialogue.Words != a.Words || effect.payload.Dialogue.Reply == "" {
			t.Fatal(a, fail)
		}
		e := Event{Kind: effect.kind, ActorID: id, Payload: effect.payload, Sequence: uint64(b.now)}
		if info := e.Payload.Shadow; info == nil || info.Speaker != a.reading || info.Speaker.Roll >= info.Speaker.Chance {
			t.Fatal("missing event evidence", info)
		}
		if asImpression(a.Line.Topic) == "fuss" && b.asideFeelings(e)[0].steps < 2 {
			t.Fatal("no flare")
		}
		b.noticeAside(e)
		seen[asImpression(a.Line.Topic)] = true
	}
	if !seen["fuss"] || !seen["quibble"] || b.Entities[other].Impression == nil {
		t.Fatal(seen)
	}
}

func TestShadowWork(t *testing.T) {
	b := villageAt(t, Easy, stockedSeed(t)).town
	id, other := b.playerID(), b.TownsfolkID(1)
	b.Shadow.Counts = []int{shadowCount}
	b.Shadow.Rest, b.Shadow.Triggered = 1, 1
	for _, quality := range []int{goodBatch, denseBatch} {
		withTraits(b, id, func(a *SpatialEntity) { a.BakedDay = townDay(b.now); a.Batch = quality })
		seen := false
		for range 100 {
			b.now++
			c := b.asideFor(id, other)
			if c.Line.Topic == "credit" || c.Line.Topic == "blame" {
				if (quality == goodBatch) != (c.Line.Topic == "credit") {
					t.Fatal(c)
				}
				if quality == denseBatch {
					effect := b.sayAside(id, other, c)
					if len(b.asideFeelings(Event{ActorID: id, Payload: effect.payload})) != 2 {
						t.Fatal("no help offered")
					}
				}
				seen = true
				break
			}
		}
		if !seen {
			t.Fatal(quality)
		}
	}
}

func TestShadowConflictingAccounts(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id, other := b.playerID(), b.TownsfolkID(1)
	b.Shadow.Counts = []int{shadowCount}
	b.Shadow.Rest, b.Shadow.Triggered = 1, 1
	b.Notebooks = map[string][]NotebookEntry{}
	for range 40 {
		b.now++
		if b.asideFor(id, other).Line.Topic == "disown" {
			t.Fatal("unshared")
		}
	}
	b.recordWitnesses(Event{Kind: "actors_conversed", ActorID: id, Sequence: 17, Payload: EventPayload{Target: other, Dialogue: Exchange{Condition: resting}}})
	for range 100 {
		b.now++
		c := b.asideFor(id, other)
		if c.Line.Topic != "disown" {
			continue
		}
		effect := b.sayAside(id, other, c)
		e := Event{ActorID: id, Kind: effect.kind, Payload: effect.payload, Sequence: 18}
		b.noticeAside(e)
		words, reply, err := b.exchangeLines(e)
		if err != nil || words == "" || reply == "" || c.Line.Source != 17 || b.Notebooks[id][0].Condition != resting || b.Entities[other].Trust[id] >= 0 {
			t.Fatal(c, reply, err)
		}
		return
	}
	t.Fatal("no denial")
}

func TestKindRepair(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id, other := b.playerID(), b.TownsfolkID(1)
	b.Shadow.Change = 1
	b.Shadow.Strong = []int{traitMiddle}
	b.Shadow.Counts = []int{shadowCount}
	withTraits(b, id, func(a *SpatialEntity) { a.Trust = map[string]int{other: trustedLevel} })
	withTraits(b, other, func(a *SpatialEntity) { a.Warm = maxOutgoing })
	c := aside{DialogueChoice: DialogueChoice{Line: SpeechLine{Intent: "remark", Topic: "grumble"}}}
	effect := b.sayAside(id, other, c)
	b.noticeAside(Event{Kind: effect.kind, ActorID: id, Payload: effect.payload, Sequence: 1})
	if b.shadowMix(id)[fault] != traitMiddle-1 {
		t.Fatal(b.shadowMix(id))
	}
	saved := b.Entities[id].ShadowDrift
	b.shadowAfter(Event{Sequence: 2}, reaction{who: id, feeling: feelEmbarrassed, steps: 1})
	if saved == b.Entities[id].ShadowDrift {
		t.Fatal("drift didn't copy")
	}
}

func TestShadowChoicesThroughTurnAndRestore(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id, other := b.playerID(), b.TownsfolkID(1)
	moveTo(b, other, b.Entities[id].Placement)
	withTraits(b, other, func(e *SpatialEntity) { e.WakeAt = 0; e.Asleep = false; e.Seated = false })
	b.Shadow.Counts = []int{shadowCount}
	b.Shadow.Rest, b.Shadow.Triggered = 1, 1
	choices, err := c.DialogueChoices(id, other)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(choices, func(d DialogueChoice) bool { return d.Line.Intent == "remark" })
	if at < 0 || len(choices) < 2 {
		t.Fatal("missing optional line")
	}
	picked := choices[at]
	r := c.Submit(id, spatialProposal(c, "remark", ActionSpeak, ActionArgs{Target: other, Speech: picked.Line}))
	if r.Status != "accepted" {
		t.Fatal(r.Status, r.Message)
	}
	saved, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(restored.ShadowProfile(id), c.town.ShadowProfile(id)) || len(restored.Words) != len(b.Words) {
		t.Fatal("lost words or profile")
	}
}
