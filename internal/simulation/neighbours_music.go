// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Other people's music (docs/plans/sound.md, owner, 28 December 2026: "what if
// someone is playing music … then you should hear it"). Some households have
// something on of an evening: which evenings, when and what come from the seed and
// who lives there, and it's only on while one of them's in and awake. Nothing is
// kept of it, so a big town's evenings cost nothing until somebody's near enough to
// listen. The rules of hearing are the player's own machine's (songs.go).

const airsKept = 48 // Pieces the town's homes choose from.

var (
	airsFrom   = seededNumber{"evening music from", 18 * 60, 21 * 60} // Minutes of the day.
	airsInARow = seededNumber{"evening music pieces", 1, 4}
	airsKeen   = seededNumber{"evening music keen", 14, 20} // What a household has to roll on an evening.
)

// learnAirs picks the music there is in town.
func (b *Town) learnAirs(all []Song) {
	var fit []Song
	for _, s := range all {
		if s.Minutes >= 1 && s.Minutes <= seededSong[1] {
			fit = append(fit, s)
		}
	}
	for n := 0; len(b.Airs) < airsKept && len(fit) > 0; n++ {
		i := int(seededSample(b.Seed, "songs/airs", uint64(n)) % uint64(len(fit)))
		b.Airs, fit = append(b.Airs, fit[i]), slices.Delete(fit, i, i+1)
	}
}

// householdSong is what's on in somebody's home now, or was last on this evening, or nil.
func (b *Town) householdSong(h *Home, tick int64) *HeardSong {
	if len(b.Airs) == 0 || !b.MinuteClock || h == b.Home || h.Vacant {
		return nil
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	if minute < int64(airsFrom.least) {
		return nil // Quick, for most of the day.
	}
	since := minute - b.minutesOf(h.FloorID, airsFrom)
	if since < 0 {
		return nil
	}
	if !b.musicalEvening(h, day) {
		return nil
	}
	name, _ := b.songPlayerWords(h)
	song := HeardSong{Player: name, Ref: songPlayerID(h.FloorID), Theirs: true}
	for n := range b.numberOf(h.FloorID, airsInARow) {
		song.Song = b.Airs[seededSample(b.Seed, "songs/evening/"+h.FloorID, uint64(day)*8+uint64(n))%uint64(len(b.Airs))]
		song.In = since
		if since < song.Minutes {
			return &song
		}
		since -= song.Minutes
	}
	song.Over = true // Their last: whoever plays the town quickly hears the rest of it.
	return &song
}

// musicalEvening is whether somebody in and awake there would have music on tonight:
// the outgoing sooner, and whoever's hobby it is soonest.
func (b *Town) musicalEvening(h *Home, day int64) bool {
	who := h.Members
	if len(who) == 0 {
		who = []string{h.Owner}
	}
	return slices.ContainsFunc(who, func(id string) bool {
		e, ok := b.Entities[id]
		if !ok || !e.aware() || b.isChild(id) || b.homeAt(e.Placement.Cell) != h {
			return false
		}
		keen := modifier(e.Outgoing)
		if slices.ContainsFunc(e.Hobbies, func(x Hobby) bool { return x.Kind == "music" }) {
			keen += 4
		}
		return b.check("songs/tonight/"+id, uint64(day), b.numberOf(h.FloorID, airsKeen), keen)
	})
}

// neighboursMusic is the music from other people's homes that carries to somebody at
// a square, who's in a home of somebody's or none, with its door on the street.
func (b *Town) neighboursMusic(at, outside CellPosition, mine *Home, tick int64) (heard []HeardSong) {
	if len(b.Airs) == 0 || mine == nil && !b.outdoors(at) {
		return nil
	}
	for i := range b.Homes {
		h := &b.Homes[i]
		if h != mine && (outside.FloorID != h.Outside.FloorID || manhattanDistance(outside, h.Outside) > musicCarries) {
			continue
		}
		song := b.householdSong(h, tick)
		if song == nil {
			continue
		}
		switch {
		case h != mine:
			song.Near = MusicFaint
		case at.FloorID == h.FloorID:
			song.Near = MusicHere
		default:
			song.Near = MusicNextRoom
		}
		heard = append(heard, *song)
	}
	return heard
}
