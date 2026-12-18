// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

type WeddingNotice struct {
	A, Z string
	Tick int64
	Told []string `json:",omitempty"` // Who this guest has already passed it on to.
}

// freshNews reports whether something seen is still recent enough for this
// person to bring up.
func (b *Town) freshNews(id string, seen int64) bool {
	return townDay(b.now)-townDay(seen) <= int64(b.rangeFor("news/"+id, introvertedLevel, maxOutgoing))
}

func (b *Town) weddingToTell(id, other string) *WeddingNotice {
	w := b.Entities[id].WitnessedWedding
	if w == nil || other == w.A || other == w.Z || slices.Contains(w.Told, other) || !b.freshNews(id, w.Tick) {
		return nil
	}
	if theirs := b.Entities[other].WitnessedWedding; theirs != nil && theirs.A == w.A && theirs.Z == w.Z {
		return nil // They were there too.
	}
	return w
}

func (b *Town) toldWedding(id, other string) {
	e := b.Entities[id]
	if e.WitnessedWedding == nil {
		return
	}
	w := *e.WitnessedWedding // Replaced, not changed: an earlier town may share it.
	w.Told = append(slices.Clone(w.Told), other)
	e.WitnessedWedding = &w
	b.Entities[id] = e
}

func (b *Town) commitmentChoices(a, z string, r Bond, add func(string)) {
	e := b.Entities[a]
	day := townDay(b.now)
	if e.Partner == z && !b.isChild(a) && !b.isChild(z) {
		if !e.Married {
			if r.Engaged {
				add("wedding")
			} else if r.Outings > 0 && (e.WalkedDay == 0 || day-e.WalkedDay >= int64(b.rangeFor("commit/"+a, b.askLevel(a), b.coolWait(a)))) {
				add("propose")
			}
		}
		if (r.Outings > 0 || e.Married) && b.canShareHome(a, z) {
			add("move")
		}
	}
	if r.Rank > 0 && r.Rank < 3 && day-r.Since >= int64(b.askLevel(a)) && r.Outings+r.Support >= r.Rank && b.likes(a, z) {
		if b.kin(a, z) {
			add("kin-close")
		} else if r.Rank == 1 {
			add("close")
		} else {
			add("best")
		}
	}
}

func (b *Town) commitTogether(e Event) {
	a, z := e.ActorID, e.Payload.Target
	topic := e.Payload.Dialogue.Statement.Topic
	switch topic {
	case "move":
		b.moveTogether(a, z)
		return
	case "wedding":
		for _, id := range b.sortedActors() {
			view, err := b.sightOf(e.Scope, id)
			if err == nil && b.Entities[id].aware() && view.hasTarget(a) && view.hasTarget(z) && b.withinEarshot(id, b.Entities[a].Placement.Cell, conversationReach) {
				guest := b.Entities[id]
				guest.WitnessedWedding = &WeddingNotice{A: a, Z: z, Tick: e.Tick}
				b.Entities[id] = guest
			}
		}
	case "propose", "close", "best", "kin-close":
	default:
		return
	}
	for _, p := range [][2]string{{a, z}, {z, a}} {
		id, other := p[0], p[1]
		if topic == "wedding" {
			person := b.Entities[id]
			person.Married = true
			b.Entities[id] = person
			b.remember(e, reaction{who: id, about: other, feeling: feelPleased, steps: maxFeeling, kind: memoryWed})
		}
		b.changeBond(id, other, func(r *Bond) {
			switch topic {
			case "wedding":
				r.Engaged = false
			case "propose":
				r.Engaged = true
			default:
				r.Rank++
				r.Since = townDay(e.Tick)
			}
		})
	}
}

func (b *Town) canShareHome(a, z string) bool {
	h, k := b.homeOf(a), b.homeOf(z)
	if h == nil || k == nil || h == k || len(h.household()) != 1 || len(k.household()) != 1 {
		return false
	}
	return b.Home == nil || b.Home.Host != a && b.Home.Host != z
}

// Retain the old address and furnishings for observations and past events.
// The former resident no longer has a key or a route home to that address.
func (b *Town) moveTogether(a, z string) {
	if !b.canShareHome(a, z) {
		return
	}
	if z == b.playerID() || a != b.playerID() && b.byTownsfolkNumber(z, a) < 0 {
		a, z = z, a
	}
	b.Homes = slices.Clone(b.Homes)
	if b.Home != nil {
		h := *b.Home
		b.Home = &h
	}
	keep, leave := b.homeOf(a), b.homeOf(z)
	keep.Members = []string{a, z}
	leave.Members = nil
	leave.Vacant = true
	b.addressesChanged()
}

func (b *Town) addressesChanged() {
	b.residentIndex = nil
	b.nameDoors()
	if h := b.Home; h != nil && h.Door != "" {
		d := b.Entities[h.Door]
		d.Name = b.doorName(h)
		b.Entities[h.Door] = d
	}
}

// moveApart sends whoever gave up an address back to it when a shared home
// breaks up. A couple who never had two addresses sort it out in their own
// time (step 20).
func (b *Town) moveApart(a, z string) {
	h := b.homeOf(a)
	if h == nil || h != b.homeOf(z) || len(h.household()) != 2 {
		return
	}
	for i := range b.Homes {
		if old := &b.Homes[i]; !old.Vacant || old.Owner != a && old.Owner != z {
			continue
		}
		b.Homes = slices.Clone(b.Homes)
		if b.Home != nil {
			home := *b.Home
			b.Home = &home
		}
		b.residentIndex = nil
		b.homeOf(a).Members = nil
		b.Homes[i].Vacant = false
		b.addressesChanged()
		return
	}
}
