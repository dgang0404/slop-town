// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Conversation loops (docs/plans/follow-ups.md, part 4, "Where else talk
// goes round"). A loop is talk that goes round, a turn at a time, until one
// of the two ends it: the opener says something, the other answers, and
// round again. Each kind has its own moves and its own two answers, a good
// one and a bad one:
//   - a heart-to-heart between two close people: share, ask, reassure; the
//     other opens up or holds back. Holding back twice ends it; a talk that
//     went deep leaves both a little closer.
//   - an argument, opened by someone irritated: press, soften, concede; the
//     other cools or heats. Heated twice and it's a row that lasts (both
//     cooler to each other, irritated, and a falling-out to make up later);
//     cool twice and they've made up.
//
// Every move can also end it. The other's answer is a d20 check with their
// warmth, how fond they are, and how the talk has gone. The words come from
// lists with nested slots, the talk's keep holds what's on each one's mind
// steady all through it, and no line is said twice in one talk. The player
// chooses their turns; townsfolk talk one through in one go, choosing their
// moves by their nature.

const (
	loopTopic   = "loop/"
	loopMost    = 4  // Turns a loop goes round at most, besides opening and ending.
	loopTarget  = 11 // A good answer: a d20 check against this.
	loopDeep    = 2  // Good answers that settle a loop: deep enough, or made up.
	rowDays     = 7  // Town days a falling-out stays to be made up.
	rowEdge     = 2  // What being confronted takes off answering an argument calmly.
	catchUpDays = 3  // Town days without small talk before catching up.
	haggleOff   = 5  // Per cent off a ware for each time the seller gives a little.
)

// loopKind is what a kind of loop says and how it goes.
type loopKind struct {
	words     string   // The prefix of its word lists: "h2h_".
	moves     []string // The opener's moves, "end" last.
	good, bad string   // The other's answers: their lists' suffixes.
}

var loopKinds = map[string]loopKind{
	"heart": {words: "h2h_", moves: []string{"share", "ask", "reassure", "end"}, good: "open", bad: "guarded"},
	// Deeper talks, for closer friends (friendship.go).
	"past":    {words: "past_", moves: []string{"share", "ask", "reassure", "end"}, good: "open", bad: "guarded"},
	"fear":    {words: "fear_", moves: []string{"share", "ask", "reassure", "end"}, good: "open", bad: "guarded"},
	"mean":    {words: "mean_", moves: []string{"share", "ask", "reassure", "end"}, good: "open", bad: "guarded"},
	"row":     {words: "row_", moves: []string{"press", "soften", "concede", "end"}, good: "cool", bad: "heated"},
	"catch":   {words: "catch_", moves: []string{"family", "work", "news", "end"}, good: "chatty", bad: "short"},
	"tease":   {words: "banter_", moves: []string{"tease", "top", "backhand", "end"}, good: "laugh", bad: "stung"},
	"haggle":  {words: "haggle_", moves: []string{"offer", "reason", "leave", "end"}, good: "give", bad: "firm"},
	"gossip":  {words: "gossip_", moves: []string{"dish", "ask", "defend", "end"}, good: "lean", bad: "prim"},
	"flirt":   {words: "flirt_", moves: []string{"compliment", "tease", "ask", "end"}, good: "warm", bad: "cool"},
	"comfort": {words: "comfort_", moves: []string{"listen", "remember", "stay", "end"}, good: "open", bad: "withdrawn"},
	"tale":    {words: "tale_", moves: []string{"goon", "twist", "best", "end"}, good: "rapt", bad: "bored"},
	"bye":     {words: "bye_", moves: []string{"onemore", "promise", "joke", "end"}, good: "linger", bad: "hurry"},
	"plan":    {words: "plan_", moves: []string{"idea", "where", "agree", "end"}, good: "keen", bad: "unsure"},
	"debate":  {words: "debate_", moves: []string{"point", "grant", "press", "end"}, good: "swayed", bad: "unmoved"},
	// Lying close after a private evening, for a pack that brings its words (close_talk.go).
	"pillow": {words: "pillow_", moves: []string{"fond", "best", "next", "end"}, good: "warm", bad: "drowsy"},
}

// gossipFacts are what gossip can say about someone, each true of them: a
// row, a friend, or their nature, one of the two kept for every talk.
var gossipFacts = []string{"row", "fond", "outgoing", "introverted"}

// moveList is the word list a move's lines come from: the kind's own, but
// what gossip dishes depends on what's true of the one talked about.
func moveList(l *TalkLoop, move string) string {
	if l.Kind == "gossip" && move == "dish" {
		return "gossip_dish_" + l.Keep[gossipFactKey]
	}
	return loopKinds[l.Kind].words + move
}

// gossipFactKey keeps which fact gossip is about, and knewKey whether a
// comforter knew the dead; their "!" never fills a slot.
const (
	gossipFactKey = "!fact"
	knewKey       = "!knew"
	unsureKey     = "!unsure"  // A plan's "let me think about it".
	outsideKey    = "!outside" // A plan out of doors: they meet by a door, not inside.
	whereNoKey    = "!whereno" // A plan's meeting place turned down at first: settled on, they've been talked round.
)

// moveOffered reports whether a move may be made in this talk: a memory of
// the dead only from someone who knew them. A gossip loop has one subject
// and one story. Don't ask twice, repeat it, or press after a refusal.
func moveOffered(l *TalkLoop, move string) bool {
	if l.Kind == "gossip" && (move == "ask" || move == "dish") {
		for key := range l.Keep {
			if strings.HasPrefix(key, "!gossip_ask/") || strings.HasPrefix(key, "!gossip_dish_") {
				return false
			}
		}
	}
	return !(l.Kind == "comfort" && move == "remember" && l.Keep[knewKey] == "")
}

// Haggled is what a buyer haggled off a ware at a shop, for that town day.
type Haggled struct {
	Shop, Ware string
	Day        int64
	Off        int // Per cent off.
}

// loopOrder is the order loops are offered in.
var loopOrder = []string{"pillow", "comfort", "mean", "fear", "past", "heart", "flirt", "catch", "tease", "tale", "gossip", "haggle", "plan", "debate", "row", "bye"}

var loopIDs = []string{"flirt-reply-sets", "words-tale_open_yes_low", "words-tale_goon_rapt_low", "words-tale_twist_rapt_low", "words-tale_best_rapt_low", "words-h2h_worry", "words-h2h_own_worry", "words-h2h_open", "words-h2h_open_yes", "words-h2h_open_no", "words-h2h_open_no_bright", "words-banter_open_no_bright",
	"words-h2h_share", "words-h2h_share_open", "words-h2h_share_guarded", "words-h2h_ask", "words-h2h_ask_open", "words-h2h_ask_guarded",
	"words-h2h_reassure", "words-h2h_reassure_open", "words-h2h_reassure_guarded", "words-h2h_end", "words-h2h_end_back", "words-h2h_closes",
	"words-row_fault", "words-row_their_fault", "words-row_open", "words-row_open_yes", "words-row_open_no",
	"words-row_press", "words-row_press_cool", "words-row_press_heated", "words-row_soften", "words-row_soften_cool", "words-row_soften_heated",
	"words-row_concede", "words-row_concede_cool", "words-row_concede_heated", "words-row_end", "words-row_end_back", "words-row_closes", "words-row_made",
	"words-row_sorry_apology", "words-row_sorry_apology_yes", "words-row_sorry_apology_no",
	"words-row_sorry_forgive", "words-row_sorry_forgive_yes", "words-row_sorry_forgive_no",
	"words-row_sorry_mend", "words-row_sorry_mend_yes", "words-row_sorry_mend_no",
	"words-row_sorry_miss", "words-row_sorry_miss_yes", "words-row_sorry_miss_no",
	"words-row_sorry_again", "words-row_sorry_again_yes", "words-row_sorry_again_no"}

// loopListIDs are every loop kind's word lists, for laterPhraseIDs.
func loopListIDs() []string {
	ids := append(slices.Clone(loopIDs), owedListIDs()...)
	ids = append(ids, deepListIDs()...) // friendship.go
	ids = append(ids, "words-catch_kin", "words-catch_titbit", "words-banter_thing", "words-banter_look")
	ids = append(ids, "words-haggle_ware", "words-haggle_deal", "words-gossip_who", "words-gossip_with", "words-comfort_dead", "words-tale_hero", "words-tale_where", "words-tale_thing", "words-plan_place", "words-plan_what", "words-plan_what_in", "words-plan_what_out", "words-plan_where_out", "words-plan_settled", "words-plan_settled_open", "words-debate_matter", "words-debate_side", "words-debate_for", "words-debate_against")
	for _, fact := range gossipFacts {
		ids = append(ids, "words-gossip_dish_"+fact, "words-gossip_dish_"+fact+"_lean", "words-gossip_dish_"+fact+"_prim")
	}
	for _, kind := range []string{"catch", "tease", "haggle", "gossip", "flirt", "comfort", "tale", "bye", "plan", "debate"} {
		k := loopKinds[kind]
		ids = append(ids, "words-"+k.words+"open", "words-"+k.words+"open_yes", "words-"+k.words+"open_no", "words-"+k.words+"end_back", "words-"+k.words+"closes")
		for _, m := range k.moves {
			ids = append(ids, "words-"+k.words+m)
			if m == "dish" && kind == "gossip" {
				ids = ids[:len(ids)-1] // Its lines are by fact, above.
				continue
			}
			if m != "end" {
				ids = append(ids, "words-"+k.words+m+"_"+k.good, "words-"+k.words+m+"_"+k.bad)
			}
		}
	}
	return ids
}

// TalkLoop is a loop the player is in, with whom, and how it has gone:
// Good and Bad count the other's answers.
type TalkLoop struct {
	With, Kind, Key string
	Keep            map[string]string `json:",omitempty"`
	Turn, Good, Bad int               `json:",omitempty"`
	At              int64
}

// HeartShareLine and RowSoftenLine are the player's first moves, offered
// first after a loop opens; MakeUpYesLine their yes when someone says sorry
// for a row.
var (
	HeartShareLine = SpeechLine{Topic: loopTopic + "heart/share", Intent: "personal", Tone: "plain"}
	RowSoftenLine  = SpeechLine{Topic: loopTopic + "row/soften", Intent: "personal", Tone: "plain"}
	MakeUpYesLine  = SpeechLine{Topic: loopTopic + "sorry-yes", Intent: "personal", Tone: "plain"}
)

func loopLine(line SpeechLine) bool { return strings.HasPrefix(line.Topic, loopTopic) }

// loopFirst is the move offered first in a kind of loop.
func loopFirst(kind string) SpeechLine {
	if kind == "row" {
		return RowSoftenLine
	}
	return SpeechLine{Topic: loopTopic + kind + "/" + loopKinds[kind].moves[0], Intent: "personal", Tone: "plain"}
}

// closeEnough are two people close enough for a heart-to-heart.
func (b *Town) closeEnough(id, other string) bool {
	if b.isChild(id) != b.isChild(other) && !b.isFamily(id, other) {
		return false
	}
	return b.fond(id, other) || b.isFamily(id, other)
}

// mayOpen reports whether someone could open this kind of loop with another.
func (b *Town) mayOpen(kind, id, other string) bool {
	switch kind {
	case "heart":
		return b.closeEnough(id, other)
	case "past", "fear", "mean":
		return b.hasDeepTalks() && !b.isChild(id) && !b.isChild(other) && b.friendship(id, other) >= deepTalks[kind]
	case "pillow":
		return b.pillowTime(id, other) // close_talk.go
	case "row":
		_, fallenOut := b.Entities[id].Rows[other]
		return b.Entities[id].Irritated > 0 && !fallenOut && b.knowsForTalk(id, other) && b.isChild(id) == b.isChild(other)
	case "catch":
		last := b.Entities[id].SmallTalked[other]
		return b.knowsForTalk(id, other) && last > 0 && townDay(b.now)-townDay(last) >= catchUpDays
	case "tease":
		return b.fond(id, other) && b.Entities[id].Outgoing >= traitMiddle && b.isChild(id) == b.isChild(other)
	case "haggle":
		return b.haggleWare(id, other) != ""
	case "gossip":
		who, _, _ := b.gossipAbout(id, other)
		return who != ""
	case "comfort":
		dead := b.mourns(other)
		return dead != "" && dead != id && !b.Entities[other].Dead && (b.closeEnough(id, other) || b.likes(id, other))
	case "tale":
		return b.knowsForTalk(id, other) && b.Entities[id].Outgoing >= traitMiddle // The outgoing tell tales.
	case "bye":
		return b.closeEnough(id, other) // Those close find parting hard.
	case "debate":
		_, _, strong := b.debateMatter(id) // A matter coming up tonight they feel strongly about.
		return strong && b.knowsForTalk(id, other) && !b.isChild(id) && !b.isChild(other)
	case "plan":
		liked := b.Entities[id].Affection[other] >= likedLevel || b.closeEnough(id, other)
		return liked && b.knowsForTalk(id, other) && b.freeForTrip(id) && b.freeForTrip(other) // Something to do now, together.
	case "flirt":
		e, o := b.Entities[id], b.Entities[other]
		if e.Partner == other && o.Partner == id && !b.isChild(id) {
			return true // A couple flirting with each other (a couple counts as family, so canFancy says no).
		}
		free := e.Partner == "" && o.Partner == "" // Never behind someone's back here.
		return free && b.canFancy(id, other) && e.DrawnTo[other] > 0
	}
	return false
}

// gossipAbout is who two people could gossip about, someone both know,
// seeded on the day, with something true to say of them: a row with
// someone, someone they're fond of, or else their nature; and that other
// one, for a row or a friend.
func (b *Town) gossipAbout(id, other string) (who, fact, with string) {
	if !b.knowsForTalk(id, other) || b.isChild(id) != b.isChild(other) {
		return "", "", ""
	}
	var known []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		s := b.TownsfolkID(n)
		if s != id && s != other && !b.Entities[s].Dead && !b.Entities[s].Gone && b.knowsForTalk(id, s) && b.knowsForTalk(other, s) {
			known = append(known, s)
		}
	}
	if len(known) == 0 {
		return "", "", ""
	}
	who = known[seededSample(b.Seed, "gossip/"+id+"/"+other, uint64(townDay(b.now)))%uint64(len(known))]
	s := b.Entities[who]
	for _, x := range slices.Sorted(maps.Keys(s.Rows)) {
		if x != id && x != other {
			return who, "row", x
		}
	}
	for _, x := range slices.Sorted(maps.Keys(s.Affection)) {
		if x != id && x != other && b.fond(who, x) && b.Entities[x].Kind == Actor {
			return who, "fond", x
		}
	}
	if s.Outgoing >= traitMiddle {
		return who, "outgoing", ""
	}
	return who, "introverted", ""
}

// haggleWare is the ware someone could haggle over with whoever serves the
// shop they're both in, seeded on the day; "" if there's none, or they've
// haggled there today already.
func (b *Town) haggleWare(id, other string) string {
	e := b.Entities[id]
	bz := b.businessOn(e.Placement.Cell.FloorID)
	if bz == nil || b.notShop(bz) || b.isChild(id) || b.employedAt(bz, id) || !b.serves(bz, other, b.now) {
		return ""
	}
	if h := e.Haggled; h != nil && h.Shop == bz.FloorID && h.Day == townDay(b.now) {
		return ""
	}
	var names []string
	for _, w := range b.waresOf(bz) {
		if b.priceOf(bz, w.Name, townDay(b.now)) > 1 && (bz.Kind != marketKind || b.marketHas(bz, w, townDay(b.now))) {
			names = append(names, w.Name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return names[seededSample(b.Seed, "haggle/"+id+"/"+bz.FloorID, uint64(townDay(b.now)))%uint64(len(names))]
}

// loopKeep is what a loop starts with in its keep: a haggle, the ware.
func (b *Town) loopKeep(kind, id, other string) map[string]string {
	keep := map[string]string{}
	switch kind {
	case "heart":
		b.worryKeep(id, keep) // A real worry, if there is one (worry.go).
	case "past", "fear", "mean":
		b.deepKeep(kind, id, other, keep) // friendship.go
	case "debate":
		b.debateKeep(id, keep) // The matter and their side (debate.go).
	case "plan":
		place, inside := b.meetingPlace(id, other, b.now)
		keep["plan_place"] = b.placeName(place) // Where arrangeTrip sends them: in, or by the door.
		what := "plan_what_out"                 // A walk, meeting by the door.
		if inside {
			what = "plan_what_in" // Tea or a bite, at a table.
		} else {
			keep[outsideKey] = "yes"
		}
		keep["plan_what"] = b.pickWord(what, "plan/"+id+"/"+other)
	case "haggle":
		keep["haggle_ware"] = b.haggleWare(id, other)
	case "comfort":
		dead := b.mourns(other)
		keep["comfort_dead"] = b.shortName(dead)
		if b.knowsForTalk(id, dead) {
			keep[knewKey] = "yes" // Only someone who knew them shares a memory of them.
		}
	case "gossip":
		who, fact, with := b.gossipAbout(id, other)
		keep["gossip_who"], keep[gossipFactKey], keep["!who"] = b.shortName(who), fact, who
		if with != "" {
			keep["gossip_with"] = b.shortName(with)
		}
	}
	return keep
}

// loopWords are a line of a loop, one of its list's words, seeded on the
// talk and the turn, keeping the talk's words. A line once said isn't said
// again in the same talk while its list has others. A line opens with a
// capital, even when its first word is filled in ("{~tale_hero} heard
// footsteps.").
func (b *Town) loopWords(list, key string, turn int, keep map[string]string) string {
	list = b.sharedList(list) // friendship.go
	words := b.wordList(list)
	n := int(seededSample(b.Seed, "loop/"+key+"/"+list, uint64(turn)) % uint64(len(words)))
	for range words {
		if _, said := keep[saidMark(list, n)]; !said {
			break
		}
		n = (n + 1) % len(words)
	}
	keep[saidMark(list, n)] = ""
	return capitalized(b.fillSlotsKeeping(words[n], fmt.Sprintf("%s/%s/%d", key, list, turn), keep))
}

// The speaker's seeded line selects a row. How the listener takes it
// selects the answer in that row. Older towns have independent lists.
func (b *Town) loopAnswer(cue, list, key string, turn int, keep map[string]string) string {
	if slices.Contains(strings.Fields(b.Phrases["flirt-reply-sets"]), list) {
		questions := b.wordList(list[:strings.LastIndexByte(list, '_')])
		replies := b.wordList(list)
		if i := slices.Index(questions, cue); i >= 0 && len(questions) == len(replies) {
			keep[saidMark(list, i)] = ""
			return capitalized(b.fillSlotsKeeping(replies[i], fmt.Sprintf("%s/%s/%d", key, list, turn), keep))
		}
	}
	return b.loopWords(list, key, turn, keep)
}

// usedUp reports whether every line of a list has been said in this talk.
func (b *Town) usedUp(list string, keep map[string]string) bool {
	list = b.sharedList(list)
	for n := range b.wordList(list) {
		if _, said := keep[saidMark(list, n)]; !said {
			return false
		}
	}
	return true
}

// toldBest is whether a tale's best bit has been told in this talk.
func toldBest(l *TalkLoop) bool {
	for k := range l.Keep {
		if strings.HasPrefix(k, "!tale_best/") {
			return true
		}
	}
	return false
}

// saidMark marks a line of a list as said in a talk, in its keep. Its
// leading "!" can't be a list's name, so it never fills a slot.
func saidMark(list string, n int) string { return fmt.Sprintf("!%s/%d", list, n) }

func (b *Town) loopKey(kind, id, other string) string {
	return fmt.Sprintf("%s/%s/%s/%d", kind, id, other, townDay(b.now))
}

// loopChoices are the talk choices for loops: to open one, or the player's
// moves in one under way, or saying sorry for a row.
func (b *Town) loopChoices(id, other string) []DialogueChoice {
	l := b.Entities[id].Loop
	if l != nil && l.With == other && b.now-l.At <= threadFresh {
		k := loopKinds[l.Kind]
		var choices []DialogueChoice
		for _, move := range k.moves {
			if move != "end" && (l.Turn >= loopMost || b.usedUp(moveList(l, move), l.Keep) || !moveOffered(l, move)) {
				continue // It has gone round enough, or there's nothing more of that to say.
			}
			choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: loopTopic + l.Kind + "/" + move, Intent: "personal", Tone: "plain"}, Words: b.loopWords(moveList(l, move), l.Key, l.Turn, maps.Clone(l.Keep))})
		}
		if c, ok := b.changeChoice(id, l); ok {
			choices = append(choices, c) // Changing the subject (talk_acts.go).
		}
		return choices
	}
	var choices []DialogueChoice
	if c, ok := b.sorryChoice(id, other); ok {
		choices = append(choices, c) // Asked to wait, there's none until the days are up.
	}
	for _, kind := range loopOrder {
		if b.mayOpen(kind, id, other) && b.hasWordList(loopKinds[kind].words+"open") { // A save made before a kind's words has none to say (owner, 22 December 2026: "gossip open" was shown).
			key := b.loopKey(kind, id, other)
			choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: loopTopic + kind + "/open", Intent: "personal", Tone: "plain"}, Words: b.loopWords(loopKinds[kind].words+"open", key, 0, b.loopKeep(kind, id, other))})
		}
	}
	return choices
}

// goesWell is whether the other answers well this turn: by their warmth,
// how fond they are, how they feel, and how the talk has gone.
func (b *Town) goesWell(l *TalkLoop, id, other, move string) bool {
	o := b.Entities[other]
	bonus := 0
	if b.fond(other, id) {
		bonus += 3
	}
	if b.feelsLow(o) {
		bonus -= 2
	}
	switch l.Kind {
	case "heart", "past", "fear", "mean":
		bonus += l.Good // Easier the deeper it goes.
	case "pillow":
		bonus += 2 + modifier(o.Warm) - modifier(o.Careful) // Lying close, the warm talk easily; the careful hold back.
	case "row":
		bonus -= l.Bad + rowEdge // Harder the hotter it gets, and being told off gets anyone's back up.
		if o.Irritated > 0 {
			bonus -= 2
		}
		switch move {
		case "press":
			bonus -= 2
		case "concede":
			bonus += 2
		}
	case "catch":
		bonus += modifier(o.Outgoing) // The outgoing are chatty.
	case "tease":
		bonus += modifier(o.Outgoing) - l.Bad // A thick skin, until it wears thin.
		if move == "top" {
			bonus-- // Topping them is riskier.
		}
	case "gossip":
		bonus += modifier(o.Outgoing) - modifier(o.Careful) // The careful don't care for it.
		who := l.Keep["!who"]
		switch {
		case move == "dish" && b.fond(other, who):
			bonus -= 4 // They won't hear it of a friend.
		case move == "defend" && b.fond(other, who):
			bonus += 3
		}
	case "debate":
		bonus += b.sways(other, id) - l.Bad // Trust and liking, less once they've dug in.
		if move == "grant" {
			bonus++ // Granting a point disarms.
		}
		if move == "press" && l.Good == 0 {
			bonus -= 2 // Pushing before any ground is won.
		}
	case "plan":
		bonus += modifier(o.Outgoing)
		if b.fond(other, id) {
			bonus += 2
		}
	case "bye":
		bonus += modifier(o.Warm) - l.Turn // Harder to keep lingering.
		if b.onShift(other) || o.BusyUntil > b.now {
			bonus -= 3 // Somewhere to be.
		}
	case "tale":
		bonus += modifier(o.Curious) + modifier(b.charmNow(b.Entities[id])) - l.Bad // A curious ear, a charming teller.
		if move == "best" && l.Good == 0 {
			bonus -= 2 // The best bit, too soon.
		}
	case "comfort":
		bonus += l.Good
		switch way := b.griefWay(other); { // Each grieves in their own way (grief.go).
		case way == griefOpen:
			bonus += 3
		case way == griefQuiet && move == "listen", way == griefBrisk && move == "stay":
			bonus += 2
		case way == griefRaw:
			bonus -= 3
		case way == griefBrisk && move == "remember":
			bonus--
		}
	case "flirt":
		couple := o.Partner == id && b.Entities[id].Partner == other
		if !couple && !b.canFancy(other, id) {
			return false // Not someone they could fancy: it never lands, however it's said.
		}
		bonus += o.DrawnTo[id]/2 + l.Good
		if couple {
			bonus += 2 // Their own partner.
		}
		if move == "tease" && b.humour(other) != "tease" {
			bonus -= 2
		}
	case "haggle":
		bonus -= l.Good + modifier(o.Careful) // Each give is harder; the careful mind the takings.
		switch move {
		case "offer":
			bonus -= 2 // A low offer.
		case "leave":
			bonus++ // Nobody likes to lose a sale.
		}
	}
	return b.check("loop/well/"+l.Key, uint64(l.Turn), loopTarget, modifier(o.Warm), bonus)
}

// loopRound is one turn of a loop: the opener's line and the other's
// answer, and how the talk stands after it. done is true when it's over.
func (b *Town) loopRound(id, other string, l *TalkLoop, move string) (words, reply string, done bool) {
	k := loopKinds[l.Kind]
	if move == "end" {
		said, back := moveList(l, move), k.words+"end_back"
		if b.saysLater(id, l, move) && !(l.Kind == "tale" && toldBest(l)) { // An end that leaves something to come back to (owed.go); a tale told to its best bit has none.
			switch l.Kind {
			case "tale":
				said, back = "tale_end_later", "tale_end_later_back"
				b.owe(id, other, owedTale, l.Key, l.Keep)
			case "haggle":
				said = "haggle_end_later"
				keep := maps.Clone(l.Keep)
				keep["!shop"], keep["!off"] = b.Entities[id].Placement.Cell.FloorID, strconv.Itoa(l.Good*haggleOff)
				b.owe(id, other, owedHaggle, l.Key, keep)
			case "comfort":
				said = "comfort_end_later"
				b.owe(id, other, owedCheckIn, l.Key, l.Keep)
			}
		}
		return b.loopWords(said, l.Key, l.Turn, l.Keep), b.loopWords(back, l.Key, l.Turn, l.Keep), true
	}
	list := moveList(l, move)
	if l.Kind == "plan" && move == "where" && l.Keep[outsideKey] != "" {
		list = "plan_where_out" // Outside the place, for a walk from its door.
	}
	words = b.loopWords(list, l.Key, l.Turn, l.Keep)
	if b.goesWell(l, id, other, move) {
		l.Good++
		b.heardWorry(id, other, l, move) // Heard openly, it's kept (worry.go).
		answer := moveList(l, move) + "_" + k.good
		switch {
		case l.Kind == "flirt" && move == "ask" && b.saysLater(other, l, move):
			answer = "flirt_ask_later" // An answer kept back, owed (owed.go).
			keep := maps.Clone(l.Keep)
			if b.hasWordList("flirt_recall") {
				keep["!question"] = words
			}
			b.owe(other, id, owedFlirt, l.Key, keep)
		case l.Kind == "gossip" && move == "ask" && b.saysLater(other, l, move):
			answer = "gossip_ask_later" // Not in company: another day.
			b.owe(other, id, owedGossip, l.Key, l.Keep)
		case l.Kind == "bye" && move == "promise":
			b.owe(id, other, owedVisit, l.Key, l.Keep) // A visit promised, and welcomed.
		}
		reply = b.loopAnswer(words, b.lowList(answer, other), l.Key, l.Turn, l.Keep)
		if answer == "gossip_ask_lean" && l.Keep[gossipFactKey] != "" {
			reply += " " + b.loopWords(moveList(l, "dish"), l.Key, l.Turn, l.Keep)
		}
		if l.Kind == "row" && l.Good >= loopDeep && move != "end" {
			reply += " " + b.loopWords("row_made", l.Key, l.Turn, l.Keep) // Made up.
			done = true
		}
		if l.Kind == "plan" && l.Good >= loopDeep {
			settled := "plan_settled"
			if l.Keep[whereNoKey] != "" {
				settled = "plan_settled_open" // The place they'd turned down, after all: talked round.
			}
			reply += " " + b.loopWords(settled, l.Key, l.Turn, l.Keep) // Settled.
			done = true
		}
		if l.Kind == "haggle" && l.Good >= loopDeep {
			reply += " " + b.loopWords("haggle_deal", l.Key, l.Turn, l.Keep) // As low as they'll go.
			done = true
		}
	} else {
		l.Bad++
		reply = b.loopAnswer(words, moveList(l, move)+"_"+k.bad, l.Key, l.Turn, l.Keep)
		if l.Kind == "plan" && move == "agree" {
			l.Keep[unsureKey] = "yes" // Not sure yet: they'll think it over (owed.go).
		}
		if l.Kind == "plan" && move == "where" {
			l.Keep[whereNoKey] = "yes"
		}
		if l.Bad >= 2 {
			closes := k.words + "closes"
			if b.saysLater(other, l, "closes") {
				switch l.Kind {
				case "bye":
					closes = "bye_closes_later" // Rushing off, with why to come.
					b.owe(other, id, owedExplain, l.Key, l.Keep)
				case "plan":
					closes = "plan_closes_later" // Another day.
					b.owe(other, id, owedPlan, l.Key, l.Keep)
				}
			}
			reply += " " + b.loopWords(closes, l.Key, l.Turn, l.Keep)
			done = true
		}
	}
	l.Turn++
	return words, reply, done
}

// loopEnded is what a loop leaves behind: a deep heart-to-heart brings
// two closer; a row that went bad, or was walked out of while hot, leaves
// both cooler, irritated, and fallen out until one makes it up.
func (b *Town) loopEnded(id, other string, l *TalkLoop) {
	switch {
	case (l.Kind == "heart" || deepTalks[l.Kind] > 0) && l.Good >= loopDeep:
		b.warmTo(id, other)
		b.warmTo(other, id)
		b.wentDeep(id, other) // friendship.go
	case (l.Kind == "catch" || l.Kind == "tease") && l.Good >= loopDeep:
		b.warmTo(id, other)
		b.warmTo(other, id)
	case l.Kind == "tease" && l.Bad >= 2:
		b.coolTo(other, id) // It went too far.
	case l.Kind == "gossip" && l.Good >= loopDeep:
		b.warmTo(id, other) // Shared confidences.
		b.warmTo(other, id)
		if who := l.Keep["!who"]; b.Entities[id].Affection[who] == 0 && who != "" {
			b.coolTo(other, who) // Gossip from someone who doesn't like them sours the listener a little.
		}
	case l.Kind == "debate" && l.Good >= loopDeep:
		b.swayed(other, l) // Leaning their way tonight (debate.go).
	case l.Kind == "plan" && l.Good >= loopDeep:
		if b.freeForTrip(id) && b.freeForTrip(other) {
			b.arrangeTrip(id, other, "time", b.now) // Off they go, if both still can: a promise to meet, not a teleport (shared_trip.go).
		}
	case l.Kind == "plan" && l.Keep[unsureKey] != "":
		if _, owed := b.owedTo(other, id); !owed {
			b.owe(other, id, owedPlan, l.Key, l.Keep) // They said they'd think it over (owed.go).
		}
	case l.Kind == "pillow" && l.Good >= loopDeep:
		b.warmTo(id, other) // Closer for the talk afterwards.
		b.warmTo(other, id)
		b.growClose(other, id, townDay(b.now))
	case l.Kind == "bye" && l.Good >= loopDeep:
		b.warmTo(id, other)
		b.warmTo(other, id)
	case l.Kind == "tale" && l.Good >= loopDeep:
		b.warmTo(other, id) // Held by a good tale.
	case l.Kind == "comfort" && l.Good >= loopDeep:
		b.warmTo(other, id) // Comfort that reached them lifts their mood a step.
		b.kindnessDone(other, id, kindComfort, b.now)
		b.changeBond(other, id, func(r *Bond) { r.Support++ }) // There when it mattered (friendship.go).
		o := b.Entities[other]
		o.Mood = min(maxMood, o.Mood+1)
		o.MoodFade = 0
		if o.Mood != 0 {
			o.MoodFade = b.moodStepFor(other, o.Mood)
		}
		b.Entities[other] = o
	case l.Kind == "flirt" && l.Good >= loopDeep:
		b.growClose(other, id, townDay(b.now)) // A little more drawn, both ways.
		b.growClose(id, other, townDay(b.now))
	case l.Kind == "flirt" && l.Bad >= 2:
		e := b.Entities[id]
		b.embarrass(&e, id, 1)
		b.Entities[id] = e
	case l.Kind == "haggle" && l.Good > 0:
		e := b.Entities[id] // What they gave stands for the day, even if it ended badly.
		e.Haggled = &Haggled{Shop: e.Placement.Cell.FloorID, Ware: l.Keep["haggle_ware"], Day: townDay(b.now), Off: l.Good * haggleOff}
		b.Entities[id] = e
	case l.Kind == "row" && l.Bad > l.Good:
		for _, p := range [][2]string{{id, other}, {other, id}} {
			b.coolTo(p[0], p[1])
			e := b.Entities[p[0]]
			b.irritate(&e, p[0], 1)
			e.Rows = setDay(e.Rows, p[1], townDay(b.now))
			b.Entities[p[0]] = e
		}
	case l.Kind == "row" && l.Good >= loopDeep: // Had it out and made up: the irritation that started it is spent, so it isn't had out again.
		for _, who := range []string{id, other} {
			e := b.Entities[who]
			e.Irritated, e.IrritatedFade = 0, 0
			b.Entities[who] = e
		}
	case l.Kind == "row":
		b.letOffSteam(id) // Said, if not settled: some of the steam is gone.
	}
}

// loopTalk is a loop: the player's turn, or townsfolk talking one through.
func (b *Town) loopTalk(id, other string, c DialogueChoice) spatialEffect {
	rest := strings.TrimPrefix(c.Line.Topic, loopTopic)
	if strings.HasPrefix(rest, "sorry") {
		return b.sorryTalk(id, other, c)
	}
	if owedLine(c.Line) {
		return b.owedTalk(id, other, c) // owed.go
	}
	kind, move, _ := strings.Cut(rest, "/")
	k, known := loopKinds[kind]
	e := b.Entities[id]
	if move == "open" && known {
		key := b.loopKey(kind, id, other)
		if !b.mayOpen(kind, id, other) {
			return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		}
		l := &TalkLoop{With: other, Kind: kind, Key: key, Keep: b.loopKeep(kind, id, other), At: b.now}
		words := b.loopWords(k.words+"open", key, 0, l.Keep)
		if !b.goesWell(l, id, other, "open") {
			no := k.words + "open_no"
			if b.Entities[other].Mood > 0 && b.hasWordList(no+"_bright") {
				no += "_bright" // Turned down in good spirits: not “I'm not up to it.”
			}
			effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: b.loopAnswer(words, no, key, 0, l.Keep)})
			effect.entity = e
			return effect
		}
		x := Exchange{Statement: c.Line, Words: words, Reply: b.loopAnswer(words, b.lowList(k.words+"open_yes", other), key, 0, l.Keep)}
		if id == b.playerID() {
			e.Loop = l
			b.Entities[id] = e
		} else {
			b.loopThrough(id, other, l, &x) // Townsfolk talk it through.
		}
		effect := b.socialEffect(id, other, x)
		effect.entity = b.Entities[id]
		return effect
	}
	l := e.Loop
	if move == changeMove && l != nil && l.With == other && l.Kind == kind {
		return b.changeSubject(id, other, c) // talk_acts.go
	}
	if l == nil || l.With != other || l.Kind != kind || !slices.Contains(k.moves, move) {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	next := *l
	next.Keep = maps.Clone(l.Keep)
	words, reply, done := b.loopRound(id, other, &next, move)
	e = b.Entities[id] // The round may leave something owed (owed.go).
	next.At = b.now
	if done {
		e.Loop = nil
		b.Entities[id] = e
		b.loopEnded(id, other, &next)
		e = b.Entities[id]
	} else {
		e.Loop = &next
		b.Entities[id] = e
	}
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: reply})
	effect.entity = e
	return effect
}

// loopMove is the move a townsperson makes on a turn, by their nature.
func (b *Town) loopMove(id string, l *TalkLoop, i int) string {
	o := b.Entities[id]
	pick := seededSample(b.Seed, "loop/move/"+l.Key, uint64(i)) % 3
	var move string
	switch l.Kind {
	case "heart", "past", "fear", "mean":
		move = "share"
		switch {
		case i == 0 && o.Outgoing < traitMiddle && pick != 0:
			move = "ask" // The introverted often ask first.
		case i > 0 && pick == 1:
			move = "ask"
		case i > 0 && pick == 2 && o.Warm >= traitMiddle:
			move = "reassure"
		}
	case "row":
		move = "press"
		switch {
		case o.Warm >= traitMiddle && pick != 0:
			move = "soften" // The warm look for a way out.
		case l.Bad > 0 && pick == 2:
			move = "concede"
		}
	case "tale":
		move = []string{"goon", "twist", "best"}[min(i, 2)] // A tale in order: on, a twist, the best bit.
	case "plan":
		move = []string{"idea", "where", "agree"}[min(i, 2)] // What, where, and agreed.
	case "debate":
		move = []string{"point", "grant", "press"}[min(i, 2)] // A point, a point granted, then pressing it.
	case "comfort":
		move = []string{"listen", "stay", "remember"}[(int(pick)+i)%3]
		if !moveOffered(l, move) {
			move = "listen"
		}
	case "gossip":
		if !moveOffered(l, "dish") {
			if i == 1 && pick == 2 && b.fond(id, l.Keep["!who"]) {
				return "defend"
			}
			return "end"
		}
		move = "dish"
		if pick == 0 {
			move = "ask"
		}
	default:
		move = loopKinds[l.Kind].moves[(int(pick)+i)%3]
	}
	k := loopKinds[l.Kind]
	for _, m := range k.moves { // Something left to say, or end it.
		if !b.usedUp(moveList(l, move), l.Keep) {
			break
		}
		move = m
	}
	return move
}

// loopThrough is townsfolk talking a loop through: moves by the opener's
// nature, a seeded number of turns, each line in the exchange's loop.
func (b *Town) loopThrough(id, other string, l *TalkLoop, x *Exchange) {
	turns := b.numberOf(id, seededNumber{"loop turns", 2, loopMost})
	i := 0
	for ; i < turns; i++ {
		move := b.loopMove(id, l, i)
		if move == "end" || b.usedUp(moveList(l, move), l.Keep) {
			break // Said all they have to say.
		}
		words, reply, done := b.loopRound(id, other, l, move)
		x.Loop[2*i], x.Loop[2*i+1] = words, reply
		if done {
			b.loopEnded(id, other, l)
			return
		}
		if c, ok := b.changeChoice(id, l); ok && l.Bad > l.Good && i+1 < turns && b.changesTack(id, l, i) {
			i++ // Going badly: they change the subject (talk_acts.go).
			x.Loop[2*i], x.Loop[2*i+1] = c.Words, b.changeReply(other, l)
			b.loopEnded(id, other, l)
			return
		}
	}
	words, reply, _ := b.loopRound(id, other, l, "end")
	x.Loop[2*i], x.Loop[2*i+1] = words, reply
	b.loopEnded(id, other, l)
}

// sorryKinds are the kinds of sorry for a row, each answered in its own
// words, so the answer fits what was said (owner's read of the talk
// printouts, 24 December 2026): a plain apology, asking to be forgiven,
// asking to put it right, and missing them.
var sorryKinds = []string{"apology", "forgive", "mend", "miss"}

// sorryList is the word list for one sorry (its key) and part: "" for the
// sorry itself, "_yes" or "_no" for the answer. The kind is seeded by the
// sorry, so the sorry and its answer always share one.
func (b *Town) sorryList(key, part string) string {
	if strings.Contains(key, "/again/") {
		return "row_sorry_again" + part // Said again, after being asked to wait.
	}
	kind := sorryKinds[seededSample(b.Seed, "sorry-kind/"+key, 0)%uint64(len(sorryKinds))]
	return "row_sorry_" + kind + part
}

// freshRow reports whether id fell out with other within the days it can
// still be made up in.
func (b *Town) freshRow(id, other string) bool {
	day, fellOut := b.Entities[id].Rows[other]
	return fellOut && townDay(b.now)-b.rowOpenFrom(id, other, day) <= rowDays
}

// Asked to wait (owner, 24 December 2026: "if a line alludes to follow up
// there needs to be"). A sorry turned down ("Give me a few days.") is kept
// by the one who said it, with the day they may try again: a seeded wait of
// a few days. Not before, and from then a week more to try in, the same
// week a row stays to be made up in. A sorry said again comes in its own
// words, and a townsperson goes to find them to say it (seek.go). The same
// for the player and the townsfolk, either side.
var sorryWait = seededNumber{"sorry wait", 1, 3} // Town days someone asked to wait leaves it before trying again.

// rowOpenFrom is the day a row's week to make it up in runs from: the row,
// or a sorry turned down since, on either side.
func (b *Town) rowOpenFrom(id, other string, day int64) int64 {
	if again, ok := b.Entities[id].SorryAgain[other]; ok {
		day = max(day, again)
	}
	if again, ok := b.Entities[other].SorryAgain[id]; ok {
		day = max(day, again)
	}
	return day
}

// sorryKey is the key a sorry for a row is worded and checked by: a sorry
// said again has its own, so it's said in other words.
func (b *Town) sorryKey(id, other string, day int64) string {
	key := fmt.Sprintf("sorry/%s/%s/%d", id, other, day)
	if again, ok := b.Entities[id].SorryAgain[other]; ok {
		key += fmt.Sprintf("/again/%d", again)
	}
	return key
}

// turnedDown keeps a sorry turned down: the one who said it may try again
// after a seeded wait.
func (b *Town) turnedDown(id, other string) {
	e := b.Entities[id]
	next := maps.Clone(e.SorryAgain)
	if next == nil {
		next = map[string]int64{}
	}
	next[other] = townDay(b.now) + int64(b.numberOf(id, sorryWait))
	e.SorryAgain = next
	b.Entities[id] = e
}

// sorryDue is someone this townsperson said sorry to, was asked to wait,
// and may now try again with, or "".
func (b *Town) sorryDue(id string) string {
	for _, other := range slices.Sorted(maps.Keys(b.Entities[id].SorryAgain)) {
		if o := b.Entities[other]; !o.Dead && !o.Gone && o.Kind == Actor {
			if _, ok := b.sorryChoice(id, other); ok {
				return other
			}
		}
	}
	return ""
}

// sorryChoice is saying sorry for a row, on a later day within a week.
func (b *Town) sorryChoice(id, other string) (DialogueChoice, bool) {
	day, fellOut := b.Entities[id].Rows[other]
	if !fellOut || townDay(b.now) <= day || townDay(b.now)-b.rowOpenFrom(id, other, day) > rowDays {
		return DialogueChoice{}, false
	}
	if again, ok := b.Entities[id].SorryAgain[other]; ok && townDay(b.now) < again {
		return DialogueChoice{}, false // Asked to give it a few days.
	}
	key := b.sorryKey(id, other, day)
	return DialogueChoice{Line: SpeechLine{Topic: loopTopic + "sorry", Intent: "personal", Tone: "plain"}, Words: b.loopWords(b.sorryList(key, ""), key, 0, map[string]string{})}, true
}

// sorryTalk is making up after a row: the other accepts by their warmth,
// whether they still like them, and the days since; the player answers in
// their own words.
func (b *Town) sorryTalk(id, other string, c DialogueChoice) spatialEffect {
	e := b.Entities[id]
	if c.Line.Topic == loopTopic+"sorry-yes" || c.Line.Topic == loopTopic+"sorry-no" {
		t := e.Thread
		if t == nil || t.Step != "sorry" || t.With != other {
			return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		}
		e.Thread = nil
		b.Entities[id] = e
		if c.Line == MakeUpYesLine {
			b.madeUp(id, other)
		} else {
			b.turnedDown(other, id) // They may try again in a few days.
		}
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		effect.entity = b.Entities[id]
		return effect
	}
	day, fellOut := e.Rows[other]
	if !fellOut {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	key := b.sorryKey(id, other, day)
	words := b.loopWords(b.sorryList(key, ""), key, 0, map[string]string{})
	if other == b.playerID() { // The player answers in their own words.
		p := b.Entities[other]
		p.Thread = &TalkThread{With: id, Kind: "sorry", Step: "sorry", Key: key, At: b.now}
		b.Entities[other] = p
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words})
	}
	bonus := int(townDay(b.now) - day)
	if b.Entities[other].Affection[id] > 0 {
		bonus += 2
	}
	x := Exchange{Statement: c.Line, Words: words, Reply: b.loopWords(b.sorryList(key, "_no"), key, 0, map[string]string{})}
	if b.check("loop/sorry/"+key, uint64(townDay(b.now)), loopTarget, modifier(b.Entities[other].Warm), bonus) {
		x.Reply = b.loopWords(b.sorryList(key, "_yes"), key, 0, map[string]string{})
		b.madeUp(id, other)
	} else {
		b.turnedDown(id, other) // Asked to wait: they may try again in a few days.
	}
	effect := b.socialEffect(id, other, x)
	effect.entity = b.Entities[id]
	return effect
}

// sorryAnswers are the player's answers when someone says sorry for a row.
func (b *Town) sorryAnswers(id, other string) []DialogueChoice {
	t := b.Entities[id].Thread
	if t == nil || t.Step != "sorry" || t.With != other || b.now-t.At > threadFresh {
		return nil
	}
	return []DialogueChoice{
		{Line: MakeUpYesLine, Words: b.loopWords(b.sorryList(t.Key, "_yes"), t.Key, 1, map[string]string{})},
		{Line: SpeechLine{Topic: loopTopic + "sorry-no", Intent: "personal", Tone: "plain"}, Words: b.loopWords(b.sorryList(t.Key, "_no"), t.Key, 1, map[string]string{})},
	}
}

// madeUp ends a falling-out on both sides, and they warm a little again.
func (b *Town) madeUp(id, other string) {
	for _, p := range [][2]string{{id, other}, {other, id}} {
		e := b.Entities[p[0]]
		if _, ok := e.SorryAgain[p[1]]; ok {
			next := maps.Clone(e.SorryAgain)
			delete(next, p[1])
			if len(next) == 0 {
				next = nil
			}
			e.SorryAgain = next
		}
		if _, ok := e.Rows[p[1]]; ok {
			next := maps.Clone(e.Rows)
			delete(next, p[1])
			if len(next) == 0 {
				next = nil
			}
			e.Rows = next
		}
		b.Entities[p[0]] = e
		b.warmTo(p[0], p[1])
	}
}

func validTalkLoop(b *Town, id string, l *TalkLoop) error {
	if l == nil {
		return nil
	}
	_, known := loopKinds[l.Kind]
	_, with := b.Entities[l.With]
	if !known || !with || l.With == id || l.Key == "" || l.Turn < 0 || l.Turn > loopMost || l.Good < 0 || l.Good >= loopDeep && l.Kind == "row" || l.Bad < 0 || l.Bad > 1 || l.At < 0 {
		return fmt.Errorf("invalid conversation loop kept by %q", id)
	}
	return nil
}

func validHaggled(b *Town, id string, h *Haggled) error {
	if h == nil {
		return nil
	}
	if b.businessOn(h.Shop) == nil || h.Ware == "" || h.Day < 1 || h.Off < haggleOff || h.Off > loopDeep*haggleOff {
		return fmt.Errorf("invalid haggled price kept by %q", id)
	}
	return nil
}

func validSorryAgain(b *Town, id string, again map[string]int64) error {
	for other, day := range again {
		if _, ok := b.Entities[other]; !ok || other == id || day < 1 {
			return fmt.Errorf("invalid sorry to say again kept by %q", id)
		}
	}
	return nil
}

func validRows(b *Town, id string, rows map[string]int64) error {
	for other, day := range rows {
		if _, ok := b.Entities[other]; !ok || other == id || day < 1 {
			return fmt.Errorf("invalid falling-out kept by %q", id)
		}
	}
	return nil
}

// lowList is a loop's list in a low mood's words, if it has one: a yes to a
// story from someone at mood −3 is "Go on, then.", never "I'm hooked!".
func (b *Town) lowList(list, id string) string {
	if b.Entities[id].Mood <= -2 && b.hasWordList(list+"_low") {
		return list + "_low"
	}
	return list
}
