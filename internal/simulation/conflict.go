// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

func unilateral(topic string) bool {
	switch topic {
	case "stop-dating", "split", "apart", "divorce", "quarrel", "fallout", "silence":
		return true
	}
	return false
}
func (b *Town) conflictChoices(a, z string, r Bond, add func(string)) bool {
	e := b.Entities[a]
	if r.Estranged {
		if (r.SpaceBy == "" || r.SpaceBy == a) && townDay(b.now) > r.RefusedUntil {
			add("mend")
		}
		return true
	}
	if e.Partner == z {
		switch {
		case r.Separated:
			add("divorce")
		case e.Married:
			add("apart")
		default:
			add("split")
		}
	} else if b.kin(a, z) {
		// Nobody cuts off a child, or tells the people they live with to stay away.
		if !b.isChild(a) && !b.isChild(z) && b.homeOf(a) != b.homeOf(z) {
			add("silence")
		}
	} else if r.Rank > 0 {
		add("fallout")
	} else {
		return false
	}
	if r.AtOdds || r.Separated {
		if townDay(b.now) > r.RefusedUntil {
			add("mend")
		}
		return true
	}
	add("quarrel")
	return false
}
func (b *Town) residentBonds(a, z string) []DialogueChoice {
	e := b.Entities[a]
	r := e.Bonds[z]
	pressure := b.loveShift(a, z, "quarrel") + e.Irritated + e.Nerves - e.Mood + max(0, -e.Trust[z])
	if r.Jealous {
		pressure += maxOutgoing
	}
	day := uint64(townDay(b.now))
	return slices.DeleteFunc(b.bondChoices(a, z), func(c DialogueChoice) bool {
		switch c.Line.Topic {
		case "stop-dating":
			return b.likes(a, z) && !r.AtOdds && !b.distrusts(a, z)
		case "secret":
			return !b.chance("stray/"+a, day, noticeOutOf, int64(pressure+e.Curious-e.Affection[e.Partner]))
		case "confess":
			return !b.chance("honesty/"+a, day, noticeOutOf, int64(e.Warm+e.Nerves-e.Careful))
		case "quarrel":
			return !b.chance("quarrel/"+a+"/"+z, day, uint64(b.rangeFor("patience/"+a, 100, 200)), int64(pressure))
		case "split", "divorce", "apart", "silence", "fallout":
			return (!r.AtOdds && !r.Jealous && !r.Separated) || !b.chance("end/"+a+"/"+z, day, uint64(b.rangeFor("endurance/"+a, noticeOutOf, 100)), int64(pressure-e.Affection[z]+e.Irritated+b.loveShift(a, z, "split")))
		}
		return false
	})
}
func (b *Town) separate(a, z string, day int64) {
	for _, p := range [][2]string{{a, z}, {z, a}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.Separated = true; r.Last = day; r.AtOdds = true; r.LastTalk = b.now })
	}
	b.moveApart(a, z)
}
func (b *Town) applyConflict(e Event) bool {
	x := e.Payload.Dialogue
	a, z := e.ActorID, e.Payload.Target
	day := townDay(e.Tick)
	switch x.Statement.Topic {
	case "stop-dating":
		b.stopDating(a, z)
		b.declined(a, z, day)
		b.react(reaction{who: z, about: a, feeling: feelLow, steps: b.lossWeight(z, a, "drift", false, false)})
	case "apart":
		b.separate(a, z, day)
	case "divorce", "split", "fallout", "silence":
		ending := x.Statement.Topic
		if b.Entities[a].Bonds[z].Jealous {
			ending = "betrayal"
		}
		b.endTie(a, z, ending, day)
	case "quarrel", "mend":
		if x.Delivery != "yes" {
			return false
		}
		for _, p := range [][2]string{{a, z}, {z, a}} {
			id, other := p[0], p[1]
			row := x.Statement.Topic == "quarrel"
			b.changeBond(id, other, func(r *Bond) {
				r.AtOdds = row
				r.Last = day
				r.LastTalk = e.Tick
				if !row {
					r.Estranged = false
					r.SpaceBy = ""
					r.Separated = false
					r.Jealous = false
				}
			})
			if row {
				b.coolTo(id, other)
				b.trustLess(id, other, 1)
			} else {
				b.warmTo(id, other)
				b.trustMore(id, other)
			}
		}
	default:
		return false
	}
	return true
}
func (b *Town) endTie(a, z, ending string, day int64) {
	love := b.Entities[a].Partner == z
	family := b.kin(a, z)
	for _, p := range [][2]string{{a, z}, {z, a}} {
		id, other := p[0], p[1]
		left := id == a && ending != "drift"
		weight := b.lossWeight(id, other, ending, left, false)
		b.react(reaction{who: id, about: other, feeling: feelLow, steps: weight})
		e := b.Entities[id]
		if weight > 0 {
			e.Loss = b.weightedLoss(id, e, weight)
		} else if left {
			e.Mood = min(maxMood, e.Mood+1)
			e.MoodFade = 0
			if e.Mood != 0 {
				e.MoodFade = b.moodStepFor(id, e.Mood)
			}
		}
		if love {
			e.Partner = ""
			e.Married = false
			e.WalkedDay = 0
		}
		if e.OutTogether != nil && e.OutTogether.Other == other {
			e.OutTogether = nil
		}
		b.Entities[id] = e
		b.changeBond(id, other, func(r *Bond) {
			*r = Bond{Former: love || r.Former, Estranged: !love, Last: day, LastTalk: b.now}
			if family && ending != "drift" {
				r.SpaceBy = a
			}
		})
		b.coolTo(id, other)
	}
	if love {
		b.moveApart(a, z)
	}
	b.declined(a, z, day)
}
