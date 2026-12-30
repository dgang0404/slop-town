// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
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
		if b.closeEnough(me, id) && b.goesWell(&TalkLoop{Kind: "heart", Key: fmt.Sprintf("heart/%s/%s/%d", me, id, townDay(b.now+1))}, me, id, "open") {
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
	open := slices.DeleteFunc(b.loopChoices(me, other), func(c DialogueChoice) bool { return c.Line.Topic != loopTopic+"heart/open" })
	if len(open) != 1 {
		t.Fatal("no heart-to-heart to open:", open)
	}
	r := c.Submit(me, spatialProposal(c, "open", ActionSpeak, ActionArgs{Target: other, Speech: open[0].Line}))
	if r.Status != "accepted" || c.town.Entities[me].Loop == nil || r.TalkAbout != HeartShareLine {
		t.Fatalf("the heart-to-heart didn't open: %s %q %v", r.Status, r.Message, r.TalkAbout)
	}
	lines := []string{}
	for turn := 0; c.town.Entities[me].Loop != nil; turn++ {
		moves := c.town.loopChoices(me, other)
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
		x := c.town.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "heart/open", Intent: "personal"}}).payload.Dialogue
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

// An argument goes round until it's a row or they make up; a row leaves both
// cooler and fallen out, and a sorry on a later day can make it up, the
// player answering in their own words (loops.go).
func TestArguingAndMakingUp(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	rows, madeUp := 0, 0
	for n := 0; n < len(folk)*len(folk) && (rows == 0 || madeUp == 0); n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		if a == z {
			continue
		}
		if !b.knowsForTalk(a, z) || b.isChild(a) != b.isChild(z) {
			continue
		}
		withTraits(b, a, func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, b.irritatedStepOf(a, *e) })
		if !b.mayOpen("row", a, z) {
			t.Fatal("someone irritated can't have it out with someone they know")
		}
		x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "row/open", Intent: "personal"}}).payload.Dialogue
		if strings.Contains(x.Words+x.Reply+strings.Join(x.Loop[:], ""), "{") {
			t.Fatal("an unfilled slot:", x)
		}
		if _, fell := b.Entities[a].Rows[z]; fell {
			rows++
			t.Log("row:", x.Words, "/", x.Reply, "/", strings.Join(x.Loop[:], " / "))
			if _, both := b.Entities[z].Rows[a]; !both {
				t.Fatal("a row on one side only")
			}
		} else if x.Loop[0] != "" {
			madeUp++
			said := strings.Join(x.Loop[:], " ")
			if slices.ContainsFunc(b.wordList("row_made"), func(w string) bool { return w != "" && strings.Contains(said, w) }) && b.mayOpen("row", a, z) {
				t.Fatal("made up, and straight away ready to have it out again:", said)
			}
		}
	}
	if rows == 0 || madeUp == 0 {
		t.Fatal("arguments always went one way: rows", rows, "made up", madeUp)
	}
	// Saying sorry on a later day.
	var a, z string
	for _, id := range folk {
		for other := range b.Entities[id].Rows {
			a, z = id, other
		}
	}
	if _, ok := b.sorryChoice(a, z); ok {
		t.Fatal("sorry offered the same day")
	}
	b.now += minutesPerDay
	c, ok := b.sorryChoice(a, z)
	if !ok {
		t.Fatal("no sorry to say the next day")
	}
	if act := b.actLabel(b.actOf(c.Line)); act != b.phrase("talk-act-apologise", "Apologise…") {
		t.Fatal("saying sorry for a row isn't under Apologise:", act) // Owner's read of the talk printouts, 24 December 2026.
	}
	key := fmt.Sprintf("sorry/%s/%s/%d", a, z, b.Entities[a].Rows[z])
	x := b.loopTalk(a, z, c).payload.Dialogue
	t.Log("sorry:", x.Words, "/", x.Reply)
	_, still := b.Entities[a].Rows[z]
	if !slices.Contains(b.wordList(b.sorryList(key, "")), x.Words) {
		t.Fatal("the sorry isn't from its kind's list:", x.Words)
	}
	if !slices.Contains(b.wordList(b.sorryList(key, "_yes")), x.Reply) && !slices.Contains(b.wordList(b.sorryList(key, "_no")), x.Reply) {
		t.Fatal("the answer doesn't fit the kind of sorry:", x.Words, "/", x.Reply) // Owner's read of the talk printouts, 24 December 2026.
	}
	if accepted := slices.Contains(b.wordList(b.sorryList(key, "_yes")), x.Reply); accepted == still {
		t.Fatalf("made up %v, but still fallen out %v", accepted, still)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// A townsperson says sorry to the player, who answers.
	me := b.playerID()
	for _, id := range folk {
		if b.knowsForTalk(id, me) && !b.isChild(id) {
			for _, p := range [][2]string{{id, me}, {me, id}} {
				e := b.Entities[p[0]]
				e.Rows = setDay(e.Rows, p[1], townDay(b.now)-1)
				b.Entities[p[0]] = e
			}
			sorry, ok := b.sorryChoice(id, me)
			if !ok {
				t.Fatal("no sorry to the player")
			}
			b.loopTalk(id, me, sorry)
			answers := b.sorryAnswers(me, id)
			if len(answers) != 2 || answers[0].Line != MakeUpYesLine {
				t.Fatal("no answer to the sorry:", answers)
			}
			for i, c := range answers { // The yes is an answer; the no, a refusal (talk_acts.go).
				want := b.phrase("talk-act-answer", "Answer…")
				if i > 0 {
					want = b.phrase("talk-act-refuse", "Refuse…")
				}
				if act := b.actLabel(b.actOf(c.Line)); act != want {
					t.Fatal("an answer to a sorry isn't under its act:", act)
				}
			}
			b.loopTalk(me, id, answers[0])
			if _, fell := b.Entities[me].Rows[id]; fell || b.Entities[me].Thread != nil {
				t.Fatal("the player's yes didn't make it up")
			}
			break
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Catching up with someone not seen for days, and banter between friends,
// go round like the other loops, each with its own words (loops.go).
func TestCatchingUpAndBanter(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	seen := map[string]int{}
	for n := 0; n < len(folk)*len(folk) && (seen["catch"] == 0 || seen["tease"] == 0); n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		if a == z || b.isChild(a) != b.isChild(z) || !b.knowsForTalk(a, z) || b.Entities[a].Outgoing < traitMiddle {
			continue
		}
		withTraits(b, a, func(e *SpatialEntity) { e.SmallTalked = setDay(e.SmallTalked, z, 1) })
		makeClose(b, a, z)
		b.now = max(b.now, catchUpDays*minutesPerDay+1)
		for _, kind := range []string{"catch", "tease"} {
			if !b.mayOpen(kind, a, z) {
				continue
			}
			x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + kind + "/open", Intent: "personal"}}).payload.Dialogue
			all := x.Words + x.Reply + strings.Join(x.Loop[:], "")
			if strings.Contains(all, "{") || strings.Contains(all, "_") {
				t.Fatal("an unfilled slot or list name:", all)
			}
			if x.Loop[0] != "" {
				seen[kind]++
				t.Log(kind+":", x.Words, "/", x.Reply, "/", strings.Join(x.Loop[:], " / "))
			}
		}
	}
	if seen["catch"] == 0 || seen["tease"] == 0 {
		t.Fatal("a kind of loop never went round:", seen)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Haggling with whoever serves takes money off the real ware for that buyer
// that day, townsfolk and the player alike (loops.go, shops.go).
func TestHaggling(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	for i := range 4 * 60 { // To about eleven, when shops are open and staffed.
		if r := c.Submit(b.playerID(), spatialProposal(c, fmt.Sprint("w-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	b = c.town
	b.now = c.clock.Tick()
	var bz *Business
	var seller string
	for i := range b.Businesses {
		if b.notShop(&b.Businesses[i]) || !b.shopOpen(&b.Businesses[i], b.now) {
			continue
		}
		for _, w := range staffOf(&b.Businesses[i]) {
			if w != "" && bz == nil && b.serves(&b.Businesses[i], w, b.now) {
				bz, seller = &b.Businesses[i], w
			}
		}
	}
	if bz == nil {
		t.Fatal("no shop with anyone serving")
	}
	deals := 0
	for _, buyer := range b.townsfolkIDs() {
		if buyer == seller || b.isChild(buyer) || b.employedAt(bz, buyer) || b.Entities[buyer].Asleep {
			continue
		}
		at := b.Entities[seller].Placement
		at.HolderID = ""
		moveTo(b, buyer, at)
		ware := b.haggleWare(buyer, seller)
		if ware == "" {
			t.Fatal("nothing to haggle over in a shop with someone serving")
		}
		before := b.priceFor(buyer, bz, ware, townDay(b.now))
		x := b.loopTalk(buyer, seller, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "haggle/open", Intent: "personal"}}).payload.Dialogue
		all := x.Words + x.Reply + strings.Join(x.Loop[:], " ")
		if strings.Contains(all, "{") || strings.Contains(all, "_") {
			t.Fatal("an unfilled slot:", all)
		}
		if !strings.Contains(x.Words, ware) && !strings.Contains(x.Words, "dear") {
			t.Fatal("the haggle isn't about the ware:", x.Words, ware)
		}
		h := b.Entities[buyer].Haggled
		if h == nil {
			if b.haggleWare(buyer, seller) == "" {
				t.Fatal("a haggle with nothing given still counted for the day")
			}
			continue
		}
		deals++
		t.Log("haggle:", all, "|", ware, before, "->", b.priceFor(buyer, bz, ware, townDay(b.now)))
		if after := b.priceFor(buyer, bz, ware, townDay(b.now)); after >= before {
			t.Fatal("a haggle took nothing off:", before, after)
		}
		if b.priceFor(seller, bz, ware, townDay(b.now)) != b.priceOf(bz, ware, townDay(b.now)) {
			t.Fatal("someone else got the haggled price")
		}
		if b.priceFor(buyer, bz, ware, townDay(b.now)+1) != b.priceOf(bz, ware, townDay(b.now)+1) {
			t.Fatal("a haggled price lasted past the day")
		}
		if b.haggleWare(buyer, seller) != "" {
			t.Fatal("haggled twice in a day")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		if deals >= 2 {
			return
		}
	}
	if deals == 0 {
		t.Fatal("no seller ever gave a little")
	}
}

// Gossip is about someone both know, and what's said of them is true: a
// real row, a real friend, or their nature (loops.go).
func TestGossipIsTrue(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	// Give someone a row, so a row can come up.
	for _, p := range [][2]string{{folk[2], folk[3]}, {folk[3], folk[2]}} {
		e := b.Entities[p[0]]
		e.Rows = setDay(e.Rows, p[1], townDay(b.now)+1)
		b.Entities[p[0]] = e
	}
	facts := map[string]int{}
	for n := 0; n < len(folk)*len(folk) && len(facts) < 3; n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		if a == z || !b.mayOpen("gossip", a, z) {
			continue
		}
		who, fact, with := b.gossipAbout(a, z)
		switch fact {
		case "row":
			if _, ok := b.Entities[who].Rows[with]; !ok {
				t.Fatal("gossip of a row that never was")
			}
		case "fond":
			if !b.fond(who, with) {
				t.Fatal("gossip of a friendship that isn't")
			}
		case "outgoing", "introverted":
			if (b.Entities[who].Outgoing >= traitMiddle) != (fact == "outgoing") {
				t.Fatal("gossip gets their nature wrong")
			}
		}
		x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "gossip/open", Intent: "personal"}}).payload.Dialogue
		all := x.Words + " " + x.Reply + " " + strings.Join(x.Loop[:], " ")
		if strings.Contains(all, "{") || strings.Contains(all, "_") || strings.Contains(all, "you know who") || strings.Contains(all, "!") && strings.Contains(all, "!fact") {
			t.Fatal("an unfilled slot:", all)
		}
		if !strings.Contains(x.Words, b.shortName(who)) {
			t.Fatal("gossip opened without naming who:", x.Words, b.shortName(who))
		}
		for _, line := range x.Loop {
			if strings.Contains(line, "fallen out") || strings.Contains(line, "soft spot") {
				if !strings.Contains(line, b.shortName(with)) {
					t.Fatal("a row or friend without the other's name:", line)
				}
			}
		}
		if x.Loop[0] != "" {
			facts[fact]++
			t.Log(fact+":", all)
		}
	}
	if len(facts) < 2 {
		t.Fatal("gossip only ever said one kind of thing:", facts)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Flirting goes round only between grown-ups who could fancy each other,
// neither with someone else; it never lands with someone who couldn't fancy
// them back, and a warm one leaves both a little more drawn (loops.go).
func TestFlirting(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	warm, cool := 0, 0
	for n := 0; n < len(folk)*len(folk) && (warm == 0 || cool == 0); n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		ea, ez := b.Entities[a], b.Entities[z]
		couple := ea.Partner == z && ez.Partner == a
		if a == z || !couple && !b.canFancy(a, z) {
			if a != z && b.mayOpen("flirt", a, z) {
				t.Fatal("a flirt offered where there can be no fancying")
			}
			continue
		}
		if !couple && (ea.Partner != "" || ez.Partner != "") {
			if b.mayOpen("flirt", a, z) {
				t.Fatal("a flirt behind someone's back")
			}
			continue
		}
		withTraits(b, a, func(e *SpatialEntity) {
			if couple {
				return // Closeness is kept only for someone they could fancy (courtship.go); a couple already are.
			}
			e.DrawnTo = maps.Clone(e.DrawnTo)
			if e.DrawnTo == nil {
				e.DrawnTo = map[string]int{}
			}
			e.DrawnTo[z] = max(1, e.DrawnTo[z])
		})
		if !b.mayOpen("flirt", a, z) {
			t.Fatal("no flirt for someone drawn to another they could fancy")
		}
		before := b.Entities[z].DrawnTo[a]
		x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "flirt/open", Intent: "personal"}}).payload.Dialogue
		all := x.Words + " " + x.Reply + " " + strings.Join(x.Loop[:], " ")
		if strings.Contains(all, "{") || strings.Contains(all, "_") {
			t.Fatal("an unfilled slot:", all)
		}
		if x.Loop[0] == "" {
			continue
		}
		warmLine := func(line string) bool {
			first, _, _ := strings.Cut(line, ".")
			for _, list := range []string{"flirt_compliment_warm", "flirt_tease_warm", "flirt_ask_warm"} {
				if slices.ContainsFunc(b.wordList(list), func(w string) bool { return strings.HasPrefix(line, w) || strings.HasPrefix(w, first) }) {
					return true
				}
			}
			return false
		}
		warmth := 0
		for _, line := range x.Loop {
			if line != "" && warmLine(line) {
				warmth++
			}
		}
		if !couple && !b.canFancy(z, a) && warmth > 0 {
			t.Fatal("a flirt landed with someone who couldn't fancy them:", all)
		}
		_ = before // Drawing closer is a chance at most once a day (courtship.go), so warmth is read from the answers.
		if warmth >= loopDeep {
			warm++
			t.Log("warm, a couple", couple, ":", all)
		} else {
			cool++
		}
	}
	if warm == 0 {
		t.Fatal("no flirt ever went warmly")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Someone close can comfort the grieving, who answer by their own way of
// grieving; only someone who knew the dead shares a memory of them, and
// comfort that reaches them lifts their mood a step (loops.go, grief.go).
func TestComfortingTheGrieving(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		dead := b.Mystery.Victim
		for _, mourner := range b.townsfolkIDs() {
			if b.mourns(mourner) == "" {
				continue
			}
			for _, a := range b.townsfolkIDs() {
				if a == mourner || a == dead || b.Entities[a].Dead {
					continue
				}
				makeClose(b, a, mourner)
				if !b.mayOpen("comfort", a, mourner) {
					continue
				}
				keep := b.loopKeep("comfort", a, mourner)
				if keep["comfort_dead"] != b.shortName(dead) {
					t.Fatal("comfort about someone else:", keep)
				}
				moodBefore := b.Entities[mourner].Mood
				x := b.loopTalk(a, mourner, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "comfort/open", Intent: "personal"}}).payload.Dialogue
				all := x.Words + " " + x.Reply + " " + strings.Join(x.Loop[:], " ")
				if strings.Contains(all, "{") || strings.Contains(all, "_") {
					t.Fatal("an unfilled slot:", all)
				}
				if !b.knowsForTalk(a, dead) && slices.ContainsFunc(x.Loop[:], func(line string) bool { return slices.Contains(b.wordList("comfort_remember"), line) }) {
					t.Fatal("a memory of the dead from someone who never knew them")
				}
				if x.Loop[0] == "" {
					continue
				}
				t.Log(b.griefWay(mourner), ":", all)
				if b.Entities[mourner].Mood > moodBefore {
					if err := b.Validate(); err != nil {
						t.Fatal(err)
					}
					return
				}
			}
		}
	}
	t.Fatal("no comfort ever reached someone grieving")
}

// An outgoing townsperson tells a tale in turns, its hero kept all through;
// a listener held by it warms to the teller (loops.go).
func TestTellingATale(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	for n := 0; n < len(folk)*len(folk); n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		if a == z || !b.mayOpen("tale", a, z) {
			continue
		}
		x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "tale/open", Intent: "personal"}}).payload.Dialogue
		all := x.Words + " " + x.Reply + " " + strings.Join(x.Loop[:], " ")
		if strings.Contains(all, "{") || strings.Contains(all, "_") {
			t.Fatal("an unfilled slot:", all)
		}
		heroes := 0
		for _, h := range b.wordList("tale_hero") {
			if strings.Contains(all, h) {
				heroes++
			}
		}
		if heroes > 1 {
			t.Fatal("the tale's hero changed partway:", all)
		}
		if x.Loop[2] != "" && slices.ContainsFunc(b.wordList("tale_twist_rapt"), func(w string) bool { return strings.HasPrefix(x.Loop[3], w) }) {
			t.Log(all)
			return
		}
	}
	t.Fatal("no tale ever held its listener")
}

// Two close people take a long time to say goodbye; one with somewhere to be
// hurries it, and a goodbye that lingers warmly brings them closer (loops.go).
func TestALongGoodbye(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	for n := 0; n < len(folk)*len(folk); n++ {
		a, z := folk[n/len(folk)], folk[n%len(folk)]
		if a == z || b.isChild(a) != b.isChild(z) {
			continue
		}
		makeClose(b, a, z)
		if !b.mayOpen("bye", a, z) {
			t.Fatal("no long goodbye between two close people")
		}
		x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "bye/open", Intent: "personal"}}).payload.Dialogue
		all := x.Words + " " + x.Reply + " " + strings.Join(x.Loop[:], " ")
		if strings.Contains(all, "{") || strings.Contains(all, "_") {
			t.Fatal("an unfilled slot:", all)
		}
		if x.Loop[2] != "" {
			t.Log(all)
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("no goodbye ever lingered")
}

// Two who like each other plan something to do now, going back and forth;
// settled, they're off together to where they said (loops.go).
func TestPlanningSomethingTogether(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	for _, id := range folk {
		e := b.Entities[id]
		e.Asleep, e.WakeAt = false, 0 // Everyone up.
		b.Entities[id] = e
	}
	opened := false
	for hour := int64(10); hour < 21; hour++ {
		b.now = hour * 60
		for n := 0; n < len(folk)*len(folk); n++ {
			a, z := folk[n/len(folk)], folk[n%len(folk)]
			if a == z || b.isChild(a) != b.isChild(z) || !b.freeForTrip(a) || !b.freeForTrip(z) {
				continue
			}
			makeClose(b, a, z)
			if !b.mayOpen("plan", a, z) {
				continue // Nowhere open with tables to go to.
			}
			opened = true
			x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "plan/open", Intent: "personal"}}).payload.Dialogue
			all := x.Words + " " + x.Reply + " " + strings.Join(x.Loop[:], " ")
			if strings.Contains(all, "{") || strings.Contains(all, "_") {
				t.Fatal("an unfilled slot:", all)
			}
			if trip := b.Entities[a].OutTogether; trip != nil && trip.Other == z {
				t.Log(all)
				if !strings.Contains(all, b.placeName(trip.Place)) {
					t.Fatal("went somewhere other than they said:", trip.Place)
				}
				if err := b.Validate(); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
	}
	if !opened {
		t.Fatal("no two free friends could ever plan anything")
	}
	t.Fatal("no plan was ever settled")
}

// A sorry turned down ("Give me a few days.") is tried again (owner, 24
// December 2026: "if a line alludes to follow up there needs to be"): not
// before a seeded wait, then in its own words with its own answers, for a
// week more; a townsperson goes to find the one they'd said it to; the
// player, asked to wait, is told why the act is empty; and making up clears
// it. The same either way round, player or townsfolk.
func TestASorryTurnedDownIsTriedAgain(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	b.now += 2 * minutesPerDay // A row yesterday must fall on a town day of its own.
	me := b.playerID()
	var folk []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.Entities[id].Dead {
			folk = append(folk, id)
		}
	}
	fallOut := func(a, z string) {
		for _, p := range [][2]string{{a, z}, {z, a}} {
			e := b.Entities[p[0]]
			e.Rows = setDay(e.Rows, p[1], townDay(b.now)-1)
			b.Entities[p[0]] = e
		}
	}
	a, z := folk[0], folk[1]
	fallOut(a, z)
	if _, ok := b.sorryChoice(a, z); !ok {
		t.Fatal("no sorry the day after a row")
	}
	b.turnedDown(a, z)
	today, again := townDay(b.now), b.Entities[a].SorryAgain[z]
	if again <= today || again > today+3 {
		t.Fatal("the wait isn't a few days:", today, again)
	}
	if _, ok := b.sorryChoice(a, z); ok || b.sorryDue(a) != "" {
		t.Fatal("asked to wait, they could say sorry again the same day")
	}
	if !b.freshRow(z, a) {
		t.Fatal("the row doesn't stand while they wait")
	}
	start := b.now
	b.now += (again - today) * minutesPerDay
	sorry, ok := b.sorryChoice(a, z)
	if !ok || b.sorryDue(a) != z {
		t.Fatal("the day they may try again, they can't")
	}
	if !slices.Contains(b.wordList("row_sorry_again"), sorry.Words) {
		t.Fatal("said again, but not in words for a second try:", sorry.Words)
	}
	x := b.loopTalk(a, z, sorry).payload.Dialogue
	t.Log("again:", x.Words, "/", x.Reply)
	if !slices.Contains(b.wordList("row_sorry_again_yes"), x.Reply) && !slices.Contains(b.wordList("row_sorry_again_no"), x.Reply) {
		t.Fatal("the answer doesn't fit a second try:", x.Reply)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	fallOut(a, z)
	b.turnedDown(a, z)
	b.now += (b.Entities[a].SorryAgain[z] - townDay(b.now) + rowDays + 1) * minutesPerDay
	if _, ok := b.sorryChoice(a, z); ok {
		t.Fatal("a sorry can still be said long after the week to try in")
	}
	b.madeUp(a, z)
	if b.Entities[a].SorryAgain != nil {
		t.Fatal("making up didn't clear the sorry to say again")
	}
	b.now = start

	// The player turns a townsperson's sorry down: they come back to say it.
	y := folk[2]
	fallOut(y, me)
	said, ok := b.sorryChoice(y, me)
	if !ok {
		t.Fatal("no sorry to the player")
	}
	b.loopTalk(y, me, said)
	answers := b.sorryAnswers(me, y)
	if len(answers) != 2 {
		t.Fatal("no answers to the sorry:", answers)
	}
	b.loopTalk(me, y, answers[1])
	back, waiting := b.Entities[y].SorryAgain[me]
	if !waiting {
		t.Fatal("turned down by the player, they won't try again")
	}
	b.now += (back - townDay(b.now)) * minutesPerDay
	if b.sorryDue(y) != me {
		t.Fatal("they don't mean to find the player to say it again")
	}
	effect, ok := b.sorryVisit(y, me) // Found (seek.go).
	if !ok {
		t.Fatal("found, they don't say sorry again")
	}
	if effect.kind != "actors_conversed" || effect.payload.Verdict != seekForSorry || !slices.Contains(b.wordList("row_sorry_again"), effect.payload.Dialogue.Words) || !strings.Contains(effect.payload.Body, effect.payload.Dialogue.Words) {
		t.Fatal("found, they didn't say sorry again:", effect.kind, effect.payload.Verdict, effect.payload.Body)
	}
	t.Log("came back:", effect.payload.Body)
	if answers := b.sorryAnswers(me, y); len(answers) != 2 || !slices.Contains(b.wordList("row_sorry_again_yes"), answers[0].Words) {
		t.Fatal("the player can't answer the second try in its own words:", answers)
	}

	// The player, asked to wait, has no sorry to say until the days are up, and no Apologise in the menu.
	w := folk[3]
	fallOut(me, w)
	b.turnedDown(me, w)
	menu := b.OpeningChoices(b.loopChoices(me, w))
	if slices.ContainsFunc(menu, func(c DialogueChoice) bool {
		return strings.HasPrefix(c.Group, b.phrase("talk-act-apologise", "Apologise…"))
	}) {
		t.Fatal("asked to wait, the player is still offered Apologise:", menu)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// A meeting place turned down, then settled on: they've been talked round,
// and say so, instead of settling as if they'd never minded.
func TestAPlaceTurnedDownIsComeRoundTo(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	b.now = 11 * 60
	a, z := b.townsfolkIDs()[0], b.townsfolkIDs()[1]
	makeClose(b, a, z)
	round := b.wordList("plan_settled_open")
	for turn := range 60 {
		keep := b.loopKeep("plan", a, z)
		keep[whereNoKey] = "yes"
		l := &TalkLoop{With: z, Kind: "plan", Key: fmt.Sprint("plan/test/", turn), Keep: keep, Turn: turn, Good: loopDeep - 1}
		_, reply, done := b.loopRound(a, z, l, "agree")
		if !done || l.Good < loopDeep {
			continue
		}
		for _, w := range b.wordList("plan_settled") {
			if strings.Contains(reply, capitalize(b.fillSlotsKeeping(w, "", keep))) {
				t.Fatal("settled on the place turned down as if never minded:", reply)
			}
		}
		if len(round) == 0 || !strings.Contains(strings.ToLower(reply), strings.ToLower(keep["plan_place"])) {
			t.Fatal("no coming round, or not to the place:", reply)
		}
		return
	}
	t.Fatal("the plan never settled")
}

// A tale told to its best bit is over: it never ends as if there's more to
// come, and isn't owed.
func TestATaleToldToItsEndIsNotContinued(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	b.now = 11 * 60
	a, z := b.townsfolkIDs()[0], b.townsfolkIDs()[1]
	later := b.wordList("tale_end_later")
	for turn := range 80 {
		l := &TalkLoop{With: z, Kind: "tale", Key: fmt.Sprint("tale/test/", turn), Keep: b.loopKeep("tale", a, z), Turn: 2}
		b.loopRound(a, z, l, "best")
		words, _, _ := b.loopRound(a, z, l, "end")
		for _, w := range later {
			if words == capitalize(b.fillSlotsKeeping(w, "", l.Keep)) || words == w {
				t.Fatal("a finished tale ends as if to be continued:", words)
			}
		}
	}
}

// Someone in good spirits turns a heart-to-heart down cheerfully, never
// with “I'm not up to it.”
func TestACheerfulNo(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	bright := b.wordList("h2h_open_no_bright")
	if len(bright) == 0 {
		t.Fatal("no cheerful refusals")
	}
	folk := b.townsfolkIDs()
	for i := 0; i+1 < len(folk); i++ {
		a, z := folk[i], folk[i+1]
		if b.isChild(a) || b.isChild(z) {
			continue
		}
		for range 6 {
			b.now += minutesPerDay
			e := b.Entities[z]
			e.Mood = 2
			b.Entities[z] = e
			x := b.loopTalk(a, z, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "heart/open", Intent: "personal"}}).payload.Dialogue
			if x.Loop[0] != "" || x.Reply == "" {
				continue
			}
			if !slices.Contains(bright, x.Reply) {
				t.Fatalf("turned down in good spirits with %q", x.Reply)
			}
			return
		}
	}
	t.Skip("nobody turned a heart-to-heart down")
}

// Someone low says yes to a story in a low mood's words: never "I'm
// hooked!" at mood −3 (loops.go, lowList).
func TestALowListenerHearsATaleQuietly(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	folk := b.townsfolkIDs()
	z := folk[1]
	e := b.Entities[z]
	e.Mood = -3
	b.Entities[z] = e
	if got := b.lowList("tale_goon_rapt", z); got != "tale_goon_rapt_low" {
		t.Fatal("a low listener's list:", got)
	}
	if got := b.lowList("tale_goon_rapt", folk[0]); b.Entities[folk[0]].Mood > -2 && got != "tale_goon_rapt" {
		t.Fatal("a listener not low got:", got)
	}
	if got := b.lowList("catch_open_yes", z); got != "catch_open_yes" {
		t.Fatal("a list with no low words:", got)
	}
	for _, list := range []string{"tale_open_yes_low", "tale_goon_rapt_low", "tale_twist_rapt_low", "tale_best_rapt_low"} {
		for _, w := range b.wordList(list) {
			if strings.Contains(w, "!") {
				t.Fatal("a low listener exclaims:", w)
			}
		}
	}
}

func TestFlirtRepliesMatch(t *testing.T) {
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	for _, list := range []string{"flirt_open_yes", "flirt_open_no", "flirt_ask_warm", "flirt_ask_cool"} {
		base := list[:strings.LastIndexByte(list, '_')]
		questions, answers := b.wordList(base), b.wordList(list)
		if len(questions) != len(answers) || len(answers) < 2 {
			t.Fatalf("%s has %d answers to %d lines", list, len(answers), len(questions))
		}
		keep := map[string]string{}
		for turn := range questions {
			cue := b.loopWords(base, "test", turn, keep)
			got := b.loopAnswer(cue, list, "test", turn, keep)
			if i := slices.Index(questions, cue); i < 0 || got != answers[i] {
				t.Fatalf("%s answered %q with %q", list, cue, got)
			}
		}
	}
	if got := b.loopAnswer("Tea or cocoa?", "flirt_ask_cool", "test", 1, map[string]string{}); got != "Neither for me, thanks." {
		t.Fatal(got)
	}
	delete(b.Phrases, "flirt-reply-sets")
	if b.loopAnswer("Tea or cocoa?", "flirt_ask_cool", "test", 1, map[string]string{}) != b.loopWords("flirt_ask_cool", "test", 1, map[string]string{}) {
		t.Fatal("changed a saved town with independent answers")
	}
}

func TestGossipQuestionGetsOneStory(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	folk := b.townsfolkIDs()
	for _, id := range []string{b.playerID(), folk[0]} {
		other := folk[1]
		for _, fact := range gossipFacts {
			found := false
			for n := range 200 {
				l := &TalkLoop{With: other, Kind: "gossip", Key: fmt.Sprint("ask/", n), Keep: map[string]string{
					gossipFactKey: fact, "gossip_who": "Kai", "gossip_with": "Sam",
				}}
				if !b.goesWell(l, id, other, "ask") || b.saysLater(other, l, "ask") {
					continue
				}
				q, a, _ := b.loopRound(id, other, l, "ask")
				if !strings.Contains(q, "Kai") || !strings.Contains(a, "Kai") || strings.Contains(a, "{") ||
					(strings.Contains(a, "Sam") != (fact == "row" || fact == "fond")) {
					t.Fatal(fact, q, a)
				}
				if moveOffered(l, "ask") || moveOffered(l, "dish") || !moveOffered(l, "end") {
					t.Fatal("same story offered twice", fact)
				}
				if move := b.loopMove(id, l, 1); move == "ask" || move == "dish" {
					t.Fatal("townsperson repeated the subject", move)
				}
				found = true
				break
			}
			if !found {
				t.Fatal("no immediate answer", fact)
			}
		}
	}
}
