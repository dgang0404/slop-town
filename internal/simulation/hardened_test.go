// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func lossTown(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	content, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	c, err := fullTown(TownSetup{Town: TownTown, Content: content, Given: []GivenPerson{{Key: "neighbour", At: "street"}}}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A first loss can harden someone. It only blunts later shocks.
func TestHardenedByTragedy(t *testing.T) {
	t.Parallel()
	c := lossTown(t, 4) // A middling player hardens by one step on this seed.
	midPlayer(c)
	b := c.town
	a, o := b.playerID(), b.GivenID("neighbour")
	natures(b, a, 5, 5, 5, 5)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Affection, e.AffectionFade = map[string]int{o: likedLevel}, map[string]int{o: b.affectionStep()}
		e.Mood, e.MoodFade = maxMood, b.moodStep()
	})
	var drops []int
	for n := range 4 {
		before := b.Entities[a].Mood
		b.advanceGroupFeelings([]Event{{Sequence: uint64(100 + n), Tick: 600, Kind: "body_found", ActorID: o}})
		drops = append(drops, before-b.Entities[a].Mood)
		withTraits(b, a, func(e *SpatialEntity) { e.Mood, e.MoodFade = maxMood, b.moodStep() })
	}
	first := b.deathSteps(a, o, false) // Each person's own fall (death_hits.go).
	if first < 1 || drops[0] != first || drops[1] != max(0, first-1) || drops[2] != max(first-2, 0) || drops[3] != max(first-3, 0) || b.Entities[a].Loss.level(hardened) != maxFeeling {
		t.Fatal("drops", drops, "hardened", b.Entities[a].Loss.level(hardened))
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Loss.Strength = maxFeeling + 1 })
	if b.Validate() == nil {
		t.Fatal("hardened past the limit was accepted")
	}

	plain := fullTown(TownSetup{Town: TownTown}).mustTown(t, 1)
	p, q := unrelated(t, plain)
	for range 2 {
		withTraits(plain, p, func(e *SpatialEntity) { e.Mood, e.MoodFade, e.Nerves = maxMood, 0, 5 })
		plain.advanceGroupFeelings([]Event{{Sequence: 100, Tick: 600, Kind: "body_found", ActorID: q}})
		if plain.Entities[p].Mood != maxMood-plain.deathSteps(p, q, false) || plain.Entities[p].Loss.Strength != 0 {
			t.Fatal("a town without death hardened someone", plain.Entities[p].Mood, plain.Entities[p].Loss.Strength)
		}
	}
	withTraits(plain, p, func(e *SpatialEntity) { e.Loss = lossResponse{hardened, 1, 600, 900} })
	if plain.Validate() == nil {
		t.Fatal("hardening in a town without death was accepted")
	}
}

// Hold the person still and change the seed, then change only their nature.
func TestLossByNature(t *testing.T) {
	t.Parallel()
	b := lossTown(t, 42).town
	for _, id := range []string{b.playerID(), b.GivenID("neighbour")} {
		counts := func(warm, out, nerves int) map[string]int {
			e := b.Entities[id]
			e.Warm, e.Outgoing, e.Nerves = warm, out, nerves
			counts := map[string]int{}
			strengths, steps := map[int]bool{}, map[int]bool{}
			for seed := range int64(400) {
				b.Seed = seed
				l := b.afterLoss(id, e)
				if l != b.afterLoss(id, e) {
					t.Fatal("draw changed on replay")
				}
				counts[l.Kind]++
				strengths[l.Strength], steps[l.Step] = true, true
			}
			if len(strengths) < 2 || len(steps) < 2 {
				t.Fatal("fixed strength or pace")
			}
			return counts
		}
		middle := counts(5, 5, 5)
		if len(middle) != 3 || counts(1, 5, 1)[hardened] <= middle[hardened] ||
			counts(10, 10, 5)[softened] <= middle[softened] || counts(5, 1, 10)[closedOff] <= middle[closedOff] {
			t.Fatal(id, "nature did not shift the odds", middle)
		}
	}
}

func TestLossFades(t *testing.T) {
	t.Parallel()
	for seed, kind := range map[int64]string{2: hardened, 7: softened, 3: closedOff} {
		c := lossTown(t, seed)
		midPlayer(c)
		b := c.town
		id, other := b.playerID(), b.GivenID("neighbour")
		natures(b, id, 5, 5, 5, 5)
		b.advanceGroupFeelings([]Event{{Kind: "body_found", ActorID: other, Sequence: 1, Tick: 600}})
		start := b.Entities[id].Loss
		if start.Kind != kind || start.Strength < 2 || start.Step != start.Left || b.Entities[other].Loss.Strength != 0 {
			t.Fatal(seed, start)
		}
		b.advanceGroupFeelings(nil)
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		saved, err := RestoreTown(data, "town", c.clock)
		if err != nil {
			t.Fatal(err)
		}
		l := saved.Entities[id].Loss
		if l != b.Entities[id].Loss || l.Left != start.Step-1 || !strings.Contains(saved.LossProfile(id), "of 3") {
			t.Fatal(seed, "loss after restore", l, saved.LossProfile(id))
		}
		lines := map[string]bool{}
		for range 60 {
			withTraits(saved, id, func(e *SpatialEntity) { e.Loss.fade() })
			if word := saved.lossGreeting(id, other, ""); word != "" {
				if strings.ContainsAny(word, "0123456789") {
					t.Fatal("number in greeting", word)
				}
				lines[word] = true
			}
		}
		if len(lines) < 2 {
			t.Fatal("only one greeting", lines)
		}
		for left := l.Strength; left > 0; left-- {
			for range l.Left - 1 {
				l.fade()
			}
			if l.Strength != left || l.Left != 1 {
				t.Fatal("faded early", l)
			}
			l.fade()
			if l.Strength != left-1 || l.Strength > 0 && l.Left != start.Step {
				t.Fatal("wrong pace", l)
			}
		}
		if l != (lossResponse{}) {
			t.Fatal("loss never cleared", l)
		}
		for _, bad := range []lossResponse{{"unknown", 1, 1, 900}, {kind, 0, 1, 900}, {kind, 1, 901, 900}, {kind, 1, 1, 1}} {
			withTraits(b, id, func(e *SpatialEntity) { e.Loss = bad })
			if b.Validate() == nil {
				t.Fatal("accepted", bad)
			}
		}
	}
}

func TestLossChangesCompany(t *testing.T) {
	t.Parallel()
	b := lossTown(t, 42).town
	id, other := b.GivenID("neighbour"), b.playerID()
	natures(b, id, 5, 5, 5, 5)
	natures(b, other, 5, 5, 5, 5)
	original := b.Entities[id]
	original.Affection = nil
	measure := func(l lossResponse) (warm, checks, games, home, talk int) {
		e := original
		e.Loss = l
		for day := int64(1); day <= 60; day++ {
			tick := day * 1440
			b.Entities[id] = e
			b.chatWarmth(Event{Tick: tick, ActorID: other, Payload: EventPayload{Target: id}})
			if b.Entities[id].Affection[other] > 0 {
				warm++
			}
			if b.checksInAfterLoss(id, other, tick) {
				checks++
			}
			if b.acceptsFootball(id, tick) {
				games++
			}
			if b.chooseOuting(id, tick) == outingHome {
				home++
			}
		}
		return warm, checks, games, home, b.smallTalkChance(id)
	}
	warm, checks, games, home, talk := measure(lossResponse{})
	w, c, _, _, _ := measure(lossResponse{softened, 2, 900, 900})
	if w <= warm || c <= checks {
		t.Fatal("no kinder", w, warm, c, checks)
	}
	_, _, g, h, s := measure(lossResponse{closedOff, 2, 900, 900})
	if g >= games || h <= home || s >= talk {
		t.Fatal("no quieter", g, games, h, home, s, talk)
	}
}

func TestLossGreetingMatchesMenu(t *testing.T) {
	t.Parallel()
	c := lossTown(t, 28)
	b := c.town
	id, other := b.playerID(), b.GivenID("neighbour")
	withTraits(b, id, func(e *SpatialEntity) {
		e.Placement.Cell = b.Entities[other].Placement.Cell
		e.Loss = lossResponse{softened, 3, 900, 900}
	})
	for range 20 {
		choices, err := c.DialogueChoices(id, other)
		if err != nil {
			t.Fatal(err)
		}
		for _, ch := range choices {
			if ch.Line != greetingLine || ch.Words == b.greetWords() {
				continue
			}
			r := c.Submit(id, spatialProposal(c, "hello", ActionSpeak, ActionArgs{Target: other, Speech: ch.Line}))
			if r.Status != "accepted" || !strings.Contains(r.Message, ch.Words) {
				t.Fatal(ch.Words, r.Message)
			}
			return
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Loss.fade() })
	}
	t.Fatal("no gentle greeting offered")
}
