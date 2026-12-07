// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// After a second reading of played towns (the owner, 2 December 2026: fix
// what didn't hang together before the printouts). From rereadVersion:
//   - On the street, the culprit strikes only once the victim has reached
//     the quiet far end of the street, so the body isn't found by the
//     culprit's own front door (crime.go).
//   - The mystery is drawn after the town's past (history.go), and its
//     motive fits what happened between culprit and victim, if anything
//     did: an old quarrel, or a lie the victim told the culprit and was
//     found out in. A motive names the past it fits; one that names none
//     fits anyone. The culprit is still the seed's pick, so an old quarrel
//     can be a false lead.
//   - No two people ask for the same thing: a morning's requests are drawn
//     without repeats from the wants nobody is already asking for
//     (changes.go).
//   - The bakery's own people stepping in and out of view don't stop a long
//     wait; townsfolk arriving, being spoken to, and voices still do
//     (long_wait.go).
const rereadVersion = 96

// grievances are what happened between a culprit and a victim before the story.
func (b *Town) grievances(culprit, victim string) []string {
	var out []string
	for _, e := range b.History {
		switch {
		case e.Kind == pastQuarrel && (e.Actor == culprit && e.Other == victim || e.Actor == victim && e.Other == culprit):
			out = append(out, pastQuarrel)
		case e.Kind == pastLie && e.Actor == victim && e.Other == culprit:
			out = append(out, pastLie)
		}
	}
	return out
}

// drawMotive picks why the culprit did it: from the town's past when it gives
// a reason, otherwise from the motives that need none.
func (b *Town) drawMotive(culprit, victim, stream string) string {
	motives := b.Content.Motives
	if b.ContentVersion >= rereadVersion {
		past := b.grievances(culprit, victim)
		var fit, open []Motive
		for _, m := range motives {
			switch {
			case m.Past == "":
				open = append(open, m)
			case slices.Contains(past, m.Past):
				fit = append(fit, m)
			}
		}
		switch {
		case len(fit) > 0:
			motives = fit
		case len(open) > 0:
			motives = open
		}
	}
	return motives[seededSample(b.Seed, stream, 0)%uint64(len(motives))].ID
}

// freshWants are the wants nobody is asking for yet, in the seed's order for the day.
func (b *Town) freshWants(wants []QuestWant, day uint64) []QuestWant {
	var fresh []QuestWant
	for _, w := range wants {
		asked := slices.ContainsFunc(b.Quests, func(q Quest) bool { return q.isErrand() && q.DoneBy == "" && !q.Dropped && q.Want == w.ID })
		if !asked {
			fresh = append(fresh, w)
		}
	}
	shuffle(b.Seed, fmt.Sprint("errand/wants/", day), fresh)
	return fresh
}

func validMotivePast(m Motive) bool {
	return m.Past == "" || m.Past == pastQuarrel || m.Past == pastLie
}

// heardWhileWaiting says which voices stopped a long wait, if voices did:
// “ You hear the porter talking with the baker.”, or that only a few words
// came through. The words themselves go to the journal.
func (b *Town) heardWhileWaiting(before *Town, actorID string) string {
	if b.ContentVersion < rereadVersion {
		return ""
	}
	for _, e := range b.Notebooks[actorID][len(before.Notebooks[actorID]):] {
		switch {
		case e.Murmur || e.Missed || e.Elsewhere:
		case b.ContentVersion >= foundationVersion && !b.stopsWait(e, actorID):
			// Talk that didn't stop the wait isn't what stopped it (foundation.go).
		case e.Confessed != "" && e.Fragment:
			words := confessionWords(b.Entities[e.Confessed].Name)
			if b.ContentVersion >= griefConfessionWordingVersion {
				words = b.confessionWordsLine(b.Entities[e.Confessed].Name)
			}
			return " " + b.throughDoor(actorID) + "“" + words + "” You can't tell who said it." // confide.go
		case e.Confessed != "":
			words := confessionWords(b.Entities[e.Confessed].Name)
			if b.ContentVersion >= griefConfessionWordingVersion {
				words = b.confessionWordsLine(b.Entities[e.Confessed].Name)
			}
			return " You hear " + b.theName(e.Subject) + " tell " + b.theName(e.Target) + ", “" + words + "”"
		case e.Sympathy != "":
			return " " + b.sympathyHeard(e) // grief.go
		case e.Fragment:
			return " You catch a few words nearby, but not who said them."
		case (e.Overheard || e.Aside || e.Heard) && e.Subject != "" && e.Target != "" && e.Target != actorID:
			return " You hear " + b.theName(e.Subject) + " talking with " + b.theName(e.Target) + "."
		case e.Overheard || e.Aside || e.Heard:
			return " You hear voices nearby."
		}
	}
	return ""
}
