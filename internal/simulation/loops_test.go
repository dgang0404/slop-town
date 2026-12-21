// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// makeClose warms two people to each other until they're fond.
func makeClose(b *Town, a, z string) {
	for range 60 {
		if b.fond(a, z) {
			return
		}
		b.warmTo(a, z)
		b.warmTo(z, a)
	}
}

// A heart-to-heart goes round, a turn at a time, for the player through the
// coordinator, until they end it; townsfolk talk one through, and the words
// on each one's mind stay the same all through (loops.go).
func TestAHeartToHeart(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	other := ""
	for _, id := range b.townsfolkIDs() { // Someone up to a heart-to-heart today.
		if b.isChild(id) || b.Entities[id].Dead {
			continue
		}
		makeClose(b, me, id)
		if b.closeEnough(me, id) && b.opensUp(id, me, fmt.Sprintf("heart/%s/%s/%d", me, id, townDay(b.now+1)), 0, 0) {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("nobody up to a heart-to-heart today")
	}
	f := b.Entities[other]
	f.Placement, f.Asleep, f.WakeAt = b.Entities[me].Placement, false, 0
	f.Placement.Cell.X++
	if !b.isFloorCell(f.Placement.Cell) {
		f.Placement.Cell.X -= 2
	}
	b.Entities[other] = f
	open := b.heartChoices(me, other)
	if len(open) != 1 {
		t.Fatal("no heart-to-heart to open:", open)
	}
	r := c.Submit(me, spatialProposal(c, "open", ActionSpeak, ActionArgs{Target: other, Speech: open[0].Line}))
	if r.Status != "accepted" || c.town.Entities[me].Loop == nil || r.TalkAbout != HeartShareLine {
		t.Fatalf("the heart-to-heart didn't open: %s %q %v", r.Status, r.Message, r.TalkAbout)
	}
	lines := []string{}
	for turn := 0; c.town.Entities[me].Loop != nil; turn++ {
		moves := c.town.heartChoices(me, other)
		r := c.Submit(me, spatialProposal(c, "turn-"+string(rune('a'+turn)), ActionSpeak, ActionArgs{Target: other, Speech: moves[0].Line}))
		if r.Status != "accepted" || strings.Contains(r.Message, "{") {
			t.Fatal(r.Status, r.Message)
		}
		lines = append(lines, r.Message)
		if turn > loopMost+1 {
			t.Fatal("the loop never ended")
		}
	}
	t.Log(strings.Join(lines, "\n"))
	seen := map[string]bool{}
	for _, m := range lines {
		said, _, _ := strings.Cut(strings.TrimPrefix(m, "You say, “"), "”")
		if seen[said] {
			t.Fatal("a line said twice in one talk:", said)
		}
		seen[said] = true
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	// Two townsfolk talk one through.
	a, z := "", ""
	folk := c.town.townsfolkIDs()
	for i := 0; i < len(folk) && a == ""; i++ {
		for j := i + 1; j < len(folk) && a == ""; j++ {
			if c.town.isChild(folk[i]) || c.town.isChild(folk[j]) || folk[i] == other || folk[j] == other {
				continue
			}
			makeClose(c.town, folk[i], folk[j])
			if c.town.closeEnough(folk[i], folk[j]) {
				a, z = folk[i], folk[j]
			}
		}
	}
	if a == "" {
		t.Fatal("no two townsfolk could be made close")
	}
	for day := range 10 {
		c.town.now += minutesPerDay
		x := c.town.heartTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "heart/open", Intent: "personal"}}).payload.Dialogue
		if x.Loop[0] == "" {
			continue // Not today.
		}
		t.Log(day, x.Words, "/", x.Reply, "/", strings.Join(x.Loop[:], " / "))
		if strings.Contains(strings.Join(x.Loop[:], ""), "{") {
			t.Fatal("an unfilled slot")
		}
		return
	}
	t.Fatal("townsfolk never talked one through")
}
