// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Free lines (docs/plans/rich-talk.md, step 6: your own words, now and
// then). Now and then a player gets a free line, a chance to say something
// in their own words, at most freeLineLen characters. How many come in a town
// day, 0 to 3, is seeded by the day and moved by their mood, their nature and
// what has stirred them, so it's never on a timer.
//
// A free line goes as a speak proposal whose line is the marker: the act the
// speaker tags it with (ask, tell, thank, apologise, joke…, or none) and,
// if they like, a tone (warm, cross…). The words themselves are kept as said,
// in the event, so others hear them exactly and townsfolk within earshot can
// overhear them (overheard_talk.go).
//
// Townsfolk run offline and can't read, so they take what they can: the
// marker, and a scan of the words against seeded word lists (names of people
// they know, thanks, sorry, warm and cross words). What the scan finds only
// adds to the marker. Asked about someone they know by name, they answer as
// they would be asked about them; told about someone, they take note of the
// name; thanked, they're warmed; a warm line warms, a cross one cools and
// irritates; a joke lands or not by their humour. What they can't make out,
// they meet by their nature: a polite "Mm." from the introverted, a "Sorry,
// what was that?" from the outgoing. An apology in free words is heard as
// kind, but makes up no row: that takes Apologise….
//
// The same rules hold for anyone who is given free lines; townsfolk speak by
// their lists and take none.

const (
	FreeIntent  = "free"
	freeLineLen = 280 // Characters in a free line at most (owner, 22 December 2026).
	freeMost    = 3   // Free lines in a town day at most (owner, 22 December 2026).
)

// FreeActs are the markers a free line may carry; "" is none.
var FreeActs = []string{"", "ask", "tell", "thank", "apologise", "joke", "greet", "promise", "confide", "warn", "invite", "agree", "disagree"}

// FreeTones are the tones a free line may carry; "" is none.
var FreeTones = []string{"", "warm", "plain", "low", "cross", "teasing"}

var freeIDs = []string{"words-scan_thanks", "words-scan_sorry", "words-scan_warm", "words-scan_cross",
	"words-free_lost_quiet", "words-free_lost_outgoing", "words-free_thanks_back", "words-free_sorry_back",
	"words-free_warm_back", "words-free_cross_back", "words-free_heard", "words-free_heard_about"}

var freeScanPlain = map[string]string{
	"scan_thanks": "thanks|thank|cheers|grateful",
	"scan_sorry":  "sorry|apologise|apologize|forgive",
	"scan_warm":   "love|lovely|glad|happy|kind|great|wonderful|nice|good|friend",
	"scan_cross":  "hate|stupid|idiot|angry|annoying|rubbish|awful|shut",
}

// FreeLinesLeft is how many free lines someone has left today.
func (b *Town) FreeLinesLeft(id string) int {
	e := b.Entities[id]
	used := e.FreeUsed
	if e.FreeDay != townDay(b.now) {
		used = 0
	}
	return max(b.freeLinesToday(id)-used, 0)
}

// bonded reports whether two people have a bond: friends or closer, each for
// the other, a couple, or family who haven't fallen out for good. Knowing a
// face, or having someone's address or number, isn't one (owner, 27 December
// 2026: "u have to have a bond").
func (b *Town) bonded(id, other string) bool {
	if b.bondAdds(id, other) > 0 { // brawl_beside.go
		return true
	}
	return b.isFamily(id, other) && !b.Entities[id].Bonds[other].Estranged && !b.Entities[other].Bonds[id].Estranged
}

// FreeLinesFor is how many free lines someone has left today for this
// person: none without a bond.
func (b *Town) FreeLinesFor(id, listener string) int {
	if !b.bonded(id, listener) {
		return 0
	}
	return b.FreeLinesLeft(id)
}

// freeLinesToday is a seeded 0 or 1, and one more each for a strong mood,
// an outgoing nature (as they are now) and something that has stirred them.
func (b *Town) freeLinesToday(id string) int {
	e := b.Entities[id]
	if e.Kind != Actor || !b.isPlayer(id) {
		return 0
	}
	n := b.rangeFor("free/"+id+"/"+strconv.FormatInt(townDay(b.now), 10), 0, 1)
	if e.Mood >= 2 || e.Mood <= -2 {
		n++
	}
	if b.outgoingNow(id) >= outgoingLevel {
		n++
	}
	if e.Pleased > 0 || e.Irritated > 0 || e.Embarrassed > 0 {
		n++
	}
	return min(n, freeMost)
}

// FreeWords is a free line's words as they may be said, or "" if they can't.
func FreeWords(said string) string {
	said = strings.TrimSpace(said)
	if said == "" || !utf8.ValidString(said) || utf8.RuneCountInString(said) > freeLineLen {
		return ""
	}
	for _, r := range said {
		if !unicode.IsPrint(r) {
			return ""
		}
	}
	return said
}

func (b *Town) isPlayer(id string) bool { return id == b.playerID() }

// scanList reports whether the words hold any word of a seeded list.
func (b *Town) scanList(words []string, list string) bool {
	all := freeScanPlain[list]
	if b.hasWordList(list) {
		all = strings.Join(b.wordList(list), "|")
	}
	for _, w := range strings.Split(all, "|") {
		if w != "" && slices.Contains(words, strings.ToLower(w)) {
			return true
		}
	}
	return false
}

// scanName is someone the listener knows, named in the words.
func (b *Town) scanName(listener, speaker, said string) string {
	low := " " + strings.ToLower(said) + " "
	for _, id := range b.sortedActors() {
		if id == listener || id == speaker || !b.knowsForTalk(listener, id) {
			continue
		}
		name := strings.ToLower(b.Entities[id].Name)
		first, _, _ := strings.Cut(name, " ")
		if first != "" && (strings.Contains(low, " "+name) || strings.Contains(low, " "+first+" ") || strings.Contains(low, " "+first+"'") || strings.Contains(low, " "+first+"?")) {
			return id
		}
	}
	return ""
}

func freeTokens(said string) []string {
	return strings.FieldsFunc(strings.ToLower(said), func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' })
}

func (b *Town) freeWordsFrom(list, key, fallback string, slots map[string]string) string {
	said := fallback
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", key)
	}
	for k, v := range slots {
		said = strings.ReplaceAll(said, "{"+k+"}", v)
	}
	return said
}

// freeLine is a free line said to a listener: what they make of it.
func (b *Town) freeLine(view Observation, listener string, line SpeechLine, said string) (spatialEffect, *actionFailure) {
	speaker := view.ObserverID
	if said == "" || !slices.Contains(FreeActs, line.Topic) || !slices.Contains(FreeTones, line.Tone) {
		return spatialEffect{}, b.lineUnavailable()
	}
	if b.FreeLinesLeft(speaker) <= 0 {
		return spatialEffect{}, b.actionFail("line_unavailable", "fail-no-free-line", "You've no words of your own left in you today; choose a line instead.")
	}
	if why := b.mayNotType(said); why != "" { // typed_words.go; before it's said, and it doesn't use the line up.
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: why}
	}
	if b.ContentVersion >= typedWordsVersion && !b.bonded(speaker, listener) {
		return spatialEffect{}, b.actionFail("line_unavailable", "fail-free-line-bond", "You don't know each other well enough for that yet. Choose a line instead.")
	}
	if !b.canTalk(view, listener) || b.famished(speaker) {
		return spatialEffect{}, b.lineUnavailable()
	}
	words := freeTokens(said)
	key := "free/" + listener + "/" + strconv.FormatInt(b.now, 10)
	act := line.Topic
	switch {
	case act == "" && b.scanList(words, "scan_thanks"):
		act = "thank"
	case act == "" && b.scanList(words, "scan_sorry"):
		act = "apologise"
	}
	cross := line.Tone == "cross" || line.Tone == "" && b.scanList(words, "scan_cross")
	warm := !cross && (line.Tone == "warm" || b.scanList(words, "scan_warm"))
	about := b.scanName(listener, speaker, said)
	x := Exchange{Statement: line, Words: said}
	switch {
	case cross:
		x.Delivery, x.Reply = "cross", b.freeWordsFrom("free_cross_back", key, "There's no call for that.", nil)
	case act == "thank":
		x.Delivery, x.Reply = "warm", b.freeWordsFrom("free_thanks_back", key, "You're welcome.", nil)
	case act == "apologise":
		x.Delivery, x.Reply = "warm", b.freeWordsFrom("free_sorry_back", key, "Thank you for saying so.", nil)
	case act == "ask" && about != "":
		x.Reply, _ = b.answerAbout(listener, speaker, about)
		x.Delivery = "answered"
	case act == "joke":
		x.Delivery, x.Reply = "flat", b.socialLine(listener, speaker, "flat")
		if b.amused(listener, speaker, "dry", b.now) {
			x.Delivery, x.Reply = "laugh", b.socialLine(listener, speaker, "laugh")
		}
	case act == "tell" && about != "":
		x.Delivery, x.Reply = "heard", b.freeWordsFrom("free_heard_about", key, "About {name}? Is that so?", map[string]string{"name": b.Entities[about].Name})
	case warm:
		x.Delivery, x.Reply = "warm", b.freeWordsFrom("free_warm_back", key, "That's kind of you.", nil)
	case act == "tell" || act == "agree" || act == "greet":
		x.Delivery, x.Reply = "heard", b.freeWordsFrom("free_heard", key, "Is that so?", nil)
	default:
		x.Delivery = "lost" // Words they didn't quite follow, met by their nature.
		if b.outgoingNow(listener) >= outgoingLevel {
			x.Reply = b.freeWordsFrom("free_lost_outgoing", key, "Sorry, what was that?", nil)
		} else {
			x.Reply = b.freeWordsFrom("free_lost_quiet", key, "Mm.", nil)
		}
	}
	if x.Reply == "" {
		x.Reply = "Mm."
	}
	return b.socialEffect(speaker, listener, x), nil
}

// noteFreeLine counts a free line said, and what it did to the listener.
func (b *Town) noteFreeLine(event Event) {
	x := event.Payload.Dialogue
	if event.Kind != "actors_conversed" || x.Statement.Intent != FreeIntent {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	e := b.Entities[speaker]
	if e.FreeDay != townDay(event.Tick) {
		e.FreeDay, e.FreeUsed = townDay(event.Tick), 0
	}
	e.FreeUsed = min(e.FreeUsed+1, freeMost)
	b.Entities[speaker] = e
	switch x.Delivery {
	case "warm", "laugh":
		b.warmTo(listener, speaker)
	case "cross":
		b.coolTo(listener, speaker)
		l := b.Entities[listener]
		b.irritate(&l, listener, 1)
		b.Entities[listener] = l
	}
}

func validFreeLines(id string, e SpatialEntity) error {
	if e.FreeUsed < 0 || e.FreeUsed > freeMost || e.FreeDay < 0 || e.FreeUsed > 0 && e.Kind != Actor {
		return fmt.Errorf("invalid free lines for %q", id)
	}
	return nil
}
