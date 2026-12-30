// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A line that promises a follow-up leaves one owed, and it can be settled
// (owner, 24 December 2026: "give them real follow-ups"): brought up by the
// one who owes it, or asked after by the one it's owed to, in its own words,
// with what it leads to, within its while and not outside it. The same for
// the player and the townsfolk.
func TestWhatsPromisedIsFollowedUp(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	b.now += 2 * minutesPerDay
	me := b.playerID()
	var folk []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.Entities[id].Dead {
			folk = append(folk, id)
		}
	}
	if len(folk) < 6 {
		t.Fatal("too few grown townsfolk")
	}
	in := func(list, words string) bool { // Said from this list, its slots filled.
		return slices.ContainsFunc(b.wordList(list), func(w string) bool {
			return regexp.MustCompile("^" + regexp.MustCompile(`\\\{[^}]*\\\}`).ReplaceAllString(regexp.QuoteMeta(w), ".+") + "$").MatchString(words)
		})
	}
	start := b.now

	// Said: the lines that promise something leave it owed, by the one who said it.
	loop := func(kind, id, other string) *TalkLoop {
		return &TalkLoop{With: other, Kind: kind, Key: "k", Keep: b.loopKeep(kind, id, other), At: b.now}
	}
	later := func(l *TalkLoop, move string) { // A key where this turn says later.
		for i := range 2000 {
			if l.Key = fmt.Sprint("test/", l.Kind, "/", i); b.saysLater(folk[0], l, move) {
				return
			}
		}
		t.Fatal("no key for", l.Kind, move)
	}
	a, z := folk[0], folk[1]
	l := loop("tale", a, z)
	later(l, "end")
	words, reply, _ := b.loopRound(a, z, l, "end")
	if !in("tale_end_later", words) || !in("tale_end_later_back", reply) {
		t.Fatal("a tale's end that leaves more didn't come from its lists:", words, "/", reply)
	}
	if _, ok := b.owedTo(a, z); ok {
		t.Fatal("the rest of a story owed straight away, before any while has passed")
	}
	b.now += 61
	if o, ok := b.owedTo(a, z); !ok || o.Kind != owedTale {
		t.Fatal("the rest of a story isn't owed")
	}
	b.now = start
	// The other places a line promises something: a key where the turn says later, and goes as asked.
	said := func(kind, move string, well bool, bad int, owing, owedKind, list string) {
		id, other := folk[2], folk[3]
		for i := range 4000 {
			l := loop(kind, id, other)
			l.Key, l.Bad = fmt.Sprint("test/", kind, "/", move, "/", i), bad
			check := move
			if bad > 0 {
				check = "closes"
			}
			sayer := id
			if owing == "other" {
				sayer = other
			}
			if move != "promise" && !b.saysLater(sayer, l, check) || move != "end" && b.goesWell(l, id, other, move) != well {
				continue
			}
			words, reply, _ := b.loopRound(id, other, l, move)
			who, to := id, other
			if owing == "other" {
				who, to = other, id
			}
			if list != "" && !in(list, words) && !strings.Contains(reply, strings.SplitN(b.wordList(list)[0], "{", 2)[0]) && !slices.ContainsFunc(b.wordList(list), func(w string) bool { return strings.Contains(reply, w) || in(list, reply) }) {
				t.Fatal(kind, move, "didn't say a line from", list, ":", words, "/", reply)
			}
			b.now += owedWindow[owedKind][0]
			if o, ok := b.owedTo(who, to); !ok || o.Kind != owedKind {
				t.Fatal(kind, move, "left nothing owed:", words, "/", reply, b.Entities[who].Owing)
			}
			if owedKind == owedFlirt {
				o, _ := b.owedTo(who, to)
				want := b.loopAnswer(words, "flirt_ask_warm", o.Key, 0, map[string]string{})
				for _, part := range []string{"", "_remind_back"} {
					got := b.owedWords(o, part, 0)
					if !strings.Contains(got, words) || !strings.Contains(got, want) || strings.Contains(got, "{") {
						t.Fatalf("promised an answer to %q, got %q, wanted %q", words, got, want)
					}
				}
			}
			b.settle(who, to, owedKind)
			b.now = start
			return
		}
		t.Fatal("no key for", kind, move)
	}
	said("haggle", "end", true, 0, "id", owedHaggle, "haggle_end_later")
	said("comfort", "end", true, 0, "id", owedCheckIn, "comfort_end_later")
	said("flirt", "ask", true, 0, "other", owedFlirt, "flirt_ask_later")
	said("gossip", "ask", true, 0, "other", owedGossip, "gossip_ask_later")
	said("bye", "promise", true, 0, "id", owedVisit, "")
	said("bye", "onemore", false, 1, "other", owedExplain, "bye_closes_later")
	said("plan", "idea", false, 1, "other", owedPlan, "plan_closes_later")

	// Each kind, brought up between townsfolk: the right words, settled, and what it leads to.
	for i, kind := range owedKinds {
		owing, owed := folk[2+i%3], folk[(3+i)%len(folk)]
		if owing == owed {
			owed = folk[0]
		}
		keep := map[string]string{}
		switch kind {
		case owedHaggle:
			shop := b.Businesses[0].FloorID
			keep["haggle_ware"], keep["!shop"], keep["!off"] = "loaf", shop, "10"
			for _, id := range []string{owing, owed} {
				e := b.Entities[id]
				e.Placement = Placement{Cell: CellPosition{FloorID: shop, X: 1, Y: 1}} // Both in the shop.
				b.Entities[id] = e
			}
		case owedGossip:
			keep = b.loopKeep("gossip", owed, owing)
			if keep["!who"] == "" {
				continue // Nobody both know to gossip about.
			}
		case owedFlirt:
			owing, owed = "", ""
			for _, x := range folk {
				for _, y := range folk {
					if owing == "" && x != y && b.canFancy(x, y) {
						owing, owed = x, y
					}
				}
			}
			if owing == "" {
				t.Fatal("nobody who could fancy anyone")
			}
		}
		b.owe(owing, owed, kind, "test/"+kind, keep)
		b.now += owedWindow[kind][0]
		choices := b.owedChoices(owing, owed)
		if len(choices) == 0 || choices[0].Line.Topic != owedTopic+kind {
			t.Fatal(kind, "isn't offered to the one who owes it:", choices)
		}
		if r := b.owedChoices(owed, owing); len(r) == 0 || r[0].Line.Topic != owedRemindTopic+kind {
			t.Fatal(kind, "can't be asked after by the one it's owed to:", r)
		}
		if got, ok := owedPriority(b.socialChoices(owing, owed)); !ok || got.Line.Topic != owedTopic+kind {
			t.Fatal(kind, "isn't what a townsperson brings up first")
		}
		moodBefore := b.Entities[owed].Mood
		x := b.owedTalk(owing, owed, choices[0]).payload.Dialogue
		t.Log(kind, ":", x.Words, "/", x.Reply)
		if kind == owedGossip {
			if !strings.Contains(x.Words, keep["gossip_who"]) || !slices.ContainsFunc(b.wordList("owed_gossip"), func(w string) bool {
				return strings.HasPrefix(x.Words, strings.SplitN(w, "{", 2)[0]) && len(x.Words) > len(w)
			}) {
				t.Fatal("gossip told later isn't brought back and then told:", x.Words)
			}
		} else if !in("owed_"+kind, x.Words) {
			t.Fatal(kind, "wasn't said in its own words:", x.Words)
		}
		replies := []string{"owed_" + kind + "_back"}
		if kind == owedPlan {
			replies = []string{"owed_plan_yes", "owed_plan_no"}
		}
		if !slices.ContainsFunc(replies, func(list string) bool { return in(list, x.Reply) }) {
			t.Fatal(kind, "wasn't answered in words that fit it:", x.Reply)
		}
		if _, ok := b.owedTo(owing, owed); ok {
			t.Fatal(kind, "is still owed once settled")
		}
		switch kind {
		case owedCheckIn:
			if b.Entities[owed].Mood <= moodBefore && moodBefore < maxMood {
				t.Fatal("looked in on as promised, their mood didn't lift")
			}
		case owedHaggle:
			if h := b.Entities[owing].Haggled; h == nil || h.Ware != "loaf" || h.Off != 10 || h.Day != townDay(b.now) {
				t.Fatal("back for the ware, the price haggled doesn't stand:", h)
			}
		case owedPlan:
			if in("owed_plan_yes", x.Reply) != (b.Entities[owing].OutTogether != nil) && b.freeForTrip(owed) {
				t.Fatal("a plan taken up after all didn't send them out, or one turned down did")
			}
		}
		b.now = start
	}

	// Asked after: the one who owes it answers there and then.
	b.owe(folk[4], folk[5], owedTale, "test/remind", nil)
	b.now += 2 * 60
	r := b.owedChoices(folk[5], folk[4])
	x := b.owedTalk(folk[5], folk[4], r[0]).payload.Dialogue
	if !in("owed_tale_remind", x.Words) || !in("owed_tale_remind_back", x.Reply) {
		t.Fatal("asked after the rest of a story, it wasn't told:", x.Words, "/", x.Reply)
	}
	if _, ok := b.owedTo(folk[4], folk[5]); ok {
		t.Fatal("told when asked, the story's still owed")
	}
	// Past its while, it lapses.
	b.owe(folk[4], folk[5], owedExplain, "test/lapse", nil)
	b.now += owedWindow[owedExplain][1] + 1
	if _, ok := b.owedTo(folk[4], folk[5]); ok || len(b.owedChoices(folk[5], folk[4])) != 0 {
		t.Fatal("a follow-up long past its while can still be settled")
	}
	b.now = start

	// The player owes a visit: it's on their menu, under Greet, and saying it settles it.
	y := folk[1]
	b.owe(me, y, owedVisit, "test/visit", nil)
	b.now += owedWindow[owedVisit][0]
	menu := b.OpeningChoices(b.socialChoices(me, y))
	i := slices.IndexFunc(menu, func(c DialogueChoice) bool { return c.Line.Topic == owedTopic+owedVisit })
	if i < 0 || menu[i].Group != b.phrase("talk-act-greet", "Greet…") {
		t.Fatal("the player's promised visit isn't under Greet:", i)
	}
	b.owedTalk(me, y, menu[i])
	if _, ok := b.owedTo(me, y); ok {
		t.Fatal("the player's visit made, it's still owed")
	}
	b.now = start

	// A townsperson owes the player a yes or no to going out: they come to find them, and the player answers.
	b.owe(y, me, owedPlan, "test/plan", nil)
	b.now += owedWindow[owedPlan][0]
	if b.owedDue(y) != "" {
		t.Fatal("a plan is gone out to find someone for, though it's for here and now")
	}
	effect := b.owedTalk(y, me, b.owedChoices(y, me)[0])
	if !in("owed_plan", effect.payload.Dialogue.Words) {
		t.Fatal("the plan wasn't brought up:", effect.payload.Dialogue.Words)
	}
	answers := b.owedChoices(me, y)
	if len(answers) != 2 || answers[0].Line != OwedYesLine || !in("owed_plan_yes", answers[0].Words) {
		t.Fatal("the player can't answer the plan:", answers)
	}
	b.owedTalk(me, y, answers[0])
	if b.Entities[me].Thread != nil || b.freeForTrip(me) && b.freeForTrip(y) && b.Entities[me].OutTogether == nil {
		t.Fatal("the player's yes didn't send them out together")
	}
	b.now = start

	// A townsperson who owes the player the end of a story goes out to find them, and tells it on finding them.
	w := folk[3]
	b.owe(w, me, owedTale, "test/seek", nil)
	b.now += owedWindow[owedTale][0]
	if b.owedDue(w) != me {
		t.Fatal("they don't mean to find the player to finish the story")
	}
	found, ok := b.sorryVisit(w, me)
	if !ok || found.payload.Verdict != seekForOwed || !in("owed_tale", found.payload.Dialogue.Words) || !strings.Contains(found.payload.Body, found.payload.Dialogue.Words) {
		t.Fatal("found, they didn't finish the story:", found.payload.Verdict, found.payload.Body)
	}
	t.Log("came back:", found.payload.Body)
	if _, ok := b.owedTo(w, me); ok {
		t.Fatal("told the player, the story's still owed")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
}
