// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Close company belongs to a pack that switches on the theme. The base game
// keeps plain words. The same rules hold for the player and the townsfolk.
// Only grown-ups, never relatives. A no, a stop or a safeword ends it at
// once, with no roll against it. Someone too far gone to choose is left out.
const ThemeCloseCompany = "close-company"

const closeIntent = "close"

const closeFrom = 17 * 60 // A private evening is asked for from here to the morning.

// CloseScene is a private evening under way. Only a scene the player is in
// is shown. Townsfolk keep theirs off screen. Each pair has their own: one
// couple's evening doesn't keep the rest of the town from theirs.
type CloseScene struct {
	A, Z   string
	Tick   int64
	Step   int
	Full   bool
	Said   []string `json:",omitempty"` // What each has said in it, "id/topic" (close_talk.go).
	Known  []string `json:",omitempty"` // Whose like the other knows, and from which step, "id@step".
	Held   []string `json:",omitempty"` // Who held at coming (close_bed.go).
	Tried  []string `json:",omitempty"` // Who tried to hold.
	Came   []string `json:",omitempty"` // Who came then, including a failed hold.
	Ready  []string `json:",omitempty"` // Who could go again after coming.
	Again  bool     `json:",omitempty"` // Both can go again, once.
	Rounds int      `json:",omitempty"` // Extra rounds already taken.
	Seen   []string `json:",omitempty"` // Grown-ups who already caught this evening (public_company.go).
}

// closeSteps is how many choices an evening has before it ends by itself:
// two when it cuts away, four told in full, and more where a pack tells
// more steps ("close-told-5" and on, up to closeMostSteps), so a longer
// evening is the pack's to write (owner, 26 December 2026).
func (b *Town) closeSteps(s CloseScene) int {
	if !s.Full {
		return 2
	}
	n := 4
	for b.Content != nil && n < closeMostSteps && b.Content.Lines[fmt.Sprintf("close-told-%d", n+1)] != "" {
		n++
	}
	return n
}

const closeMostSteps = 8 // The most steps a pack can give an evening told in full.

func (b *Town) closeCompany() bool { return b.allows(ThemeCloseCompany) }

// closeOf is the private evening these two are having, or nil.
func (b *Town) closeOf(a, z string) *CloseScene {
	for i := range b.Closes {
		if s := &b.Closes[i]; s.A == a && s.Z == z || s.A == z && s.Z == a {
			return s
		}
	}
	return nil
}

// inAnyClose is whether this person is in a private evening with anyone.
func (b *Town) inAnyClose(id string) bool {
	return slices.ContainsFunc(b.Closes, func(s CloseScene) bool { return s.A == id || s.Z == id })
}

// closeAdults is two grown-ups who are not relatives. Partners and
// housemates are allowed; adults() treats those as family for other rules.
func (b *Town) closeAdults(a, z string) bool {
	if a == z || b.Entities[a].Kind != Actor || b.Entities[z].Kind != Actor || b.Entities[a].Dead || b.Entities[z].Dead {
		return false
	}
	if b.isChild(a) || b.isChild(z) {
		return false
	}
	if h := b.Home; h != nil && h.Reason == "cousin" && ((a == h.Owner && z == h.Host) || (a == h.Host && z == h.Owner)) {
		return false
	}
	// No shared forebear, and neither the other's: a parent, a grandparent, a
	// brother or sister, an aunt or uncle, a cousin.
	ours, theirs := b.forebears(a), b.forebears(z)
	for id := range ours {
		if theirs[id] {
			return false
		}
	}
	return true
}

// forebears are someone and everyone they come from, as far as the town knows.
func (b *Town) forebears(id string) map[string]bool {
	all := map[string]bool{}
	next := []string{id}
	for len(next) > 0 {
		who := next[0]
		next = next[1:]
		if who == "" || all[who] {
			continue
		}
		all[who] = true
		next = append(next, b.Entities[who].Parents...)
	}
	return all
}

func (b *Town) closeFancy(a, z string) bool {
	return b.closeAdults(a, z) && b.matchesAttraction(a, z)
}

// CloseCompanyOn reports whether a pack switched the theme on.
func (b *Town) CloseCompanyOn() bool { return b.closeCompany() }

func (b *Town) closeLine(id, fallback string) string {
	return b.packLine(id, fallback)
}

// closeStepLine is a line for where two are in their evening. Told in full,
// a pack may give each step its own words ("close-stay-2"), and a kind of
// play agreed between them its own again ("close-stay-held-2"). Otherwise
// it's the plain line.
func (b *Town) closeStepLine(id, a, z, fallback string) string {
	if s := b.closeOf(a, z); s != nil && s.Full && b.Content != nil {
		for _, try := range b.closeStepIDs(id, a, z, s.Step) {
			if b.Content.Lines[try] != "" {
				return b.closeSpeechWords(a, z, b.closeShadowTold(id, a, z, b.closeLine(try, fallback)))
			}
		}
	}
	return b.closeSpeechWords(a, z, b.closeShadowTold(id, a, z, b.closeLine(id, fallback)))
}

func (b *Town) closeStepIDs(id, a, z string, step int) []string {
	var ids []string
	if b.playAgreed(a, z) {
		ids = append(ids, fmt.Sprintf("%s-%s-%d", id, b.Entities[a].Bonds[z].PlayKind, step+1))
	}
	return append(ids, fmt.Sprintf("%s-%d", id, step+1))
}

// closeTold is what happens at this step of an evening told in full, said
// to the player in the second person, with the other named. Nothing when
// it cuts away, or when the pack tells nothing for the step.
func (b *Town) closeTold(speaker, listener string) string {
	return b.closeToldAsked(speaker, listener, "", "")
}

// closeToldAsked is closeTold, following what was just asked when the pack
// has a telling for that ask: a mouth, a hand, from behind, on top.
func (b *Town) closeToldAsked(speaker, listener, asked, reply string) string {
	s := b.closeOf(speaker, listener)
	if s == nil || !s.Full || b.Content == nil {
		return ""
	}
	if b.closeChildNear(speaker, listener) {
		return "" // Nothing of it is shown when a child is near.
	}
	other := speaker
	if other == b.playerID() {
		other = listener
	}
	told := ""
	if !b.playAgreed(speaker, listener) {
		told = b.closeToldFit(s.Step, asked, speaker, listener)
	} else {
		told = b.closeToldPlayFit(s.Step, asked, reply, speaker, listener)
	}
	if list := fmt.Sprintf("cl_t%d", s.Step+1); told == "" && !b.playAgreed(speaker, listener) && b.closeFitted(list, speaker, listener) != list {
		told = b.closeWords(speaker, listener, b.pickWord(b.closeFitted(list, speaker, listener), b.closeTalkKey(s, speaker, "told")))
	}
	if told == "" {
		for _, try := range b.closeStepIDs("close-told", speaker, listener, s.Step) {
			if b.Content.Lines[try] != "" {
				told = b.closeWords(speaker, listener, b.closeLine(try, ""))
				break
			}
		}
	}
	if told == "" {
		return ""
	}
	bed := b.closeBedTold(speaker, listener, s.Step)
	switch s.Step {
	case 5: // Coming: one telling, and nothing after it.
		if bed != "" && (len(s.Held) > 0 || len(s.Tried) > 0) {
			return bed // Who held, who tried, and who came is in that telling.
		}
		return told
	case 6: // What they held off for comes first, and whether they could go again last.
		if finish := b.closeHeldFinish(s, speaker, listener); finish != "" {
			told = finish
		}
		if again := b.closeAgainTold(s, speaker, listener); again != "" {
			told += " " + again
		}
		return told
	}
	// At most one more thing, so it reads as one moment and not a list: that
	// somebody has just found something out, a like as asked, a toy, or a
	// shadow side.
	if found := b.closeFoundTold(speaker, listener); found != "" {
		return told + "\n" + found
	}
	if like := b.closeLikeTold(s, speaker, listener); like != "" {
		return told + " " + like // As asked (close_talk.go).
	}
	if toy := b.closeToyTold(speaker, listener, s.Step, asked, told); toy != "" {
		return told + " " + toy
	}
	if shadow := b.closeShadowToldLine(speaker, listener); closeShadowToldFits(told, shadow, s.Step) && b.closeShadowToldFitsPlay(speaker, listener, s.Step, shadow) {
		return told + " " + shadow
	}
	return told
}

// closeShadowToldFitsPlay keeps a shadow clause from putting hands on
// someone during watched play, while the bargain is still only looking.
func (b *Town) closeShadowToldFitsPlay(speaker, listener string, step int, shadow string) bool {
	if shadow == "" || !b.playAgreed(speaker, listener) || b.Entities[speaker].Bonds[listener].PlayKind != "watched" || step >= 4 {
		return true
	}
	low := strings.ToLower(shadow)
	for _, word := range []string{"pace", "hand", "lead", "angle", "pressed", "cling", "hold on", "holds on", "touch"} {
		if strings.Contains(low, word) {
			return false
		}
	}
	return true
}

// closeToldFit is a telling that matches the ask, or "" to use the step's own.
func (b *Town) closeToldFit(step int, asked, speaker, listener string) string {
	asked = strings.ToLower(asked)
	list := ""
	switch step {
	case 2: // Hands and mouths: the third step, counted from 0.
		switch {
		case closeAskYouMouth(asked):
			list = "cl_t3_mouth_you"
		case closeAskThemMouth(asked):
			list = "cl_t3_mouth_them"
		case strings.Contains(asked, "mouth") || strings.Contains(asked, "tongue") || strings.Contains(asked, "lick") || strings.Contains(asked, "taste") || strings.Contains(asked, "face") || strings.Contains(asked, "suck") || strings.Contains(asked, "go down"):
			list = "cl_t3_mouth"
		case closeAskYouHand(asked):
			list = "cl_t3_hand_you"
		case closeAskThemHand(asked):
			list = "cl_t3_hand_them"
		case strings.Contains(asked, "finger") || strings.Contains(asked, "hand"):
			list = "cl_t3_hand"
		}
	case 3:
		switch {
		case strings.Contains(asked, "behind"):
			list = "cl_t4_behind"
		case strings.Contains(asked, "on top") || strings.Contains(asked, "get on top") || strings.Contains(asked, "come on top"):
			list = "cl_t4_top"
		case strings.Contains(asked, "knees"):
			list = "cl_t4_knees"
		}
	case 4:
		switch {
		case strings.Contains(asked, "behind"):
			list = "cl_t5_behind"
		case strings.Contains(asked, "pin"):
			list = "cl_t5_pin"
		case strings.Contains(asked, "on top"):
			list = "cl_t5_top"
		}
	case 5: // Coming.
		switch {
		case closeAskYouMouth(asked) || strings.Contains(asked, "my mouth"):
			list = "cl_t6_mouth_you"
		case closeAskThemMouth(asked) || strings.Contains(asked, "mouth") || strings.Contains(asked, "tongue"):
			list = "cl_t6_mouth_them"
		case closeAskYouHand(asked) || strings.Contains(asked, "my hand"):
			list = "cl_t6_hand_you"
		case strings.Contains(asked, "hand") || strings.Contains(asked, "finger"):
			list = "cl_t6_hand"
		}
	case 6: // Afterglow.
		switch {
		case closeAskYouMouth(asked) || strings.Contains(asked, "kiss down"):
			list = "cl_t7_mouth_you"
		case closeAskThemMouth(asked) || strings.Contains(asked, "mouth") || strings.Contains(asked, "lick"):
			list = "cl_t7_mouth_them"
		case closeAskYouHand(asked):
			list = "cl_t7_hand_you"
		case closeAskThemHand(asked):
			list = "cl_t7_hand_them"
		case strings.Contains(asked, "hand") || strings.Contains(asked, "finger"):
			list = "cl_t7_hand"
		}
	}
	if list != "" && !b.hasWordList(list) {
		list = strings.TrimSuffix(strings.TrimSuffix(list, "_you"), "_them")
	}
	if list == "" || !b.hasWordList(list) {
		return ""
	}
	list = b.closeFitted(list, speaker, listener)
	return b.closeWords(speaker, listener, b.pickWord(list, fmt.Sprintf("close/fit/%s/%s/%d/%d", speaker, listener, step, b.now)))
}

// closeToldPlayFit follows a led answer of hands or mouth, so the telling
// doesn't taste when the order was hands.
func (b *Town) closeToldPlayFit(step int, asked, reply, speaker, listener string) string {
	if b.Entities[speaker].Bonds[listener].PlayKind != "led" || step != 2 {
		return ""
	}
	asked, reply = strings.ToLower(asked), strings.ToLower(reply)
	list := ""
	switch {
	case strings.Contains(reply, "hand") || strings.Contains(asked, "hand") && !strings.Contains(asked, "mouth"):
		list = "pl_led_3_hand"
	case strings.Contains(reply, "mouth") || strings.Contains(asked, "mouth") || strings.Contains(asked, "taste"):
		list = "pl_led_3_mouth"
	}
	if list == "" || !b.hasWordList(list) {
		return ""
	}
	return b.closeWords(speaker, listener, b.pickWord(list, fmt.Sprintf("close/playfit/%s/%s/%d/%d", speaker, listener, step, b.now)))
}

// closeAskYouMouth is an ask for the speaker's mouth on the other.
func closeAskYouMouth(asked string) bool {
	return strings.Contains(asked, "let me taste") || strings.Contains(asked, "let me use my mouth") || strings.Contains(asked, "sit on my face") || strings.Contains(asked, "kiss down")
}

// closeAskThemMouth is an ask for the other's mouth on the speaker.
func closeAskThemMouth(asked string) bool {
	return strings.Contains(asked, "taste me") || strings.Contains(asked, "lick me") || strings.Contains(asked, "use your tongue") || strings.Contains(asked, "put your mouth") || strings.Contains(asked, "go down on me") || strings.Contains(asked, "your mouth")
}

// closeAskYouHand is an ask for the speaker's hand on the other.
func closeAskYouHand(asked string) bool {
	return strings.Contains(asked, "my hand") || strings.Contains(asked, "my finger")
}

// closeAskThemHand is an ask for the other's hand on the speaker.
func closeAskThemHand(asked string) bool {
	return strings.Contains(asked, "your hand") || strings.Contains(asked, "your finger") || strings.Contains(asked, "use your hands")
}

// impairingNeed is a pack need whose last stage leaves someone unable to choose.
func impairingNeed(key string) bool {
	return key == "heavy-drink" || strings.HasPrefix(key, "dose-")
}

func (b *Town) tooFarGone(id string) bool {
	e := b.Entities[id]
	for key, n := range b.Rules.Needs {
		if !impairingNeed(key) || len(n.Stages) == 0 {
			continue
		}
		last := n.Stages[len(n.Stages)-1]
		if b.needStage(e, key, b.now).After >= last.After && last.After > 0 {
			return true
		}
	}
	return false
}

func (b *Town) canChoose(id string) bool {
	e := b.Entities[id]
	return e.aware() && !b.tooFarGone(id)
}

// closePrivate reports whether the two are alone: nobody else within earshot,
// and no child near enough to hear or to be on the screen.
func (b *Town) closePrivate(a, z string) bool {
	if b.closeChildNear(a, z) {
		return false
	}
	here, there := b.Entities[a].Placement.Cell, b.Entities[z].Placement.Cell
	for id, e := range b.Entities {
		if id == a || id == z || e.Kind != Actor || e.Dead || !e.aware() {
			continue
		}
		if b.withinEarshot(id, here, conversationReach) || b.withinEarshot(id, there, conversationReach) {
			return false
		}
	}
	return true
}

func (b *Town) closeTied(a, z string) bool {
	if b.Entities[a].Partner == z || b.Entities[z].Partner == a {
		return true
	}
	if b.Entities[a].Bonds[z].LastDate > 0 || b.Entities[z].Bonds[a].LastDate > 0 {
		return true
	}
	day := townDay(b.now)
	return b.willing(a, z, day) && b.willing(z, a, day)
}

func (b *Town) closeReady(a, z string) bool {
	return b.closeHour() && b.closeWilling(a, z) && b.closeClear(a, z) && !b.inAnyClose(a) && !b.inAnyClose(z)
}

// closeHour is the evening and the night: nobody asks anyone to stay the
// night over breakfast.
func (b *Town) closeHour() bool {
	m := b.ClockMinute(b.now)
	return m >= closeFrom || m < dayStartMinute
}

// closeWilling is everything a private evening asks of two people but being
// alone for it.
func (b *Town) closeWilling(a, z string) bool {
	if !b.closeCompany() || !b.closeAdults(a, z) || !b.closeFancy(a, z) || !b.closeFancy(z, a) {
		return false
	}
	if !b.canChoose(a) || !b.canChoose(z) || !b.closeTied(a, z) {
		return false
	}
	ra, rz := b.Entities[a].Bonds[z], b.Entities[z].Bonds[a]
	if ra.AtOdds || rz.AtOdds || ra.Estranged || rz.Estranged {
		return false
	}
	day := townDay(b.now)
	return day > ra.CloseNo && day > rz.CloseNo && day > ra.CloseDay && day > rz.CloseDay
}

func (b *Town) inClose(id, other string) bool {
	return b.closeOf(id, other) != nil
}

func (b *Town) closeAskWords(id, other string) string {
	if b.outgoingNow(id) <= introvertedLevel {
		return b.closeLine("close-ask-quiet", "Would you like to stay a while?")
	}
	return b.closeLine("close-ask", "Stay with me a while?")
}

func (b *Town) closeLines(speaker, listener string) []DialogueChoice {
	if !b.closeCompany() {
		return nil
	}
	if pending := b.closeAnswerLines(speaker, listener); len(pending) > 0 {
		return pending
	}
	if pending := b.roomAnswerLines(speaker, listener); len(pending) > 0 {
		return pending // night_rooms.go
	}
	if b.inClose(speaker, listener) {
		if words := b.publicWatchPair(speaker, listener); words != "" || b.closeOf(speaker, listener) == nil {
			return nil
		}
		return b.closeSceneLines(speaker, listener)
	}
	if b.nightPlaces() && b.roomAskReady(speaker, listener) && !b.closePrivate(speaker, listener) {
		return []DialogueChoice{b.roomAskChoice()}
	}
	if !b.closeReady(speaker, listener) {
		return nil
	}
	return []DialogueChoice{{
		Line:  SpeechLine{Topic: "ask", Intent: closeIntent, Tone: "plain"},
		Words: b.closeAskWords(speaker, listener),
	}}
}

func (b *Town) closeAnswerLines(speaker, listener string) []DialogueChoice {
	r := b.Entities[speaker].Bonds[listener]
	if r.Offer != "close-ask" || townDay(r.OfferTick) != townDay(b.now) {
		return nil
	}
	return []DialogueChoice{
		{Line: SpeechLine{Topic: "answer", Intent: closeIntent, Tone: "yes"}, Words: b.closeLine("close-yes", "I'd like that.")},
		{Line: SpeechLine{Topic: "answer", Intent: closeIntent, Tone: "no"}, Words: b.closeLine("close-no", "Not tonight.")},
	}
}

func (b *Town) closeSceneLines(speaker, listener string) []DialogueChoice {
	choices := []DialogueChoice{
		{Line: SpeechLine{Topic: "stay", Intent: closeIntent, Tone: "plain"}, Words: b.closeStepLine("close-stay", speaker, listener, "Stay.")},
		{Line: SpeechLine{Topic: "slow", Intent: closeIntent, Tone: "plain"}, Words: b.closeStepLine("close-slow", speaker, listener, "Take it slow.")},
		{Line: SpeechLine{Topic: "check", Intent: closeIntent, Tone: "plain"}, Words: b.closeCheckLine("close-check", speaker, listener, "Are you all right?")},
		{Line: SpeechLine{Topic: "stop", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("close-stop", "Let's stop.")},
	}
	if s := b.closeOf(speaker, listener); s != nil && s.Full && (b.outgoingNow(speaker) >= outgoingLevel || b.closeLikeOf(speaker) == "lead") {
		if words := b.closeStepLine("close-full-ask", speaker, listener, ""); words != "" {
			choices = append(choices[:3], append([]DialogueChoice{{
				Line: SpeechLine{Topic: "full", Intent: closeIntent, Tone: "plain"}, Words: words,
			}}, choices[3:]...)...)
		}
	}
	choices = b.closeTalkFirst(speaker, choices) // What they like best, first (close_talk.go).
	if again := b.closeAgainLines(speaker, listener); len(again) > 0 {
		choices = append(again, choices...)
	}
	talk := append(b.closeTalkLines(speaker, listener), b.touchLines(speaker, listener)...)
	return append(choices[:len(choices)-1:len(choices)-1], append(talk, choices[len(choices)-1])...) // Talk before the stop.
}

func (b *Town) closeSpeak(speaker, listener string, choice DialogueChoice) spatialEffect {
	if b.inClose(speaker, listener) {
		if words := b.publicWatchPair(speaker, listener); words != "" || !b.inClose(speaker, listener) {
			if words == "" {
				words = b.publicUneasy()
			}
			return spatialEffect{kind: "close_uneasy", entityID: speaker, entity: b.Entities[speaker], message: words}
		}
	}
	line := choice.Line
	x := Exchange{Statement: line, Words: choice.Words}
	switch line.Topic {
	case "ask":
		if listener == b.playerID() {
			x.Delivery = "pending"
			return b.socialEffect(speaker, listener, x)
		}
		if b.closeAgrees(listener, speaker) {
			x.Delivery, x.Reply = "yes", b.closeLine("close-yes", "I'd like that.")
		} else {
			x.Delivery, x.Reply = "no", b.closeLine("close-no", "Not tonight.")
		}
	case "answer":
		x.Delivery = line.Tone
		if line.Tone == "yes" {
			x.Reply = b.closeLine("close-yes", "I'd like that.")
		} else {
			x.Reply = b.closeLine("close-no", "Not tonight.")
		}
	case closeLikeAsk, closeLikeTell, closePraise, closeLaugh, closeFoundEasy, closeFoundKeen:
		x.Delivery, x.Reply = line.Topic, b.closeTalkReply(listener, speaker, line.Topic) // close_talk.go
	case touchSelf, touchWatch, touchBoth, touchHelp:
		x.Delivery, x.Reply = line.Topic, b.touchReply(listener, speaker, line.Topic) // self_touch.go
		if speaker == b.playerID() || listener == b.playerID() {
			effect := b.socialEffect(speaker, listener, x)
			if told := b.touchTold(speaker, listener, line.Topic); told != "" {
				effect.message += "\n" + told
			}
			return effect
		}
	case "stop":
		x.Delivery, x.Reply = "stop", b.closeLine("close-stopped", "They stop. That's the end of it.")
	case "check":
		if b.closeWantsStop(listener, speaker) {
			x.Delivery, x.Reply = "stop", b.closeLine("close-stop", "Let's stop.")
		} else {
			x.Delivery, x.Reply = "check", b.closeCheckReply(listener, speaker)
		}
	case "again":
		x.Delivery, x.Reply = "again", b.closeBeat(listener, speaker, "again")
	default:
		x.Delivery = line.Topic
		x.Reply = b.closeBeat(listener, speaker, line.Topic)
		if s := b.closeOf(speaker, listener); s != nil && (speaker == b.playerID() || listener == b.playerID()) {
			effect := b.socialEffect(speaker, listener, x)
			if told := b.closeToldAsked(speaker, listener, x.Words, x.Reply); told != "" {
				effect.message += "\n" + told
			}
			if s.Step+1 < b.closeSteps(*s) {
				return effect
			}
			cut := b.closeLine("close-cut", "The evening goes on, and the telling cuts away.") + " " // The last of it: how it ended, told to the player.
			if s.Full {
				cut = ""
			}
			effect.message += "\n" + cut + b.closeAfterWords(b.closeWent(speaker, listener))
			if b.playAgreed(speaker, listener) && b.Content != nil && b.Content.Lines["play-care"] != "" {
				effect.message += " " + b.closeLine("play-care", "") // The care afterwards (agreed_play.go).
			}
			return effect
		}
	}
	return b.socialEffect(speaker, listener, x)
}

// closeAgrees is whether the one asked wants to stay. A no is a no: the
// check decides only whether they say yes, and a leaning never turns a no.
// Play already agreed for tonight is a yes to starting it.
func (b *Town) closeAgrees(asked, asker string) bool {
	if !(b.closeReady(asker, asked) || b.closeReady(asked, asker)) {
		return false
	}
	if b.playAgreed(asked, asker) {
		return true
	}
	return b.closeSaysYes(asked, asker)
}

func (b *Town) closeSaysYes(asked, asker string) bool {
	e := b.Entities[asked]
	lean := min(3, max(-3, b.loveShift(asked, asker, "date")+b.loveShift(asker, asked, "date")))
	return b.check("close/agree/"+asked+"/"+asker, uint64(max(b.now, 1)), b.rangeFor("close/target/"+asked, 11, 15),
		e.DrawnTo[asker]/2, e.Affection[asker]/2, e.Trust[asker]/2, modifier(e.Warm), e.Mood, modifier(b.charmNow(b.Entities[asker])), lean)
}

func (b *Town) closeWantsStop(id, other string) bool {
	e := b.Entities[id]
	return e.Mood < 0 && !b.check("close/stay/"+id+"/"+other, uint64(max(b.now, 1)), 12, e.Mood, modifier(e.Warm), e.Trust[other]/2)
}

func (b *Town) closeBeat(listener, speaker, topic string) string {
	if keen := b.closeKeenBack(listener, speaker, topic); keen != "" {
		return b.closeSpeechWords(listener, speaker, keen) // What they like best (close_talk.go).
	}
	if topic == "slow" {
		return b.closeStepLine("close-slow-back", listener, speaker, "Slow is fine.")
	}
	if topic == "full" {
		if words := b.closeStepLine("close-full-back", listener, speaker, ""); words != "" {
			return words
		}
	}
	if topic == "again" {
		return b.closeStepLine("close-again-back", listener, speaker, "Again.")
	}
	return b.closeStepLine("close-stay-back", listener, speaker, "Yes. Stay.")
}

func (b *Town) applyClose(e Event) {
	x := e.Payload.Dialogue
	if x.Statement.Intent != closeIntent {
		return
	}
	saved := b.now
	b.now = e.Tick // A no or a stop belongs to the day it was said on.
	defer func() { b.now = saved }()
	if roomTopic(x.Statement.Topic) {
		b.applyRoom(e) // night_rooms.go
		return
	}
	if playTopic(x.Statement.Topic) {
		b.applyPlay(e) // agreed_play.go
		return
	}
	a, z := e.ActorID, e.Payload.Target
	switch x.Statement.Topic {
	case "ask":
		if x.Delivery == "pending" {
			b.changeBond(z, a, func(r *Bond) { r.Offer = "close-ask"; r.OfferTick = e.Tick })
			return
		}
		b.finishCloseAsk(a, z, x.Delivery == "yes", e.Tick)
	case "answer":
		b.changeBond(a, z, func(r *Bond) { r.Offer = ""; r.OfferTick = 0 })
		b.finishCloseAsk(z, a, x.Delivery == "yes", e.Tick)
	case closeLikeAsk, closeLikeTell, closePraise, closeLaugh, closeFoundEasy, closeFoundKeen:
		b.noteCloseTalk(a, z, x.Statement.Topic) // close_talk.go
	case touchSelf, touchWatch, touchBoth, touchHelp:
		b.noteCloseTalk(a, z, x.Statement.Topic) // self_touch.go
	case "stop":
		b.endClose(a, z, "stopped")
	case "check":
		if x.Delivery == "stop" {
			b.endClose(a, z, "stopped")
		}
	case "again":
		b.closeTakeAgain(a, z)
	default:
		b.advanceClose(a, z)
	}
}

func (b *Town) finishCloseAsk(asker, asked string, yes bool, tick int64) {
	if !yes {
		day := townDay(tick)
		b.changeBond(asked, asker, func(r *Bond) { r.CloseNo = day; r.Offer = ""; r.OfferTick = 0 })
		return
	}
	if !b.closeAdults(asker, asked) || !b.canChoose(asker) || !b.canChoose(asked) {
		return
	}
	b.Closes = append(slices.Clone(b.Closes), CloseScene{A: asker, Z: asked, Tick: tick, Full: b.ScenesFull}) // A copy: a staged town shares the list (coordinator.go).
}

func (b *Town) advanceClose(a, z string) {
	if b.closeOf(a, z) == nil {
		return
	}
	b.Closes = slices.Clone(b.Closes) // A staged town shares the list (coordinator.go).
	s := b.closeOf(a, z)
	if s.Step == 1 {
		b.closeFindOut(a, z) // Their clothes are off (close_found.go).
	}
	s.Step++
	b.closeBedEnter(s)
	if s.Step >= b.closeSteps(*s) {
		if !s.Full && b.closeBed() {
			b.closeResolveHold(s)
			b.closeResolveAgain(s)
		}
		b.endClose(a, z, b.closeWent(a, z))
	}
}

func (b *Town) closeWent(a, z string) string {
	score := func(id, other string) int {
		e := b.Entities[id]
		return e.Mood + modifier(e.Warm) + e.DrawnTo[other]/3 + e.Trust[other]/3 + b.loveShift(id, other, "date") + b.BodyModifier(id, b.now)
	}
	ok := b.check("close/went/"+a+"/"+z, uint64(max(b.now, 1)), b.rangeFor("close/went/"+a, 10, 14), score(a, z), score(z, a), b.closeFit(a, z))
	if ok && b.check("close/tender/"+a+"/"+z, uint64(max(b.now, 1)), 12, b.Entities[a].Warm, b.Entities[z].Warm) {
		return "close"
	}
	if ok {
		return "awkward"
	}
	return "flat"
}

func (b *Town) endClose(a, z, how string) {
	b.Closes = slices.DeleteFunc(slices.Clone(b.Closes), func(s CloseScene) bool { return s.A == a && s.Z == z || s.A == z && s.Z == a })
	if len(b.Closes) == 0 {
		b.Closes = nil
	}
	for _, p := range [][2]string{{a, z}, {z, a}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.CloseDay, r.CloseAt, r.CloseWent = townDay(b.now), b.now, how })
	}
	b.playCare(a, z) // Care follows a stop as well (agreed_play.go).
	if how == "stopped" || how == "uneasy" {
		return
	}
	for _, p := range [][2]string{{a, z}, {z, a}} {
		id, other := p[0], p[1]
		switch how {
		case "close":
			b.warmTo(id, other)
			e := b.Entities[id]
			b.gladden(id, &e)
			b.Entities[id] = e
		case "awkward":
			e := b.Entities[id]
			feel(&e.Embarrassed, &e.EmbarrassedFade, &e.Pleased, &e.PleasedFade, b.embarrassedStepOf(id, e), FeltEmbarrassed, FeltMoreEmbarrassed, FeltEased)
			b.Entities[id] = e
		case "flat":
			b.coolTo(id, other)
		}
	}
}

func (b *Town) closeAfterWords(how string) string {
	switch how {
	case "close":
		return b.closeLine("close-after-close", "Afterwards you both feel a little closer.")
	case "awkward":
		return b.closeLine("close-after-awkward", "Afterwards it's a little awkward.")
	case "flat":
		return b.closeLine("close-after-flat", "Afterwards it feels as if it fell flat.")
	case "stopped":
		return b.closeLine("close-stopped", "They stop. That's the end of it.")
	case "uneasy":
		return b.publicUneasy()
	}
	return b.closeLine("close-cut", "The evening goes on, and the telling cuts away.")
}

// closeResident lets townsfolk ask, answer and carry a scene by the same
// rules, off screen. A scene the player is in waits for the player's choices.
func (b *Town) closeResident(speaker, listener string) (spatialEffect, bool) {
	if !b.closeCompany() || speaker == b.playerID() {
		return spatialEffect{}, false
	}
	if b.inClose(speaker, listener) {
		if words := b.publicWatchPair(speaker, listener); words != "" || !b.inClose(speaker, listener) {
			if words == "" {
				return spatialEffect{}, true
			}
			return spatialEffect{kind: "close_uneasy", entityID: speaker, entity: b.Entities[speaker], message: words}, true
		}
		if listener == b.playerID() {
			return spatialEffect{}, false
		}
		choice := b.closeSceneLines(speaker, listener)[0]
		if b.closeWantsStop(speaker, listener) {
			choice = DialogueChoice{Line: SpeechLine{Topic: "stop", Intent: closeIntent, Tone: "plain"}, Words: b.closeLine("close-stop", "Let's stop.")}
		} else if b.closeOf(speaker, listener).Step == 0 {
			choice = b.closeSceneLines(speaker, listener)[1] // Take it slow first, sometimes.
			if b.outgoingNow(speaker) >= outgoingLevel || b.closeLikeOf(speaker) != "" {
				choice = b.closeSceneLines(speaker, listener)[0] // Or what they like best (close_talk.go).
			}
		} else if again := b.closeAgainLines(speaker, listener); len(again) > 0 && b.check("close/again-ask/"+speaker+"/"+listener, uint64(max(b.now, 1)), closeTalkTarget, modifier(b.outgoingNow(speaker)), b.closeFit(speaker, listener)) {
			choice = again[0]
		} else if talk := b.closeTalkLines(speaker, listener); len(talk) > 0 && b.check("close/talk/"+speaker+"/"+listener, uint64(max(b.now, 1)), closeTalkTarget, modifier(b.outgoingNow(speaker))) {
			choice = talk[0] // A word between steps, now and then.
		} else if touch := b.touchLines(speaker, listener); len(touch) > 0 && b.check("close/touch/"+speaker+"/"+listener, uint64(max(b.now, 1)), closeTalkTarget, modifier(b.outgoingNow(speaker)), modifier(b.Entities[speaker].Curious)) {
			choice = touch[int(seededSample(b.Seed, "close/touch-way/"+speaker+"/"+listener, uint64(max(b.now, 1)))%uint64(len(touch)))]
		}
		effect := b.closeSpeak(speaker, listener, choice)
		if s := b.closeOf(speaker, listener); s != nil && s.Step+1 >= 2 && choice.Line.Topic != "stop" && choice.Line.Topic != "check" {
			effect.message = b.closeLine("close-cut", "The evening goes on, and the telling cuts away.")
		}
		return effect, true
	}
	if r := b.Entities[listener].Bonds[speaker]; r.Offer == "close-ask" && listener != b.playerID() {
		answer := "no"
		if b.closeAgrees(listener, speaker) {
			answer = "yes"
		}
		words := b.closeLine("close-no", "Not tonight.")
		if answer == "yes" {
			words = b.closeLine("close-yes", "I'd like that.")
		}
		choice := DialogueChoice{Line: SpeechLine{Topic: "answer", Intent: closeIntent, Tone: answer}, Words: words}
		return b.closeSpeak(listener, speaker, choice), true
	}
	if !b.closeReady(speaker, listener) {
		return spatialEffect{}, false
	}
	if !b.chance("close/ask/"+speaker+"/"+listener, uint64(max(b.now, 1)), noticeOutOf, int64(b.Entities[speaker].DrawnTo[listener]+b.outgoingNow(speaker)+b.Entities[speaker].Mood)) {
		return spatialEffect{}, false
	}
	choice := DialogueChoice{Line: SpeechLine{Topic: "ask", Intent: closeIntent, Tone: "plain"}, Words: b.closeAskWords(speaker, listener)}
	return b.closeSpeak(speaker, listener, choice), true
}

func (b *Town) closeMenu(speaker, listener string, choices []DialogueChoice) []DialogueChoice {
	if !b.closeCompany() {
		return choices
	}
	if pending := b.closeAnswerLines(speaker, listener); len(pending) > 0 {
		return pending
	}
	if pending := b.roomAnswerLines(speaker, listener); len(pending) > 0 {
		return pending
	}
	if pending := b.playLines(speaker, listener); len(pending) > 0 && b.Entities[speaker].Bonds[listener].Offer == "play-ask" {
		return pending
	}
	if b.inClose(speaker, listener) {
		return append(b.closeSceneLines(speaker, listener), b.playLines(speaker, listener)...)
	}
	return append(append(choices, b.closeLines(speaker, listener)...), b.playLines(speaker, listener)...)
}

// closeIDs lists grown-ups the theme can reach, for tests.
func (b *Town) closeGrown() []string {
	var ids []string
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if b.Entities[id].Kind == Actor && !b.isChild(id) && !b.Entities[id].Dead {
			ids = append(ids, id)
		}
	}
	return ids
}
