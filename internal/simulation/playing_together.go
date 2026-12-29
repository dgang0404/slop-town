// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Playing together (docs/plans/sound.md; the owner's answers, 28 December 2026). A
// piece in parts needs somebody for two of them at least, each on their own
// instrument. A part nobody has isn't heard, and people like it less for that. You ask
// somebody who has something to play one on; yes or no goes by how they like you,
// their nature, and whether they're free. Whoever says yes stays about, ready, until
// it begins or they've waited long enough. The same for the player and townsfolk.

const (
	ActionAskPlay ActionKind = "ask_to_play" // Target is who, Body the piece.

	askedToPlay  = "asked_to_play" // Its Verdict is "yes" or "no".
	cameInKind   = "came_in"       // Joining in: its Target is whoever began, its Body the instrument.
	workWithin   = 45              // Minutes before their shift, when they won't start anything.
	joinLeast    = 1               // Minutes that have to be left of a piece.
	handsReach   = 4               // Squares from each other to play together.
	thinPart     = 12              // Slips' worth, out of a hundred, that a missing part takes off how it's liked.
	readyAgain   = 10              // Minutes they stay by after a piece, for another go.
	lateToPlay   = -4              // Late at night.
	askerGoesOn  = 3               // Minutes a townsperson has to begin once they've been answered.
	strangerPlay = -2              // Asked by somebody they don't know.
)

var (
	playAsks    = seededNumber{"asked to play", 7, 11} // To beat, for a yes.
	readyFor    = seededNumber{"ready to play, in minutes", 25, 40}
	refusedFor  = seededNumber{"won't play, in minutes", 120, 300} // Asked again sooner, they've answered.
	playsInHand = seededNumber{"asks others to play", 35, 70}      // Out of a hundred, for a townsperson with a piece in parts and company.
)

var joinsPieces = seededNumber{"joins in on an instrument", 9, 14} // To beat, for a yes: nobody's asked them.

var togetherNatures = []string{"warm", "prickly", "plain"}

var togetherPhraseIDs = func() (ids []string) {
	for _, nature := range togetherNatures {
		ids = append(ids, "together-yes-"+nature, "together-no-"+nature)
	}
	return append(ids, "together-ask", "together-begin", "together-thin", "together-came-in", "together-join", "fail-together-join", "together-shared", "fail-piece-parts", "fail-together-who", "fail-together-busy", "fail-together-answer",
		"fail-together-ready", "fail-together-home", "fail-together-instrument", "fail-together-full", "fail-together-one", "fail-together-args")
}()

// PlayWith is somebody ready to play a piece: with whom, and until when. Without a
// song they've said no. A townsperson about to begin one has their own name.
type PlayWith struct {
	With, Song string
	Until      int64
}

// PlayedPart is somebody playing one part of a piece beside whoever began it.
type PlayedPart struct {
	Who, On     string
	Part, Slips int
}

// inParts are the instruments each part can be played on, for a piece that takes more
// than one person.
func (s Song) inParts() (parts [][]string) {
	if s.Parts == "" {
		return nil
	}
	for _, part := range strings.Split(s.Parts, "|") {
		parts = append(parts, strings.Fields(part))
	}
	return parts
}

// partFor reports whether a piece has a part for an instrument.
func (s Song) partFor(instrument string) bool {
	return slices.ContainsFunc(s.inParts(), func(on []string) bool { return slices.Contains(on, instrument) })
}

// playable is whether a piece can be played on an instrument, alone or with others.
func (s Song) playable(instrument string) bool { return s.suits(instrument) || s.partFor(instrument) }

// share gives each player, by their instrument, a part of their own, or nothing when
// there isn't one for everybody.
func (s Song) share(on []string) []int {
	parts, taken := s.inParts(), make([]int, 0, len(on))
	var fit func() bool
	fit = func() bool {
		if len(taken) == len(on) {
			return true
		}
		for i, part := range parts {
			if !slices.Contains(part, on[len(taken)]) || slices.Contains(taken, i) {
				continue
			}
			taken = append(taken, i)
			if fit() {
				return true
			}
			taken = taken[:len(taken)-1]
		}
		return false
	}
	if !fit() {
		return nil
	}
	return taken
}

// readyWith are the people near who've said they'll play a piece with somebody, and
// what on. An instrument's in one pair of hands.
func (b *Town) readyWith(id string, song Song, taken ...string) (who, on []string) {
	at := b.Entities[id].Placement.Cell
	for _, other := range b.idsOfKind(Actor) {
		e := b.Entities[other]
		if e.PlayWith == nil || other == id || e.PlayWith.With != id || e.PlayWith.Song != song.ID || e.PlayWith.Until <= b.now ||
			!e.aware() || !b.playNear(at, e.Placement.Cell) || b.residentBusy(other, b.now) {
			continue
		}
		if ref, ok := b.instrumentFor(other, song, taken...); ok {
			taken = append(taken, ref)
			who, on = append(who, other), append(on, b.Entities[ref].Name)
		}
	}
	return who, on
}

// playNear is near enough to play together: a few squares off, or in the same home.
func (b *Town) playNear(x, y CellPosition) bool {
	home := b.homeAt(x)
	return home != nil && x.FloorID == y.FloorID && b.homeAt(y) == home || b.soundReaches(x, y, handsReach)
}

// canAskToPlay reports whether somebody near has something to play a part on, that
// isn't taken, and hasn't been asked.
func (b *Town) canAskToPlay(id, who string, song Song) bool {
	e := b.Entities[who]
	return e.Kind == Actor && who != id && !b.isChild(who) && song.Parts != "" && e.aware() && b.playNear(b.Entities[id].Placement.Cell, e.Placement.Cell) &&
		(e.PlayWith == nil || e.PlayWith.With != id || e.PlayWith.Until <= b.now) && b.togetherFits(id, who, song)
}

// togetherFits is whether there's a part for one more beside whoever's ready.
func (b *Town) togetherFits(id, who string, song Song) bool {
	mine, ok := b.instrumentFor(id, song)
	theirs, can := b.instrumentFor(who, song, mine)
	if !ok || !can {
		return false
	}
	_, on := b.readyWith(id, song, mine, theirs)
	return song.share(append([]string{b.Entities[mine].Name, b.Entities[theirs].Name}, on...)) != nil
}

// planAskPlay is asking somebody to play a piece with you.
func (b *Town) planAskPlay(view Observation, actor SpatialEntity, who, piece string) (spatialEffect, *actionFailure) {
	id, them := view.ObserverID, b.Entities[who]
	i := slices.IndexFunc(actor.Sheets, func(s Sheet) bool { return s.ID == piece })
	if i < 0 {
		have := make([]Song, len(actor.Sheets))
		for j, s := range actor.Sheets {
			have[j] = s.Song
		}
		i = songNamed(have, piece)
	}
	if i < 0 {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-piece-unknown", "You haven't got the music for that.")
	}
	song := actor.Sheets[i].Song
	words := map[string]string{"Name": capitalize(b.theName(who)), "name": b.theName(who), "title": song.Title}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	switch {
	case them.Kind != Actor || who == id || b.isChild(who):
		return no("fail-together-who", "They can't play it with you.")
	case song.Parts == "":
		return no("fail-together-one", "{title} is for one player.")
	case !b.playNear(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, who)
	case !them.aware() || b.residentBusy(who, b.now):
		return no("fail-together-busy", "{Name} has something else to do just now.")
	case them.PlayWith != nil && them.PlayWith.With == id && them.PlayWith.Until > b.now && them.PlayWith.Song == "":
		return no("fail-together-answer", "You've had your answer from {name}.")
	case them.PlayWith != nil && them.PlayWith.With == id && them.PlayWith.Until > b.now && them.PlayWith.Song == song.ID:
		return no("fail-together-ready", "{Name} is ready when you are.")
	}
	if _, ok := b.instrumentFor(id, song); !ok {
		return spatialEffect{}, b.noInstrument(id, song)
	}
	if _, ok := b.instrumentFor(who, song); !ok {
		for _, name := range b.instrumentsOf(who) {
			if song.playable(name) {
				words["instrument"] = name
				return no("fail-together-home", "“My {instrument} is at home,” says {name}.")
			}
		}
		return no("fail-together-instrument", "“I've nothing to play it on,” says {name}.")
	}
	if !b.togetherFits(id, who, song) {
		return no("fail-together-full", "There's no part left for {name}.")
	}
	answer := "no"
	if b.playsAlong(id, who) {
		answer = "yes"
	}
	nature := "plain"
	words["answer"] = map[string]string{"yes": "All right", "no": "Not just now"}[answer]
	switch {
	case b.prickly(who):
		nature = "prickly"
	case b.warm(who):
		nature = "warm"
	}
	message := b.fillPhrase("together-ask", "You ask {name} to play {title} with you.", words) + " " + b.fillPhrase("together-"+answer+"-"+nature, "“{answer},” says {name}.", words)
	return spatialEffect{kind: askedToPlay, message: message, entityID: id, entity: actor, payload: EventPayload{Target: who, Body: song.ID, Verdict: answer}}, nil
}

// playsAlong is somebody's answer: a die, with how they like whoever's asking, their
// nature, the work they're at and the hour.
func (b *Town) playsAlong(id, who string) bool {
	e, knows := b.Entities[who], 0
	if b.onShift(who) || b.workSoon(who, b.now) {
		return false
	}
	if e.Affection[id] == 0 {
		knows = strangerPlay
	}
	late := 0
	if b.lateForMusic(b.now) {
		late = lateToPlay
	}
	return b.check("together/ask/"+who+"/"+id, uint64(b.now), b.numberOf(who, playAsks), e.Affection[id], modifier(e.Outgoing), modifier(e.Curious), min(2, b.skillOf(who, "music")/3), knows, late, b.bandmates(id, who))
}

// workSoon is whether somebody's shift is on, or about to be.
func (b *Town) workSoon(id string, tick int64) bool {
	_, _, start, end, ok := b.workShiftOf(id)
	minute := b.ClockMinute(tick)
	return ok && !b.offWork(id, townDay(tick)) && minute < end && minute >= start-workWithin
}

// answeredToPlay has whoever said yes stay about, ready, and whoever said no not be
// asked again for a while.
func (b *Town) answeredToPlay(event Event) {
	if event.Kind != askedToPlay {
		return
	}
	who := event.Payload.Target
	e := b.Entities[who]
	e.PlayWith = &PlayWith{With: event.ActorID, Until: event.Tick + b.minutesOf(who, refusedFor)}
	if event.Payload.Verdict == "yes" {
		e.PlayWith.Song, e.PlayWith.Until = event.Payload.Body, event.Tick+b.minutesOf(who, readyFor)
		b.waitAbout(who, &e, e.PlayWith.Until)
	}
	b.Entities[who] = e
	if asker := b.Entities[event.ActorID]; b.isTownsfolk(event.ActorID) {
		song := event.Payload.Body
		if event.Payload.Verdict != "yes" { // Then something for one.
			song = ""
			if s, ok := b.pieceAlone(event.ActorID, "piece/instead/"+event.ActorID, uint64(event.Tick)); ok {
				song = s
			}
		}
		asker.PlayWith = nil
		if song != "" {
			asker.PlayWith = &PlayWith{With: event.ActorID, Song: song, Until: event.Tick + askerGoesOn}
		}
		b.Entities[event.ActorID] = asker
	}
}

func (b *Town) waitAbout(id string, e *SpatialEntity, until int64) {
	if b.isTownsfolk(id) {
		e.PausedUntil = max(e.PausedUntil, until)
	}
}

// gather is whoever's ready taking a part each beside the one who begins, set down in
// the performance. It reports false when nobody can.
func (b *Town) gather(id, instrument string, p *Performance) bool {
	who, on := b.readyWith(id, p.Song, instrument)
	for len(who) > 0 {
		if parts := p.Song.share(append([]string{p.On}, on...)); parts != nil {
			p.Part = parts[0]
			rough := p.Slips
			for i, other := range who {
				slips := b.pieceSlips(other, b.Entities[other], b.musicOf(other, p.Song))
				p.With = append(p.With, PlayedPart{Who: other, On: on[i], Part: parts[i+1], Slips: slips})
				rough += slips
			}
			missing := len(p.Song.inParts()) - len(parts)
			p.Rough = min(100, rough/len(parts)+missing*thinPart)
			b.asBand(id, p) // bands.go
			return true
		}
		who, on = who[:len(who)-1], on[:len(on)-1] // Somebody's instrument has changed hands.
	}
	return false
}

// musicOf is a piece as somebody knows it: new to them, unless they have it too.
func (b *Town) musicOf(id string, song Song) Sheet {
	for _, s := range b.Entities[id].Sheets {
		if s.ID == song.ID {
			return s
		}
	}
	return Sheet{Song: song}
}

// joinedIn is everybody else taking their part as a piece begins.
func (b *Town) joinedIn(event Event) {
	lead := event.ActorID
	if event.Kind != piecePlayed || b.Entities[lead].Playing == nil || b.Entities[lead].Playing.From != event.Tick {
		return
	}
	if e := b.Entities[lead]; e.PlayWith != nil && e.PlayWith.With == lead {
		e.PlayWith = nil
		b.Entities[lead] = e
	}
	p := b.Entities[lead].Playing
	if len(p.With) > 0 {
		b.playedTogether(lead, p) // bands.go
	}
	for _, hand := range p.With {
		e := b.Entities[hand.Who]
		b.finishStudy(hand.Who, &e, event.Tick)
		e.Playing = &Performance{Song: p.Song, On: hand.On, At: e.Placement.Cell, From: p.From, Until: p.Until, Slips: hand.Slips, Part: hand.Part, Lead: lead, Counted: true}
		e.BusyWith, e.BusyUntil = ActionPlayPiece, p.Until-1
		e.PlayWith = &PlayWith{With: lead, Song: p.ID, Until: p.Until + readyAgain}
		b.waitAbout(hand.Who, &e, e.PlayWith.Until)
		b.practisedPiece(hand.Who, &e, p.Song)
		b.Entities[hand.Who] = e
	}
}

// practisedPiece is what playing a piece does for whoever plays it. It reports whether
// they've come to know it by heart.
func (b *Town) practisedPiece(id string, e *SpatialEntity, song Song) (learned bool) {
	if i := slices.IndexFunc(e.Sheets, func(s Sheet) bool { return s.ID == song.ID }); i >= 0 {
		e.Sheets = slices.Clone(e.Sheets)
		e.Sheets[i].Plays++
		learned = e.Sheets[i].Plays == b.byHeart(id, song)
	}
	if h := slices.IndexFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == "music" }); h >= 0 {
		e.Hobbies = slices.Clone(e.Hobbies)
		b.practice(&e.Hobbies[h].Skill, &e.Hobbies[h].Sessions, &e.Hobbies[h].LastPractice, maxStat, b.now)
	} else if len(e.Hobbies) < 3 {
		e.Hobbies = append(slices.Clone(e.Hobbies), Hobby{Kind: "music", Skill: 1, LastPractice: max(1, b.now)}) // Taken up.
	}
	return learned
}

// playedOut is the end of playing together, for whoever isn't leading: when the one
// who is leaves off, they do. It also forgets who'd said they'd play, in time.
func (b *Town) playedOut(id string, tick int64) {
	e := b.Entities[id]
	if e.PlayWith != nil && e.PlayWith.Until <= tick {
		e.PlayWith = nil
		b.Entities[id] = e
	}
	if p := e.Playing; p != nil && p.Lead != "" && e.BusyWith == ActionPlayPiece && tick > p.From && tick < p.Until && !b.stillLed(p, tick) {
		e.BusyWith, e.BusyUntil = "", 0
		b.Entities[id] = e
	}
}

// stillLed is whether whoever began a piece is still playing it.
func (b *Town) stillLed(p *Performance, tick int64) bool {
	lead, _ := b.performing(p.Lead, tick)
	return lead != nil && lead.Lead == "" && lead.ID == p.ID && lead.From == p.From
}

// shareTakings gives everybody who played an even share of what was in the case; what
// won't divide stays with whoever led.
func (b *Town) shareTakings(p *Performance, e *SpatialEntity) (each int64) {
	each = p.Taken / int64(1+len(p.With))
	if each == 0 {
		return 0
	}
	for _, hand := range p.With {
		other := b.Entities[hand.Who]
		other.Money += each
		b.Entities[hand.Who] = other
		e.Money -= each
	}
	return each
}

// rough is how it sounds to somebody listening: everybody's slips, and the parts
// nobody has.
func (p *Performance) rough() int {
	if len(p.With) == 0 {
		return p.Slips
	}
	return p.Rough
}

// hands is who plays what, as a page asks for the sound of it (internal/music, Hands).
func (p *Performance) hands() string {
	if len(p.With) == 0 {
		return ""
	}
	one := p.oneHand
	out := []string{one(PlayedPart{On: p.On, Part: p.Part, Slips: p.Slips})}
	for _, h := range p.With {
		out = append(out, one(h))
	}
	return strings.Join(out, "~")
}

func (p *Performance) oneHand(h PlayedPart) string {
	return fmt.Sprintf("%d.%s.%d.%d", h.Part, h.On, h.Slips, p.From+int64(h.Part))
}

// freePart is a part of what somebody's leading that nobody has, for an instrument.
func (b *Town) freePart(p *Performance, instrument string) (int, bool) {
	for i, on := range p.Song.inParts() {
		if i != p.Part && slices.Contains(on, instrument) && !slices.ContainsFunc(p.With, func(h PlayedPart) bool { return h.Part == i }) {
			return i, true
		}
	}
	return 0, false
}

// joinWith is what somebody could join in on, with whoever's leading a piece near them.
func (b *Town) joinWith(id, lead string) (p *Performance, instrument string, part int, ok bool) {
	if id == lead || b.isChild(id) || b.Entities[lead].Playing == nil {
		return nil, "", 0, false
	}
	p, over := b.performing(lead, b.now)
	if p == nil || over || p.Lead != "" || p.Parts == "" || p.has(id) || p.Until-b.now <= joinLeast || !b.playNear(p.At, b.Entities[id].Placement.Cell) {
		return nil, "", 0, false
	}
	taken := []string{b.instrumentUsed(lead, p.Song)}
	for _, h := range p.With {
		taken = append(taken, b.instrumentUsed(h.Who, p.Song))
	}
	ref, ok := b.instrumentFor(id, p.Song, taken...)
	if !ok {
		return nil, "", 0, false
	}
	instrument = b.Entities[ref].Name
	part, ok = b.freePart(p, instrument)
	return p, instrument, part, ok
}

func (b *Town) instrumentUsed(id string, song Song) string {
	ref, _ := b.instrumentFor(id, song)
	return ref
}

func (b *Town) canJoinIn(id, lead string) bool {
	_, _, _, ok := b.joinWith(id, lead)
	return ok
}

// takesPart is somebody's own playing, from the minute they come in.
func (b *Town) takesPart(id string, e *SpatialEntity, p *Performance, lead, instrument string, part int) {
	b.finishStudy(id, e, b.now)
	e.Playing = &Performance{Song: p.Song, On: instrument, At: e.Placement.Cell, From: p.From, Until: p.Until, Slips: b.pieceSlips(id, *e, b.musicOf(id, p.Song)), Part: part, Lead: lead, Counted: true}
	e.BusyWith, e.BusyUntil = ActionPlayPiece, p.Until-1
	b.practisedPiece(id, e, p.Song)
}

// planJoinIn is joining in with whoever's playing a piece that has a part for you.
func (b *Town) planJoinIn(view Observation, actor SpatialEntity, lead string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if effect, ok := b.busyMinute(id, ActionPlayPiece); ok && actor.Playing != nil && actor.Playing.Lead == lead {
		return effect, nil
	}
	p, instrument, part, ok := b.joinWith(id, lead)
	words := map[string]string{"Name": capitalize(b.theName(lead)), "name": b.theName(lead), "instrument": instrument}
	if !ok {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-together-join", "There's no part for you in anything {name} is playing.", words)}
	}
	words["title"] = p.Title
	b.takesPart(id, &actor, p, lead, instrument, part)
	return spatialEffect{kind: cameInKind, message: b.fillPhrase("together-join", "You come in on the {instrument}, and play {title} with {name}.", words), entityID: id, entity: actor,
		payload: EventPayload{Target: lead, Body: instrument}}, nil
}

// tookUpPart gives whoever's joined in their part in the whole of it.
func (b *Town) tookUpPart(event Event) {
	id, lead := event.ActorID, b.Entities[event.Payload.Target]
	mine := b.Entities[id].Playing
	if event.Kind != cameInKind || mine == nil || lead.Playing == nil || lead.Playing.has(id) {
		return
	}
	p := *lead.Playing // A copy: a staged town shares it.
	p.With = append(slices.Clone(p.With), PlayedPart{Who: id, On: mine.On, Part: mine.Part, Slips: mine.Slips})
	rough := p.Slips
	for _, h := range p.With {
		rough += h.Slips
	}
	p.Rough = min(100, rough/(1+len(p.With))+max(0, len(p.Song.inParts())-1-len(p.With))*thinPart)
	b.asBand(event.Payload.Target, &p) // bands.go
	b.playedTogether(event.Payload.Target, &p)
	lead.Playing = &p
	b.Entities[event.Payload.Target] = lead
	b.warmTo(id, event.Payload.Target)
	b.warmTo(event.Payload.Target, id)
}

// joinsIn is townsfolk with something to play coming in by themselves on a part
// nobody has, each making up their mind once a piece.
func (b *Town) joinsIn(lead string, tick int64) {
	p := b.Entities[lead].Playing
	if p == nil || p.Lead != "" || p.Parts == "" || tick <= p.From || tick >= p.Until {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	for _, id := range b.idsOfKind(Actor) {
		if !b.isTownsfolk(id) || !b.Entities[id].aware() || b.Entities[id].HeldUntil > 0 || b.residentBusy(id, tick) || b.onShift(id) || b.workSoon(id, tick) {
			continue
		}
		p, instrument, part, ok := b.joinWith(id, lead)
		if !ok {
			continue
		}
		e, knows := b.Entities[id], 0
		if e.Affection[lead] == 0 {
			knows = strangerPlay
		}
		if !b.check("together/joins/"+id+"/"+lead, uint64(p.From), b.numberOf(id, joinsPieces), e.Affection[lead], modifier(e.Outgoing), min(2, b.skillOf(id, "music")/3), knows, -p.rough()/20) {
			continue
		}
		b.takesPart(id, &e, p, lead, instrument, part)
		b.waitAbout(id, &e, p.Until+readyAgain)
		b.Entities[id] = e
		b.tookUpPart(Event{Kind: cameInKind, ActorID: id, Payload: EventPayload{Target: lead}})
		b.note(id, cameInKind, EventPayload{Target: lead, Body: instrument})
	}
}

// cameInLine is what whoever's playing, or by them, notices of it.
func (b *Town) cameInLine(viewer string, event Event, sees bool) string {
	if event.Kind != cameInKind || event.ActorID == viewer || !sees && event.Payload.Target != viewer {
		return ""
	}
	who := b.theName(event.ActorID)
	return b.fillPhrase("together-came-in", "{Name} comes in on the {instrument}.", map[string]string{"name": who, "Name": capitalize(who), "instrument": event.Payload.Body})
}

func (p *Performance) has(id string) bool {
	return slices.ContainsFunc(p.With, func(h PlayedPart) bool { return h.Who == id })
}

// withOthers is everybody playing beside the one who leads: "Ana on the piano and Bo
// on the flute".
func (b *Town) withOthers(p *Performance, viewer string) string {
	var names []string
	for _, h := range p.With {
		who := b.theName(h.Who)
		if h.Who == viewer {
			who = "you"
		}
		names = append(names, who+" on the "+h.On)
	}
	return joinAnd(names)
}

// andSingers adds whoever's singing: "Ana on the piano, with Bo singing".
func (b *Town) andSingers(with string, singers []string, viewer string) string {
	var names []string
	for _, id := range singers {
		if id == viewer {
			names = append(names, "you")
		} else {
			names = append(names, b.theName(id))
		}
	}
	if len(names) == 0 {
		return with
	}
	sung := joinAnd(names) + " singing"
	if with == "" {
		return sung
	}
	return with + ", and " + sung
}

// pieceAlone is one of somebody's pieces for one player, by the seed.
func (b *Town) pieceAlone(id, stream string, index uint64) (piece string, ok bool) {
	alone := slices.DeleteFunc(slices.Clone(b.Entities[id].Sheets), func(s Sheet) bool { return s.Parts != "" })
	if len(alone) == 0 {
		return "", false
	}
	return alone[seededSample(b.Seed, stream, index)%uint64(len(alone))].ID, true
}

// asksToPlay is a townsperson who'd play, with a piece in parts, asking somebody near
// who has something to play it on.
func (b *Town) asksToPlay(scope Scope, id string, tick int64) (spatialEffect, bool) {
	for _, sheet := range b.Entities[id].Sheets {
		if sheet.Parts == "" || !b.chance("together/asks/"+id+"/"+sheet.ID, uint64(tick), 100, int64(b.numberOf(id, playsInHand))) {
			continue
		}
		for _, who := range b.peopleOn(b.Entities[id].Placement.Cell.FloorID) {
			if who == b.playerID() || b.residentBusy(who, tick) || !b.canAskToPlay(id, who, sheet.Song) {
				continue
			}
			if effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionAskPlay, Args: ActionArgs{Target: who, Body: sheet.ID}}); failure == nil {
				return effect, true
			}
		}
	}
	return spatialEffect{}, false
}

// togetherTurn is a townsperson beginning once they've been answered.
func (b *Town) togetherTurn(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	e := b.Entities[id]
	if e.PlayWith == nil || e.PlayWith.With != id || e.PlayWith.Until <= tick || !e.aware() || e.HeldUntil > 0 || b.residentBusy(id, tick) {
		return planned
	}
	effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionPlayPiece, Args: ActionArgs{Body: e.PlayWith.Song}})
	if failure != nil {
		return planned
	}
	return effect
}

func (b *Town) validPlayWith(id string, e SpatialEntity) error {
	if w := e.PlayWith; w != nil && (e.Kind != Actor || b.Entities[w.With].Kind != Actor || w.Until < 0) {
		return fmt.Errorf("invalid playing together for %q", id)
	}
	if p := e.Playing; p != nil {
		if p.Lead != "" && b.Entities[p.Lead].Kind != Actor || p.Part < 0 || p.Rough < 0 || p.Rough > 100 {
			return fmt.Errorf("invalid part for %q", id)
		}
		for _, h := range p.With {
			if b.Entities[h.Who].Kind != Actor || h.Part < 0 || h.Slips < 0 || h.Slips > 100 || !slices.Contains(Instruments, h.On) {
				return fmt.Errorf("invalid part beside %q", id)
			}
		}
	}
	return nil
}

func (b *Town) sheetNamed(id, piece string) Song {
	for _, s := range b.Entities[id].Sheets {
		if s.ID == piece {
			return s.Song
		}
	}
	return Song{}
}

// targetName is what somebody's called in what the viewer sees.
func (b *Town) targetName(scene Scene, id string) string {
	for _, t := range scene.Targets {
		if t.Ref == id {
			return t.Name
		}
	}
	return b.theName(id)
}
