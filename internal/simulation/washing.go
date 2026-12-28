// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Washing and mirrors (docs/plans/body-needs.md; the owner, 20 December
// 2026). There's a washstand with a mirror over it wherever there's a toilet,
// and something to bathe in at home.
//   - Hands want washing after the toilet and after messy work, and people
//     wash up before they eat. It takes a minute.
//   - A bath or a shower takes a while, at home, and lifts whoever has one a
//     little, once a day.
//   - The mirror shows someone how they look and how they seem. What they feel
//     about it, at most once a day, is by their nature and how they are.
//
// Townsfolk do all of it by the same rules, each by their own nature. Going
// without never costs anyone anything, and nobody remarks on it.
const (
	ActionWash   ActionKind = "wash"   // Washes their hands.
	ActionBathe  ActionKind = "bathe"  // A bath or a shower, whichever the home has.
	ActionMirror ActionKind = "mirror" // Looks in the mirror. Body "tidy" tidies their hair at it.
)

var (
	batheTakes  = seededNumber{"bathe takes", 9, 20}        // Minutes.
	handsStay   = seededNumber{"hands stay clean", 30, 60}  // Minutes a wash does for before a meal.
	batheEither = seededNumber{"bathe after waking", 5, 40} // Minutes after waking that morning people bathe.
)

// messyKinds are the trades that leave hands in need of a wash.
var messyKinds = []string{"butcher", "fishmonger", "florist", "cobbler", "smithy", "pottery"}

var washingPhraseIDs = []string{"washstand-name", "washstand-detail", "bath-word", "wash-walk", "wash-done", "wash-offer", "bathe-begin", "bathe-finish",
	"mirror-look", "mirror-weary", "mirror-low", "mirror-bright", "mirror-grubby", "mirror-plain", "mirror-like", "mirror-dislike", "mirror-tidy",
	"long-keep-bathing", "long-stop-bathing", "fail-wash-none", "fail-bathe-home", "fail-bathe-taken", "fail-wash-args"}

func washstandID(floor string) string { return floor + "/washstand" }

func (e SpatialEntity) handsWantWashing() bool { return e.HandsDirty > e.HandsWashed }

// dirtyHands marks hands that messy work has been through.
func (b *Town) dirtyHands(e *SpatialEntity) {
	at, kind := e.Placement.Cell, ""
	if bz := b.businessAt(at); bz != nil {
		kind = bz.Kind
	} else if b.atWork(at) {
		kind = b.workplaceKind()
	}
	if slices.Contains(messyKinds, kind) {
		e.HandsDirty = b.now + 1
		b.soiled(e, soiledByWork, soilOfWork) // laundry.go
	}
}

// washstandFor is the washstand this person can use where they are.
func (b *Town) washstandFor(id string) (CellPosition, bool) {
	at := b.Entities[id].Placement.Cell
	floor := at.FloorID
	if h := b.homeAt(at); h != nil {
		floor = h.FloorID
	} else if bz := b.businessAt(at); bz != nil {
		floor = bz.FloorID
	} else if c, ok := b.Entities[b.conveniencesID()]; ok && inReach(at, c.Placement.Cell) {
		return c.Placement.Cell, true
	}
	stand, ok := b.Entities[washstandID(floor)]
	return stand.Placement.Cell, ok && b.Entities[id].HeldUntil == 0 && (b.toiletHere(id) || b.homeLacks(b.atOwnHome(id), fitDrain))
}

// bathWord is what this home has to bathe in: a tin bath, a shower.
func (b *Town) bathWord(h *Home) string {
	return b.lineAt("bath-word", "bath", nil, wordMoment{stable: true, key: h.FloorID})
}

func (b *Town) atOwnHome(id string) *Home {
	if h := b.homeAt(b.Entities[id].Placement.Cell); h != nil && h == b.homeOf(id) {
		return h
	}
	return nil
}

func (b *Town) bathTaken(id string) bool {
	e := b.Entities[id]
	h := b.homeAt(e.Placement.Cell)
	for other, o := range b.Entities {
		if other != id && o.Kind == Actor && (o.BusyWith == ActionBathe && o.BusyUntil >= b.now || o.Pause.For == ActionBathe && o.away(b.now)) && b.homeAt(o.Placement.Cell) == h {
			return true
		}
	}
	return false
}

// planWash plans washing hands, bathing and looking in the mirror: a walk
// over to it first, then the thing itself.
func (b *Town) planWash(id string, actor SpatialEntity, action ActionKind, tidy bool) (spatialEffect, *actionFailure) {
	var home *Home
	if action == ActionBathe {
		if home = b.atOwnHome(id); home == nil {
			return spatialEffect{}, b.actionFail("target_unavailable", "fail-bathe-home", "You can only do that at home.")
		}
	}
	stand, ok := b.washstandFor(id)
	if !ok && b.homeLacks(b.homeAt(actor.Placement.Cell), fitWater) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-wash-dry", "There's no water laid on here yet.")
	}
	if !ok {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-wash-none", "There's nowhere for you to wash here. There's a washstand at home, at work, and wherever you can sit down to eat or drink.")
	}
	if home != nil && b.bathTaken(id) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-bathe-taken", "Someone's in there. You'll have to wait.")
	}
	if next, dir, ok := b.washStep(actor.Placement.Cell, stand); ok {
		actor.Seated = false
		walk := b.phrase("wash-walk", "You go over to the washstand.")
		return b.walkTowards(id, actor, next, dir, walk, walk, false)
	}
	done := spatialEffect{entityID: id}
	switch action {
	case ActionWash:
		washHands(&actor, b.now)
		done.kind, done.message = "hands_washed", b.phrase("wash-done", "You wash your hands.")
	case ActionBathe:
		actor.Seated, actor.HiddenBehind = false, ""
		done.kind = "bath_begun"
		done.message = b.fillPhrase("bathe-begin", "You get into the {bath}.", map[string]string{"bath": b.bathWord(home)})
	case ActionMirror:
		done.kind, done.message = "mirror_looked_in", b.mirrorWords(id, &actor, tidy)
	}
	done.entity = actor
	return done, nil
}

func (b *Town) washStep(at, stand CellPosition) (CellPosition, Direction, bool) {
	if inReach(at, stand) {
		return CellPosition{}, "", false
	}
	return b.routeStep(at, func(c CellPosition) bool { return inReach(c, stand) })
}

func washHands(e *SpatialEntity, tick int64) { e.HandsWashed = tick + 1 }

// bathed is the end of a bath: clean, and once a day a little brighter for it,
// for anyone who wasn't already. It cheers people up, and never piles up.
func (b *Town) bathed(id string, e *SpatialEntity, tick int64) {
	washHands(e, tick)
	if day := townDay(tick); e.BathedDay < day {
		e.BathedDay = day
		if e.Mood <= 0 {
			b.gladden(id, e)
		}
	}
}

// sawSelf is what someone makes of themselves in the mirror, once a day: 1
// pleased, -1 not, or 0. It's a check by how they are and how easily they
// fret. Tidying helps. Nobody who tidies, or who
// was pleased already, goes away feeling worse.
func (b *Town) sawSelf(id string, e *SpatialEntity, tick int64, tidy bool) int {
	day := townDay(tick)
	if e.MirrorDay >= day {
		return 0
	}
	e.MirrorDay = day
	check := 1 + int(seededSample(b.Seed, "mirror/"+id, uint64(day))%20) + 2*b.moodShift(*e) + traitMiddle - e.Nerves
	if tidy {
		check += 4
	}
	switch {
	case check >= 15:
		if e.Mood <= 0 {
			b.gladden(id, e) // As with a bath.
		}
		return 1
	case check <= 3 && !tidy && e.Pleased == 0 && !b.feelsGood(*e):
		b.embarrass(e, id, 1)
		return -1
	}
	return 0
}

// mirrorWords is what the player sees of themselves: their own look, and how
// they seem today. Their hidden numbers stay hidden: the keepsake tells those.
func (b *Town) mirrorWords(id string, e *SpatialEntity, tidy bool) string {
	say := func(key, fallback string) string {
		return b.lineAt("mirror-"+key, fallback, nil, wordMoment{person: id, key: id, tick: b.now})
	}
	var lines []string
	if tidy {
		lines = append(lines, say("tidy", "You tidy your hair at the mirror."))
	} else {
		lines = append(lines, b.fillPhrase("mirror-look", "You look in the mirror. {look}", map[string]string{"look": b.mirrorLook(id)}))
	}
	switch {
	case e.HandsDirty > e.HandsWashed && e.HandsDirty != e.ToiletWent:
		lines = append(lines, say("grubby", "There's a smudge from work on your cheek."))
	case b.exhausted(*e) || b.groggy(*e) || b.wornOut(*e) || e.Fatigue >= fatigueLimit:
		lines = append(lines, say("weary", "You look tired round the eyes."))
	case b.feelsLow(*e) || e.Embarrassed > 0 || e.Irritated > 0:
		lines = append(lines, say("low", "You've looked happier."))
	case b.feelsGood(*e) || e.Pleased > 0:
		lines = append(lines, say("bright", "You look well."))
	default:
		lines = append(lines, say("plain", "You look much as you did yesterday."))
	}
	switch b.sawSelf(id, e, b.now, tidy) {
	case 1:
		lines = append(lines, say("like", "You're rather pleased with what you see."))
	case -1:
		lines = append(lines, say("dislike", "You look away first."))
	}
	return strings.Join(lines, " ")
}

// mirrorLook is one part of how someone looks, picked by the moment, not the
// whole of it (owner, 22 December 2026): a glance catches the hair one day,
// the eyes another.
func (b *Town) mirrorLook(id string) string {
	looks := b.looks(id)
	if len(looks) == 0 {
		return ""
	}
	return looks[seededSample(b.Seed, "mirror/look/"+id, uint64(b.now))%uint64(len(looks))]
}

// carriesMirror is whether someone has a mirror of their own, such as the
// keepsake (quests.go): then that's the one they mean.
func (b *Town) carriesMirror(id string) bool {
	for _, e := range b.Entities {
		if e.Placement.HolderID == id && strings.Contains(e.Name, "mirror") {
			return true
		}
	}
	return false
}

// washOffer reminds someone sitting down with food to hand that there's
// somewhere to wash first. It never insists.
func (b *Town) washOffer(id string, e SpatialEntity) string {
	if b.washedLately(id, e, b.now) {
		return ""
	}
	if _, ok := b.washstandFor(id); !ok {
		return ""
	}
	for _, f := range b.Entities {
		if f.Food && !f.Gone && f.Placement.HolderID == id {
			return "\n" + b.phrase("wash-offer", "You could wash your hands before you eat.")
		}
	}
	return ""
}

func (b *Town) washedLately(id string, e SpatialEntity, tick int64) bool {
	return !e.handsWantWashing() && e.HandsWashed > 0 && tick < e.HandsWashed+b.minutesOf(id, handsStay)
}

// WashingNow is what this person knows of washing where they are: the name of
// the washstand, what there is to bathe in if they're at home, and whether
// their hands want it.
func (b *Town) WashingNow(scene Scene) (stand, bath string, hands bool) {
	at := *b
	at.now = scene.tick
	id := scene.ObserverID
	if cell, ok := at.washstandFor(id); ok {
		stand = "washstand"
		if e, ok := at.Entities[washstandID(cell.FloorID)]; ok {
			stand = e.Name
		}
	}
	if h := at.atOwnHome(id); h != nil && stand != "" {
		bath = at.bathWord(h)
	}
	return stand, bath, at.Entities[id].handsWantWashing()
}

// mindsWashing is whether someone thinks of washing this time: a check by how
// careful they are, easier for a child with a parent there to send them.
func (b *Town) mindsWashing(id, what string, key int64) bool {
	e := b.Entities[id]
	check := 1 + int(seededSample(b.Seed, "washing/"+what+"/"+id, uint64(key))%20) + e.Careful
	if slices.ContainsFunc(e.Parents, func(p string) bool {
		o := b.Entities[p]
		return o.aware() && o.Placement.Cell.FloorID == e.Placement.Cell.FloorID
	}) {
		check += traitMiddle
	}
	return check >= 12
}

// wantsWash is what, if anything, this townsperson would go and wash for now.
// It's asked of everyone every minute, so what's quick to answer comes first.
func (b *Town) wantsWash(id string, e SpatialEntity, tick int64) ActionKind {
	free := func() bool { _, _, _, on := b.shiftHere(id, tick); return !on }
	if e.handsWantWashing() && tick < e.HandsDirty+b.minutesOf(id, handsStay) && b.mindsWashing(id, "hands", e.HandsDirty) && free() {
		return ActionWash
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	if meal := b.mealSoon(id, e, day, minute, tick); meal > 0 && !b.washedLately(id, e, tick) && b.mindsWashing(id, "meal", meal) {
		if home := b.atOwnHome(id); home != nil && b.larderOn(home.FloorID) != "" && free() {
			return ActionWash
		}
	}
	if e.BathedDay < day && b.batheTime(id, e, day, minute, tick) && b.mindsWashing(id, "bath", day) && b.atOwnHome(id) != nil && free() && !b.bathTaken(id) {
		return ActionBathe
	}
	return ""
}

// mealSoon is the meal someone at home is about to sit down to, as a number
// of its own, or 0.
func (b *Town) mealSoon(id string, e SpatialEntity, day, minute, tick int64) int64 {
	if minute < breakfastLatest {
		if b.ateToday(e, tick) || b.skipsBreakfast(id) {
			return 0
		}
		if at := b.breakfastMinute(id, day); minute >= at-10 && minute < at+10 {
			return 2 * day
		}
		return 0
	}
	if e.AteBy > e.WokeAt {
		return 0
	}
	if at := b.supperMinute(id, day); minute >= at-10 && minute < at+30 {
		return 2*day + 1
	}
	return 0
}

// batheTime is whether this is when someone has their bath: in the morning
// once they're up, if that won't make them late, or in the evening.
func (b *Town) batheTime(id string, e SpatialEntity, day, minute, tick int64) bool {
	if seededSample(b.Seed, "bathes/"+id, 0)%2 == 0 {
		since := tick - e.WokeAt
		return minute < 12*60 && since < 90 && since >= b.minutesOf(id, batheEither) && !b.lateForWork(id, tick+40)
	}
	if minute < 19*60 || minute >= 21*60+30 {
		return false
	}
	from := 19*60 + int64(seededSample(b.Seed, "bathes/evening/"+id, uint64(day))%90)
	return minute >= from && minute < from+60
}

// washRounds has townsfolk wash as their day allows: a step a minute over to
// it, as the player walks, and then the minutes it takes.
func (b *Town) washRounds(tick int64) {
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id == b.playerID() || !e.aware() || e.HeldUntil > 0 || e.HiddenBehind != "" || e.WalkWith != nil || b.gameOf(id) != "" || e.BusyWith != "" && e.BusyUntil >= tick {
			continue
		}
		want := ActionKind("")
		switch {
		case !e.away(tick):
			want = b.wantsWash(id, e, tick)
		case e.Pause.For == ActionWash && e.Pause.Until == tick+1 || e.Pause.For == ActionBathe && e.BathedDay < townDay(tick) && e.Pause.Until == tick+1:
			want = e.Pause.For // On the way over already.
		}
		if want == "" {
			continue
		}
		stand, ok := b.washstandFor(id)
		if !ok {
			continue
		}
		if next, _, ok := b.washStep(e.Placement.Cell, stand); ok {
			e.Placement.Cell, e.Seated = next, false
			e.Pause.Until, e.Pause.For = tick+2, want
			b.Entities[id] = e
			continue
		}
		e.Seated = false
		e.Pause.Until, e.Pause.For = tick+b.breakLength(id, want), want
		if want == ActionBathe {
			b.bathed(id, &e, tick)
		} else {
			washHands(&e, tick)
		}
		if look := 1 + int(seededSample(b.Seed, "mirror/looks/"+id, uint64(townDay(tick)))%20) + max(e.Outgoing, e.Nerves); look >= 14 {
			b.sawSelf(id, &e, tick, e.Careful > traitMiddle) // It's over the washstand. Some hardly ever look.
		}
		b.Entities[id] = e
	}
}

// validWashing checks the marks: people only, and never before the start.
func (b *Town) validWashing(id string, e SpatialEntity) error {
	if e.HandsDirty == 0 && e.HandsWashed == 0 && e.BathedDay == 0 && e.MirrorDay == 0 {
		return nil
	}
	if e.Kind != Actor || e.HandsDirty < 0 || e.HandsWashed < 0 || e.BathedDay < 0 || e.MirrorDay < 0 {
		return fmt.Errorf("invalid washing marks for %q", id)
	}
	return nil
}
