// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// Three songs of your own, and something of the town's time to play them on
// (docs/plans/sound.md; the owner, 27 and 28 December 2026). The pieces are given
// from outside, by name and length: the simulation knows who puts one on, how long
// it lasts and who's near enough to hear it, and never makes a sound. While one's
// heard, a screen lets each minute take a real one; nothing here knows of that.
const (
	ActionPlaySong ActionKind = "play_song" // Body is the song's ID.
	ActionStopSong ActionKind = "stop_song"

	// SongsOfYourOwn is how many a new player picks.
	SongsOfYourOwn = 3

	songStarted  = "song_started"
	songStopped  = "song_stopped"
	musicCarries = 3 // Squares along the street from the front door.
)

// The seed's own picks are neither a scrap nor a whole evening.
var seededSong = [2]int64{2, 7} // Minutes.

var songPhraseIDs = []string{"song-player", "song-player-detail", "song-walk", "song-on", "song-off",
	"fail-song-where", "fail-song-theirs", "fail-song-unknown", "fail-song-same", "fail-song-quiet", "fail-song-args"}

// Song is a piece of music as the town knows it.
type Song struct {
	ID, Title, Composer string
	Minutes             int64
	For                 string `json:",omitempty"` // What one person can play all of it on, with spaces between (playing_music.go).
	Parts               string `json:",omitempty"` // For a piece that takes two or more, what each part can be played on, with | between (playing_together.go).
	Hard                int    `json:",omitempty"` // How hard that is, from 1 to 10.
}

// SongPlayer is what's on a gramophone or anything like it, and what's by it to
// put on.
type SongPlayer struct {
	Holds       string // What the songs are on: "record".
	Songs       []Song
	On          string   `json:",omitempty"` // The song's ID, from the minute it was put on until it's turned off or another is.
	From, Until int64    `json:",omitempty"`
	Small       bool     `json:",omitempty"` // Heard by whoever carries it, and nobody else (carried_music.go).
	Heard       []string `json:",omitempty"` // Who's made up their mind about the one that's on, for a big one that's carried.
}

// How near music is.
const (
	MusicFaint = 1 + iota // Along the street, or through a wall.
	MusicNextRoom
	MusicHere
)

// HeardSong is music somebody can hear.
type HeardSong struct {
	Song
	Player string `json:"player"` // What it's playing on, as it's said: "gramophone".
	Ref    string `json:"ref"`
	In     int64  `json:"in"`               // Minutes it's been going.
	Over   bool   `json:"over,omitempty"`   // The town's got to its end. Whoever plays the town quickly may still be hearing it.
	From   int64  `json:"from,omitempty"`   // When somebody playing it began.
	Hands  string `json:"hands,omitempty"`  // Who plays which part, on what and how badly, when it's several (playing_together.go).
	With   string `json:"with,omitempty"`   // Who else is playing, and on what: "Bo on the piano".
	Slips  int    `json:"slips,omitempty"`  // How badly it's being played, out of a hundred, by somebody's own hands (playing_music.go).
	By     string `json:"by,omitempty"`     // Whoever that is, where they can be seen.
	Yours  bool   `json:"yours,omitempty"`  // It's the listener.
	Alone  bool   `json:"alone,omitempty"`  // In the listener's ears only (carried_music.go).
	Theirs bool   `json:"theirs,omitempty"` // A neighbour's: one piece follows another by itself.
	Near   int    `json:"near"`             // MusicFaint, MusicNextRoom or MusicHere.
}

func songPlayerID(floor string) string { return floor + "/song-player" }

func (p *SongPlayer) playing(tick int64) *Song {
	if p == nil || p.On == "" || tick >= p.Until {
		return nil
	}
	return p.song(p.On)
}

// song is one of them by its ID, or by its title or some of it.
func (p *SongPlayer) song(said string) *Song {
	if i := songNamed(p.Songs, said); i >= 0 {
		return &p.Songs[i]
	}
	return nil
}

// songNamed is where a song is by its ID, or by its title or some of it, or -1.
func songNamed(songs []Song, said string) int {
	plain := func(s string) string {
		return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }), " ")
	}
	for _, is := range []func(Song) bool{
		func(s Song) bool { return s.ID == said },
		func(s Song) bool { return plain(s.Title) == plain(said) },
		func(s Song) bool { return plain(said) != "" && strings.Contains(" "+plain(s.Title), " "+plain(said)) },
	} {
		if i := slices.IndexFunc(songs, is); i >= 0 {
			return i
		}
	}
	return -1
}

// addSongs stands the player's own machine in their home, with the songs they
// asked for by it and the seed's for the rest.
func (b *Town) addSongs(all []Song) error {
	h := b.Home
	b.learnAirs(all) // neighbours_music.go
	if len(all) == 0 || h == nil {
		return nil
	}
	var songs []Song
	for _, id := range b.asked().Songs {
		i := slices.IndexFunc(all, func(s Song) bool { return s.ID == id })
		if i < 0 {
			return fmt.Errorf("there's no song %q", id)
		}
		songs = append(songs, all[i])
	}
	var fit []Song
	for _, s := range all {
		if s.Minutes >= seededSong[0] && s.Minutes <= seededSong[1] && !slices.Contains(songs, s) {
			fit = append(fit, s)
		}
	}
	for n := 0; len(songs) < SongsOfYourOwn && len(fit) > 0; n++ {
		i := int(seededSample(b.Seed, "songs/own", uint64(n)) % uint64(len(fit)))
		songs, fit = append(songs, fit[i]), slices.Delete(fit, i, i+1)
	}
	at, ok := b.squareFor(h)
	if !ok {
		return nil
	}
	name, holds := b.songPlayerWords(h)
	b.Entities[songPlayerID(h.FloorID)] = SpatialEntity{Name: name, Kind: Bench, Placement: Placement{Cell: at},
		CloseDetail: b.lineAt("song-player-detail", "your own, with your music in a stack beside it", nil, wordMoment{stable: true, key: h.FloorID}),
		Songs:       &SongPlayer{Holds: holds, Songs: songs}}
	return nil
}

// songPlayerWords are what a home's machine is called, and what goes on it.
func (b *Town) songPlayerWords(h *Home) (name, holds string) {
	name, holds, _ = strings.Cut(b.lineAt("song-player", "gramophone, record", nil, wordMoment{stable: true, key: h.FloorID}), ", ")
	return name, holds
}

// squareFor is a free square in a home, against as many walls as can be. A flat or a
// van may have none left: then it stands on the cupboard, or on whatever else there is.
func (b *Town) squareFor(h *Home) (CellPosition, bool) {
	taken := map[CellPosition]bool{h.Entry: true, b.livingSquare(h): true}
	for _, e := range b.Entities {
		if e.Kind != Actor && !e.Gone && e.Placement.HolderID == "" {
			taken[e.Placement.Cell] = true
		}
	}
	for _, s := range b.Stairs {
		taken[s.Foot], taken[s.Head] = true, true
	}
	best, most := CellPosition{}, -1
	for y, row := range h.Cells {
		for x, cell := range row {
			at := CellPosition{FloorID: h.FloorID, X: x, Y: y}
			if cell.Wall || taken[at] {
				continue
			}
			walls := 0
			for _, d := range [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
				if nx, ny := x+d[0], y+d[1]; ny < 0 || ny >= len(h.Cells) || nx < 0 || nx >= len(h.Cells[ny]) || h.Cells[ny][nx].Wall {
					walls++
				}
			}
			if walls > most {
				best, most = at, walls
			}
		}
	}
	if most >= 0 {
		return best, true
	}
	for _, kind := range []EntityKind{Container, Bench} {
		for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
			if e := b.Entities[id]; e.Kind == kind && !e.Gone && e.Placement.HolderID == "" && e.Placement.Cell.FloorID == h.FloorID && e.Placement.Cell != h.Entry {
				return e.Placement.Cell, true
			}
		}
	}
	return CellPosition{}, false
}

// songPlayerFor is the machine in the home somebody's in, whoever's it is.
func (b *Town) songPlayerFor(id string) (string, SpatialEntity, bool) {
	h := b.homeAt(b.Entities[id].Placement.Cell)
	if ref, e, ok := b.musicCarriedBy(id); ok && (h == nil || h != b.homeOf(id) || e.Songs.On != "") {
		return ref, e, true // carried_music.go
	}
	if h == nil {
		return "", SpatialEntity{}, false
	}
	ref := songPlayerID(h.FloorID)
	e, ok := b.Entities[ref]
	return ref, e, ok && e.Songs != nil
}

// planSong puts a song on, or turns off the one that's playing: over to it first.
func (b *Town) planSong(id string, actor SpatialEntity, song string) (spatialEffect, *actionFailure) {
	ref, machine, ok := b.songPlayerFor(id)
	// The general stop command also works while singing on the move.
	// A record takes priority. Stop singing always targets the voice.
	if song == "" && (!ok || machine.Songs.On == "") {
		if singing, _ := b.singingNow(id, b.now); singing != nil {
			return b.planSing(id, actor, ActionArgs{Stream: singStop})
		}
	}
	if h := b.homeAt(actor.Placement.Cell); !ok && h != nil {
		if on := b.householdSong(h, b.now); on != nil && !on.Over {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-song-theirs", "It's their music, in their home.")
		}
	}
	if !ok {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-song-where", "There's nothing here to play music on. Yours is at home.")
	}
	now := machine.Songs.playing(b.now)
	var next *Song
	if song == "" && machine.Songs.On == "" {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-song-quiet", "There's no music on.")
	}
	if song != "" {
		songs := b.songsFor(ref, machine) // carried_music.go
		if i := songNamed(songs, song); i >= 0 {
			next = &songs[i]
		}
		if machine.Kind == Item && len(songs) == 0 {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-song-none", "You've no songs of your own to play on it.")
		}
		if next == nil {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-song-unknown", "You haven't got that one.")
		}
		if now != nil && now.ID == next.ID {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-song-same", "That's the one that's on.")
		}
	}
	if at, dir, ok := b.washStep(actor.Placement.Cell, machine.Placement.Cell); ok && machine.Kind != Item {
		actor.Seated = false
		walk := b.fillPhrase("song-walk", "You go over to the {player}.", map[string]string{"player": machine.Name})
		return b.walkTowards(id, actor, at, dir, walk, walk, false)
	}
	music := *machine.Songs // A copy: a staged town shares it.
	done := spatialEffect{entityID: ref, payload: EventPayload{Target: ref}}
	if next == nil {
		music.On, music.From, music.Until = "", 0, 0
		done.kind, done.message = songStopped, b.fillPhrase("song-off", "You turn off the {player}.", map[string]string{"player": machine.Name})
	} else {
		music.On, music.From, music.Until, music.Heard = next.ID, b.now, b.now+next.Minutes, nil
		if machine.Kind == Item {
			music.Songs = []Song{*next} // The rest stay with the ones at home.
		}
		id := "song-on"
		if machine.Kind == Item {
			id = "song-on-carried"
		}
		done.kind, done.message = songStarted, b.fillPhrase(id, "You put a {record} on the {player}: {title}, by {composer}.",
			map[string]string{"record": music.Holds, "player": machine.Name, "title": next.Title, "composer": next.Composer})
	}
	machine.Songs = &music
	done.entity = machine
	return done, nil
}

// musicNear is the music somebody can hear where they are, the nearest first.
func (b *Town) musicNear(id string, tick int64) (heard []HeardSong) {
	me := b.Entities[id]
	if me.Asleep || me.Dead {
		return nil
	}
	at := me.Placement.Cell
	mine, outside := b.homeAt(at), at
	if mine != nil {
		outside = mine.Outside
	}
	listen := func(h *Home) {
		ref := songPlayerID(h.FloorID)
		e, ok := b.Entities[ref]
		if !ok || e.Songs == nil || e.Songs.On == "" {
			return
		}
		song, over := e.Songs.song(e.Songs.On), e.Songs.playing(tick) == nil
		if song == nil {
			return
		}
		near := 0
		switch {
		case at.FloorID == e.Placement.Cell.FloorID:
			near = MusicHere
		case mine == h:
			near = MusicNextRoom
		case (mine != nil || b.outdoors(at)) && outside.FloorID == h.Outside.FloorID && manhattanDistance(outside, h.Outside) <= musicCarries:
			near = MusicFaint
		default:
			return
		}
		heard = append(heard, HeardSong{Song: *song, Player: e.Name, Ref: ref, In: tick - e.Songs.From, Near: near, Over: over})
	}
	if b.Home != nil {
		listen(b.Home)
	}
	heard = append(heard, b.neighboursMusic(at, outside, mine, tick)...) // neighbours_music.go
	heard = append(heard, b.playersNear(id, at, outside, mine, tick)...) // playing_music.go
	heard = append(heard, b.singersNear(id, at, mine, tick)...)          // singing.go
	heard = append(heard, b.carriedNear(id, at, mine, tick)...)          // carried_music.go
	for i := range b.Homes {
		listen(&b.Homes[i])
	}
	slices.SortStableFunc(heard, func(x, y HeardSong) int { return y.Near - x.Near })
	return heard
}

// MusicAbout is whether anything's been put on anywhere, to ask before looking
// round for it.
func (b *Town) MusicAbout() bool {
	on := func(h *Home) bool {
		e := b.Entities[songPlayerID(h.FloorID)]
		return e.Songs != nil && e.Songs.On != ""
	}
	return b.Home != nil && on(b.Home) || len(b.Airs) > 0 || len(b.Music.Players) > 0 || slices.ContainsFunc(b.Homes, func(h Home) bool { return on(&h) })
}

// SongSource returns the machine the listener can turn off, even if
// the town clock has already passed the end of the recording.
func (b *Town) SongSource(scene Scene) string {
	ref, e, ok := b.songPlayerFor(scene.ObserverID)
	if !ok || e.Songs.On == "" {
		return ""
	}
	return ref
}

// SongsHere are the songs by the machine where somebody is, what it's called, and
// the one that's on, if any.
func (b *Town) SongsHere(scene Scene) (player, holds string, songs []Song, on *Song) {
	ref, e, ok := b.songPlayerFor(scene.ObserverID)
	if !ok {
		return "", "", nil, nil
	}
	return e.Name, e.Songs.Holds, slices.Clone(b.songsFor(ref, e)), e.Songs.playing(scene.tick)
}

// OwnSongPlayer is what the player has at home to put songs on, if they aren't by it.
func (b *Town) OwnSongPlayer(scene Scene) (name string, away bool) {
	if _, _, carried := b.musicCarriedBy(scene.ObserverID); carried {
		return "", false
	}
	if b.Home == nil {
		return "", false
	}
	e := b.Entities[songPlayerID(b.Home.FloorID)]
	return e.Name, e.Songs != nil && b.homeAt(b.Entities[scene.ObserverID].Placement.Cell) != b.homeAt(e.Placement.Cell)
}

func (b *Town) validSongs(id string, e SpatialEntity) error {
	if e.Songs == nil {
		return nil
	}
	if e.Kind == Item {
		return validCarried(id, e) // carried_music.go
	}
	p := e.Songs
	bad := e.Kind != Bench || id != songPlayerID(e.Placement.Cell.FloorID) || p.Holds == "" ||
		(p.On == "") != (p.Until == 0) || p.On != "" && (p.song(p.On) == nil || p.From < 0 || p.Until <= p.From)
	for i, s := range p.Songs {
		bad = bad || s.ID == "" || s.Title == "" || s.Composer == "" || s.Minutes < 1 || slices.ContainsFunc(p.Songs[:i], func(o Song) bool { return o.ID == s.ID })
	}
	if bad {
		return fmt.Errorf("invalid songs for %q", id)
	}
	return nil
}

// validSongPicks checks the player's own, before there's a town to look them up in.
func validSongPicks(picked []string) error {
	for i, id := range picked {
		if id == "" || slices.Contains(picked[:i], id) {
			return fmt.Errorf("invalid songs %q", picked)
		}
	}
	if len(picked) > SongsOfYourOwn {
		return errors.New("too many songs")
	}
	return nil
}
