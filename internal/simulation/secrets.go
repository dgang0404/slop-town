// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Seeing two people together is evidence of company, never of their intent.
type DateEvidence struct {
	A, Z string
	Tick int64
	Saw  bool
}

func (b *Town) dateWords(id, key string, d *DateEvidence) string {
	return b.lineAt("social-"+key, "", map[string]string{"one": capitalized(b.theName(d.A)), "other": b.theName(d.Z)}, wordMoment{person: id, tick: d.Tick, key: d.A + d.Z})
}
func (b *Town) privateChoices(a, z string) []DialogueChoice {
	e := b.Entities[a]
	r := e.Bonds[z]
	var choices []DialogueChoice
	if e.Partner == z {
		if r.Secret {
			c := b.socialChoice(a, z, "confess", "bond")
			if r.Denied {
				c.Words = b.socialLine(a, z, "retract")
			}
			choices = append(choices, c)
		}
		if r.Jealous {
			choices = append(choices, b.socialChoice(a, z, "challenge", "bond"))
		}
	}
	if d := e.DateEvidence; d != nil && z != d.A && z != d.Z && b.knowsForTalk(a, z) && b.Entities[z].DateEvidence == nil {
		key := "rumour-date"
		if d.Saw {
			key = "tell-date"
		}
		choices = append(choices, DialogueChoice{Line: SpeechLine{Intent: "bond", Topic: key}, Words: b.dateWords(a, key, d)})
	}
	if (e.Partner != "" || b.Entities[z].Partner != "") && b.willing(a, z, townDay(b.now)) && b.freeForTrip(a) && b.freeForTrip(z) && len(b.Businesses) > 0 {
		choices = append(choices, b.invitation(a, z, "secret"))
	}
	return choices
}
func (b *Town) jealous(id, other string) {
	if b.Entities[id].Partner != other {
		return
	}
	b.changeBond(id, other, func(r *Bond) { r.Jealous = true })
	b.trustLess(id, other, b.rangeFor("betrayed/"+id, 1, maxFeeling))
	b.react(reaction{who: id, about: other, feeling: feelIrritated, steps: b.rangeFor("jealous/"+id, 1, maxFeeling)})
}
func (b *Town) hearDate(id string, d DateEvidence) {
	e := b.Entities[id]
	e.DateEvidence = &d
	b.Entities[id] = e
	if e.Partner == d.A || e.Partner == d.Z {
		if d.Saw || b.chance("believe/"+id, uint64(d.Tick), noticeOutOf, int64(e.Nerves+e.Curious-e.Trust[e.Partner])) {
			b.jealous(id, e.Partner)
		}
	}
}
func (b *Town) seeDate(e Event) {
	a, z := e.ActorID, e.Payload.Target
	t := b.Entities[a].OutTogether
	if t == nil || t.Topic == "date" || b.kin(a, z) {
		return
	}
	if t.Topic == "secret" {
		for _, id := range []string{a, z} {
			if p := b.Entities[id].Partner; p != "" {
				b.changeBond(id, p, func(r *Bond) { r.Secret = true })
			}
		}
	} else if e.Payload.Dialogue.Delivery != "yes" {
		return
	}
	for _, id := range b.sortedActors() {
		if !b.Entities[id].aware() || id == a || id == z {
			continue
		}
		v, err := b.sightOf(e.Scope, id)
		if err == nil && v.hasTarget(a) && v.hasTarget(z) && b.catchesPasser(id, a, e.Tick) {
			b.hearDate(id, DateEvidence{a, z, e.Tick, true})
		}
	}
}
func (b *Town) admitDate(a, z string) {
	b.jealous(z, a)
	if b.Entities[a].Bonds[z].Denied {
		b.trustLess(z, a, lieCost)
	}
	b.changeBond(a, z, func(r *Bond) { r.Secret, r.Denied = false, false })
}

func (b *Town) applyDisclosure(e Event) bool {
	x := e.Payload.Dialogue
	a, z := e.ActorID, e.Payload.Target
	switch x.Statement.Topic {
	case "confess":
		b.admitDate(a, z)
	case "challenge":
		if x.Delivery == "yes" {
			b.admitDate(z, a)
		} else {
			b.changeBond(z, a, func(r *Bond) { r.Denied = r.Secret })
		}
	case "tell-date", "rumour-date":
		d := b.Entities[a].DateEvidence
		if d != nil {
			b.hearDate(z, DateEvidence{d.A, d.Z, e.Tick, false})
		}
	default:
		return false
	}
	b.changeBond(a, z, func(r *Bond) { r.LastTalk = e.Tick })
	return true
}
