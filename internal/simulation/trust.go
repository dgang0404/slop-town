// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Trust is how far one person believes another's word (group-talk-feelings.md
// §1, owner decision 5). Like affection it is one-way and hidden, and the two
// move independently: someone can like a person they don't trust, or trust a
// person they don't especially like. Trust grows when someone's word checks
// out:
//   - They tell you about something you saw or heard yourself, and their
//     account matches what you know.
//   - You ask the witness about something they passed on to you, and the
//     witness confirms it.
//
// From lieVersion a made-up rumor that the witness doesn't confirm costs two
// steps, and trust can go below zero into distrust (lies.go). It doesn't fade,
// and nothing announces it.
const trustedLevel = 3 // From here, the person counts as trusted in the company shift. A placeholder to tune.

// trustMore makes id trust toward's word a step more.
func (b *Bakery) trustMore(id, toward string) {
	e := b.Entities[id]
	if b.ContentVersion < trustVersion || id == toward || e.Kind != Actor || b.Entities[toward].Kind != Actor || e.Trust[toward] >= maxAffection {
		return
	}
	e.Trust = stepUp(e.Trust, toward)
	if e.Trust[toward] == 0 { // Distrust come back to nothing.
		delete(e.Trust, toward)
		if len(e.Trust) == 0 {
			e.Trust = nil
		}
	}
	e.TrustFade = b.renewed(e.TrustFade, e.Trust, toward, b.trustStep())
	b.Entities[id] = e
}

// trusts reports whether id trusts other enough to feel at ease around them.
func (b *Bakery) trusts(id, other string) bool {
	return b.ContentVersion >= trustVersion && id != other && b.Entities[id].Trust[other] >= trustedLevel
}

func (b *Bakery) distrustsSomeoneIn(id string, circle []string) bool {
	for _, other := range circle {
		if b.distrusts(id, other) {
			return true
		}
	}
	return false
}

func (b *Bakery) trustsSomeoneIn(id string, circle []string) bool {
	for _, other := range circle {
		if b.trusts(id, other) {
			return true
		}
	}
	return false
}

// toldFact is the sight or sound a report passes on, if it has one.
func (b *Bakery) toldFact(teller string, x Exchange) (NotebookEntry, bool) {
	told, ok := b.entryAt(teller, x.SpeakerSource)
	if !ok {
		return NotebookEntry{}, false
	}
	if told.Reported == 0 {
		return told, told.isObservation()
	}
	return b.reportedObservation(told)
}

// advanceTrust credits this turn's accounts that checked out.
func (b *Bakery) advanceTrust(events []Event) {
	if b.ContentVersion < trustVersion {
		return
	}
	for _, e := range events {
		if e.Kind != "actors_conversed" {
			continue
		}
		x := e.Payload.Dialogue
		b.namedWitnessHears(e)
		switch x.Statement.Intent {
		case correctIntent:
			b.correctionTrust(e)
		case confrontIntent:
			b.confrontTrust(e)
		case "share", "relay":
			// The listener saw or heard it too, so the account matches.
			fact, ok := b.toldFact(e.ActorID, x)
			if !ok {
				continue
			}
			if own, ok := b.firsthandAt(e.Payload.Target, fact.SourceSequence); ok && own.isObservation() {
				b.trustMore(e.Payload.Target, e.ActorID)
			}
		case "ask_witness":
			account, ok := b.entryAt(e.ActorID, x.Statement.Source)
			if !ok {
				continue
			}
			if account.Witness != "" && x.ReplySource == 0 {
				// The witness didn't see it: the rumor was made up.
				b.trustLess(e.ActorID, rumorTeller(account), b.lieCost(e.ActorID, account.From))
				b.witnessFindsOut(e.Payload.Target, account)
				continue
			}
			// The witness confirmed what the teller passed on.
			if x.ReplySource == 0 {
				continue
			}
			if account.Witness != "" {
				b.trustMore(e.ActorID, rumorTeller(account))
			} else if account.Reported != 0 {
				b.trustMore(e.ActorID, account.Subject)
			}
		}
	}
}

func (b *Bakery) validTrust(id string, e SpatialEntity) bool {
	if b.ContentVersion >= lieVersion {
		// Distrust is trust below zero.
		positive := map[string]int{}
		for other, level := range e.Trust {
			if level < 0 {
				level = -level
			}
			positive[other] = level
		}
		if e.Trust == nil {
			positive = nil
		}
		return b.validLevels(id, e, positive, trustVersion)
	}
	return b.validLevels(id, e, e.Trust, trustVersion)
}

// trustLess lowers id's trust in toward by steps, into distrust if need be.
func (b *Bakery) trustLess(id, toward string, steps int) {
	e := b.Entities[id]
	if b.ContentVersion < lieVersion || id == toward || e.Kind != Actor || b.Entities[toward].Kind != Actor {
		return
	}
	next := maps.Clone(e.Trust)
	if next == nil {
		next = map[string]int{}
	}
	next[toward] = max(next[toward]-steps, -maxAffection)
	if next[toward] == 0 {
		delete(next, toward)
	}
	if len(next) == 0 {
		next = nil
	}
	e.Trust = next
	e.TrustFade = b.renewed(e.TrustFade, e.Trust, toward, b.trustStep())
	b.Entities[id] = e
}

// distrusts reports whether id distrusts other enough to be on guard around them.
func (b *Bakery) distrusts(id, other string) bool {
	return b.ContentVersion >= lieVersion && id != other && b.Entities[id].Trust[other] <= -trustedLevel
}
