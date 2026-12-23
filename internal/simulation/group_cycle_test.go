// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// cycleScene is the full-town scene for the drawn-attention cycle: the baker
// and the asker stand where they can hear the workplace's circle from aside,
// and the player asks seated townsfolk how they are while a teller answers.
type cycleScene struct {
	circles
	t      *testing.T
	teller string
	n      int // Requests made, to keep request IDs apart.
}

func (s *cycleScene) say(from, to string, line SpeechLine) Result {
	s.t.Helper()
	s.n++
	return s.c.Submit(from, spatialProposal(s.c, fmt.Sprint("cycle-", s.n), ActionSpeak, ActionArgs{Target: to, Speech: line}))
}

// breather is teller's "… is taking a breather." about the open check-in on
// whom, said to listener.
func (s *cycleScene) breather(teller, whom, listener string) Result {
	s.t.Helper()
	var open NotebookEntry
	for _, note := range s.c.town.Notebooks[teller] {
		if note.Overheard && note.Open && note.Target == whom {
			open = note
		}
	}
	choices, err := s.c.DialogueChoices(teller, listener)
	if err != nil {
		s.t.Fatal(err)
	}
	for _, choice := range choices {
		if open.SourceSequence != 0 && choice.Line.Source == open.SourceSequence && strings.HasSuffix(choice.Words, "is taking a breather.") {
			// The street table's guest stands, so the other table is heard
			// clearly rather than two voices at once.
			s.place(s.guest, s.table, false)
			s.place(s.clerk, s.table, false)
			r := s.say(teller, listener, choice.Line)
			if r.Status != "accepted" {
				s.t.Fatal(r)
			}
			return r
		}
	}
	s.t.Fatal("no breather line", s.c.town.Entities[teller].Name, s.c.town.Entities[whom].Name, choices)
	return Result{}
}

// askAfter is the player asking someone seated how they are, unanswered.
func (s *cycleScene) askAfter(seated string, with ...string) {
	s.t.Helper()
	s.place(s.player, s.spot, false)
	s.place(seated, s.spot, true)
	for _, id := range with {
		s.place(id, s.spot, false)
	}
	if r := s.say(s.player, seated, checkInQuestion); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		s.t.Fatal(r)
	}
}

// toldAside has the teller answer for seated while the baker and the asker
// stand aside, where they hear the circle without being in it.
func (s *cycleScene) toldAside(seated string) {
	s.t.Helper()
	s.askAfter(seated, s.teller)
	s.place(s.baker, s.between, false)
	s.place(s.asker, s.between, false)
	s.place(s.player, s.spot, false)
	s.place(s.teller, s.spot, false)
	s.breather(s.teller, seated, s.player)
}

func (s *cycleScene) lastPage(id string) string {
	s.t.Helper()
	pages, err := s.c.Journal(id)
	if err != nil || len(pages) == 0 {
		s.t.Fatal(err, pages)
	}
	return journalSpeech(pages[len(pages)-1:])
}

// reopen saves and restores the town, checking it comes back the same and
// every journal reads as before.
func (s *cycleScene) reopen(ids ...string) {
	s.t.Helper()
	before := map[string]string{}
	for _, id := range ids {
		pages, err := s.c.Journal(id)
		if err != nil {
			s.t.Fatal(err)
		}
		before[id] = journalSpeech(pages)
	}
	raw, err := s.c.town.Snapshot()
	if err != nil {
		s.t.Fatal(err)
	}
	restored, err := RestoreTown(raw, s.c.scope.WorldID, s.c.clock)
	if err != nil {
		s.t.Fatal(err)
	}
	if again, err := restored.Snapshot(); err != nil || !bytes.Equal(raw, again) {
		s.t.Fatal("the town changed on reopening", err)
	}
	s.c.town = restored
	for _, id := range ids {
		pages, err := s.c.Journal(id)
		if err != nil || journalSpeech(pages) != before[id] {
			s.t.Fatal(id, "remembers differently after reopening", err)
		}
	}
}

// repeat is what someone says when asked what they heard, by someone who
// comes over to them.
func (s *cycleScene) repeat(id, asker string) string {
	s.t.Helper()
	s.place(id, s.c.town.Entities[asker].Placement, false)
	r := s.say(asker, id, SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"})
	if r.Status != "accepted" {
		s.t.Fatal(r)
	}
	return r.Message
}

// TestDrawnAttentionCycle replaces about 300 generated tests (group_test.go,
// "FreshAnswerDrawsAttentionBack…Afresh…OnceMore…OverAndOver") that ran one
// cycle a step deeper each time. Here the cycle runs a seeded number of
// rounds in a large town, checking eight things each round:
//
//  1. a heavy answer draws the asker's attention, and leaves the baker free;
//  2. the next answer aside is missed by the drawn asker and heard by the baker;
//  3. that split survives a save and reload;
//  4. it is what each of them repeats when asked;
//  5. and so do those replies after another reload;
//  6. the circle after the miss is heard by both;
//  7. both repeat it;
//  8. and still do after a reload.
func TestDrawnAttentionCycle(t *testing.T) {
	t.Parallel()
	const seed = 42
	rounds := 3 + seed%3 // Three to five rounds, by the seed.
	extra := []string{"teller"}
	for i := range rounds {
		extra = append(extra, fmt.Sprint("drawn-", i), fmt.Sprint("missed-", i), fmt.Sprint("heard-", i))
	}
	s := &cycleScene{circles: fullCirclesWith(t, seed, TownLarge, extra...), t: t}
	c := s.c
	s.teller = c.town.GivenID("teller")
	s.place(s.guest, s.table, false)
	s.answerFirst(t)
	// The baker's attention, drawn by that answer, is let go by a routine one.
	s.place(s.baker, s.spot, false)
	s.place(s.player, s.spot, false)
	if r := s.say(s.player, s.baker, checkInQuestion); !saysAny(c.town, r.Message, "check-in-fine") || c.town.Entities[s.baker].Attention != "" || c.town.Entities[s.baker].Occupied {
		t.Fatal(r)
	}
	const again = "I missed what you said."
	aside := func(text string) bool { // The aside in whichever words it drew.
		for _, line := range strings.Split(text, "\n") {
			if s.c.town.saidAs("check-in-aside-elsewhere", strings.TrimSpace(line)) {
				return true
			}
		}
		return false
	}
	// Heard from the other table: the street table's speaker, by role.
	other := s.c.town.Entities[s.clerk].Name
	heardIt := func(text string) bool {
		return strings.Contains(text, other) && !aside(text)
	}
	free := func(id string) bool {
		e := s.c.town.Entities[id]
		return e.Attention == "" && !e.Occupied
	}
	logged := false
	for round := range rounds {
		id := func(key string) string { return c.town.GivenID(fmt.Sprint(key, "-", round)) }
		// 1. Drawn.
		s.askAfter(id("drawn"), s.baker, s.asker)
		s.breather(s.asker, id("drawn"), s.player)
		if c.town.Entities[s.asker].Attention != s.player || !c.town.Entities[s.asker].Occupied || !free(s.baker) {
			t.Fatal(round, "the heavy answer didn't draw the asker alone")
		}
		// 2. The split.
		s.toldAside(id("missed"))
		asker, baker := s.lastPage(s.asker), s.lastPage(s.baker)
		if !aside(asker) || strings.Contains(asker, other) || !heardIt(baker) {
			t.Fatal(round, "split:", asker, "|", baker)
		}
		if !logged {
			t.Log("drawn asker:", strings.TrimSpace(asker), "| free baker:", strings.TrimSpace(baker))
		}
		// 3. It survives a reload, and the miss let the asker go.
		s.reopen(s.baker, s.asker)
		if !free(s.asker) || !free(s.baker) {
			t.Fatal(round, "still drawn after the miss")
		}
		// 4 and 5. What each repeats, before and after another reload.
		for pass := range 2 {
			b, a := s.repeat(s.baker, s.clerk), s.repeat(s.asker, s.clerk)
			if !heardIt(b) || strings.Contains(b, again) || !strings.Contains(a, again) || strings.Contains(a, other) {
				t.Fatal(round, pass, "repeats after the split:", b, "|", a)
			}
			if !logged {
				t.Log("baker repeats:", b, "| asker repeats:", a)
			}
			s.reopen(s.baker, s.asker)
		}
		// 6, 7 and 8. The next circle is heard by both, and repeated by both,
		// before and after a reload.
		s.toldAside(id("heard"))
		if asker, baker := s.lastPage(s.asker), s.lastPage(s.baker); !heardIt(asker) || !heardIt(baker) {
			t.Fatal(round, "next circle:", asker, "|", baker)
		}
		s.reopen(s.baker, s.asker)
		for pass := range 2 {
			for _, who := range []string{s.baker, s.asker} {
				if r := s.repeat(who, s.clerk); !heardIt(r) || strings.Contains(r, again) {
					t.Fatal(round, pass, "repeat after the next circle:", r)
				}
			}
			s.reopen(s.baker, s.asker)
		}
		logged = true
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	t.Log(rounds, "rounds")
}
