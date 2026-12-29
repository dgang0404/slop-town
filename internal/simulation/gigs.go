// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// A band's evenings out (docs/plans/sound.md, "How bands go"; owner, 28 December 2026):
// somebody in it asks whoever works at a pub or a café for an evening there. They say
// yes by how well known the band is and how practised. Everybody in it comes at the
// time, plays a few pieces to whoever's in, and is paid a fee by the place, besides
// what people tip. Nobody playing on the night is remembered. Townsfolk's bands do the
// same by themselves.

const (
	bandGig = "gig" // With Target, whoever works there.

	meetGig    = "gig"      // A PlayDate's Place.
	gigOver    = "gig_over" // By whoever's band it is, its Delta what each was paid, after tax, its Value the pieces.
	gigLasts   = 100        // Minutes from when it begins.
	gigEarly   = 30         // Minutes before it that count as well.
	mostKnown  = 5          // How well known a band can be, for an answer or a fee.
	gigFeeStep = 2          // A better known band's fee goes up by a part in this.
)

var (
	gigAsks   = seededNumber{"gives a band an evening", 11, 15} // To beat.
	gigPieces = seededNumber{"pieces for an evening", 2, 4}
	gigGoers  = seededNumber{"goes to hear a band", 20, 50}         // Out of a hundred, for whoever knows them or plays.
	gigSeeks  = seededNumber{"a band looks for an evening", 20, 45} // Out of a hundred, each day.
	gigGrudge = seededNumber{"days before a band that didn't come is asked back", 14, 28}
)

var gigPhraseIDs = []string{"gig-ask", "gig-yes", "gig-no", "gig-paid", "gig-paid-none", "gig-missed",
	"fail-gig-where", "fail-gig-have", "fail-gig-music", "fail-gig-answer", "fail-gig-busy"}

// Gig is an evening a band has agreed to play.
type Gig struct {
	Place  string // The floor.
	Meet   int64
	Fee    int64 `json:",omitempty"` // For all of them.
	Pieces int   `json:",omitempty"` // Played there so far.
	Stand  bool  `json:",omitempty"` // At the bandstand (bandstand.go).
}

// known is how well the town knows a band, from 0 to mostKnown: a tenth of the town
// having heard them for each.
func (b *Town) bandKnown(x Band) int {
	return min(mostKnown, 10*len(x.Heard)/max(1, b.townsfolkCount()))
}

// gigPlace is where somebody at work could give a band an evening, or nil.
func (b *Town) gigPlace(keeper string) *Business {
	bz := b.businessAt(b.Entities[keeper].Placement.Cell)
	if bz == nil || bz.Shut || !slices.Contains(tableKinds, bz.Kind) || !b.employedAt(bz, keeper) {
		return nil
	}
	return bz
}

// gigTime is the next evening, or afternoon where they shut early, that a place could
// have a band: not today, and none with another there.
func (b *Town) gigTime(bz *Business, now int64) int64 {
	morning := now - int64(b.ClockMinute(now))
	for day := int64(1); day <= 7; day++ {
		for _, minute := range []int64{eveningPlay, afternoonPlay} {
			meet := morning + day*minutesPerDay + minute
			if b.openAt(bz, meet) && b.openAt(bz, meet+gigLasts/2) && !slices.ContainsFunc(b.Bands.List, func(x Band) bool {
				return x.Gig != nil && x.Gig.Place == bz.FloorID && townDay(x.Gig.Meet) == townDay(meet)
			}) {
				return meet
			}
		}
	}
	return 0
}

// gigSong is a piece somebody has the music for, that one more of the band at least can
// play with them away from home, where there's no piano.
func (b *Town) gigSong(lead string, members []string, after string) (song Song, ok bool) {
	carried := func(id string) string {
		if own := b.Entities[instrumentID(id)]; !own.Gone && instrumentWeights[own.Name] > 0 && slices.Contains(b.instrumentsOf(id), own.Name) {
			return own.Name
		}
		for _, name := range b.instrumentsOf(id) {
			if instrumentWeights[name] > 0 {
				return name
			}
		}
		return ""
	}
	mine := carried(lead)
	var fit []Song
	for _, s := range b.Entities[lead].Sheets {
		if s.Parts != "" && mine != "" && slices.ContainsFunc(members, func(id string) bool {
			theirs := carried(id)
			return id != lead && theirs != "" && s.share([]string{mine, theirs}) != nil
		}) {
			fit = append(fit, s.Song)
		}
	}
	if len(fit) == 0 {
		return Song{}, false
	}
	i := slices.IndexFunc(fit, func(s Song) bool { return s.ID == after })
	return fit[(i+1)%len(fit)], true
}

// takesBand is a place's answer: a die, with how well known the band is and how
// practised, and how whoever's asked likes whoever asks.
func (b *Town) takesBand(bz *Business, keeper, id string, x Band) bool {
	return b.check("gig/ask/"+bz.FloorID+"/"+id, uint64(b.now), b.numberOf(bz.FloorID, gigAsks), 2*b.bandKnown(x), min(bandTightest, x.Plays/b.number(bandPieces)), min(3, b.Entities[keeper].Affection[id]))
}

func (b *Town) gigFee(bz *Business, x Band, meet int64) int64 {
	fee := b.coinsBetween("gig/fee/"+bz.FloorID, uint64(meet), 3, 6) * int64(len(x.Members))
	return min(fee+fee*int64(b.bandKnown(x))/gigFeeStep, bz.Money/2)
}

// canAskGig is whether somebody near could give a band of theirs an evening.
func (b *Town) canAskGig(id, keeper string) bool {
	i := b.bandOf(id)
	return i >= 0 && keeper != id && b.Bands.List[i].Gig == nil && b.gigPlace(keeper) != nil && b.Bands.Answered[keeper+"/"+id] <= b.now
}

func (b *Town) planGig(view Observation, actor SpatialEntity, keeper string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	x := b.Bands.List[b.bandOf(id)]
	bz := b.gigPlace(keeper)
	words := map[string]string{"band": x.Name, "name": b.theName(keeper), "Name": capitalize(b.theName(keeper))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	if bz == nil {
		return no("fail-gig-where", "Ask somebody at work in a pub or a café.")
	}
	meet := b.gigTime(bz, b.now)
	song, ok := b.gigSong(id, x.Members, "")
	switch {
	case x.Gig != nil:
		return no("fail-gig-have", "{band} have an evening booked already.")
	case !b.playNear(actor.Placement.Cell, b.Entities[keeper].Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, keeper)
	case !ok:
		return no("fail-gig-music", "You need music in parts that two of you can play away from home. A piano stays where it is.")
	case b.Bands.Answered[keeper+"/"+id] > b.now:
		return no("fail-gig-answer", "You've had your answer from {name}. Give it a few days.")
	case meet == 0 || !b.Entities[keeper].aware():
		return no("fail-gig-busy", "{Name} can't find you an evening this week.")
	}
	payload := EventPayload{Target: keeper, Body: x.Name, Verdict: bandGig + "/no", Stream: song.ID}
	message := b.fillPhrase("gig-ask", "You ask {name} for an evening for {band}.", words) + " "
	if b.takesBand(bz, keeper, id, x) {
		payload.Verdict, payload.Value, payload.Delta, payload.Destination = bandGig, uint64(meet), b.gigFee(bz, x, meet), bz.Entry
		words["when"], words["fee"] = b.meetWhen(meet, b.now), b.amount(payload.Delta)
		message += b.fillPhrase("gig-yes", "“{when}, then, and {fee} between you,” says {name}.", words)
	} else {
		message += b.fillPhrase("gig-no", "“Nobody here's heard of you yet,” says {name}.", words)
	}
	return spatialEffect{kind: bandKind, message: message, entityID: id, entity: actor, payload: payload}, nil
}

// gigAgreed has everybody in the band keep the time (bandChanged).
func (b *Town) gigAgreed(event Event) {
	i := b.bandOf(event.ActorID)
	if i < 0 {
		return
	}
	at, meet := event.Payload.Destination, int64(event.Payload.Value)
	b.changeBand(i, func(x *Band) {
		x.Gig, x.Offer = &Gig{Place: at.FloorID, Meet: meet, Fee: event.Payload.Delta, Stand: event.Payload.Verdict == bandStand}, nil
	})
	b.bookGig(i, event.ActorID, b.sheetNamed(event.ActorID, event.Payload.Stream), at, meet)
}

func (b *Town) bookGig(i int, lead string, song Song, at CellPosition, meet int64) {
	for _, id := range b.Bands.List[i].Members {
		e := b.Entities[id]
		if e.PlayDate != nil && id != lead {
			continue // Promised elsewhere.
		}
		if id != lead && len(b.instrumentsOf(id)) > 0 && !slices.ContainsFunc(b.instrumentsOf(id), func(name string) bool { return instrumentWeights[name] > 0 && song.partFor(name) }) {
			continue // Nothing they could bring. Somebody with none at all sings (singing.go).
		}
		coming := b.chance("gig/comes/"+id, uint64(meet), 100, int64(b.numberOf(id, comesToPlay)+2*e.Careful+bandKnownBonus))
		e.PlayDate = &PlayDate{Host: lead, Song: song.ID, Title: song.Title, Place: meetGig, At: at, Meet: meet, Coming: coming || id == lead}
		b.Entities[id] = e
	}
}

// gigNights is each evening as it goes: the next piece, for a band of townsfolk, and
// what they're paid when it's over. Called each minute (changes.go).
func (b *Town) gigNights(tick int64) {
	for i := 0; i < len(b.Bands.List); i++ {
		x := b.Bands.List[i]
		if x.Gig == nil || tick < x.Gig.Meet {
			continue
		}
		var there []string
		playing, lead := false, ""
		for _, id := range x.Members {
			e := b.Entities[id]
			if !b.gigHere(x.Gig, e.Placement.Cell) || !e.aware() {
				continue
			}
			there = append(there, id)
			playing = playing || e.Playing != nil && tick < e.Playing.Until && e.BusyWith == ActionPlayPiece
			if e.PlayDate != nil && e.PlayDate.Host == id && e.PlayDate.There {
				lead = id
			}
		}
		full := x.Gig.Pieces >= b.numberOf(x.Name, gigPieces)
		switch {
		case playing:
		case full || tick >= x.Gig.Meet+gigLasts:
			b.gigPaid(i, there)
		case lead != "" && b.isTownsfolk(lead) && x.Gig.Pieces > 0 && b.Entities[lead].PlayWith == nil:
			last := ""
			if p := b.Entities[lead].Playing; p != nil {
				last = p.ID
			}
			if song, ok := b.gigSong(lead, there, last); ok {
				for _, id := range there {
					e := b.Entities[id]
					e.PlayWith = &PlayWith{With: lead, Song: song.ID, Until: tick + readyAgain}
					if id != lead {
						b.waitAbout(id, &e, tick+readyAgain)
					}
					b.Entities[id] = e
				}
			}
		}
	}
}

// gigPaid is the end of the evening: the fee between whoever was there, or a place
// that won't ask them back for a while.
func (b *Town) gigPaid(i int, there []string) {
	x := b.Bands.List[i]
	bz := b.businessOn(x.Gig.Place)
	b.changeBand(i, func(x *Band) { x.Gig = nil })
	for _, id := range x.Members {
		if e := b.Entities[id]; e.PlayDate != nil && e.PlayDate.Place == meetGig {
			e.PlayDate, e.PlayWith = nil, nil
			b.Entities[id] = e
			b.putInstrumentBack(id)
		}
	}
	if len(there) == 0 {
		there = x.Members[:1]
	}
	if x.Gig.Pieces == 0 {
		b.Bands.Answered = maps.Clone(b.Bands.Answered)
		if b.Bands.Answered == nil {
			b.Bands.Answered = map[string]int64{}
		}
		if bz != nil {
			for _, id := range x.Members {
				b.Bands.Answered[bz.Worker+"/"+id] = b.now + minutesPerDay*int64(b.numberOf(bz.FloorID, gigGrudge))
			}
		}
		b.note(there[0], gigOver, EventPayload{Body: x.Name, Destination: CellPosition{FloorID: x.Gig.Place}})
		return
	}
	each := int64(0)
	if bz != nil {
		share := min(x.Gig.Fee, bz.Money) / int64(len(there))
		for _, id := range there {
			had := b.Entities[id].Money
			b.pay(id, &bz.Money, share) // Taxed, like any income.
			each = b.Entities[id].Money - had
			e := b.Entities[id]
			feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
			b.Entities[id] = e
		}
	}
	stream := ""
	if x.Gig.Stand {
		stream = bandStand
	}
	b.note(there[0], gigOver, EventPayload{Body: x.Name, Delta: each, Value: uint64(x.Gig.Pieces), Stream: stream, Destination: CellPosition{FloorID: x.Gig.Place}})
}

// gigWhere is the place somebody's band is booked at, by name.
func (b *Town) gigWhere(id string) string {
	if i := b.bandOf(id); i >= 0 && b.Bands.List[i].Gig != nil {
		if b.Bands.List[i].Gig.Stand {
			return bandstandKey
		}
		if bz := b.businessOn(b.Bands.List[i].Gig.Place); bz != nil {
			return b.shopName(bz)
		}
	}
	return "place that booked you"
}

// atGig counts a piece of an evening's (playedTogether).
func (x *Band) atGig(b *Town, at CellPosition) {
	tick := b.now
	if g := x.Gig; g != nil && b.gigHere(g, at) && tick >= g.Meet-gigEarly && tick < g.Meet+gigLasts {
		next := *g
		next.Pieces++
		x.Gig = &next
	}
}

// gigHere is whether somewhere is where they said they'd play.
func (b *Town) gigHere(g *Gig, at CellPosition) bool {
	if g.Stand {
		stand, ok := b.bandstand()
		return ok && b.soundReaches(stand, at, handsReach)
	}
	return at.FloorID == g.Place
}

// gigErrand is going out to hear a band somebody knows, or anybody who plays.
func (b *Town) gigErrand(id string, tick int64) string {
	for _, x := range b.Bands.List {
		if x.Gig == nil || townDay(x.Gig.Meet) != townDay(tick) || slices.Contains(x.Members, id) || x.Heard[id] == 0 && b.skillOf(id, "music") == 0 {
			continue
		}
		if b.chance("gig/goes/"+id, uint64(townDay(tick)), 100, int64(b.numberOf(id, gigGoers))) {
			if x.Gig.Stand {
				return outingWalk // Along the street, where it's heard.
			}
			return x.Gig.Place
		}
	}
	return ""
}

// seeksGig is a band of townsfolk asking somewhere for an evening. It's settled between
// them and whoever runs the place, over the day.
func (b *Town) seeksGig(i int, tick int64) {
	x := b.Bands.List[i]
	lead := x.Members[0]
	if x.Gig != nil || !b.chance("gig/seeks/"+lead, uint64(townDay(tick)), 100, int64(b.numberOf(lead, gigSeeks))) {
		return
	}
	song, ok := b.gigSong(lead, x.Members, "")
	if at, stands := b.bandstand(); ok && stands && b.Entities[lead].PlayDate == nil && b.chance("gig/stand/"+lead, uint64(townDay(tick)), 100, int64(b.numberOf(lead, standsUp))) {
		if meet := b.nextSunday(tick); meet > 0 {
			b.changeBand(i, func(x *Band) { x.Gig = &Gig{Place: at.FloorID, Meet: meet, Stand: true} })
			b.bookGig(i, lead, song, at, meet)
			return
		}
	}
	var places []*Business
	for j := range b.Businesses {
		if bz := &b.Businesses[j]; !bz.Shut && bz.Worker != "" && slices.Contains(tableKinds, bz.Kind) && b.openAt(bz, tick) && b.Bands.Answered[bz.Worker+"/"+lead] <= tick {
			places = append(places, bz)
		}
	}
	if !ok || len(places) == 0 || b.Entities[lead].PlayDate != nil {
		return
	}
	bz := places[seededSample(b.Seed, "gig/where/"+lead, uint64(townDay(tick)))%uint64(len(places))]
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	meet := b.gigTime(bz, tick)
	if meet == 0 || !b.takesBand(bz, bz.Worker, lead, x) {
		return
	}
	fee := b.gigFee(bz, x, meet)
	b.changeBand(i, func(x *Band) { x.Gig = &Gig{Place: bz.FloorID, Meet: meet, Fee: fee} })
	b.bookGig(i, lead, song, bz.Entry, meet)
}

// gigLine is what the player's told at the end of their band's evening.
func (b *Town) gigLine(viewer string, event Event) string {
	if event.Kind != gigOver || event.Payload.Body != b.BandName(viewer) {
		return ""
	}
	words := map[string]string{"band": event.Payload.Body, "fee": b.amount(event.Payload.Delta)}
	switch {
	case event.Payload.Value > 0 && event.Payload.Stream == bandStand:
		return b.fillPhrase("stand-over", "That's your Sunday at the bandstand. A few more people know {band} now.", words)
	case event.Payload.Value == 0:
		return b.fillPhrase("gig-missed", "Nobody played tonight. They won't be asking {band} back for a while.", words)
	case event.Payload.Delta == 0:
		return b.fillPhrase("gig-paid-none", "That's the evening done, though there's nothing in the till to pay you.", words)
	}
	return b.fillPhrase("gig-paid", "That's the evening done, and {fee} each, after tax.", words)
}
