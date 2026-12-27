// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// The talk printouts (docs/plans/talk-printouts.md, roadmap step 10): short
// scenes of talk alone, for the owner to read for coherence, flow and tone.
// Each scene is set up the way the tests set one up, by a developer's tool:
// someone is picked among the townsfolk where the scene is, the player is
// put beside them, and how the two feel about each other is set. From there
// everything is played by the game's own rules. Nothing in a game calls
// this; it is for the printouts alone.

// TalkStage is how a scene begins.
type TalkStage struct {
	Where  string // A kind of place, as placeKind gives it ("street", "pub"), "any" for anywhere at all, "field" for the town's field, or "work" for a coworker on shift (someone at their work, if the player has none); "" for anywhere.
	Pick   int    // Which of the townsfolk who fit, in the town's order.
	Liking int    // How much the two like each other, 1 to 10; 0 leaves it as the town has it.
	Trust  int    // How far each trusts the other's word; 0 leaves it.
	Mood   int    // The townsperson's mood, -3 to 3.
	Drawn  int    // How drawn to each other they are, 1 to 10; 0 leaves it.
	Row    bool   // They fell out yesterday.
	Cross  bool   // The player is cross, as at being told something that wasn't so: enough to have it out (a row, loops.go).
	Pair   bool   // Two townsfolk off work who talk to each other, with the player standing by: the second came out to see the first and has just found them (seek.go).
	// Strangers: the two have never met. Someone who isn't family, a friend
	// or a regular of the player's, and neither knows the other from before;
	// Liking and Trust are left unset, as between people who've never met.
	Strangers bool
	OffWork   bool // Someone off work, with a job somewhere other than the player's: free to joke, and teased about their work.
	Private   bool // Off work, with nobody else within earshot, for what's said between two.
	// Fancy: someone the player could fancy, and who could fancy them back,
	// grown-ups and not related (close_company.go); FancyPlay: and drawn to
	// the same kind of agreed play as the player (agreed_play.go). Only
	// where a pack switched those themes on.
	Fancy, FancyPlay bool
	FancyIfAny       bool     // Fancy when anyone there fits; when nobody does, someone who fits comes in for the evening, and failing that anyone there will do.
	Trans            bool     // A trans grown-up, for a printout that needs one.
	Identity         string   // The townsperson's identity a scene needs, such as "trans woman"; empty leaves whoever fits.
	Keeper           bool     // Someone keeping a night place, on shift there (night_talk.go).
	PlayerMood       int      // The player's own mood, -3 to 3; 0 leaves it.
	Asked            string   // Earlier today they asked the player this (an offer, offers.go: "casual", "friend"), still to answer.
	Kindness         string   // Earlier today they did the player this kindness: kindHand, kindGift or kindComfort (kindness.go).
	Free             bool     // Not at work, or busy at their post: a guest, not the staff.
	Alone            bool     // The player at their own home, with nobody else on that floor: for a scene by themselves.
	Past             []string // What happened before the scene: PastFond, PastWary, PastSeen, PastComic, PastDated, PastLied.
	// The natures the scene needs, for the player and for the townsperson:
	// a teasing scene wants someone outgoing, a lie someone who isn't
	// prickly (lies.go). Whatever is left at 0 stays as the town made them.
	Player, Them Nature
}

// Nature is someone's hidden traits, 1 to 10 each, as the town keeps them
// (world.go); 0 leaves one as it is.
type Nature struct {
	Outgoing, Warm, Curious, Careful, Nerves, Charm int
	Rough                                           int    // How readily they swear (rough_talk.go).
	Toys                                            int    // How readily they want and use a grown-up's toy (sex_toys.go).
	Like, Pace, Play                                string // What they like in bed, how hard, and agreed play (close_bed.go).
	Genitals                                        string // The body a scene needs (body.go); empty leaves the seed's.
}

// setNature gives someone the traits a scene needs.
func (b *Town) setNature(id string, n Nature) {
	e := b.Entities[id]
	for _, t := range []struct {
		to   *int
		want int
	}{{&e.Outgoing, n.Outgoing}, {&e.Warm, n.Warm}, {&e.Curious, n.Curious}, {&e.Careful, n.Careful}, {&e.Nerves, n.Nerves}, {&e.Charm, n.Charm}, {&e.RoughHabit, n.Rough}, {&e.ToyHabit, n.Toys}} {
		if t.want != 0 {
			*t.to = max(1, min(10, t.want))
		}
	}
	if closeLikeOK(n.Like) {
		e.CloseLike = n.Like
	}
	if closePaceOK(n.Pace) {
		e.ClosePace = n.Pace
	}
	if closePlayOK(n.Play) {
		e.ClosePlay = n.Play
	}
	if validGenitals(n.Genitals) && !b.isChild(id) && (e.Identity == "" || genitalsFit(e.Identity, n.Genitals)) {
		e.Genitals = n.Genitals
	}
	b.Entities[id] = e
}

// What can have happened before a scene, as the town keeps it, so the talk
// it leads to is there to be had (docs/plans/talk-printouts.md).
const (
	PastFond  = "fond"  // The player is fond of someone else in town: a secret to confide (confidences.go).
	PastWary  = "wary"  // Someone let the player down: someone to warn them about (warnings.go).
	PastSeen  = "seen"  // The player saw two people about earlier: things to tell, or twist (lies_told.go).
	PastComic = "comic" // Earlier, the two of them saw someone drop something with a clatter, and kept a straight face: a laugh to share (humour.go).
	PastDated = "dated" // The two of them went out together earlier today (courtship.go).
	PastLied  = "lied"  // Earlier, they told the player someone saw a third sit down, and the one said to have seen it didn't remember: a lie to dispute (confront.go).
)

var errNoPast = errors.New("the town has too few others for what happened before")

// StagedTalk is who a scene is with, and where.
type StagedTalk struct {
	With, Second string // The townsperson, and for a pair the second.
	Where        string // The kind of place they're in.
	Coworker     bool   // At work with the player, not only at their own work.
	Keeper       string // At a night place, its keeper on shift there, if any (night_talk.go).
}

// crossSteps is how cross a scene that wants it makes the player.
const crossSteps = 2

// ErrNobodyToStage is a scene nobody there fits, at that hour.
var ErrNobodyToStage = errors.New("nobody there fits the scene")

// StageTalk sets a scene up. It changes the town, as a test does.
func (c *Coordinator) StageTalk(st TalkStage) (StagedTalk, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	saved := c.town.now
	c.town.now = c.clock.Tick() // The minute it's staged at: the live town's clock is unset between turns.
	defer func() { c.town.now = saved }()
	staged, err := c.town.stageTalk(st)
	if err != nil {
		return staged, err
	}
	c.town.setNature(c.town.playerID(), st.Player)
	if st.Cross {
		p := c.town.Entities[c.town.playerID()]
		c.town.irritate(&p, c.town.playerID(), crossSteps)
		c.town.Entities[c.town.playerID()] = p
	}
	if staged.With != "" {
		c.town.setNature(staged.With, st.Them)
	}
	if staged.Second != "" {
		c.town.setNature(staged.Second, st.Them) // Two of a kind, in a scene of two townsfolk.
	}
	c.town.stageToys(c.town.playerID(), st.Player)
	if staged.With != "" {
		c.town.stageToys(staged.With, st.Them)
	}
	if staged.Second != "" {
		c.town.stageToys(staged.Second, st.Them)
	}
	if len(st.Past) == 0 {
		return staged, err
	}
	var last uint64
	if len(c.events) > 0 {
		last = c.events[len(c.events)-1].Sequence
	}
	return staged, c.town.stagePast(st.Past, staged.With, last)
}

func (b *Town) stageTalk(st TalkStage) (StagedTalk, error) {
	player := b.playerID()
	if st.Alone {
		return b.stageAlone()
	}
	work := b.workplaceOf(player)
	fits := func(id string) bool {
		e := b.Entities[id]
		if id == player || e.Kind != Actor || b.homeOf(id) == nil || e.Asleep || e.Dead || e.Gone || e.Placement.HolderID != "" {
			return false
		}
		if st.Pair && (!b.isTownsfolk(id) || b.residentBusy(id, b.now) || e.PausedUntil > b.now || b.onShift(id)) {
			return false // Free to stop for a word, and not at work (small_talk.go).
		}
		if st.Strangers && (!b.isTownsfolk(id) || b.isFamily(id, player) || e.Bonds[player].Rank > 0 || b.Entities[player].Bonds[id].Rank > 0 || b.regulars(id, player) || b.introducedTo(id, player) || b.introducedTo(player, id)) {
			return false // Someone they'd know however the town began, or staff off shift, who take no turns to give their name.
		}
		if st.OffWork && (b.onShift(id) || b.residentBusy(id, b.now) || b.workplaceOf(id) == nil || b.workplaceOf(id) == work) {
			return false
		}
		if st.Private && (b.onShift(id) || b.residentBusy(id, b.now) || !b.outOfEarshot(id, player)) { // Off work, so no coworkers come by.
			return false
		}
		if st.Free && (b.onShift(id) || b.residentBusy(id, b.now) || b.workplaceOf(id) != nil && b.workplaceOf(id).FloorID == e.Placement.Cell.FloorID) {
			return false // A guest, not the staff of this place.
		}
		if (st.Fancy || st.FancyPlay) && (!b.closeAdults(id, player) || e.Partner != "" && e.Partner != player || b.Entities[player].Partner != "" && b.Entities[player].Partner != id) { // Never behind someone's back. Attraction is set for the scene.
			return false
		}
		if st.FancyPlay && b.sharedPlay(id, player) == "" {
			return false
		}
		if st.Trans && !b.hasThisToTell(id) {
			return false
		}
		if st.Identity != "" && e.Identity != st.Identity {
			return false
		}
		if st.Them.Genitals != "" && e.Identity != "" && !genitalsFit(e.Identity, st.Them.Genitals) {
			return false
		}
		if st.Keeper {
			bz := b.businessAt(e.Placement.Cell)
			if bz == nil || !nightKind(bz.Kind) || !b.keeperOf(id, bz) {
				return false
			}
		}
		if _, door := b.doorAt(e.Placement.Cell); door {
			return false // In a doorway, where a closed door would stop the talk's sound.
		}
		kind := b.stageKind(e.Placement.Cell)
		switch st.Where {
		case "": // Anywhere but someone's home.
			return kind != PlaceHome
		case "any": // Anywhere, their own home too.
			return true
		case "field": // On the town's field, where the bugs and games are.
			return b.onField(id)
		case "night": // A cabaret, a club or an inn (night_places.go).
			return nightKind(kind)
		case "stage": // Where the stage is, and not the one who will take it (stage_show.go).
			z := b.stagePlace()
			return z != nil && e.Placement.Cell.FloorID == z.FloorID && !b.performs(id)
		case "work": // A coworker on shift, or with no work of their own, someone at theirs.
			theirs := b.workplaceOf(id)
			return theirs != nil && (work == nil || theirs == work) && b.placeKind(e.Placement.Cell) == theirs.Kind && kind != PlaceStreet
		}
		return kind == st.Where
	}
	var found []string
	for _, id := range b.sortedActors() {
		if fits(id) {
			found = append(found, id)
		}
	}
	brought := ""
	if len(found) == 0 && st.Fancy && st.FancyIfAny {
		st.Fancy = false
		var anchors []string // Anyone there, for someone who fits to come in beside.
		for _, id := range b.sortedActors() {
			if fits(id) {
				anchors = append(anchors, id)
			}
		}
		st.Fancy, st.Where = true, "any"
		for _, id := range b.sortedActors() {
			if len(anchors) > 0 && fits(id) && b.drinkGrown(id) {
				brought = id // Out for the evening: they come in.
				break
			}
		}
		if brought != "" {
			at, ok := b.besideSquare(b.Entities[anchors[0]].Placement.Cell, nil)
			if !ok {
				brought = ""
			} else {
				b.putForTalk(brought, at)
				found = []string{brought}
				st.Pick = 0
			}
		}
		if brought == "" {
			found = anchors
		}
	}
	if len(found) == 0 {
		return StagedTalk{}, ErrNobodyToStage
	}
	with := found[st.Pick%len(found)]
	staged := StagedTalk{With: with, Where: b.stageKind(b.Entities[with].Placement.Cell)}
	staged.Coworker = st.Where == "work" && work != nil && b.workplaceOf(with) == work
	if st.Where == "field" {
		staged.Where = "field" // The field lies along a street.
	}
	at := b.Entities[with].Placement.Cell
	if st.Pair {
		second := ""
		for _, id := range found {
			if id != with && (!b.worksShifts(id) || b.offWork(id, townDay(b.now)) || b.workDone(id, b.now)) && (!b.isStaffMember(id) || b.castAway(id, b.now)) { // Their time is their own, and no post holds them, so the visit holds (outings.go, neededOuting).
				second = id
				break
			}
		}
		if second == "" {
			return StagedTalk{}, ErrNobodyToStage
		}
		next, ok := b.besideSquare(at, nil)
		if !ok {
			return StagedTalk{}, ErrNobodyToStage
		}
		b.putForTalk(second, next)
		staged.Second = second
		b.stageFeelings(with, second, st)
		for _, id := range []string{with, second} { // On their feet, side by side.
			e := b.Entities[id]
			e.Seated = false
			b.Entities[id] = e
		}
		w := b.Entities[with] // Stopped for them, as for a word (player_chat.go).
		w.PausedUntil = b.now + b.minutes(talkPause)
		b.Entities[with] = w
		e := b.Entities[second] // They came out to see them, and have just found them: they keep them company, and talk (seek.go).
		day := townDay(b.now)
		e.Outing, e.OutingDay, e.VisitedDay = seekPrefix+with, day, day
		e.VisitUntil = b.now + 1 + b.visitLength(second, day) // The first word on the next minute.
		b.Entities[second] = e
		mine, ok := b.besideSquare(at, []CellPosition{next})
		if !ok {
			return StagedTalk{}, ErrNobodyToStage
		}
		b.putForTalk(player, mine)
		b.comfortable(player, with, second)
		return staged, nil
	}
	mine, ok := b.besideSquare(at, nil)
	if !ok {
		return StagedTalk{}, ErrNobodyToStage
	}
	b.putForTalk(player, mine)
	b.comfortable(player, with)
	b.stageFeelings(with, player, st)
	if st.Strangers {
		b.unmeet(with, player)
	} else if st.Liking > 0 {
		b.metBefore(with, player) // Feelings for each other: they've met.
	}
	if bz := b.businessAt(b.Entities[with].Placement.Cell); bz != nil && nightKind(bz.Kind) {
		e := b.Entities[with] // They stay for the evening out, keeper or not.
		e.PausedUntil = max(e.PausedUntil, b.now+90)
		b.Entities[with] = e
		for _, id := range b.sortedActors() {
			if id != with && b.keeperOf(id, bz) && b.Entities[id].Placement.Cell.FloorID == bz.FloorID {
				staged.Keeper = id
				break
			}
		}
		if staged.Keeper == "" && bz.Worker != "" && bz.Worker != with && !b.Entities[bz.Worker].Dead {
			staged.Keeper = bz.Worker // The printout needs someone at the door, even if they had gone home.
		}
		if staged.Keeper == "" {
			for _, id := range staffOf(bz) {
				if id != with && !b.Entities[id].Dead {
					staged.Keeper = id
					break
				}
			}
		}
		if staged.Keeper != "" {
			e := b.Entities[with] // Waiting while the player has a word at the door.
			e.PausedUntil = max(e.PausedUntil, b.now+90)
			b.Entities[with] = e
			k := b.Entities[staged.Keeper]
			k.Asleep, k.Gone = false, false
			b.Entities[staged.Keeper] = k
			if at, ok := b.besideSquare(b.Entities[player].Placement.Cell, []CellPosition{e.Placement.Cell}); ok {
				b.putForTalk(staged.Keeper, at) // Come over to greet the player, so the word at the door is had beside the one they came to see.
			}
			k = b.Entities[staged.Keeper]
			k.PausedUntil = max(k.PausedUntil, b.now+90)
			b.Entities[staged.Keeper] = k
		}
	}
	if brought != "" {
		e := b.Entities[brought] // In for the evening, and stopped for a word.
		e.PausedUntil = max(e.PausedUntil, b.now+b.minutes(talkPause))
		b.Entities[brought] = e
	}
	if st.PlayerMood != 0 {
		p := b.Entities[player]
		p.Mood, p.MoodFade = max(-3, min(3, st.PlayerMood)), b.moodStepFor(player, st.PlayerMood)
		b.Entities[player] = p
	}
	if st.Asked != "" {
		b.changeBond(player, with, func(r *Bond) { r.Offer, r.OfferTick, r.RefusedUntil = st.Asked, b.now-5, 0 })
	}
	if st.Kindness != "" {
		b.kindnessDone(player, with, st.Kindness, max(1, b.now-40))
	}
	return staged, nil
}

// comfortable starts those in a scene fed and with no need of the bathroom,
// so the talk is what's read, not "Go now or carry on?" in the middle of it
// (owner, 24 December 2026, from the talk printouts).
func (b *Town) comfortable(ids ...string) {
	for _, id := range ids {
		e := b.Entities[id]
		beenToToilet(&e, b.now)            // toilet.go
		e.AteBy, e.Hungry = b.now+1, false // eating.go
		b.Entities[id] = e
	}
}

// metBefore makes two people regulars to each other if they weren't known
// already: seen about for days, so each greets the other as someone known.
func (b *Town) metBefore(a, z string) {
	if b.knowsGreeting(a, z) && b.knowsGreeting(z, a) {
		return
	}
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		e.SeenDays, e.SeenLast = maps.Clone(e.SeenDays), maps.Clone(e.SeenLast) // Kept together (regulars.go).
		if e.SeenDays == nil {
			e.SeenDays = map[string]int{}
		}
		if e.SeenLast == nil {
			e.SeenLast = map[string]int64{}
		}
		e.SeenDays[pair[1]] = max(e.SeenDays[pair[1]], regularAfterMax)
		e.SeenLast[pair[1]] = max(e.SeenLast[pair[1]], max(townDay(b.now)-1, 1))
		b.Entities[pair[0]] = e
	}
}

// unmeet makes two people strangers: neither knew the other before the
// town began, and neither has feelings for the other yet.
func (b *Town) unmeet(a, z string) {
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		e.KnownBefore = slices.DeleteFunc(slices.Clone(e.KnownBefore), func(id string) bool { return id == pair[1] })
		if len(e.KnownBefore) == 0 {
			e.KnownBefore = nil
		}
		e.Affection, e.Trust = maps.Clone(e.Affection), maps.Clone(e.Trust)
		delete(e.Affection, pair[1])
		delete(e.Trust, pair[1])
		if len(e.Affection) == 0 {
			e.Affection = nil // None at all is kept as none (affection.go).
		}
		if len(e.Trust) == 0 {
			e.Trust = nil
		}
		e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, pair[1], b.affectionStepOf(pair[0]))
		e.TrustFade = b.renewed(e.TrustFade, e.Trust, pair[1], b.trustStepOf(pair[0]))
		b.Entities[pair[0]] = e
	}
}

// besideSquare is a floor square next to a square, not one of those taken,
// and no doorway: a closed door stops the sound of talk (listen.go).
func (b *Town) besideSquare(at CellPosition, taken []CellPosition) (CellPosition, bool) {
	for _, d := range []Direction{East, West, South, North} {
		next, _ := at.neighbor(d)
		_, door := b.doorAt(next)
		free := b.isFloorCell(next) && !door && b.soundReaches(at, next, 1)
		for _, t := range taken {
			free = free && t != next
		}
		if free {
			return next, true
		}
	}
	return CellPosition{}, false
}

func (b *Town) putForTalk(id string, at CellPosition) {
	e := b.Entities[id]
	e.Placement = Placement{Cell: at}
	b.Entities[id] = e
}

// stageFeelings sets how two people feel about each other, both ways, and
// the first one's mood.
func (b *Town) stageFeelings(a, z string, st TalkStage) {
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		e := b.Entities[pair[0]]
		if st.Liking > 0 {
			e.Affection = maps.Clone(e.Affection)
			e.Affection = setTo(e.Affection, pair[1], st.Liking)
			e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, pair[1], b.affectionStepOf(pair[0])) // Its own while before it fades (fading.go).
		}
		if st.Trust != 0 {
			e.Trust = setTo(maps.Clone(e.Trust), pair[1], st.Trust)
			e.TrustFade = b.renewed(e.TrustFade, e.Trust, pair[1], b.trustStepOf(pair[0]))
		}
		if st.Drawn > 0 {
			e.DrawnTo = setTo(maps.Clone(e.DrawnTo), pair[1], st.Drawn)
		}
		if st.Fancy || st.FancyPlay { // A printout evening needs two who can fancy each other.
			e.Attraction = attractionDrawnTo(b.Entities[pair[1]].Identity)
		}
		if st.Row {
			e.Rows = setDay(e.Rows, pair[1], max(1, townDay(b.now)-1)) // Yesterday, or the first day.
		}
		if pair[0] == a {
			e.Irritated, e.IrritatedFade, e.Embarrassed, e.EmbarrassedFade = 0, 0, 0, 0 // Only the mood the scene sets: no set jaw left from before it.
			e.Mood, e.MoodFade = max(-3, min(3, st.Mood)), 0
			if e.Mood != 0 {
				e.MoodFade = b.moodStepFor(pair[0], e.Mood) // Its own while before it eases (mood.go).
			}
		}
		b.Entities[pair[0]] = e
	}
}

func setTo(m map[string]int, key string, value int) map[string]int {
	if m == nil {
		m = map[string]int{}
	}
	m[key] = value
	return m
}

// stagePast sets up what happened before the scene. What the player saw or
// was told is kept in their notebook at sequences the town has already
// passed, in order after what's there (notebook.go, validateNotebooks).
func (b *Town) stagePast(past []string, with string, last uint64) error {
	player := b.playerID()
	others := b.stageOthers(player, with)
	if len(others) < 3 {
		return errNoPast
	}
	var notes []NotebookEntry
	for _, p := range past {
		switch p {
		case PastFond:
			e := b.Entities[player]
			e.Affection = maps.Clone(e.Affection)
			if e.Affection == nil {
				e.Affection = map[string]int{}
			}
			e.Affection[others[0]] = fondLevel + 1
			e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, others[0], b.affectionStepOf(player))
			b.Entities[player] = e
		case PastWary:
			e := b.Entities[player]
			e.Trust = maps.Clone(e.Trust)
			if e.Trust == nil {
				e.Trust = map[string]int{}
			}
			e.Trust[others[1]] = -3
			e.TrustFade = b.renewed(e.TrustFade, e.Trust, others[1], b.trustStepOf(player))
			b.Entities[player] = e
		case PastComic:
			if last == 0 || b.now <= 30 {
				return errNoPast
			}
			for _, id := range []string{player, with} {
				e := b.Entities[id]
				e.Comic = &ComicMoment{Sequence: last, Tick: b.now - 30, Kind: "spilled", Reaction: "contain"}
				b.Entities[id] = e
			}
		case PastDated:
			for _, pair := range [][2]string{{player, with}, {with, player}} {
				b.changeBond(pair[0], pair[1], func(r *Bond) { // As a casual date out ends (shared_trip.go).
					r.Outings++
					r.Last, r.LastDate = townDay(b.now), townDay(b.now)
				})
			}
		case PastSeen:
			notes = append(notes, NotebookEntry{Subject: others[0], Action: SightExpression, Expression: smiling}, NotebookEntry{Subject: others[2], Action: SightExpression, Expression: smiling}) // Seen smiling: a walk would be an evening sighting to a mystery (clues.go).
		case PastLied:
			notes = append(notes, NotebookEntry{Subject: with, Action: ActionSpeak, Witness: others[1], About: others[2]},
				NotebookEntry{Subject: others[1], Action: ActionSpeak, Denied: true})
		default:
			return fmt.Errorf("no such past for a scene: %q", p)
		}
	}
	if len(notes) == 0 {
		return nil
	}
	mine := slices.Clone(b.Notebooks[player])
	var prev NotebookEntry
	if len(mine) > 0 {
		prev = mine[len(mine)-1]
	}
	if last < prev.SourceSequence+uint64(len(notes)) || b.now < 1 {
		return errNoPast
	}
	tick := max(prev.Tick, 1)
	for i, n := range notes {
		n.SourceSequence = last - uint64(len(notes)-1-i)
		n.Tick = min(max(tick, b.now-int64(len(notes)-i)*20), b.now) // Earlier today, twenty minutes apart.
		tick = n.Tick
		if n.Denied {
			n.Checked = notes[i-1].SourceSequence // What the witness was asked about.
		}
		notes[i] = n
		mine = append(mine, n)
	}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[player] = mine
	return nil
}

// stageAlone puts the player at home, awake, with nobody else on that floor
// and no child near. It is for a printout of a scene by themselves.
func (b *Town) stageAlone() (StagedTalk, error) {
	player := b.playerID()
	h := b.homeOf(player)
	if h == nil {
		return StagedTalk{}, ErrNobodyToStage
	}
	e := b.Entities[player]
	e.Placement, e.Asleep, e.WakeAt = Placement{Cell: h.Entry}, false, 0
	b.Entities[player] = e
	for id, o := range b.Entities {
		if id == player || o.Kind != Actor || o.Dead || o.Gone {
			continue
		}
		onFloor := o.Placement.HolderID == "" && o.Placement.Cell.FloorID == h.FloorID
		childNear := b.isChild(id) && b.withinEarshot(id, h.Entry, childFar)
		if onFloor || childNear {
			o.Placement.Cell.X += 40
			o.Placement.Cell.Y += 40
			o.Asleep = false
			b.Entities[id] = o
		}
	}
	b.comfortable(player)
	return StagedTalk{Where: PlaceHome}, nil
}

// stageOthers are townsfolk awake in town who are neither the player's family
// nor the one the scene is with, in the town's order.
func (b *Town) stageOthers(player, with string) []string {
	var out []string
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id == player || id == with || !b.isTownsfolk(id) || !e.aware() || e.Dead || e.Gone || e.Name == "" ||
			e.Partner == player || b.Entities[player].Partner == id || b.isFamily(player, id) || b.related(player, id) {
			continue
		}
		out = append(out, id)
	}
	return out
}

// stageKind is the kind of place, with the town's own workplace named for
// what it is: in a town whose gathering place is its pub, that's a pub.
func (b *Town) stageKind(at CellPosition) string {
	kind := b.placeKind(at)
	if at.FloorID == b.InteriorID && (kind == PlaceInside || kind == "workplace") {
		return b.workplaceKind()
	}
	return kind
}
