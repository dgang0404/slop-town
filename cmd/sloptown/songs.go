// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/music"
	"github.com/dgang0404/slop-town/internal/simulation"
)

// Your own songs, and what playing one does to time (docs/plans/sound.md). The
// owner, 28 December 2026: while a song's heard "everything in real time", what's
// typed or clicked too. A minute of the town's takes a real one, until the music
// stops, whoever put it on. A planned day keeps its own pace all the same ("blocks
// stay blocks", later that day), and a piece begun in one plays on to its end. The
// town knows nothing of it.

// townSongs are the pieces there are, as the town takes them.
var townSongs = func() []simulation.Song {
	out := make([]simulation.Song, len(music.Pieces))
	for i, p := range music.Pieces {
		out[i] = simulation.Song{ID: p.ID, Title: p.Title, Composer: p.Composer, Minutes: int64((p.Lasts() + time.Minute - 1) / time.Minute)}
	}
	return out
}()

const realMinute = time.Minute

// realTime keeps the town's clock with the player's while there's music.
type realTime struct {
	next  time.Time   // When the minute that's passing ends, or zero with no music.
	look  func() bool // Answers the page, and says whether anything's been typed.
	stops func() bool // Whether that's to stop the music.
	now   func() time.Time
	rest  func(time.Duration)
	heard []simulation.HeardSong // Last told of.
}

func newRealTime() *realTime { return &realTime{now: time.Now, rest: time.Sleep} }

// musicNow is what's heard from where the player is.
func (s townSession) musicNow() []simulation.HeardSong {
	town := sessionTown(s)
	if s.real == nil || town == nil || !town.MusicAbout() {
		return nil
	}
	scene, err := s.observe()
	if err != nil {
		return nil
	}
	return scene.Music
}

// left is how long until another minute can begin. What's done first in a minute
// is done at once, and what's done next waits for the minute after.
func (r *realTime) left() time.Duration {
	if r == nil || r.next.IsZero() {
		return 0
	}
	return max(0, r.next.Add(-realMinute).Sub(r.now()))
}

// spend waits for the minute, if there's music, and then takes it. It's false when
// something was typed that shouldn't have to wait.
func (r *realTime) spend(musicOn bool, out io.Writer, breaks func() bool) bool {
	if r == nil {
		return true
	}
	if !musicOn {
		r.next = time.Time{}
		return true
	}
	if r.next.IsZero() {
		r.next = r.now().Add(realMinute)
	}
	if left := r.left(); left > 2*time.Second && out != nil {
		fmt.Fprintf(out, "The music sets the pace: %d seconds.\n", int(left.Round(time.Second)/time.Second))
	}
	for {
		if r.look != nil && r.look() && breaks != nil && breaks() {
			return false
		}
		left := r.left()
		if left <= 0 {
			break
		}
		r.rest(min(left, lookEvery))
	}
	if now := r.now(); r.next.Before(now) {
		r.next = now
	}
	r.next = r.next.Add(realMinute)
	return true
}

// idle is how long until a minute has gone by with nothing done in it.
func (r *realTime) idle(musicOn bool) time.Duration {
	if r == nil || !musicOn {
		return 0
	}
	if r.next.IsZero() {
		r.next = r.now().Add(realMinute)
	}
	return max(time.Millisecond, r.next.Sub(r.now()))
}

// tellMusic says when somebody else's music comes within hearing, and when a piece
// has played to its end.
func (s townSession) tellMusic(out io.Writer, heard []simulation.HeardSong) {
	if s.real == nil {
		return
	}
	was := s.real.heard
	s.real.heard = heard
	on := func(all []simulation.HeardSong, h simulation.HeardSong) int {
		return slices.IndexFunc(all, func(o simulation.HeardSong) bool { return o.Ref == h.Ref && o.ID == h.ID })
	}
	for _, h := range was {
		if on(heard, h) < 0 && h.In+1 >= h.Minutes {
			fmt.Fprintf(out, "%s comes to its end.\n", h.Title)
		}
	}
	for _, h := range heard {
		if i := on(was, h); i >= 0 && was[i].Near == h.Near || i < 0 && h.Near == simulation.MusicHere && h.In == 0 {
			continue // Told already, or just put on.
		}
		switch h.Near {
		case simulation.MusicHere:
			fmt.Fprintf(out, "The %s is playing %s, by %s.\n", h.Player, h.Title, h.Composer)
		case simulation.MusicNextRoom:
			fmt.Fprintf(out, "You can hear %s from the next room.\n", h.Title)
		default:
			fmt.Fprintf(out, "You can just hear music from somewhere near: %s.\n", h.Title)
		}
	}
}

// songCommand reads the ways to put a song on and to stop it.
func songCommand(line string) (simulation.ActionKind, string, bool) {
	for _, stop := range []string{"stop the music", "stop music", "stop the song", "stop song", "music off", "turn off the music", "turn the music off", "turn music off", "stop the record"} {
		if line == stop {
			return simulation.ActionStopSong, "", true
		}
	}
	for _, play := range []string{"play song ", "play the song ", "put on the song "} {
		if song, ok := strings.CutPrefix(line, play); ok && song != "" {
			return simulation.ActionPlaySong, song, true
		}
	}
	return "", "", false
}

// songMenu is the songs there are to put on here, or stopping the one that's on.
func songMenu(scene simulation.Scene, town *simulation.Town) []menuChoice {
	if town == nil {
		return nil
	}
	player, holds, songs, on := town.SongsHere(scene)
	var items []menuChoice
	if on != nil {
		items = append(items, explained("Stop the music", "stop the music", "and time goes at its usual pace again"))
	}
	for _, s := range songs {
		if on == nil || s.ID != on.ID {
			items = append(items, explained(s.Title, "play song "+s.ID, fmt.Sprintf("%s, about %d %s", s.Composer, s.Minutes, plural(int(s.Minutes), "minute", "minutes"))))
		}
	}
	if len(items) == 0 {
		return nil
	}
	for i := range items {
		items[i].of = player // Clicked on the map, it opens these.
	}
	about := "a " + holds + " of yours on the " + player + "; time goes at its real pace while it plays"
	if on != nil {
		about = on.Title + " is playing"
	}
	return []menuChoice{opens("Music", about, items)}
}

// setSound answers "sound", "sound on" and "sound off": whether the page plays the
// town and its music aloud. It's off until it's asked for.
func (s townSession) setSound(line string) string {
	if s.web == nil {
		return "Sounds and music play on the page in the browser, and this game hasn't one open."
	}
	style := readStyle()
	if _, value, _ := strings.Cut(line, " "); value != "" {
		style.Sound = value
		s.web.SetStyle(style)
		if s.refreshMap != nil {
			s.refreshMap()
		}
		if err := saveSettings(map[string]any{"sound": value}); err != nil {
			return fmt.Sprintf("Sound is %s. It couldn't be saved for next time: %v.", value, err)
		}
	}
	if style.Sound == "on" {
		return "Sound is on: the page plays what you can hear, and any music. Type sound off for quiet."
	}
	return "Sound is off. Type sound on to hear the town and its music in the browser."
}

// minuteGoes is a minute of the town's with nothing done in it, told in few words.
func (s townSession) minuteGoes() error {
	if s.narrator != nil {
		s.narrator.inBlock, s.narrator.walking = true, true
		defer func() { s.narrator.inBlock = false }()
	}
	_, err := s.execute(townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait}, continuation: true})
	return err
}

// Picking them in a new game: a kind and a mood narrow down what there is, and the
// list shows some of what's left at a time, so that nobody has to read 640 titles.
const (
	songWord, songKindWord, songMoodWord = "song", "music", "mood"

	songsShown = 20
	otherSongs = "others"
)

func songChoices() []newGameChoice {
	var kinds, moods []newGameOption
	some := func(all *[]newGameOption, said string) {
		if value := strings.ReplaceAll(strings.ReplaceAll(said, " / ", "-"), " ", "-"); !slices.ContainsFunc(*all, func(o newGameOption) bool { return o.value == value }) {
			*all = append(*all, newGameOption{said, value})
		}
	}
	songs := []newGameOption{}
	for _, p := range music.Pieces {
		some(&kinds, p.Kind)
		for _, mood := range p.Moods {
			some(&moods, mood)
		}
		songs = append(songs, newGameOption{p.Title + ", by " + p.Composer, p.ID})
	}
	narrows := func(word, title, explain string, field func(*newGamePicks) *string, options []newGameOption) newGameChoice {
		slices.SortFunc(options, func(a, b newGameOption) int { return strings.Compare(a.label, b.label) })
		return newGameChoice{word: word, title: title, fold: foldSongs, options: options, narrows: true, explain: explain,
			now: func(p *newGamePicks) string { return *field(p) },
			set: func(p *newGamePicks, v string) error {
				if v != "" && !slices.ContainsFunc(options, func(o newGameOption) bool { return o.value == v }) {
					return errors.New("Choose one from the list.")
				}
				*field(p), p.songPage = v, 0
				return nil
			}}
	}
	return []newGameChoice{
		narrows(songKindWord, "What kind of music to show", "", func(p *newGamePicks) *string { return &p.songKind }, kinds),
		narrows(songMoodWord, "How it should feel", "", func(p *newGamePicks) *string { return &p.songMood }, moods),
		{word: songWord, title: fmt.Sprintf("Songs (up to %d)", simulation.SongsOfYourOwn), fold: foldSongs, many: true, options: songs,
			explain: "The button beside each plays it. You can type song and a title too, whether or not it's shown.",
			now:     func(p *newGamePicks) string { return strings.Join(p.self.Songs, ", ") },
			fits: func(p *newGamePicks, id string) bool {
				return slices.Contains(p.self.Songs, id) || slices.Contains(p.songsShowing(), id)
			},
			set: func(p *newGamePicks, v string) error {
				if v == "" {
					p.self.Songs = nil
					return nil
				}
				if v == otherSongs {
					p.songPage++
					return nil
				}
				piece := music.Find(v)
				if piece == nil {
					return errors.New("There's no piece of that name.")
				}
				if at := slices.Index(p.self.Songs, piece.ID); at >= 0 {
					if p.self.Songs = slices.Delete(slices.Clone(p.self.Songs), at, at+1); len(p.self.Songs) == 0 {
						p.self.Songs = nil
					}
					return nil
				}
				if len(p.self.Songs) >= simulation.SongsOfYourOwn {
					return fmt.Errorf("That's as many as you can start with: %d. Untick one first.", simulation.SongsOfYourOwn)
				}
				p.self.Songs = append(slices.Clone(p.self.Songs), piece.ID)
				return nil
			}},
	}
}

// songsShowing are the pieces on the list now, mixed by the seed.
func (p *newGamePicks) songsShowing() []string {
	key := fmt.Sprint(p.seed, p.songKind, p.songMood, p.songPage)
	if key == p.songKey {
		return p.songShown
	}
	var fit []string
	for _, one := range music.Pieces {
		kind := strings.ReplaceAll(strings.ReplaceAll(one.Kind, " / ", "-"), " ", "-")
		if (p.songKind == "" || kind == p.songKind) && (p.songMood == "" || slices.Contains(one.Moods, p.songMood)) {
			fit = append(fit, one.ID)
		}
	}
	mix := rand.New(rand.NewPCG(uint64(p.seed), 0))
	mix.Shuffle(len(fit), func(i, j int) { fit[i], fit[j] = fit[j], fit[i] })
	p.songKey, p.songShown = key, nil
	for i := range min(songsShown, len(fit)) {
		p.songShown = append(p.songShown, fit[(p.songPage*songsShown+i)%len(fit)])
	}
	return p.songShown
}
