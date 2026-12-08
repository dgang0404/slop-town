// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Residents follow the thread too (same rules for players and NPCs). From
// residentFollowUpVersion, when two coworkers talk and nothing more pressing
// comes first (a rumor, a correction, a report), a thoughtful one may ask the
// other what's on their mind instead of checking in: a seeded chance, once a
// round, of one in three, and only when the other has a memory to tell. If
// they're told a memory about someone, the next rounds that day they may ask
// what happened and what that person is like, with the same questions and
// answers the player gets, through the same speech rules. A thread followed
// to its end isn't reopened the same day.
const residentFollowUpVersion = 214

const residentMindOdds = 3

// residentFollowUp is a resident's follow-up or mind question, if they ask one now.
func (b *Town) residentFollowUp(view Observation, listener string, tick int64) (spatialEffect, bool) {
	if b.ContentVersion < residentFollowUpVersion {
		return spatialEffect{}, false
	}
	saved := b.now
	b.now = tick // The questions and answers are for this turn.
	defer func() { b.now = saved }()
	speaker := view.ObserverID
	for _, ask := range []func(string, string) (SpeechLine, string){b.thingLine, b.followUpLine} {
		if line, words := ask(speaker, listener); words != "" {
			if effect, fail := b.speak(view, listener, line); fail == nil {
				return effect, true
			}
		}
	}
	e := b.Entities[speaker]
	if e.HeardFrom == listener && e.HeardDay == townDay(tick) {
		return spatialEffect{}, false // Told today, and followed as far as it goes.
	}
	if _, ok := b.strongestMemory(listener); !ok || !b.thoughtful(speaker) {
		return spatialEffect{}, false
	}
	round := uint64(tick / (2 * b.routineLeg()))
	if seededSample(b.Seed, "resident-mind/"+speaker+"/"+listener, round)%residentMindOdds != 0 {
		return spatialEffect{}, false
	}
	effect, fail := b.speak(view, listener, MindLine)
	return effect, fail == nil
}

// At the table too (tableFollowUpVersion). The two at the second table follow
// the same rule when nothing more pressing comes up between them, in place of
// the usual question.
const tableFollowUpVersion = 215

func (b *Town) tableFollowUp(primary Event, speaker, listener string) (spatialEffect, bool) {
	if b.ContentVersion < tableFollowUpVersion {
		return spatialEffect{}, false
	}
	view, err := b.Observe(primary.Scope, speaker)
	if err != nil {
		return spatialEffect{}, false
	}
	return b.residentFollowUp(view, listener, primary.Tick)
}
