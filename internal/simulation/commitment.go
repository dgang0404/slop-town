// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

type WeddingNotice struct {
	A, Z string
	Tick int64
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
				guest.WitnessedWedding = &WeddingNotice{a, z, e.Tick}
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
	b.residentIndex = nil
	b.nameDoors()
	if h := b.Home; h != nil && h.Door != "" {
		d := b.Entities[h.Door]
		d.Name = b.doorName(h)
		b.Entities[h.Door] = d
	}
}
