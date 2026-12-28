// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Changes to a home that's standing: a shed, a porch and a garden wall (the
// owner, 28 December 2026, by the question tool; docs/plans/mods.md, "Changes
// to a home that's standing"). They need nobody's leave. Somebody who lives
// there marks one out at their own door, and the yard drops a piece off for it
// each morning; anything of their own will do as well. Townsfolk do the same,
// the keen gardeners soonest.
//
// The shed is an ordinary thing on the street, so it's for whoever's there: to
// keep things in and to get behind. Those who live there can make things at it
// too, and what they sow comes up a little sooner. A garden wall makes the
// home's lock harder to get to, and hides those who live there from anybody
// further off.
const (
	extraShed  = "shed"
	extraPorch = "porch"
	extraWall  = "wall"

	extraWorked = "extra_worked"

	wallHolds   = 3  // What a garden wall adds to getting through the front door.
	shedSooner  = 10 // One part in this many off a garden's growing.
	behindWall  = 1  // Steps from the door that the wall takes in,
	pastTheWall = 2  // and how near somebody has to be to see or hear over it.
	wantsExtra  = 14 // To beat, for a townsperson to begin one.
)

// extraKind is one of them, and the hours it takes.
type extraKind struct {
	id    string
	goes  int
	craft string
}

var extraKinds = []extraKind{{extraShed, 4, "carpenter"}, {extraPorch, 2, "carpenter"}, {extraWall, 3, "mason"}, {extraRoom, 6, "carpenter"}, {extraCellar, 8, "mason"}}

var extrasAsk = seededNumber{"days between a townsperson thinking of a shed, a porch or a wall", 5, 11}

// HomeExtras is what's been added to a home, and what's being added now.
type HomeExtras struct {
	Has   []string `json:",omitempty"`
	Doing string   `json:",omitempty"`
	Goes  int      `json:",omitempty"`
}

var extraIDs = []string{"extra-marked", "extra-go", "extra-slip", "extra-shed", "extra-porch", "extra-wall", "extra-look-shed", "extra-look-porch", "extra-look-wall", "extra-look-doing", "extra-shed-name", "fail-extra-where", "fail-extra-has", "fail-extra-stuff", "fail-extra-other", "fail-extra-room"}

func extraByID(id string) *extraKind {
	if i := slices.IndexFunc(extraKinds, func(k extraKind) bool { return k.id == id }); i >= 0 {
		return &extraKinds[i]
	}
	return nil
}

func (b *Town) hasExtra(door, id string) bool {
	return len(b.Extras) > 0 && door != "" && slices.Contains(b.Extras[door].Has, id)
}

// keepExtras sets a home's, on this town's own copy.
func (b *Town) keepExtras(door string, x HomeExtras) {
	next := maps.Clone(b.Extras)
	if next == nil {
		next = map[string]HomeExtras{}
	}
	next[door] = x
	b.Extras = next
}

// extraHome is somebody's own home, if they're outside at its door and it's
// one that can be added to: not a flat, a basement or a ruin.
func (b *Town) extraHome(id string) *Home {
	h := b.homeOf(id)
	if !b.builds() || h == nil || h.Door == "" || h.Host != "" || h.Over != "" || b.ruined(h.Door) || b.isChild(id) {
		return nil
	}
	door, err := b.PositionOf(h.Door)
	if at := b.Entities[id].Placement; err != nil || at.HolderID != "" || !b.outdoors(at.Cell) || !inReach(at.Cell, door) {
		return nil // A neighbour's door may be as near.
	}
	return h
}

// extraStuff is what somebody has to build one with, on them or just inside.
func (b *Town) extraStuff(id string, h *Home) string {
	if item := b.siteThing(id, ""); item != "" {
		return item
	}
	found := ""
	for item, e := range b.Entities {
		if e.Kind == Item && e.Gathered && !e.Gone && e.Placement.HolderID == "" && h.onFloor(e.Placement.Cell.FloorID) && slices.Contains(siteStuff, e.Name) && e.Condition < conditionBroken && (found == "" || item < found) {
			found = item
		}
	}
	return found
}

// extraWork is what somebody at their own door could begin or go on with.
func (b *Town) extraWork(id string) (out []string) {
	h := b.extraHome(id)
	if h == nil || b.siteDark(b.now) {
		return nil
	}
	x := b.Extras[h.Door]
	for _, k := range extraKinds {
		if slices.Contains(x.Has, k.id) || x.Doing != "" && x.Doing != k.id || k.id == extraShed && b.shedSpot(h) == nil || k.id == extraRoom && b.roomGiven(h) == "" {
			continue
		}
		if line, _ := b.noCellar(h); k.id == extraCellar && line != "" {
			continue
		}
		if x.Doing == "" || b.extraStuff(id, h) != "" {
			out = append(out, k.id)
		}
	}
	return out
}

// planExtra is marking one out, or an hour at it.
func (b *Town) planExtra(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, map[string]string{"thing": what})}
	}
	h, k := b.extraHome(id), extraByID(what)
	if h == nil {
		return no("fail-extra-where", "You'd need to be outside your own front door for that.")
	}
	x := b.Extras[h.Door]
	x.Has = slices.Clone(x.Has)
	vars := map[string]string{"thing": what}
	p := EventPayload{Target: h.Door, Extras: &x}
	switch {
	case slices.Contains(x.Has, what):
		return no("fail-extra-has", "You've a {thing} already.")
	case x.Doing != "" && x.Doing != what:
		return no("fail-extra-other", "Finish the one you've begun first.")
	case what == extraShed && b.shedSpot(h) == nil:
		return no("fail-extra-room", "There isn't the room for one out here.")
	case what == extraRoom && b.roomGiven(h) == "":
		return no("fail-room-leave", "The council has to say yes to a room first. They're asked for at the hall.")
	case b.siteDark(b.now):
		return no("fail-build-dark", "It's too dark to see what you're doing.")
	}
	if what == extraCellar {
		if line, fallback := b.noCellar(h); line != "" {
			return no(line, fallback) // building_cellar.go
		}
	}
	if x.Doing == "" {
		x.Doing, x.Goes = what, 0
		return spatialEffect{kind: extraWorked, payload: p, entityID: id, entity: actor,
			message: b.fillPhrase("extra-marked", "You mark out where the {thing} will go. The yard will drop something off for it each morning, or you can use your own.", vars)}, nil
	}
	item := b.extraStuff(id, h)
	if item == "" {
		return no("fail-extra-stuff", "There's nothing here to build it with. The yard drops something off of a morning.")
	}
	stat := actor.Coordination
	if k.craft == "mason" {
		stat = b.strengthNow(actor)
	}
	mods := []int{modifier(stat), b.skillOf(id, craftSkill(k.craft)) / 2, b.BodyModifier(id, b.now), b.buildWeather()}
	if b.siteTool(id, k.craft) != "" {
		mods = append(mods, siteToolFor)
	}
	p.Body = k.craft
	line := b.phrase("extra-slip", "It won't sit straight, and you take it down again. Nothing's lost but the hour.")
	if b.check("extra/"+what+"/"+id, uint64(b.now), buildAt-1, mods...) {
		p.ItemID = item
		x.Goes++
		vars["n"] = numberWords(k.goes - x.Goes)
		line = b.fillPhrase("extra-go", "That's another piece of the {thing} done. By your reckoning, that leaves {n} more.", vars)
		if x.Goes >= k.goes {
			x.Has, x.Doing, x.Goes = append(x.Has, what), "", 0
			slices.Sort(x.Has)
			line = b.extraDone(what)
		}
	}
	actor.Seated, actor.HiddenBehind = false, ""
	actor.BusyWith, actor.BusyUntil = ActionBuild, b.now+b.minutesOf(id, buildTakes)-1
	return spatialEffect{kind: extraWorked, payload: p, entityID: id, entity: actor, message: line}, nil
}

func (b *Town) extraDone(what string) string {
	switch what {
	case extraCellar:
		return b.phrase("cellar-dug", "The last bucket's up, and the stair's in. You've got a cellar: cool, dark, and shelved down one side.")
	case extraRoom:
		return b.phrase("room-done", "You knock through, and there it is: a whole room, with nothing in it but the echo.")
	case extraShed:
		return b.phrase("extra-shed", "You hang the door, and it shuts. You've got a shed: room for your things, a bench to work at, and somewhere to be when you'd sooner not be found.")
	case extraPorch:
		return b.phrase("extra-porch", "You stand under it and look out. You've got a porch, and somewhere to stop when it rains.")
	}
	return b.phrase("extra-wall", "The last stone's on. You've got a garden wall, and what goes on behind it is your own affair.")
}

// workedOnExtra is what comes of it (notebook.go).
func (b *Town) workedOnExtra(event Event, e *SpatialEntity) {
	id, door, x := event.ActorID, event.Payload.Target, event.Payload.Extras
	if x == nil {
		return
	}
	b.Entities[id] = *e
	if event.Payload.ItemID != "" {
		b.makeGone(event.Payload.ItemID)
	}
	b.keepExtras(door, *x)
	if event.Payload.Body != "" {
		b.practiseSkill(id, craftSkill(event.Payload.Body), event.Tick, maxStat, false)
	}
	b.raiseShed(door)
	b.raiseRoom(door)   // building_room.go
	b.raiseCellar(door) // building_cellar.go
	*e = b.Entities[id]
}

func shedID(door string) string { return door + "-shed" }

// shedSpot is a square by a home's door with nothing standing on it, out of
// the way of the door itself.
func (b *Town) shedSpot(h *Home) *CellPosition {
	taken := map[CellPosition]bool{h.Outside: true}
	for _, e := range b.Entities {
		if e.Placement.HolderID == "" && !e.Gone && e.Kind != Actor && !e.Portable && e.Placement.Cell.FloorID == h.Outside.FloorID {
			taken[e.Placement.Cell] = true
		}
	}
	for _, d := range []Direction{West, East, North, South} {
		if at, ok := h.Outside.neighbor(d); ok && b.isFloorCell(at) && b.outdoors(at) && !taken[at] && b.passableCell(at) {
			return &at
		}
	}
	return nil
}

// passableCell reports whether a square is open ground.
func (b *Town) passableCell(at CellPosition) bool {
	c := b.grid(at.FloorID)[at.Y][at.X]
	return !c.Wall && !c.Water
}

func (b *Town) raiseShed(door string) {
	h, ok := b.homeBehind(door)
	if _, up := b.Entities[shedID(door)]; !ok || up || !b.hasExtra(door, extraShed) {
		return
	}
	if at := b.shedSpot(h); at != nil {
		b.Entities[shedID(door)] = SpatialEntity{Kind: Container, Name: b.phrase("extra-shed-name", "garden shed"), ProvidesCover: true, Placement: Placement{Cell: *at}}
		b.floorCache = nil
	}
}

// atOwnShed reports whether somebody's beside the shed of the home they live
// in, and so has a bench of their own.
func (b *Town) atOwnShed(id string) bool {
	h, at := b.homeOf(id), b.Entities[id].Placement
	if h == nil || at.HolderID != "" || !b.hasExtra(h.Door, extraShed) {
		return false
	}
	shed, ok := b.Entities[shedID(h.Door)]
	return ok && inReach(at.Cell, shed.Placement.Cell)
}

// overTheWall reports whether somebody at home behind their garden wall is out
// of sight and hearing of a person further off.
func (b *Town) overTheWall(viewer, id string) bool {
	if len(b.Extras) == 0 || viewer == id {
		return false
	}
	h := b.homeOf(id)
	if h == nil || h.livesIn(viewer) || !b.hasExtra(h.Door, extraWall) {
		return false
	}
	at, from := b.Entities[id].Placement, b.Entities[viewer].Placement
	return at.HolderID == "" && at.Cell.FloorID == h.Outside.FloorID && manhattanDistance(at.Cell, h.Outside) <= behindWall &&
		from.Cell.FloorID == at.Cell.FloorID && manhattanDistance(from.Cell, at.Cell) > pastTheWall
}

// extrasLook is what the street sees of them.
func (b *Town) extrasLook(door string) string {
	x, ok := b.Extras[door]
	if !ok {
		return ""
	}
	var out []string
	for _, k := range extraKinds {
		if slices.Contains(x.Has, k.id) {
			out = append(out, b.phrase("extra-look-"+k.id, map[string]string{extraShed: "There's a shed beside it.", extraPorch: "It's got a porch over the door.", extraWall: "There's a garden wall round it.", extraRoom: "There's a room built on at the back.", extraCellar: "There's a cellar under it."}[k.id]))
		}
	}
	if x.Doing != "" {
		out = append(out, b.fillPhrase("extra-look-doing", "There's a {thing} half built.", map[string]string{"thing": x.Doing}))
	}
	return strings.Join(out, " ")
}

// extraRounds is the yard's cart each morning, and townsfolk thinking of one.
func (b *Town) extraRounds(today int64) {
	if !b.builds() {
		return
	}
	if len(b.Extras) > 0 && !b.yardShort() {
		doors := slices.Sorted(maps.Keys(b.Extras))
		for _, door := range doors {
			if h, ok := b.homeBehind(door); ok && b.Extras[door].Doing != "" && !h.Vacant && !b.ruined(door) && b.extraStuff(h.Owner, h) == "" {
				b.RawMade++
				name := "length of timber"
				if d := b.Extras[door].Doing; d == extraWall || d == extraCellar {
					name = "block of stone"
				}
				b.Entities[fmt.Sprintf("%s/raw-%d", url.PathEscape(b.WorldID), b.RawMade)] = SpatialEntity{Kind: Item, Name: name, Portable: true, Gathered: true, Placement: Placement{Cell: h.Entry}}
			}
		}
	}
	if today%b.minutesOf("town", extrasAsk) != 0 {
		return
	}
	people := slices.Clone(b.grownTownsfolk())
	shuffle(b.Seed, fmt.Sprint("extra/wants/", today), people)
	for _, id := range people {
		h, e := b.homeOf(id), b.Entities[id]
		if e.Dead || e.HeldUntil != 0 || h == nil || h.Vacant || h.Door == "" || h.Host != "" || h.Over != "" || b.ruined(h.Door) || b.Extras[h.Door].Doing != "" {
			continue
		}
		keen := 0
		if e.Garden != nil {
			keen = 4 // A keen gardener for a shed.
		}
		if !b.check("extra/wants/"+id, uint64(today), wantsExtra, keen, modifier(e.Careful)) {
			continue
		}
		x := b.Extras[h.Door]
		var left []string
		for _, k := range extraKinds {
			if !slices.Contains(x.Has, k.id) && k.id != extraRoom && (k.id != extraShed || b.shedSpot(h) != nil) {
				if line, _ := b.noCellar(h); k.id != extraCellar || line == "" {
					left = append(left, k.id)
				}
			}
		}
		if len(left) == 0 {
			continue
		}
		x.Doing, x.Goes = left[0], 0
		if keen == 0 {
			x.Doing = left[b.rangeFor(fmt.Sprintf("extra/which/%s/%d", id, today), 0, len(left)-1)]
		}
		b.keepExtras(h.Door, x)
		return // One a time is enough to notice.
	}
}

// yardShort reports whether the builder's yard has nothing to send.
func (b *Town) yardShort() bool {
	return slices.ContainsFunc(b.Shortages, func(s Shortage) bool {
		return !s.Short && b.serviceKind(b.businessOn(s.Floor)) == "builders-yard"
	})
}

// extraTurn is a townsperson going out to their own door for an hour at it,
// on time that's their own.
func (b *Town) extraTurn(id string, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.builds() || len(b.Extras) == 0 && (b.Council == nil || len(b.Council.Rooms) == 0) || !b.isTownsfolk(id) || b.isChild(id) || b.residentBusy(id, tick) {
		return spatialEffect{}, false
	}
	h, minute := b.homeOf(id), b.ClockMinute(tick)
	if h == nil {
		return spatialEffect{}, false
	}
	doing := b.Extras[h.Door].Doing
	if begins := doing == "" && b.takesRoom(h) && b.roomGiven(h) != ""; begins {
		doing = extraRoom // The council's said yes, and there's nothing else on the go (building_room.go).
	}
	if doing == "" || minute < dayOpens*60 || minute >= siteCloses*60-2*60 || !b.freeToBuild(id, tick) {
		return spatialEffect{}, false
	}
	at := b.Entities[id].Placement.Cell
	if !h.onFloor(at.FloorID) && b.extraHome(id) == nil || b.Extras[h.Door].Doing != "" && b.extraStuff(id, h) == "" {
		return spatialEffect{}, false
	}
	p := Proposal{Action: ActionBuild, Args: ActionArgs{Body: doing}}
	if h.onFloor(at.FloorID) {
		p = Proposal{Action: ActionGoOut}
	}
	effect := act(p)
	return effect, effect.kind != ""
}

func (b *Town) validExtras() bool {
	for door, x := range b.Extras {
		h, ok := b.homeBehind(door)
		k := extraByID(x.Doing)
		if !ok || !b.builds() || h.Over != "" || h.Host != "" || (k == nil) != (x.Doing == "") || k == nil && x.Goes != 0 || k != nil && (x.Goes < 0 || x.Goes >= k.goes || slices.Contains(x.Has, x.Doing)) || !slices.IsSorted(x.Has) || len(slices.Compact(slices.Clone(x.Has))) != len(x.Has) {
			return false
		}
		for _, id := range x.Has {
			if extraByID(id) == nil {
				return false
			}
		}
	}
	return true
}
