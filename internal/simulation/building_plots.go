// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A plot from the council, and a design for it: the building pack's second
// part (docs/plans/mods.md, "A building and construction pack"; owner, 24
// December 2026, by the question tool). Anyone grown can ask at the hall for
// one of the street's free plots, with one of a few designs seeded for the
// town. The next meeting takes it up like any matter, by the town's need and
// its members' natures. A no can be asked again after that meeting. Once it's
// theirs they can change a few things about the design until building begins:
// a room more or fewer, a porch, what it's built from. The council pays in
// the base game's town, so asking costs nothing.

const (
	mostDesigns           = 3 // How many designs a town's hall has to show.
	fewestRooms, mostRoom = 1, 5
	plotsKept             = 2 // Free plots at which the council grows careful with them.
)

var plotAskIDs = []string{"build-designs", "build-design", "build-porch", "build-asked", "build-given", "build-plan", "build-plan-now", "build-raise", "build-carried", "build-lost", "fail-build-where", "fail-build-none", "fail-build-asked", "fail-build-which", "fail-build-plan", "fail-build-again", "fail-build-own", "fail-build-begun"}

// wallStuff is what a building's walls can be, those in the town's setting.
var wallStuff = []string{"earthenware", "granite", "slate", "oak", "pine", "steel", "aluminium", "salvaged-alloy"}

func (b *Town) materialByID(id string) *Material {
	list := b.materialList()
	if i := slices.IndexFunc(list, func(m Material) bool { return m.ID == id }); i >= 0 {
		return &list[i]
	}
	return nil
}

// wallWord is a wall's material as it's said: fired clay is brick.
func (b *Town) wallWord(id string) string {
	if id == "earthenware" {
		return "brick"
	}
	if m := b.materialByID(id); m != nil {
		return m.Name
	}
	return id
}

// BuildPlan is a design, and what whoever's building has changed in it.
type BuildPlan struct {
	Walls  string // The material, by ID.
	Rooms  int
	Porch  bool   `json:",omitempty"`
	Taller int    `json:",omitempty"` // Floors on top of what a house of that size has (building_tall.go).
	Inside string `json:",omitempty"` // The ground floor as drawn (building_inside.go); "" for rooms side by side.
}

// Build is a plot somebody has asked for, and what they mean to put on it.
type Build struct {
	Asker   string
	Door    CellPosition // The plot: where its door would stand.
	Plan    BuildPlan
	Asked   int64
	Given   int64    `json:",omitempty"` // The day the council gave it.
	Refused int64    `json:",omitempty"` // The day it last said no.
	Goes    int      `json:",omitempty"` // Turns at it so far (building_site.go).
	Loads   int      `json:",omitempty"` // Materials waiting there.
	Flaws   int      `json:",omitempty"` // Things in it that aren't right.
	Asking  int64    `json:",omitempty"` // When the go they're in the middle of began.
	Done    int64    `json:",omitempty"` // The day it was finished.
	Day     int64    `json:",omitempty"` // The day they've asked people to come and help (building_day.go).
	Coming  []string `json:",omitempty"` // Who's come to, that day,
	Worked  []string `json:",omitempty"` // and who's had a go.
	Fed     int64    `json:",omitempty"` // The last day they gave them lunch.
	Last    int64    `json:",omitempty"` // The last day anybody worked on it (building_stall.go).
	Fitted  []string `json:",omitempty"` // Once it stands: the stove, water and drain put in (building_fit.go).
}

// freePlots are the places on the streets with no door in them, that nobody's
// been given or is waiting to hear about.
func (b *Town) freePlots() []plot {
	used := map[CellPosition]bool{}
	for _, e := range b.Entities {
		if e.Kind == Door {
			used[e.Placement.Cell] = true
		}
	}
	if b.homePlot != nil {
		used[b.homePlot.door] = true
	}
	if b.Council != nil {
		for _, x := range b.Council.Builds {
			if x.Refused == 0 {
				used[x.Door] = true
			}
		}
	}
	return slices.DeleteFunc(b.allPlots(), func(p plot) bool { return used[p.door] })
}

// wallsHere are the town's own wall materials.
func (b *Town) wallsHere() (ids []string) {
	for _, id := range wallStuff {
		if m := b.materialByID(id); m != nil && m.inSetting(b.Setting) {
			ids = append(ids, id)
		}
	}
	return ids
}

// designs are what the hall has to show, the same for everybody.
func (b *Town) designs() (out []BuildPlan) {
	walls := b.wallsHere()
	if len(walls) == 0 {
		return nil
	}
	shuffle(b.Seed, "build/walls", walls)
	for i := range mostDesigns {
		out = append(out, BuildPlan{Walls: walls[i%len(walls)], Rooms: i + b.rangeFor("build/rooms/"+strconv.Itoa(i), fewestRooms, 2), Porch: b.rangeFor("build/porch/"+strconv.Itoa(i), 0, 1) == 1})
		p := &out[i]
		p.Inside = p.layout(insideKinds[b.rangeFor("build/inside/"+strconv.Itoa(i), 0, len(insideKinds)-1)])
	}
	return out
}

// PlotDesigns describes the drawings a person can ask for here.
// Reading the drawings makes no application and takes no turn.
func (b *Town) PlotDesigns(id string) map[string]string {
	options := b.buildOptions(id)
	if !slices.Contains(options, "plot 1") {
		return nil
	}
	out := make(map[string]string)
	for i, p := range b.designs() {
		out["plot "+strconv.Itoa(i+1)] = b.planWords(p)
	}
	return out
}

// planWords is a design in words: "a brick house with three rooms and a porch".
func (b *Town) planWords(p BuildPlan) string {
	walls := b.wallWord(p.Walls)
	rooms := []string{"", "one room", "two rooms", "three rooms", "four rooms", "five rooms"}[min(max(p.Rooms, 0), mostRoom)]
	if p.Taller > 0 {
		rooms += b.fillPhrase("build-floors", " on {n} floors", map[string]string{"n": numberWords(p.floors())})
	}
	porch := ""
	if p.Porch {
		porch = b.phrase("build-porch", " and a porch")
	}
	return b.fillPhrase("build-design", "{a} {walls} house with {rooms}{porch}", map[string]string{"a": indefinite(walls), "walls": walls, "rooms": rooms, "porch": porch})
}

func (b *Town) plotWords(at CellPosition) string {
	for _, p := range b.allPlots() {
		if p.door == at {
			return strconv.Itoa(p.number) + " " + b.streetNameOn(p.front)
		}
	}
	return b.streetNameOn(at)
}

// buildOf is somebody's plot, asked for or theirs, or nil.
func (b *Town) buildOf(id string) *Build {
	if b.Council == nil {
		return nil
	}
	for i := range b.Council.Builds {
		if b.Council.Builds[i].Asker == id {
			return &b.Council.Builds[i]
		}
	}
	return nil
}

// atHallToAsk is whether somebody's where plots are asked for.
func (b *Town) atHallToAsk(id string) bool {
	h := b.hall()
	if !b.builds() || h == nil || b.Council == nil || !b.atHall(id) || b.isChild(id) {
		return false
	}
	_, meeting := b.meetingMinute(b.now)
	return meeting || b.openAt(h, b.now)
}

// buildOptions are the ways to ask for a plot, or change a plan, just now.
func (b *Town) buildOptions(id string) (out []string) {
	x := b.buildOf(id)
	switch {
	case !b.builds():
		return nil
	case x != nil && x.Refused == 0:
		if x.Given > 0 && !x.finished() {
			out = append(out, "plan")
		}
		if x.Given > 0 && !b.wallsUp(x) && !x.finished() {
			for _, kind := range insideKinds {
				if x.Plan.layout(kind) != x.Plan.inside() {
					out = append(out, "plan "+kind) // building_inside.go
				}
			}
		}
		if x.Given == 0 || x.Goes > 0 {
			return out // Once it's begun, the rest of the plan stands.
		}
		if x.Plan.Rooms < mostRoom {
			out = append(out, "plan bigger")
		}
		if x.Plan.Rooms > fewestRooms {
			out = append(out, "plan smaller")
		}
		out = append(out, "plan porch")
		if x.Plan.floors() < b.highestHouse() {
			out = append(out, "plan taller") // building_tall.go
		}
		if x.Plan.Taller > 0 {
			out = append(out, "plan lower")
		}
		for _, w := range b.wallsHere() {
			if w != x.Plan.Walls {
				out = append(out, "plan "+strings.ToLower(b.wallWord(w)))
			}
		}
		return out
	case !b.atHallToAsk(id) || x != nil && x.Refused == townDay(b.now) || len(b.freePlots()) == 0:
		return nil
	}
	for i := range b.designs() {
		out = append(out, "plot "+strconv.Itoa(i+1))
	}
	return out
}

// planPlot is asking for a plot, or changing the plan for one's own.
func (b *Town) planPlot(id, body string) (spatialEffect, *actionFailure) {
	refuse := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase(line, fallback)}
	}
	x := b.buildOf(id)
	what, rest, _ := strings.Cut(body, " ")
	if what == "plan" {
		if x == nil || x.Given == 0 {
			return refuse("fail-build-own", "You've no plot of your own to plan for. They're asked for at the hall.")
		}
		vars := map[string]string{"design": b.planWords(x.Plan), "place": b.plotWords(x.Door)}
		if rest == "" {
			return b.councilEffect(id, nil, nil, b.fillPhrase("build-plan-now", "For {place}, you've planned {design}.", vars)), nil
		}
		if effect, no, ok := b.planInside(id, x, rest); ok {
			return effect, no // building_inside.go
		}
		if x.Goes > 0 {
			return refuse("fail-build-begun", "It's begun now. It'll have to be what you planned.")
		}
		if rest == "taller" && x.Plan.floors() >= b.highestHouse() {
			return refuse("fail-build-high", "Nobody round here builds higher than that.")
		}
		if !slices.Contains(b.buildOptions(id), body) {
			return refuse("fail-build-plan", "You can plan it bigger or smaller, with a porch or without, or of something else.")
		}
		c := b.Council.clone()
		i := slices.IndexFunc(c.Builds, func(y Build) bool { return y.Asker == id })
		plan := &c.Builds[i].Plan
		switch rest {
		case "bigger":
			plan.Rooms++
			plan.Inside = ""
			for plan.Taller > 0 && plan.floors() > b.highestHouse() {
				plan.Taller-- // It has an upstairs of its own now.
			}
		case "smaller":
			plan.Rooms--
			plan.Inside = ""
		case "porch":
			plan.Porch = !plan.Porch
		case "taller":
			plan.Taller++
		case "lower":
			plan.Taller--
		default:
			for _, w := range b.wallsHere() {
				if strings.ToLower(b.wallWord(w)) == rest {
					plan.Walls = w
				}
			}
		}
		vars["design"] = b.planWords(*plan)
		return b.councilEffect(id, nil, c, b.fillPhrase("build-plan", "You rub out a line and draw another. Now it's {design}.", vars)), nil
	}
	designs := b.designs()
	switch {
	case x != nil && x.Refused == 0:
		return refuse("fail-build-asked", "You've asked for a plot already.")
	case !b.atHallToAsk(id):
		return refuse("fail-build-where", "Plots are asked for at the hall, while it's open.")
	case x != nil && x.Refused == townDay(b.now):
		return refuse("fail-build-again", "They've only just said no. Ask again another day.")
	}
	free := b.freePlots()
	if len(free) == 0 || len(designs) == 0 {
		return refuse("fail-build-none", "There isn't a free plot left in town, for now.")
	}
	if rest == "" {
		var list []string
		for i, p := range designs {
			list = append(list, fmt.Sprintf("%d, %s", i+1, b.planWords(p)))
		}
		return b.councilEffect(id, nil, nil, b.fillPhrase("build-designs", "There are drawings pinned up by the door: {designs}. “council plot 1” asks for a plot to put the first on.", map[string]string{"designs": strings.Join(list, "; ")})), nil
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n < 1 || n > len(designs) {
		return refuse("fail-build-which", "Ask by a drawing's number, such as “council plot 1”.")
	}
	c := b.Council.clone()
	c.Builds = slices.DeleteFunc(c.Builds, func(y Build) bool { return y.Asker == id })
	at := free[seededSample(b.Seed, "build/plot/"+id, uint64(b.now))%uint64(len(free))]
	if c.Wants == id {
		c.Wants = "" // They've asked (building_own.go).
	}
	c.Builds = append(c.Builds, Build{Asker: id, Door: at.door, Plan: designs[n-1], Asked: townDay(b.now)})
	return b.councilEffect(id, nil, c, b.fillPhrase("build-asked", "You ask for {place}, to put up {design}. The clerk writes it down for the next meeting.",
		map[string]string{"place": b.plotWords(at.door), "design": b.planWords(designs[n-1])})), nil
}

// plotMatter is the longest-standing ask for a plot, for a meeting.
func (b *Town) plotMatter() (CouncilMatter, bool) {
	if !b.builds() || b.Council == nil {
		return CouncilMatter{}, false
	}
	for _, x := range b.Council.Builds {
		if x.Given == 0 && x.Refused == 0 && !b.Entities[x.Asker].Dead {
			return CouncilMatter{Kind: "plot", Subject: x.Asker}, true
		}
	}
	return CouncilMatter{}, false
}

func (b *Town) plotMatterWords(id string) string {
	who := "you"
	if id != b.playerID() {
		who = b.theName(id)
	}
	vars := map[string]string{"name": who, "design": "a house", "place": ""}
	if x := b.buildOf(id); x != nil {
		vars["design"], vars["place"] = b.planWords(x.Plan), b.plotWords(x.Door)
	}
	return b.fillPhrase("build-raise", "a plot for {name} at {place}, for {design}", vars)
}

// plotLean is how somebody leans on giving a plot: by who's asking, whether
// they need it, and how many are left.
func (b *Town) plotLean(id, asker string) int {
	e := b.Entities[id]
	lean := 1 + (e.Warm-5)/3 + min(2, max(-2, e.Affection[asker]/2))
	if b.distrusts(id, asker) {
		lean -= 3
	}
	switch h := b.homeOf(asker); {
	case h == nil || h.Host != "":
		lean += 3 // Nowhere of their own.
	case len(h.household()) > 2:
		lean += 2
	case len(h.household()) == 1:
		lean--
	}
	if len(b.freePlots()) < plotsKept {
		lean -= 2
	}
	return lean
}

// plotVoted is what the meeting hears of it.
func (b *Town) plotVoted(asker string, passed bool) string {
	vars := map[string]string{"name": b.theName(asker), "place": ""}
	if x := b.buildOf(asker); x != nil {
		vars["place"] = b.plotWords(x.Door)
	}
	switch {
	case !passed && asker == b.playerID():
		return b.phrase("fail-build-again", "They've only just said no. Ask again another day.")
	case !passed:
		return b.fillPhrase("build-lost", "There'll be no plot for {name} this time. They can ask again.", vars)
	case asker == b.playerID():
		return b.fillPhrase("build-given", "{place} is yours to build on.", vars)
	}
	return b.fillPhrase("build-carried", "{place} is {name}'s to build on.", vars)
}

// plotDecided keeps what the meeting settled.
func plotDecided(c *Council, asker string, passed bool, day int64) {
	for i := range c.Builds {
		if x := &c.Builds[i]; x.Asker == asker {
			if passed {
				x.Given = day
			} else {
				x.Refused = day
			}
		}
	}
}

func (b *Town) validBuilds() bool {
	if b.Council == nil {
		return true
	}
	seen, at := map[string]bool{}, map[CellPosition]bool{}
	for _, x := range b.Council.Builds {
		if seen[x.Asker] || at[x.Door] && x.Refused == 0 || b.Entities[x.Asker].Kind != Actor || x.Asked < 0 || x.Given < 0 || x.Refused < 0 || x.Goes < 0 || x.Loads < 0 || x.Loads > mostLoads+siteHandsMost || len(x.Coming) > siteHandsMost || x.Day < 0 || x.Fed < 0 || x.Last < 0 || x.Flaws < 0 || x.Flaws > x.Goes || x.Asking < 0 || x.Given == 0 && x.Goes+x.Loads > 0 || (x.Done > 0) != x.finished() || len(x.Fitted) > 0 && !x.finished() || len(x.lacks())+len(x.Fitted) != len(fittings) ||
			x.Plan.Rooms < fewestRooms || x.Plan.Rooms > mostRoom || x.Plan.Taller < 0 || x.Plan.Taller > 0 && x.Plan.floors() > b.highestHouse() || x.Plan.Inside != "" && !x.Plan.validInside(x.Plan.Inside) || b.materialByID(x.Plan.Walls) == nil {
			return false
		}
		seen[x.Asker] = true
		if x.Refused == 0 {
			at[x.Door] = true
		}
	}
	return true
}

// BuildingVisit describes the public hall schedule and the observer's own
// application. A meeting date isn't a promise that a plot will be heard.
type BuildingVisit struct {
	Hall                                                     string
	Opens, Closes                                            int64
	Open, OpensAgain, Inside, Pending, RefusedToday, Granted bool
	Meeting                                                  TownDate
	Starts                                                   int64
	Designs                                                  map[string]string
}

func (b Town) BuildingVisit(scene Scene) BuildingVisit {
	b.now = scene.Tick() + 1 // Same minute as AvailableActionsAt.
	id, h := scene.ObserverID, b.hall()
	if !b.builds() || h == nil || b.isChild(id) || b.Entities[id].Dead {
		return BuildingVisit{}
	}
	k := b.kindOf(h)
	v := BuildingVisit{Hall: b.Council.Hall, Opens: int64(k.Opens * 60), Closes: int64(k.Closes * 60),
		Inside: b.atHall(id), Open: b.openAt(h, b.now)}
	v.OpensAgain = b.openAt(h, b.now+(v.Opens-b.ClockMinute(b.now)+minutesPerDay)%minutesPerDay)
	if v.Inside {
		v.Designs = b.PlotDesigns(id)
	}
	if x := b.buildOf(id); x != nil {
		v.Pending = x.Refused == 0 && x.Given == 0
		v.RefusedToday = x.Refused == townDay(b.now)
		v.Granted = x.Given != 0
	}
	if v.Pending {
		v.Starts = int64(b.number(councilStart))
		today := townDay(b.now)
		for day := today; day <= today+2*weekLength; day++ { // Councils meet weekly or fortnightly.
			if b.meetingDay(day) && (day != today || b.ClockMinute(b.now) < v.Starts+councilMeetingLength) {
				v.Meeting = b.calendarDay(day - 1)
				break
			}
		}
	}
	return v
}
