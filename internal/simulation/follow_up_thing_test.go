// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func followUpChoice(t *testing.T, c *Coordinator, speaker, listener, intent string) *DialogueChoice {
	t.Helper()
	choices, err := c.DialogueChoices(speaker, listener)
	if err != nil {
		t.Fatal(err)
	}
	for i, ch := range choices {
		if ch.Line.Intent == intent {
			return &choices[i]
		}
	}
	return nil
}

// After a memory, you can ask about what happened as well as about the
// person, and each question closes once asked.
func TestFollowingTheThreadToWhatHappened(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	guest, lina := "town/guest", b.TownsfolkID(1)
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect = thoughtfulLevel })
	withTraits(b, guest, func(e *SpatialEntity) {
		e.Pleased, e.Embarrassed, e.Irritated = 0, 0, 0
		e.Kept = []KeptMemory{{Tick: -1, Kind: memoryHelp, About: lina, Feeling: feelPleased, Strength: 5, Item: "carrot", Why: reasonWork}}
	})
	at := b.Entities[guest].Placement.Cell
	at.X++
	say := func(request string, line SpeechLine) string {
		moveTo(c.town, player, Placement{Cell: at})
		r := c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: guest, Speech: line}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		return r.Message
	}
	say("mind", MindLine)
	ask := followUpChoice(t, c, player, guest, thingIntent)
	if ask == nil || ask.Words != "What did you need the carrot for?" {
		t.Fatal("no question about the favour", ask)
	}
	if reply := say("thing", ask.Line); !strings.Contains(reply, "stuck at work") {
		t.Fatal(reply)
	}
	if followUpChoice(t, c, player, guest, thingIntent) != nil {
		t.Fatal("the question stayed after it was asked")
	}
	like := followUpChoice(t, c, player, guest, likeIntent)
	if like == nil {
		t.Fatal("asking what happened closed the question about the person")
	}
	say("like", like.Line)
	if followUpChoice(t, c, player, guest, likeIntent) != nil {
		t.Fatal("the question about the person stayed")
	}
	if data, err := c.town.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore", err)
	}
	// A falling-out: answered by nature, since the cause isn't kept.
	b = c.town
	withTraits(b, guest, func(e *SpatialEntity) {
		e.Kept = []KeptMemory{{Tick: -2, Kind: memoryQuarel, About: lina, Feeling: feelIrritated, Strength: 5}}
		e.Warm = calmLevel
	})
	withTraits(b, player, func(e *SpatialEntity) {
		e.HeardFrom, e.HeardDay, e.HeardSeq, e.HeardAt, e.HeardAsked = guest, townDay(b.now), 0, -2, false
	})
	if _, words := b.thingLine(player, guest); words != "What was the falling-out about?" {
		t.Fatal(words)
	}
	if got := b.thingReply(player, guest); !strings.Contains(got, "rather not") {
		t.Fatal("a prickly teller went over it", got)
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Warm = traitMiddle })
	if got := b.thingReply(player, guest); !strings.Contains(got, "still stings") {
		t.Fatal(got)
	}
	// A favour from a keepsake trade has no reason kept.
	withTraits(b, guest, func(e *SpatialEntity) {
		e.Kept = []KeptMemory{{Tick: -2, Kind: memoryHelp, About: lina, Feeling: feelPleased, Strength: 5, Item: "mint sprig"}}
	})
	if got := b.thingReply(player, guest); !strings.Contains(got, "after one") {
		t.Fatal(got)
	}
	b.ContentVersion = followUpVersion
	if _, words := b.thingLine(player, guest); words != "" {
		t.Fatal("older town asked what happened")
	}
}
