// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Asked again for news by someone they've told it to, a person with nothing
// else to tell says it's what they said before, instead of telling it new.
func TestNewsToldAgainSaysSo(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player {
			others = append(others, id)
		}
	}
	teller, seen := others[0], others[1]
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[teller] = []NotebookEntry{{Tick: b.now, SourceSequence: 900001, Subject: seen, Action: SightBugCatch}}
	ask := DialogueChoice{Line: SpeechLine{Intent: "ask", Topic: "news"}}
	first := b.answer(player, Observation{ObserverID: teller}, ask)
	if first.ReplySource != 900001 || !strings.Contains(first.Reply, b.Entities[seen].Name) {
		t.Fatal("the news isn't told:", first.Reply)
	}
	b.Notebooks[player] = append(b.Notebooks[player], NotebookEntry{Tick: b.now, SourceSequence: 900002, Subject: teller, Action: ActionSpeak, Reported: 900001})
	again := b.answer(player, Observation{ObserverID: teller}, ask)
	if again.ReplySource != 900001 || !strings.Contains(again.Reply, b.Entities[seen].Name) {
		t.Fatal("the news isn't told again:", again.Reply)
	}
	lead := false
	for _, w := range b.wordList("told_again_lead") {
		lead = lead || strings.HasPrefix(again.Reply, w)
	}
	if !lead {
		t.Fatal("told again as if new:", again.Reply)
	}
}

// A check-in overheard before it was answered is told as asked, with the
// answer missed, never as an answer with nothing in it.
func TestAnUnansweredCheckInHeard(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player {
			others = append(others, id)
		}
	}
	words := b.overheardAccount(NotebookEntry{Subject: others[0], Target: others[1], Action: ActionSpeak, Overheard: true, Open: true}, false, false, false)
	if !strings.HasSuffix(words, "I didn’t catch the answer.") && !strings.HasSuffix(words, "I didn't catch the answer.") {
		t.Fatal(words)
	}
}

// Someone low who has just had a rest says how they are in spirit: better
// legs aren't better spirits.
func TestALowSpiritAfterARest(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var id string
	for _, r := range b.Residents() {
		if r != player {
			id = r
			break
		}
	}
	e := b.Entities[id]
	e.ReliefTurns, e.Mood = 3, -3
	b.Entities[id] = e
	if !b.feelsLow(e) {
		t.Fatal("not low at mood -3")
	}
	if got := b.conditionOf(id); got != shaken {
		t.Fatal("low and rested, but says", got)
	}
	e.Mood = 0
	b.Entities[id] = e
	if got := b.conditionOf(id); got != relieved {
		t.Fatal("rested and fine in spirit, but says", got)
	}
}

// Someone who holds you at arm's length still lets you run an errand, but
// asks it coolly, not as if they'd be ever so grateful.
func TestAnErrandAskedCoolly(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	giver := b.TownsfolkID(1)
	wants := b.questWantList()
	b.Quests = append(b.Quests, Quest{ID: errandPrefix + "1-1", Giver: giver, Want: wants[len(wants)-1].ID, Day: 1, Reason: reasonWork})
	e := b.Entities[giver]
	if e.Affection == nil {
		e.Affection = map[string]int{}
	}
	e.Affection[player] = 8
	b.Entities[giver] = e
	if warm, _ := b.helpReply(player, giver); !strings.Contains(warm, "grateful") {
		t.Fatal("a friend's errand:", warm)
	}
	e.Affection[player] = 2
	b.Entities[giver] = e
	if cool, _ := b.helpReply(player, giver); strings.Contains(cool, "grateful") || !strings.Contains(strings.ToLower(cool), "you're offering") && !strings.Contains(strings.ToLower(cool), "you’re offering") {
		t.Fatal("asked warmly by someone who barely likes you:", cool)
	}
}

func TestNewsFollowUpUsesTheUntoldStory(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	var others []string
	for _, id := range b.Residents() {
		if id != player {
			others = append(others, id)
		}
	}
	teller, seen := others[0], others[1]
	old := NotebookEntry{Tick: b.now, SourceSequence: 900001, Subject: seen, Action: SightBugCatch}
	fresh := old
	fresh.SourceSequence++
	fresh.Action = SightFall
	b.Notebooks = map[string][]NotebookEntry{
		teller: {old, fresh},
		player: {{Subject: teller, Action: ActionSpeak, Reported: old.SourceSequence}},
	}
	ask := DialogueChoice{Line: MoreNewsLine}
	view := Observation{ObserverID: teller}
	if got := b.answer(player, view, ask); got.ReplySource != fresh.SourceSequence {
		t.Fatal("skipped the new story", got.Reply)
	}
	b.Notebooks[player] = append(b.Notebooks[player], NotebookEntry{Subject: teller, Action: ActionSpeak, Reported: fresh.SourceSequence})
	if got := b.answer(player, view, ask); got.ReplySource != 0 || got.Reply != b.noMemoryReply(moreNewsTopic) {
		t.Fatal("repeated old news", got.Reply)
	}
	choices := []DialogueChoice{{Line: HelpLine}, ask}
	direct, _, _ := b.ConversationChoices(player, teller, choices, []SpeechLine{NewsLine})
	if len(direct) != 1 || direct[0].Line != MoreNewsLine {
		t.Fatal(direct)
	}
	_, _, asked := b.ConversationChoices(player, teller, choices, []SpeechLine{NewsLine, MoreNewsLine})
	if len(asked) != 1 || asked[0].Line != MoreNewsLine {
		t.Fatal(asked)
	}
}
