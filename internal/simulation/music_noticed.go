// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Townsfolk half notice the music (docs/plans/sound.md; the owner's idea, 28 December
// 2026): now and then somebody beside the player, with music on, remarks that time
// goes oddly while it plays, or that there seems to be always music about when the
// player is. Each says it by their nature, once in a while, and nobody explains.

const musicNoticed = "music_noticed" // By whoever says it, its Body what they say.

var (
	musicNotices   = seededNumber{"notices the music", 1, 3} // Out of a hundred, each minute of it.
	musicNoticeGap = seededNumber{"days before they say it again", 5, 12}
)

// musicNatures are the ways of saying it, the first that fits.
var musicNatures = []string{"curious", "prickly", "warm", "settled", "easygoing", "plain"}

var musicNoticeIDs = func() (ids []string) {
	for _, nature := range musicNatures {
		ids = append(ids, "music-notice-"+nature)
	}
	return append(ids, "music-notice-said")
}()

func (b *Town) musicNature(id string) string {
	for i, fits := range []bool{b.curious(id), b.prickly(id), b.warm(id), b.setInWays(id), b.easygoing(id)} {
		if fits {
			return musicNatures[i]
		}
	}
	return "plain"
}

// noticeMusic is the remark, if somebody makes one this minute (changes.go).
func (b *Town) noticeMusic(tick int64) {
	me := b.playerID()
	if me == "" || !b.Entities[me].aware() || !slices.ContainsFunc(b.musicNear(me, tick), func(h HeardSong) bool { return h.Near == MusicHere && !h.Over && !h.Alone }) {
		return
	}
	at, day := b.Entities[me].Placement.Cell, townDay(tick)
	for _, id := range b.idsOfKind(Actor) {
		e := b.Entities[id]
		if id == me || !b.isTownsfolk(id) || !e.aware() || e.HeldUntil > 0 || e.Playing != nil && tick < e.Playing.Until ||
			!b.soundReaches(at, e.Placement.Cell, smallTalkReach) || !b.chance("music/notice/"+id, uint64(tick), 100, int64(b.numberOf(id, musicNotices))) {
			continue
		}
		if last, said := b.MusicNoticed[id]; said && day-last < int64(b.numberOf(id, musicNoticeGap)) {
			continue
		}
		b.MusicNoticed = maps.Clone(b.MusicNoticed)
		if b.MusicNoticed == nil {
			b.MusicNoticed = map[string]int64{}
		}
		b.MusicNoticed[id] = day
		said := b.phrase("music-notice-"+b.musicNature(id), "Funny how time goes with music on.")
		b.note(id, musicNoticed, EventPayload{Target: me, Body: said})
		return // One at a time.
	}
}

// musicNoticedLine is it said to the player.
func (b *Town) musicNoticedLine(viewer string, event Event) string {
	if event.Kind != musicNoticed || event.Payload.Target != viewer {
		return ""
	}
	who := b.theName(event.ActorID)
	return b.fillPhrase("music-notice-said", "“{said}” says {name}.", map[string]string{"said": event.Payload.Body, "name": who, "Name": capitalize(who)})
}

func (b *Town) validMusicNoticed() error {
	for id, day := range b.MusicNoticed {
		if b.Entities[id].Kind != Actor || day < 0 {
			return fmt.Errorf("invalid music remark by %q", id)
		}
	}
	return nil
}
