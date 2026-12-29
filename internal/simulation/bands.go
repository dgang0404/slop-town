// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Bands (docs/plans/sound.md, "How bands go"; the owner's answers, 28 December 2026).
// People who've played together a few times can start one, with a name whoever asks
// picks. The same people playing together get tighter, and the town gets to know the
// band by hearing it. Somebody's in one band at a time, and can leave it, or be asked
// to go. The same for the player and townsfolk.

const (
	ActionBand ActionKind = "band" // Stream is what's done: one of the words below.

	bandStart  = "start"  // With Target, named Body.
	bandAsk    = "ask"    // Target to join yours.
	bandRename = "rename" // To Body.
	bandLeave  = "leave"
	bandOut    = "out" // Target's asked to go.

	bandKind = "band_changed" // Its Verdict is the word above, with "/no" for a no, Body the band's name.

	bandMost         = 5  // People in one.
	bandTightest     = 4  // Slips' worth, each of pieceSlip, that long practice takes off.
	bandKnownBonus   = 6  // More likely to tip a band they've heard before, out of a hundred.
	bandPeople       = 70 // People to a band, in a new town.
	bandNameLong     = 40
	bandNamesOffered = 3
	bandmateBonus    = 4       // For somebody in the same band, asked to play.
	practiceDue      = 6       // More likely, for each day since they last played, out of a hundred.
	practiceAsked    = 12 * 60 // When a day's practice is settled.
)

var (
	bandAfter    = seededNumber{"pieces together before starting a band", 2, 4}
	bandAsks     = seededNumber{"asked to be in a band", 9, 13} // To beat, for a yes.
	bandPieces   = seededNumber{"pieces for a band to get tighter", 3, 6}
	bandWants    = seededNumber{"wants to start a band", 20, 50} // Out of a hundred, each time they could.
	bandOldPlays = seededNumber{"pieces a band has played before the game", 6, 24}
	practises    = seededNumber{"band practices", 5, 20} // Out of a hundred, each day.
	bandMindDays = seededNumber{"days before they're asked about a band again", 3, 7}
)

var bandNatures = []string{"warm", "prickly", "plain"}

var bandPhraseIDs = func() (ids []string) {
	for _, nature := range bandNatures {
		ids = append(ids, "band-yes-"+nature, "band-no-"+nature)
	}
	return append(ids, "band-name", "band-ask", "band-ask-join", "band-renamed", "band-left", "band-out", "band-over", "band-news-start", "band-news-join", "band-news-left", "band-news-rename", "band-plays-as",
		"fail-band-args", "fail-band-name", "fail-band-taken", "fail-band-none", "fail-band-have", "fail-band-they-have", "fail-band-new", "fail-band-far", "fail-band-busy", "fail-band-answer", "fail-band-full", "fail-band-not-in")
}()

// Band is some people who play together under a name.
type Band struct {
	Name    string
	Members []string // Whoever started it first.
	Since   int64
	Plays   int                    `json:",omitempty"` // Pieces they've played, all of them in it.
	Last    int64                  `json:",omitempty"` // When they last did.
	Heard   map[string]int         `json:",omitempty"` // Who's heard them, and how often.
	Gig     *Gig                   `json:",omitempty"` // An evening they've agreed to play (gigs.go).
	Offer   *Gig                   `json:",omitempty"` // The village hall's, for the player to answer (bandstand.go).
	Missed  map[string]int         `json:",omitempty"` // Times each hasn't turned up, since they last did (band_leaving.go).
	Warned  map[string]BandWarning `json:",omitempty"` // Who's said they might leave.
}

// BandsTown is what the town keeps about bands.
type BandsTown struct {
	List     []Band           `json:",omitempty"`
	Together map[string]int   `json:",omitempty"` // Pieces two people have played together, by pairOf.
	Answered map[string]int64 `json:",omitempty"` // Until when somebody who's said no isn't asked again, by who/whom.
}

func pairOf(a, z string) string { return min(a, z) + "|" + max(a, z) }

// bandOf is where somebody's band stands in the list, or -1.
func (b *Town) bandOf(id string) int {
	return slices.IndexFunc(b.Bands.List, func(x Band) bool { return slices.Contains(x.Members, id) })
}

// BandName is what somebody's band is called, or nothing.
func (b *Town) BandName(id string) string {
	if i := b.bandOf(id); i >= 0 {
		return b.Bands.List[i].Name
	}
	return ""
}

// BandWith is everybody else in it, by name.
func (b *Town) BandWith(id string) (names []string) {
	if i := b.bandOf(id); i >= 0 {
		for _, who := range b.Bands.List[i].Members {
			if who != id {
				names = append(names, b.theName(who))
			}
		}
	}
	return names
}

// changeBand works on a copy: a staged town shares the list.
func (b *Town) changeBand(i int, change func(*Band)) {
	b.Bands.List = slices.Clone(b.Bands.List)
	x := b.Bands.List[i]
	x.Members, x.Heard = slices.Clone(x.Members), maps.Clone(x.Heard)
	change(&x)
	b.Bands.List[i] = x
}

// bandOfAll is which band they all are, or -1. Any two of it or more count as it.
func (b *Town) bandOfAll(ids []string) int {
	if len(ids) < 2 {
		return -1
	}
	i := b.bandOf(ids[0])
	if i < 0 || slices.ContainsFunc(ids, func(id string) bool { return !slices.Contains(b.Bands.List[i].Members, id) }) {
		return -1
	}
	return i
}

func (p *Performance) everybody(lead string) []string {
	ids := []string{lead}
	for _, h := range p.With {
		ids = append(ids, h.Who)
	}
	return ids
}

// asBand is a piece played by a band: under its name, and tighter for all the pieces
// they've played before.
func (b *Town) asBand(lead string, p *Performance) {
	i := b.bandOfAll(p.everybody(lead))
	p.Band = ""
	if i < 0 {
		return
	}
	x := b.Bands.List[i]
	p.Band = x.Name
	p.Rough = max(0, p.Rough-pieceSlip*min(bandTightest, x.Plays/b.number(bandPieces)))
}

// playedTogether counts a piece for everybody in it: to each other, and to their band.
func (b *Town) playedTogether(lead string, p *Performance) {
	ids := p.everybody(lead)
	b.Bands.Together = maps.Clone(b.Bands.Together)
	if b.Bands.Together == nil {
		b.Bands.Together = map[string]int{}
	}
	for i, a := range ids {
		for _, z := range ids[i+1:] {
			b.Bands.Together[pairOf(a, z)]++
		}
	}
	if i := b.bandOfAll(ids); i >= 0 {
		b.changeBand(i, func(x *Band) {
			x.Plays++
			x.Last = b.now
			x.atGig(b, p.At)
			x.Missed = maps.Clone(x.Missed)
			for _, id := range ids {
				delete(x.Missed, id)
			}
			if len(x.Missed) == 0 {
				x.Missed = nil
			}
		})
	}
}

// bandHeard is somebody hearing a band. It reports whether they had before.
func (b *Town) bandHeard(id string, p *Performance) (before bool) {
	i := slices.IndexFunc(b.Bands.List, func(x Band) bool { return p.Band != "" && x.Name == p.Band })
	if i < 0 {
		return false
	}
	b.changeBand(i, func(x *Band) {
		before = x.Heard[id] > 0
		if x.Heard == nil {
			x.Heard = map[string]int{}
		}
		x.Heard[id]++
	})
	return before
}

// goodBandName tidies a name, or gives nothing.
func goodBandName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if !plainText(name, bandNameLong) || strings.ContainsAny(name, "{}<>“”\"") {
		return ""
	}
	return name
}

func (b *Town) bandNamed(name string) bool {
	return slices.ContainsFunc(b.Bands.List, func(x Band) bool { return strings.EqualFold(x.Name, name) })
}

// BandNames are some to pick from, none of them taken.
func (b *Town) BandNames(id string, n int) (names []string) {
	for i := 0; len(names) < n && i < n*4; i++ {
		name := goodBandName(b.lineAt("band-name", "The Night Herons", nil, wordMoment{stable: true, key: fmt.Sprint(id, "/", len(b.Bands.List), "/", i)}))
		if name != "" && !b.bandNamed(name) && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// canBeAsked is whether somebody could be asked to be in a band now.
func (b *Town) canBeAsked(id, who string) bool {
	e := b.Entities[who]
	return e.Kind == Actor && who != id && !b.isChild(who) && b.bandOf(who) < 0 && b.Bands.Together[pairOf(id, who)] >= b.numberOf(who, bandAfter) &&
		e.aware() && b.playNear(b.Entities[id].Placement.Cell, e.Placement.Cell) && b.Bands.Answered[who+"/"+id] <= b.now
}

// joinsBand is somebody's answer: a die, with how they like whoever's asking, how much
// they've played together, and their nature.
func (b *Town) joinsBand(id, who string) bool {
	e := b.Entities[who]
	return b.check("band/ask/"+who+"/"+id, uint64(b.now), b.numberOf(who, bandAsks), e.Affection[id], modifier(e.Outgoing), min(3, b.Bands.Together[pairOf(id, who)]/2), min(2, b.skillOf(who, "music")/3))
}

func (b *Town) planBand(view Observation, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	id, who, do := view.ObserverID, args.Target, args.Stream
	mine := b.bandOf(id)
	words := map[string]string{"band": b.BandName(id)}
	if who != "" {
		words["name"], words["Name"] = b.theName(who), capitalize(b.theName(who))
	}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	done := func(verdict, body, message string) (spatialEffect, *actionFailure) {
		return spatialEffect{kind: bandKind, message: message, entityID: id, entity: actor, payload: EventPayload{Target: who, Body: body, Verdict: verdict}}, nil
	}
	name := goodBandName(args.Body)
	if do == bandStart || do == bandRename {
		switch {
		case name == "":
			return no("fail-band-name", "A band's name is up to 40 letters, on one line.")
		case b.bandNamed(name):
			return no("fail-band-taken", "There's a band called that already.")
		}
	}
	if mine < 0 && do != bandStart {
		return no("fail-band-none", "You're not in a band.")
	}
	switch do {
	case bandGig:
		return b.planGig(view, actor, who) // gigs.go
	case bandStand:
		return b.planBandstand(id, actor) // bandstand.go
	case bandAccept, bandDecline:
		return b.planDanceOffer(id, actor, do)
	case bandStart, bandAsk:
		them := b.Entities[who]
		switch {
		case do == bandStart && mine >= 0:
			return no("fail-band-have", "You're in {band} already. It's one band at a time.")
		case them.Kind != Actor || who == id || b.isChild(who):
			return no("fail-band-args", "Say who with.")
		case b.bandOf(who) >= 0:
			return no("fail-band-they-have", "{Name} has a band already.")
		case b.Bands.Together[pairOf(id, who)] < b.numberOf(who, bandAfter):
			return no("fail-band-new", "Play with {name} a few times first.")
		case do == bandAsk && len(b.Bands.List[mine].Members) >= bandMost:
			return no("fail-band-full", "{band} is as big as it can get.")
		case !b.playNear(actor.Placement.Cell, them.Placement.Cell):
			return spatialEffect{}, b.walkOverFirst(view, who)
		case !them.aware():
			return no("fail-band-busy", "{Name} is asleep.")
		case b.Bands.Answered[who+"/"+id] > b.now:
			return no("fail-band-answer", "You've had your answer from {name}. Give it a few days.")
		}
		ask, fallback := "band-ask", "You ask {name} to start a band with you: {band}."
		if do == bandStart {
			words["band"] = name
		} else {
			ask, fallback, name = "band-ask-join", "You ask {name} to join {band}.", words["band"]
		}
		answer, said, verdict := "no", "I'd rather not", do+"/no"
		if b.joinsBand(id, who) {
			answer, said, verdict = "yes", "I'm in", do
		}
		nature := "plain"
		switch {
		case b.prickly(who):
			nature = "prickly"
		case b.warm(who):
			nature = "warm"
		}
		return done(verdict, name, b.fillPhrase(ask, fallback, words)+" "+b.fillPhrase("band-"+answer+"-"+nature, "“"+said+",” says {name}.", words))
	case bandRename:
		words["new"] = name
		return done(do, name, b.fillPhrase("band-renamed", "{band} is called {new} from now on.", words))
	case bandLeave:
		return done(do, words["band"], b.fillPhrase("band-left", "You leave {band}.", words))
	case bandOut:
		if who == id || !slices.Contains(b.Bands.List[mine].Members, who) {
			return no("fail-band-not-in", "{Name} isn't in {band}.")
		}
		return done(do, words["band"], b.fillPhrase("band-out", "You tell {name} they're not in {band} any more.", words))
	}
	return no("fail-band-args", "Start a band, ask somebody to join it, name it, or leave it.")
}

// bandChanged is what came of it (notebook.go).
func (b *Town) bandChanged(event Event) {
	if event.Kind != bandKind {
		return
	}
	id, who, name := event.ActorID, event.Payload.Target, event.Payload.Body
	mine := b.bandOf(id)
	switch event.Payload.Verdict {
	case bandGig, bandStand, bandAccept:
		b.gigAgreed(event) // gigs.go
		return
	case bandDecline:
		if mine >= 0 {
			b.changeBand(mine, func(x *Band) { x.Offer = nil })
		}
		return
	case bandStart:
		if mine < 0 && b.bandOf(who) < 0 {
			b.Bands.List = append(slices.Clone(b.Bands.List), Band{Name: name, Members: []string{id, who}, Since: event.Tick, Last: event.Tick})
		}
	case bandAsk:
		if mine >= 0 && b.bandOf(who) < 0 {
			b.changeBand(mine, func(x *Band) { x.Members = append(x.Members, who) })
		}
	case bandStart + "/no", bandAsk + "/no", bandGig + "/no":
		b.Bands.Answered = maps.Clone(b.Bands.Answered)
		if b.Bands.Answered == nil {
			b.Bands.Answered = map[string]int64{}
		}
		b.Bands.Answered[who+"/"+id] = event.Tick + minutesPerDay*int64(b.numberOf(who, bandMindDays))
		return
	case bandRename:
		if mine >= 0 {
			b.changeBand(mine, func(x *Band) { x.Name = name })
		}
		return
	case bandLeave:
		for _, other := range b.leavesBand(id) {
			if e := b.Entities[other]; other != b.playerID() && b.prickly(other) {
				b.irritate(&e, other, 1)
				b.Entities[other] = e
			}
		}
		return
	case bandOut:
		b.leavesBand(who)
		e := b.Entities[who]
		b.irritate(&e, who, 2)
		b.Entities[who] = e
		b.trustLess(who, id, 1)
		return
	}
	b.warmTo(id, who)
	b.warmTo(who, id)
}

// leavesBand takes somebody out of theirs, and gives who's left. One person isn't a
// band.
func (b *Town) leavesBand(id string) (left []string) {
	i := b.bandOf(id)
	if i < 0 {
		return nil
	}
	b.changeBand(i, func(x *Band) {
		x.Members = slices.DeleteFunc(x.Members, func(who string) bool { return who == id })
		left = x.Members
	})
	if len(left) < 2 {
		b.Bands.List = slices.Delete(b.Bands.List, i, i+1) // changeBand's copy.
	}
	return left
}

// startsBands is a townsperson who's just finished a piece with somebody they've
// played with a few times, asking them to make a band of it.
func (b *Town) startsBands(scope Scope, id string, tick int64) (spatialEffect, bool) {
	p := b.Entities[id].Playing
	if p == nil || len(p.With) == 0 || tick < p.Until || tick > p.Until+readyAgain || p.At != b.Entities[id].Placement.Cell || !b.chance("band/wants/"+id, uint64(p.From), 100, int64(b.numberOf(id, bandWants))) {
		return spatialEffect{}, false
	}
	for _, h := range p.With {
		if h.Who == b.playerID() || !b.canBeAsked(id, h.Who) {
			continue
		}
		args := ActionArgs{Stream: bandAsk, Target: h.Who}
		if b.bandOf(id) < 0 {
			names := b.BandNames(id, 1)
			if len(names) == 0 {
				continue
			}
			args.Stream, args.Body = bandStart, names[0]
		}
		if effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionBand, Args: args}); failure == nil {
			return effect, true
		}
	}
	return spatialEffect{}, false
}

func (b *Town) bandmates(id, who string) int {
	if b.bandOfAll([]string{id, who}) >= 0 {
		return bandmateBonus
	}
	return 0
}

// bandPractices has a band of townsfolk meet of an evening to play, at the home of
// whoever has music for them (meet_to_play.go has them come).
func (b *Town) bandPractices(tick int64) {
	if b.ClockMinute(tick) != practiceAsked {
		return
	}
	b.bandMoods(tick)   // band_leaving.go
	b.offersDance(tick) // bandstand.go
	meet := tick + eveningPlay - practiceAsked
	free := func(id string) bool {
		saved := b.now
		b.now = meet
		defer func() { b.now = saved }()
		e := b.Entities[id]
		return !e.Dead && e.HeldUntil == 0 && e.PlayDate == nil && !b.workSoon(id, meet) && !b.workSoon(id, meet+stayToPlay)
	}
	for i, x := range b.Bands.List {
		if x.Offer != nil && x.Offer.Meet <= meet {
			b.changeBand(i, func(x *Band) { x.Offer = nil }) // Never answered.
		}
		if slices.Contains(x.Members, b.playerID()) {
			continue
		}
		b.seeksGig(i, tick) // gigs.go
		x = b.Bands.List[i]
		if x.Gig != nil && townDay(x.Gig.Meet) == townDay(tick) || !b.chance("band/practice/"+x.Members[0], uint64(townDay(tick)), 100, int64(b.numberOf(x.Members[0], practises))+practiceDue*(townDay(tick)-townDay(max(x.Last, x.Since)))) {
			continue
		}
		members := slices.DeleteFunc(slices.Clone(x.Members), func(id string) bool { return !free(id) })
		if host, song := b.bandHost(members); host != "" {
			for _, id := range members {
				e := b.Entities[id]
				e.PlayDate = &PlayDate{Host: host, Song: song.ID, Title: song.Title, Place: meetHome, At: b.homeOf(host).Entry, Meet: meet, Coming: true}
				b.Entities[id] = e
			}
		}
	}
}

// bandHost is whose home, and which piece: one with a part for each of them.
func (b *Town) bandHost(members []string) (host string, song Song) {
	if len(members) < 2 {
		return "", Song{}
	}
	for _, id := range members {
		if b.homeOf(id) == nil {
			continue
		}
		on := []string{}
		for _, who := range members {
			name := b.Entities[instrumentID(who)].Name
			if name == "" || who != id && !b.brings(who, name) {
				break // A piano stays where it is.
			}
			on = append(on, name)
		}
		for _, s := range b.Entities[id].Sheets {
			if len(on) == len(members) && s.Parts != "" && s.share(on) != nil {
				return id, s.Song
			}
		}
	}
	return "", Song{}
}

// addBands is the bands a new town has already: neighbours who play, with a piece
// they can play together, whose evenings aren't all taken by work.
func (b *Town) addBands(songs []Song) {
	var players []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && len(b.Entities[id].Sheets) > 0 && !b.worksEvenings(id) {
			players = append(players, id)
		}
	}
	most := max(1, b.townsfolkCount()/bandPeople)
	for i, id := range players {
		if len(b.Bands.List) >= most {
			return
		}
		if b.bandOf(id) >= 0 {
			continue
		}
		members, on := []string{id}, []string{b.Entities[instrumentID(id)].Name}
		k := slices.IndexFunc(b.Entities[id].Sheets, func(s Sheet) bool { return s.Parts != "" && s.partFor(on[0]) })
		if k < 0 {
			continue
		}
		song := b.Entities[id].Sheets[k].Song
		size := b.rangeFor("band/size/"+id, 2, 4)
		for _, who := range players[i+1:] {
			name := b.Entities[instrumentID(who)].Name
			if !b.brings(who, name) && slices.ContainsFunc(members, func(id string) bool { return !b.brings(id, b.Entities[instrumentID(id)].Name) }) {
				continue // They couldn't both practise at home.
			}
			if len(members) < size && b.bandOf(who) < 0 && song.share(append(slices.Clone(on), name)) != nil {
				members, on = append(members, who), append(on, name)
			}
		}
		b.bandReady(members, songs)
		names := b.BandNames(id, 1)
		if len(members) < 2 || len(names) == 0 {
			continue
		}
		plays := b.numberOf(id, bandOldPlays)
		b.Bands.List = append(b.Bands.List, Band{Name: names[0], Members: members, Plays: plays})
		if b.Bands.Together == nil {
			b.Bands.Together = map[string]int{}
		}
		for i, a := range members {
			for _, z := range members[i+1:] {
				b.Bands.Together[pairOf(a, z)] = plays
			}
		}
	}
}

// worksEvenings is whether somebody's hours take the time bands practise at.
func (b *Town) worksEvenings(id string) bool {
	_, _, start, end, ok := b.workShiftOf(id)
	return ok && start-workWithin < eveningPlay+stayToPlay && end > eveningPlay
}

// bandReady puts first whoever has something to carry to an evening out, with a piece
// that two of the band can play there.
func (b *Town) bandReady(members []string, songs []Song) {
	i := slices.IndexFunc(members, func(id string) bool { return b.brings(id, b.Entities[instrumentID(id)].Name) })
	if len(members) < 2 || i < 0 {
		return
	}
	members[0], members[i] = members[i], members[0]
	lead := members[0]
	if _, ok := b.gigSong(lead, members, ""); ok {
		return
	}
	var fit []Song
	for _, s := range songs {
		if s.Parts != "" && slices.ContainsFunc(members[1:], func(id string) bool {
			theirs := b.Entities[instrumentID(id)].Name
			return b.brings(id, theirs) && s.share([]string{b.Entities[instrumentID(lead)].Name, theirs}) != nil
		}) {
			fit = append(fit, s)
		}
	}
	if len(fit) > 0 {
		e := b.Entities[lead]
		e.Sheets = append(slices.Clone(e.Sheets), Sheet{Song: fit[seededSample(b.Seed, "band/piece/"+lead, 0)%uint64(len(fit))]})
		b.Entities[lead] = e
	}
}

// bandLine is what the player's told of a band: one they're in, or people near them.
func (b *Town) bandLine(viewer string, event Event, sees bool) string {
	if event.Kind != bandKind || event.ActorID == viewer {
		return ""
	}
	mine := event.Payload.Target == viewer || event.Payload.Body == b.BandName(viewer)
	if !mine && !sees {
		return ""
	}
	words := map[string]string{"Name": capitalize(b.theName(event.ActorID)), "name": b.theName(event.ActorID), "band": event.Payload.Body, "other": ""}
	if event.Payload.Target != "" {
		words["other"] = b.theName(event.Payload.Target)
	}
	switch event.Payload.Verdict {
	case bandStart:
		return b.fillPhrase("band-news-start", "{Name} and {other} have started a band. They're calling it {band}.", words)
	case bandAsk:
		return b.fillPhrase("band-news-join", "{other} has joined {band}.", words)
	case bandLeave:
		return b.fillPhrase("band-news-left", "{Name} has left {band}.", words)
	case bandRename:
		return b.fillPhrase("band-news-rename", "{Name} says the band's called {band} now.", words)
	}
	return ""
}

func (b *Town) validBands() error {
	seen := map[string]bool{}
	for _, x := range b.Bands.List {
		if goodBandName(x.Name) != x.Name || len(x.Members) < 2 || len(x.Members) > bandMost || x.Plays < 0 || x.Gig != nil && (!x.Gig.Stand && b.businessOn(x.Gig.Place) == nil || x.Gig.Meet <= 0 || x.Gig.Fee < 0 || x.Gig.Pieces < 0) {
			return fmt.Errorf("invalid band %q", x.Name)
		}
		for _, id := range x.Members {
			if b.Entities[id].Kind != Actor || seen[id] {
				return fmt.Errorf("invalid member of %q", x.Name)
			}
			seen[id] = true
		}
		for id, n := range x.Heard {
			if b.Entities[id].Kind != Actor || n < 1 {
				return fmt.Errorf("invalid listener to %q", x.Name)
			}
		}
	}
	for pair, n := range b.Bands.Together {
		a, z, _ := strings.Cut(pair, "|")
		if n < 1 || b.Entities[a].Kind != Actor || b.Entities[z].Kind != Actor {
			return errors.New("invalid count of pieces played together")
		}
	}
	return nil
}

// BandWords reads what's said about a band: what's done, whose name, and its name.
func BandWords(said string) (do, who, name string, ok bool) {
	lower := strings.ToLower(said)
	after := func(prefix string) (string, bool) {
		if strings.HasPrefix(lower, prefix) {
			return strings.TrimSpace(said[len(prefix):]), true
		}
		return "", false
	}
	if rest, found := after("start a band with "); found {
		if i := strings.Index(strings.ToLower(rest), " called "); i > 0 {
			return bandStart, rest[:i], strings.TrimSpace(rest[i+len(" called "):]), true
		}
		return bandStart, rest, "", true
	}
	if rest, found := after("ask "); found {
		if who, gig := strings.CutSuffix(rest, " for a gig"); gig && who != "" {
			return bandGig, who, "", true
		}
	}
	if rest, found := after("name the band "); found {
		return bandRename, "", rest, true
	}
	if do := map[string]string{"take the bandstand": bandStand, "play the dance": bandAccept, "turn down the dance": bandDecline}[lower]; do != "" {
		return do, "", "", true
	}
	if lower == "leave the band" {
		return bandLeave, "", "", true
	}
	for prefix, do := range map[string]string{"ask ": bandAsk, "tell ": bandOut} {
		rest, found := after(prefix)
		if cut, joins := strings.CutSuffix(rest, map[string]string{bandAsk: " to join the band", bandOut: " to leave the band"}[do]); found && joins && cut != "" {
			return do, cut, "", true
		}
	}
	return "", "", "", false
}
