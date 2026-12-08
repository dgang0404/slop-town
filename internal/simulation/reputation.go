// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Witnessed reputation (docs/plans/depth.md, item 9, third step; owner
// decision of 7 December 2026: witnessed and retold). There is no town-wide
// score. Each person forms their own view of someone from what they saw or
// were told:
//   - Seen. Anyone who sees someone do a good turn for another (bring what
//     they asked for, or lend a hand at their work) remembers it as a
//     sighting, “I saw Oskar Novak help the baker.”, and thinks a little
//     better of them.
//   - Retold. The sighting is told on like any other, by the existing report
//     rules. Whoever hears it thinks a little better of the helper too, unless
//     they distrust the teller.
//
// So views differ by who saw and who was told. The person helped already
// warms to their helper (quests.go, lend_a_hand.go), and that isn't doubled.
const reputationVersion = 203

// SightKindness is seeing someone do a good turn for another (Target).
const SightKindness ActionKind = "help"

var reputationPhraseIDs = []string{"observed-help", "journal-saw-help"}

// goodTurn is who did a good turn for whom in this event, if anyone did.
func (b *Town) goodTurn(event Event) (doer, helped string) {
	if b.ContentVersion < reputationVersion {
		return "", ""
	}
	switch event.Kind {
	case "dough_kneaded":
		return event.ActorID, event.Payload.WorkHelped
	case "item_given":
		if event.Payload.Reward != "" || event.Payload.Errand != "" {
			return event.ActorID, event.Payload.HolderID
		}
	}
	return "", ""
}

// witnessGoodTurn records the sighting for everyone else who saw both people,
// who think a little better of the helper. The person helped knows already.
func (b *Town) witnessGoodTurn(event Event) {
	doer, helped := b.goodTurn(event)
	if doer == "" || helped == "" {
		return
	}
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: doer, Target: helped, Action: SightKindness}
	for id, e := range b.Entities {
		if e.Kind != Actor || !e.aware() || id == doer || id == helped {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(doer) || !view.hasTarget(helped) {
			continue
		}
		b.appendSighting(id, entry)
		b.warmTo(id, doer)
	}
}

// hearGoodTurn lets a told good turn shape the hearer's view of the helper.
func (b *Town) hearGoodTurn(event Event) {
	if b.ContentVersion < reputationVersion {
		return
	}
	x := event.Payload.Dialogue
	told := func(teller, hearer string, source uint64) {
		fact, ok := b.entryAt(teller, source)
		if source == 0 || !ok || fact.Action != SightKindness || hearer == fact.Subject || hearer == fact.Target || b.distrusts(hearer, teller) {
			return
		}
		b.warmTo(hearer, fact.Subject)
	}
	told(event.ActorID, event.Payload.Target, x.SpeakerSource)
	told(event.Payload.Target, event.ActorID, x.ReplySource)
}

// personName is how others name someone in a good turn: the player by their
// own name, townsfolk by name, anyone else by what they do.
func (b *Town) personName(id string) string {
	if name := b.Entities[id].IdentityName; name != "" {
		return name
	}
	return b.theName(id)
}

// helpPhrase is “Oskar Novak help the baker”, for reports.
func (b *Town) helpPhrase(fact NotebookEntry, me, you string) string {
	who, whom := b.personName(fact.Subject), b.personName(fact.Target)
	switch fact.Subject {
	case me:
		who = "me"
	case you:
		who = "you"
	}
	switch fact.Target {
	case me:
		whom = "me"
	case you:
		whom = "you"
	}
	return b.fillPhrase("observed-help", who+" help "+whom, map[string]string{"who": who, "whom": whom})
}

func (b *Town) validKindnessSighting(owner string, e NotebookEntry) error {
	if b.ContentVersion < reputationVersion || b.Entities[e.Subject].Kind != Actor || b.Entities[e.Target].Kind != Actor || e.Subject == e.Target || e.Subject == owner || e.Target == owner {
		return fmt.Errorf("invalid good turn sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}
