// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Conversation threads (docs/plans/follow-ups.md, part 4: deep as well as
// wide). A thread is four lines between two people: an opener, a reply,
// a line that leads on and a last word. The reply is warm or cool by the
// listener's nature and how they get on; the line that leads on asks more or
// lets it go, by the speaker's nature, or the player's choice; the last word
// follows from both. Each line's words come from a list whose words hold
// nested slots, and the thread keeps a list's word all through it, so the
// talk holds together. Townsfolk talk a thread through in one go; the player
// opens one and then chooses how to lead on.

const (
	threadTopic      = "thread/" // An opener: "thread/news". The intent is "personal", like other small talk.
	threadOnTopic    = "thread-on/"
	threadReplyTopic = "thread-reply/" // The player's reply to a thread a townsperson opened: warm or cool.
	threadLastTopic  = "thread-last/"  // And their last word.
	threadBackTopic  = "thread-back/"  // Coming back to a thread on a later day.
	threadBackReply  = "thread-back-reply/"
	threadTarget     = 10 // A warm reply, or asking more: a d20 check against this.
	threadFondBonus  = 3  // On a warm reply: for being fond of the one talking, or against for being cool toward them.
	threadFresh      = 10 // Minutes a thread the player opened stays open.
)

// TalkThread is a thread the player is in the middle of. Step is what's
// theirs to say next: "" to lead on from one they opened; "reply" or
// "last" in one a townsperson opened with them.
type TalkThread struct {
	With, Kind string
	Step       string            `json:",omitempty"`
	Key        string            `json:",omitempty"` // What its lines are seeded on, when someone else opened it.
	Keep       map[string]string `json:",omitempty"`
	Warm       bool              `json:",omitempty"`
	At         int64
}

var threadIDs = []string{"thread-kinds"}

// threadParts are the lines of a thread, each with its own list of words.
var threadParts = []string{"open", "reply_warm", "reply_cool", "on_curious", "on_shrug", "last_warm", "last_cool", "back_open", "back_done", "back_not"}

// threadLists are the word lists the threads draw on, for laterPhraseIDs.
func threadLists() []string {
	ids := []string{"words-thread_place", "words-thread_fixture", "words-thread_object", "words-thread_when", "words-thread_plan", "words-thread_old", "words-thread_news_thing", "words-thread_work_thing", "words-thread_dish", "words-thread_us_place", "words-thread_us_heard", "words-thread_us_who"}
	for _, kind := range []string{"news", "plans", "remember", "work", "food", "underslop"} {
		for _, part := range threadParts {
			ids = append(ids, "words-thread_"+kind+"_"+part)
		}
	}
	for _, when := range []string{"morning", "midday", "afternoon", "evening"} {
		ids = append(ids, "words-thread_food_open_"+when)
	}
	return append(append(append(ids, buildingThreadLists()...), musicThreadLists()...), timeOffThreadLists()...) // building_talk.go, music_orders.go, time_off.go
}

// ThreadOnLine is the player's line that asks more, offered first after
// they open a thread.
var ThreadOnLine = SpeechLine{Topic: threadOnTopic + "curious", Intent: "personal", Tone: "plain"}

// ThreadBack is a thread someone asked more about, to come back to with the
// other on a later day: did it happen, how did it go?
type ThreadBack struct {
	With, Kind string
	Keep       map[string]string `json:",omitempty"`
	Day        int64
}

// ThreadBackLine is the player's answer, it happened, when someone comes
// back to a thread with them.
var ThreadBackLine = SpeechLine{Topic: threadBackReply + "done", Intent: "personal", Tone: "plain"}

// ThreadReplyLine and ThreadLastLine are the player's warm answers in a
// thread a townsperson opened, offered first.
var (
	ThreadReplyLine = SpeechLine{Topic: threadReplyTopic + "warm", Intent: "personal", Tone: "plain"}
	ThreadLastLine  = SpeechLine{Topic: threadLastTopic + "warm", Intent: "personal", Tone: "plain"}
)

func (b *Town) threadKinds() []string { return strings.Fields(b.Phrases["thread-kinds"]) }

// threadLine is a line of a thread: one word of its list, seeded on key,
// filled keeping the thread's words.
func (b *Town) threadLine(kind, part, key string, keep map[string]string) string {
	words := b.wordList("thread_" + kind + "_" + part)
	if now := "thread_" + kind + "_" + part + "_" + b.mealPart(b.now); b.hasWordList(now) {
		words = append(slices.Clone(words), b.wordList(now)...) // And those that fit the hour: no "Had lunch yet?" at night.
	}
	pick := words[seededSample(b.Seed, "thread/"+key+"/"+part, 0)%uint64(len(words))]
	return b.fillSlotsKeeping(pick, key+"/"+part, keep)
}

// mealPart is the part of the day as meals go, for lines that name one.
func (b *Town) mealPart(tick int64) string {
	switch m := b.ClockMinute(tick); {
	case m >= 4*60 && m < 10*60+30:
		return "morning"
	case m >= 10*60+30 && m < 14*60+30:
		return "midday"
	case m >= 14*60+30 && m < 17*60:
		return "afternoon"
	}
	return "evening"
}

// threadKey is what a thread between two is seeded on: the two and the day.
func (b *Town) threadKey(id, other string) string {
	return fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now))
}

// threadTalkLine reports whether a talk line is part of a thread.
func threadTalkLine(line SpeechLine) bool {
	for _, prefix := range []string{threadTopic, threadOnTopic, threadReplyTopic, threadLastTopic, threadBackTopic, threadBackReply} {
		if strings.HasPrefix(line.Topic, prefix) {
			return true
		}
	}
	return false
}

// threadOpener is the thread someone could open with another today, and
// the words they keep.
func (b *Town) threadOpener(id, other string) (string, string, map[string]string) {
	kinds := b.threadKinds()
	if len(kinds) == 0 {
		return "", "", nil
	}
	key := b.threadKey(id, other)
	if kind, keep := b.buildingThread(id, other, key); kind != "" {
		return kind, b.threadLine(kind, "open", key, keep), keep // building_talk.go
	}
	if kind, keep := b.musicThread(id, key); kind != "" {
		return kind, b.threadLine(kind, "open", key, keep), keep // music_orders.go
	}
	if kind, keep := b.timeOffThread(id, key); kind != "" {
		return kind, b.threadLine(kind, "open", key, keep), keep // time_off.go
	}
	at := int(seededSample(b.Seed, "thread/kind/"+key, 0) % uint64(len(kinds)))
	kind := kinds[at]
	if kind == "underslop" && !b.speaksOfUnderslop(id) && len(kinds) > 1 {
		kind = kinds[(at+1)%len(kinds)] // Only some talk of it (below).
	}
	keep := map[string]string{}
	return kind, b.threadLine(kind, "open", key, keep), keep
}

// threadChoices are the talk choices for threads: an opener, or after one
// the player opened, the two ways to lead on.
func (b *Town) threadChoices(id, other string) []DialogueChoice {
	if len(b.threadKinds()) == 0 || b.isChild(id) != b.isChild(other) || !b.knowsForTalk(id, other) {
		return nil
	}
	if t := b.Entities[id].Thread; t != nil && t.With == other && b.now-t.At <= threadFresh {
		topic, ways, part := threadOnTopic, []string{"curious", "shrug"}, "on_"
		switch t.Step {
		case "back":
			topic, ways, part = threadBackReply, []string{"done", "not"}, "back_"
		case "reply":
			topic, ways, part = threadReplyTopic, []string{"warm", "cool"}, "reply_"
		case "last":
			topic, ways, part = threadLastTopic, []string{"warm", "cool"}, "last_"
		}
		var choices []DialogueChoice
		for _, way := range ways {
			keep := maps.Clone(t.Keep)
			choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: topic + way, Intent: "personal", Tone: "plain"}, Words: b.threadLine(t.Kind, part+way, b.threadKeyOf(id, other, t), keep)})
		}
		return choices
	}
	if cb := b.backTo(id, other); cb != nil {
		return []DialogueChoice{{Line: SpeechLine{Topic: threadBackTopic + cb.Kind, Intent: "personal", Tone: "plain"}, Words: b.threadLine(cb.Kind, "back_open", b.backKey(id, cb), maps.Clone(cb.Keep))}}
	}
	kind, words, _ := b.threadOpener(id, other)
	if words == "" {
		return nil
	}
	return []DialogueChoice{{Line: SpeechLine{Topic: threadTopic + kind, Intent: "personal", Tone: "plain"}, Words: words}}
}

// warmReply is whether the listener answers warmly: by a check with their
// warmth, and how fond they are of the one talking, or how cool toward them:
// someone who barely likes you rarely answers "No! What happened?" (owner,
// 24 December 2026, from the talk printouts).
func (b *Town) warmReply(listener, speaker string) bool {
	bonus := 0
	switch {
	case b.fond(listener, speaker):
		bonus = threadFondBonus
	case b.coolToward(listener, speaker):
		bonus = -2 * threadFondBonus // Coolness shows more readily than fondness.
	}
	return b.check("thread/warm/"+listener+"/"+speaker, uint64(b.now), threadTarget, modifier(b.Entities[listener].Warm), bonus)
}

// backTo is a thread someone could come back to with another today.
func (b *Town) backTo(id, other string) *ThreadBack {
	cb := b.Entities[id].ThreadBack
	// A follow-up like any other: kept at the person's own pace, a day for
	// some, a week for others (follow_ups.go; rich talk step 3).
	if cb == nil || cb.With != other || townDay(b.now) <= cb.Day || townDay(b.now)-cb.Day > int64(b.numberOf(id, followUpDays)) {
		return nil
	}
	return cb
}

func (b *Town) backKey(id string, cb *ThreadBack) string {
	return fmt.Sprintf("back/%s/%s/%d", id, cb.With, cb.Day)
}

// keepToComeBack is someone who asked more in a warm thread, keeping it to come
// back to.
func (b *Town) keepToComeBack(id, other, kind string, keep map[string]string) {
	e := b.Entities[id]
	e.ThreadBack = &ThreadBack{With: other, Kind: kind, Keep: maps.Clone(keep), Day: townDay(b.now)}
	b.Entities[id] = e
}

// comeBack is someone coming back to a thread: the other says whether it
// happened, by their own carefulness, or the player in their own words.
func (b *Town) comeBack(id, other string, c DialogueChoice) spatialEffect {
	e := b.Entities[id]
	cb := b.backTo(id, other)
	if cb == nil {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	key, keep := b.backKey(id, cb), maps.Clone(cb.Keep)
	words := b.threadLine(cb.Kind, "back_open", key, keep)
	e.ThreadBack = nil
	b.Entities[id] = e
	x := Exchange{Statement: c.Line, Words: words}
	if other == b.playerID() {
		p := b.Entities[other]
		p.Thread = &TalkThread{With: id, Kind: cb.Kind, Step: "back", Key: key, Keep: keep, At: b.now}
		b.Entities[other] = p
	} else {
		part := "back_not"
		if b.check("thread/back/"+other, uint64(b.now), threadTarget, modifier(b.Entities[other].Careful)) {
			part = "back_done"
		}
		x.Reply = b.threadLine(cb.Kind, part, key, keep)
	}
	effect := b.socialEffect(id, other, x)
	effect.entity = e
	return effect
}

// threadKeyOf is a thread's key: its own, if someone else opened it.
func (b *Town) threadKeyOf(id, other string, t *TalkThread) string {
	if t != nil && t.Key != "" {
		return t.Key
	}
	return b.threadKey(id, other)
}

// threadAnswer is the player answering in a thread a townsperson opened:
// their reply, then the townsperson leads on by their nature and how warm
// the reply was; or their last word, which ends it.
func (b *Town) threadAnswer(id, other string, c DialogueChoice) spatialEffect {
	e := b.Entities[id]
	t := e.Thread
	if t == nil || t.With != other {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	keep := maps.Clone(t.Keep)
	if way, ok := strings.CutPrefix(c.Line.Topic, threadReplyTopic); ok {
		words := b.threadLine(t.Kind, "reply_"+way, t.Key, keep)
		on := "shrug"
		o := b.Entities[other]
		if way == "warm" && b.check("thread/on/"+other, uint64(b.now), threadTarget, modifier(o.Curious), modifier(o.Outgoing)) {
			on = "curious"
		}
		led := b.threadLine(t.Kind, "on_"+on, t.Key, keep)
		next := *t
		next.Step, next.Keep, next.Warm, next.At = "last", keep, way == "warm" && on == "curious", b.now
		e.Thread = &next
		b.Entities[id] = e
		if next.Warm {
			b.keepToComeBack(other, id, t.Kind, keep) // They asked more: something to come back to.
		}
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: led})
		effect.entity = e
		return effect
	}
	if way, ok := strings.CutPrefix(c.Line.Topic, threadBackReply); ok {
		words := b.threadLine(t.Kind, "back_"+way, t.Key, keep)
		e.Thread = nil
		b.Entities[id] = e
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words})
		effect.entity = e
		return effect
	}
	way, _ := strings.CutPrefix(c.Line.Topic, threadLastTopic)
	words := b.threadLine(t.Kind, "last_"+way, t.Key, keep)
	e.Thread = nil
	b.Entities[id] = e
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words})
	effect.entity = e
	return effect
}

// threadTalk is a thread: opened, answered, and for townsfolk talked through.
func (b *Town) threadTalk(id, other string, c DialogueChoice) spatialEffect {
	key := b.threadKey(id, other)
	if strings.HasPrefix(c.Line.Topic, threadBackTopic) {
		return b.comeBack(id, other, c)
	}
	if strings.HasPrefix(c.Line.Topic, threadReplyTopic) || strings.HasPrefix(c.Line.Topic, threadLastTopic) || strings.HasPrefix(c.Line.Topic, threadBackReply) {
		return b.threadAnswer(id, other, c)
	}
	if way, ok := strings.CutPrefix(c.Line.Topic, threadOnTopic); ok {
		e := b.Entities[id]
		t := e.Thread
		if t == nil || t.With != other {
			return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		}
		keep := maps.Clone(t.Keep)
		words := b.threadLine(t.Kind, "on_"+way, key, keep)
		last := b.threadLine(t.Kind, b.lastPart(way, t.Warm), key, keep)
		e.Thread = nil
		b.Entities[id] = e
		if way == "curious" && t.Warm {
			b.keepToComeBack(id, other, t.Kind, keep) // Something to come back to.
			e = b.Entities[id]
		}
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: last})
		effect.entity = e
		return effect
	}
	kind, words, keep := b.threadOpener(id, other)
	if other == b.playerID() { // A townsperson opens one with the player, who answers in their own words.
		p := b.Entities[other]
		p.Thread = &TalkThread{With: id, Kind: kind, Step: "reply", Key: key, Keep: keep, At: b.now}
		b.Entities[other] = p
		return b.socialEffect(id, other, Exchange{Statement: SpeechLine{Topic: threadTopic + kind, Intent: "personal", Tone: "plain"}, Words: words})
	}
	warm := b.warmReply(other, id)
	part := "reply_cool"
	if warm {
		part = "reply_warm"
	}
	reply := b.threadLine(kind, part, key, keep)
	x := Exchange{Statement: SpeechLine{Topic: threadTopic + kind, Intent: "personal", Tone: "plain"}, Words: words, Reply: reply}
	e := b.Entities[id]
	if id == b.playerID() {
		e.Thread = &TalkThread{With: other, Kind: kind, Keep: keep, Warm: warm, At: b.now} // Theirs to lead on from.
	} else {
		way := "shrug"
		if warm && b.check("thread/on/"+id, uint64(b.now), threadTarget, modifier(e.Curious), modifier(e.Outgoing)) {
			way = "curious"
		}
		x.ThreadOn, x.ThreadLast = b.threadLine(kind, "on_"+way, key, keep), b.threadLine(kind, b.lastPart(way, warm), key, keep)
		if way == "curious" {
			b.Entities[id] = e
			b.keepToComeBack(id, other, kind, keep) // Something to come back to.
			e = b.Entities[id]
		}
	}
	effect := b.socialEffect(id, other, x)
	effect.entity = e
	return effect
}

// lastPart is the last word's list: warm if they were warm and the talk
// led on, cool otherwise.
func (b *Town) lastPart(way string, warm bool) string {
	if way == "curious" && warm {
		return "last_warm"
	}
	return "last_cool"
}

func validThreadBack(b *Town, id string, cb *ThreadBack) error {
	if cb == nil {
		return nil
	}
	if _, ok := b.Entities[cb.With]; !ok || cb.With == id || !slices.Contains(b.threadKinds(), cb.Kind) || cb.Day < 1 {
		return fmt.Errorf("invalid thread to come back to, kept by %q", id)
	}
	return nil
}

func validTalkThread(b *Town, id string, t *TalkThread) error {
	if t == nil {
		return nil
	}
	if (t.Kind == feelKind && t.Step == feelKind || t.Kind == "sorry" && t.Step == "sorry" || t.Kind == owedThread && t.Step == "owed") && t.Key != "" && t.At >= 0 && t.With != id && b.Entities[t.With].Kind == Actor {
		return nil // Asked after, said sorry to, or asked out after all, to answer (feel_back.go, loops.go, owed.go).
	}
	if _, ok := b.Entities[t.With]; !ok || t.With == id || !slices.Contains(b.threadKinds(), t.Kind) || t.At < 0 || !slices.Contains([]string{"", "reply", "last", "back"}, t.Step) || t.Step != "" && t.Key == "" {
		return fmt.Errorf("invalid conversation thread kept by %q", id)
	}
	return nil
}

// Talk of the Underslop and the deep road, even in the base game, where
// nobody has seen either (owner, 22 December 2026): only some bring it up,
// by nature or their past. The curious do, and a seeded few with a brush
// with it in their past: a relative who worked the deep road, something
// heard under a cellar floor.
var underslopPast = seededNumber{"underslop past", 4, 7} // One in this many has such a past.

func (b *Town) speaksOfUnderslop(id string) bool {
	return b.Entities[id].Curious > b.rangeFor("underslop/curious/"+id, traitMiddle, maxStat) || seededSample(b.Seed, "underslop/past/"+id, 0)%uint64(b.number(underslopPast)) == 0
}
