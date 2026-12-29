// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Singing (docs/plans/sound.md; the owner's answers, 28 December 2026: "you can sing
// anywhere, with a band or a player, townsfolk sing by themselves"). Somebody singing
// sings the tune of a piece they know, humming or la la la, and carries on with what
// they're doing: walking, working or sitting in the pub. Whoever's near likes it or
// doesn't, by their nature. Anybody can sing along with whoever's playing, and doing so
// is playing together, so a band can have a singer.

const (
	ActionSing ActionKind = "sing" // Body is the piece, or "" for anything; Target is who to sing along with; Stream is "stop" to leave off.

	singStop    = "stop"
	voice       = "voice"      // What it's sung on, where an instrument would be.
	sangKind    = "sang"       // The event: its Verdict is how it went, or "stop".
	sangHeard   = "sang_heard" // What a listener makes of it: its Verdict is "like", "mind" or "tip".
	singCarries = 6            // Squares out of doors it's heard over.
	singTops    = 40           // Out of a hundred: the most one listener's chance to mind it can be.
)

var (
	singsBy    = seededNumber{"sings to themselves", 0, 6}      // Out of a thousand, each minute they could.
	singsAlong = seededNumber{"sings along", 4, 14}             // Out of a hundred, once a piece, for somebody by whoever's playing.
	singLiked  = seededNumber{"likes hearing singing", 8, 22}   // Out of a hundred, once a song.
	singMinded = seededNumber{"minds hearing singing", 3, 12}   // The same,
	singNight  = seededNumber{"minds singing at night", 20, 45} // and late.
)

var singPhraseIDs = []string{"sing-begin", "sing-along", "sing-well", "sing-fair", "sing-badly", "sing-stop", "sing-like", "sing-mind", "sing-mind-late", "sing-tip", "sing-with-you", "fail-sing-quiet", "fail-sing-unknown", "fail-sing-none", "fail-sing-with", "fail-sing-playing"}

// Singing is what somebody's singing, or last sang.
type Singing struct {
	Song
	From, Until int64
	Slips       int      `json:",omitempty"` // Out of a hundred.
	Along       string   `json:",omitempty"` // Whoever they're singing along with.
	Heard       []string `json:",omitempty"` // Who's made up their mind about it.
}

// singingNow is that, while it lasts. Over is a song that's come to its end, which the
// page may still be playing.
func (b *Town) singingNow(id string, tick int64) (s *Singing, over bool) {
	e := b.Entities[id]
	if s = e.Singing; s == nil || !e.aware() || tick < s.From {
		return nil, false
	}
	if over = tick >= s.Until; !over && s.Along != "" {
		if p, done := b.performing(s.Along, tick); p == nil || done || p.ID != s.ID {
			return nil, false // They left off, and so did the singing.
		}
	}
	return s, over
}

// tunesOf are the pieces somebody knows well enough to sing: those they have the music
// of, those they have at home, and what everybody in town has on of an evening.
func (b *Town) tunesOf(id string) (tunes []Song) {
	add := func(s Song) {
		if s.Minutes > 0 && !slices.ContainsFunc(tunes, func(o Song) bool { return o.ID == s.ID }) {
			tunes = append(tunes, s)
		}
	}
	for _, s := range b.Entities[id].Sheets {
		add(s.Song)
	}
	if id == b.playerID() && b.Home != nil {
		if home := b.Entities[songPlayerID(b.Home.FloorID)]; home.Songs != nil {
			for _, s := range home.Songs.Songs {
				add(s)
			}
		}
	}
	for _, s := range b.Airs {
		if id != b.playerID() || len(tunes) < SongsOfYourOwn {
			add(s)
		}
	}
	return tunes
}

// singSlips is how it goes: the same roll as playing, though a tune's easier than the
// whole of a piece, and charm helps.
func (b *Town) singSlips(id string, song Song) int {
	e := b.Entities[id]
	song.Hard = 1 + song.Hard/3
	return max(0, b.pieceSlips(id, e, b.withPlays(id, song))-pieceSlip*max(0, modifier(e.Charm)))
}

func (b *Town) withPlays(id string, song Song) Sheet {
	s := b.musicOf(id, song)
	s.Hard = song.Hard
	return s
}

// canSingWith is whether somebody could sing along with whoever's leading a piece near.
func (b *Town) canSingWith(id, lead string) bool {
	p, over := b.performing(lead, b.now)
	return id != lead && p != nil && !over && p.Lead == "" && !p.has(id) && p.Until-b.now > joinLeast && b.playNear(p.At, b.Entities[id].Placement.Cell)
}

func (b *Town) planSing(id string, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	if args.Stream == singStop {
		if now, _ := b.singingNow(id, b.now); now == nil { // Over in the town, the page may still be singing it.
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-sing-quiet", "You aren't singing.")
		}
		actor.Singing = nil
		return spatialEffect{kind: sangKind, entityID: id, entity: actor, payload: EventPayload{Target: id, Verdict: singStop}, message: b.phrase("sing-stop", "You leave off singing.")}, nil
	}
	if actor.Playing != nil && actor.BusyWith == ActionPlayPiece && b.now < actor.Playing.Until {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-sing-playing", "You've got your hands full playing.")
	}
	done := func(line, fallback string, s Singing, words map[string]string) (spatialEffect, *actionFailure) {
		how, plain := "sing-well", "It comes out just as you meant it."
		switch {
		case s.Slips >= badSlip:
			how, plain = "sing-badly", "It's roughly the right tune."
		case s.Slips >= noticeableSlip:
			how, plain = "sing-fair", "You lose it on the high notes, and find it again."
		}
		actor.Singing = &s
		return spatialEffect{kind: sangKind, entityID: id, entity: actor, payload: EventPayload{Target: cmp.Or(s.Along, id), Body: s.ID},
			message: b.fillPhrase(line, fallback, words) + " " + b.phrase(how, plain)}, nil
	}
	if args.Target != "" {
		words := map[string]string{"name": b.theName(args.Target)}
		if !b.canSingWith(id, args.Target) {
			return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-sing-with", "{name} isn't playing anything to sing to.", words)}
		}
		p, _ := b.performing(args.Target, b.now)
		words["title"] = p.Title
		return done("sing-along", "You sing along with {name}: {title}.", Singing{Song: p.Song, From: b.now, Until: p.Until, Slips: b.singSlips(id, p.Song), Along: args.Target}, words)
	}
	tunes := b.tunesOf(id)
	if len(tunes) == 0 {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-sing-none", "You can't think of a single tune.")
	}
	i := int(seededSample(b.Seed, "sing/any/"+id, uint64(b.now)) % uint64(len(tunes)))
	if args.Body != "" {
		if i = songNamed(tunes, args.Body); i < 0 {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-sing-unknown", "You don't know how that one goes.")
		}
	}
	song := tunes[i]
	return done("sing-begin", "You sing {title}, by {composer}.", Singing{Song: song, From: b.now, Until: b.now + song.Minutes, Slips: b.singSlips(id, song)},
		map[string]string{"title": song.Title, "composer": song.Composer})
}

// voiceSeed is what the page makes somebody's voice from: the last two digits are
// theirs for good, high or low, humming or la la la.
func (b *Town) voiceSeed(id string, from int64) int64 {
	return from*100 + int64(seededSample(b.Seed, "sing/voice/"+id, 0)%100)
}

// singersWith is who's singing along with somebody who's playing, as the page asks for
// the sound of it.
func (b *Town) singersWith(lead string, p *Performance, tick int64) (hands []string, names []string) {
	for _, id := range b.idsOfKind(Actor) {
		if s, over := b.singingNow(id, tick); s != nil && !over && s.Along == lead && s.ID == p.ID {
			hands = append(hands, fmt.Sprintf("-1.%s.%d.%d", voice, s.Slips, b.voiceSeed(id, s.From)))
			names = append(names, id)
		}
	}
	return hands, names
}

// singersNear is the singing somebody can hear where they are, the nearest first. Those
// singing along are heard with whoever's playing.
func (b *Town) singersNear(id string, at CellPosition, mine *Home, tick int64) (heard []HeardSong) {
	for _, other := range b.idsOfKind(Actor) {
		if b.Entities[other].Singing == nil {
			continue
		}
		s, over := b.singingNow(other, tick)
		if s == nil || s.Along != "" {
			continue
		}
		from, near := b.Entities[other].Placement.Cell, 0
		switch home := b.homeAt(from); {
		case other == id, home != nil && from.FloorID == at.FloorID:
			near = MusicHere
		case home != nil && home == mine:
			near = MusicNextRoom
		case home != nil:
		case b.soundReaches(from, at, carriedClear):
			near = MusicHere
		case b.soundReaches(from, at, singCarries):
			near = MusicFaint
		}
		if near == 0 {
			continue
		}
		h := HeardSong{Song: s.Song, Player: voice, Ref: "singing/" + other, In: tick - s.From, From: b.voiceSeed(other, s.From), Near: near, Over: over, Slips: s.Slips, Yours: other == id}
		if other != id && near == MusicHere {
			h.By = b.theName(other)
		}
		heard = append(heard, h)
	}
	return heard
}

// Sung is whether music is somebody's voice.
func (h HeardSong) Sung() bool { return h.Player == voice }

// singRounds is each minute's (changes.go): townsfolk breaking into song by their
// nature, or singing along, and what people near make of anybody singing.
func (b *Town) singRounds(tick int64) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	var leads, singers []string
	people := b.idsOfKind(Actor)
	for _, id := range people {
		e := b.Entities[id]
		if p := e.Playing; p != nil && p.Lead == "" && tick > p.From && tick < p.Until {
			leads = append(leads, id)
		}
		if s := e.Singing; s != nil && tick > s.Until+s.Minutes+carriedPut { // Sung, and heard to its end.
			e.Singing = nil
			b.Entities[id] = e
		} else if s != nil {
			singers = append(singers, id)
		}
	}
	for _, id := range people {
		if e := b.Entities[id]; !b.isTownsfolk(id) || !e.aware() || e.HeldUntil > 0 || e.Singing != nil && tick < e.Singing.Until || e.Playing != nil && tick < e.Playing.Until {
			continue
		}
		if !b.singsToOne(id, leads, tick) {
			b.singsAlone(id, tick)
		}
	}
	for _, id := range singers {
		s, over := b.singingNow(id, tick)
		if s == nil || over || s.Along != "" || tick <= s.From {
			continue
		}
		at := b.Entities[id].Placement.Cell
		for _, other := range people {
			e := b.Entities[other]
			if other == id || other == b.playerID() || !e.aware() || e.Placement.Cell.FloorID != at.FloorID || slices.Contains(b.Entities[id].Singing.Heard, other) || !b.soundReaches(at, e.Placement.Cell, carriedClear) {
				continue
			}
			b.hearsSinger(other, id, tick)
		}
	}
}

// singsAlone is somebody singing to themselves: out of doors, at their work, or where
// people sit of an evening, and never where there's music already.
func (b *Town) singsAlone(id string, tick int64) {
	e := b.Entities[id]
	often := b.numberOf(id, singsBy)
	if often == 0 || b.lateForMusic(tick) || len(b.Airs) == 0 {
		return
	}
	often += max(0, modifier(e.Outgoing))
	if b.hasHobby(id, "music") {
		often += 2
	}
	at := e.Placement.Cell
	if !b.outdoors(at) && !b.onShift(id) && !b.buskable(at) || !b.chance("sing/alone/"+id, uint64(tick), 1000, int64(often)) || len(b.musicNear(id, tick)) > 0 {
		return
	}
	tunes := b.tunesOf(id)
	song := tunes[seededSample(b.Seed, "sing/which/"+id, uint64(tick))%uint64(len(tunes))]
	e.Singing = &Singing{Song: song, From: tick, Until: tick + song.Minutes, Slips: b.singSlips(id, song)}
	b.Entities[id] = e
}

// singsToOne is somebody singing along with whoever's playing by them: a bandmate with
// no part in it always, anybody else now and then, once a piece.
func (b *Town) singsToOne(id string, leads []string, tick int64) bool {
	for _, lead := range leads {
		p := b.Entities[lead].Playing
		if !b.canSingWith(id, lead) || b.Entities[id].Singing != nil && b.Entities[id].Singing.ID == p.ID {
			continue
		}
		mate := b.bandOf(lead) >= 0 && b.bandOf(lead) == b.bandOf(id)
		if !mate && (b.onShift(id) || !b.chance("sing/along/"+id+"/"+lead, uint64(p.From), 100, int64(b.numberOf(id, singsAlong)+2*modifier(b.Entities[id].Outgoing)+b.Entities[id].Affection[lead]))) {
			continue
		}
		e := b.Entities[id]
		e.Singing = &Singing{Song: p.Song, From: tick, Until: p.Until, Slips: b.singSlips(id, p.Song), Along: lead}
		b.Entities[id] = e
		b.sangTogether(id, lead)
		b.note(id, sangKind, EventPayload{Target: lead, Body: p.ID})
		return true
	}
	return false
}

// sangTogether counts singing along as playing together, for a band to come of it.
func (b *Town) sangTogether(id, lead string) {
	p := b.Entities[lead].Playing
	if p == nil {
		return
	}
	pair := Performance{Song: p.Song, At: p.At, With: []PlayedPart{{Who: id, On: voice}}}
	b.playedTogether(lead, &pair) // bands.go
	b.warmTo(id, lead)
	b.warmTo(lead, id)
}

// sang is the player's own (notebook.go).
func (b *Town) sang(event Event) {
	if event.Kind != sangKind || event.Payload.Verdict == singStop {
		return
	}
	e := b.Entities[event.ActorID]
	if h := slices.IndexFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == "music" }); h >= 0 {
		e.Hobbies = slices.Clone(e.Hobbies)
		b.practice(&e.Hobbies[h].Skill, &e.Hobbies[h].Sessions, &e.Hobbies[h].LastPractice, maxStat, b.now)
		b.Entities[event.ActorID] = e
	}
	if event.ActorID == b.playerID() && event.Payload.Target != event.ActorID {
		b.sangTogether(event.ActorID, event.Payload.Target)
	}
}

// hearsSinger is what one listener makes of a song, once.
func (b *Town) hearsSinger(id, singer string, tick int64) {
	e, by := b.Entities[id], b.Entities[singer]
	s := *by.Singing // A copy: a staged town shares it.
	s.Heard = append(slices.Clone(s.Heard), id)
	by.Singing = &s
	b.Entities[singer] = by
	late, fond := b.lateForMusic(tick), e.Affection[singer]
	minds := b.numberOf(id, singMinded) + s.Slips/3 - 2*fond
	if late {
		minds += b.numberOf(id, singNight)
	}
	if b.prickly(id) {
		minds *= 2
	}
	key, index := "sing/heard/"+id+"/"+singer, uint64(s.From)
	switch {
	case minds > 0 && b.chance(key+"/minds", index, 100, int64(min(minds, singTops))):
		b.irritate(&e, id, 1)
		b.embarrass(&by, singer, 1)
		b.Entities[id], b.Entities[singer] = e, by
		verdict := "mind"
		if late {
			verdict = "mind-late"
		}
		b.note(id, sangHeard, EventPayload{Target: singer, Verdict: verdict})
	case s.Slips < badSlip && b.chance(key+"/likes", index, 100, int64(b.numberOf(id, singLiked)+2*fond+modifier(e.Outgoing)-s.Slips/4)):
		b.gladden(id, &e)
		b.Entities[id] = e
		b.warmTo(id, singer)
		verdict := "like"
		if tip := b.coinsBetween("sing/tip/"+id, uint64(tick), 1, 2); singer == b.playerID() && b.buskable(by.Placement.Cell) && !b.onShift(singer) && !b.isChild(id) && s.Slips < noticeableSlip &&
			b.chance(key+"/tips", index, 100, int64(b.numberOf(id, tipsAnyway))) && b.Entities[id].Money-tip >= b.moneyKeptBack(id) {
			e = b.Entities[id]
			e.Money -= tip
			b.Entities[id] = e
			b.pay(singer, &tip, tip) // Taxed, like any income.
			verdict = "tip"
		}
		b.note(id, sangHeard, EventPayload{Target: singer, Verdict: verdict})
	}
}

// singLine is that said to the player, and somebody singing along with them.
func (b *Town) singLine(viewer string, event Event) string {
	if event.ActorID == viewer || event.Payload.Target != viewer {
		return ""
	}
	who := b.theName(event.ActorID)
	words := map[string]string{"name": who, "Name": capitalize(who)}
	switch {
	case event.Kind == sangKind:
		return b.fillPhrase("sing-with-you", "{Name} starts singing along.", words)
	case event.Kind != sangHeard:
		return ""
	}
	switch event.Payload.Verdict {
	case "like":
		return b.fillPhrase("sing-like", "“That's lovely,” says {name}.", words)
	case "tip":
		return b.fillPhrase("sing-tip", "“Lovely,” says {name}, and gives you something for it.", words)
	case "mind-late":
		return b.fillPhrase("sing-mind-late", "“Not at this hour!” says {name}.", words)
	}
	return b.fillPhrase("sing-mind", "“Must you?” says {name}.", words)
}

// TunesToSing are the pieces somebody could sing, who they could sing along with, and
// what they're singing now.
func (b *Town) TunesToSing(scene Scene) (tunes []Song, with []string, now string) {
	id := scene.ObserverID
	if s, _ := b.singingNow(id, scene.tick); s != nil {
		now = s.Title
	}
	saved := b.now
	b.now = scene.tick
	defer func() { b.now = saved }()
	for _, t := range scene.Targets {
		if b.Entities[t.Ref].Kind == Actor && b.canSingWith(id, t.Ref) {
			with = append(with, t.Name)
		}
	}
	return b.tunesOf(id), with, now
}

func (b *Town) validSinging(id string, e SpatialEntity) error {
	if s := e.Singing; s != nil && (e.Kind != Actor || s.ID == "" || s.From < 0 || s.Until < s.From || s.Slips < 0 || s.Slips > 100 || s.Along != "" && b.Entities[s.Along].Kind != Actor) {
		return fmt.Errorf("invalid singing by %q", id)
	}
	return nil
}

// SingWords reads the ways of singing, and of leaving off. Target is a name as it was
// said.
func SingWords(said string) (args ActionArgs, ok bool) {
	said = strings.TrimSpace(said)
	switch said {
	case "sing", "hum", "sing something", "hum something", "hum a tune":
		return ActionArgs{}, true
	case "stop singing", "stop humming", "leave off singing":
		return ActionArgs{Stream: singStop}, true
	case "sing a song": // By the inn's fire (fireside.go).
		return ActionArgs{}, false
	}
	for _, along := range []string{"sing along with ", "sing along to ", "sing with "} {
		if who, is := strings.CutPrefix(said, along); is && who != "" {
			return ActionArgs{Target: who}, true
		}
	}
	for _, sing := range []string{"sing ", "hum "} {
		if piece, is := strings.CutPrefix(said, sing); is && piece != "" {
			return ActionArgs{Body: piece}, true
		}
	}
	return ActionArgs{}, false
}
