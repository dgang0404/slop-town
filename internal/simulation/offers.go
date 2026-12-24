// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A human listener owns the reply. Only an unexpired, still possible
// invitation can be accepted, and silence commits neither person.
func (b *Town) offer(a, z string, c DialogueChoice) spatialEffect {
	c.Line.Intent = "bond"
	return b.socialEffect(a, z, Exchange{Statement: c.Line, Words: c.Words, Delivery: "pending"})
}
func (b *Town) answerOffers(a, z string) []DialogueChoice {
	r := b.Entities[a].Bonds[z]
	if r.Offer == "" || townDay(r.OfferTick) != townDay(b.now) || b.now-r.OfferTick > int64(b.rangeFor("offer/"+z, regularEvery, tripStayMin)) || r.RefusedUntil >= townDay(b.now) {
		return nil
	}
	topic := r.Offer
	yes := false
	if topic == walkOutIntent {
		yes = b.readyToWalkOut(a, z) && b.readyToWalkOut(z, a)
	} else {
		for _, c := range b.bondChoices(z, a) {
			if c.Line.Topic == topic {
				yes = true
				break
			}
		}
		switch topic {
		case "casual":
			yes = yes && b.openToAsked(a, z, townDay(b.now))
		case "secret":
			yes = yes && b.willing(a, z, townDay(b.now))
		case "friend":
			yes = yes && b.likes(a, z)
		}
		if flirting(topic) {
			yes = yes && b.canFancy(a, z)
			topic = "flirt"
		}
	}
	var choices []DialogueChoice
	for _, answer := range []string{"yes", "no"} {
		if answer == "yes" && !yes {
			continue
		}
		words := ""
		if topic == walkOutIntent {
			words = b.socialLine(a, z, "exclusive-no")
			if answer == "yes" {
				words = b.socialLine(a, z, "exclusive-yes")
			}
		} else {
			words = b.socialLine(a, z, topic+"-"+answer)
		}
		choices = append(choices, DialogueChoice{Line: SpeechLine{Intent: "answer_bond", Topic: r.Offer, Tone: answer, Source: uint64(r.OfferTick)}, Words: words})
	}
	return choices
}
func (b *Town) answerOffer(a, z string, c DialogueChoice) spatialEffect {
	key := "respect"
	if c.Line.Tone == "yes" {
		key = "agree"
	}
	x := Exchange{Statement: SpeechLine{Intent: "bond", Topic: c.Line.Topic}, Delivery: c.Line.Tone, Words: c.Words, Reply: b.socialLine(z, a, key)}
	effect := b.socialEffect(a, z, x)
	if c.Line.Topic == walkOutIntent && x.Delivery == "yes" {
		effect.kind = "walked_out"
		effect.payload.Body = b.walkOutDidLine(a, z)
		effect.message += "\n" + b.walkOutToldLine(a, z)
	}
	return effect
}
