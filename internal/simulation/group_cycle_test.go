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
