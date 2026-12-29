// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Agreeing a time to play (docs/plans/sound.md; the owner's answers, 28 December
// 2026): somebody who plays needn't have their instrument by them to be asked. They're
// told a time and a place, here or at your home, and bring it if they come. Most come,
// some of them late, and a few not at all; they'd sooner not say so. Whoever asked and
// isn't there is thought less of. The same for the player and townsfolk.

const (
	ActionMeetPlay ActionKind = "meet_to_play" // Target is who, Body the piece, Until when and Place where.

	agreedToMeet  = "agreed_to_play" // Its Verdict is "yes" or "no".
	cameToPlay    = "came_to_play"
	noShowToPlay  = "no_show_to_play" // By whoever didn't come, its Target whoever waited.
	playReminder  = "play_reminder"
	meetHere      = "here"
	meetHome      = "home"
	setOffBefore  = 60 // Minutes before, when a townsperson starts on their way.
	remindBefore  = 30
	waitsForHost  = 25 // Minutes they'll wait for whoever asked.
	missedAfter   = 25 // Minutes late, when it's plain they aren't coming.
	stayToPlay    = 75 // Minutes from the time agreed, playing or waiting to.
	leastNotice   = 40 // Minutes ahead a time has to be.
	afternoonPlay = 15 * 60
	eveningPlay   = 19 * 60
)

var (
	playMeetAsks  = seededNumber{"agree to meet and play", 7, 12} // To beat.
	comesToPlay   = seededNumber{"comes to play", 78, 88}         // Out of a hundred, and two more for each point of careful.
	lateForPlay   = seededNumber{"late to play", 25, 45}          // Out of a hundred.
	howLateToPlay = [2]int{4, 18}                                 // Minutes.
	arrangesPlay  = seededNumber{"arranges to play", 12, 30}      // Out of a hundred, each day, for a townsperson beside somebody who plays.
)

// meetTimes are the times there are to agree on, as they're typed.
var meetTimes = []string{"this afternoon", "tonight", "tomorrow afternoon", "tomorrow evening"}

var meetPlayPhraseIDs = []string{"meet-play-ask", "meet-play-yes", "meet-play-no", "meet-play-arrives", "meet-play-late", "meet-play-missed", "meet-play-remind",
	"fail-meet-play-args", "fail-meet-play-when", "fail-meet-play-have", "fail-meet-play-none", "fail-meet-play-piano"}

// PlayDate is a time agreed to play a piece, kept by everybody who's agreed to it.
type PlayDate struct {
	Host, Song, Title string
	Place             string // meetHere or meetHome.
	At                CellPosition
	Meet              int64
	Late              int64 `json:",omitempty"`
	Coming            bool  `json:",omitempty"`
	There             bool  `json:",omitempty"` // They've come, or for the host, been reminded.
	Told              bool  `json:",omitempty"` // Whoever was waiting knows.
}

// meetAt is when one of the times is, or 0 when it's past or too soon.
func (b *Town) meetAt(when string, now int64) int64 {
	i := slices.Index(meetTimes, when)
	if i < 0 {
		return 0
	}
	minute := int64(afternoonPlay)
	if i%2 == 1 {
		minute = eveningPlay
	}
	at := now - b.ClockMinute(now) + minute + int64(i/2)*24*60
	if at < now+leastNotice {
		return 0
	}
	return at
}

// knowsTheyPlay is whether somebody has a way to know that another plays: they've an
// instrument about them, they've been heard or seen at it, or they know them well.
func (b *Town) knowsTheyPlay(id, who string) bool {
	e := b.Entities[who]
	return e.Playing != nil && e.Playing.At.FloorID == b.Entities[id].Placement.Cell.FloorID || b.hobbySeen(id, who) == "music" || b.likes(id, who) && b.hasHobby(who, "music") ||
		slices.ContainsFunc(Instruments, func(name string) bool { return b.carries(who, name) })
}

// planMeetPlay is asking somebody to meet you and play a piece.
func (b *Town) planMeetPlay(view Observation, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	id, who, them := view.ObserverID, args.Target, b.Entities[args.Target]
	have := make([]Song, len(actor.Sheets))
	for i, s := range actor.Sheets {
		have[i] = s.Song
	}
	i := songNamed(have, args.Body)
	if i < 0 {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-piece-unknown", "You haven't got the music for that.")
	}
	song, meet := have[i], b.meetAt(args.Until, b.now)
	words := map[string]string{"Name": capitalize(b.theName(who)), "name": b.theName(who), "title": song.Title}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	at := actor.Placement.Cell
	home := b.homeOf(id)
	if args.Place == meetHome && home != nil {
		at = home.Entry
	}
	switch {
	case them.Kind != Actor || who == id || b.isChild(who):
		return no("fail-together-who", "They can't play it with you.")
	case song.Parts == "":
		return no("fail-together-one", "{title} is for one player.")
	case meet == 0:
		return no("fail-meet-play-when", "That's too soon, or gone by. Say this afternoon, tonight, tomorrow afternoon or tomorrow evening.")
	case args.Place == meetHome && home == nil || args.Place != meetHome && b.homeAt(at) != nil && b.homeAt(at) != home:
		return no("fail-meet-play-args", "Say meet, their name, to play, the piece, when, and at home or here.")
	case !inReach(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, who)
	case !them.aware():
		return no("fail-together-busy", "{Name} has something else to do just now.")
	case them.PlayDate != nil && them.PlayDate.Meet > b.now || actor.PlayDate != nil && (actor.PlayDate.Host != id || actor.PlayDate.Meet != meet || actor.PlayDate.Song != song.ID || actor.PlayDate.At != at):
		return no("fail-meet-play-have", "One of you has a time to play agreed already.")
	case them.PlayWith != nil && them.PlayWith.With == id && them.PlayWith.Until > b.now && them.PlayWith.Song == "":
		return no("fail-together-answer", "You've had your answer from {name}.")
	}
	var theirs, mine string
	heavy := ""
	for _, name := range b.instrumentsOf(who) {
		if !song.partFor(name) {
			continue
		}
		if !b.brings(who, name) && b.homeOf(who) != b.homeAt(at) {
			heavy = name
			continue
		}
		theirs = name
	}
	for _, name := range b.instrumentsOf(id) {
		if song.partFor(name) && (mine == "" || theirs != "" && song.share([]string{name, theirs}) != nil) {
			mine = name
		}
	}
	switch {
	case mine == "":
		return spatialEffect{}, b.noInstrument(id, song)
	case theirs == "" && heavy != "":
		words["thing"] = heavy
		return no("fail-meet-play-piano", "“I can't bring a {thing} with me,” says {name}.")
	case theirs == "":
		return no("fail-meet-play-none", "“I've nothing to play that on,” says {name}.")
	case song.share([]string{mine, theirs}) == nil:
		return no("fail-together-full", "There's no part left for {name}.")
	}
	answer, line, fallback := "no", "meet-play-no", "“I can't, then,” says {name}."
	if b.meetsToPlay(id, who, meet) {
		answer, line, fallback = "yes", "meet-play-yes", "“I'll be there,” says {name}."
	}
	words["when"], words["where"] = b.meetWhen(meet, b.now), b.meetWhere(args.Place)
	date := &PlayDate{Host: id, Song: song.ID, Title: song.Title, Place: args.Place, At: at, Meet: meet}
	message := b.fillPhrase("meet-play-ask", "You ask {name} to meet you {when}, {where}, and play {title}.", words) + " " + b.fillPhrase(line, fallback, words)
	if answer == "yes" {
		actor.PlayDate = date
	}
	return spatialEffect{kind: agreedToMeet, message: message, entityID: id, entity: actor, payload: EventPayload{Target: who, Body: song.ID, Verdict: answer, Value: uint64(meet), Stream: args.Place, Destination: at}}, nil
}

// meetWhen is a time agreed, as it's said: "at seven tonight".
func (b *Town) meetWhen(meet, now int64) string {
	at := "at " + b.spokenClock(b.ClockMinute(meet))
	switch days := townDay(meet) - townDay(now); {
	case days == 1:
		return "tomorrow " + at
	case days > 1:
		return "in " + numberWord(int(days)) + " days, " + at
	}
	return at
}

func (b *Town) meetWhere(place string) string {
	if place == meetHome {
		return "at home"
	}
	return "here"
}

// meetsToPlay is their answer, as when they're asked on the spot, less if they're
// working then.
func (b *Town) meetsToPlay(id, who string, meet int64) bool {
	e, knows := b.Entities[who], 0
	saved := b.now
	b.now = meet
	busy := b.workSoon(who, meet) || b.workSoon(who, meet+stayToPlay)
	b.now = saved
	if busy {
		return false
	}
	if e.Affection[id] == 0 {
		knows = strangerPlay
	}
	return b.check("together/meet/"+who+"/"+id, uint64(b.now), b.numberOf(who, playMeetAsks), e.Affection[id], modifier(e.Outgoing), modifier(e.Curious), min(2, b.skillOf(who, "music")/3), knows, b.bandmates(id, who))
}

// agreedToPlay has whoever said yes keep the time, and whoever said no not be asked
// again for a while.
func (b *Town) agreedToPlay(event Event) {
	if event.Kind != agreedToMeet {
		return
	}
	who, host := event.Payload.Target, event.ActorID
	e := b.Entities[who]
	if event.Payload.Verdict != "yes" {
		e.PlayWith = &PlayWith{With: host, Until: event.Tick + b.minutesOf(who, refusedFor)}
		b.Entities[who] = e
		return
	}
	meet := int64(event.Payload.Value)
	date := *b.Entities[host].PlayDate
	date.Coming = b.chance("together/comes/"+who, uint64(meet), 100, int64(b.numberOf(who, comesToPlay)+2*e.Careful))
	if b.chance("together/late/"+who, uint64(meet), 100, int64(b.numberOf(who, lateForPlay)-2*e.Careful)) {
		date.Late = int64(b.rangeFor(fmt.Sprint("together/how late/", who, meet), howLateToPlay[0], howLateToPlay[1]))
	}
	date.There, date.Told = false, false
	e.PlayDate = &date
	b.Entities[who] = e
}

// playDateTurn is a townsperson on their way to a time agreed, or there. It reports
// false when they've nothing to do about one this minute.
func (b *Town) playDateTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	d := e.PlayDate
	if d != nil && d.There && d.Host == id && e.PlayWith != nil && e.PlayWith.With == id && tick < d.Meet+waitsForHost && !b.residentBusy(id, tick) {
		return b.togetherTurn(scope, id, tick, spatialEffect{}), true // Waiting for the others, and then beginning.
	}
	if d != nil && d.There && d.Place == meetGig && e.aware() && !b.residentBusy(id, tick) {
		if i := b.bandOf(id); i >= 0 && b.Bands.List[i].Gig != nil && b.Bands.List[i].Gig.Pieces > 0 && b.gigHere(b.Bands.List[i].Gig, e.Placement.Cell) {
			return b.togetherTurn(scope, id, tick, spatialEffect{}), true // The evening's not over: nobody wanders off between pieces.
		}
	}
	if d == nil || d.There || d.Host != id && !d.Coming || tick < d.Meet+d.Late-setOffBefore || tick >= d.Meet+stayToPlay || !e.aware() || e.HeldUntil > 0 || b.residentBusy(id, tick) {
		return spatialEffect{}, false
	}
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	if !b.fetchesInstrument(id, &e, d.Song) { // It's at home: there first.
		effect := act(Proposal{Action: ActionGoHome})
		return effect, effect.kind != ""
	}
	if b.playNear(d.At, e.Placement.Cell) {
		if tick < d.Meet+d.Late {
			return spatialEffect{}, true // Waiting about.
		}
		date := *d
		date.There = true
		e.PlayDate = &date
		if d.Host == id {
			e.PlayWith = &PlayWith{With: id, Song: d.Song, Until: d.Meet + stayToPlay}
			b.Entities[id] = e
			return spatialEffect{}, true
		}
		e.PlayWith = &PlayWith{With: d.Host, Song: d.Song, Until: d.Meet + stayToPlay}
		b.waitAbout(id, &e, d.Meet+waitsForHost)
		b.Entities[id] = e
		instrument := ""
		if ref, ok := b.instrumentFor(id, b.sheetNamed(d.Host, d.Song)); ok {
			instrument = b.Entities[ref].Name
		}
		return spatialEffect{kind: cameToPlay, entityID: id, entity: e, payload: EventPayload{Target: d.Host, Body: instrument, Delta: tick - d.Meet}}, true
	}
	if tick < d.Meet+d.Late-setOffBefore/2 && b.homeAt(e.Placement.Cell) == b.homeOf(id) {
		return spatialEffect{}, false // Time yet.
	}
	effect := b.stepAcross(id, e, d.At, act)
	return effect, effect.kind != ""
}

// fetchesInstrument has somebody at home pick up what they'd play, and reports whether
// they've got it, or needn't bring one.
func (b *Town) fetchesInstrument(id string, e *SpatialEntity, piece string) bool {
	song := b.sheetNamed(e.PlayDate.Host, piece)
	for _, name := range Instruments {
		if song.partFor(name) && b.carries(id, name) {
			return true
		}
	}
	home := b.homeOf(id)
	if home == nil || b.homeAt(e.PlayDate.At) == home {
		return true
	}
	if b.homeAt(e.Placement.Cell) != home {
		return false
	}
	for _, ref := range b.sortedRefs(func(t SpatialEntity) bool {
		return t.Portable && !t.Gone && song.partFor(t.Name) && t.Placement.HolderID == "" && b.homeAt(t.Placement.Cell) == home
	}) {
		thing := b.Entities[ref]
		if b.canCarryThing(id, ref, thing, false) != nil {
			continue // Too heavy, or too much with what they have.
		}
		thing.Placement = Placement{HolderID: id}
		b.Entities[ref] = thing
		return true
	}
	return true // Lent, sold or lost: they come all the same, and say so.
}

// brings reports whether somebody could take an instrument out with them: not a piano,
// nor a cello if they can't lift one.
func (b *Town) brings(id, instrument string) bool {
	weight, strength := instrumentWeights[instrument], b.Entities[id].Strength
	return weight > 0 && (strength == 0 || weight <= strength)
}

func (b *Town) sortedRefs(is func(SpatialEntity) bool) (refs []string) {
	for ref, e := range b.Entities {
		if e.Kind != Actor && is(e) {
			refs = append(refs, ref)
		}
	}
	slices.Sort(refs)
	return refs
}

// stepAcross is one step of a townsperson's way to a square anywhere in town: out of
// where they are, along the streets, and in at the door.
func (b *Town) stepAcross(id string, e SpatialEntity, to CellPosition, act func(Proposal) spatialEffect) spatialEffect {
	at := e.Placement.Cell
	walk := func(there func(CellPosition) bool) spatialEffect {
		next, dir, ok := b.routeStep(at, there)
		if !ok {
			return spatialEffect{}
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	if at.FloorID == to.FloorID {
		return walk(func(c CellPosition) bool { return b.playNear(to, c) })
	}
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut})
	}
	h := b.homeAt(to)
	switch {
	case h == nil && b.businessAt(to) != nil:
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: to.FloorID}})
	case h == nil:
		return walk(func(c CellPosition) bool { return b.playNear(to, c) })
	case at == h.Outside && h == b.homeOf(id):
		return act(Proposal{Action: ActionGoHome})
	case at == h.Outside && h.Door != "":
		return act(Proposal{Action: ActionKnock, Args: ActionArgs{Target: h.Door}})
	}
	return walk(func(c CellPosition) bool { return c == h.Outside })
}

// askedRound is whether somebody at the door has a time agreed to play here.
func (b *Town) askedRound(host, knocker string) bool {
	d := b.Entities[knocker].PlayDate
	return d != nil && d.Host == host && d.Place == meetHome
}

// playDates is what each time agreed comes to, minute by minute (changes.go): a word
// beforehand for whoever asked, somebody who hasn't come, and whoever asked and isn't
// there themselves.
func (b *Town) playDates(tick int64) {
	for _, id := range b.idsOfKind(Actor) {
		d := b.Entities[id].PlayDate
		if d == nil {
			continue
		}
		set := func(change func(*PlayDate)) {
			e := b.Entities[id]
			date := *d
			change(&date)
			e.PlayDate, d = &date, &date
			b.Entities[id] = e
		}
		if d.Host == id {
			if id == b.playerID() && !d.Told && tick >= d.Meet-remindBefore && tick < d.Meet {
				set(func(d *PlayDate) { d.Told = true })
				b.note(id, playReminder, EventPayload{Target: id, Body: d.Title, Value: uint64(d.Meet), Stream: d.Place})
			}
		} else {
			hostHere := b.Entities[d.Host].aware() && b.playNear(d.At, b.Entities[d.Host].Placement.Cell)
			if !d.There && !d.Told && tick >= d.Meet+missedAfter {
				set(func(d *PlayDate) { d.Told = true })
				if hostHere {
					b.trustLess(d.Host, id, 1)
					b.missedBand(id, d.Host) // band_leaving.go
					b.note(id, noShowToPlay, EventPayload{Target: d.Host})
				}
			}
			if d.There && !d.Told {
				switch {
				case hostHere:
					set(func(d *PlayDate) { d.Told = true })
					b.trustMore(d.Host, id)
					b.trustMore(id, d.Host)
				case tick >= d.Meet+waitsForHost:
					set(func(d *PlayDate) { d.Told = true })
					b.trustLess(id, d.Host, 1) // They came for nothing.
					b.missedBand(d.Host, id)
				}
			}
		}
		if tick >= d.Meet+stayToPlay {
			e := b.Entities[id]
			e.PlayDate = nil
			b.Entities[id] = e
			b.putInstrumentBack(id)
		}
	}
}

// putInstrumentBack has a townsperson who doesn't keep their instrument about them put
// it back in its place, once they're home.
func (b *Town) putInstrumentBack(id string) {
	home, ref := b.homeOf(id), instrumentID(id)
	thing, ok := b.Entities[ref]
	if id == b.playerID() || home == nil || !ok || thing.Placement.HolderID != id || b.takesItAbout(id, thing.Name) {
		return
	}
	if at, ok := b.squareFor(home); ok {
		thing.Placement = Placement{Cell: at}
		b.Entities[ref] = thing
	}
}

// arrangesToPlay is a townsperson with a piece in parts asking somebody beside them
// who plays round for the evening.
func (b *Town) arrangesToPlay(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	e := b.Entities[id]
	if planned.kind != "" || len(e.Sheets) == 0 || e.PlayDate != nil || !e.aware() || e.HeldUntil > 0 || b.residentBusy(id, tick) || b.homeOf(id) == nil ||
		tick%15 != int64(seededSample(b.Seed, "together/arranges/minute/"+id, 0)%15) || !b.chance("together/arranges/"+id, uint64(townDay(tick)), 100, int64(b.numberOf(id, arrangesPlay))) {
		return planned
	}
	for _, sheet := range e.Sheets {
		if sheet.Parts == "" {
			continue
		}
		for _, who := range b.peopleOn(e.Placement.Cell.FloorID) {
			if who == id || who == b.playerID() || !inReach(e.Placement.Cell, b.Entities[who].Placement.Cell) || !b.knowsTheyPlay(id, who) || b.Entities[who].PlayDate != nil {
				continue
			}
			when := "tonight"
			if b.meetAt(when, tick) == 0 {
				when = "tomorrow evening"
			}
			if effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionMeetPlay, Args: ActionArgs{Target: who, Body: sheet.ID, Until: when, Place: meetHome}}); failure == nil {
				return effect
			}
		}
	}
	return planned
}

// playDateLine is what the player's told of a time agreed as it comes.
func (b *Town) playDateLine(viewer string, event Event) string {
	who := b.theName(event.ActorID)
	words := map[string]string{"name": who, "Name": capitalize(who)}
	if event.Payload.Target != viewer {
		return ""
	}
	switch event.Kind {
	case cameToPlay:
		words["instrument"] = event.Payload.Body
		if words["instrument"] == "" {
			words["instrument"] = "piece of music"
		}
		if event.Payload.Delta >= 4 {
			return b.fillPhrase("meet-play-late", "{Name} comes in late with a {instrument}, out of breath.", words)
		}
		return b.fillPhrase("meet-play-arrives", "{Name} is here with a {instrument}, ready to play.", words)
	case noShowToPlay:
		return b.fillPhrase("meet-play-missed", "There's no sign of {name}. They're not coming.", words)
	case playReminder:
		words["title"], words["when"], words["where"] = event.Payload.Body, "at "+b.spokenClock(b.ClockMinute(int64(event.Payload.Value))), "at home"
		switch event.Payload.Stream {
		case meetHere:
			words["where"] = "where you agreed"
		case meetGig:
			words["where"] = "at the " + b.gigWhere(viewer) // gigs.go
		}
		return b.fillPhrase("meet-play-remind", "You're to play {title} {when}, {where}.", words)
	}
	return ""
}

func (b *Town) validPlayDate(id string, e SpatialEntity) error {
	if d := e.PlayDate; d != nil && (e.Kind != Actor || b.Entities[d.Host].Kind != Actor || d.Meet <= 0 || d.Late < 0 || d.Song == "" || d.Place != meetHere && d.Place != meetHome && d.Place != meetGig) {
		return fmt.Errorf("invalid time to play for %q", id)
	}
	return nil
}

// MeetWords reads "PIECE tonight at home": the piece, when, and where, here unless it
// says.
func MeetWords(said string) (piece, when, place string, ok bool) {
	place = meetHere
	said = strings.TrimSpace(said)
	if s, home := strings.CutSuffix(said, " at home"); home {
		said, place = s, meetHome
	} else {
		said = strings.TrimSuffix(said, " here")
	}
	for _, t := range meetTimes {
		if s, found := strings.CutSuffix(said, " "+t); found {
			return s, t, place, s != ""
		}
	}
	return "", "", "", false
}

// MeetToPlay are the times somebody could still agree on.
func (b *Town) MeetToPlay(tick int64) (when []string) {
	for _, t := range meetTimes {
		if b.meetAt(t, tick) != 0 {
			when = append(when, t)
		}
	}
	return when
}
