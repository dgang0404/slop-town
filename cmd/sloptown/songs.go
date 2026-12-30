// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/music"
	"github.com/dgang0404/slop-town/internal/simulation"
)

// Your own songs (docs/plans/sound.md). Music plays at its own speed over whatever
// the player's doing, by hand or in a planned day, and never holds the town up. The
// town can get to the end of a piece first: then the page plays the rest of it.

// townSongs are the pieces there are, as the town takes them.
var townSongs = func() []simulation.Song {
	out := make([]simulation.Song, len(music.Pieces))
	for i, p := range music.Pieces {
		out[i] = simulation.Song{ID: p.ID, Title: p.Title, Composer: p.Composer, Minutes: int64((p.Lasts() + time.Minute - 1) / time.Minute)}
		if alone := p.Alone(); len(alone) > 0 {
			out[i].For, out[i].Hard = strings.Join(alone, " "), p.Hard()
		} else if together := p.Together(); together != nil {
			parts := make([]string, len(together))
			for j, on := range together {
				parts[j] = strings.Join(on, " ")
			}
			out[i].Parts, out[i].Hard = strings.Join(parts, "|"), p.Hard()
		}
	}
	return out
}()

// songsHeard is the music last told of.
type songsHeard struct {
	heard []simulation.HeardSong
	since map[string]time.Time // When each piece was first heard, by where it plays.
	now   func() time.Time
}

func newSongsHeard() *songsHeard { return &songsHeard{since: map[string]time.Time{}, now: time.Now} }

// musicNow is what's heard from where the player is.
func (s townSession) musicNow() []simulation.HeardSong {
	town := sessionTown(s)
	if s.songs == nil || town == nil || !town.MusicAbout() {
		return nil
	}
	scene, err := s.observe()
	if err != nil {
		return nil
	}
	return scene.Music
}

// tellMusic says when somebody else's music comes within hearing, and when a piece
// has played to its end.
func (s townSession) tellMusic(out io.Writer, heard []simulation.HeardSong) {
	if s.songs == nil {
		return
	}
	was := s.songs.heard
	s.songs.heard = heard
	on := func(h simulation.HeardSong) int {
		return slices.IndexFunc(was, func(o simulation.HeardSong) bool { return o.Ref == h.Ref && o.ID == h.ID && (h.Over || !o.Over) })
	}
	for _, h := range heard {
		i := on(h)
		if h.Over {
			if i >= 0 && !was[i].Over && !s.aloud() && !h.Yours { // Aloud, the page is still playing it, or they heard it end.
				fmt.Fprintf(out, "%s comes to its end.\n", h.Title)
			}
			continue
		}
		if i < 0 {
			s.songs.since[h.Ref] = s.songs.now()
			if s.web != nil && !s.aloud() && h.Near == simulation.MusicHere {
				fmt.Fprintln(out, "The sound is off, so the page stays quiet. Type sound on to hear it.")
			}
		}
		if i >= 0 && was[i].Near == h.Near || i < 0 && h.Near == simulation.MusicHere && h.In == 0 {
			continue // Told already, or just put on.
		}
		switch {
		case h.Yours: // Told as it's done.
			continue
		case h.By != "" && h.Sung():
			fmt.Fprintf(out, "%s is singing %s, by %s.\n", capitalized(h.By), h.Title, h.Composer)
			continue
		case h.Sung():
			fmt.Fprintf(out, "You can hear somebody near singing %s.\n", h.Title)
			continue
		case h.By != "":
			with := ""
			if h.With != "" {
				with = ", with " + h.With
			}
			fmt.Fprintf(out, "%s is playing %s, by %s, on the %s%s.\n", capitalized(h.By), h.Title, h.Composer, h.Player, with)
			continue
		case h.PlayedBadly():
			fmt.Fprintf(out, "You can hear somebody near having trouble with %s.\n", h.Title)
			continue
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

// aloud is whether the page plays what's heard.
func (s townSession) aloud() bool { return s.web != nil && readStyle().Sound == "on" }

// stillSounding is whether a piece in this home that's over in the town could still
// be playing on the page.
func (s *songsHeard) stillSounding(source string) bool {
	return source != "" && slices.ContainsFunc(s.heard, func(h simulation.HeardSong) bool {
		return h.Ref == source && h.Over && h.Near > simulation.MusicFaint && s.now().Sub(s.since[h.Ref]) < time.Duration(h.Minutes)*time.Minute
	})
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
	if piece, ok := strings.CutPrefix(line, "play piece "); ok && piece != "" {
		return simulation.ActionPlayPiece, piece, true
	}
	return "", "", false
}

func portableHint(town *simulation.Town) string {
	var names []string
	for _, device := range town.Music.Carried {
		name := "the " + device.Name
		if device.Small {
			name += " (only you hear it)"
		} else {
			name += " (others can hear it)"
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return ""
	}
	return " For music on the move, look for " + strings.Join(names, " or ") + " at the shop that sells music."
}

// songMenu is the songs there are to put on here, or stopping the one that's on, or
// that can still be heard.
func songMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption, sounding bool) []menuChoice {
	if town == nil {
		return nil
	}
	player, holds, songs, on := town.SongsHere(scene)
	var items []menuChoice
	if on != nil || sounding {
		items = append(items, explained("Stop the music", "stop the music", "turns off the "+player))
	}
	for _, s := range songs {
		if on == nil || s.ID != on.ID {
			items = append(items, explained(s.Title, "play song "+s.ID, fmt.Sprintf("%s, about %d %s", s.Composer, s.Minutes, plural(int(s.Minutes), "minute", "minutes"))))
		}
	}
	about := "a " + holds + " of yours on the " + player
	if on != nil {
		about = on.Title + " is playing"
	}
	for i := range items {
		items[i].of = player // Clicked on the map, it opens these.
	}
	for _, p := range town.PiecesHere(scene) { // Played yourself (simulation/playing_music.go).
		note := fmt.Sprintf("%s, about %d %s; %s", p.Composer, p.Minutes, plural(int(p.Minutes), "minute", "minutes"), hardness(p.Hard))
		if p.ByHeart {
			note += "; you know it by heart"
		}
		if p.Parts != "" { // With somebody else (simulation/playing_together.go).
			var ask []menuChoice
			for _, name := range p.Ask {
				ask = append(ask, explained("Ask "+name, "ask "+name+" to play "+p.ID, "they have something here to play it on"))
			}
			if len(ask) > 0 {
				item := opens("Ask somebody to play "+p.Title+" with you", fmt.Sprintf("%s, %d parts; %s", p.Composer, 1+strings.Count(p.Parts, "|"), hardness(p.Hard)), ask)
				item.of = p.On
				items = append(items, item)
			}
			if len(p.Ready) == 0 {
				continue
			}
			note += "; " + joinAnd(p.Ready) + " " + plural(len(p.Ready), "is", "are") + " ready"
		}
		item := explained("Play "+p.Title+" on the "+p.On, "play piece "+p.ID, note)
		item.of = p.On
		items = append(items, item)
		if player == "" {
			about = "play the " + p.On
		}
	}
	items = append(items, singMenu(scene, town)...)
	var asked []string
	for _, o := range options {
		if o.Action == simulation.ActionMeetPlay && !slices.Contains(asked, o.Args.Target) {
			asked = append(asked, o.Args.Target)
			items = append(items, meetMenu(scene, options, o.Args.Target)...)
		}
	}
	items = append(items, bandsMenu(scene, options)...)
	items = append(items, passesMenu(scene, options)...)
	items = append(items, ordersMenu(scene, town)...)
	if own, away := town.OwnSongPlayer(scene); away { // Listed wherever you are, so it's found.
		items = append(items, explained("Go home to your music", "go home", "your songs are by the "+own+" there."+portableHint(town)))
		if len(items) == 1 {
			about = "yours is at home, on the " + own
		}
	}
	if len(items) == 0 {
		return nil
	}
	if about == "a  of yours on the " && player == "" {
		about = "sing, or play with somebody"
	}
	return []menuChoice{opens("Music", about, items)}
}

// meetMenu is agreeing a time to play with somebody, by the piece, when and where
// (simulation/meet_to_play.go): with the one named, or whoever the options are for.
func meetMenu(scene simulation.Scene, options []simulation.ActionOption, name string) []menuChoice {
	var times []menuChoice
	who := name
	for _, o := range options {
		if o.Action != simulation.ActionMeetPlay || name != "" && o.Args.Target != name {
			continue
		}
		who = o.Args.Target
		title := o.Args.Body
		if i := slices.IndexFunc(townSongs, func(s simulation.Song) bool { return s.ID == title }); i >= 0 {
			title = townSongs[i].Title
		}
		where := "where you are now"
		if o.Args.Place == "home" {
			where = "at your home"
		}
		times = append(times, explained(title+", "+o.Args.Until, sceneCommand(o, scene), where))
	}
	if len(times) == 0 {
		return nil
	}
	return []menuChoice{opens("Agree a time to play with "+who, "they bring their instrument", times)}
}

// bandCommand is what's typed to do it (simulation/bands.go).
func bandCommand(a simulation.ActionArgs) string {
	switch a.Stream {
	case "start":
		return "start a band with " + a.Target + " called " + a.Body
	case "ask":
		return "ask " + a.Target + " to join the band"
	case "out":
		return "tell " + a.Target + " to leave the band"
	case "stand":
		return "take the bandstand"
	case "accept":
		return "play the dance"
	case "decline":
		return "turn down the dance"
	case "gig":
		return "ask " + a.Target + " for a gig"
	case "rename":
		return "name the band " + a.Body
	}
	return "leave the band"
}

// bandMenu is what there is to do about a band with somebody near: the one named, or
// whoever the options are for.
func bandMenu(scene simulation.Scene, options []simulation.ActionOption, name string) (items []menuChoice) {
	var names []menuChoice
	who := name
	for _, o := range options {
		if o.Action != simulation.ActionBand || o.Args.Target == "" || name != "" && o.Args.Target != name {
			continue
		}
		who = o.Args.Target
		command := sceneCommand(o, scene)
		switch o.Args.Stream {
		case "start":
			names = append(names, explained("Call it "+o.Args.Body, command, "they'll say yes or no"))
		case "ask":
			items = append(items, explained("Ask "+who+" to join the band", command, "they'll say yes or no"))
		case "gig":
			items = append(items, explained("Ask "+who+" for a gig", command, "an evening for your band here, for a fee and tips"))
		case "out":
			items = append(items, explained("Tell "+who+" to leave the band", command, "they'll mind"))
		}
	}
	if len(names) > 0 {
		names = append(names, menuChoice{label: "A name of your own…" + noteMark + "you type it", value: "start a band with " + who + " called ", ask: "The band's name"})
		items = append(items, opens("Start a band with "+who, "you've played together a few times", names))
	}
	return items
}

// bandsMenu is everything about bands from where you stand, for Music.
func bandsMenu(scene simulation.Scene, options []simulation.ActionOption) (items []menuChoice) {
	var asked []string
	for _, o := range options {
		if o.Action == simulation.ActionBand && o.Args.Target != "" && !slices.Contains(asked, o.Args.Target) {
			asked = append(asked, o.Args.Target)
			items = append(items, bandMenu(scene, options, o.Args.Target)...)
		}
		if o.Action == simulation.ActionBand {
			switch o.Args.Stream {
			case "stand":
				items = append(items, explained("Take the bandstand", "take the bandstand", "the next free Sunday afternoon; no fee, but a lot of people hear you"))
			case "accept":
				items = append(items, explained("Play the hall's dance", "play the dance", "they've asked your band, for a fee and tips"))
			case "decline":
				items = append(items, explained("Turn down the hall's dance", "turn down the dance", "they'll ask somebody else another week"))
			}
		}
		if o.Action == simulation.ActionBand && o.Args.Stream == "leave" {
			items = append(items, menuChoice{label: "A new name for the band…" + noteMark + "you type it", value: "name the band ", ask: "The band's name"},
				menuChoice{label: "Leave the band" + noteMark + "they carry on without you, if there are enough of them", value: "leave the band", sure: "Leave the band?"})
		}
	}
	return items
}

// musicCommand is what's typed to do it (simulation/music_passed.go).
func musicCommand(a simulation.ActionArgs) string {
	piece := a.Body
	if i := slices.IndexFunc(townSongs, func(s simulation.Song) bool { return s.ID == piece }); i >= 0 {
		piece = townSongs[i].Title
	}
	kind := "the music for "
	if a.Place == "record" {
		kind = "the record of "
	}
	switch a.Stream {
	case "give", "lend":
		return a.Stream + " " + kind + piece + " to " + a.Target
	case "borrow":
		return "borrow the music for " + piece + " from " + a.Target
	case "back":
		return "return the music for " + piece + " to " + a.Target
	case "remind":
		return "ask for " + kind + piece + " back from " + a.Target
	case "order":
		return "order " + kind + piece
	case "yes":
		return "lend them the music"
	}
	return "keep the music"
}

// singMenu is what there is to sing, anywhere, or leaving off (simulation/singing.go).
func singMenu(scene simulation.Scene, town *simulation.Town) (items []menuChoice) {
	tunes, with, now := town.TunesToSing(scene)
	if now != "" {
		items = append(items, explained("Stop singing", "stop singing", "you're singing "+now))
	}
	for _, name := range with {
		items = append(items, explained("Sing along with "+name, "sing along with "+name, "to what they're playing"))
	}
	if len(tunes) == 0 {
		return items
	}
	sing := []menuChoice{explained("Anything", "sing", "whatever comes to you")}
	for _, s := range tunes {
		sing = append(sing, explained(s.Title, "sing "+s.ID, fmt.Sprintf("%s, about %d %s", s.Composer, s.Minutes, plural(int(s.Minutes), "minute", "minutes"))))
	}
	return append(items, opens("Sing", "you carry on with what you're doing, and people near hear you", sing))
}

// ordersMenu is every piece the shop could send for, by who wrote it, and what's new
// in (simulation/music_orders.go).
func ordersMenu(scene simulation.Scene, town *simulation.Town) []menuChoice {
	pieces, holds, fresh := town.MusicToOrder(scene)
	if len(pieces) == 0 {
		return nil
	}
	by := map[string][]menuChoice{}
	for _, p := range pieces {
		command, note := "order the music for "+p.ID, "to play, "+hardness(p.Hard)+"; "+p.Price
		if p.Record {
			command, note = "order the record of "+p.ID, "a "+holds+" to listen to; "+p.Price
		}
		by[p.Composer] = append(by[p.Composer], explained(p.Title, command, note))
	}
	items := []menuChoice{{label: "Say which piece…" + noteMark + "you type its name", value: "order the music for ", ask: "The piece, to play"},
		{label: "Say which piece, to listen to…" + noteMark + "you type its name", value: "order the record of ", ask: "The piece, to listen to"}}
	for _, who := range slices.Sorted(maps.Keys(by)) {
		items = append(items, opens(who, fmt.Sprintf("%d %s", len(by[who]), plural(len(by[who]), "piece", "pieces")), by[who]))
	}
	note := "you pay now, and it comes in a few days"
	if len(fresh) > 0 {
		note += "; new on the shelf: " + joinAnd(fresh)
	}
	return []menuChoice{opens("Order some music", note, items)}
}

// passMenu is what music there is to give, lend, borrow or return with somebody near:
// the one named, or whoever the options are for.
func passMenu(scene simulation.Scene, options []simulation.ActionOption, name string) (items []menuChoice) {
	who := name
	lists := map[string][]menuChoice{}
	for _, o := range options {
		if o.Action != simulation.ActionMusic || o.Args.Target == "" || name != "" && o.Args.Target != name {
			continue
		}
		who = o.Args.Target
		command, title, note := sceneCommand(o, scene), o.Args.Body, "the music, to play"
		if i := slices.IndexFunc(townSongs, func(s simulation.Song) bool { return s.ID == title }); i >= 0 {
			title = townSongs[i].Title
		}
		if o.Args.Place == "record" {
			note = "your own, to listen to"
		}
		switch o.Args.Stream {
		case "back":
			items = append(items, explained("Give back "+title, command, "it's theirs"))
		case "remind":
			items = append(items, explained("Ask for "+title+" back", command, "they'll bring it round tomorrow"))
		default:
			lists[o.Args.Stream] = append(lists[o.Args.Stream], explained(title, command, note))
		}
	}
	for _, l := range []struct{ do, label, note string }{
		{"give", "Give " + who + " some music", "theirs to keep"},
		{"lend", "Lend " + who + " some music", "you're without it until they bring it back"},
		{"borrow", "Borrow music from " + who, "they'll say yes or no, and want it back in a few days"},
	} {
		if len(lists[l.do]) > 0 {
			items = append(items, opens(l.label, l.note, lists[l.do]))
		}
	}
	return items
}

// passesMenu is the same for everybody near, and for whoever's asking you.
func passesMenu(scene simulation.Scene, options []simulation.ActionOption) (items []menuChoice) {
	var asked []string
	for _, o := range options {
		if o.Action != simulation.ActionMusic {
			continue
		}
		switch {
		case o.Args.Stream == "yes":
			items = append(items, explained("Lend them the music", "lend them the music", "they'll bring it back in a few days, mostly"))
		case o.Args.Stream == "no":
			items = append(items, explained("Keep the music", "keep the music", "not this time"))
		case !slices.Contains(asked, o.Args.Target):
			asked = append(asked, o.Args.Target)
			items = append(items, passMenu(scene, options, o.Args.Target)...)
		}
	}
	return items
}

// hardness is how hard a piece is to play, in a word.
func hardness(hard int) string {
	switch {
	case hard <= 2:
		return "easy"
	case hard <= 5:
		return "not too hard"
	case hard <= 8:
		return "hard"
	}
	return "very hard"
}

// musicSays answers "music": what there is to play here, and what to type for it.
func (s townSession) musicSays() string {
	town := sessionTown(s)
	scene, err := s.observe()
	if town == nil || err != nil {
		return "There's no music to play here."
	}
	var says []string
	player, _, songs, on := town.SongsHere(scene)
	if on != nil {
		says = append(says, on.Title+" is on. Type stop the music to turn it off.")
	}
	if len(songs) > 0 {
		says = append(says, "Your songs, for the "+player+":")
		for _, song := range songs {
			says = append(says, fmt.Sprintf("  play song %s // %s, by %s", song.ID, song.Title, song.Composer))
		}
	}
	if _, _, singing := town.TunesToSing(scene); singing != "" {
		says = append(says, "Type stop singing to leave off singing "+singing+".")
	}
	if pieces := town.PiecesHere(scene); len(pieces) > 0 {
		says = append(says, "To play yourself:")
		for _, p := range pieces {
			says = append(says, fmt.Sprintf("  play piece %s // %s, by %s, on the %s", p.ID, p.Title, p.Composer, p.On))
		}
	}
	if own, away := town.OwnSongPlayer(scene); away {
		says = append(says, "Your songs are at home, by the "+own+"."+portableHint(town))
	}
	if len(says) == 0 {
		return "There's no music to play here."
	}
	if s.web != nil && !s.aloud() {
		says = append(says, "The sound is off, so the page stays quiet. Type sound on to hear it.")
	}
	return strings.Join(says, "\n")
}

// setSound answers "sound", "sound on" and "sound off": whether the page plays the
// town and its music aloud. It's on until it's turned off.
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
