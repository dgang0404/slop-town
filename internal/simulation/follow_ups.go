// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Follow-ups that run for days (docs/plans/rich-talk.md, step 3). Asked about
// someone, a listener who doesn't know, or keeps it back, leaves the asker
// with a question in mind: a follow-up, kept by the asker, with whom and about
// whom. Each person keeps one in mind at their own pace, a day for some, a
// week for others (owner's answer, 22 December 2026), and it ends one of three
// ways:
//   - well: on a later day the asker asks again ("Did you ever hear any more
//     about Kai?") and is told, or the listener, having learned something
//     since, comes back with it unasked ("You asked me about Kai. I saw Kai
//     catch a bug.");
//   - badly: asked again on a later day, they keep it back a second time;
//   - or it fades, when either one's pace has run out.
//
// The same rules hold for everyone: the player asks and is answered as
// anyone is, and townsfolk who ask carry their questions the same way.
// Someone keeps at most followUpsMost in mind; a new one pushes out the
// oldest.

// FollowUp is a question someone has in mind to come back to.
type FollowUp struct {
	With, About string
	Kind        string // followUnknown: they didn't know; followKept: they kept it back.
	Since       int64  // The tick it was asked.
}

const (
	followUnknown = "unknown"
	followKept    = "kept"
	followUpsMost = 3 // Questions someone keeps in mind at once.
	followBack    = "follow-back/"
)

var followUpDays = seededNumber{"follow-up days", 1, 7} // How many town days someone keeps a question in mind.

var followUpIDs = []string{"words-ask_again", "words-follow_back", "words-follow_thanks"}

// followUpLive reports whether someone still has this one in mind today.
func (b *Town) followUpLive(id string, f FollowUp) bool {
	return townDay(b.now)-townDay(f.Since) <= int64(b.numberOf(id, followUpDays))
}

// followUp is the asker's live question for this listener about this person,
// asked on an earlier day, or nil.
func (b *Town) followUp(asker, with, about string) *FollowUp {
	for i, f := range b.Entities[asker].FollowUps {
		if f.With == with && f.About == about && townDay(f.Since) < townDay(b.now) && b.followUpLive(asker, f) && b.followUpLive(with, f) {
			return &b.Entities[asker].FollowUps[i]
		}
	}
	return nil
}

// keepFollowUp is the asker, answered or not, keeping or ending a question.
// Told, it ends well. Not told, it's a question in mind; not told when
// asking again on a later day, it ends badly.
func (b *Town) keepFollowUp(e *SpatialEntity, asker, with, about string, x Exchange) {
	again := b.followUp(asker, with, about) != nil
	e.FollowUps = slices.DeleteFunc(slices.Clone(e.FollowUps), func(f FollowUp) bool {
		return f.With == with && f.About == about || !b.followUpLive(asker, f)
	})
	if x.ReplySource != 0 || again {
		return
	}
	kind := followKept
	if b.knowsNothingOf(with, about) {
		kind = followUnknown
	}
	e.FollowUps = append(e.FollowUps, FollowUp{With: with, About: about, Kind: kind, Since: b.now})
	if len(e.FollowUps) > followUpsMost {
		e.FollowUps = e.FollowUps[len(e.FollowUps)-followUpsMost:]
	}
}

// knowsNothingOf reports whether someone has nothing to tell of a person.
func (b *Town) knowsNothingOf(id, about string) bool {
	said, _ := b.toldOf(id, "", about, -1)
	return said == ""
}

// toldOf is what someone would tell of a person, from notes made after a
// tick: the most telling, else the freshest.
func (b *Town) toldOf(id, to, about string, after int64) (string, uint64) {
	entries := b.Notebooks[id]
	words, source := "", uint64(0)
	for i := len(entries) - 1; i >= 0 && entries[i].Tick > after; i-- {
		e := entries[i]
		if b.noteAbout(e) != about {
			continue
		}
		line, said := b.memoryLine(e, id, to)
		if said == "" {
			continue
		}
		telling := e.Expression != "" || e.Condition != "" || e.Strength > 0 || e.Reported != 0
		if words == "" || telling {
			words, source = said, line.Source
		}
		if telling {
			break
		}
	}
	return words, source
}

// askAgainWords are the words of a question asked again on a later day.
func (b *Town) askAgainWords(asker, about string) string {
	said := "Did you ever hear any more about {name}?"
	if b.hasWordList("ask_again") {
		said = b.fillSlots("{~ask_again}", "follow/again/"+asker+"/"+strconv.FormatInt(b.now, 10))
	}
	return strings.ReplaceAll(said, "{name}", b.Entities[about].Name)
}

// followBackTurn is a townsperson who has learned something since they were
// asked, and didn't know then, coming back with it to the one who asked, if
// they're beside them: once a day at most, readier if outgoing.
func (b *Town) followBackTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.isTownsfolk(id) {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(id, tick) || b.onShift(id) {
		return planned
	}
	for _, other := range b.sortedActors() {
		if other == id || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || !b.Entities[other].aware() || b.Entities[other].HeldUntil > 0 {
			continue
		}
		for _, f := range b.Entities[other].FollowUps {
			if f.With != id || f.Kind != followUnknown || townDay(f.Since) >= townDay(tick) || !b.followUpLive(id, f) || !b.followUpLive(other, f) {
				continue
			}
			said, source := b.toldOf(id, other, f.About, f.Since)
			if said == "" || !b.chance("follow/back/"+id+"/"+other, uint64(townDay(tick)), noticeOutOf, int64(max(e.Outgoing, 2))) {
				continue
			}
			name := b.Entities[f.About].Name
			open := "You asked me about {name}."
			if b.hasWordList("follow_back") {
				open = b.fillSlots("{~follow_back}", "follow/back/words/"+id+"/"+strconv.FormatInt(tick, 10))
			}
			x := Exchange{Statement: SpeechLine{Intent: "personal", Topic: followBack + f.About, Tone: "plain"},
				Words: strings.ReplaceAll(open, "{name}", name) + " " + said, SpeakerSource: source}
			if other != b.playerID() {
				x.Reply = "Thanks for telling me."
				if b.hasWordList("follow_thanks") {
					x.Reply = b.fillSlots("{~follow_thanks}", "follow/thanks/"+other+"/"+strconv.FormatInt(tick, 10))
				}
			}
			return b.socialEffect(id, other, x)
		}
	}
	return planned
}

// settleFollowUps ends a follow-up well, once what was asked has been told:
// an answer to the asker, or the listener coming back with it.
func (b *Town) settleFollowUps(event Event) {
	x := event.Payload.Dialogue
	asker, with, about := "", "", ""
	switch {
	case x.ReplySource != 0 && x.Statement.Intent == AskAboutIntent:
		asker, with, about = event.ActorID, event.Payload.Target, x.Statement.Topic
	case x.SpeakerSource != 0 && strings.HasPrefix(x.Statement.Topic, followBack):
		asker, with, about = event.Payload.Target, event.ActorID, strings.TrimPrefix(x.Statement.Topic, followBack)
	default:
		return
	}
	e, ok := b.Entities[asker]
	if !ok || len(e.FollowUps) == 0 {
		return
	}
	e.FollowUps = slices.DeleteFunc(slices.Clone(e.FollowUps), func(f FollowUp) bool { return f.With == with && f.About == about })
	b.Entities[asker] = e
}

func validFollowUps(b *Town, id string, list []FollowUp) error {
	if len(list) > followUpsMost {
		return fmt.Errorf("too many follow-ups kept by %q", id)
	}
	for _, f := range list {
		if _, ok := b.Entities[f.With]; !ok || f.With == id || b.Entities[f.About].Kind != Actor || f.Kind != followUnknown && f.Kind != followKept || f.Since < 0 {
			return fmt.Errorf("invalid follow-up kept by %q", id)
		}
	}
	return nil
}
