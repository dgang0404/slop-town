// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Giving and lending music (docs/plans/sound.md; the owner's answers, 28 December
// 2026). A piece can be given for good, or lent: whoever lends it is without it while
// it's out. Most people bring it back in a few days, some forget and have to be asked,
// and anybody minds a piece that doesn't come home. The same for the player and
// townsfolk. Scores are anybody's; records are the player's own, by their machine.

const (
	ActionMusic ActionKind = "music" // Stream is what's done, one of the words below; Target who with; Body the piece; Place is "record" for a record.

	musicGive     = "give"
	musicLend     = "lend"
	musicBorrow   = "borrow"
	musicBack     = "back"    // To whoever it belongs to.
	musicRemind   = "remind"  // Asking for it back.
	musicYes      = "yes"     // To somebody asking to borrow.
	musicNo       = "no"      // To them.
	musicAsked    = "asked"   // A townsperson asks the player.
	musicWanted   = "wanted"  // A lender asks after a piece that's late.
	musicOnMat    = "mat"     // Left at the door, nobody being in.
	musicPickUp   = "pick_up" // And found there.
	musicRecord   = "record"
	musicPassed   = "music_passed" // The event: its Verdict is the word above, with "/no" for a no.
	musicSettled  = 12 * 60        // When each day's remembering is done.
	musicBackFrom = 17 * 60        // When somebody would bring a piece back,
	musicBackTo   = 20*60 + 30     // until.
	musicGrace    = 2              // Days late before it's minded.
	musicAskFor   = 30             // Minutes a question waits.
)

var (
	musicLentFor   = seededNumber{"days a piece is lent for", 3, 7}
	musicForgets   = seededNumber{"remembers to bring music back", 6, 11} // To beat, once, on the day.
	musicMinds     = seededNumber{"lends music", 8, 13}                   // To beat, to lend one.
	musicWaits     = seededNumber{"days before asking for music", 3, 6}   // After a no.
	musicBorrows   = seededNumber{"wants to borrow a piece", 2, 6}        // Out of a hundred, each day.
	musicReminders = seededNumber{"asks for a piece that's late", 20, 40} // Out of a hundred, each day, between townsfolk.
)

var musicPassedIDs = []string{"music-of-score", "music-of-record", "music-given", "music-given-suits", "music-lent", "music-borrowed", "music-borrow-no", "music-back", "music-back-late",
	"music-reminded", "music-yes", "music-no", "music-news-given", "music-news-lent", "music-news-asked", "music-news-wanted", "music-news-back", "music-news-mat",
	"fail-music-args", "fail-music-have", "fail-music-have-it", "fail-music-nothing-owed", "fail-music-theirs", "fail-music-stranger", "fail-music-far", "fail-music-asleep", "fail-music-they-have", "fail-music-nothing", "fail-music-borrowed",
	"fail-music-promised", "fail-music-today", "fail-music-answer", "fail-music-owe", "fail-music-not-out", "fail-music-child"}

// MusicLoan is a piece that's out.
type MusicLoan struct {
	From, To string // Whose it is, and who has it.
	Song     Song
	Record   bool  `json:",omitempty"`
	Plays    int   `json:",omitempty"` // How often its owner had played it.
	Due      int64 // The day it's meant to be back.
	Late     bool  `json:",omitempty"` // Forgotten, or minded.
	Bringing bool  `json:",omitempty"` // On its way back, this evening or the next.
	OnMat    bool  `json:",omitempty"` // Left at its owner's door.
	Asked    int64 `json:",omitempty"` // The day its owner last asked for it.
}

// MusicAsk is a townsperson asking the player for the loan of a piece.
type MusicAsk struct {
	Who, Piece string
	Until      int64
}

// MusicTown is what music has changed hands.
type MusicTown struct {
	Lent     []MusicLoan      `json:",omitempty"`
	Ask      MusicAsk         `json:",omitzero"`
	Answered map[string]int64 `json:",omitempty"` // Until when somebody isn't asked again, by who/whom.
	Carried  []CarriedPlayer  `json:",omitempty"` // What the shop sells to play music on, on the way (carried_music.go),
	Players  []string         `json:",omitempty"` // and every one there is.
	Seller   string           `json:",omitempty"` // The kind of shop that sells music,
	Trade    string           `json:",omitempty"` // every piece it could get (music_orders.go),
	New      []NewMusic       `json:",omitempty"` // what's come in lately,
	Orders   []MusicOrder     `json:",omitempty"` // and what's been ordered.
	Tried    map[string]int64 `json:",omitempty"` // The day a townsperson last asked anybody.
}

// changeLoan changes one on a copy: a staged town shares the list.
func (b *Town) changeLoan(i int, change func(*MusicLoan)) {
	b.Music.Lent = slices.Clone(b.Music.Lent)
	change(&b.Music.Lent[i])
}

// pieceIn is a piece of somebody's own to hand on, borrowed or not.
func (b *Town) pieceIn(id, piece string, record bool) (Song, bool) {
	if record {
		if id != b.playerID() || b.Home == nil {
			return Song{}, false
		}
		if machine := b.Entities[songPlayerID(b.Home.FloorID)]; machine.Songs != nil {
			if s := machine.Songs.song(piece); s != nil {
				return *s, true
			}
		}
		return Song{}, false
	}
	var songs []Song
	for _, s := range b.Entities[id].Sheets {
		songs = append(songs, s.Song)
	}
	if i := songNamed(songs, piece); i >= 0 {
		return songs[i], true
	}
	return Song{}, false
}

// lentTo is where a piece somebody has on loan stands in the list, or -1.
func (b *Town) lentTo(id, song string, record bool) int {
	return slices.IndexFunc(b.Music.Lent, func(l MusicLoan) bool {
		return l.To == id && l.Song.ID == song && l.Record == record && !l.OnMat
	})
}

// loanBetween is a piece of one person's that another has, by its name or any, or -1.
func (b *Town) loanBetween(from, to, piece string) int {
	for i, l := range b.Music.Lent {
		if l.From == from && l.To == to && !l.OnMat && (piece == "" || songNamed([]Song{l.Song}, piece) == 0) {
			return i
		}
	}
	return -1
}

// takeMusic takes a piece from somebody, and says how often they'd played it.
func (b *Town) takeMusic(id string, song Song, record bool) (plays int) {
	if record {
		ref := songPlayerID(b.Home.FloorID)
		machine := b.Entities[ref]
		music := *machine.Songs // A copy: a staged town shares it.
		music.Songs = slices.DeleteFunc(slices.Clone(music.Songs), func(s Song) bool { return s.ID == song.ID })
		if music.On == song.ID {
			music.On, music.From, music.Until = "", 0, 0
		}
		machine.Songs = &music
		b.Entities[ref] = machine
		return 0
	}
	e := b.Entities[id]
	e.Sheets = slices.DeleteFunc(slices.Clone(e.Sheets), func(s Sheet) bool {
		if s.ID == song.ID {
			plays = s.Plays
		}
		return s.ID == song.ID
	})
	b.Entities[id] = e
	return plays
}

// haveMusic puts a piece with somebody's own, unless they have it.
func (b *Town) haveMusic(id string, song Song, record bool, plays int) {
	if _, has := b.pieceIn(id, song.ID, record); has {
		return
	}
	if record {
		if id != b.playerID() || b.Home == nil {
			return // Townsfolk keep theirs to themselves.
		}
		ref := songPlayerID(b.Home.FloorID)
		machine := b.Entities[ref]
		if machine.Songs == nil {
			return
		}
		music := *machine.Songs
		music.Songs = append(slices.Clone(music.Songs), song)
		machine.Songs = &music
		b.Entities[ref] = machine
		return
	}
	e := b.Entities[id]
	e.Sheets = append(slices.Clone(e.Sheets), Sheet{Song: song, Plays: plays})
	b.Entities[id] = e
}

// musicPromised reports whether somebody means to play a piece with others soon.
func (b *Town) musicPromised(id, song string) bool {
	e := b.Entities[id]
	return e.PlayDate != nil && e.PlayDate.Song == song || e.Playing != nil && e.Playing.ID == song && b.now < e.Playing.Until
}

// suitsThem reports whether somebody has something at home to play a piece on.
func (b *Town) suitsThem(id string, song Song) bool {
	return slices.ContainsFunc(b.instrumentsOf(id), song.playable)
}

// lendsMusic is whether somebody would lend a piece: a check, on how they feel about
// whoever asks. Nobody lends what they need, or to somebody who still has theirs.
func (b *Town) lendsMusic(id, who string, song Song) bool {
	if b.loanBetween(id, who, "") >= 0 || b.lentTo(id, song.ID, false) >= 0 || b.musicPromised(id, song.ID) || b.distrusts(id, who) {
		return false
	}
	e := b.Entities[id]
	return b.check("music/lends/"+id+"/"+who, uint64(townDay(b.now)), b.numberOf(id, musicMinds), modifier(e.Warm), e.Affection[who], e.Trust[who])
}

// canPassMusic reports whether two people are near enough, and know each other well
// enough, for music to change hands.
func (b *Town) canPassMusic(id, who string) bool {
	e := b.Entities[who]
	return e.Kind == Actor && who != id && !b.isChild(who) && !b.isChild(id) && e.aware() && b.knowsForTalk(id, who) && b.playNear(b.Entities[id].Placement.Cell, e.Placement.Cell)
}

// planMusic is giving somebody a piece, lending one, borrowing one, or giving or
// asking for one back.
func (b *Town) planMusic(view Observation, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	id, who, do, record := view.ObserverID, args.Target, args.Stream, args.Place == musicRecord
	if do == musicOrder {
		return b.planOrder(id, actor, args.Body, record) // music_orders.go
	}
	if do == musicYes || do == musicNo {
		who = b.Music.Ask.Who
	}
	words := map[string]string{"name": b.theName(who), "Name": capitalize(b.theName(who))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	done := func(verdict string, song Song, isRecord bool, line, fallback string) (spatialEffect, *actionFailure) {
		payload := EventPayload{Target: who, Body: song.ID, Verdict: verdict}
		if isRecord {
			payload.Stream = musicRecord
		}
		words["music"] = b.musicWords(song, isRecord)
		return spatialEffect{kind: musicPassed, entityID: id, entity: actor, payload: payload, message: b.fillPhrase(line, fallback, words)}, nil
	}
	if (do == musicYes || do == musicNo) && (id != b.playerID() || who == "" || b.now >= b.Music.Ask.Until) {
		return no("fail-music-nothing", "Nobody's asking for your music.")
	}
	them := b.Entities[who]
	switch {
	case them.Kind != Actor || who == id:
		return no("fail-music-args", "Say who, and which piece.")
	case b.isChild(who) || b.isChild(id):
		return no("fail-music-child", "Let {name}'s family see to that.")
	case !b.knowsForTalk(id, who):
		return no("fail-music-stranger", "You don't know {name} yet.")
	case !b.playNear(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, who)
	case !them.aware():
		return no("fail-music-asleep", "{Name} is asleep.")
	}
	switch do {
	case musicGive, musicLend, musicYes:
		piece := args.Body
		if do == musicYes {
			piece = b.Music.Ask.Piece
		}
		song, ok := b.pieceIn(id, piece, record)
		if !ok && !record && do != musicYes {
			song, ok = b.pieceIn(id, piece, true) // "lend them Winter", and it's a record.
			record = ok
		}
		if !ok {
			return no("fail-music-have", "You haven't any music called that.")
		}
		_, has := b.pieceIn(who, song.ID, record)
		switch {
		case b.lentTo(id, song.ID, record) >= 0:
			return no("fail-music-borrowed", "That one's not yours. You've borrowed it.")
		case b.musicPromised(id, song.ID):
			return no("fail-music-promised", "You'll want that one yourself, to play.")
		case has:
			return no("fail-music-they-have", "{Name} has that one already.")
		case do == musicGive && b.Entities[id].Bonds[who].GiftDay == townDay(b.now):
			return no("fail-music-today", "You've given {name} something today.")
		case do == musicGive && (record || !b.suitsThem(who, song)):
			return done(musicGive, song, record, "music-given", "You give {name} {music}, to keep.")
		case do == musicGive:
			return done(musicGive, song, record, "music-given-suits", "You give {name} {music}, to keep. They're humming it already.")
		case do == musicYes:
			return done(musicLend, song, record, "music-yes", "“Of course,” you say, and lend {name} {music}.")
		}
		return done(musicLend, song, record, "music-lent", "You lend {name} {music}. “I'll bring it back.”")
	case musicNo:
		song, _ := b.pieceIn(id, b.Music.Ask.Piece, false)
		return done(musicNo, song, false, "music-no", "“Not just now,” you tell {name}.")
	case musicBorrow:
		song, ok := b.pieceIn(who, args.Body, false)
		_, has := b.pieceIn(id, song.ID, false)
		switch {
		case !ok || record || b.lentTo(who, song.ID, false) >= 0:
			return no("fail-music-theirs", "{Name} hasn't any music called that to lend.")
		case has:
			return no("fail-music-have-it", "You have that one already.")
		case b.loanBetween(who, id, "") >= 0:
			return no("fail-music-owe", "You still have something of {name}'s. Take that back first.")
		case b.Music.Answered[who+"/"+id] > b.now:
			return no("fail-music-answer", "You've had your answer from {name}. Give it a few days.")
		case !b.lendsMusic(who, id, song):
			return done(musicBorrow+"/no", song, false, "music-borrow-no", "“I'd rather not, sorry,” says {name}.")
		}
		return done(musicBorrow, song, false, "music-borrowed", "{Name} lends you {music}. “Bring it back when you've done with it.”")
	case musicBack:
		i := b.loanBetween(who, id, args.Body)
		if i < 0 {
			return no("fail-music-nothing-owed", "You haven't anything of {name}'s.")
		}
		l := b.Music.Lent[i]
		if l.Late {
			return done(musicBack, l.Song, l.Record, "music-back-late", "You give {name} back {music}, and say you're sorry it took so long.")
		}
		return done(musicBack, l.Song, l.Record, "music-back", "You give {name} back {music}. “Thank you.”")
	case musicRemind:
		i := b.loanBetween(id, who, args.Body)
		if i < 0 {
			return no("fail-music-not-out", "{Name} hasn't anything of yours.")
		}
		l := b.Music.Lent[i]
		return done(musicRemind, l.Song, l.Record, "music-reminded", "You ask {name} about {music}. “Oh! I'll bring it round tomorrow.”")
	}
	return no("fail-music-args", "Say who, and which piece.")
}

// musicWords are what a piece is called, in the hand.
func (b *Town) musicWords(song Song, record bool) string {
	words := map[string]string{"title": song.Title, "holds": "record"}
	if !record {
		return b.fillPhrase("music-of-score", "the music for {title}", words)
	}
	if b.Home != nil {
		if machine := b.Entities[songPlayerID(b.Home.FloorID)]; machine.Songs != nil {
			words["holds"] = machine.Songs.Holds
		}
	}
	return b.fillPhrase("music-of-record", "the {holds} of {title}", words)
}

// musicMoved is what came of it (notebook.go).
func (b *Town) musicMoved(event Event) {
	if event.Kind != musicPassed {
		return
	}
	id, who, record := event.ActorID, event.Payload.Target, event.Payload.Stream == musicRecord
	day := townDay(event.Tick)
	lend := func(from, to string) {
		song, ok := b.pieceIn(from, event.Payload.Body, record)
		if !ok {
			return
		}
		plays := b.takeMusic(from, song, record)
		b.haveMusic(to, song, record, 0)
		b.Music.Lent = append(slices.Clone(b.Music.Lent), MusicLoan{From: from, To: to, Song: song, Record: record, Plays: plays, Due: day + int64(b.numberOf(to, musicLentFor))})
		b.kindnessDone(to, from, kindGift, event.Tick) // To thank them for (kindness.go).
	}
	switch event.Payload.Verdict {
	case musicGive:
		song, ok := b.pieceIn(id, event.Payload.Body, record)
		if !ok {
			return
		}
		b.takeMusic(id, song, record)
		b.haveMusic(who, song, record, 0)
		b.changeBond(id, who, func(r *Bond) { r.GiftDay = day })
		b.birthdayPresent(id, who, event.Tick) // presents.go
		b.kindnessDone(who, id, kindGift, event.Tick)
		b.warmTo(who, id)
		if !record && b.suitsThem(who, song) {
			b.warmTo(who, id) // Just the thing.
		}
		them := b.Entities[who]
		feel(&them.Pleased, &them.PleasedFade, &them.Embarrassed, &them.EmbarrassedFade, b.pleasedStepFor(who), FeltPleased, FeltMorePleased, FeltEased)
		b.Entities[who] = them
	case musicLend:
		lend(id, who)
		if b.Music.Ask.Who == who {
			b.Music.Ask = MusicAsk{}
		}
	case musicBorrow:
		lend(who, id)
	case musicNo:
		b.Music.Ask = MusicAsk{}
		b.musicAnswered(id, who, event.Tick)
	case musicBorrow + "/no":
		b.musicAnswered(who, id, event.Tick)
	case musicBack:
		if i := b.loanBetween(who, id, event.Payload.Body); i >= 0 {
			b.musicHome(i, event.Tick)
		}
	case musicRemind:
		if i := b.loanBetween(id, who, event.Payload.Body); i >= 0 {
			b.changeLoan(i, func(l *MusicLoan) { l.Bringing, l.Asked = true, day })
		}
	}
}

func (b *Town) musicAnswered(who, asker string, tick int64) {
	b.Music.Answered = maps.Clone(b.Music.Answered)
	if b.Music.Answered == nil {
		b.Music.Answered = map[string]int64{}
	}
	b.Music.Answered[who+"/"+asker] = tick + minutesPerDay*int64(b.numberOf(who, musicWaits))
}

// musicHome is a piece back with whoever it belongs to. Back in good time, they trust
// whoever had it a little more.
func (b *Town) musicHome(i int, tick int64) {
	l := b.Music.Lent[i]
	b.Music.Lent = slices.Delete(slices.Clone(b.Music.Lent), i, i+1)
	if !l.Record || l.To == b.playerID() {
		b.takeMusic(l.To, l.Song, l.Record)
	}
	b.haveMusic(l.From, l.Song, l.Record, l.Plays)
	if !l.Late && townDay(tick) <= l.Due+musicGrace {
		b.trustMore(l.From, l.To)
	}
}

// musicRounds is each minute's (changes.go): once a day who remembers what they've
// borrowed, and who minds that it's late, and any piece on the mat found by its owner.
func (b *Town) musicRounds(tick int64) {
	if b.Music.Ask.Who != "" && tick >= b.Music.Ask.Until {
		b.Music.Ask = MusicAsk{}
	}
	day, settling := townDay(tick), b.ClockMinute(tick) == musicSettled
	for i := 0; i < len(b.Music.Lent); i++ {
		l := b.Music.Lent[i]
		if b.Entities[l.From].Dead || b.Entities[l.To].Dead {
			b.Music.Lent = slices.Delete(slices.Clone(b.Music.Lent), i, i+1) // It stays where it is.
			i--
			continue
		}
		if l.OnMat {
			if home := b.homeOf(l.From); home == nil || b.homeAt(b.Entities[l.From].Placement.Cell) == home && b.Entities[l.From].aware() {
				b.note(l.From, musicPassed, b.musicPayload(l, l.To, musicPickUp))
				b.musicHome(i, tick)
				i--
			}
			continue
		}
		if !settling || day < l.Due {
			continue
		}
		mine := l.To == b.playerID()
		switch {
		case !mine && day == l.Due:
			if b.check("music/remembers/"+l.To+"/"+l.Song.ID, uint64(day), b.numberOf(l.To, musicForgets), modifier(b.Entities[l.To].Careful)) {
				b.changeLoan(i, func(l *MusicLoan) { l.Bringing = true })
			} else {
				b.changeLoan(i, func(l *MusicLoan) { l.Late = true })
			}
		case mine && !l.Late && day > l.Due+musicGrace:
			b.changeLoan(i, func(l *MusicLoan) { l.Late = true })
			b.trustLess(l.From, l.To, 1)
			e := b.Entities[l.From]
			b.irritate(&e, l.From, 1)
			b.Entities[l.From] = e
		case !mine && l.Late && !l.Bringing && l.From != b.playerID() && b.chance("music/reminds/"+l.From+"/"+l.Song.ID, uint64(day), 100, int64(b.numberOf(l.From, musicReminders))):
			b.changeLoan(i, func(l *MusicLoan) { l.Bringing = true })
			b.trustLess(l.From, l.To, 1) // They had to be asked.
		}
	}
}

func (b *Town) musicPayload(l MusicLoan, other, verdict string) EventPayload {
	p := EventPayload{Target: other, Body: l.Song.ID, Verdict: verdict}
	if l.Record {
		p.Stream = musicRecord
	}
	return p
}

// musicTurn is a townsperson bringing back what they've borrowed, asking the player
// for what they've lent, or asking somebody for the loan of a piece.
func (b *Town) musicTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || b.residentBusy(id, tick) {
		return spatialEffect{}, false
	}
	day := townDay(tick)
	for i, l := range b.Music.Lent {
		if l.OnMat || l.From != id && l.To != id {
			continue
		}
		if l.From == id {
			if l.To == b.playerID() && l.Late && l.Asked != day && b.canPassMusic(id, l.To) {
				b.changeLoan(i, func(l *MusicLoan) { l.Asked = day })
				return spatialEffect{kind: musicPassed, entityID: id, entity: e, payload: b.musicPayload(l, l.To, musicWanted)}, true
			}
			continue
		}
		owner := b.Entities[l.From]
		if !l.Bringing || l.Asked == day || b.musicPromised(id, l.Song.ID) {
			continue
		}
		if owner.aware() && b.playNear(e.Placement.Cell, owner.Placement.Cell) {
			return spatialEffect{kind: musicPassed, entityID: id, entity: e, payload: b.musicPayload(l, l.From, musicBack)}, true
		}
		home, minute := b.homeOf(l.From), b.ClockMinute(tick)
		if home == nil || minute < musicBackFrom || minute >= musicBackTo || b.workSoon(id, tick) || e.WalkWith != nil || e.PlayDate != nil {
			continue
		}
		if atDoor := e.Placement.Cell == home.Outside; atDoor && owner.aware() && b.homeAt(owner.Placement.Cell) == home { // Handed over on the step.
			return spatialEffect{kind: musicPassed, entityID: id, entity: e, payload: b.musicPayload(l, l.From, musicBack)}, true
		} else if atDoor || b.homeAt(e.Placement.Cell) == home { // Nobody in, or nobody up.
			b.changeLoan(i, func(l *MusicLoan) { l.OnMat = true })
			return spatialEffect{kind: musicPassed, entityID: id, entity: e, payload: b.musicPayload(l, l.From, musicOnMat)}, true
		}
		effect := b.stepAcross(id, e, home.Outside, func(p Proposal) spatialEffect {
			p.Scope = scope
			effect, failure := b.resolveSpatial(id, p)
			if failure != nil {
				return spatialEffect{}
			}
			return effect
		})
		return effect, effect.kind != ""
	}
	return b.asksForMusic(id, e, tick)
}

// asksForMusic is a townsperson who plays asking somebody near for the loan of a
// piece they could play, once a day at most.
func (b *Town) asksForMusic(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	day := townDay(tick)
	if len(e.Sheets) == 0 || b.isChild(id) || b.Music.Tried[id] == day || !b.chance("music/borrows/"+id, uint64(day), 100, int64(b.numberOf(id, musicBorrows))) {
		return spatialEffect{}, false
	}
	for _, who := range b.sortedActors() {
		if !b.canPassMusic(id, who) || !b.knowsTheyPlay(id, who) || b.loanBetween(who, id, "") >= 0 || b.Music.Answered[who+"/"+id] > tick {
			continue
		}
		for _, s := range b.Entities[who].Sheets {
			if _, has := b.pieceIn(id, s.ID, false); has || !b.suitsThem(id, s.Song) || b.lentTo(who, s.ID, false) >= 0 || b.musicPromised(who, s.ID) {
				continue
			}
			b.Music.Tried = maps.Clone(b.Music.Tried)
			if b.Music.Tried == nil {
				b.Music.Tried = map[string]int64{}
			}
			b.Music.Tried[id] = day
			verdict := musicBorrow
			switch {
			case who == b.playerID():
				if b.Music.Ask.Who != "" {
					return spatialEffect{}, false
				}
				verdict = musicAsked
				b.Music.Ask = MusicAsk{Who: id, Piece: s.ID, Until: tick + musicAskFor}
			case !b.lendsMusic(who, id, s.Song):
				verdict = musicBorrow + "/no"
			}
			return spatialEffect{kind: musicPassed, entityID: id, entity: e, payload: EventPayload{Target: who, Body: s.ID, Verdict: verdict}}, true
		}
	}
	return spatialEffect{}, false
}

// AskedForMusic is whoever's asking the player for the loan of a piece, and its name.
func (b *Town) AskedForMusic() (who, title string, ok bool) {
	if b.Music.Ask.Who == "" {
		return "", "", false
	}
	song, ok := b.pieceIn(b.playerID(), b.Music.Ask.Piece, false)
	return b.theName(b.Music.Ask.Who), song.Title, ok
}

// MusicTitle is what a piece in an offer is called: the player's own, theirs, or one
// that's out.
func (b *Town) MusicTitle(args ActionArgs) string {
	for _, id := range []string{b.playerID(), args.Target} {
		if s, ok := b.pieceIn(id, args.Body, args.Place == musicRecord); ok {
			return s.Title
		}
	}
	for _, l := range b.Music.Lent {
		if l.Song.ID == args.Body {
			return l.Song.Title
		}
	}
	return args.Body
}

// musicOffers are what music somebody could hand on or ask for, with whoever's near.
func (b *Town) musicOffers(id string, near []string, offer func(ActionKind, ActionArgs)) {
	if b.Music.Ask.Who != "" && id == b.playerID() {
		offer(ActionMusic, ActionArgs{Stream: musicYes})
		offer(ActionMusic, ActionArgs{Stream: musicNo})
	}
	for _, who := range near {
		if !b.canPassMusic(id, who) {
			continue
		}
		for _, l := range b.Music.Lent {
			switch {
			case l.OnMat:
			case l.From == who && l.To == id:
				offer(ActionMusic, ActionArgs{Target: who, Body: l.Song.ID, Stream: musicBack})
			case l.From == id && l.To == who:
				offer(ActionMusic, ActionArgs{Target: who, Body: l.Song.ID, Stream: musicRemind})
			}
		}
		own := func(songs []Song, place string) {
			for _, s := range songs {
				offer(ActionMusic, ActionArgs{Target: who, Body: s.ID, Stream: musicGive, Place: place})
				offer(ActionMusic, ActionArgs{Target: who, Body: s.ID, Stream: musicLend, Place: place})
			}
		}
		var sheets []Song
		for _, s := range b.Entities[id].Sheets {
			sheets = append(sheets, s.Song)
		}
		own(sheets, "")
		if b.Home != nil && id == b.playerID() {
			if machine := b.Entities[songPlayerID(b.Home.FloorID)]; machine.Songs != nil {
				own(machine.Songs.Songs, musicRecord)
			}
		}
		if b.knowsTheyPlay(id, who) && b.loanBetween(who, id, "") < 0 && b.Music.Answered[who+"/"+id] <= b.now {
			for _, s := range b.Entities[who].Sheets {
				offer(ActionMusic, ActionArgs{Target: who, Body: s.ID, Stream: musicBorrow})
			}
		}
	}
}

// musicPassedLine is what the player's told: of their own music, and what's asked of
// them. The second result is whether it's theirs to answer.
func (b *Town) musicPassedLine(viewer string, event Event) (line string, asks bool) {
	if event.Kind != musicPassed || event.Payload.Target != viewer && event.Payload.Verdict != musicPickUp || event.Payload.Verdict == musicPickUp && event.ActorID != viewer {
		return "", false
	}
	other, record := event.ActorID, event.Payload.Stream == musicRecord
	if other == viewer {
		other = event.Payload.Target
	}
	song := Song{ID: event.Payload.Body, Title: event.Payload.Body}
	for _, id := range []string{viewer, other} {
		if s, ok := b.pieceIn(id, event.Payload.Body, record); ok {
			song = s
		}
	}
	words := map[string]string{"name": b.theName(other), "Name": capitalize(b.theName(other)), "music": b.musicWords(song, record)}
	switch event.Payload.Verdict {
	case musicGive:
		return b.fillPhrase("music-news-given", "{Name} gives you {music}, to keep.", words), false
	case musicLend:
		return b.fillPhrase("music-news-lent", "{Name} lends you {music}.", words), false
	case musicAsked:
		return b.fillPhrase("music-news-asked", "“Could I borrow {music}?” asks {name}.", words), true
	case musicWanted:
		return b.fillPhrase("music-news-wanted", "“Have you finished with {music}?” asks {name}. “I'd like it back.”", words), false
	case musicBack:
		return b.fillPhrase("music-news-back", "{Name} gives you back {music}. “Thank you for that.”", words), false
	case musicPickUp:
		return b.fillPhrase("music-news-mat", "On the mat is {music}, with a note from {name}: “Thank you!”", words), false
	}
	return "", false
}

func (b *Town) validMusicPassed() error {
	if err := b.validMusicOrders(); err != nil {
		return err // music_orders.go
	}
	for _, l := range b.Music.Lent {
		if b.Entities[l.From].Kind != Actor || b.Entities[l.To].Kind != Actor || l.From == l.To || l.Song.ID == "" || l.Due < 1 || l.Plays < 0 || l.Asked < 0 {
			return fmt.Errorf("invalid loan of music from %q", l.From)
		}
	}
	if a := b.Music.Ask; a != (MusicAsk{}) && (b.Entities[a.Who].Kind != Actor || a.Piece == "" || a.Until <= 0) {
		return fmt.Errorf("invalid ask for music by %q", a.Who)
	}
	return nil
}

// MusicPassedWords reads what's said about giving and lending music. Target is a name
// as it was said.
func MusicPassedWords(said string) (args ActionArgs, ok bool) {
	lower := strings.ToLower(said)
	switch lower {
	case "lend them the music":
		return ActionArgs{Stream: musicYes}, true
	case "keep the music":
		return ActionArgs{Stream: musicNo}, true
	}
	for prefix, place := range map[string]string{"order the music for ": "", "order the record of ": musicRecord} { // music_orders.go
		if title, is := strings.CutPrefix(lower, prefix); is && strings.TrimSpace(title) != "" {
			return ActionArgs{Stream: musicOrder, Body: strings.TrimSpace(said[len(prefix):]), Place: place}, true
		}
	}
	for _, f := range []struct{ do, prefix, mid, place string }{
		{musicGive, "give the music for ", " to ", ""},
		{musicGive, "give the record of ", " to ", musicRecord},
		{musicLend, "lend the music for ", " to ", ""},
		{musicLend, "lend the record of ", " to ", musicRecord},
		{musicBorrow, "borrow the music for ", " from ", ""},
		{musicBack, "return the music for ", " to ", ""},
		{musicRemind, "ask for the music for ", " back from ", ""},
		{musicRemind, "ask for the record of ", " back from ", musicRecord},
	} {
		if !strings.HasPrefix(lower, f.prefix) {
			continue
		}
		rest := said[len(f.prefix):]
		i := strings.LastIndex(strings.ToLower(rest), f.mid)
		if i <= 0 || strings.TrimSpace(rest[i+len(f.mid):]) == "" {
			return ActionArgs{}, false
		}
		return ActionArgs{Stream: f.do, Body: strings.TrimSpace(rest[:i]), Target: strings.TrimSpace(rest[i+len(f.mid):]), Place: f.place}, true
	}
	return ActionArgs{}, false
}
