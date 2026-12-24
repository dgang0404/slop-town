// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A thread goes four lines deep and holds together: the player opens it,
// hears the reply, then chooses how to lead on and hears the last word;
// townsfolk talk one through in one go (threads.go).
func TestConversationThreads(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	me := b.playerID()
	other := ""
	for _, id := range b.townsfolkIDs() {
		if b.knowsForTalk(me, id) && !b.isChild(id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("the player knows nobody to talk with in this town")
	}
	opener := b.threadChoices(me, other)
	if len(opener) != 1 || !strings.HasPrefix(opener[0].Line.Topic, threadTopic) || strings.Contains(opener[0].Words, "{") {
		t.Fatal("no thread to open:", opener)
	}
	open := b.threadTalk(me, other, opener[0])
	b.Entities[me] = open.entity
	x := open.payload.Dialogue
	if x.Words != opener[0].Words || x.Reply == "" || strings.Contains(x.Reply, "{") || b.Entities[me].Thread == nil {
		t.Fatalf("the opener wasn't answered or kept: %+v", x)
	}
	on := b.threadChoices(me, other)
	if len(on) != 2 || on[0].Line != ThreadOnLine {
		t.Fatal("no way to lead on:", on)
	}
	led := b.threadTalk(me, other, on[0])
	b.Entities[me] = led.entity
	if led.payload.Dialogue.Words != on[0].Words || led.payload.Dialogue.Reply == "" || b.Entities[me].Thread != nil {
		t.Fatalf("leading on didn't end the thread: %+v", led.payload.Dialogue)
	}
	for list, word := range open.entity.Thread.Keep {
		if strings.Contains(b.Phrases["words-thread_"+open.entity.Thread.Kind+"_on_curious"], "{~"+list+"}") && !strings.Contains(on[0].Words, word) {
			t.Fatal("the thread lost its thread:", x.Words, "/", on[0].Words)
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// Two townsfolk talk a thread through.
	a, z := b.TownsfolkID(1), b.TownsfolkID(2)
	kinds := map[string]bool{}
	for day := range int64(12) {
		b.now += day * minutesPerDay
		c := b.threadChoices(a, z)
		if len(c) == 0 || strings.HasPrefix(c[0].Line.Topic, threadBackTopic) {
			withTraits(b, a, func(e *SpatialEntity) { e.ThreadBack = nil }) // Coming back to one: TestComingBackToAThread.
			continue
		}
		y := b.threadTalk(a, z, c[0]).payload.Dialogue
		if y.Reply == "" || y.ThreadOn == "" || y.ThreadLast == "" || strings.Contains(y.Words+y.Reply+y.ThreadOn+y.ThreadLast, "{") {
			t.Fatalf("a townsfolk thread wasn't talked through: %+v", y)
		}
		kinds[c[0].Line.Topic] = true
		t.Log(y.Words, "/", y.Reply, "/", y.ThreadOn, "/", y.ThreadLast)
	}
	if len(kinds) < 2 {
		t.Fatal("always the same kind of thread:", kinds)
	}
}

// Through the coordinator: the player's opener is accepted, the talk menu
// is set to open again with the line that leads on, and leading on ends it.
func TestAThreadInPlay(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	other := ""
	for _, id := range b.townsfolkIDs() {
		if b.knowsForTalk(me, id) && !b.isChild(id) && !b.Entities[id].Dead {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("the player knows nobody in this town")
	}
	f := b.Entities[other]
	f.Placement, f.Asleep = b.Entities[me].Placement, false
	f.Placement.Cell.X++
	if !b.isFloorCell(f.Placement.Cell) {
		f.Placement.Cell.X -= 2
	}
	b.Entities[other] = f
	opener := b.threadChoices(me, other)
	if len(opener) == 0 {
		t.Fatal("no thread to open")
	}
	r := c.Submit(me, spatialProposal(c, "open", ActionSpeak, ActionArgs{Target: other, Speech: opener[0].Line}))
	if r.Status != "accepted" || r.TalkWith != other || r.TalkAbout != ThreadOnLine || !strings.Contains(r.Message, opener[0].Words) {
		t.Fatalf("the opener wasn't taken up: %s %q %v", r.Status, r.Message, r.TalkAbout)
	}
	r = c.Submit(me, spatialProposal(c, "on", ActionSpeak, ActionArgs{Target: other, Speech: ThreadOnLine}))
	if r.Status != "accepted" || c.town.Entities[me].Thread != nil {
		t.Fatalf("leading on failed: %s %q", r.Status, r.Message)
	}
	t.Log(r.Message)
}

// A townsperson opens a thread with the player, who answers in their own
// words: a reply, the townsperson leads on, then the player's last word.
func TestATownspersonOpensAThread(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	other := ""
	for _, id := range b.townsfolkIDs() {
		if b.knowsForTalk(id, me) && !b.isChild(id) && !b.Entities[id].Dead {
			other = id
			break
		}
	}
	if other == "" {
		t.Skip("nobody knows the player in this town")
	}
	f := b.Entities[other]
	f.Placement, f.Asleep, f.WakeAt = b.Entities[me].Placement, false, 0
	f.Placement.Cell.X++
	if !b.isFloorCell(f.Placement.Cell) {
		f.Placement.Cell.X -= 2
	}
	b.Entities[other] = f
	opener := b.threadChoices(other, me)
	if len(opener) == 0 {
		t.Fatal("no thread for them to open")
	}
	open := b.threadTalk(other, me, opener[0])
	if open.payload.Dialogue.Words == "" || open.payload.Dialogue.Reply != "" || b.Entities[me].Thread == nil || b.Entities[me].Thread.Step != "reply" {
		t.Fatalf("the player wasn't left to answer: %+v", open.payload.Dialogue)
	}
	replies := b.threadChoices(me, other)
	if len(replies) != 2 || replies[0].Line != ThreadReplyLine {
		t.Fatal("no reply to choose:", replies)
	}
	r := c.Submit(me, spatialProposal(c, "reply", ActionSpeak, ActionArgs{Target: other, Speech: ThreadReplyLine}))
	if r.Status != "accepted" || r.TalkAbout != ThreadLastLine || c.town.Entities[me].Thread.Step != "last" {
		t.Fatalf("the reply wasn't led on from: %s %q", r.Status, r.Message)
	}
	r = c.Submit(me, spatialProposal(c, "last", ActionSpeak, ActionArgs{Target: other, Speech: ThreadLastLine}))
	if r.Status != "accepted" || c.town.Entities[me].Thread != nil {
		t.Fatalf("the last word didn't end it: %s %q", r.Status, r.Message)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Someone who asked more in a warm thread comes back to it on a later day,
// within a week: the other says whether it happened, the player in their
// own words.
func TestComingBackToAThread(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	me := b.playerID()
	a := ""
	for _, id := range b.townsfolkIDs() {
		if b.knowsForTalk(id, me) && !b.isChild(id) {
			a = id
			break
		}
	}
	z := b.TownsfolkID(1)
	if z == a {
		z = b.TownsfolkID(2)
	}
	if a == "" {
		t.Skip("nobody knows the player in this town")
	}
	keep := map[string]string{}
	b.threadLine("plans", "reply_warm", "k", keep)
	b.keepToComeBack(a, z, "plans", keep)
	if c := b.threadChoices(a, z); len(c) > 0 && strings.HasPrefix(c[0].Line.Topic, threadBackTopic) {
		t.Fatal("came back to it the same day")
	}
	b.now += minutesPerDay
	c := b.threadChoices(a, z)
	if len(c) == 0 || !strings.HasPrefix(c[0].Line.Topic, threadBackTopic) || !strings.Contains(c[0].Words, keep["thread_plan"]) {
		t.Fatal("didn't come back to it, or lost its words:", c, keep)
	}
	x := b.threadTalk(a, z, c[0]).payload.Dialogue
	if x.Reply == "" || b.Entities[a].ThreadBack != nil {
		t.Fatalf("not answered, or kept after: %+v", x)
	}
	t.Log(x.Words, "/", x.Reply)
	// With the player, who answers.
	b.keepToComeBack(a, me, "food", keep)
	b.now += minutesPerDay
	b.threadTalk(a, me, b.threadChoices(a, me)[0])
	if th := b.Entities[me].Thread; th == nil || th.Step != "back" {
		t.Fatal("the player wasn't left to answer")
	}
	answers := b.threadChoices(me, a)
	if len(answers) != 2 || answers[0].Line != ThreadBackLine {
		t.Fatal("no answer to choose:", answers)
	}
	b.threadTalk(me, a, answers[1])
	if b.Entities[me].Thread != nil {
		t.Fatal("the answer didn't end it")
	}
	b.now += 7 * minutesPerDay
	b.keepToComeBack(a, z, "news", keep)
	b.now += 8 * minutesPerDay // Past anyone's pace (followUpDays).
	if c := b.threadChoices(a, z); len(c) > 0 && strings.HasPrefix(c[0].Line.Topic, threadBackTopic) {
		t.Fatal("came back to it after a week")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Some townsfolk talk of the Underslop and the deep road, even in the base
// game: the curious and a few with a past brush with it, not everyone.
func TestSomeTalkOfTheUnderslop(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	if !slices.Contains(b.threadKinds(), "underslop") {
		t.Fatal("no Underslop thread")
	}
	some, all := 0, b.townsfolkCount()
	for n := 1; n <= all; n++ {
		if b.speaksOfUnderslop(b.TownsfolkID(n)) {
			some++
		}
	}
	if some == 0 || some == all {
		t.Fatalf("%d of %d talk of the Underslop", some, all)
	}
	for n := 1; n <= all; n++ {
		id := b.TownsfolkID(n)
		for day := range int64(40) {
			b.now = day * 1440
			kind, words, _ := b.threadOpener(id, b.TownsfolkID(1+n%all))
			if kind == "underslop" && !b.speaksOfUnderslop(id) {
				t.Fatalf("%s opens the Underslop with no reason to: %s", id, words)
			}
			if strings.Contains(words, "{") || strings.Contains(words, "_") {
				t.Fatalf("an unfilled line: %s", words)
			}
		}
	}
}

// A question about a meal fits the hour it's asked (owner, 24 December 2026:
// "Had lunch yet?" was asked at nine at night): the timeless questions, and
// those for this part of the day, and never another part's.
func TestFoodTalkFitsTheHour(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	parts := []string{"morning", "midday", "afternoon", "evening"}
	for _, when := range parts {
		if !b.hasWordList("thread_food_open_" + when) {
			t.Fatal("no food questions for", when)
		}
	}
	for _, hour := range []int64{7, 12, 15, 19, 21, 23} {
		b.now = hour * 60
		now := b.mealPart(b.now)
		for i := range 40 {
			said := b.threadLine("food", "open", fmt.Sprintf("hour/%d/%d", hour, i), nil)
			for _, other := range parts {
				if other != now && slices.Contains(b.wordList("thread_food_open_"+other), said) && !slices.Contains(b.wordList("thread_food_open_"+now), said) {
					t.Fatalf("at %d:00 (%s), a %s question: %q", hour, now, other, said)
				}
			}
		}
	}
}

// Someone cool toward the one talking answers warmly less often than
// someone fond of them (owner, 24 December 2026, from the talk printouts).
func TestACoolListenerRarelyAnswersWarmly(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	other := "town/" + b.staffPosts()[1].LocalID()
	warmFor := func(liking int) int {
		withTraits(b, other, func(e *SpatialEntity) {
			e.Warm = traitMiddle
			e.Affection = map[string]int{player: liking}
			e.AffectionFade = b.renewed(nil, e.Affection, player, b.affectionStepOf(other))
		})
		n := 0
		for tick := range int64(400) {
			b.now = tick
			if b.warmReply(other, player) {
				n++
			}
		}
		return n
	}
	cool, fond := warmFor(2), warmFor(fondLevel+1)
	if cool*2 > fond {
		t.Fatalf("warm replies: %d when cool, %d when fond", cool, fond)
	}
}
