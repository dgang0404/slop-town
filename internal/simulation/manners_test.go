// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

var helloLine = SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}

// say has the player say a line to someone already beside them.
func sayTo(t *testing.T, c *Coordinator, id, request string, line SpeechLine) Result {
	t.Helper()
	return c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: id, Speech: line}))
}

// The grieving are offered a word of sympathy first, once, and answer it
// in their own way: warmed by it, unless their grief is raw (grief.go).
func TestSympathyForTheGrieving(t *testing.T) {
	t.Parallel()
	said := 0
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		withTraits(b, player, func(e *SpatialEntity) {
			e.Warm, e.Curious, e.Careful, e.Nerves = traitMiddle, traitMiddle, traitMiddle, traitMiddle
			e.Outgoing, e.OutgoingStart = middleOutgoing, middleOutgoing
		})
		var who string
		for n := 1; n <= b.townsfolkCount(); n++ {
			if id := b.TownsfolkID(n); b.mourns(id) != "" && b.Entities[id].aware() {
				who = id
				break
			}
		}
		if who == "" {
			continue
		}
		moveTo(b, player, Placement{Cell: b.Entities[who].Placement.Cell})
		choices, _ := c.DialogueChoices(player, who)
		want := b.condoleWords(player, b.shortName(b.Mystery.Victim))
		if len(choices) == 0 || choices[0].Words != want {
			t.Fatal(seed, "no sympathy first", choices)
		}
		if slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Line == GoodsLine }) {
			t.Fatal(seed, "bread with the grieving")
		}
		warmth := b.Entities[who].Affection[player]
		r := sayTo(t, c, who, "sorry", choices[0].Line)
		if r.Status != "accepted" || !saysAGriefReply(c.town, who, r.Message) || strings.Contains(r.Message, "Thank") {
			t.Fatal(seed, r)
		}
		if got := c.town.Entities[who].Affection[player]; (got <= warmth) != (b.griefWay(who) == griefRaw) {
			t.Fatal(seed, "no warmth for sympathy", warmth, got)
		}
		again, _ := c.DialogueChoices(player, who)
		if slices.ContainsFunc(again, func(d DialogueChoice) bool { return d.Line.Intent == condoleIntent }) {
			t.Fatal(seed, "sympathy offered twice")
		}
		said++
		if !restores(t, c.town, c) {
			t.Fatal(seed, c.town.Validate())
		}
	}
	if said < 3 {
		t.Fatal("sympathy said in only", said, "towns")
	}
}

func TestBrokenMannersAreRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(e *SpatialEntity){
		"a quiet word with a thing": func(e *SpatialEntity) { e.QuietWord = map[string]int{"town/door": 1} },
		"sympathy from themselves":  func(e *SpatialEntity) { e.Condoled = []string{"town/townsfolk-1"} },
		"sympathy twice":            func(e *SpatialEntity) { e.Condoled = []string{player, player} },
	} {
		c := townWith(t, 1, TownVillage, 0, -1, nil)
		b := c.town
		id := b.TownsfolkID(1)
		e := b.Entities[id]
		breakIt(&e)
		b.Entities[id] = e
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// saysAGriefReply reports whether message holds one of the grieving person's
// answers, with whichever words its slots drew.
func saysAGriefReply(b *Town, who, message string) bool {
	ids := []string{"condole-reply-parent", "condole-reply-child", "condole-reply-partner"}
	for i := range griefReplyFallbackByWay[b.griefWay(who)] {
		ids = append(ids, griefReplyPhraseID(b.griefWay(who), i))
	}
	for _, line := range strings.Split(message, "\n") {
		_, said, ok := strings.Cut(line, "replies, “")
		said = strings.TrimSuffix(said, "”")
		for _, id := range ids {
			if ok && b.saidAs(id, said) {
				return true
			}
		}
	}
	return false
}
