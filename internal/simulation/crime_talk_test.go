// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A crime somebody saw is news. Told to an officer it brings the law, told to
// the one it was done to it tells them who, and a gang says nothing of its own.
func TestTalkingAboutCrime(t *testing.T) {
	t.Parallel()
	c, _, thief := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	var folk []string
	for n := 1; n <= b.townsfolkCount() && len(folk) < 2; n++ {
		id := b.TownsfolkID(n)
		if id != thief && !b.isChild(id) && !b.isOfficer(id) && !b.isFamily(id, thief) && !b.sameGang(id, thief) && (len(folk) == 0 || !b.isFamily(id, folk[0])) {
			folk = append(folk, id)
		}
	}
	saw, victim := folk[0], folk[1]
	officer := ""
	for _, id := range staffOf(b.station()) {
		if id != thief && !b.isFamily(id, thief) && !b.sameGang(id, thief) {
			officer = id
			withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false })
		}
	}
	door := ""
	for _, h := range b.Homes {
		if h.Door != "" && h.livesIn(victim) {
			door = h.Door
		}
	}
	if officer == "" || door == "" {
		t.Fatal("no officer or no door", officer, door)
	}
	seq := uint64(1 << 40)
	see := func(who, target string, what ActionKind) uint64 {
		seq++
		b.sawCrime(who, Event{ActorID: thief, Tick: b.now, Sequence: seq}, target, what)
		return seq
	}
	tell := func(hearer string, source uint64) {
		seq++
		b.hearCrime(Event{Kind: "actors_conversed", ActorID: saw, Tick: b.now, Sequence: seq, Payload: EventPayload{Target: hearer, Dialogue: Exchange{SpeakerSource: source}}})
	}
	for _, what := range []ActionKind{SightRobbery, SightPick, SightBreakIn, SightDemand, SightSmash} {
		target := victim
		if what == SightBreakIn {
			target = door
		}
		note, ok := b.entryAt(saw, see(saw, target, what))
		if !ok || !b.worthTelling(note) || b.validCrimeSighting(saw, note) != nil {
			t.Fatal("not news", what, note)
		}
		for hearer, want := range map[string]string{victim: "you", officer: b.theName(victim)} {
			words := b.sightingWordsBy(note, saw, hearer, false)
			t.Log(words)
			if !strings.Contains(words, b.theName(thief)) || strings.ContainsAny(words, "{}_") || !strings.Contains(words, want) && what != SightBreakIn {
				t.Fatal(what, words)
			}
		}
	}
	b.Fights, b.Callouts = nil, nil
	liked := b.Entities[victim].Trust[thief]
	tell(officer, see(saw, victim, SightPick))
	if b.Entities[thief].LawTold == 0 || len(b.Callouts) == 0 || b.Callouts[0].Offender != thief {
		t.Fatal("the law was told and didn't come", b.Callouts)
	}
	b.Callouts = nil
	tell(officer, b.Entities[thief].LawTold)
	if len(b.Callouts) != 0 {
		t.Fatal("told twice, came twice")
	}
	tell(victim, see(saw, door, SightBreakIn))
	if b.Entities[victim].Trust[thief] >= liked {
		t.Fatal("told who broke in, and thinks no worse of them")
	}
	before := b.Entities[thief].LawTold
	source := see(saw, victim, SightPick)
	b.now += 5 * minutesPerDay
	b.Callouts = nil
	tell(officer, source)
	if len(b.Callouts) != 0 || b.Entities[thief].LawTold > max(before, source-1) {
		t.Fatal("the law came for something long past")
	}
	b.Gangs = []Gang{{Members: []string{thief, saw}}}
	if _, ok := b.entryAt(saw, see(saw, victim, SightPick)); ok {
		t.Fatal("a gang tells on its own")
	}
}

// The words for a crime go by the time: a slang of its own in each era, for
// those who use it, and plain words from everyone else.
func TestCrimeSlangGoesByTheEra(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, brawlPack(t)).town
	thief, victim, hearer := b.TownsfolkID(1), b.TownsfolkID(2), b.TownsfolkID(3)
	said := func(era, setting string) (plain, slang int) {
		b.Era, b.Setting = era, setting
		words := map[string]bool{}
		for _, w := range b.Words["{verb:pick_pocket}"] {
			if w.Tags["register"] == registerSlang && b.fitsWord(w, wordMoment{}) {
				words[" "+w.Word+" "] = true
			}
		}
		if len(words) != 1 {
			t.Fatal(era, setting, words)
		}
		for n := 4; n <= b.townsfolkCount(); n++ {
			line := b.crimePhrase(NotebookEntry{Subject: thief, Target: victim, Action: SightPick, Tick: int64(n)}, "X", "", hearer, b.TownsfolkID(n))
			hit := false
			for w := range words {
				hit = hit || strings.Contains(line, w)
			}
			if hit {
				slang++
			} else {
				plain++
			}
		}
		return plain, slang
	}
	for _, in := range [][2]string{{eraHistorical, "twenties"}, {eraHistorical, "fifties"}, {eraPresent, ""}, {eraFuture, ""}} {
		if plain, slang := said(in[0], in[1]); plain == 0 || slang == 0 {
			t.Fatal(in, "plain", plain, "slang", slang)
		} else {
			t.Log(in, "plain", plain, "slang", slang)
		}
	}
}
