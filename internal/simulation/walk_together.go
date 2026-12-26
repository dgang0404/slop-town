// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Walking with someone (docs/plans/travel.md; owner, 20 December 2026). One
// person asks another to come along. They say yes or no by their nature, how
// well they know the one asking, how they feel and whether they're busy. Then
// they keep beside each other a step at a time, and talk on the way. Either
// can leave at any time, without a reason. The player and townsfolk ask,
// answer, lead and follow by the same rules.
//
// Up to a handful can walk together. One leads, and the others each keep
// beside them: each joins by their own yes, and leaves without ending the
// walk for the rest. When the leader goes, the walk is over.

// ActionWalkWith asks someone to walk along, or goes along with whoever is
// leading. With Body "part" it ends the walk.
const ActionWalkWith ActionKind = "walk_with"

// SharedWalk is one person's side of a walk. A companion's Other is whoever
// leads; the leader's is their first companion, with the rest in Party.
type SharedWalk struct {
	Other  string
	Party  []string `json:",omitempty"`
	Leads  bool     `json:",omitempty"`
	Runs   bool     `json:",omitempty"` // A companion who said yes to running.
	Hike   bool     `json:",omitempty"` // Out along the trail to its end (hiking.go).
	Place  string   `json:",omitempty"` // Where they're headed, when a townsperson leads: a business's floor.
	Inside bool     `json:",omitempty"` // Headed in, not only to its door.
	From   string   `json:",omitempty"` // The building they set out from.
	Since  int64
	Until  int64
	Apart  int64  `json:",omitempty"` // When they lost each other.
	Said   int64  `json:",omitempty"` // When this one last said something on the way.
	Passed string `json:",omitempty"` // The last place they remarked on.
}

// WalkAsk is a question the player hasn't answered yet.
type WalkAsk struct {
	From   string
	Place  string // Where they said they were going.
	Inside bool   `json:",omitempty"`
	Run    bool   `json:",omitempty"`
	Hike   bool   `json:",omitempty"` // For a hike out along the trail (hiking.go).
	Join   bool   `json:",omitempty"` // They asked to come along, not to be followed.
	Tick   int64
}

const walkTopic = "walk-" // Every line about walking together starts with this.

// The player's answers to being asked along.
var (
	WalkYesLine = SpeechLine{Intent: "personal", Topic: walkTopic + "yes", Tone: "plain"}
	WalkNoLine  = SpeechLine{Intent: "personal", Topic: walkTopic + "no", Tone: "plain"}
)

// asksToWalk reports whether a line asks for company, at any pace.
func asksToWalk(topic string) bool {
	return topic == walkTopic+"ask" || topic == walkTopic+"ask-run" || topic == walkTopic+"ask-hike" || topic == walkTopic+"join"
}

// walkFree reports whether someone could set off on a walk now.
func (b *Town) walkFree(id string) bool {
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil != 0 || e.WalkWith != nil || e.Fatigue >= fatigueLimit || b.residentBusy(id, b.now) || b.playingSport(id) != "" || b.inFootball(id) {
		return false
	}
	if id == b.playerID() {
		return true // Being late for work is the player's own choice.
	}
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return false
	}
	if p := e.Promise; p != nil && p.Kind == promiseMeet && p.Coming && p.Meet >= b.now {
		return false // Waiting about for a meeting they mean to keep (promises.go).
	}
	return b.freeForTrip(id) && !b.famished(id) && !b.bedDue(id, e, b.now) && (b.isTownsfolk(id) || b.castAway(id, b.now))
}

// companions are the people a leader has with them.
func (b *Town) companions(leader string) []string {
	w := b.Entities[leader].WalkWith
	if w == nil || !w.Leads {
		return nil
	}
	return append([]string{w.Other}, w.Party...)
}

// walkLeader is who leads the walk this person is on, or "".
func (b *Town) walkLeader(id string) string {
	switch w := b.Entities[id].WalkWith; {
	case w == nil:
		return ""
	case w.Leads:
		return id
	default:
		return w.Other
	}
}

// walkCompany is everyone else on the walk this person is on.
func (b *Town) walkCompany(id string) []string {
	leader := b.walkLeader(id)
	if leader == "" {
		return nil
	}
	return slices.DeleteFunc(append([]string{leader}, b.companions(leader)...), func(other string) bool { return other == id })
}

// walkRoom reports whether a leader would take another along: four at most,
// and fewer for someone who likes a quiet walk.
func (b *Town) walkRoom(leader string) bool {
	most := 4
	if leader != b.playerID() {
		most = b.rangeFor("walk/party/"+leader, 2, 4)
		if out := b.outgoingNow(leader); out > 0 && out <= introvertedLevel {
			most = 2
		}
	}
	return len(b.companions(leader)) < most
}

// mayLead reports whether someone could take another person along now.
func (b *Town) mayLead(id string) bool {
	if b.Entities[id].WalkWith == nil {
		return b.walkFree(id)
	}
	return b.Entities[id].aware() && b.walkLeader(id) == id && b.walkRoom(id)
}

// mayAskToWalk reports whether one could ask the other along at all. A child
// walks only with family.
func (b *Town) mayAskToWalk(id, other string) bool {
	return b.mayMeetForWalk(id, other) && b.Entities[other].WalkWith == nil && b.mayLead(id)
}

// mayAskToJoin reports whether one could ask to come along on a walk the
// other is already on.
func (b *Town) mayAskToJoin(id, other string) bool {
	leader := b.walkLeader(other)
	return leader != "" && b.mayMeetForWalk(id, other) && b.mayMeetForWalk(id, leader) && b.walkFree(id) && b.walkRoom(leader)
}

func (b *Town) mayMeetForWalk(id, other string) bool {
	if id == other || b.Entities[other].Kind != Actor || !b.Entities[other].aware() || !b.knowsForTalk(id, other) {
		return false
	}
	return !b.isChild(id) && !b.isChild(other) || b.kin(id, other)
}

// walkAnswer is someone's answer to being asked along: "yes", "no", or
// "busy". They mean it for an hour or more, however often they're asked.
func (b *Town) walkAnswer(id, asker string, run bool) string {
	if !b.walkFree(id) {
		return "busy"
	}
	if run && !b.mayRun(b.Entities[id]) {
		return "no"
	}
	return b.walkWelcome(id, asker, b.walkCompany(asker), run)
}

// walkWelcome is how someone feels about walking with whoever asks, and with
// the others who'd be there. Nobody has to walk with someone they're at odds
// with, and a crowd suits some more than others.
func (b *Town) walkWelcome(id, asker string, others []string, run bool) string {
	key, pace := "walk/answer/", 0
	if run {
		key, pace = "run/answer/", b.runWelcome(id) // Asked another thing, they think again.
	}
	return b.walkWelcomeAt(id, asker, others, key, pace)
}

// walkWelcomeAt is walkWelcome for a walk of some kind: a run, a hike.
func (b *Town) walkWelcomeAt(id, asker string, others []string, key string, pace int) string {
	e := b.Entities[id]
	friends := 0
	for _, other := range append([]string{asker}, others...) {
		if r := e.Bonds[other]; r.AtOdds || r.Estranged || b.distrusts(id, other) {
			return "no"
		}
		if other != asker && b.likes(id, other) {
			friends++
		}
	}
	crowd := 0
	switch out := b.outgoingNow(id); {
	case out >= outgoingLevel:
		crowd = len(others)
	case out > 0 && out <= introvertedLevel:
		crowd = -2 * len(others)
	}
	means := int64(b.rangeFor("walk/means/"+id, 60, 180))
	if b.check(key+id+"/"+asker, uint64(b.now/means), b.rangeFor("walk/target/"+id, 8, 13)+modifier(e.Careful),
		min(e.Affection[asker]/2, 4), e.Trust[asker]/2, modifier(e.Warm), modifier(b.outgoingNow(id)), modifier(b.charmNow(b.Entities[asker])), e.Mood, -e.Fatigue/2, crowd, friends, pace) {
		return "yes"
	}
	return "no"
}

// joinAnswer is the answer of someone on a walk to a person asking to come
// along. The others have to get on with them too.
func (b *Town) joinAnswer(id, asker string) string {
	for _, other := range b.walkCompany(id) {
		if r := b.Entities[other].Bonds[asker]; r.AtOdds || r.Estranged {
			return "no"
		}
	}
	for _, other := range b.walkCompany(id) {
		if r := b.Entities[asker].Bonds[other]; r.AtOdds || r.Estranged {
			return "no"
		}
	}
	return b.walkWelcome(id, asker, nil, false)
}

// askedToWalk reports whether this person's question still waits for an answer.
func (b *Town) askedToWalk(id, by string) bool {
	a := b.Entities[id].WalkAsked
	return a != nil && a.From == by && b.now-a.Tick <= int64(b.rangeFor("walk/waits/"+by, 5, 10))
}

func (b *Town) walkLine(id, other, key, fallback string) string {
	return b.walkLineOf(id, other, b.theName(other), key, fallback)
}

// walkLineOf is a line about several people at once, or one.
func (b *Town) walkLineOf(id, other, who, key, fallback string) string {
	vars := map[string]string{"who": who, "place": ""}
	if w := b.Entities[id].WalkWith; w != nil && w.Place != "" {
		vars["place"] = b.placeName(w.Place)
	}
	return capitalized(b.lineAt(walkTopic+key, fallback, vars, wordMoment{person: id, key: other, tick: b.now}))
}

// walkChoices are the lines about walking together that fit now.
func (b *Town) walkChoices(id, other string) []DialogueChoice {
	line := func(key, words, fallback string) DialogueChoice {
		return DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: walkTopic + key, Tone: "plain"}, Words: b.walkLine(id, other, words, fallback)}
	}
	if b.askedToWalk(id, other) {
		no := line("no", "no", "Not just now, thanks.")
		if b.Entities[id].WalkAsked.Join {
			no = line("no", "join-no", "We'd sooner be on our own, if you don't mind.")
			if leader := b.walkLeader(id); leader != "" && b.walkFree(other) && b.walkRoom(leader) {
				return []DialogueChoice{line("yes", "join-yes", "Of course. Come along."), no}
			}
			return []DialogueChoice{no}
		}
		if !b.walkFree(id) || !b.mayLead(other) {
			return []DialogueChoice{no}
		}
		if b.Entities[id].WalkAsked.Run {
			if !b.mayRun(b.Entities[id]) {
				return []DialogueChoice{no}
			}
			return []DialogueChoice{line("yes", "run-yes", "Yes, let's run."), no}
		}
		if b.Entities[id].WalkAsked.Hike {
			if !b.hikeOffered(id) {
				return []DialogueChoice{no}
			}
			return []DialogueChoice{line("yes", "hike-yes", "Yes, let's go for a hike."), no}
		}
		return []DialogueChoice{line("yes", "yes", "Yes, let's walk."), no}
	}
	switch {
	case slices.Contains(b.walkCompany(id), other):
		return []DialogueChoice{line("part", "part", "I'll leave you here.")}
	case b.mayAskToWalk(id, other) && b.walkFree(other): // Not asked of someone who couldn't come now (owner, 26 December 2026).
		choices := []DialogueChoice{b.walkAskChoice(id, other, false)}
		if b.mayAskToRun(id) {
			choices = append(choices, b.walkAskChoice(id, other, true))
		}
		if b.mayAskToHike(id) {
			choices = append(choices, b.hikeAskChoice(id, other)) // hiking.go
		}
		return choices
	case b.mayAskToJoin(id, other):
		return []DialogueChoice{line("join", "join", "May I walk with you?")}
	}
	return nil
}

// walkPlace is somewhere worth walking to from here: not the door they're
// standing at, nor where either works. They go in where there's a table and
// it's open; otherwise it's a walk as far as its door.
func (b *Town) walkPlace(id, other string, tick int64) (place string, inside bool) {
	at := b.Entities[id].Placement.Cell
	if bz := b.businessAt(at); bz != nil {
		at = bz.Outside
	}
	var places []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		near := bz.Outside.FloorID == at.FloorID && manhattanDistance(bz.Outside, at) <= 5
		if !near && !bz.Shut && !worksAt(bz, id) && !worksAt(bz, other) {
			places = append(places, bz.FloorID)
		}
	}
	if len(places) == 0 {
		return "", false
	}
	slices.Sort(places)
	place = places[seededSample(b.Seed, "walk/place/"+id+"/"+other, uint64(townDay(tick)))%uint64(len(places))]
	return place, b.hasTable(place) && b.placeOpen(place, tick)
}

// walkGoal is where someone would be asking the other to come.
func (b *Town) walkGoal(id, other string, tick int64) (place string, inside bool) {
	if w := b.Entities[id].WalkWith; w != nil {
		return w.Place, w.Inside
	}
	if id == b.playerID() {
		return "", false // The player leads where they like.
	}
	return b.walkPlace(id, other, tick)
}

// mayAskToRun reports whether someone could ask for a run instead: out of
// doors, with the legs for it, and not in the middle of a walk.
func (b *Town) mayAskToRun(id string) bool {
	e := b.Entities[id]
	return b.mayRun(e) && b.building(e.Placement.Cell) == "" && (e.WalkWith == nil || e.Running)
}

func (b *Town) walkAskChoice(id, other string, run bool) DialogueChoice {
	c := DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: walkTopic + "ask", Tone: "plain"}}
	place, _ := b.walkGoal(id, other, b.now)
	if run {
		c.Line.Topic = walkTopic + "ask-run"
	}
	switch {
	case run && place != "":
		c.Words = b.lineAt(walkTopic+"run-place", "Will you run with me to {place}?", map[string]string{"place": b.placeName(place)}, wordMoment{person: id, key: other, tick: b.now})
	case run:
		c.Words = b.walkLine(id, other, "run-ask", "Will you run with me?")
	case place != "":
		c.Words = b.lineAt(walkTopic+"ask-place", "Will you walk with me to {place}?", map[string]string{"place": b.placeName(place)}, wordMoment{person: id, key: other, tick: b.now})
	case b.Entities[id].WalkWith != nil:
		c.Words = b.walkLine(id, other, "ask-us", "Will you walk with us?")
	default:
		c.Words = b.walkLine(id, other, "ask", "Will you walk with me?")
	}
	return c
}

// walkTalk is asking, answering, or parting.
func (b *Town) walkTalk(id, other string, c DialogueChoice) spatialEffect {
	x := Exchange{Statement: c.Line, Words: c.Words}
	told := ""
	player := b.playerID()
	switch c.Line.Topic {
	case walkTopic + "ask", walkTopic + "ask-run", walkTopic + "ask-hike":
		run := c.Line.Topic == walkTopic+"ask-run"
		if other == player {
			x.Delivery = "pending"
			break
		}
		x.Delivery = b.walkAnswer(other, id, run)
		if c.Line.Topic == walkTopic+"ask-hike" {
			x.Delivery = b.hikeAnswer(other, id) // hiking.go
		}
		switch x.Delivery {
		case "yes":
			x.Reply = b.walkLine(other, id, "yes", "Yes, let's walk.")
			if run {
				x.Reply = b.walkLine(other, id, "run-yes", "Yes, let's run.")
			}
			if c.Line.Topic == walkTopic+"ask-hike" {
				x.Reply = b.walkLine(other, id, "hike-yes", "Yes, let's go for a hike.")
			}
			told = b.walkLine(id, other, "beside", "{who} comes along beside you.")
		case "busy":
			x.Reply = b.walkLine(other, id, "busy", "I can't just now.")
		default:
			x.Reply = b.walkLine(other, id, "no", "Not just now, thanks.")
			if run {
				x.Reply = b.walkLine(other, id, "run-no", "Not at a run. My legs won't have it.")
			}
			if c.Line.Topic == walkTopic+"ask-hike" {
				x.Reply = b.walkLine(other, id, "hike-no", "Not a hike, not today.")
			}
		}
	case walkTopic + "join":
		if other == player {
			x.Delivery = "pending"
			break
		}
		x.Delivery = b.joinAnswer(other, id)
		if x.Delivery == "yes" {
			x.Reply = b.walkLine(other, id, "join-yes", "Of course. Come along.")
			told = b.walkLine(id, b.walkLeader(other), "joined", "You fall in with them. Walk with {who} to keep up.")
		} else {
			x.Reply = b.walkLine(other, id, "join-no", "We'd sooner be on our own, if you don't mind.")
		}
	case walkTopic + "yes":
		place := ""
		if a := b.Entities[id].WalkAsked; a != nil {
			if a.Join {
				x.Reply = b.walkLine(other, id, "join-thanks", "Thank you. I could do with the company.")
				told = b.walkLine(id, other, "beside", "{who} comes along beside you.")
				break
			}
			place = a.Place
			if a.Hike {
				x.Reply = b.walkLine(other, id, "off", "Good. Come on, then.")
				told = b.lineAt(walkTopic+"hike-off", "You set off together for a hike along {trail}. Walk with {who} to keep up.", map[string]string{"trail": b.trailName(), "who": b.theName(other)}, wordMoment{person: id, key: other, tick: b.now})
				break
			}
		}
		x.Reply = b.walkLine(other, id, "off", "Good. Come on, then.")
		told = b.lineAt(walkTopic+"set-off", "You set off together for {place}. Walk with {who} to keep up.", map[string]string{"place": b.placeName(place), "who": b.theName(other)}, wordMoment{person: id, key: other, tick: b.now})
	case walkTopic + "no":
		x.Reply = b.walkLine(other, id, "fine", "Another time, then.")
	case walkTopic + "part", walkTopic + "part-all":
		x.Reply = b.walkLine(other, id, "bye", "All right. See you.")
	}
	effect := b.socialEffect(id, other, x)
	if told != "" {
		effect.message += "\n" + told
	}
	return effect
}

// applyWalk is what a line about walking together changes.
func (b *Town) applyWalk(e Event) {
	x := e.Payload.Dialogue
	if x.Statement.Intent != "personal" || !strings.HasPrefix(x.Statement.Topic, walkTopic) {
		return
	}
	saved := b.now
	b.now = e.Tick // Who is busy or due at work is asked of this minute.
	defer func() { b.now = saved }()
	id, other := e.ActorID, e.Payload.Target
	answered := func() {
		me := b.Entities[id]
		me.WalkAsked = nil
		b.Entities[id] = me
	}
	switch x.Statement.Topic {
	case walkTopic + "ask", walkTopic + "ask-run", walkTopic + "ask-hike", walkTopic + "join":
		run := x.Statement.Topic == walkTopic+"ask-run"
		hike := x.Statement.Topic == walkTopic+"ask-hike"
		join := x.Statement.Topic == walkTopic+"join"
		me := b.Entities[id]
		me.WalkAskDays = setDay(me.WalkAskDays, other, townDay(e.Tick))
		b.Entities[id] = me
		switch x.Delivery {
		case "pending":
			them := b.Entities[other]
			them.WalkAsked = &WalkAsk{From: id, Join: join, Run: run, Hike: hike, Tick: e.Tick}
			if !join && !hike {
				them.WalkAsked.Place, them.WalkAsked.Inside = b.walkGoal(id, other, e.Tick)
			}
			b.Entities[other] = them
		case "yes":
			if join {
				b.startWalk(b.walkLeader(other), id, "", false, e.Tick)
				break
			}
			if hike {
				b.startWalk(id, other, "", false, e.Tick)
				b.startHike(id, other, e.Tick) // hiking.go
				break
			}
			place, inside := b.walkGoal(id, other, e.Tick)
			b.startWalk(id, other, place, inside, e.Tick)
			if run {
				b.startRun(id, other)
			}
		}
	case walkTopic + "yes":
		asked := b.Entities[id].WalkAsked
		answered()
		switch {
		case asked == nil:
		case asked.Join:
			if leader := b.walkLeader(id); leader != "" && b.walkFree(other) && b.walkRoom(leader) {
				b.startWalk(leader, other, "", false, e.Tick)
			}
		case b.walkFree(id) && b.mayLead(other):
			b.startWalk(other, id, asked.Place, asked.Inside, e.Tick)
			if asked.Run {
				b.startRun(other, id)
			}
			if asked.Hike {
				b.startHike(other, id, e.Tick) // hiking.go
			}
		}
	case walkTopic + "no":
		answered()
	case walkTopic + "part":
		if b.walkLeader(id) == id {
			b.endWalk(other, id, e.Tick, true) // The leader goes on with the rest.
		} else {
			b.endWalk(id, b.walkLeader(id), e.Tick, true)
		}
	case walkTopic + "part-all":
		for _, companion := range b.companions(id) {
			b.endWalk(companion, id, e.Tick, true)
		}
	}
}

// startWalk sets someone off beside a leader, who may have others along.
func (b *Town) startWalk(leader, other, place string, inside bool, tick int64) {
	a, z := min(leader, other), max(leader, other)
	walk := SharedWalk{Since: tick, Until: tick + int64(b.rangeFor("walk/length/"+a+"/"+z, 25, 70)), Said: tick, From: b.building(b.Entities[leader].Placement.Cell), Place: place, Inside: inside}
	lead := walk
	lead.Other, lead.Leads = other, true
	if w := b.Entities[leader].WalkWith; w != nil {
		lead = *w
		lead.Party = append(slices.Clone(w.Party), other)
		walk.Place, walk.Inside = w.Place, w.Inside
	}
	walk.Other = leader
	for id, w := range map[string]*SharedWalk{leader: &lead, other: &walk} {
		e := b.Entities[id]
		e.WalkWith, e.Seated = w, false
		if id == other {
			e.WalkAsked = nil
		}
		b.Entities[id] = e
	}
}

// startRun has two people who have just agreed to it set off at a run.
func (b *Town) startRun(leader, other string) {
	e := b.Entities[leader]
	e.Running = b.mayRun(e)
	b.Entities[leader] = e
	them := b.Entities[other]
	w := *them.WalkWith
	w.Runs = true
	them.WalkWith = &w
	b.Entities[other] = them
}

// endWalk is a companion leaving the walk. The rest go on, if there are any.
// A walk of any length is time well spent with everyone on it, once a day
// with the same person.
func (b *Town) endWalk(id, leader string, tick int64, together bool) {
	w := b.Entities[id].WalkWith
	if w == nil || w.Leads || w.Other != leader {
		return
	}
	others := b.walkCompany(id)
	e := b.Entities[id]
	e.WalkWith = nil
	b.Entities[id] = e
	day := townDay(tick)
	for _, other := range others {
		since := w.Since
		if theirs := b.Entities[other].WalkWith; theirs != nil {
			since = max(since, theirs.Since)
		}
		for _, p := range [][2]string{{id, other}, {other, id}} {
			e := b.Entities[p[0]]
			if !together || e.Dead || tick-since < int64(b.rangeFor("walk/enough/"+p[0], 8, 15)) || e.WalkDays[p[1]] == day {
				continue
			}
			e.WalkDays = setDay(e.WalkDays, p[1], day)
			b.Entities[p[0]] = e
			b.warmTo(p[0], p[1])
		}
	}
	b.leaveBehind(leader, id)
}

// leaveBehind takes someone off a leader's walk, which ends with the last.
func (b *Town) leaveBehind(leader, id string) {
	e := b.Entities[leader]
	if e.WalkWith == nil || !e.WalkWith.Leads {
		return
	}
	left := slices.DeleteFunc(b.companions(leader), func(other string) bool { return other == id })
	e.WalkWith = e.WalkWith.with(left)
	b.Entities[leader] = e
}

// with is a leader's side of the walk with these companions, or nil for none.
func (w SharedWalk) with(companions []string) *SharedWalk {
	if len(companions) == 0 {
		return nil
	}
	w.Other, w.Party = companions[0], nil
	if len(companions) > 1 {
		w.Party = slices.Clone(companions[1:])
	}
	return &w
}

// building is the home or business someone is in, or "" out of doors.
func (b *Town) building(at CellPosition) string {
	if h := b.homeAt(at); h != nil {
		return h.FloorID
	}
	if bz := b.businessAt(at); bz != nil {
		return bz.FloorID
	}
	return ""
}

// walkAnswerRunning is whether someone already walking along cares to run.
func (b *Town) walkAnswerRunning(id, leader string) string {
	if !b.mayRun(b.Entities[id]) {
		return "no"
	}
	others := slices.DeleteFunc(b.walkCompany(id), func(other string) bool { return other == leader })
	return b.walkWelcome(id, leader, others, true)
}

// walkEnds is why a walk is over for a companion: "arrived", "due", "tired",
// "pace", "time", "home", "lost" or "gone", or "" while it goes on.
func (b *Town) walkEnds(id string, tick int64) string {
	w := b.Entities[id].WalkWith
	if !slices.Contains(b.companions(w.Other), id) {
		return "gone"
	}
	for _, p := range []string{id, w.Other} {
		e := b.Entities[p]
		if !e.aware() || e.HeldUntil != 0 {
			return "gone"
		}
		if p == b.playerID() {
			continue // They leave when they like.
		}
		switch {
		case b.dueAtWork(p, tick) || b.onShift(p) || b.bedDue(p, e, tick):
			return "due"
		case e.Fatigue >= fatigueLimit:
			return "tired"
		}
	}
	if b.Entities[w.Other].Running && !w.Runs && id != b.playerID() && b.walkAnswerRunning(id, w.Other) != "yes" {
		return "pace" // Nobody is made to run because the one in front does.
	}
	mine, theirs := b.Entities[id].Placement.Cell, b.Entities[w.Other].Placement.Cell
	here, there := b.building(mine), b.building(theirs)
	for _, at := range []CellPosition{mine, theirs} {
		if h := b.homeAt(at); h != nil && h.FloorID != w.From {
			return "home" // One of them has gone in, and the other isn't asked in by walking there.
		}
	}
	switch {
	case here != "" && here == there && here != w.From:
		return "arrived"
	case w.Place != "" && !w.Inside && here == "" && there == "" && b.byDoorOf(w.Place, mine) && b.byDoorOf(w.Place, theirs):
		return "arrived"
	case tick >= w.Until:
		return "time"
	case w.Apart > 0 && tick-w.Apart >= int64(b.rangeFor("walk/lost/"+min(id, w.Other), 5, 12)):
		return "lost"
	}
	return ""
}

func (b *Town) byDoorOf(place string, at CellPosition) bool {
	bz := b.businessOn(place)
	return bz != nil && (at == bz.Outside || manhattanDistance(at, bz.Outside) <= 2 && at.FloorID == bz.Outside.FloorID)
}

// advanceWalks ends the walks that are over, for each companion on their own
// account, and notices who has lost whom.
func (b *Town) advanceWalks(primary Event, events []Event, tick int64) []Event {
	player := b.playerID()
	before := b.walkLeader(player)
	told := map[string][]string{} // Who the player hears of leaving, by why.
	var order []string
	tell := func(why, who string) {
		if len(told[why]) == 0 {
			order = append(order, why)
		}
		told[why] = append(told[why], who)
	}
	for _, id := range b.sortedActors() {
		w := b.Entities[id].WalkWith
		if w == nil {
			continue
		}
		if w.Leads { // Anyone who has gone off without a word.
			for _, other := range b.companions(id) {
				if theirs := b.Entities[other].WalkWith; theirs == nil || theirs.Leads || theirs.Other != id {
					b.leaveBehind(id, other)
				}
			}
			continue
		}
		leader, why := w.Other, b.walkEnds(id, tick)
		if why == "" {
			mine, theirs := b.Entities[id].Placement.Cell, b.Entities[leader].Placement.Cell
			apart := b.building(mine) != b.building(theirs) || mine.FloorID == theirs.FloorID && manhattanDistance(mine, theirs) > 8
			runs := w.Runs || b.Entities[leader].Running // Those who won't have left by now.
			if apart != (w.Apart > 0) || runs != w.Runs {
				next := *w
				next.Runs = runs
				if apart != (w.Apart > 0) {
					next.Apart = 0
					if apart {
						next.Apart = tick
					}
				}
				e := b.Entities[id]
				e.WalkWith = &next
				b.Entities[id] = e
			}
			continue
		}
		b.endWalk(id, leader, tick, why != "lost" && why != "gone")
		if why == "arrived" {
			b.staysAwhile(id, tick)
			b.staysAwhile(leader, tick)
		}
		switch {
		case id == player:
			tell(why, leader)
		case leader == player || before == leader:
			tell(why, id)
		}
		if id != player && leader != player {
			events = append(events, primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", "walk_ended", EventPayload{Target: leader}))
		}
	}
	over := before != "" && b.Entities[player].WalkWith == nil
	for i, why := range order {
		kind := "walk_left"
		if over && i == len(order)-1 {
			kind = "walk_ended" // The last of them: it stops the player.
		}
		who := told[why]
		key, lines := "end-"+why, walkEndLines
		if len(who) > 1 && walkEndsMany[why] != "" {
			key, lines = key+"-many", walkEndsMany
		}
		line := b.walkLineOf(player, who[0], b.cardNames(who), key, lines[why])
		events = append(events, primary.child(primary.Sequence+uint64(len(events))+1, who[0], "spatial", kind, EventPayload{Target: player, Body: line}))
	}
	return events
}

// How a walk ends, for a save without walking.sql's words.
var (
	walkEndLines = map[string]string{
		"arrived": "You and {who} are there.", "due": "{who} has somewhere to be, and leaves you here.",
		"tired": "{who} is worn out, and stops here.", "pace": "{who} would sooner walk, and lets you run on.", "time": "{who} has walked far enough, and says goodbye.",
		"home": "You part from {who} at the door.", "lost": "You've lost {who}.", "gone": "You're not walking with {who} any more.",
	}
	walkEndsMany = map[string]string{
		"due": "{who} have somewhere to be, and leave you here.", "tired": "{who} are worn out, and stop here.", "pace": "{who} would sooner walk, and let you run on.",
		"time": "{who} have walked far enough, and say goodbye.", "lost": "You've lost {who}.",
	}
)

// staysAwhile keeps a townsperson who has walked to a shop or a café there
// for the usual length of a visit, instead of turning straight round.
func (b *Town) staysAwhile(id string, tick int64) {
	e := b.Entities[id]
	bz := b.businessAt(e.Placement.Cell)
	if bz == nil || !b.isTownsfolk(id) || id == b.playerID() || tick < e.VisitUntil {
		return
	}
	day := townDay(tick)
	e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = bz.FloorID, day, day, tick+b.visitLength(id, day)
	b.Entities[id] = e
}

// walkTurn is a townsperson's minute on a walk: a step on, a wait for whoever
// is slower, or a few words.
func (b *Town) walkTurn(scope Scope, id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	w := e.WalkWith
	if w == nil || id == b.playerID() {
		return spatialEffect{}, false
	}
	at, theirs := e.Placement.Cell, b.Entities[w.Other].Placement.Cell
	beside := inReach(at, theirs)
	if effect := b.walkInvite(id, tick); effect.kind != "" {
		return effect, true
	}
	near := slices.DeleteFunc(b.walkCompany(id), func(other string) bool {
		return other == b.playerID() || !inReach(at, b.Entities[other].Placement.Cell)
	})
	if len(near) > 0 && tick-w.Said >= b.walkSilence(id, w) {
		other := near[seededSample(b.Seed, "walk/talks/"+id, uint64(tick))%uint64(len(near))]
		next := *w
		next.Said = tick
		e.WalkWith = &next
		b.Entities[id] = e
		me, them := b.Entities[id], b.Entities[other]
		talk := b.pairConversation(Event{Scope: scope, Tick: tick}, id, other)
		if talk.kind != "" && talk.entityID == id && talk.payload.Target == other {
			return talk, true
		}
		b.Entities[id], b.Entities[other] = me, them // Nothing new to say this time.
	}
	if !w.Leads {
		if beside {
			return spatialEffect{}, true
		}
		return b.catchUp(id, e, theirs, act), true
	}
	for _, other := range b.companions(id) {
		if theirs := b.Entities[other].Placement.Cell; !inReach(at, theirs) && (b.building(at) != b.building(theirs) || manhattanDistance(at, theirs) > 2) {
			return spatialEffect{}, true // Waits for whoever is slowest.
		}
	}
	if w.Hike {
		return b.hikeLead(id, e, act) // Out along the trail (hiking.go).
	}
	bz := b.businessOn(w.Place)
	if bz == nil || b.building(at) == w.Place {
		return spatialEffect{}, true
	}
	if b.building(at) != "" {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if w.Inside {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: w.Place}}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == bz.Outside })
	if !ok {
		return spatialEffect{}, true
	}
	effect, _ := b.walkTowards(id, e, next, dir, "", "", false)
	if b.runs(id) && effect.kind == "actor_moved" { // A second square (running.go).
		if next, dir, ok := b.routeStep(effect.entity.Placement.Cell, func(c CellPosition) bool { return c == bz.Outside }); ok {
			if further, failure := b.walkTowards(id, effect.entity, next, dir, "", "", false); failure == nil && further.kind == "actor_moved" {
				effect = further
			}
		}
	}
	return effect, true
}

// walkSilence is how long someone goes between remarks: less for the outgoing.
func (b *Town) walkSilence(id string, w *SharedWalk) int64 {
	quiet := b.rangeFor("walk/quiet/"+id, 4, 9) - modifier(b.outgoingNow(id))
	if b.runs(id) {
		quiet += b.rangeFor("run/breath/"+id, 2, 5)
	}
	return int64(quiet)
}

// catchUp goes after whoever they're walking with, hurrying when they've
// fallen behind: as far in a minute as the other may have come.
func (b *Town) catchUp(id string, e SpatialEntity, theirs CellPosition, act func(Proposal) spatialEffect) spatialEffect {
	at := e.Placement.Cell
	if here, there := b.building(at), b.building(theirs); here != there {
		if here != "" {
			return act(Proposal{Action: ActionGoOut})
		}
		if b.homeAt(theirs) != nil {
			return spatialEffect{}
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: there}})
	}
	squares := 2
	if e.WalkWith.Other == b.playerID() {
		squares = max(squares, b.travelSquares()+1)
	}
	if b.Entities[e.WalkWith.Other].Running {
		squares *= 2
	}
	var effect spatialEffect
	for range squares {
		step, ok := b.walkUpTo(id, e, theirs)
		if !ok {
			break
		}
		effect, e = step, step.entity
		if step.kind != "actor_moved" || inReach(e.Placement.Cell, theirs) {
			break // A door opened takes the minute.
		}
	}
	return effect
}

// walkAskTurn is a townsperson with a free minute asking someone along, or
// asking to join people who are walking by.
func (b *Town) walkAskTurn(id, listener string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.smallTalkFree(id, tick) || !b.walkTries(id, tick) || !b.walkFree(id) || b.homeAt(b.Entities[id].Placement.Cell) != nil {
		return planned
	}
	other := b.walkPick(id, listener, tick, func(other string) bool {
		if b.mayAskToJoin(id, other) {
			return true
		}
		place, _ := b.walkPlace(id, other, tick)
		return place != "" && b.mayAskToWalk(id, other)
	})
	if other == "" {
		return planned
	}
	if b.Entities[other].WalkWith != nil {
		return b.walkTalk(id, other, b.walkChoices(id, other)[0])
	}
	run := b.mayAskToRun(id) && b.keenRunner(id) && b.Entities[id].Fatigue <= 1 && b.chance("run/ask/"+id, uint64(townDay(tick)), 100, int64(b.rangeFor("run/asks/"+id, 30, 70)))
	if !run && b.asksForAHike(id, tick) {
		return b.walkTalk(id, other, b.hikeAskChoice(id, other)) // hiking.go
	}
	return b.walkTalk(id, other, b.walkAskChoice(id, other, run))
}

// walkInvite is a townsperson leading a walk asking someone they pass to come
// along too.
func (b *Town) walkInvite(id string, tick int64) spatialEffect {
	if b.walkLeader(id) != id || b.walkGoalless(id) || !b.walkTries(id, tick) {
		return spatialEffect{}
	}
	other := b.walkPick(id, "", tick, func(other string) bool { return b.walkFree(other) && b.mayAskToWalk(id, other) })
	if other == "" {
		return spatialEffect{}
	}
	return b.walkTalk(id, other, b.walkAskChoice(id, other, b.Entities[id].Running))
}

func (b *Town) walkGoalless(id string) bool { return b.Entities[id].WalkWith.Place == "" }

func (b *Town) walkTries(id string, tick int64) bool {
	return b.chance("walk/try/"+id, uint64(tick), uint64(1000), int64(max(1, b.smallTalkChance(id)/4)))
}

// walkPick is someone beside them they'd ask, whom they haven't asked today.
func (b *Town) walkPick(id, listener string, tick int64, fits func(string) bool) string {
	e, day := b.Entities[id], townDay(tick)
	var near []string
	for _, other := range b.sortedActors() {
		if other == id || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || other == b.playerID() && other != listener {
			continue
		}
		if r := e.Bonds[other]; r.AtOdds || r.Estranged || e.WalkAskDays[other] == day || b.avoids(id, other) || b.distrusts(id, other) || !fits(other) {
			continue
		}
		near = append(near, other)
	}
	if len(near) == 0 {
		return ""
	}
	return near[seededSample(b.Seed, "walk/who/"+id, uint64(tick))%uint64(len(near))]
}

// planWalkWith is the walk command: asking someone, saying yes to someone who
// asked, or keeping up with whoever is leading.
func (b *Town) planWalkWith(view Observation, actor SpatialEntity, other string, run bool) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	none := func() (spatialEffect, *actionFailure) {
		return spatialEffect{}, b.actionUnavailable("fail-walk-with", "There's nobody here to walk with.")
	}
	if b.Entities[other].Kind != Actor || other == id {
		return none()
	}
	if w := actor.WalkWith; w != nil {
		switch with := slices.Contains(b.walkCompany(id), other); {
		case with && w.Leads && run:
			return b.planRun(id, actor, false) // They run along, or drop out (walkEnds).
		case with && w.Leads:
			return spatialEffect{}, b.actionUnavailable("fail-walk-leading", "You're already walking together. Go where you like, and they'll come along.")
		case with:
			return b.walkAlong(id, actor), nil
		case !w.Leads && !b.askedToWalk(id, other):
			return spatialEffect{}, b.actionUnavailable("fail-walk-taken", "You're already walking with someone.")
		case w.Leads && !b.walkRoom(id) && !b.askedToWalk(id, other):
			return spatialEffect{}, b.actionUnavailable("fail-walk-full", "There are enough of you already.")
		}
	}
	if !b.canTalk(view, other) {
		return spatialEffect{}, b.walkOverFirst(view, other)
	}
	choices := b.walkChoices(id, other)
	if len(choices) == 0 || choices[0].Line.Topic == walkTopic+"no" {
		return none()
	}
	if run && choices[0].Line.Topic == walkTopic+"ask" {
		if !b.mayAskToRun(id) {
			_, failure := b.planRun(id, actor, false)
			if failure == nil {
				failure = b.actionUnavailable("fail-run-walking", "You're walking with someone. Run first, and see who comes.")
			}
			return spatialEffect{}, failure
		}
		return b.walkTalk(id, other, choices[1]), nil
	}
	return b.walkTalk(id, other, choices[0]), nil // Asking, or the yes they're waiting for.
}

// walkAlong is a minute of the player keeping beside whoever leads.
func (b *Town) walkAlong(id string, actor SpatialEntity) spatialEffect {
	other := actor.WalkWith.Other
	theirs := b.Entities[other].Placement.Cell
	act := func(p Proposal) spatialEffect {
		p.Scope = Scope{WorldID: b.WorldID}
		effect, _ := b.planSpatial(Observation{ObserverID: id}, p)
		return effect
	}
	effect := spatialEffect{}
	if !inReach(actor.Placement.Cell, theirs) {
		effect = b.catchUp(id, actor, theirs, act)
	}
	if effect.kind == "" {
		effect = spatialEffect{kind: "actor_waited", entityID: id, entity: actor}
	}
	effect.message = b.walkLine(id, other, "along", "You walk along with {who}.")
	return effect
}

// walkAlone is the player going on alone.
func (b *Town) walkAlone(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	w := actor.WalkWith
	if w == nil {
		return spatialEffect{}, b.actionUnavailable("fail-walk-alone", "You aren't walking with anyone.")
	}
	others := []string{w.Other}
	if w.Leads {
		others = b.companions(id)
	}
	for _, other := range others {
		if !inReach(actor.Placement.Cell, b.Entities[other].Placement.Cell) || !b.Entities[other].aware() {
			continue
		}
		c := DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: walkTopic + "part", Tone: "plain"}, Words: b.walkLine(id, other, "part", "I'll leave you here.")}
		if len(others) > 1 {
			c.Line.Topic, c.Words = walkTopic+"part-all", b.walkLine(id, other, "part-all", "I'll leave you all here.")
		}
		return b.walkTalk(id, other, c), nil
	}
	message := b.walkLine(id, w.Other, "alone", "You go on alone.")
	actor.WalkWith = nil // The others notice this same minute (advanceWalks).
	return spatialEffect{kind: "actor_waited", message: message, entityID: id, entity: actor}, nil
}

// walkRemark is what the one walking with the player says on the way. It
// takes nobody's turn and doesn't stop the walk.
func (b *Town) walkRemark(before *Town, player string, tick int64) string {
	w := b.Entities[player].WalkWith
	if w == nil || b.Entities[player].Placement.Cell == before.Entities[player].Placement.Cell {
		return ""
	}
	near := slices.DeleteFunc(b.walkCompany(player), func(id string) bool {
		return b.Entities[id].WalkWith == nil || !inReach(b.Entities[id].Placement.Cell, b.Entities[player].Placement.Cell) || tick-w.Said < b.walkSilence(id, w)
	})
	if len(near) == 0 {
		return ""
	}
	id := near[seededSample(b.Seed, "walk/speaks/"+player, uint64(tick))%uint64(len(near))]
	e := b.Entities[id]
	theirs := e.WalkWith
	heard := *w
	heard.Said = tick // One at a time.
	me := b.Entities[player]
	me.WalkWith = &heard
	b.Entities[player] = me
	next := *theirs
	next.Said = tick
	m := wordMoment{person: id, key: player, tick: tick}
	words := ""
	if b.runs(id) {
		words = b.lineAt(walkTopic+"run-remark", b.oneOf(runRemarks, id, tick), nil, m)
	} else if bz := b.passing(e.Placement.Cell); bz != nil && bz.FloorID != next.Passed && b.building(e.Placement.Cell) == "" {
		next.Passed = bz.FloorID
		words = b.lineAt(walkTopic+"passing", b.oneOf(walkPassing, id, tick), map[string]string{"place": b.placeName(bz.FloorID)}, m)
	} else {
		words = b.lineAt(walkTopic+"remark", b.oneOf(walkRemarks, id, tick), nil, m)
	}
	e.WalkWith = &next
	b.Entities[id] = e
	says, fallback := "says", "As you walk, {who} says, “{words}”"
	if b.runs(id) {
		says, fallback = "run-says", "Between breaths, {who} says, “{words}”"
	}
	return b.lineAt(walkTopic+says, fallback, map[string]string{"who": b.theName(id), "words": words}, m)
}

// What a companion says in a save made before walking.sql, which keeps its
// own wording.
var (
	walkPassing = []string{"I always slow down going past {place}.", "Somebody ought to wash the step at {place}.", "I can tell the time by who's outside {place}.", "I never know whether to go into {place}."}
	walkRemarks = []string{"It's good to get out.", "I notice more on foot. Doorsteps, mostly.", "You've a longer stride than I have.", "I think better when I'm walking.", "Somebody's cooking onions.", "I used to count the paving stones along here.", "My left shoe squeaks. You'll have noticed."}
)

func (b *Town) oneOf(lines []string, id string, tick int64) string {
	return lines[seededSample(b.Seed, "walk/says/"+id, uint64(tick))%uint64(len(lines))]
}

// passing is the business whose door they're going by.
func (b *Town) passing(at CellPosition) *Business {
	for i := range b.Businesses {
		if out := b.Businesses[i].Outside; out.FloorID == at.FloorID && manhattanDistance(out, at) <= 2 {
			return &b.Businesses[i]
		}
	}
	return nil
}

func (b *Town) validWalk(id string, e SpatialEntity) bool {
	if e.Running && e.Kind != Actor {
		return false
	}
	person := func(z string) bool { return z != id && b.Entities[z].Kind == Actor }
	if a := e.WalkAsked; a != nil && (e.Kind != Actor || !person(a.From) || a.Tick <= 0 || !a.Join && !a.Hike && b.businessOn(a.Place) == nil || a.Hike && (a.Run || a.Join || b.Trail == nil)) {
		return false
	}
	for _, days := range []map[string]int64{e.WalkDays, e.WalkAskDays} {
		for z, day := range days {
			if !person(z) || day < 1 {
				return false
			}
		}
	}
	w := e.WalkWith
	if w == nil {
		return true
	}
	if e.Kind != Actor || !person(w.Other) || w.Since <= 0 || w.Until <= w.Since || w.Apart < 0 || w.Said < 0 || w.Place != "" && b.businessOn(w.Place) == nil || w.Hike && (w.Place != "" || b.Trail == nil) {
		return false
	}
	if !w.Leads {
		return len(w.Party) == 0 && slices.Contains(b.companions(w.Other), id)
	}
	seen := map[string]bool{}
	for _, other := range b.companions(id) {
		back := b.Entities[other].WalkWith
		if seen[other] || !person(other) || back == nil || back.Leads || back.Other != id {
			return false
		}
		seen[other] = true
	}
	return true
}

// notAboutWalking leaves out lines only walkAskTurn chooses for townsfolk.
func notAboutWalking(choices []DialogueChoice) []DialogueChoice {
	return slices.DeleteFunc(choices, func(c DialogueChoice) bool { return strings.HasPrefix(c.Line.Topic, walkTopic) })
}
