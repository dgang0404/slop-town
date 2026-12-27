// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Five levels of friendship (docs/plans/relationships.md; owner, 27 December
// 2026). They're worked out from what's already kept between two people
// (liking and trust, each from 0 to 10) and what they've been through, never
// stored, so a friendship slips back by itself when they drift apart, quarrel
// or break a trust. It's the lower of how the two feel. Nobody is told a
// level: it shows in what they can talk about and how they stand by one
// another, and on the Creep Sheet.
//
// A family, or a couple, has its years behind it: what a friendship has to
// build up, they've had, and their level goes by how they feel now.
const (
	notFriends = iota
	aFriend
	goodFriend
	closeFriend
	superClose
	closestFriend
)

// friendNeeds is what each level takes, of both of them.
var friendNeeds = [...]struct {
	fond, trust int   // Out of 10.
	seen        int   // Days they've been in one another's company.
	deep        int   // Days of deep talk.
	helped      int   // Times one was there for the other.
	days        int64 // Town days since they first talked deeply.
}{
	aFriend:       {fond: likedLevel},
	goodFriend:    {fond: 5, trust: 1},
	closeFriend:   {fond: 6, trust: trustedLevel, seen: 3},
	superClose:    {fond: 8, trust: 5, seen: 3, deep: 2, helped: 1},
	closestFriend: {fond: 9, trust: 7, seen: 3, deep: 5, helped: 2, days: 14},
}

var friendWords = [...]string{aFriend: "friends with", goodFriend: "good friends with", closeFriend: "close friends with", superClose: "super close with", closestFriend: "closest friends with"}

// friendship is how close two people are, from notFriends to closestFriend.
func (b *Town) friendship(id, other string) int {
	e, o := b.Entities[id], b.Entities[other]
	r, back := e.Bonds[other], o.Bonds[id]
	if id == other || r.Estranged || back.Estranged || r.AtOdds || back.AtOdds || r.Separated || back.Separated || b.distrusts(id, other) || b.distrusts(other, id) {
		return notFriends
	}
	years := e.Partner == other || b.kin(id, other)
	day := townDay(b.now)
	level := notFriends
	for l := aFriend; l <= closestFriend; l++ {
		need := friendNeeds[l]
		if min(e.Affection[other], o.Affection[id]) < need.fond || need.trust > 0 && min(e.Trust[other], o.Trust[id]) < need.trust {
			break
		}
		if !years && (min(e.SeenDays[other], o.SeenDays[id]) < need.seen || min(r.Deep, back.Deep) < need.deep ||
			r.Support+back.Support < need.helped || need.days > 0 && day-max(r.DeepSince, back.DeepSince) < need.days) {
			break
		}
		level = l
	}
	return level
}

// Deeper talk (loops.go). Besides the heart-to-heart, which close friends
// and family have, each level from close friend opens a talk of its own: the
// past, what they're most afraid of, and what they mean to one another. Each
// is the way to the next level, so nobody gets there on small talk.
var deepTalks = map[string]int{"past": closeFriend, "fear": superClose, "mean": closestFriend}

// hasDeepTalks reports whether this town has the words for them: one saved
// before them doesn't, and carries on as it was.
func (b *Town) hasDeepTalks() bool { return b.hasWordList("past_open") }

var deepOwn = map[string][]string{ // The words a deep talk has of its own; the rest it shares with the heart-to-heart.
	"past": {"thing", "own_thing", "open", "share", "share_open", "ask", "ask_open"},
	"fear": {"thing", "own_thing", "open", "share", "share_open", "ask", "ask_open"},
	"mean": {"thing", "own_thing", "open", "share", "share_open", "ask", "ask_open"},
}

func deepListIDs() (ids []string) {
	for _, kind := range []string{"past", "fear", "mean"} {
		for _, part := range deepOwn[kind] {
			ids = append(ids, "words-"+kind+"_"+part)
		}
	}
	return ids
}

// sharedList is the list a deep talk's line comes from: its own, or the
// heart-to-heart's.
func (b *Town) sharedList(list string) string {
	if kind, part, ok := strings.Cut(list, "_"); ok && deepOwn[kind] != nil && !b.hasWordList(list) {
		return "h2h_" + part
	}
	return list
}

// deepKeep is what stays the same through a deep talk: what each of them
// has to tell. What someone fears stays the same from one day to the next.
func (b *Town) deepKeep(kind, id, other string, keep map[string]string) {
	for part, who := range map[string]string{"_thing": id, "_own_thing": other} {
		key := kind + "/" + who
		if kind != "fear" {
			key = b.loopKey(kind, id, other) + part
		}
		if b.hasWordList(kind + part) {
			keep[kind+part] = b.pickWord(kind+part, key)
		}
	}
}

// wentDeep is a talk that went deep: both trust the other a little more, and
// it counts toward being closer, a day at most once.
func (b *Town) wentDeep(id, other string) {
	if day := townDay(b.now); b.hasDeepTalks() && b.Entities[id].Bonds[other].DeepDay != day {
		for _, p := range [][2]string{{id, other}, {other, id}} {
			b.changeBond(p[0], p[1], func(r *Bond) {
				if r.Deep == 0 {
					r.DeepSince = day
				}
				r.Deep, r.DeepDay = min(r.Deep+1, deepCounted), day
			})
			b.trustMore(p[0], p[1])
		}
	}
}

const deepCounted = 99 // Days of deep talk kept count of.

// friendsOf is who someone is friends with and how close, for the Creep
// Sheet and developer tools, the closest first.
func (b *Town) friendsOf(id string) (out []string) {
	for level := closestFriend; level > notFriends; level-- {
		for _, other := range b.sortedActors() {
			if other != id && b.friendship(id, other) == level {
				out = append(out, friendWords[level]+" "+b.theName(other))
			}
		}
	}
	return out
}
