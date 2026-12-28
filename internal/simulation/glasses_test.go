// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Whoever looks as if they wear glasses has them, and nobody notices less
// than they would without.
func TestGlassesInALook(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	wear, grown := 0, 0
	for _, id := range b.sortedActors() {
		if b.isChild(id) {
			continue
		}
		grown++
		says := strings.Contains(strings.Join(b.looks(id), " "), " glasses on the nose")
		if e := b.Entities[id]; e.Glasses != says {
			t.Error(id, "glasses", e.Glasses, "look says", says)
		} else if e.Glasses {
			wear++
			if b.glassesLook(id) != "" {
				t.Error(id, "told twice")
			}
		}
	}
	t.Log(wear, "of", grown, "wear glasses")
	if wear == 0 || wear*2 > grown {
		t.Error("not some of them")
	}
}

// The player picks: good eyes, weak eyes, or glasses in their look, which
// come with weak eyes, a pair and its bonus.
func TestEyesightPicked(t *testing.T) {
	t.Parallel()
	made := func(self Self) SpatialEntity {
		c, err := fullTown(TownSetup{Town: TownVillage, Self: &self}).NewCoordinator(Scope{"town", "main"}, 7)
		if err != nil {
			t.Fatal(err)
		}
		return c.town.Entities[c.town.playerID()]
	}
	look := map[string]string{"mark": "There’s a pair of heavy black glasses on the nose."}
	plain := map[string]string{"mark": "There’s a small scar on the chin."}
	good, weak := made(Self{Look: plain, Eyesight: EyesightGood}), made(Self{Look: plain, Eyesight: EyesightWeak})
	show, none := made(Self{Look: look}), made(Self{Look: look, Eyesight: EyesightWeak})
	for name, e := range map[string]SpatialEntity{"good": good, "weak": weak, "for show": show, "weak, no pair yet": none} {
		t.Log(name, "notices", e.Perception, "thinks", e.Intellect, "glasses", e.Glasses, "weak", e.WeakEyes)
	}
	if good.WeakEyes != 0 || good.Glasses {
		t.Error("good eyes")
	}
	for _, e := range []SpatialEntity{weak, none} { // Down one, with nothing for it till they've bought a pair.
		if e.WeakEyes == 0 || e.Glasses || e.Perception != good.Perception-weakEyesMiss || e.Intellect != good.Intellect {
			t.Error("weak eyes")
		}
	}
	if !show.Glasses || show.WeakEyes != 0 || show.Perception != good.Perception || show.Intellect != good.Intellect {
		t.Error("for show")
	}
}

// A blow that hurts can send a pair flying or break it, weak eyes or good; a
// miss can't, and good eyes lose nothing by it.
func TestGlassesKnockedOff(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownVillage, 0, -1, nil).town
	me, other := b.playerID(), b.TownsfolkID(1)
	for _, weak := range []int{0, weakEyesMiss} {
		off, broke, sport := 0, 0, 0
		for n := range uint64(600) {
			for k, kind := range []string{"miss", "blow", "sport"} {
				seq := n*3 + uint64(k) + 1
				withTraits(b, me, func(e *SpatialEntity) {
					e.Glasses, e.GlassesOff, e.EyesTested, e.WeakEyes, e.Perception, e.Intellect, e.PerceptionPractice, e.IntellectPractice = true, false, true, weak, 5, 5, 0, 0
				})
				event := Event{Kind: "actor_attacked", ActorID: other, Sequence: seq, Payload: EventPayload{Target: me}}
				switch kind {
				case "blow":
					event.Payload.Delta = 1
				case "sport":
					event = Event{Kind: "sport_played", ActorID: me, Sequence: seq, Payload: EventPayload{Contest: &Contest{Name: gridironName, Players: [2]string{me, other}}}}
				}
				b.glassesKnocked(event)
				e, told := b.Entities[me], b.glassesTold(me, event)
				on := e.Glasses && !e.GlassesOff
				if on != (told == "") {
					t.Fatal(kind, "told", told, "on", on)
				}
				if on {
					continue
				}
				if kind == "miss" || e.Perception != 5-weak || weak == 0 && e.Intellect != 5 || weak > 0 && e.Intellect != 5-glassesBonus {
					t.Fatal(kind, weak, e.Perception, e.Intellect)
				}
				switch {
				case kind == "sport":
					sport++
				case !e.Glasses:
					broke++
				default:
					off++
				}
			}
		}
		t.Log("weak", weak, "of 600 blows: off", off, "broken", broke, "; of 600 plays:", sport)
		if off == 0 || broke == 0 || broke >= off || sport == 0 || sport >= off {
			t.Error("weak", weak, off, broke, sport)
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
