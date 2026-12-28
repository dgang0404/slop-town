// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Reading and study (docs/plans/hobbies-and-play.md, step 9). Intellect
// otherwise never rises except by reading something you already carry, so
// the hope of becoming learned could not come true. Someone with a free
// minute can settle down to read: at home, inside a library or a bookshop
// the town has, or at the spot of a hobby trip. The player types read or
// study. Townsfolk do it on their own.
//
// A sitting lasts a seeded while. The minutes that count build a hidden
// tally, and every so often intellect takes one step. Later steps take
// longer. A careful reader adds a little every time. An easygoing one adds
// little, then a burst. A curious person sits down more often and for less
// time. Someone set in their ways sits down less often and stays longer.
// A person whose hope is to become learned sits down much more often.
// The words never give a number. A sitting cut short counts the minutes
// already spent.
const (
	ActionStudy ActionKind = "study"

	mentionBook = "mention_book"
)

// studyNeed is the counted minutes of reading that raise intellect one step
// from this level. Each step asks for more than the one before it.
func studyNeed(level int) int {
	if level < 1 {
		level = 1
	}
	return (level + 1) * 30
}

var readingPhraseIDs = []string{
	"reading-begin", "reading-seen-home", "reading-seen", "journal-saw-reading", "observed-reading",
	"fail-read-where", "fail-read-now", "long-keep-reading", "long-finish-reading", "long-stop-reading",
	"reading-mention", "reading-mention-reply", "reading-command-note",
}

func init() {
	longActionMinutes[ActionStudy] = 20
	longActionVerb[ActionStudy] = "reading"
}

// readingSpot reports whether this person can settle down to read where they are.
func (b *Town) readingSpot(id string, e SpatialEntity) bool {
	at := e.Placement.Cell
	if home := b.homeAt(at); home != nil && home.livesIn(id) {
		return true
	}
	if bz := b.businessAt(at); bz != nil {
		switch b.kindOf(bz).ID {
		case "library", "bookshop":
			return true
		}
	}
	if e.TripKind != "" && e.TripKind != nightTripKind && e.TripKind != turfTripKind && e.TripKind != ringTripKind && e.TripKind != gymTripKind && e.TripKind != coachingTripKind {
		spot := b.hobbySpot(e.TripKind)
		if spot.FloorID != "" && (at == spot || inReach(at, spot)) {
			return true
		}
	}
	if id == b.playerID() {
		for _, kind := range hobbyKinds {
			spot := b.hobbySpot(kind)
			if spot.FloorID != "" && (at == spot || inReach(at, spot)) {
				return true
			}
		}
	}
	return false
}

func (b *Town) readingFree(id string) bool {
	e := b.Entities[id]
	tick := b.now
	return e.Kind == Actor && e.aware() && !e.Dead && !e.Asleep && !e.Seated && e.HeldUntil <= tick && e.PausedUntil <= tick &&
		!b.residentBusy(id, tick) && !b.grieving(id) && !b.onShift(id)
}

// readingChance is how likely, in a thousand free minutes, this person is to
// sit down to read.
func (b *Town) readingChance(id string) int {
	chance := 1 + int(seededSample(b.Seed, "read/chance/"+id, 0)%3) // 1 to 3.
	switch {
	case b.curious(id):
		chance += chance / 2
	case b.setInWays(id):
		chance /= 2
	}
	if g, ok := b.hoping(id); ok && g.ID == goalLearned {
		chance *= 14
	}
	if chance < 1 {
		chance = 1
	}
	return chance
}

// readingMinutes is how long this sitting lasts, before anyone cuts it short.
func (b *Town) readingMinutes(id string) int64 {
	base, span := 30, 41 // 30 to 70 minutes.
	switch {
	case b.curious(id):
		base, span = 20, 26 // 20 to 45. They flit.
	case b.setInWays(id):
		base, span = 50, 41 // 50 to 90. They stay with it.
	}
	return int64(base) + int64(seededSample(b.Seed, "read/length/"+id, uint64(max(b.now, 1)))%uint64(span))
}

// studyCredit is how many minutes of the tally this stretch of reading adds.
// A careful reader adds a steady share. An easygoing one sometimes adds a
// little and sometimes a burst. Neither share is nothing, and neither is certain.
func (b *Town) studyCredit(id string, minutes int, salt uint64) int {
	if minutes < 1 {
		return 0
	}
	roll := seededSample(b.Seed, "read/gain/"+id, salt)
	pct := 40 + int(roll%41) // 40 to 80.
	switch {
	case b.careful(id):
		pct = 45 + int(roll%16) // 45 to 60, every time.
	case b.easygoing(id):
		if roll%3 == 0 {
			pct = 130 + int(seededSample(b.Seed, "read/burst/"+id, salt)%41) // 130 to 170.
		} else {
			pct = 15 + int(roll%16) // 15 to 30.
		}
	}
	return max(1, minutes*pct/100)
}

// bankStudy adds counted minutes and, when the tally is full, one step of
// intellect. One sitting never grants two steps. Nothing is said.
func (b *Town) bankStudy(id string, e *SpatialEntity, minutes int, salt uint64) {
	if minutes < 1 || e.Intellect < 1 || e.Intellect >= maxIntellect {
		return
	}
	e.Study += b.studyCredit(id, minutes, salt)
	need := studyNeed(e.Intellect)
	if e.Study < need {
		return
	}
	e.Intellect++
	e.Study -= need
	if e.Study < 0 {
		e.Study = 0
	}
	if e.Intellect < maxIntellect && e.Study >= studyNeed(e.Intellect) {
		e.Study = studyNeed(e.Intellect) - 1
	}
}

func (b *Town) finishStudy(id string, e *SpatialEntity, tick int64) {
	if e.ReadingFrom == 0 {
		return
	}
	spent := int(tick - e.ReadingFrom)
	if spent < 1 {
		spent = 1
	}
	if e.BusyUntil >= e.ReadingFrom && tick >= e.BusyUntil {
		spent = int(e.BusyUntil - e.ReadingFrom + 1)
	}
	salt := uint64(e.ReadingFrom)
	e.ReadingFrom = 0
	if b.roomHere(id) == roomStudy {
		spent += spent / studyHelps // building_room.go
	}
	b.bankStudy(id, e, spent, salt)
	b.readUp(e)                                                           // The books (learning_chain.go).
	b.practice(&e.Magic, &e.MagicPractice, &e.MagicTick, mostMagic, tick) // Books teach magic too, where there is any (brawl_magic.go).
}

// planStudy settles the actor down to read, if this is a place for it.
func (b *Town) planStudy(id string) (spatialEffect, *actionFailure) {
	if !b.readingSpot(id, b.Entities[id]) {
		return spatialEffect{}, b.actionUnavailable("fail-read-where", "There's nowhere to read here.")
	}
	if !b.readingFree(id) {
		return spatialEffect{}, b.actionUnavailable("fail-read-now", "You can't settle to read just now.")
	}
	actor := b.Entities[id]
	minutes := b.readingMinutes(id)
	actor.ReadingFrom = max(b.now, 1)
	actor.BusyWith, actor.BusyUntil = ActionStudy, actor.ReadingFrom+minutes-1
	return spatialEffect{kind: "studied", message: b.phrase("reading-begin", "You settle down to read.") + b.nextPassage(&actor, "shelf/"+actor.Placement.Cell.FloorID),
		entityID: id, entity: actor}, nil
}

// readingTurn is a townsperson with nothing else to do sitting down to read,
// or a sitting already begun coming to its end.
func (b *Town) readingTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if !b.isTownsfolk(id) {
		return planned
	}
	e := b.Entities[id]
	if planned.entityID == id {
		e = planned.entity
	}
	if e.BusyWith == ActionStudy && e.ReadingFrom != 0 {
		done := tick >= e.BusyUntil
		left := !b.readingSpot(id, e)
		if done || left {
			b.finishStudy(id, &e, tick)
			if left {
				e.BusyWith, e.BusyUntil, e.ReadingFrom = "", 0, 0
			}
		}
		if planned.entityID == id {
			planned.entity = e
			return planned
		}
		b.Entities[id] = e
		if e.BusyWith == ActionStudy && e.BusyUntil >= tick {
			return planned
		}
	}
	if planned.kind != "" || !b.readingFree(id) || !b.readingSpot(id, b.Entities[id]) {
		return planned
	}
	if !b.chance("read/start/"+id, uint64(tick), uint64(1000), int64(b.readingChance(id))) {
		return planned
	}
	effect, fail := b.planStudy(id)
	if fail != nil {
		return planned
	}
	return effect
}

// ReadingSightLine is what a witness sees. At home it is by the window.
func (b *Town) ReadingSightLine(id string) string {
	who := b.personName(id)
	if home := b.homeAt(b.Entities[id].Placement.Cell); home != nil && home.livesIn(id) {
		return b.fillPhrase("reading-seen-home", "You see {who} reading by the window.", map[string]string{"who": who})
	}
	return b.fillPhrase("reading-seen", "You see {who} reading.", map[string]string{"who": who})
}

// readingLines is a remark someone who has been studying may make. It comes
// last, so it does not renumber the lines already there.
func (b *Town) readingLines(speaker, listener string) []DialogueChoice {
	e := b.Entities[speaker]
	if speaker == listener || e.Study == 0 && e.ReadingFrom == 0 {
		return nil
	}
	return []DialogueChoice{{
		Line:  SpeechLine{Topic: "book", Intent: mentionBook, Tone: "warm"},
		Words: b.phrase("reading-mention", "I've been reading a good book."),
	}}
}

func (b *Town) validStudy(id string, e SpatialEntity) error {
	if e.Study == 0 && e.ReadingFrom == 0 {
		return nil
	}
	if e.Kind != Actor || e.Study < 0 || e.Study >= studyNeed(maxIntellect) || e.ReadingFrom < 0 {
		return fmt.Errorf("invalid study for %q", id)
	}
	if e.ReadingFrom != 0 && (e.BusyWith != ActionStudy || e.BusyUntil < e.ReadingFrom) {
		return fmt.Errorf("invalid study for %q", id)
	}
	return nil
}
