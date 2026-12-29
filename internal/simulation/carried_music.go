// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Music to carry (docs/plans/sound.md; the owner, 28 December 2026: "why can't you
// carry the music"). The shop that sells music has something to play it on that goes
// where you go: whatever the town's time has. A small one is heard by whoever carries
// it and nobody else. A big one is heard by everybody near, who like it or grumble by
// their nature. It plays the songs you have at home.

const (
	carriedCarries = 6  // Squares a big one is heard over, out of doors.
	carriedClear   = 3  // Squares it's heard plainly over.
	carriedPut     = 20 // Minutes after a song's end that it's put away, and the next can be your home's.
	carriedKind    = "carried_music"
	carriedLikes   = "like"
	carriedMinds   = "mind"
)

var (
	carriedLiked  = seededNumber{"likes music going by", 10, 25}       // Out of a hundred, once a song.
	carriedMinded = seededNumber{"minds music going by", 4, 14}        // The same, and twice that for somebody prickly.
	carriedLate   = seededNumber{"minds music at night", 25, 50}       // More, when it's late.
	carriedPlays  = seededNumber{"plays music on the way", 1, 4}       // Out of a hundred, each minute out of doors with nothing on.
	carriedPrices = map[bool][2]int64{true: {14, 26}, false: {22, 40}} // The least and most, small and big.
)

var carriedMusicIDs = []string{"song-carried-small", "song-carried-big", "song-on-carried", "carried-like", "carried-mind", "carried-mind-late", "fail-song-none"}

// CarriedPlayer is something the shop sells to play music on, on the way.
type CarriedPlayer struct {
	Name  string
	Small bool   `json:",omitempty"` // Only whoever has it hears it.
	Holds string // What its songs are on.
}

// stockCarried gives the shop that sells music what this town's time has to carry it on.
func (b *Town) stockCarried(kind string) (wares []catalog.Ware) {
	if b.Home == nil {
		return nil
	}
	_, holds := b.songPlayerWords(b.Home)
	for _, small := range []bool{true, false} {
		id := "song-carried-big"
		if small {
			id = "song-carried-small"
		}
		name := b.lineAt(id, "", nil, wordMoment{stable: true, key: b.Home.FloorID})
		if name == "" || name == "none" {
			continue
		}
		b.Music.Carried = append(b.Music.Carried, CarriedPlayer{Name: name, Small: small, Holds: holds})
		wares = append(wares, catalog.Ware{Kind: kind, Name: name, Least: carriedPrices[small][0], Most: carriedPrices[small][1], Use: wareHobby, Hobby: "music"})
	}
	return wares
}

// carriedPlayer is what kind of player a thing is, by its name.
func (b *Town) carriedPlayer(name string) (CarriedPlayer, bool) {
	if i := slices.IndexFunc(b.Music.Carried, func(p CarriedPlayer) bool { return p.Name == name }); i >= 0 {
		return b.Music.Carried[i], true
	}
	return CarriedPlayer{}, false
}

func (b *Town) playsOnTheWay(name string) bool {
	_, plays := b.carriedPlayer(name)
	return plays
}

// readyToPlay makes a new thing on a counter something that plays, if it is one.
func (b *Town) readyToPlay(id string) {
	e := b.Entities[id]
	if p, ok := b.carriedPlayer(e.Name); ok {
		e.Songs, e.Weight = &SongPlayer{Holds: p.Holds, Small: p.Small}, 1
		if !p.Small {
			e.Weight = 2
		}
		b.Entities[id] = e
		b.Music.Players = append(slices.Clone(b.Music.Players), id)
	}
}

// musicCarriedBy is the player somebody has on them, if they have one.
func (b *Town) musicCarriedBy(id string) (string, SpatialEntity, bool) {
	for _, ref := range b.Music.Players {
		if e := b.Entities[ref]; !e.Gone && e.Songs != nil && e.Placement.HolderID == id {
			return ref, e, true
		}
	}
	return "", SpatialEntity{}, false
}

// songsFor are the songs there are to put on a machine: its own, or for one that's
// carried, those its bearer has at home.
func (b *Town) songsFor(ref string, machine SpatialEntity) []Song {
	if machine.Songs == nil {
		return nil
	}
	if machine.Kind != Item {
		return machine.Songs.Songs
	}
	if machine.Placement.HolderID != b.playerID() || b.Home == nil {
		return b.Airs // Townsfolk have what people here have.
	}
	if home := b.Entities[songPlayerID(b.Home.FloorID)]; home.Songs != nil {
		return home.Songs.Songs
	}
	return nil
}

// carriedNear is the music of any player that's being carried, or was put down, where
// somebody can hear it.
func (b *Town) carriedNear(id string, at CellPosition, mine *Home, tick int64) (heard []HeardSong) {
	for _, ref := range b.Music.Players {
		e := b.Entities[ref]
		if e.Gone || e.Songs == nil || e.Songs.On == "" {
			continue
		}
		song := e.Songs.song(e.Songs.On)
		if song == nil {
			continue
		}
		holder, near := e.Placement.HolderID, 0
		from := e.Placement.Cell
		if holder != "" {
			from = b.Entities[holder].Placement.Cell
		}
		switch home := b.homeAt(from); {
		case holder == id:
			near = MusicHere
		case e.Songs.Small:
		case home != nil && from.FloorID == at.FloorID:
			near = MusicHere
		case home != nil && home == mine:
			near = MusicNextRoom
		case b.soundReaches(from, at, carriedClear):
			near = MusicHere
		case b.soundReaches(from, at, carriedCarries):
			near = MusicFaint
		}
		if near == 0 {
			continue
		}
		h := HeardSong{Song: *song, Player: e.Name, Ref: ref, In: tick - e.Songs.From, Near: near, Over: e.Songs.playing(tick) == nil, Alone: e.Songs.Small}
		if holder != "" && holder != id && near == MusicHere {
			h.By = b.theName(holder)
		}
		heard = append(heard, h)
	}
	return heard
}

// carriedRounds is each minute's (changes.go): what people near make of a big one, once
// a song each.
func (b *Town) carriedRounds(tick int64) {
	for _, ref := range b.Music.Players {
		e := b.Entities[ref]
		by := e.Placement.HolderID
		if e.Gone || e.Songs == nil {
			continue
		}
		if e.Songs.On != "" && tick > e.Songs.Until+carriedPut {
			music := *e.Songs // A copy: a staged town shares it.
			music.On, music.From, music.Until, music.Heard = "", 0, 0, nil
			e.Songs = &music
			b.Entities[ref] = e
		}
		if by == "" {
			continue
		}
		if e.Songs.playing(tick) == nil {
			b.playsAsTheyGo(ref, by, tick)
			continue
		}
		if e.Songs.Small {
			continue
		}
		at := b.Entities[by].Placement.Cell
		for _, id := range b.idsOfKind(Actor) {
			them := b.Entities[id]
			if id == by || id == b.playerID() || !them.aware() || them.Placement.Cell.FloorID != at.FloorID || slices.Contains(e.Songs.Heard, id) || !b.soundReaches(at, them.Placement.Cell, carriedClear) {
				continue
			}
			music := *e.Songs // A copy: a staged town shares it.
			music.Heard = append(slices.Clone(music.Heard), id)
			e.Songs = &music
			b.Entities[ref] = e
			minds, late := b.numberOf(id, carriedMinded)-2*them.Affection[by], b.lateForMusic(tick)
			if late {
				minds += b.numberOf(id, carriedLate)
			}
			if b.prickly(id) {
				minds *= 2
			}
			key, index := "carried/"+id+"/"+ref, uint64(e.Songs.From)
			switch {
			case minds > 0 && b.chance(key+"/minds", index, 100, int64(minds)):
				b.irritate(&them, id, 1)
				b.Entities[id] = them
				verdict := carriedMinds
				if late {
					verdict += "-late"
				}
				b.note(id, carriedKind, EventPayload{Target: by, Verdict: verdict})
			case !late && b.chance(key+"/likes", index, 100, int64(b.numberOf(id, carriedLiked)+2*modifier(them.Outgoing))):
				b.gladden(id, &them)
				b.Entities[id] = them
				b.note(id, carriedKind, EventPayload{Target: by, Verdict: carriedLikes})
			}
		}
	}
}

// playsAsTheyGo has a townsperson put a song on, out of doors, now and then: never a
// big one late.
func (b *Town) playsAsTheyGo(ref, id string, tick int64) {
	e, them := b.Entities[ref], b.Entities[id]
	if id == b.playerID() || len(b.Airs) == 0 || !them.aware() || them.Playing != nil || !b.outdoors(them.Placement.Cell) || !e.Songs.Small && b.lateForMusic(tick) ||
		!b.chance("carried/plays/"+id, uint64(tick), 100, int64(b.numberOf(id, carriedPlays))) {
		return
	}
	song := b.Airs[seededSample(b.Seed, "carried/song/"+id, uint64(tick))%uint64(len(b.Airs))]
	music := *e.Songs // A copy: a staged town shares it.
	music.Songs, music.On, music.From, music.Until, music.Heard = []Song{song}, song.ID, tick, tick+song.Minutes, nil
	e.Songs = &music
	b.Entities[ref] = e
}

// carriedLine is that said to the player, whose music it is.
func (b *Town) carriedLine(viewer string, event Event) string {
	if event.Kind != carriedKind || event.Payload.Target != viewer {
		return ""
	}
	who := b.theName(event.ActorID)
	words := map[string]string{"name": who}
	switch event.Payload.Verdict {
	case carriedLikes:
		return b.fillPhrase("carried-like", "“Oh, I like this one!” says {name}, nodding along.", words)
	case carriedMinds + "-late":
		return b.fillPhrase("carried-mind-late", "“People are asleep!” says {name}.", words)
	}
	return b.fillPhrase("carried-mind", "“Do you have to?” says {name}, about your music.", words)
}

// validCarried checks a player that can be carried.
func validCarried(id string, e SpatialEntity) error {
	p := e.Songs
	if p.Holds == "" || len(p.Songs) > 1 || (p.On == "") != (p.Until == 0) || p.On != "" && (p.song(p.On) == nil || p.From < 0 || p.Until <= p.From) || strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("invalid music on %q", id)
	}
	return nil
}
