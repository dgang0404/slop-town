// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Open agreements belong to the same pack as a private evening. Two grown-ups
// already seeing each other can agree, out loud, that each may see others.
// A no leaves things as they were. Silence is not a yes. Nobody joins by a
// roll. The same rules hold for the player and the townsfolk.

const openIntent = "open"

func (b *Town) wantsOpen(id string) bool {
	e := b.Entities[id]
	return b.closeCompany() && e.Kind == Actor && !e.Dead && !b.isChild(id) && b.rangeFor("open/want/"+id, 0, 10) >= 6
}

func (b *Town) openAgreed(a, z string) bool {
	return b.Entities[a].Bonds[z].OpenSee && b.Entities[z].Bonds[a].OpenSee
}

func (b *Town) ruledOut(a, partner, other string) bool {
	return b.Entities[a].Bonds[partner].OpenOut == other
}

// openAllowsDate reports whether a date with other is inside this person's
// agreement. A household that has agreed covers the people who live there.
func (b *Town) openAllowsDate(id, other string) bool {
	if !b.closeCompany() {
		return false
	}
	p := b.Entities[id].Partner
	if p == "" || p == other {
		return true
	}
	if h := b.homeOf(id); h != nil && h.OpenHouse && slices.Contains(h.household(), other) {
		return true
	}
	if !b.openAgreed(id, p) || b.ruledOut(id, p, other) {
		return false
	}
	if h := b.homeOf(id); h != nil && h.OpenHouse && !h.SeeOut && !slices.Contains(h.household(), other) {
		return false
	}
	return true
}

func (b *Town) openLines(speaker, listener string) []DialogueChoice {
	if !b.closeCompany() || !b.closeAdults(speaker, listener) {
		return nil
	}
	if pending := b.openAnswerLines(speaker, listener); len(pending) > 0 {
		return pending
	}
	e := b.Entities[speaker]
	if e.Partner != listener || !b.wantsOpen(speaker) || b.openAgreed(speaker, listener) {
		return b.houseLines(speaker, listener)
	}
	if b.openRefused(speaker, listener) {
		return nil
	}
	words := b.closeLine("open-ask", "May we each see other people?")
	if b.outgoingNow(speaker) <= introvertedLevel {
		words = b.closeLine("open-ask-quiet", "Could we talk about seeing other people?")
	}
	return append([]DialogueChoice{{
		Line: SpeechLine{Topic: "ask", Intent: openIntent, Tone: "plain"}, Words: words,
	}}, b.houseLines(speaker, listener)...)
}

func (b *Town) openAnswerLines(speaker, listener string) []DialogueChoice {
	r := b.Entities[speaker].Bonds[listener]
	if r.Offer != "open-ask" && r.Offer != "house-ask" || townDay(r.OfferTick) != townDay(b.now) {
		return nil
	}
	yes, no := "Yes.", "No."
	if r.Offer == "open-ask" {
		yes, no = b.closeLine("open-yes", "Yes. We can each see other people."), b.closeLine("open-no", "No. I'd rather we didn't.")
	} else {
		yes, no = b.closeLine("house-yes", "Yes. They can live here."), b.closeLine("house-no", "No. Not here.")
	}
	return []DialogueChoice{
		{Line: SpeechLine{Topic: "answer", Intent: openIntent, Tone: "yes", Source: uint64(r.OfferTick)}, Words: yes},
		{Line: SpeechLine{Topic: "answer", Intent: openIntent, Tone: "no", Source: uint64(r.OfferTick)}, Words: no},
	}
}

// openRefused reports whether either said no to the other today. It isn't
// asked again until another day.
func (b *Town) openRefused(a, z string) bool {
	day := townDay(b.now)
	return day <= b.Entities[a].Bonds[z].OpenNo || day <= b.Entities[z].Bonds[a].OpenNo
}

func (b *Town) houseLines(speaker, listener string) []DialogueChoice {
	if !b.canAskHouse(speaker, listener) {
		return nil
	}
	return []DialogueChoice{{
		Line:  SpeechLine{Topic: "house", Intent: openIntent, Tone: "plain"},
		Words: b.closeLine("house-ask", "Could someone else live here with us?"),
	}}
}

func (b *Town) canAskHouse(a, z string) bool {
	if b.Entities[a].Partner != z || !b.wantsOpen(a) || b.openRefused(a, z) {
		return false
	}
	h, k := b.homeOf(a), b.homeOf(z)
	return h != nil && h == k && !h.OpenHouse && len(h.household()) >= 2
}

func (b *Town) openSpeak(speaker, listener string, choice DialogueChoice) spatialEffect {
	line := choice.Line
	x := Exchange{Statement: line, Words: choice.Words}
	switch line.Topic {
	case "ask", "house":
		if listener == b.playerID() {
			x.Delivery = "pending"
			return b.socialEffect(speaker, listener, x)
		}
		if line.Topic == "ask" && b.wantsOpen(listener) && b.Entities[listener].Partner == speaker {
			x.Delivery, x.Reply = "yes", b.closeLine("open-yes", "Yes. We can each see other people.")
		} else if line.Topic == "house" && b.wantsOpen(listener) {
			x.Delivery, x.Reply = "yes", b.closeLine("house-yes", "Yes. They can live here.")
		} else if line.Topic == "house" {
			x.Delivery, x.Reply = "no", b.closeLine("house-no", "No. Not here.")
		} else {
			x.Delivery, x.Reply = "no", b.closeLine("open-no", "No. I'd rather we didn't.")
		}
	case "answer":
		x.Delivery = line.Tone
		if line.Tone == "yes" {
			x.Reply = b.closeLine("open-yes", "Yes. We can each see other people.")
		} else {
			x.Reply = b.closeLine("open-no", "No. I'd rather we didn't.")
		}
	}
	return b.socialEffect(speaker, listener, x)
}

func (b *Town) applyOpen(e Event) {
	x := e.Payload.Dialogue
	if x.Statement.Intent != openIntent {
		return
	}
	a, z := e.ActorID, e.Payload.Target
	switch x.Statement.Topic {
	case "ask", "house":
		offer := "open-ask"
		if x.Statement.Topic == "house" {
			offer = "house-ask"
		}
		if x.Delivery == "pending" {
			b.changeBond(z, a, func(r *Bond) { r.Offer = offer; r.OfferTick = e.Tick })
			return
		}
		b.finishOpen(a, z, x.Statement.Topic, x.Delivery == "yes", e.Tick)
	case "answer":
		topic := "ask"
		if b.Entities[a].Bonds[z].Offer == "house-ask" {
			topic = "house"
		}
		b.changeBond(a, z, func(r *Bond) { r.Offer = ""; r.OfferTick = 0 })
		b.finishOpen(z, a, topic, x.Delivery == "yes", e.Tick)
	}
}

func (b *Town) finishOpen(asker, asked, topic string, yes bool, tick int64) {
	if !yes {
		day := townDay(tick)
		b.changeBond(asked, asker, func(r *Bond) { r.OpenNo = day; r.Offer = ""; r.OfferTick = 0 })
		return
	}
	if topic == "house" {
		b.agreeHouse(asker, asked)
		return
	}
	if b.Entities[asker].Partner != asked || !b.closeAdults(asker, asked) {
		return
	}
	for _, p := range [][2]string{{asker, asked}, {asked, asker}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.OpenSee = true; r.TellEach = true })
	}
}

func (b *Town) agreeHouse(a, z string) {
	h := b.homeOf(a)
	if h == nil || h != b.homeOf(z) {
		return
	}
	b.Homes = slices.Clone(b.Homes)
	if b.Home != nil {
		home := *b.Home
		b.Home = &home
		if b.Home.FloorID == h.FloorID {
			b.Home.OpenHouse = true
			b.Home.SeeOut = b.openAgreed(a, z)
		}
	}
	for i := range b.Homes {
		if b.Homes[i].FloorID == h.FloorID {
			b.Homes[i].OpenHouse = true
			b.Homes[i].SeeOut = b.openAgreed(a, z)
		}
	}
}

// joinOpenHome lets a third grown-up move in once everyone who lives there
// has said yes, and the newcomer has said yes. Nobody joins by a roll.
func (b *Town) joinOpenHome(host, guest string) bool {
	h, k := b.homeOf(host), b.homeOf(guest)
	if h == nil || k == nil || h == k || !h.OpenHouse || len(k.household()) != 1 {
		return false
	}
	if !b.closeAdults(host, guest) || b.isChild(guest) {
		return false
	}
	for _, id := range h.household() {
		if !b.closeAdults(id, guest) {
			return false
		}
	}
	b.Homes = slices.Clone(b.Homes)
	if b.Home != nil {
		home := *b.Home
		b.Home = &home
	}
	keep, leave := b.homeOf(host), b.homeOf(guest)
	keep.Members = append(slices.Clone(keep.household()), guest)
	leave.Members = nil
	leave.Vacant = true
	b.addressesChanged()
	return true
}

func (b *Town) openResident(speaker, listener string) (spatialEffect, bool) {
	if !b.closeCompany() || speaker == b.playerID() {
		return spatialEffect{}, false
	}
	if r := b.Entities[listener].Bonds[speaker]; (r.Offer == "open-ask" || r.Offer == "house-ask") && listener != b.playerID() {
		answer := "no"
		if r.Offer == "open-ask" && b.wantsOpen(listener) {
			answer = "yes"
		}
		if r.Offer == "house-ask" && b.wantsOpen(listener) {
			answer = "yes"
		}
		words := b.closeLine("open-no", "No. I'd rather we didn't.")
		if answer == "yes" {
			words = b.closeLine("open-yes", "Yes. We can each see other people.")
		}
		choice := DialogueChoice{Line: SpeechLine{Topic: "answer", Intent: openIntent, Tone: answer}, Words: words}
		return b.openSpeak(listener, speaker, choice), true
	}
	choices := b.openLines(speaker, listener)
	if len(choices) == 0 || choices[0].Line.Topic == "answer" {
		return spatialEffect{}, false
	}
	if !b.chance("open/ask/"+speaker+"/"+listener, uint64(max(b.now, 1)), noticeOutOf, int64(b.outgoingNow(speaker)+3)) {
		return spatialEffect{}, false
	}
	return b.openSpeak(speaker, listener, choices[0]), true
}

// openDateChoice offers a date that is not kept secret, when the agreement
// allows it.
func (b *Town) openDateChoice(a, z string) (DialogueChoice, bool) {
	e := b.Entities[a]
	if (e.Partner == "" && b.Entities[z].Partner == "") || !b.willing(a, z, townDay(b.now)) || !b.freeForTrip(a) || !b.freeForTrip(z) || len(b.Businesses) == 0 {
		return DialogueChoice{}, false
	}
	if !b.openAllowsDate(a, z) || !b.openAllowsDate(z, a) {
		return DialogueChoice{}, false
	}
	c := b.invitation(a, z, "open")
	if c.Words == "" {
		c.Words = b.closeLine("open-date", "Could we meet for a date?")
	}
	return c, true
}

// hearOpenDate tells a partner about a date the agreement allowed. It is not
// a secret. Jealousy can still follow.
func (b *Town) hearOpenDate(partner, id, other string, tick int64) {
	b.hearDate(partner, DateEvidence{A: id, Z: other, Tick: tick, InConfidence: id})
}
