// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// A part of the day spent on one thing (docs/plans/town-clock.md, "Getting
// through a day"; the owner, 28 December 2026: a day mustn't take hundreds of
// commands). The player picks what the time is for, and NextInBlock names the
// next ordinary command it takes, one after another. Nothing here does anything
// itself: whatever it names is checked and played out as if they had typed it.
// It never names anything that costs money.
const (
	BlockWork     = "work"
	BlockBuilding = "building"
	BlockFriends  = "friends"
	BlockHobby    = "hobby"
	BlockRest     = "rest"
	BlockSleep    = "sleep"

	ActionGoSpot ActionKind = "go_spot" // To one's own plot, or where one's work is done.
	spotPlot                = "plot"
	spotPost                = "post"
	spotLarder              = "larder"

	noonMinute    = 12 * 60
	eveningMinute = 17 * 60
	latestBlock   = 23*60 + 45 // An evening's end, for whoever goes to bed after midnight.
)

var (
	blockLinger  = seededNumber{"block linger", 10, 25}  // Minutes spent somewhere before looking round again.
	blockStretch = seededNumber{"block stretch", 45, 90} // Minutes of a day off before something else takes their fancy.
)

var dayBlockIDs = []string{"block-hungry", "block-no-work", "block-work-done", "block-no-plot", "block-nobody", "block-no-friends", "block-hobby-none", "spot-plot", "spot-plot-there", "spot-post", "spot-post-there", "spot-larder", "fail-spot-larder", "fail-spot-plot", "fail-spot-post", "fail-spot-there"}

// BlockStep is what comes next. Over ends the block, Asks hands the day back in
// the middle of it, and With is somebody to talk to.
type BlockStep struct {
	Action     ActionKind
	Args       ActionArgs
	Say, With  string
	Over, Asks bool
}

// BlockSoFar is what a block has to remember between commands.
type BlockSoFar struct {
	GameBlock int
	Effort    ShiftEffort
	Until     int64           // When this part of the day ends.
	Failed    map[string]bool // Commands refused, which it doesn't try again.
	Hungry    bool            // They've been told there's nothing to eat.
	Hurt      int
}

// Key names a step, for Failed.
func (s BlockStep) Key() string { return string(s.Action) + "/" + s.Args.Target + "/" + s.Args.Body }

// PartEnds is when each part of the day still to come ends, this one first.
func (b Town) PartEnds(scene Scene) (out []int64) {
	b.now = scene.tick
	id, day := scene.ObserverID, b.eveningOf(scene.tick)
	if b.ClockMinute(b.now) >= dayStartMinute {
		day = townDay(b.now)
	}
	bed := min(b.bedTick(id, day), tickAt(day, latestBlock))
	for _, end := range []int64{tickAt(day, noonMinute), tickAt(day, eveningMinute), bed} {
		if end > b.now {
			out = append(out, end)
		}
	}
	return out
}

// DayBlocks are the things this person could spend some of today on.
func (b Town) DayBlocks(scene Scene) (out []string) {
	b.now = scene.tick
	id := scene.ObserverID
	if _, end, ok := b.blockShift(id); ok && b.ClockMinute(b.now) < end {
		out = append(out, BlockWork)
	}
	if x := b.buildOf(id); b.builds() && x != nil && x.Given > 0 && !x.finished() {
		out = append(out, BlockBuilding)
	}
	if len(b.blockFriends(id)) > 0 {
		out = append(out, BlockFriends)
	}
	if len(b.Entities[id].Hobbies) > 0 {
		out = append(out, BlockHobby)
	}
	return append(out, BlockRest, BlockSleep)
}

// blockShift is today's hours, if they're due at work.
func (b *Town) blockShift(id string) (start, end int64, ok bool) {
	_, _, start, end, ok = b.workShiftOf(id)
	if !ok && b.PlayerJob != "" && id == b.playerID() {
		start, end, ok = openingMinute, closingMinute, true
	}
	return start, end, ok && !b.offWork(id, townDay(b.now))
}

// blockFriends is who they'd go looking for, the closest first: only people
// they haven't had a word with today.
func (b *Town) blockFriends(id string) (out []string) {
	e := b.Entities[id]
	return slices.DeleteFunc(b.blockKnown(id), func(who string) bool {
		last := e.Bonds[who].LastTalk
		return last > 0 && townDay(last) == townDay(b.now)
	})
}

func (b *Town) blockKnown(id string) (out []string) {
	e := b.Entities[id]
	for _, who := range b.sortedActors() {
		w := e.Bonds[who]
		if who == id || b.Entities[who].Dead || w.Estranged {
			continue
		}
		if b.friendship(id, who) > notFriends || b.isFamily(id, who) || w.Rank > 0 || b.likes(id, who) {
			out = append(out, who)
		}
	}
	slices.SortStableFunc(out, func(x, y string) int { return b.friendship(id, y) - b.friendship(id, x) })
	return out
}

// NextInBlock is the next command a part of the day takes.
func (b Town) NextInBlock(scene Scene, block string, so BlockSoFar) BlockStep {
	id := scene.ObserverID
	b.now = scene.tick + 1 // When it would be acted on (actions.go).
	e := b.Entities[id]
	over := BlockStep{Over: true}
	if e.Dead || e.down() || e.Hurt > so.Hurt || e.HeldUntil > b.now {
		return BlockStep{Asks: true}
	}
	if b.now >= so.Until && block != BlockWork && block != BlockSleep {
		return over
	}
	can := func(action ActionKind, args ActionArgs) (BlockStep, bool) {
		s := BlockStep{Action: action, Args: args}
		if so.Failed[s.Key()] {
			return s, false
		}
		_, failure := b.planSpatial(scene.Observation, Proposal{Action: action, Args: args})
		return s, failure == nil
	}
	if block == BlockWork {
		// The last task ends a minute before payroll. Run that minute too.
		if _, end, ok := b.blockShift(id); ok && b.ClockMinute(b.now) >= end {
			if b.ClockMinute(b.now) == end {
				return BlockStep{Action: ActionWait}
			}
			return BlockStep{Over: true, Say: b.phrase("block-work-done", "That's work over for the day.")}
		}
	}
	if s, ok := b.blockNeed(id, e, block, so, can); ok {
		return s
	}
	switch block {
	case BlockWork:
		return b.blockWork(id, e, so, can)
	case BlockBuilding:
		return b.blockBuilding(id, e, can)
	case BlockFriends:
		return b.blockFriend(id, e, scene, so, can)
	case BlockHobby:
		for _, h := range e.Hobbies {
			if s, ok := can(hobbyAction(h.Kind), ActionArgs{}); ok {
				return s
			}
		}
		if s, ok := can(ActionGoHome, ActionArgs{}); ok {
			return s
		}
		over.Say = b.phrase("block-hobby-none", "There's no more you can do at it for now.")
		return over
	case BlockSleep:
		if b.now < so.Until && !b.exhausted(e) {
			break // The day was over sooner than planned: a quiet time at home first.
		}
		if s, ok := can(ActionGoHome, ActionArgs{}); ok {
			return s
		}
		s, _ := can(ActionSleep, ActionArgs{})
		return s
	}
	if day := townDay(b.now); e.BathedDay < day && b.atOwnHome(id) != nil && b.batheTime(id, e, day, b.ClockMinute(b.now), b.now) {
		if s, ok := can(ActionBathe, ActionArgs{}); ok {
			return s
		}
	}
	if block == BlockRest {
		if s, ok := b.blockLeisure(id, e, can); ok {
			return s
		}
	}
	for _, action := range []ActionKind{ActionGoHome, ActionStudy} {
		if s, ok := can(action, ActionArgs{}); ok {
			return s
		}
	}
	return b.blockWait(so.Until)
}

// blockLeisure is time off that isn't a book at home: a hobby, or a while at the
// place they like best. Which it is comes from the seed, their day and how far
// through it they are, so a day off changes as it goes and no two are alike.
// When it's a book's turn, or nothing else can be done, it leaves it to that.
func (b *Town) blockLeisure(id string, e SpatialEntity, can blockCan) (BlockStep, bool) {
	stretch := int64(b.numberOf(id, blockStretch))
	turn := b.now / stretch
	switch seededSample(b.Seed, "block/leisure/"+id, uint64(turn)) % 3 {
	case 0:
		for _, h := range e.Hobbies {
			if s, ok := can(hobbyAction(h.Kind), ActionArgs{}); ok {
				return s, true
			}
		}
	case 1:
		left := (turn+1)*stretch - b.now
		bz := b.businessOn(b.favouritePlace(id))
		if bz == nil || !b.openAt(bz, b.now+left) {
			break
		}
		if e.Placement.Cell.FloorID == bz.FloorID {
			return b.blockWait(b.now + min(left, int64(b.number(blockLinger)))), true
		}
		return can(ActionGoInto, ActionArgs{Target: bz.FloorID})
	}
	return BlockStep{}, false
}

type blockCan func(ActionKind, ActionArgs) (BlockStep, bool)

// blockNeed sees to them first: food they have, the toilet, a sit down.
func (b *Town) blockNeed(id string, e SpatialEntity, block string, so BlockSoFar, can blockCan) (BlockStep, bool) {
	switch b.breakNeed(id, e, b.now, ActionWork, true) {
	case ActionToilet:
		return can(ActionToilet, ActionArgs{})
	case ActionRest:
		if e.Fatigue >= fatigueLimit { // Somebody short of sleep needs their bed, not a chair.
			return can(ActionRest, ActionArgs{})
		}
	case ActionEat:
		home := b.homeAt(e.Placement.Cell)
		for _, item := range b.sortedNear(id, home != nil && home == b.homeOf(id)) {
			if s, ok := can(ActionEat, ActionArgs{Target: item}); ok {
				return s, true
			}
		}
		if s, ok := b.blockLarder(id, e, block, can); ok {
			return s, true
		}
		if e.Hungry && !so.Hungry {
			return BlockStep{Asks: true, Say: b.phrase("block-hungry", "You're hungry, and you've nothing with you to eat.")}, true
		}
	}
	return BlockStep{}, false
}

// blockLarder is the way to a meal from their own cupboard: home for it when
// they're hungry, unless they're at work, and then over to it.
func (b *Town) blockLarder(id string, e SpatialEntity, block string, can blockCan) (BlockStep, bool) {
	larder, food := b.ownLarder(id)
	if food == "" {
		return BlockStep{}, false
	}
	if b.homeAt(e.Placement.Cell) != b.homeOf(id) {
		if !e.Hungry || block == BlockWork {
			return BlockStep{}, false
		}
		return can(ActionGoHome, ActionArgs{})
	}
	for _, s := range []BlockStep{{Action: ActionGoSpot, Args: ActionArgs{Body: spotLarder}}, {Action: ActionOpen, Args: ActionArgs{Target: larder}}, {Action: ActionEat, Args: ActionArgs{Target: food}}} {
		if s, ok := can(s.Action, s.Args); ok {
			return s, true
		}
	}
	return BlockStep{}, false
}

// ownLarder is the cupboard where they keep food at home, and something in it.
func (b *Town) ownLarder(id string) (larder, food string) {
	home := b.homeOf(id)
	if home == nil {
		return "", ""
	}
	if larder = b.larderOn(home.FloorID); larder == "" {
		return "", ""
	}
	for item, x := range b.Entities {
		if x.Placement.HolderID == larder && x.Food && !x.Gone && (food == "" || item < food) {
			food = item
		}
	}
	return larder, food
}

// sortedNear is what's in their hands, and at home what's in reach too.
func (b *Town) sortedNear(id string, home bool) []string {
	out := b.sortedHeld(id)
	if !home {
		return out
	}
	at := b.Entities[id].Placement.Cell
	n := len(out)
	for item, x := range b.Entities {
		if where, err := b.PositionOf(item); x.Kind == Item && !x.Gone && x.Placement.HolderID != id && err == nil && inReach(at, where) {
			out = append(out, item)
		}
	}
	slices.Sort(out[n:])
	return out
}

func (b *Town) blockWork(id string, e SpatialEntity, so BlockSoFar, can blockCan) BlockStep {
	start, end, ok := b.blockShift(id)
	minute := b.ClockMinute(b.now)
	switch {
	case !ok:
		return BlockStep{Over: true, Say: b.phrase("block-no-work", "You aren't due at work today.")}
	case minute >= end:
		return BlockStep{Over: true, Say: b.phrase("block-work-done", "That's work over for the day.")}
	}
	floor, door, _, _, found := b.workShiftOf(id)
	if !found {
		floor, door = b.InteriorID, b.workplaceDoorstep()
	}
	if e.Placement.Cell.FloorID != floor || floor == b.InteriorID && !b.inPlace(e.Placement.Cell, floor) {
		if leave := b.leaveForShift(e.Placement.Cell, door, start); minute < leave {
			return b.blockWait(b.now + leave - minute)
		}
		if s, ok := can(ActionGoInto, ActionArgs{Target: b.worldPrefix() + "work"}); ok {
			return s
		}
		return BlockStep{Asks: true}
	}
	if minute < start {
		return b.blockWait(b.now + start - minute)
	}
	mode := "auto"
	for _, part := range b.shiftPartsFor(id, start, end) {
		if minute >= part.End {
			continue
		}
		if part.Number == 0 {
			if e.Attendance.MealDay != townDay(b.now) {
				if food := b.carriedFood(id); food != "" {
					if s, ok := can(ActionEat, ActionArgs{Target: food}); ok {
						return s
					}
				}
			}
			return b.blockWait(b.now + part.End - minute)
		}
		// At the door there may already be a task in reach. A planned
		// shift starts at the worker's own station, including after lunch.
		if there, _, _, failure := b.spotOf(id, spotPost); failure == nil && !there(e.Placement.Cell) {
			if s, ok := can(ActionGoSpot, ActionArgs{Body: spotPost}); ok {
				return s
			}
			return BlockStep{Asks: true}
		}
		if part.Number == so.GameBlock && !e.Attendance.playedToday(b.now) && e.Choice.Game == nil {
			if s, ok := can(ActionWork, ActionArgs{Stream: "game"}); ok {
				return s
			}
		}
		effort := so.Effort
		if effort[part.Number-1] == "" {
			effort[part.Number-1] = b.blockPace(id, part.Number)
		}
		mode = effort.mode(part.Number)
		break
	}
	if s, ok := can(ActionWork, ActionArgs{Stream: mode, Until: "shift"}); ok {
		return s
	}
	if s, ok := can(ActionGoSpot, ActionArgs{Body: spotPost}); ok {
		return s
	}
	// A missing station must not turn a whole shift into an unpaid wait.
	return BlockStep{Asks: true}
}

func (b *Town) blockBuilding(id string, e SpatialEntity, can blockCan) BlockStep {
	x := b.siteAt(id)
	if x == nil {
		if s, ok := can(ActionGoSpot, ActionArgs{Body: spotPlot}); ok {
			return s
		}
		return BlockStep{Over: true, Say: b.phrase("block-no-plot", "You've no house to be getting on with.")}
	}
	if more, said := b.buildsOn(id, e.Hurt); !more && !(e.BusyWith == ActionBuild && e.BusyUntil > b.now) {
		return BlockStep{Over: true, Say: said}
	}
	what, _ := b.allDayGo(id, x)
	s, ok := can(ActionBuild, ActionArgs{Body: what})
	s.Over = !ok
	return s
}

func (b *Town) blockFriend(id string, e SpatialEntity, scene Scene, so BlockSoFar, can blockCan) BlockStep {
	who := b.blockFriends(id)
	if len(who) == 0 {
		if len(b.blockKnown(id)) == 0 {
			return BlockStep{Over: true, Say: b.phrase("block-no-friends", "There's nobody here you'd go looking for yet.")}
		}
		return BlockStep{Over: true, Say: b.phrase("block-nobody", "You've had a word with everybody you'd go looking for today.")}
	}
	at := e.Placement.Cell
	for _, w := range who {
		if !scene.hasTarget(w) || !b.Entities[w].aware() {
			continue
		}
		if there, err := b.PositionOf(w); err == nil && inReach(at, there) {
			if !so.Failed["with/"+w] {
				return BlockStep{Asks: true, With: w}
			}
			continue
		}
		if s, ok := can(ActionApproach, ActionArgs{Target: w}); ok {
			return s
		}
	}
	places := []string{}
	for _, w := range who { // Where they last saw them, then somewhere they like themselves.
		if n, ok := b.lastSeen(id, w); ok && !slices.Contains(places, n.Place) {
			places = append(places, n.Place)
		}
	}
	for _, p := range append(places, b.favouritePlace(id)) {
		if bz := b.businessOn(p); bz == nil || !b.openAt(bz, b.now) {
			continue
		}
		if at.FloorID == p {
			break // Here already: stay a while.
		}
		if s, ok := can(ActionGoInto, ActionArgs{Target: p}); ok {
			return s
		}
	}
	return b.blockWait(min(so.Until, b.now+int64(b.number(blockLinger))))
}

func (b *Town) blockWait(until int64) BlockStep {
	return BlockStep{Action: ActionWait, Args: ActionArgs{Minutes: int(max(1, until-b.now))}}
}

// StopsBlock is whether what just happened is the player's to answer. Trouble,
// duty and a show always are; somebody speaking is if they matter to them.
func (b *Town) StopsBlock(id string, stopped []Interruption) bool {
	return slices.ContainsFunc(stopped, func(i Interruption) bool {
		return i.NeedsReply || i.By != StoppedByPerson || i.Who == "" || b.knowsGreeting(id, i.Who) || b.likes(id, i.Who)
	})
}

// planSpot is a step to one's own plot, or to where one's work is done.
func (b *Town) planOwnSpot(id string, actor SpatialEntity, which string) (spatialEffect, *actionFailure) {
	there, walking, arriving, failure := b.spotOf(id, which)
	if failure != nil {
		return spatialEffect{}, failure
	}
	at := actor.Placement.Cell
	if there(at) {
		return spatialEffect{}, b.actionFail("already_in_state", "fail-spot-there", "You're there already.")
	}
	if bz := b.businessAt(at); (which == spotPlot || which == "boxing") && (b.atHome(at) || bz != nil && bz.FloorID != b.FloorID) {
		return b.goOut(id, actor) // Out to the street first, then along it.
	}
	if which == "boxing" && b.turfIndoors(b.Ring.Turf) {
		return b.goInto(id, actor, b.Ring.Turf)
	}
	next, dir, ok := b.routeStep(at, there)
	if !ok {
		return spatialEffect{}, b.actionFail("route_blocked", "fail-route-blocked", "You can't see a clear route there.")
	}
	return b.walkTowards(id, actor, next, dir, walking, arriving, there(next))
}

func (b *Town) spotOf(id, which string) (there func(CellPosition) bool, walking, arriving string, failure *actionFailure) {
	if which == "boxing" {
		if !b.ringPublic() {
			return nil, "", "", &actionFailure{"action_unavailable", b.packLine("fail-ring-none", "There are no fights to put your name down for here just now.")}
		}
		return b.onRing, b.packLine("ring-walk", "You head for the fights."), b.packLine("ring-arrive", "You reach the ring."), nil
	}
	if which == spotPlot {
		x := b.buildOf(id)
		if !b.builds() || x == nil || x.Given == 0 {
			return nil, "", "", b.actionUnavailable("fail-spot-plot", "You've no plot of your own.")
		}
		return func(c CellPosition) bool { return b.outdoors(c) && inReach(c, x.Door) },
			b.phrase("spot-plot", "You head for your plot."), b.phrase("spot-plot-there", "You reach your plot."), nil
	}
	at := b.Entities[id].Placement.Cell
	if which == spotLarder {
		larder, _ := b.ownLarder(id)
		if larder == "" || b.homeAt(at) != b.homeOf(id) {
			return nil, "", "", b.actionUnavailable("fail-spot-larder", "Your cupboard's at home.")
		}
		words := b.phrase("spot-larder", "You go to see what there is to eat.")
		return func(c CellPosition) bool { return inReach(c, b.Entities[larder].Placement.Cell) }, words, words, nil
	}
	refused := b.actionUnavailable("fail-spot-post", "There's nowhere here that's yours to work at.")
	floor := b.ownWork(id)
	if floor == "" && b.PlayerJob != "" && id == b.playerID() {
		floor = b.InteriorID
	}
	if floor == "" || at.FloorID != floor {
		return nil, "", "", refused
	}
	walking, arriving = b.phrase("spot-post", "You go over to where you work."), b.phrase("spot-post-there", "You get to your place.")
	if t, ok := b.contractedTask(id); ok {
		spot, found := b.taskSpot(b.businessAt(at), t)
		if !found {
			return nil, "", "", refused
		}
		return func(c CellPosition) bool { return inReach(c, spot) }, walking, arriving, nil
	}
	own, ok := b.workplaceTask(b.ownTask(id))
	if !ok {
		return nil, "", "", refused
	}
	return func(c CellPosition) bool { return b.inPlace(c, floor) && b.equipmentInReach(own.Equipment, c) }, walking, arriving, nil
}

// spotReached ends the walk.
func (b *Town) spotReached(id, which string) bool {
	there, _, _, failure := b.spotOf(id, which)
	return failure != nil || there(b.Entities[id].Placement.Cell)
}

// BlockWords is a block as it's told: “work”, “your house”, “a hobby”.
func BlockWords(block string) string {
	words := map[string]string{BlockBuilding: "your house", BlockHobby: "a hobby"}
	if w := words[block]; w != "" {
		return w
	}
	return block
}

// ParseBlocks reads “work, building and friends”.
func ParseBlocks(typed string) ([]string, error) {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ReplaceAll(typed, " and ", ","), func(r rune) bool { return r == ',' }) {
		w = strings.TrimSpace(w)
		switch w {
		case "":
			continue
		case "build", "house", "my house", "the house":
			w = BlockBuilding
		case "friend", "people", "see friends":
			w = BlockFriends
		case "a hobby", "hobbies", "my hobby":
			w = BlockHobby
		case "job", "my job", "my shift":
			w = BlockWork
		case "home", "relax":
			w = BlockRest
		case "bed":
			w = BlockSleep
		}
		if !slices.Contains([]string{BlockWork, BlockBuilding, BlockFriends, BlockHobby, BlockRest, BlockSleep}, w) {
			return nil, fmt.Errorf("“%s” isn't something to plan. Choose from work, building, friends, hobby, rest and sleep", w)
		}
		out = append(out, w)
	}
	return out, nil
}
