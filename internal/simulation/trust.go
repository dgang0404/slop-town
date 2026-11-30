// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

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
// Accounts in town are always true for now, so nothing lowers trust yet. It
// doesn't fade, and nothing announces it.
const trustedLevel = 3 // From here, the person counts as trusted in the company shift. A placeholder to tune.

// trustMore makes id trust toward's word a step more.
func (b *Bakery) trustMore(id, toward string) {
	e := b.Entities[id]
	if b.ContentVersion < trustVersion || id == toward || e.Kind != Actor || b.Entities[toward].Kind != Actor || e.Trust[toward] >= maxAffection {
		return
	}
	e.Trust = stepUp(e.Trust, toward)
	b.Entities[id] = e
}

// trusts reports whether id trusts other enough to feel at ease around them.
func (b *Bakery) trusts(id, other string) bool {
	return b.ContentVersion >= trustVersion && id != other && b.Entities[id].Trust[other] >= trustedLevel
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
		switch x.Statement.Intent {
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
			// The witness confirmed what the teller passed on.
			if x.ReplySource == 0 {
				continue
			}
			if account, ok := b.entryAt(e.ActorID, x.Statement.Source); ok && account.Reported != 0 {
				b.trustMore(e.ActorID, account.Subject)
			}
		}
	}
}

func (b *Bakery) validTrust(id string, e SpatialEntity) bool {
	return b.validLevels(id, e, e.Trust, trustVersion)
}
