// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Records are directional. Mutual choices are written to both notebooks of
// relationships only once an event is committed to the staged town.
type Bond struct {
	FlowerDay                                                      int64 `json:",omitempty"`
	RefusedUntil, Since, Last, LastTalk, LastDate, CloseNo, OpenNo int64
	Secret, Denied, OpenSee, TellEach                              bool
	OpenOut                                                        string `json:",omitempty"` // Someone the agreement ruled out.
	PlayKind, PlayOut                                              string `json:",omitempty"` // What agreed play settled, and a kind ruled out (agreed_play.go).
	CloseDay                                                       int64  `json:",omitempty"` // The day of their last private evening: one a day, and none after a stop.
	Greeted                                                        int64  `json:",omitempty"` // When they last said hello, either of them, answered (talk_acts.go).
	GreetNear                                                      int64  `json:",omitempty"` // When they were last seen together since: hello again once apart a while.
	CloseAt                                                        int64  `json:",omitempty"` // When their last private evening ended, for the talk afterwards (close_talk.go).
	CloseWent                                                      string `json:",omitempty"` // How it went: close, awkward, flat or stopped.
	PlayNo                                                         int64  `json:",omitempty"` // The day they said no to agreed play.
	AtOdds, Separated, Estranged, Former, Jealous                  bool
	Offer                                                          string
	OfferTick                                                      int64
	SpaceBy                                                        string
	Engaged                                                        bool
	ToldSelf                                                       int64  `json:",omitempty"` // When they told this person they're trans (telling.go).
	ToldHeard                                                      bool   `json:",omitempty"` // And were answered.
	FoundOut                                                       int64  `json:",omitempty"` // When the other found it out for themselves (close_found.go).
	SafeWord                                                       string `json:",omitempty"` // The word these two agreed means stop, or safeColours (agreed_play.go).
	Outings, Support                                               int
	LastOuting                                                     string
	Rank                                                           int
	SawSkill                                                       int    `json:",omitempty"` // How skilled at their work this regular last remarked them (regulars_notice.go).
	Brought                                                        int    `json:",omitempty"` // Deliveries the other brought that this one took in (job_chain.go).
	GiftDay                                                        int64  `json:",omitempty"` // The last day one gave the other a gift (shop_needs.go).
	SawDay                                                         int64  `json:",omitempty"` // The day of that remark: one a day at most.
	ViewOf, ViewKind                                               string `json:",omitempty"` // A view of someone this one was given today, to agree with or not (views.go).
	ViewDay                                                        int64  `json:",omitempty"`
	ShowTalked                                                     int64  `json:",omitempty"` // The day of the show they last talked over (show_talk.go).
	ShowTalkStep                                                   int    `json:",omitempty"` // And how far: the questions asked of it.
	ThankedFor                                                     uint64 `json:",omitempty"` // The last thing this one told the other that was thanked for (thanks.go).
	FeltSaid, FeltTold                                             string `json:",omitempty"` // The feeling this one last told the other, and the hard one the other last told this one (feelings_told.go).
	FeltSaidDay, FeltAt                                            int64  `json:",omitempty"` // The day of the first, the minute of the second.
	Owed                                                           int    `json:",omitempty"` // Favours the other owes this one, for a shift (shift_trade.go).
	Kindness                                                       string `json:",omitempty"` // The latest kindness the other did this one, not yet thanked (kindness.go).
	KindAt                                                         int64  `json:",omitempty"` // And its minute.
	Opinions                                                       string `json:",omitempty"` // What this one asked the other's view of today, "council,town" (opinions.go).
	OpinionDay                                                     int64  `json:",omitempty"`
	KnowsAge, KnowsBirthday                                        bool   `json:",omitempty"` // What the other has told this one of themselves (born_talk.go),
	KnowsFavourite                                                 bool   `json:",omitempty"` // Where they like to go best,
	SeenTold                                                       int64  `json:",omitempty"` // The day they last told them whom they saw where (seen_where.go),
	BornAsked                                                      int64  `json:",omitempty"` // and the day they wouldn't say.
	GangAsked                                                      int64  `json:",omitempty"` // The day the other wouldn't say, or didn't know, about the gangs (gang_talk.go).
	Deep                                                           int    `json:",omitempty"` // Days they talked deeply (friendship.go),
	DeepSince, DeepDay                                             int64  `json:",omitempty"` // the first of them, and the last.
	DanceDay                                                       int64  `json:",omitempty"` // The night this one last asked the other to dance (night_talk.go).
}

func (b *Town) changeBond(a, z string, change func(*Bond)) {
	e := b.Entities[a]
	r := e.Bonds[z]
	change(&r)
	next := maps.Clone(e.Bonds)
	if next == nil {
		next = map[string]Bond{}
	}
	next[z] = r
	e.Bonds = next
	b.Entities[a] = e
}

func (b *Town) adults(a, z string) bool {
	if h := b.Home; h != nil && h.Reason == "cousin" && ((a == h.Owner && z == h.Host) || (a == h.Host && z == h.Owner)) {
		return false
	}
	if a == z || b.isChild(a) || b.isChild(z) || b.isFamily(a, z) || b.related(a, z) {
		return false
	}
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		if e.Kind != Actor || e.Dead {
			return false
		}
	}
	return true
}

func (b *Town) canFancy(a, z string) bool {
	if !b.adults(a, z) {
		return false
	}
	return b.matchesAttraction(a, z)
}
func (b *Town) matchesAttraction(a, z string) bool {
	who := b.Entities[z].Identity
	switch b.Entities[a].Attraction {
	case "women":
		return who == "woman" || who == "trans woman" || who == "trans-woman"
	case "men":
		return who == "man" || who == "trans man" || who == "trans-man"
	case "nonbinary", "nonbinary people":
		return who == "nonbinary person" || who == "nonbinary" || who == "trans nonbinary person" || who == "trans-nonbinary" || who == "gender fluid person" || who == "gender-fluid"
	case "any", "people of any gender":
		return true
	}
	return false
}

// Someone who feels no attraction can choose companionship on affection alone.
func (b *Town) willing(id, other string, day int64) bool {
	a := b.Entities[id]
	if !b.adults(id, other) || day <= a.Bonds[other].RefusedUntil {
		return false
	}
	need := b.askLevel(id)
	if a.Attraction == "none" || a.Attraction == "no one" {
		return a.Affection[other] >= max(likedLevel, need+b.rangeFor("companionship/"+id, 1, traitMiddle)) && !b.distrusts(id, other)
	}
	strength := a.DrawnTo[other]
	swept := b.rangeFor("swept/"+id, drawnAskCeil, maxDrawn)
	return b.canFancy(id, other) && strength >= need && (b.likes(id, other) || strength >= swept)
}

func eagerness(e SpatialEntity) int { return e.Mood + e.Outgoing - traitMiddle }
func (b *Town) declined(a, z string, day int64) {
	until := day + int64(b.rangeFor("refusal/"+a, 1, b.askLevel(a)))
	for _, p := range [][2]string{{a, z}, {z, a}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.RefusedUntil = until })
	}
}

func (b *Town) meetAgain(a, z string, day int64) {
	e := b.Entities[a]
	if e.SeenDays[z] > 1 && !e.Bonds[z].Estranged && !b.distrusts(a, z) && b.chance("friend/meet/"+a+"/"+z, uint64(day), uint64(b.rangeFor("friendly/"+a, maxOutgoing, noticeOutOf)), int64(e.Warm+b.Entities[z].Charm+e.Mood)) {
		b.warmTo(a, z)
	}
	if e.Partner == z || e.Bonds[z].Rank > 0 {
		b.changeBond(a, z, func(r *Bond) { r.Last = day })
	}
}
func (b *Town) kin(a, z string) bool {
	return b.Entities[a].Partner != z && !b.Entities[a].Bonds[z].Former && (b.related(a, z) || b.isFamily(a, z))
}
func (b *Town) bondChoices(a, z string) []DialogueChoice {
	e := b.Entities[a]
	r := e.Bonds[z]
	day := townDay(b.now)
	if a == z || !e.aware() || !b.Entities[z].aware() {
		return nil
	}
	var choices []DialogueChoice
	add := func(key string) { choices = append(choices, b.socialChoice(a, z, key, "bond")) }
	choices = append(choices, b.privateChoices(a, z)...)
	if r.LastDate > 0 {
		add("stop-dating")
	}
	if b.conflictChoices(a, z, r, add) || day <= r.RefusedUntil {
		return choices
	}
	b.commitmentChoices(a, z, r, add)
	if b.canInviteOnDate(a, z) {
		choices = append(choices, b.invitation(a, z, "casual"))
	}
	if e.Partner == z || r.Rank > 0 || b.kin(a, z) {
		if b.mourns(z) != "" || b.Entities[z].Mood < 0 {
			add("support")
		}
		if b.freeForTrip(a) && b.freeForTrip(z) && len(b.Businesses) > 0 {
			key := "time"
			if e.Partner == z {
				key = "date"
			}
			choices = append(choices, b.invitation(a, z, key))
		}
	}
	if b.kin(a, z) {
		if r.Rank == 0 {
			add("kin")
		}
	} else if e.Partner != z {
		if r.Rank == 0 && e.Affection[z] >= max(likedLevel, b.askLevel(a)) {
			add("friend")
		}
		if b.canFancy(a, z) && (e.DrawnTo[z] > 0 || b.chance("curious/"+a+"/"+z, uint64(day), noticeOutOf, int64(e.Curious+e.Mood))) {
			if b.readiness(a) <= introvertedLevel {
				add("look")
			} else {
				add("flirt")
			}
			if b.humour(a) == "tease" || b.readiness(a) >= outgoingLevel {
				add("banter")
			}
		}
	}
	for i, c := range choices {
		if c.Line.Topic == "quarrel" {
			if r, ok := b.spokenLean(a, z); ok {
				choices[i].Words = b.socialLine(a, z, r.Name)
			}
		}
	}
	return choices
}
func flirting(topic string) bool { return topic == "flirt" || topic == "look" || topic == "banter" }
func (b *Town) bondExchange(a, z string, c DialogueChoice) spatialEffect {
	topic := c.Line.Topic
	e := b.Entities[z]
	answer := "no"
	tone := "gently"
	if topic == "banter" {
		tone = "teasing"
	}
	manner := 0
	if b.ToneReception(a, z, tone) == "bristled" {
		manner = -2 - modifier(e.Nerves)
	}
	leaning := min(3, max(-3, b.loveShift(z, a, topic)+b.loveShift(a, z, topic)))
	if !b.distrusts(z, a) && b.check("bond/answer/"+z+"/"+a+"/"+topic, uint64(townDay(b.now)), b.rangeFor("bond/target/"+z, 11, 15)+modifier(e.Careful),
		e.Affection[a]/2, e.Trust[a]/2, modifier(e.Warm), modifier(b.charmNow(b.Entities[a])), e.Mood, manner, leaning) {
		answer = "yes"
	}
	if topic == "friend" && !b.likes(z, a) {
		answer = "no"
	}
	if flirting(topic) {
		if !b.canFancy(z, a) {
			// A warm reception can simply be friendly. Keep an actual no.
			if answer == "yes" {
				answer = "friendly"
			}
		} else if !b.check("flirt/notice/"+z, uint64(b.now), b.rangeFor("flirt/target/"+z, 7, 10), b.eye(z), modifier(b.charmNow(b.Entities[a]))) {
			answer = "missed"
		}
		topic = "flirt"
	}
	if topic == "casual" {
		answer = "no"
		if b.saysYesToDate(z, a, townDay(b.now)) { // casual.go
			answer = "yes"
		}
	}
	if topic == "secret" && !b.willing(z, a, townDay(b.now)) {
		answer = "no"
	}
	if topic == "open" {
		answer = "no"
		if b.willing(z, a, townDay(b.now)) && b.openAllowsDate(z, a) && b.openAllowsDate(a, z) {
			answer = "yes"
		}
	}
	if topic == "challenge" {
		if !e.Bonds[a].Secret || b.chance("excuse/"+z, uint64(b.now), noticeOutOf, int64(e.Careful+e.Nerves)) {
			answer = "no"
		} else {
			answer = "yes"
		}
	}
	if topic == "confess" || topic == "tell-date" || topic == "rumour-date" {
		answer = "yes"
	}
	if unilateral(topic) {
		answer = "yes"
	}
	reply := topic + "-" + answer
	if r := b.Entities[a].Bonds[z]; topic == "tell-date" && r.Rank > 0 && !r.Estranged {
		reply = "confide-yes"
	}
	if (topic == "tell-date" || topic == "rumour-date") && b.aboutTheirPartner(z, b.Entities[a].DateEvidence) {
		reply = "partner-told"
	}
	if topic == "quarrel" {
		if r, ok := b.spokenLean(a, z); ok {
			reply = r.Name + "-back" // Answer the complaint that was made.
		}
	}
	x := Exchange{Statement: c.Line, Words: c.Words, Delivery: answer}
	if flirting(c.Line.Topic) && answer == "friendly" {
		x.Reply = b.flirtAnswer(z, a, c.Line.Topic, answer)
	} else {
		x.Reply = b.socialLine(z, a, reply)
	}
	effect := b.socialEffect(a, z, x)
	if r, ok := b.spokenLean(a, z); ok {
		b.traceShadow(a, z, r)
		effect.payload.Shadow = &ShadowEvidence{Speaker: r}
	}
	return effect
}
func (b *Town) applyBond(e Event) {
	x := e.Payload.Dialogue
	a, z := e.ActorID, e.Payload.Target
	if x.Statement.Intent == "personal" && x.Statement.Topic == "wed-news" {
		b.toldWedding(a, z)
	}
	if x.Statement.Intent != "bond" {
		return
	}
	day := townDay(e.Tick)
	topic := x.Statement.Topic
	if x.Delivery == "pending" {
		b.changeBond(z, a, func(r *Bond) { r.Offer = topic; r.OfferTick = e.Tick })
		b.changeBond(a, z, func(r *Bond) { r.LastTalk = e.Tick })
		return
	}
	b.changeBond(a, z, func(r *Bond) { r.Offer = ""; r.OfferTick = 0 })
	if b.applyDisclosure(e) {
		return
	}
	if b.applyConflict(e) {
		return
	}
	if topic == "outing" {
		b.seeDate(e)
		b.finishTrip(a, z, x.Delivery == "yes")
		return
	}
	if x.Delivery == "yes" && (topic == "secret" || topic == "open" || topic == "time" || topic == "date" || topic == "casual") {
		b.arrangeTrip(a, z, topic, e.Tick)
	}
	if x.Delivery == "yes" {
		b.commitTogether(e)
	}
	if x.Delivery == "no" {
		b.declined(a, z, day)
	}
	for _, p := range [][2]string{{a, z}, {z, a}} {
		id, other := p[0], p[1]
		b.changeBond(id, other, func(r *Bond) {
			r.LastTalk = e.Tick
			r.Last = day
			if x.Delivery == "yes" && topic == "support" {
				r.Support++
			}
			if x.Delivery == "yes" && (topic == "friend" || topic == "kin") {
				r.Since = day
				r.Rank = 1
			}
		})
		if x.Delivery != "yes" {
			continue
		}
		b.warmTo(id, other)
		if flirting(topic) && b.canFancy(id, other) {
			b.growClose(id, other, day)
		}
	}
}
func (b *Town) bondReactions(e Event) []reaction {
	x := e.Payload.Dialogue
	a, z := e.ActorID, e.Payload.Target
	if x.Delivery == "pending" || x.Delivery == "friendly" {
		return nil
	}
	if x.Statement.Topic == "challenge" || x.Statement.Topic == "confess" || x.Statement.Topic == "tell-date" || x.Statement.Topic == "rumour-date" {
		return nil
	}
	if x.Statement.Topic == "quarrel" {
		return []reaction{{who: a, about: z, kind: memoryQuarel, feeling: feelIrritated, steps: b.rangeFor("argument/"+a, 1, maxFeeling)}, {who: z, about: a, kind: memoryQuarel, feeling: feelIrritated, steps: b.rangeFor("argument/"+z, 1, maxFeeling)}}
	}
	if unilateral(x.Statement.Topic) {
		return nil
	}
	if x.Delivery != "yes" && x.Statement.Topic == "outing" {
		return []reaction{{who: a, about: z, feeling: feelLow, steps: 1}, {who: z, about: a, feeling: feelIrritated, steps: 1}}
	}
	if flirting(x.Statement.Topic) && x.Statement.Tone == "no" && x.Delivery == "no" {
		// The person whose advance was declined is listening to the answer.
		return []reaction{{who: z, about: a, feeling: feelEmbarrassed, steps: b.rangeFor("rebuff/"+z, 1, maxFeeling)}}
	}
	if x.Delivery != "yes" {
		return []reaction{{who: a, about: z, feeling: feelEmbarrassed, steps: b.rangeFor("rebuff/"+a, 1, maxFeeling), ownLine: true}}
	}
	return []reaction{{who: a, about: z, feeling: feelPleased, steps: b.rangeFor("welcome/"+a, 1, maxFeeling), ownLine: true}, {who: z, about: a, feeling: feelPleased, steps: 1}}
}
func (b *Town) bondTurn(scope Scope, a string, tick int64, planned spatialEffect) spatialEffect {
	e := b.Entities[a]
	if planned.kind != "" || tick%regularEvery != 0 || !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(a, tick) || b.famished(a) || b.Phrases["social-friend"] == "" || b.inAnyClose(a) {
		return planned
	}
	if !b.chance("bond/try/"+a, uint64(tick), noticeOutOf, int64(e.Outgoing+e.Charm+e.Mood)) {
		return planned
	}
	var view sight
	for _, z := range b.sortedActors() {
		if a == z || !inReach(e.Placement.Cell, b.Entities[z].Placement.Cell) || !b.Entities[z].aware() || b.inAnyClose(z) {
			continue
		}
		if view.b == nil { // Looking costs more than measuring, and most people have nobody beside them.
			var err error
			if view, err = b.sightOf(scope, a); err != nil {
				return planned
			}
		}
		if !view.hasTarget(z) {
			continue
		}
		if t := e.Bonds[z].LastTalk; t > 0 && townDay(t) == townDay(tick) {
			continue
		}
		choices := b.residentBonds(a, z)
		if len(choices) == 0 {
			continue
		}
		c := choices[seededSample(b.Seed, "bond/pick/"+a+"/"+z, uint64(tick))%uint64(len(choices))]
		return b.personalExchange(a, z, c)
	}
	return planned
}
