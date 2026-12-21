// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Leave a stranger at the end of their walk. They get the ordinary seeded
// chance to say hello, and the player can take a different turn instead.
func TestTownspersonOpensPlayerChat(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	var id string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if who := b.TownsfolkID(n); !b.worksShifts(who) && !b.knowsForTalk(who, player) {
			id = who
			break
		}
	}
	if id == "" {
		t.Fatal("no stranger free to chat")
	}
	e := b.Entities[id]
	e.Placement.Cell = b.streetEnd()
	e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = outingWalk, 1, 1, 480
	b.Entities[id] = e
	moveTo(b, player, e.Placement)
	for i := range 450 { // Long enough for the seeded chance to come up, whoever the stranger is.
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("chat-", i), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if r.TalkWith != id {
			continue
		}
		b = c.town
		if !b.recognizes(player, id) || !strings.Contains(r.Message, e.Name+" comes over.") || r.TalkAbout != greetingLine {
			t.Fatal("missing introduction", r.Message)
		}
		choices, err := c.DialogueChoices(player, id)
		if err != nil || !slices.ContainsFunc(choices, func(o DialogueChoice) bool { return o.Line == r.TalkAbout }) {
			t.Fatal("no greeting to answer with", err, choices)
		}
		tick := c.clock.Tick()
		if b.Entities[player].SmallTalked[id] != tick || b.Entities[id].SmallTalked[player] != tick || !restores(t, b, c) {
			t.Fatal("first meeting not saved", b.Validate())
		}
		if b.chatWithinReach(c.scope, id, player, player, tick+b.minutes(talkPause)) {
			t.Fatal("pair spoke again too soon")
		}
		r = c.Submit(player, spatialProposal(c, "leave-chat", ActionMove, ActionArgs{Direction: North}))
		if r.Status != "accepted" || r.TalkWith != "" {
			t.Fatal("couldn't leave the conversation", r.Message)
		}
		return
	}
	t.Fatal("no introduction")
}

func TestPlayerChatOpportunity(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	wait := Proposal{Action: ActionWait}
	if b.chatListener(player, wait, 1) != player {
		t.Fatal("missing listener")
	}
	for _, p := range []Proposal{
		{Action: ActionWait, Args: ActionArgs{Minutes: 20}}, {Action: ActionWait, Args: ActionArgs{Until: "night"}},
		{Action: ActionWait, Args: ActionArgs{Minutes: 1}}, // Last minute of a counted wait.
		{Action: ActionApproach}, {Action: ActionGoHome}, {Action: ActionSpeak}, {Action: ActionSleep}, {Action: ActionWater},
	} {
		if b.chatListener(player, p, 1) != "" {
			t.Fatal("interrupted", p)
		}
	}
	p := b.Entities[player]
	for _, state := range []SpatialEntity{
		{Kind: Actor, Asleep: true}, {Kind: Actor, HeldUntil: 5}, {Kind: Actor, BusyWith: ActionStudy, BusyUntil: 5},
	} {
		b.Entities[player] = state
		if b.chatListener(player, wait, 1) != "" {
			t.Fatal("unavailable listener")
		}
	}
	b.Entities[player] = p
	id := b.TownsfolkID(1)
	e := b.Entities[id]
	e.Placement = p.Placement
	e.DrawnTo = map[string]int{player: b.askLevel(id)}
	e.KnownBefore = []string{player}
	b.Entities[id] = e
	b.Notebooks = make(map[string][]NotebookEntry)
	if b.chatWithinReach(c.scope, id, player, "", 2) {
		t.Fatal("continued towards an unavailable player")
	}
	b.Notebooks[id] = []NotebookEntry{{Subject: b.TownsfolkID(2), Action: ActionRest, Tick: 1, SourceSequence: 1}}
	news := b.openPlayerChat(c.scope, id, player, 2)
	if news.kind != CameToSee || cameAbout(news.payload.Verdict) != NewsLine {
		t.Fatal("no way to ask for news", news.payload)
	}
	b.Entities[player] = p
	b.Notebooks[id] = []NotebookEntry{{Subject: player, Action: hobbyAction("painting"), Tick: 1, SourceSequence: 1}}
	effect := b.openPlayerChat(c.scope, id, player, 2)
	if effect.kind != "actors_conversed" || !strings.Contains(effect.payload.Body, "painting") || effect.entity.PausedUntil <= 2+b.minutes(talkPause) || effect.payload.Dialogue.Reply != "" {
		t.Fatal("expected a remembered hobby and time for an optional answer", effect.payload)
	}
	if b.chatListener(player, wait, 3) != "" {
		t.Fatal("another opening immediately after the last")
	}
}

// A familiar face approaches from farther down the street. The player can
// answer the actual question, and only their own next command does so.
func TestAnswerPlayerCheckIn(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	upAndAbout(t, b)
	id := b.TownsfolkID(1)
	for n := 2; b.worksShifts(id) && n <= b.townsfolkCount(); n++ {
		id = b.TownsfolkID(n)
	}
	e := b.Entities[id]
	e.Placement.Cell = b.streetEnd()
	e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = outingWalk, 1, 1, 180
	e.Warm = 9
	b.Entities[id] = e
	moveTo(b, player, e.Placement)
	if r := c.Submit(player, spatialProposal(c, "meet", ActionIntroduce, ActionArgs{Target: id})); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	b = c.town
	at := e.Placement
	at.Cell.Y -= 2
	moveTo(b, player, at)
	approached := false
	for i := range 150 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("check-", i), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		b = c.town
		if b.Entities[id].SmallTalkWith == player {
			approached = true
			// Leave them the introduction but no other news to offer.
			b.Notebooks[id] = slices.DeleteFunc(slices.Clone(b.Notebooks[id]), func(n NotebookEntry) bool {
				return n.Subject != player
			})
			if !restores(t, b, c) {
				t.Fatal("lost approach", b.Validate())
			}
		}
		if r.TalkWith != id {
			continue
		}
		if !approached || r.TalkAbout.Intent != "respond" || !strings.Contains(r.Message, b.checkInWords()) {
			t.Fatal("expected an approach and open question", approached, r.Message, r.TalkAbout)
		}
		choices, err := c.DialogueChoices(player, id)
		if err != nil || !slices.ContainsFunc(choices, func(o DialogueChoice) bool { return o.Line == r.TalkAbout }) {
			t.Fatal("no answer offered", err, choices)
		}
		reply := c.Submit(player, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: id, Speech: r.TalkAbout}))
		if reply.Status != "accepted" || !restores(t, c.town, c) {
			t.Fatal(reply.Message, c.town.Validate())
		}
		return
	}
	t.Fatal("no check-in")
}
