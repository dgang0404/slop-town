// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Charm (docs/plans/stats.md, the owner's decisions of 30 November 2026).
// The third stat, a hidden level from 1 to 10 for every character, the same
// for residents and the player. Warm, a trait, already makes someone liked
// sooner; charm is a skill with people, and opens its own moments:
//   - Smoothing things over. From charm 6, “I'm sorry if I upset you.” can be
//     said to someone whose jaw is visibly set, and eases their irritation a step.
//   - A good first impression. From charm 7, whoever you introduce yourself
//     to likes you a step from the start.
//
// It grows with friendly conversation: a greeting, offering help, asking what's
// on someone's mind or apologising is a session of practice, at most one an
// hour on town time, by the rule strength and intellect use.
// Persuading people waits for something to persuade them of.
const (
	charmVersion       = 67
	maxCharm           = 10
	smoothingLevel     = 6 // From here, an apology eases irritation.
	firstImpressionLvl = 7 // From here, an introduction makes a friend a step sooner.
	apologyIntent      = "apologize"
)

// ApologyLine smooths things over with someone who's irritated.
var ApologyLine = SpeechLine{Topic: "apology", Intent: apologyIntent, Tone: "warm"}

const apologyWords = "I'm sorry if I upset you."

// friendlyIntents are the lines that count as practice at charm.
var friendlyIntents = map[string]bool{"greet": true, helpIntent: true, mindIntent: true, apologyIntent: true, consoleIntent: true}

// startingCharm is where the player starts on each level.
func startingCharm(difficulty string) int {
	switch LevelName(difficulty) {
	case Easy:
		return 6
	case Hard:
		return 4
	case SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return 3
	}
	return 5
}

// giveCharm sets everyone's starting charm in a new town.
func (b *Bakery) giveCharm() {
	if b.ContentVersion < charmVersion {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		switch id {
		case b.playerID():
			e.Charm = startingCharm(b.Difficulty)
		case prefix + "porter":
			e.Charm = 4 + int(seededSample(b.Seed, "charm/"+id, 0)%5) // Their rounds are spent with people: 4 to 8.
		default:
			e.Charm = 2 + int(seededSample(b.Seed, "charm/"+id, 0)%7) // 2 to 8.
		}
		b.Entities[id] = e
	}
}

func (b *Bakery) charmAtLeast(id string, level int) bool {
	return b.ContentVersion >= charmVersion && b.Entities[id].Charm >= level
}

// canApologize reports whether the speaker can smooth things over with the
// listener: charming enough, and the listener's irritation shows.
func (b *Bakery) canApologize(view Observation, listener string) bool {
	if b.ContentVersion >= facesVersion {
		kind := b.expressionKindFor(listener, setJaw)
		return b.charmAtLeast(view.ObserverID, smoothingLevel) && b.Entities[listener].Irritated > 0 &&
			kind != "" && kind == b.visibleFaceKind(listener, b.Entities[listener])
	}
	return b.charmAtLeast(view.ObserverID, smoothingLevel) && b.Entities[listener].Irritated > 0 && b.sceneExpression(listener, b.Entities[listener]) != ""
}

// smoothOver eases the listener's irritation a step after an apology.
func (b *Bakery) smoothOver(event Event) {
	if !event.Payload.Dialogue.Smoothed {
		return
	}
	id := event.Payload.Target
	e := b.Entities[id]
	if e.Irritated > 0 {
		if e.Irritated--; e.Irritated == 0 {
			e.IrritatedFade = 0
		}
		b.Entities[id] = e
	}
}

// firstImpression lets a charming person be liked a step from their introduction.
func (b *Bakery) firstImpression(event Event, firstMeeting bool) {
	if firstMeeting && b.charmAtLeast(event.ActorID, firstImpressionLvl) {
		b.warmTo(event.Payload.Target, event.ActorID)
	}
}

// practiseCharm counts a friendly line as practice.
func (b *Bakery) practiseCharm(e *SpatialEntity, line SpeechLine) {
	if b.ContentVersion >= charmVersion && friendlyIntents[line.Intent] {
		b.practice(&e.Charm, &e.CharmPractice, &e.CharmTick, maxCharm, b.now)
	}
}

// CharmOf is a character's charm, for developer tools.
func (b *Bakery) CharmOf(id string) int { return b.Entities[id].Charm }

func (b *Bakery) validCharm(id string, e SpatialEntity) error {
	if e.Charm == 0 && e.CharmPractice == 0 && e.CharmTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.Charm < 1 || e.Charm > maxCharm || e.CharmPractice < 0 || e.CharmPractice >= b.sessionsFor(e.Charm) ||
		e.CharmTick < 0 || (e.CharmTick != 0 && !b.MinuteClock) {
		return fmt.Errorf("invalid charm for %q", id)
	}
	return nil
}
