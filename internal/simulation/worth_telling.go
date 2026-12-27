// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Worth telling (owner, 22 December 2026, playtest: "everything people say to
// each other about other people are the most trivial things, like I saw this
// person sit down; it needs to be like seeing someone do a hobby or get a bug
// at least"). News offered unasked, by townsfolk to each other and by the
// player under Tell, has to be worth telling: a hobby, a bug caught, a show or a game, a
// feeling on a face, how someone said they were (unless fine), a fall, a fight, a kindness,
// an arrest, the dead, someone hiding, and what someone else told of such
// things. Sitting down, opening a door, walking off, taking and putting
// things aren't. The same rule holds for everyone. Asked directly, about a
// person or a time, people still answer with the small things, so a
// mystery's clues still come out (accounts.go, readable.go, talk_topics.go).

// worthTelling reports whether a note is news to offer unasked.
func (b *Town) worthTelling(e NotebookEntry) bool {
	if e.Reported != 0 {
		if sight, ok := b.reportedObservation(e); ok {
			return b.worthTelling(sight)
		}
		_, ok := b.overheardReport(e)
		return ok // Who said what to whom is news.
	}
	if e.Expression != "" || e.Condition != "" && e.Condition != doingFine { // “They said they felt fine” isn't news.
		return true
	}
	if performKind(e.Action) != "" || sharedGame(e.Action) || e.Action.Hobby() != "" {
		return true
	}
	if outingSight(e.Action) {
		return true // outing_news.go
	}
	if crimeSight(e.Action) {
		return true // crime_talk.go
	}
	switch e.Action {
	case SightFall, SightKindness, SightAttack, SightArrest, SightCarried, SightBurial, SightBody, ActionHide, SightBugCatch, SightCabinetBest:
		return true
	}
	return false
}

// newsSighting is a note of the owner's own that could be told as news.
func newsSighting(e NotebookEntry) bool {
	return e.Reported == 0 && !e.rumorNote() && !e.Aside && !e.Joined && !e.Bridged && !e.Fragment && !e.Murmur && e.Action != ActionListen
}

// hasNewsWorthTelling is whether the owner saw anything worth telling the
// asker, other than what the asker did themselves. Asked for news, they tell
// that before someone sitting down or out and about (owner, 25 December
// 2026: "would a real person say this, about this, here?").
func (b *Town) hasNewsWorthTelling(owner, asker string) bool {
	return slices.ContainsFunc(b.Notebooks[owner], func(e NotebookEntry) bool {
		return newsSighting(e) && e.Subject != asker && e.Target != asker && b.worthTelling(e)
	})
}
