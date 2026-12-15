// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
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

// An outgoing person, greeted, offers their news unasked, once; an
// introvert just says hello.
func TestOutgoingPeopleOfferNews(t *testing.T) {
	t.Parallel()
	offered := 0
	for seed := range int64(12) {
		c, found := untilFound(t, seed) // The morning after a night with something to tell.
		if !found {
			continue
		}
		b := c.town
		var who string
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			e := b.Entities[id]
			if _, ok := b.outgoingNews(player, id); ok && e.aware() && !(b.hasGrief() && b.mourns(id) != "" && b.griefWay(id) == griefQuiet) {
				who = id
				break
			}
		}
		if who == "" {
			continue
		}
		moveTo(b, player, Placement{Cell: b.Entities[who].Placement.Cell})
		r := sayTo(t, c, who, "hello-1", helloLine)
		if r.Status != "accepted" || !strings.Contains(r.Message, "Have you heard? At ") && !strings.Contains(r.Message, "I keep thinking about last night. At ") {
			t.Fatal(seed, "no news unasked", r.Message)
		}
		offered++
		first := r.Message
		news := func(m string) string { return m[max(0, strings.Index(m, " At ")):] }
		if r := sayTo(t, c, who, "hello-2", helloLine); strings.Contains(r.Message, " At ") && news(r.Message) == news(first) {
			t.Fatal(seed, "the same news twice", r.Message)
		}
		if !restores(t, c.town, c) {
			t.Fatal(seed, c.town.Validate())
		}
		e := c.town.Entities[who]
		e.Outgoing = introvertedLevel // Not saved: only to ask what an introvert would do.
		c.town.Entities[who] = e
		if _, ok := c.town.outgoingNews(player, who); ok {
			t.Fatal(seed, "an introvert offered news unasked")
		}
	}
	if offered < 4 {
		t.Fatal("news offered in only", offered, "towns")
	}
}

// An introvert trusts someone they know a step more for a quiet word, once
// a day; not with someone else in earshot, and not for an outgoing person.
func TestAQuietWord(t *testing.T) {
	t.Parallel()
	c := townWith(t, 3, TownVillage, 0, -1, nil)
	b := c.town
	var who string
	for n := 1; n <= b.townsfolkCount() && who == ""; n++ {
		if id := b.TownsfolkID(n); b.Entities[id].Outgoing <= introvertedLevel && !b.isChild(id) {
			who = id
		}
	}
	if who == "" {
		t.Fatal("no introvert in town")
	}
	home := b.homeOf(who)
	for _, id := range home.household() {
		if id != who {
			moveTo(b, id, Placement{Cell: home.Outside}) // Out of earshot.
		}
	}
	moveTo(b, who, Placement{Cell: home.Entry})
	moveTo(b, player, Placement{Cell: home.Entry})
	if r := c.Submit(player, spatialProposal(c, "hi", ActionIntroduce, ActionArgs{Target: who})); r.Status != "accepted" {
		t.Fatal(r)
	}
	before := c.town.Entities[who].Trust[player]
	for i := range 2 {
		moveTo(c.town, who, Placement{Cell: home.Entry})
		if r := sayTo(t, c, who, fmt.Sprint("quiet-", i), helloLine); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if got := c.town.Entities[who].Trust[player]; got != before+1 {
		t.Fatal("a quiet word, said twice in a day, gave trust", before, "->", got)
	}
	// Someone else within earshot: not a quiet word.
	other := c.town.TownsfolkID(1)
	if other == who || home.livesIn(other) {
		other = c.town.TownsfolkID(c.town.townsfolkCount())
	}
	moveTo(c.town, other, Placement{Cell: home.Entry})
	moveTo(c.town, who, Placement{Cell: home.Entry})
	q := c.town.Entities[who]
	q.QuietWord = nil
	c.town.Entities[who] = q
	if c.town.quietWord(c.scope, player, who) {
		t.Fatal("a quiet word with someone else beside them")
	}
	moveTo(c.town, other, Placement{Cell: home.Outside})
	if !c.town.quietWord(c.scope, player, who) {
		t.Fatal("no quiet word alone")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
	q.Outgoing = outgoingLevel // Not saved: only to ask what an outgoing person would do.
	c.town.Entities[who] = q
	if c.town.quietWord(c.scope, player, who) {
		t.Fatal("an outgoing person counted a quiet word")
	}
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
		if slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Line == BreadLine }) {
			t.Fatal(seed, "bread with the grieving")
		}
		warmth := b.Entities[who].Affection[player]
		r := sayTo(t, c, who, "sorry", choices[0].Line)
		if r.Status != "accepted" || !strings.Contains(r.Message, b.griefReply(player, who, b.Mystery.Victim)) || strings.Contains(r.Message, "Thank") {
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
