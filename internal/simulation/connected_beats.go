// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Everyday exchanges, step four: connected beats (owner decision,
// 8 December 2026). From connectedBeatsVersion:
//   - Walking up to someone who can see you coming, they look up: “The
//     porter looks up as you come.”, or, knowing you, “… and sees it's you.”.
//   - Walking away from someone you were just talking with who is on shift,
//     they go back to work (told by the terminal, which asks BackToWork).
//   - Going into a building doesn't list again what stayed where it was in
//     the place you left (the terminal asks ConnectsBeats).
const connectedBeatsVersion = 219

var connectedBeatsPhraseIDs = []string{"narr-looks-up", "narr-looks-up-known", "narr-back-to-work"}

// ConnectsBeats reports whether the terminal tells an exchange's small beats.
func (b *Town) ConnectsBeats() bool {
	return b != nil && b.ContentVersion >= connectedBeatsVersion
}

// looksUpMessage is the person reached noticing the walker arrive, if they can see them.
func (b *Town) looksUpMessage(scope Scope, walker, reached string) string {
	e := b.Entities[reached]
	if !b.ConnectsBeats() || e.Kind != Actor || !e.aware() || reached == walker {
		return ""
	}
	view, err := b.Observe(scope, reached)
	if err != nil || !view.hasTarget(walker) {
		return ""
	}
	vars := map[string]string{"name": b.theName(reached)}
	if b.recognizes(reached, walker) {
		return capitalized(b.fillPhrase("narr-looks-up-known", vars["name"]+" looks up and sees it's you.", vars))
	}
	return capitalized(b.fillPhrase("narr-looks-up", vars["name"]+" looks up as you come.", vars))
}

// noteTalk remembers who someone last said something to, and when.
func (b *Town) noteTalk(event Event) {
	if !b.ConnectsBeats() || event.Payload.Target == "" {
		return
	}
	e := b.Entities[event.ActorID]
	e.TalkedTo, e.TalkedAt = event.Payload.Target, event.Tick
	b.Entities[event.ActorID] = e
}

func (b *Town) validTalk(id string, e SpatialEntity) error {
	if e.TalkedTo == "" && e.TalkedAt == 0 {
		return nil
	}
	if b.ContentVersion < connectedBeatsVersion || e.Kind != Actor || b.Entities[e.TalkedTo].Kind != Actor || e.TalkedTo == id || e.TalkedAt < 0 {
		return fmt.Errorf("invalid last talk for %q", id)
	}
	return nil
}

// backToWork is how someone the actor was talking with on the turn before
// is told going back to work, as the actor moves on: only if the actor
// moved, can still see them, and they're on shift.
func (b *Town) backToWork(scope Scope, actorID string, before *Town, tick int64) string {
	was := before.Entities[actorID]
	if !b.ConnectsBeats() || was.TalkedTo == "" || was.TalkedAt != tick-1 || b.Entities[actorID].Placement.Cell == was.Placement.Cell {
		return ""
	}
	if b.Entities[actorID].TalkedAt == tick {
		return "" // Still talking.
	}
	saved := b.now
	b.now = tick // On shift at this turn's time.
	defer func() { b.now = saved }()
	view, err := b.Observe(scope, actorID)
	if err != nil || !view.hasTarget(was.TalkedTo) || !b.onShift(was.TalkedTo) {
		return ""
	}
	name := b.theName(was.TalkedTo)
	return capitalized(b.fillPhrase("narr-back-to-work", name+" goes back to work.", map[string]string{"name": name}))
}

// From quietWalkVersion, a walk doesn't list again what stayed where it was
// just because the walker moved: the open cupboard's contents, seen before,
// aren't retold at each step toward the bakery.
const quietWalkVersion = 223

// QuietWalks reports whether things that didn't move are left untold as the
// player walks past them.
func (b *Town) QuietWalks() bool {
	return b != nil && b.ContentVersion >= quietWalkVersion
}
