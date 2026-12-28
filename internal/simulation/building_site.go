// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Putting a house up by hand: the building pack's third part
// (docs/plans/mods.md, "A building and construction pack"; the owner, 24 and 27
// December 2026). Whoever the council gave a plot works on it a course at a
// time: the ground, the walls, the roof, then the door and windows. Each go
// uses one load of materials and takes about an hour, with a choice on the way,
// and is settled by a check.
//
//   - A poor go still gets done, with a flaw left in it that shows later.
//   - A bad one undoes itself: the load's lost, and off easy, so is a bit of skin.
//   - Rain, wind, snow and frost make it harder, and there's no working in the dark.
//   - Loads come from the council each morning, unless the builder's yard or the
//     goods yard went without. What anybody's gathered or made can go in too.
const (
	ActionBuild ActionKind = "build"

	siteWorked = "site_worked"
	siteAsked  = "site_asked"
	siteFed    = "site_fed" // Lunch handed round on a building day (building_day.go).

	siteAuto = "auto" // Left to the character: no choice.

	houseGoes   = 16 // Goes for one room (the owner, 27 December 2026),
	roomGoes    = 4  // for each more,
	porchGoes   = 2  // and for a porch.
	buildAt     = 10 // To beat, for a course with nothing wrong with it.
	buildBadAt  = 2  // To beat, on the same work, for it to stay up at all.
	weatherSlip = 2  // What bad weather takes off.
	siteToolFor = 3  // What the right tool adds.
	siteLoads   = 2  // Loads the council sends of a morning.
	mostLoads   = 6  // As many as a plot has room for.
	siteOpens   = 6  // The hours there's light to build by.
	siteCloses  = 21
)

var buildTakes = seededNumber{"a go at building takes", 50, 70}

func init() {
	longActionMinutes[ActionBuild], longActionVerb[ActionBuild] = int64(buildTakes.most), "building"
}

// siteStuff is what can go into a house: gathered, or a trade's material.
var siteStuff = []string{"log", "length of timber", "block of stone", "bucket of clay", "sheet of glass", "iron bar", "bag of nails", "bucket of sand"}

// siteTools is what helps with each craft, by its last word.
var siteTools = map[string][]string{
	"mason":     {"trowel", "spade", "shovel", "pick", "hammer"},
	"carpenter": {"hammer", "saw", "plane", "chisel", "mallet"},
	"smithy":    {"hammer"},
}

// siteTool is a tool somebody carries for this craft, not broken, or "".
func (b *Town) siteTool(id, craft string) string {
	for _, tool := range siteTools[craft] {
		if item := b.toolFor(id, Gathering{Tool: tool}); item != "" {
			return item
		}
	}
	return ""
}

// siteStage is a part of the work, and the craft it belongs to. until is how far
// through the whole it goes, in sixteenths.
type siteStage struct {
	id, craft string
	until     int
	heavy     bool
	moments   []craftMoment
}

var siteStages = []siteStage{
	{"ground", "mason", 3, true, []craftMoment{
		{"The trench looks deep enough.", "dig until it's firm", "start filling it", "Another foot down it's solid, and doesn't give under your heel.", "The first stones settle, and go on settling."},
		{"There's water standing in one corner.", "bail it out first", "work round it", "It's a cold, wet job, and then it's dry.", "By the end your corner's mostly mud."},
	}},
	{"walls", "mason", 10, true, []craftMoment{
		{"This course looks level.", "check it with a line", "trust your eye", "It was running downhill. You put it right while it's easy.", "You step back, and it's running downhill."},
		{"The corner's leaning, only a little.", "take it down and start it again", "straighten it with the next one", "It costs you, and it's true again.", "The next one leans as well."},
		{"There's an hour's light left, and a lot still to lay.", "do half of it well", "rush the lot", "What's there is sound, and the rest can wait.", "It's all there, and some of it moves when you push."},
	}},
	{"roof", "carpenter", 13, false, []craftMoment{
		{"The beam won't sit down in its notch.", "take a shaving off", "hit it", "It drops in with a thump you can feel in your feet.", "It goes in, and there's a crack you didn't have before."},
		{"You're high up, and the wind's getting under things.", "tie everything down", "work faster", "It pulls at the ropes, and nothing goes.", "You spend half the time fetching things back up."},
	}},
	{"fittings", "carpenter", 16, false, []craftMoment{
		{"The door catches at the bottom.", "take it off and plane it", "push it to", "It swings to with a click.", "It shuts, if you know how."},
		{"There's a gap down one side of the window.", "pack it and seal it", "leave it for the paint", "You hold up a hand, and there's no draught.", "You hold up a hand, and there's a draught."},
	}},
}

var siteIDs = []string{"build-asks", "build-flawed", "build-undone", "build-hurt", "build-tired", "build-put", "build-finished", "build-left", "build-look-empty", "build-look-ground", "build-look-walls", "build-look-roof", "build-look-fittings", "build-look-done",
	"build-done-ground", "build-done-walls", "build-done-roof", "build-done-fittings", "fail-build-site", "fail-build-dark", "fail-build-loads", "fail-build-stuff", "fail-build-full", "fail-build-ready", "fail-build-choice"}

// goes is how many turns at it a house takes.
func (p BuildPlan) goes() int {
	n := houseGoes + roomGoes*(p.Rooms-1) + floorGoes*p.Taller // building_tall.go
	if p.Porch {
		n += porchGoes
	}
	return n
}

func (x *Build) finished() bool { return x.Given > 0 && x.Goes >= x.Plan.goes() }

// stageAt is what's being done after so many goes.
func (b *Town) stageAt(p BuildPlan, goes int) siteStage {
	for _, s := range siteStages {
		if goes*houseGoes < s.until*p.goes() {
			if m := b.materialByID(p.Walls); s.id == "walls" && m != nil {
				switch m.Family {
				case "wood":
					s.craft, s.heavy = "carpenter", false
				case "metal":
					s.craft = "smithy"
				}
			}
			return s
		}
	}
	return siteStages[len(siteStages)-1]
}

// siteAt is somebody's own plot, or one they've come to help at (building_day.go),
// if they're at it.
func (b *Town) siteAt(id string) *Build {
	at := b.Entities[id].Placement
	for _, x := range []*Build{b.buildOf(id), b.helpingAt(id), b.openDayAt(id)} {
		if b.builds() && x != nil && x.Given > 0 && at.HolderID == "" && b.outdoors(at.Cell) && inReach(at.Cell, x.Door) {
			return x
		}
	}
	return nil
}

func (b *Town) siteDark(tick int64) bool {
	m := b.ClockMinute(tick)
	return m < siteOpens*60 || m >= siteCloses*60
}

// siteMoment is the choice in front of whoever's building, and whether the
// better thing to do is offered first.
func (b *Town) siteMoment(id string, x *Build) (craftMoment, bool) {
	moments := b.stageAt(x.Plan, x.Goes).moments
	key := fmt.Sprintf("build/%s/%d", id, x.Asking)
	return moments[seededSample(b.Seed, key, 0)%uint64(len(moments))], b.rangeFor(key+"/side", 0, 1) == 0
}

// siteChoices are the two things to do about it, as offered.
func (b *Town) siteChoices(id string) []string {
	x := b.siteAt(id)
	if x == nil || x.Asking == 0 {
		return nil
	}
	q, first := b.siteMoment(id, x)
	if first {
		return []string{q.Good, q.Poor}
	}
	return []string{q.Poor, q.Good}
}

// siteThing is something in somebody's hands that could go into the house.
func (b *Town) siteThing(id, name string) string {
	for _, item := range b.sortedHeld(id) {
		e := b.Entities[item]
		if (name == "" || e.Name == name) && slices.Contains(siteStuff, e.Name) && e.Condition < conditionBroken {
			return item
		}
	}
	return ""
}

func (b *Town) sortedHeld(id string) (out []string) {
	for item, e := range b.Entities {
		if e.Kind == Item && !e.Gone && e.Placement.HolderID == id {
			out = append(out, item)
		}
	}
	slices.Sort(out)
	return out
}

// buildingWork is what somebody at their own plot can do there now.
func (b *Town) buildingWork(id string) (out []string) {
	if work := b.fitWork(id); len(work) > 0 {
		return work // building_fit.go
	}
	x := b.siteAt(id)
	if x == nil && b.siteToTake(id) != nil {
		return []string{siteTakeOver} // building_stall.go
	}
	if x == nil || x.finished() {
		return b.extraWork(id) // building_extras.go
	}
	if playingOnSite(b.Entities[id]) {
		return siteGameOptions(b.Entities[id]) // building_game.go
	}
	if x.Asker == id && x.Asking != 0 {
		return append([]string{"1", "2", siteAuto}, b.allDayOption(id)...)
	}
	if x.Loads > 0 && !b.siteDark(b.now) {
		out = append(out, "")
		if id == b.playerID() {
			out = append(append(out, b.allDayOption(id)...), siteGame)
		}
	}
	if item := b.siteThing(id, ""); item != "" && x.Loads < mostLoads {
		out = append(out, "with "+b.Entities[item].Name)
	}
	if x.Asker == id {
		if b.canFeed(id, x) {
			out = append(out, siteLunch)
		}
		out = append(out, b.dayOptions(id)...)
	}
	return out
}

func (b *Town) buildWeather() int {
	if b.hasSky() && slices.Contains([]string{"rain", "snow", "wind", "frost"}, b.weatherAt(b.now)) {
		return -weatherSlip
	}
	return 0
}

// planBuild is a go at one's own house, a choice on the way, or putting
// something by for it.
func (b *Town) planBuild(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	vars := map[string]string{}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	if what == siteTakeOver {
		return b.planTakeOver(id, actor) // building_stall.go
	}
	if strings.HasPrefix(what, knockWork) || strings.HasPrefix(what, screenWork) {
		return b.planInsideWork(id, actor, what) // building_inside.go
	}
	if extraByID(what) != nil {
		return b.planExtra(id, actor, what) // building_extras.go
	}
	if slices.Contains(fittings, what) {
		return b.planFit(id, actor, what) // building_fit.go
	}
	x := b.siteAt(id)
	choice := what == "1" || what == "2" || what == siteAuto
	switch {
	case what == siteAllDay && x != nil && !x.finished():
		what, choice = b.allDayGo(id, x) // building_all_day.go
	case x == nil:
		return no("fail-build-site", "You'd need to be at a plot of your own. They're asked for at the hall.")
	case x.finished():
		return no("fail-build-ready", "There's nothing left to do. It's finished.")
	}
	if strings.HasPrefix(what, "day") {
		return b.planDay(id, what) // building_day.go
	}
	if what == siteLunch {
		return b.planLunch(id, actor, x)
	}
	helper := x.Asker != id
	if helper && what == "" {
		what, choice = siteAuto, true // Somebody else's: they just get on with it.
	}
	c, asker := b.Council.clone(), x.Asker
	x = &c.Builds[slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == asker })]
	effect := func(kind, message string, p EventPayload) (spatialEffect, *actionFailure) {
		p.Council = c
		return spatialEffect{kind: kind, payload: p, entityID: id, entity: actor, message: message}, nil
	}
	if len(what) > 5 && what[:5] == "with " {
		vars["thing"] = what[5:]
		item := b.siteThing(id, what[5:])
		switch {
		case item == "":
			return no("fail-build-stuff", "You'd want timber, stone, clay, sand, glass, iron or nails in your hands for that.")
		case x.Loads >= mostLoads:
			return no("fail-build-full", "There's no room for more until you've used some.")
		}
		x.Loads++
		return effect(siteWorked, b.fillPhrase("build-put", "You put the {thing} with the rest. It'll do for the house.", vars), EventPayload{ItemID: item})
	}
	switch {
	case what != "" && !choice && !siteGameMove(what):
		return no("fail-build-stuff", "You'd want timber, stone, clay, sand, glass, iron or nails in your hands for that.")
	case choice && what != siteAuto && x.Asking == 0, slices.Contains(siteGameMoves, what) && !playingOnSite(actor):
		return no("fail-build-choice", "You haven't started on anything yet.")
	case x.Loads == 0:
		return no("fail-build-loads", "There's nothing left to build with. The council sends more of a morning, or you could bring your own.")
	case b.siteDark(b.now):
		return no("fail-build-dark", "It's too dark to see what you're doing.")
	}
	stage := b.stageAt(x.Plan, x.Goes)
	die, played := 0, ""
	if siteGameMove(what) { // building_game.go
		var on bool
		if die, played, on = b.siteGameTurn(id, &actor, stage, what); on {
			return effect(siteAsked, played, EventPayload{})
		}
		what, choice = siteAuto, true
	}
	actor.Choice = TaskChoice{}
	if !choice { // Begun, or gone back to.
		if x.Asking == 0 {
			x.Asking = b.now
		}
		q, first := b.siteMoment(id, x)
		vars["ask"], vars["one"], vars["two"] = q.Ask, q.Good, q.Poor
		if !first {
			vars["one"], vars["two"] = q.Poor, q.Good
		}
		return effect(siteAsked, b.fillPhrase("build-asks", "{ask} Do you {one} (build 1), or {two} (build 2)?", vars), EventPayload{})
	}
	said, bonus := "", 0
	if played != "" {
		said = played + " "
	}
	if what != siteAuto {
		q, first := b.siteMoment(id, x)
		if said, bonus = q.SaidPoor+" ", -1; first == (what == "1") {
			said, bonus = q.SaidGood+" ", 1
		}
	}
	stat := actor.Coordination
	if stage.heavy {
		stat = b.strengthNow(actor)
	}
	mods := []int{modifier(stat), b.skillOf(id, craftSkill(stage.craft)) / 2, b.BodyModifier(id, b.now), b.buildWeather(), bonus, x.highUp(stage.id)}
	if b.siteTool(id, stage.craft) != "" {
		mods = append(mods, siteToolFor)
	}
	p := EventPayload{Body: stage.craft, Target: asker, Value: siteUndone}
	key, tick := "build/go/"+id, uint64(b.now)
	if !helper {
		x.Asking = 0
	}
	x.Loads--
	x.Last = townDay(b.now)
	line := ""
	beats := func(target int) bool { // One roll, as in crafting.go, or the game's die.
		if die == 0 {
			return b.check(key, tick, target, mods...)
		}
		total := die
		for _, m := range mods {
			total += m
		}
		return die == 20 || die != 1 && total >= target
	}
	switch {
	case beats(buildAt):
		x.Goes++
		p.Value = siteSound
		line = b.stageDone(stage.id)
	case beats(buildBadAt):
		x.Goes++
		x.Flaws++
		p.Value = siteFlawed
		line = b.stageDone(stage.id) + " " + b.phrase("build-flawed", "There's something not right in it that you can't put your finger on.")
	default:
		line = b.phrase("build-undone", "Then the whole of it slides, and comes down. That's a load gone, and it's all to do again.")
		if b.difficulty() != Easy && actor.Hurt+1 < downAt {
			actor.Hurt, actor.HurtTick = actor.Hurt+1, b.now
			line += " " + b.phrase("build-hurt", "It catches your hand on the way.")
		}
	}
	if helper && !slices.Contains(x.Worked, id) {
		x.Worked = append(slices.Clip(x.Worked), id)
		p.Value += siteFirst
	}
	if x.finished() {
		x.Done = townDay(b.now)
		line += " " + b.phrase("build-finished", "You stand back, and there's nothing left to do. It's a house.")
	} else if left := x.Plan.goes() - x.Goes; left > 0 {
		vars["n"] = numberWords(left)
		line += " " + b.fillPhrase("build-left", "By your reckoning, that leaves {n} more.", vars)
	}
	if stage.heavy && !actor.Seated { // Digging and lifting tire anybody (endurance.go).
		if actor.Fatigue = min(actor.Fatigue+1, fatigueLimit); actor.Fatigue == fatigueLimit {
			line += " " + b.phrase("build-tired", "Your back would like you to sit down.")
		}
	}
	actor.BusyWith, actor.BusyUntil = ActionBuild, b.now+b.minutesOf(id, buildTakes)-1
	return effect(siteWorked, said+line, p)
}

func (b *Town) stageDone(stage string) string {
	switch stage {
	case "ground":
		return b.phrase("build-done-ground", "The footing's in, and it takes your weight.")
	case "walls":
		return b.phrase("build-done-walls", "The wall's that much higher.")
	case "roof":
		return b.phrase("build-done-roof", "There's more roof than there was, and less sky.")
	}
	return b.phrase("build-done-fittings", "Another thing's hung, and shuts the way it should.")
}

// workedOnSite is what comes of it (notebook.go). The site itself came with
// the event (installCouncil).
func (b *Town) workedOnSite(event Event, e *SpatialEntity) {
	craft, fitting := strings.CutPrefix(event.Payload.Body, siteFitting)
	if item := event.Payload.ItemID; item != "" {
		b.makeGone(item) // It's in the house now.
		if !fitting {
			return
		}
	}
	b.Entities[event.ActorID] = *e
	if tool := b.siteTool(event.ActorID, craft); tool != "" {
		b.usedThing(tool, event.Tick) // It wears.
	}
	b.practiseSkill(event.ActorID, craftSkill(craft), event.Tick, maxStat, false)
	if fitting {
		b.addComforts() // The washstand comes with the water, and the toilet with the drain.
		b.floorCache = nil
		*e = b.Entities[event.ActorID]
		return
	}
	*e = b.Entities[event.ActorID]
	if event.Payload.Value >= siteFirst {
		b.workedTogether(event.ActorID, event.Payload.Target)
		*e = b.Entities[event.ActorID]
	}
	b.raiseHouse(event.Payload.Target) // If that was the last of it (building_home.go).
}

// morningLoads is the council sending materials round to the plots.
func (b *Town) morningLoads(today int64) {
	if b.builds() && b.Council != nil && len(b.Council.Builds) > 0 {
		c := b.Council.clone()
		b.weatherOnSites(c, today) // building_stall.go
		b.Council = c
	}
	if !b.builds() || b.Council == nil || slices.ContainsFunc(b.Shortages, func(s Shortage) bool {
		return !s.Short && b.serviceKind(b.businessOn(s.Floor)) == "builders-yard"
	}) {
		return // The chain's broken, and the plots wait with everybody else.
	}
	c := b.Council.clone()
	for i := range c.Builds { // Those coming today bring one each (building_day.go).
		if x := &c.Builds[i]; x.Day == today && x.Given > 0 && !x.finished() {
			x.Coming, x.Worked = b.handsFor(x, today), nil
			x.Loads = min(mostLoads+siteHandsMost, x.Loads+len(x.Coming))
		}
	}
	for i := range c.Builds {
		if x := &c.Builds[i]; x.Given > 0 && !x.finished() {
			x.Loads = max(x.Loads, min(mostLoads, x.Loads+siteLoads))
		} else if x.finished() && len(x.lacks()) > 0 {
			x.Loads = max(x.Loads, 1) // For the stove, the water or the drain.
		}
	}
	b.Council = c
}

// siteLook is what's to be seen of any building going up close by.
func (b *Town) siteLook(at CellPosition, viewer string) string {
	if x, look := b.siteSeen(at); x != nil {
		return strings.TrimSpace(look + " " + strings.TrimSpace(b.siteLeft(x)+" "+b.siteHands(x, viewer)+" "+b.noteOfDay(x, viewer)))
	}
	return ""
}

func (b *Town) siteSeen(at CellPosition) (*Build, string) {
	if !b.builds() || b.Council == nil {
		return nil, ""
	}
	for i := range b.Council.Builds {
		x := &b.Council.Builds[i]
		if x.Given == 0 || !inReach(at, x.Door) {
			continue
		}
		vars := map[string]string{"walls": b.wallWord(x.Plan.Walls), "a": indefinite(b.wallWord(x.Plan.Walls))}
		switch stage := b.stageAt(x.Plan, x.Goes).id; {
		case x.finished():
			return x, b.fillPhrase("build-look-done", "A new house stands here, all {walls} and clean edges, with nobody in it yet.", vars)
		case x.Goes == 0:
			return x, b.phrase("build-look-empty", "There's a gap in the street here, pegged out with string.")
		case stage == "ground":
			return x, b.phrase("build-look-ground", "Somebody's dug a trench round a plot here, and begun to fill it.")
		case stage == "walls":
			return x, b.fillPhrase("build-look-walls", "There are walls going up here, {walls}, and not yet as high as a door.", vars)
		case stage == "roof":
			return x, b.fillPhrase("build-look-roof", "There are four {walls} walls here, and beams across the top.", vars)
		default:
			return x, b.fillPhrase("build-look-fittings", "There's {a} {walls} house here with holes where the door and windows go.", vars)
		}
	}
	return nil, ""
}
