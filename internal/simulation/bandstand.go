// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

// The bandstand, and the dance's band (docs/plans/sound.md, "How bands go"; owner, 28
// December 2026). A bigger town has a bandstand out on the street. A band can put its
// name down for the next Sunday afternoon there: no fee, but anybody about hears it,
// and tips. A band the town knows well is asked by the village hall to play the week's
// dance, and says yes or no.

const (
	bandStand   = "stand"   // Putting the band down for the bandstand.
	bandAccept  = "accept"  // The hall's dance.
	bandDecline = "decline" // And not.

	danceOffer   = "dance_offer" // To whoever's in the band, its Body the band's name, its Value when.
	bandstandKey = "bandstand"
	sunday       = 6 // Days after the week's first.
	danceKnown   = 2 // How well known a band has to be for the hall to ask it.
)

var standsUp = seededNumber{"a band takes the bandstand", 15, 35} // Out of a hundred, for a band of townsfolk looking for somewhere.

var bandstandPhraseIDs = []string{"bandstand-detail", "stand-booked", "stand-over", "dance-offer", "dance-accept", "dance-decline", "fail-stand-near", "fail-stand-taken", "fail-dance-offer"}

func (b *Town) bandstandID() string { return url.PathEscape(b.WorldID) + "/" + bandstandKey }

// addBandstand puts it on the street of a town big enough to fill it.
func (b *Town) addBandstand() {
	if !b.bigTown() || len(b.Bands.List) == 0 {
		return
	}
	if free := b.freeStreetSquares(); len(free) > 0 {
		at := free[seededSample(b.Seed, "street/furniture/bandstand", 0)%uint64(len(free))]
		b.Entities[b.bandstandID()] = SpatialEntity{Name: "bandstand", Kind: Item, CloseDetail: b.lineAt("bandstand-detail", "a painted roof on iron posts, and a slate for names", nil, wordMoment{stable: true, key: bandstandKey}), Placement: Placement{Cell: at}}
	}
}

// bandstand is where it stands.
func (b *Town) bandstand() (CellPosition, bool) {
	e, ok := b.Entities[b.bandstandID()]
	return e.Placement.Cell, ok
}

// nextSunday is the afternoon nobody has yet, or nothing for the next fortnight.
func (b *Town) nextSunday(now int64) int64 {
	morning := now - int64(b.ClockMinute(now))
	for day := int64(1); day <= 2*weekLength; day++ {
		meet := morning + day*minutesPerDay + afternoonPlay
		if (townDay(meet)-1)%weekLength != sunday {
			continue
		}
		taken := false
		for _, x := range b.Bands.List {
			taken = taken || x.Gig != nil && x.Gig.Stand && townDay(x.Gig.Meet) == townDay(meet)
		}
		if !taken {
			return meet
		}
	}
	return 0
}

// canTakeStand is whether somebody's beside it, with a band that isn't booked.
func (b *Town) canTakeStand(id string) bool {
	at, ok := b.bandstand()
	i := b.bandOf(id)
	return ok && i >= 0 && b.Bands.List[i].Gig == nil && b.soundReaches(at, b.Entities[id].Placement.Cell, handsReach)
}

func (b *Town) planBandstand(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	x := b.Bands.List[b.bandOf(id)]
	at, ok := b.bandstand()
	meet := b.nextSunday(b.now)
	song, can := b.gigSong(id, x.Members, "")
	words := map[string]string{"band": x.Name}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	switch {
	case x.Gig != nil:
		return no("fail-gig-have", "{band} have an evening booked already.")
	case !ok || !b.soundReaches(at, actor.Placement.Cell, handsReach):
		return no("fail-stand-near", "Names go on the slate at the bandstand. You'd have to be beside it.")
	case !can:
		return no("fail-gig-music", "You need music in parts that two of you can play away from home. A piano stays where it is.")
	case meet == 0:
		return no("fail-stand-taken", "The next two Sundays are taken.")
	}
	words["when"] = b.meetWhen(meet, b.now)
	return spatialEffect{kind: bandKind, message: b.fillPhrase("stand-booked", "You write {band} on the slate, for Sunday: {when}.", words), entityID: id, entity: actor,
		payload: EventPayload{Body: x.Name, Verdict: bandStand, Stream: song.ID, Value: uint64(meet), Destination: at}}, nil
}

// offersDance is the hall asking the best known band to play the week's dance, the day
// before it. Townsfolk's bands say yes if they can.
func (b *Town) offersDance(tick int64) {
	day := townDay(tick) + 1
	if (day-1)%weekLength != b.danceWeekday() {
		return
	}
	meet := tick - int64(b.ClockMinute(tick)) + minutesPerDay + danceFrom
	hall := b.hallOn(meet)
	if hall == nil {
		return
	}
	best := -1
	for i, x := range b.Bands.List {
		if x.Gig == nil && b.bandKnown(x) >= danceKnown && (best < 0 || len(x.Heard) > len(b.Bands.List[best].Heard)) {
			best = i
		}
	}
	if best < 0 {
		return
	}
	x := b.Bands.List[best]
	gig := Gig{Place: hall.FloorID, Meet: meet, Fee: b.gigFee(hall, x, meet)}
	if me := b.playerID(); me != "" && b.bandOf(me) == best {
		b.changeBand(best, func(x *Band) { x.Offer = &gig })
		b.note(me, danceOffer, EventPayload{Target: me, Body: x.Name, Value: uint64(meet), Delta: gig.Fee})
		return
	}
	if song, ok := b.gigSong(x.Members[0], x.Members, ""); ok && b.Entities[x.Members[0]].PlayDate == nil {
		b.changeBand(best, func(x *Band) { x.Gig = &gig })
		b.bookGig(best, x.Members[0], song, hall.Entry, meet)
	}
}

func (b *Town) planDanceOffer(id string, actor SpatialEntity, do string) (spatialEffect, *actionFailure) {
	x := b.Bands.List[b.bandOf(id)]
	words := map[string]string{"band": x.Name}
	if x.Offer == nil || x.Offer.Meet <= b.now {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-dance-offer", "Nobody's asked you to play a dance.")
	}
	payload := EventPayload{Body: x.Name, Verdict: do}
	if do == bandDecline {
		return spatialEffect{kind: bandKind, message: b.fillPhrase("dance-decline", "You tell the hall {band} can't make it.", words), entityID: id, entity: actor, payload: payload}, nil
	}
	song, ok := b.gigSong(id, x.Members, "")
	hall := b.businessOn(x.Offer.Place)
	if !ok || hall == nil {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-gig-music", "You need music in parts that two of you can play away from home. A piano stays where it is.")
	}
	payload.Stream, payload.Value, payload.Delta, payload.Destination = song.ID, uint64(x.Offer.Meet), x.Offer.Fee, hall.Entry
	words["when"] = b.meetWhen(x.Offer.Meet, b.now)
	return spatialEffect{kind: bandKind, message: b.fillPhrase("dance-accept", "You tell the hall yes. {band} play the dance {when}.", words), entityID: id, entity: actor, payload: payload}, nil
}

// danceOfferLine is the hall's word to the player.
func (b *Town) danceOfferLine(viewer string, event Event) string {
	if event.Kind != danceOffer || event.Payload.Target != viewer {
		return ""
	}
	return b.fillPhrase("dance-offer", "Word comes from the village hall: would {band} play tomorrow's dance? There's {fee} in it.", map[string]string{"band": event.Payload.Body, "fee": b.amount(event.Payload.Delta)})
}
