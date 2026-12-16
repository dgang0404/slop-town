// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func complaintsIn(c *Coordinator) []Event {
	var out []Event
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Complaint {
			out = append(out, e)
		}
	}
	return out
}

func irritate(c *Coordinator, id string, level int) {
	e := c.town.Entities[id]
	e.Irritated, e.IrritatedFade = level, 6*60
	c.town.Entities[id] = e
}

func choiceWith(choices []DialogueChoice, intent, to string) *DialogueChoice {
	for i := range choices {
		if choices[i].Line.Intent == intent && (to == "" || choices[i].Line.To == to) {
			return &choices[i]
		}
	}
	return nil
}

// An irritated resident complains at the table's talk instead of the usual
// question. It eases them and they like the listener for hearing it out. On
// seed 134 it wears on the clerk, who complains back two hours later, and
// then the table is calm for the rest of the day.
func TestResidentsComplainAtTheTable(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c, irritated := irritatedDay(t, 134) // Seed 221 until the workplace had its own floor.
	got := complaintsIn(c)
	if len(got) != 2 || got[0].Tick != 2 || got[0].ActorID != guest || got[0].Payload.Target != clerk ||
		got[1].Tick != 125 || got[1].ActorID != clerk || got[1].Payload.Target != guest {
		t.Fatal(got)
	}
	if x := got[0].Payload.Dialogue; x.Words != complaintWords || x.Reply != complaintReply || x.Statement.Intent != "aside" {
		t.Fatal(x)
	}
	if irritated[2] != [2]int{0, 1} {
		t.Fatal(named(c.town, "after the guest complained"), irritated[2])
	}
	for tick := int64(125); tick < 660; tick++ {
		if irritated[tick] != [2]int{} {
			t.Fatal("still irritated at", tick, irritated[tick])
		}
	}
	if len(tableTalkOvers(c)) != 0 {
		t.Fatal("someone talked over instead of complaining", tableTalkOvers(c))
	}
	b := c.town
	// Each warms to the other at least a step; a warm listener sooner (affection.go).
	if b.Entities[guest].Affection[clerk] < 1 || b.Entities[clerk].Affection[guest] < 1 {
		t.Fatal(b.Entities[guest].Affection, b.Entities[clerk].Affection)
	}
	// Each remembers it in their own words.
	var guestNote, clerkNote NotebookEntry
	for _, e := range b.Notebooks[guest] {
		if e.Complaint && e.Tick == 2 {
			guestNote = e
		}
	}
	for _, e := range b.Notebooks[clerk] {
		if e.Complaint && e.Tick == 2 {
			clerkNote = e
		}
	}
	if w := b.tableWords(guestNote, guest, ""); w != named(c.town, "I complained to the clerk about being talked over.") {
		t.Fatal(w)
	}
	if w := b.tableWords(clerkNote, clerk, ""); w != named(c.town, "The guest complained to me about being talked over.") {
		t.Fatal(w)
	}
	if w := b.asideWords(NotebookEntry{Subject: guest, Target: clerk, Aside: true, Complaint: true}); w != named(c.town, "I heard the guest complaining at the other table.") {
		t.Fatal(w)
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// The player can hear out someone they just heard complain. The complainer
// calms, likes the player for listening and thanks them, which pleases the
// player and warms them to the complainer.
func TestHearingSomeoneOut(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullFeelingsTown(t, 2) // On seed 2 the guest opens the table's talk (seed 42 until the workplace had its own floor).
	irritate(c, guest, 2)
	beside := c.town.Entities[guest].Placement.Cell // By the table, east of it.
	beside.X++
	moveTo(c.town, player, Placement{Cell: beside})
	for len(complaintsIn(c)) == 0 && c.clock.Tick() < 30 {
		waitUntilTick(t, c, c.clock.Tick()+1)
	}
	if got := complaintsIn(c); len(got) != 1 || got[0].ActorID != guest {
		t.Fatal(got)
	}
	choices, err := c.TableChoices(player)
	if err != nil {
		t.Fatal(err)
	}
	hear := choiceWith(choices, hearOutIntent, guest)
	if hear == nil || hear.Words != named(c.town, "Hear the guest out: “That sounds hard. What happened?”") || choiceWith(choices, complainIntent, "") != nil {
		t.Fatal(choices)
	}
	before := c.town.Entities[guest].Irritated
	r := c.Submit(player, spatialProposal(c, "hear", ActionAskTable, ActionArgs{Speech: hear.Line}))
	if r.Status != "accepted" || !strings.HasPrefix(r.Message, named(c.town, "You turn to the guest. “That sounds hard. What happened?”\nThe guest tells you about it, then says, “Thanks for listening.”")) {
		t.Fatal(r)
	}
	b := c.town
	g, me := b.Entities[guest], b.Entities[player]
	if g.Irritated != before-1 || g.Affection[player] < 1 || me.Affection[guest] < 1 || me.HeardComplaints != 1 { // At least a step; a warm nature sooner (affection.go).
		t.Fatal(g.Irritated, g.Affection, me.Affection, me.HeardComplaints)
	}
	t.Logf("tick %d: player pleased %d, irritated %d", c.clock.Tick(), me.Pleased, me.Irritated)
	if me.Pleased == 0 && me.Irritated == 0 {
		t.Fatal("neither pleased nor worn")
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if last := pages[len(pages)-1].Conversation; !last.HeardOut || last.With != c.town.Entities["town/guest"].Name {
		t.Fatal(last)
	}
	// The line is gone a turn later.
	waitUntilTick(t, c, c.clock.Tick()+1)
	if choices, _ := c.TableChoices(player); choiceWith(choices, hearOutIntent, "") != nil {
		t.Fatal("still offered", choices)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// An irritated player can complain to someone at the table. It eases them a
// step, or two if they like the listener, and they warm to the listener.
func TestThePlayerComplains(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	for _, liked := range []bool{false, true} {
		c := fullFeelingsTown(t, 42)
		midPlayer(c)
		walkTo(t, c, South, South)
		if choices, _ := c.TableChoices(player); choiceWith(choices, complainIntent, "") != nil {
			t.Fatal("a calm player can complain")
		}
		irritate(c, player, 2)
		if liked {
			me := c.town.Entities[player]
			me.Affection = map[string]int{guest: likedLevel}
			c.town.Entities[player] = me
		}
		choices, err := c.TableChoices(player)
		if err != nil {
			t.Fatal(err)
		}
		line := choiceWith(choices, complainIntent, guest)
		if line == nil || line.Words != named(c.town, "Complain to the guest: “Someone talked right over me earlier. It's still bothering me.”") {
			t.Fatal(choices)
		}
		r := c.Submit(player, spatialProposal(c, "complain", ActionAskTable, ActionArgs{Speech: line.Line}))
		if r.Status != "accepted" || !strings.HasPrefix(r.Message, named(c.town, "You tell the guest, “Someone talked right over me earlier. It's still bothering me.”\nThe guest replies, “That sounds hard.”")) {
			t.Fatal(r)
		}
		me, g := c.town.Entities[player], c.town.Entities[guest]
		want := 1
		if liked {
			want = 0
		}
		if me.Irritated != want || me.Affection[guest] != map[bool]int{false: 1, true: likedLevel + 1}[liked] || g.HeardComplaints != 1 {
			t.Fatal(liked, me.Irritated, me.Affection, g.HeardComplaints)
		}
		pages, err := c.Journal(player)
		if err != nil {
			t.Fatal(err)
		}
		if last := pages[len(pages)-1].Conversation; !last.Complained || last.With != c.town.Entities["town/guest"].Name {
			t.Fatal(last)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected the save")
		}
	}
}

// Complaining wears on a listener more the more of it they have heard lately,
// and more if they are irritated already. It fades on town time.
func TestComplainingWearsOnTheListener(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	b := fullFeelingsTown(t, 42).town
	count := func() (n int) {
		for tick := int64(1); tick <= 400; tick++ {
			if b.wearsOn(guest, tick) {
				n++
			}
		}
		return n
	}
	fresh := count()
	g := b.Entities[guest]
	g.HeardComplaints, g.HeardComplaintsFade = 2, 6*60
	b.Entities[guest] = g
	heard := count()
	g.Irritated, g.IrritatedFade = 1, 6*60
	b.Entities[guest] = g
	cross := count()
	t.Log(fresh, heard, cross)
	if fresh == 0 || fresh >= heard || heard >= cross || cross != 400 {
		t.Fatal(fresh, heard, cross)
	}
	fade(&g.HeardComplaints, &g.HeardComplaintsFade, b.irritatedStep())
	if g.HeardComplaints != 2 || g.HeardComplaintsFade != 6*60-1 {
		t.Fatal(g.HeardComplaints, g.HeardComplaintsFade)
	}
	for _, bad := range []SpatialEntity{
		{Kind: Actor, HeardComplaints: 1},
		{Kind: Actor, HeardComplaints: 4, HeardComplaintsFade: 1},
		{Kind: Item, HeardComplaints: 1, HeardComplaintsFade: 1},
	} {
		if b.validHeardComplaints(bad) {
			t.Fatal(bad)
		}
	}
}
