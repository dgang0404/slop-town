// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Taking up music (docs/plans/sound.md; owner, 28 December 2026: "if you take up
// music you can play your instrument and learn different scores"). Somebody whose
// hobby is music has an instrument and some sheet music, the player's own choice of
// instrument or the seed's. Playing a piece takes as long as the piece does. How it
// goes is a roll with their skill, against how hard it is, and it's heard as it was
// played, slips and all. Played often enough, a piece is known by heart. The same for
// the player and townsfolk.

const (
	ActionPlayPiece ActionKind = "play_piece" // Body is the piece's ID.

	piecePlayed    = "piece_played"
	pieceEase      = 8 // What the easiest piece asks of a roll, before how hard it is.
	pieceSlip      = 5 // Slips, out of a hundred, for each point a roll falls short.
	pieceByHeart   = 4 // What knowing it by heart adds.
	noticeableSlip = 15
	badSlip        = 45
	playingCarries = 8 // Squares along the street from whoever's playing.
)

var sheetsToStart = seededNumber{"sheet music", 2, 4}

var musicianPhraseIDs = []string{"instrument-detail", "piece-walk", "take-walk", "piece-begin", "piece-well", "piece-fair", "piece-badly", "piece-learned",
	"fail-piece-where", "fail-piece-home", "fail-piece-unknown", "fail-piece-args", "long-keep-playing-music", "long-finish-playing-music", "long-stop-playing-music"}

func init() {
	longActionMinutes[ActionPlayPiece], longActionVerb[ActionPlayPiece] = seededSong[1], "playing-music" // Each piece's own.
}

// Instruments are all there are to take up. The first stands at home, too big to carry.
var Instruments = []string{"piano", "guitar", "koto", "violin", "cello", "flute", "clarinet", "trumpet"}

// instrumentWeights are how heavy the ones that can be carried are.
var instrumentWeights = map[string]int{"guitar": 2, "koto": 3, "violin": 1, "cello": 4, "flute": 1, "clarinet": 1, "trumpet": 2}

// Sheet is a piece somebody has the music of.
type Sheet struct {
	Song
	Plays int `json:",omitempty"` // Times they've played it.
}

// Performance is a piece somebody's playing, or last played.
type Performance struct {
	Song
	On          string // The instrument.
	At          CellPosition
	From, Until int64
	Slips       int `json:",omitempty"` // Out of a hundred.
	// Played with others (playing_together.go).
	Part  int          `json:",omitempty"`
	Lead  string       `json:",omitempty"` // Whoever began it, when it's somebody else.
	With  []PlayedPart `json:",omitempty"` // Everybody else, for whoever began it.
	Rough int          `json:",omitempty"` // How it sounds, all told, out of a hundred.
	Band  string       `json:",omitempty"` // Whose name it's played under (bands.go).
	// Played to people, out of doors or where they sit (busking.go).
	Set     int      `json:",omitempty"` // Pieces before it, one after another.
	Heard   []string `json:",omitempty"` // Who's made up their mind about it.
	Taken   int64    `json:",omitempty"` // What they've given for it, after tax.
	Counted bool     `json:",omitempty"` // It's over, and been told.
}

func instrumentID(owner string) string { return owner + "/instrument" }

// suits reports whether a piece can be played alone on an instrument.
func (s Song) suits(instrument string) bool {
	return slices.Contains(strings.Fields(s.For), instrument)
}

// addInstruments gives the musical their instruments and music, once the hobbies are
// known. The player's is the one they picked, whatever their hobbies.
func (b *Town) addInstruments(all []Song) {
	if len(all) == 0 {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		i := slices.IndexFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == "music" })
		on := ""
		if id == b.playerID() {
			on = b.asked().Instrument
		}
		if i < 0 && on == "" || b.isChild(id) {
			continue
		}
		skill := 1
		if i >= 0 {
			skill = e.Hobbies[i].Skill
		}
		if on == "" {
			on = Instruments[seededSample(b.Seed, "instrument/"+id, 0)%uint64(len(Instruments))]
		}
		h := b.homeOf(id)
		if h == nil {
			continue
		}
		var fit []Song
		for _, s := range all {
			if s.suits(on) && s.Minutes <= seededSong[1] && s.Hard <= skill+2 {
				fit = append(fit, s)
			}
		}
		var others []Song
		for _, s := range all {
			if s.partFor(on) && s.Minutes <= seededSong[1] && s.Hard <= skill+2 {
				others = append(others, s)
			}
		}
		if len(fit) == 0 {
			continue // Nothing in town to play on it.
		}
		at, ok := b.squareFor(h)
		if !ok {
			continue
		}
		var sheets []Sheet
		for n := 0; len(sheets) < b.numberOf(id, sheetsToStart) && len(fit) > 0; n++ {
			j := int(seededSample(b.Seed, "sheets/"+id, uint64(n)) % uint64(len(fit)))
			sheets, fit = append(sheets, Sheet{Song: fit[j]}), slices.Delete(fit, j, j+1)
		}
		if len(others) > 0 { // And one to play with somebody.
			sheets = append(sheets, Sheet{Song: others[seededSample(b.Seed, "sheets/together/"+id, 0)%uint64(len(others))]})
		}
		e.Sheets = sheets
		b.Entities[id] = e
		thing := SpatialEntity{Name: on, Kind: Item, Portable: true, Weight: instrumentWeights[on], Placement: Placement{Cell: at},
			CloseDetail: b.lineAt("instrument-detail", "well looked after", nil, wordMoment{stable: true, key: id})}
		if thing.Weight == 0 {
			thing.Kind, thing.Portable = Bench, false
		} else if b.takesItAbout(id, on) {
			thing.Placement = Placement{HolderID: id} // busking.go
		}
		b.Entities[instrumentID(id)] = thing
	}
}

// instrumentFor is the instrument somebody would play a piece on: one they're
// carrying, their own, or any in the same place, anywhere in a home, that isn't in
// anybody's hands or taken for another part.
func (b *Town) instrumentFor(id string, song Song, taken ...string) (ref string, ok bool) {
	at, best := b.Entities[id].Placement.Cell, 0
	home := b.homeAt(at)
	for other, e := range b.Entities {
		if e.Kind == Actor || e.Gone || !song.playable(e.Name) || !slices.Contains(Instruments, e.Name) || slices.Contains(taken, other) {
			continue
		}
		rank := 1
		switch {
		case e.Placement.HolderID == id:
			rank = 3
		case e.Placement.HolderID != "" || e.Placement.Cell.FloorID != at.FloorID && (home == nil || b.homeAt(e.Placement.Cell) != home):
			continue
		case other == instrumentID(id):
			rank = 2
		}
		if rank > best || rank == best && other < ref {
			ref, best = other, rank
		}
	}
	return ref, ref != ""
}

// noInstrument says where the one they'd play is, or what it could be.
func (b *Town) noInstrument(id string, song Song) *actionFailure {
	for _, name := range b.instrumentsOf(id) {
		if song.playable(name) {
			return &actionFailure{"target_unavailable", b.fillPhrase("fail-piece-home", "Your {instrument} is at home.", map[string]string{"instrument": name})}
		}
	}
	fit := strings.Fields(song.For)
	for _, part := range song.inParts() {
		fit = append(fit, part...)
	}
	return &actionFailure{"target_unavailable", b.fillPhrase("fail-piece-where", "That needs {instruments}, and there isn't one here.",
		map[string]string{"instruments": "a " + strings.Join(fit[:min(2, len(fit))], " or a ")})}
}

// byHeart is how many times somebody has to play a piece to know it.
func (b *Town) byHeart(id string, song Song) int {
	return b.rangeFor("piece/heart/"+id+"/"+song.ID, 2+song.Hard/2, 4+song.Hard)
}

// planPiece plays a piece: over to the instrument first.
func (b *Town) planPiece(id string, actor SpatialEntity, song string) (spatialEffect, *actionFailure) {
	have := make([]Song, len(actor.Sheets))
	for i, s := range actor.Sheets {
		have[i] = s.Song
	}
	i := songNamed(have, song)
	if i < 0 {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-piece-unknown", "You haven't got the music for that.")
	}
	sheet := actor.Sheets[i]
	if effect, ok := b.busyMinute(id, ActionPlayPiece); ok && actor.Playing != nil && actor.Playing.ID == sheet.ID {
		return effect, nil
	}
	ref, ok := b.instrumentFor(id, sheet.Song)
	if !ok {
		return spatialEffect{}, b.noInstrument(id, sheet.Song)
	}
	thing := b.Entities[ref]
	words := map[string]string{"instrument": thing.Name, "title": sheet.Title, "composer": sheet.Composer}
	alone := func() (spatialEffect, *actionFailure) {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-piece-parts", "That one's in parts, for two players or more. Ask somebody near who has something to play it on.")
	}
	if who, _ := b.readyWith(id, sheet.Song, ref); sheet.Parts != "" && len(who) == 0 {
		return alone()
	}
	if thing.Placement.HolderID == "" {
		if at, dir, walks := b.washStep(actor.Placement.Cell, thing.Placement.Cell); walks {
			actor.Seated = false
			walk := b.fillPhrase("piece-walk", "You go over to the {instrument}.", words)
			return b.walkTowards(id, actor, at, dir, walk, walk, false)
		}
	}
	b.finishStudy(id, &actor, b.now) // Reading put down first (reading.go).
	slips := b.pieceSlips(id, actor, sheet)
	was := actor.Playing
	actor.Playing = &Performance{Song: sheet.Song, On: thing.Name, At: actor.Placement.Cell, From: b.now, Until: b.now + max(1, sheet.Minutes), Slips: slips}
	begin, beginning := "piece-begin", "You play {title}, by {composer}, on the {instrument}."
	if sheet.Parts != "" {
		if !b.gather(id, ref, actor.Playing) {
			return alone()
		}
		words["others"] = b.withOthers(actor.Playing, id)
		begin, beginning = "together-begin", "You play {title}, by {composer}, on the {instrument}, with {others}."
	}
	b.carryOnSet(id, was, actor.Playing) // busking.go
	actor.BusyWith, actor.BusyUntil = ActionPlayPiece, actor.Playing.Until-1
	how, fallback := "piece-well", "It goes as it should."
	switch {
	case slips >= badSlip:
		how, fallback = "piece-badly", "Most of it's in there somewhere."
	case slips >= noticeableSlip:
		how, fallback = "piece-fair", "You stumble here and there, and keep going."
	}
	message := b.fillPhrase(begin, beginning, words) + " " + b.phrase(how, fallback)
	if n := len(sheet.inParts()) - 1 - len(actor.Playing.With); n > 0 {
		message += " " + b.phrase("together-thin", "It sounds a little thin, with a part missing.")
	}
	if band := actor.Playing.Band; band != "" {
		message += " " + b.fillPhrase("band-plays-as", "You're playing as {band}.", map[string]string{"band": band})
	}
	if b.practisedPiece(id, &actor, sheet.Song) {
		message += " " + b.phrase("piece-learned", "You didn't look at the sheet once. You know it by heart.")
	}
	return spatialEffect{kind: piecePlayed, message: message, entityID: id, entity: actor, payload: EventPayload{Target: ref, Body: sheet.ID}}, nil
}

// pieceSlips is how a piece goes: a die with their skill, how well they know it and
// the state they're in, against how hard it is.
func (b *Town) pieceSlips(id string, actor SpatialEntity, sheet Sheet) int {
	roll := 1 + int(seededSample(b.Seed, "piece/roll/"+id, uint64(b.now))%20) + b.BodyModifier(id, b.now)
	for _, h := range actor.Hobbies {
		if h.Kind == "music" {
			roll += h.Skill
		}
	}
	if heart := b.byHeart(id, sheet.Song); sheet.Plays >= heart {
		roll += pieceByHeart
	} else {
		roll += pieceByHeart * sheet.Plays / heart
	}
	return min(100, max(0, pieceEase+2*sheet.Hard-roll)*pieceSlip)
}

// performing is the music somebody's making with their own hands, or has just
// finished without moving from where they played it.
func (b *Town) performing(id string, tick int64) (p *Performance, over bool) {
	e := b.Entities[id]
	if p = e.Playing; p == nil || e.Dead || tick < p.From || e.Placement.Cell != p.At {
		return nil, false
	}
	if over = tick >= p.Until; !over && (e.BusyWith != ActionPlayPiece || p.Lead != "" && !b.stillLed(p, tick)) {
		return nil, false // They stopped.
	}
	return p, over
}

// playersNear is the music people are playing where somebody can hear it, by the same
// rules as a record on in a home, and as far along a street from where they stand.
func (b *Town) playersNear(id string, at, outside CellPosition, mine *Home, tick int64) (heard []HeardSong) {
	for other, e := range b.Entities {
		if e.Playing == nil || e.Playing.Lead != "" {
			continue // Whoever began it is heard with everybody's parts.
		}
		p, over := b.performing(other, tick)
		if p == nil {
			continue
		}
		near, theirs := 0, b.homeAt(p.At)
		switch {
		case other == id, theirs != nil && at.FloorID == p.At.FloorID:
			near = MusicHere
		case theirs != nil && theirs == mine:
			near = MusicNextRoom
		case theirs != nil:
			if (mine != nil || b.outdoors(at)) && outside.FloorID == theirs.Outside.FloorID && manhattanDistance(outside, theirs.Outside) <= musicCarries {
				near = MusicFaint
			}
		case b.soundReaches(p.At, at, musicCarries):
			near = MusicHere
		case b.soundReaches(p.At, at, playingCarries):
			near = MusicFaint
		}
		if near == 0 {
			continue
		}
		song := HeardSong{Song: p.Song, Player: p.On, Ref: "playing/" + other, In: tick - p.From, From: p.From, Near: near, Over: over, Slips: p.rough(), Hands: p.hands(), Yours: other == id || p.has(id)}
		sung, singers := b.singersWith(other, p, tick) // singing.go
		if len(sung) > 0 {
			song.Hands = strings.Join(append([]string{cmp.Or(song.Hands, p.oneHand(PlayedPart{On: p.On, Slips: p.Slips}))}, sung...), "~")
			song.Yours = song.Yours || slices.Contains(singers, id)
		}
		if other != id && near == MusicHere {
			song.By, song.With = b.theName(other), b.andSingers(b.withOthers(p, id), singers, id)
		}
		heard = append(heard, song)
	}
	slices.SortFunc(heard, func(x, y HeardSong) int { return strings.Compare(x.Ref, y.Ref) })
	return heard
}

// PieceHere is a piece somebody could play where they are.
type PieceHere struct {
	Song
	Ready   []string // In parts: who's said they'll play it, by name.
	Ask     []string // And who could be asked.
	On      string   // What they'd play it on.
	ByHeart bool
}

// PiecesHere are the pieces somebody has that there's something here to play on.
func (b *Town) PiecesHere(scene Scene) (pieces []PieceHere) {
	id := scene.ObserverID
	for _, sheet := range b.Entities[id].Sheets {
		if ref, ok := b.instrumentFor(id, sheet.Song); ok {
			piece := PieceHere{Song: sheet.Song, On: b.Entities[ref].Name, ByHeart: sheet.Plays >= b.byHeart(id, sheet.Song)}
			if sheet.Parts != "" {
				who, _ := b.readyWith(id, sheet.Song, ref)
				for _, other := range who {
					piece.Ready = append(piece.Ready, b.targetName(scene, other))
				}
				for _, t := range scene.Targets {
					if b.canAskToPlay(id, t.Ref, sheet.Song) {
						piece.Ask = append(piece.Ask, t.Name)
					}
				}
			}
			pieces = append(pieces, piece)
		}
	}
	return pieces
}

// PlayedBadly is whether whoever's playing is making a poor job of it.
func (h HeardSong) PlayedBadly() bool { return h.Slips >= badSlip }

// eveningPiece is what somebody plays at home of an evening, or nothing if they
// can't.
func (b *Town) eveningPiece(scope Scope, id string, day uint64) (spatialEffect, bool) {
	e := b.Entities[id]
	if len(e.Sheets) == 0 {
		return spatialEffect{}, false
	}
	if effect, ok := b.asksToPlay(scope, id, b.now); ok { // Somebody else at home to play with.
		return effect, true
	}
	piece, ok := b.pieceAlone(id, "piece/evening/"+id, day)
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionPlayPiece, Args: ActionArgs{Body: piece}})
	return effect, failure == nil
}

// validInstrument is whether a thing is an instrument that stands in a home.
func (b *Town) validInstrument(id string, e SpatialEntity) bool {
	return strings.HasSuffix(id, instrumentID("")) && slices.Contains(Instruments, e.Name) && b.atHome(e.Placement.Cell)
}

func (b *Town) validMusician(id string, e SpatialEntity) error {
	if err := b.validTimeOff(id, e); err != nil {
		return err
	}
	if err := b.validSinging(id, e); err != nil {
		return err // singing.go
	}
	if e.Kind != Actor && (len(e.Sheets) > 0 || e.Playing != nil) {
		return fmt.Errorf("unexpected music for %q", id)
	}
	for i, s := range e.Sheets {
		if s.ID == "" || s.Minutes < 1 || s.Plays < 0 || slices.ContainsFunc(e.Sheets[:i], func(o Sheet) bool { return o.ID == s.ID }) {
			return fmt.Errorf("invalid sheet music for %q", id)
		}
	}
	if p := e.Playing; p != nil && (p.ID == "" || p.From < 0 || p.Until <= p.From || p.Slips < 0 || p.Slips > 100 || !slices.Contains(Instruments, p.On)) {
		return fmt.Errorf("invalid playing for %q", id)
	}
	return nil
}
