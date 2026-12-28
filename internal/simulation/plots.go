// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// A plot of your own at the allotments, the second piece
// (docs/plans/growing.md; owner, 25 December 2026: "farms on the trail,
// plots in town"). Anyone, player or townsperson, can take one of the
// numbered plots while there's one free, sow what's in season from the
// town's own real crops (crops.go), water and weed it, and pick it when its
// harvest comes round. It works as a garden at home does (gardens.go), but
// the crops keep to their real seasons: peas sown in spring are picked in
// summer, and one left past its harvest goes over.
//
// The greenhouse has benches, taken and tended the same way, one a person
// besides a plot. Under glass any of those crops can be sown at any time of
// year and is picked as soon as it's grown. No rain gets in, and the warm
// soil dries sooner. In a colony it's the hydroponics bay.

const (
	ActionPlot ActionKind = "plot"
	plotFail              = "That isn't something you can do on a plot just now."
)

// AllotmentPlot is someone's plot: its number, and what's growing.
type AllotmentPlot struct {
	Number int
	HomeGarden
	Glass bool `json:",omitempty"` // A bench in the greenhouse.
	Left  int  `json:",omitempty"` // Bags still to pick, once picking has begun.
}

// Seeded: each draws its own (seeded_number.go).
var (
	plotCount     = seededNumber{"plots", 10, 18}                                    // How many plots the allotments have.
	benchCount    = seededNumber{"greenhouse benches", 6, 12}                        // And how many benches the greenhouse has.
	benchDries    = seededNumber{"bench dries", 14 * 60, 28 * 60}                    // Under glass the soil wants water sooner.
	glassKeen     = seededNumber{"glass keen", 25, 40}                               // In a hundred keen on growing: those who take to the greenhouse.
	plotReady     = seededNumber{"plot ready", 2 * minutesPerDay, 4 * minutesPerDay} // Minutes of growing, watered and weeded, before a crop can be picked.
	plotDries     = seededNumber{"plot dries", 24 * 60, 48 * 60}                     // Minutes until open ground wants water again.
	plotBags      = seededNumber{"plot bags", 2, 4}                                  // Bags from one sowing.
	plotCare      = seededNumber{"plot care", 8, 14}                                 // To see to a plot without harm.
	plotKeen      = seededNumber{"plot keen", 13, 18}                                // To be someone who'd keep a plot at all.
	plotGoes      = seededNumber{"plot goes", 9, 15}                                 // To go along on a free day.
	plotStay      = seededNumber{"plot stay", 60, 150}                               // Minutes there and on the way.
	plotJobEvery  = seededNumber{"plot job every", 6, 14}                            // Minutes between one job and the next.
	plotSetOff    = seededNumber{"plot sets off", 9 * 60, 16 * 60}                   // The minute of the day they go.
	plotShareOnes = seededNumber{"plot share", 7, 14}                                // To give a bag away.
)

var plotPhraseIDs = []string{"plot-take", "plot-give-up", "plot-sow", "plot-water", "plot-weed", "plot-pick", "plot-pick-last", "plot-clear", "plot-slow", "plot-rest", "plot-wet", "plot-dry", "plot-weedy", "plot-seeds", "plot-small", "plot-grown", "plot-ripe", "plot-over", "plot-fail", "plot-where", "plot-can-sow", "plot-bag", "plot-watch", "plot-watch-pick", "plot-beds", "bench-take", "bench-give-up", "bench-rest", "bench-beds", "bench-pick-last", "bench-watch", "hydro-sow", "hydro-water", "hydro-dry", "hydro-seeds"}

// ownPlotAt is whether someone is at the allotments or in the greenhouse,
// and whether it's the greenhouse.
func (b *Town) ownPlotAt(id string) (glass, ok bool) {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	if bz == nil {
		return false, false
	}
	return bz.Kind == greenhouseKind, ownPlotKind(bz.Kind)
}

// ownPlotPlace is the town's allotments or greenhouse, or nil.
func (b *Town) ownPlotPlace(glass bool) *Business {
	kind := allotmentsKind
	if glass {
		kind = greenhouseKind
	}
	for i := range b.Businesses {
		if b.Businesses[i].Kind == kind {
			return &b.Businesses[i]
		}
	}
	return nil
}

// ownPlot is someone's plot, or their bench under glass; nil without one.
func (e SpatialEntity) ownPlot(glass bool) *AllotmentPlot {
	if glass {
		return e.Bench
	}
	return e.Plot
}

func (e *SpatialEntity) keepPlot(glass bool, p *AllotmentPlot) {
	if glass {
		e.Bench = p
	} else {
		e.Plot = p
	}
}

// plotsIn is how many plots, or benches, the town has.
func (b *Town) plotsIn(glass bool) int {
	if glass {
		return b.number(benchCount)
	}
	return b.number(plotCount)
}

// plotCrops are the town's crops people grow on a plot: roots, vegetables
// and soft fruit. Grain wants a field, and trees and vines years.
func (b *Town) plotCrops() []TownCrop {
	return slices.DeleteFunc(slices.Clone(b.Crops), func(c TownCrop) bool {
		return !slices.Contains([]string{"root", "vegetable", "soft-fruit"}, c.Kind)
	})
}

func (b *Town) plotCrop(id string) (TownCrop, bool) {
	crops := b.plotCrops()
	i := slices.IndexFunc(crops, func(c TownCrop) bool { return c.ID == id })
	if i < 0 {
		return TownCrop{}, false
	}
	return crops[i], true
}

func (b *Town) plotSeason(tick int64) int64 { return (townDay(tick) - 1) / daysPerSeason }

// harvestOf is the first and last season, counted from the town's first, a
// crop sown on this tick is picked in.
func (b *Town) harvestOf(c TownCrop, sown int64) (first, last int64) {
	in := func(s int64) bool {
		return slices.Contains(strings.Fields(c.Harvest), calendarDay(s*daysPerSeason).Season)
	}
	first = b.plotSeason(sown)
	for range 4 {
		if in(first) {
			break
		}
		first++
	}
	last = first
	for in(last+1) && last < first+3 {
		last++
	}
	return first, last
}

// plotStage is how a plot's crop stands: growing, grown (but before its
// harvest), ripe, or over.
func (b *Town) plotStage(p AllotmentPlot, tick int64) string {
	if p.Glass { // No seasons under glass, but nothing stands for ever.
		switch {
		case b.plotSeason(tick) > b.plotSeason(p.Sown)+2:
			return "over"
		case p.Growth < p.Ready:
			return "growing"
		}
		return "ripe"
	}
	c, _ := b.plotCrop(p.Crop)
	first, last := b.harvestOf(c, p.Sown)
	switch now := b.plotSeason(tick); {
	case now > last:
		return "over"
	case p.Growth < p.Ready:
		return "growing"
	case now < first:
		return "grown"
	}
	return "ripe"
}

func (b *Town) plotDry(id string, p AllotmentPlot, tick int64) bool {
	if p.Glass {
		return tick-p.Watered >= b.minutesOf(id, benchDries)
	}
	return tick-p.Watered >= b.minutesOf(id, plotDries)
}

// growOnPlot is a minute on someone's plot and bench. Growth stops while the
// ground is dry or weeds crowd it, and rain waters a plot.
func (b *Town) growOnPlot(id string, e SpatialEntity, tick int64) {
	changed := false
	for _, glass := range []bool{false, true} {
		own := e.ownPlot(glass)
		if own == nil || own.Crop == "" || own.Growth >= own.Ready {
			continue
		}
		p := *own
		if !glass && b.plotDry(id, p, tick) && b.weatherAt(tick) == "rain" {
			p.Watered, p.Rain = tick, true
		}
		if !p.Weeded && p.Growth >= p.Ready/2 {
			p.Weeds = true
		}
		if !p.Weeds && !b.plotDry(id, p, tick) {
			p.Growth++
		}
		if p != *own {
			e.keepPlot(glass, &p)
			changed = true
		}
	}
	if changed {
		b.Entities[id] = e
	}
}

// freePlot is the lowest-numbered plot nobody has, or 0.
func (b *Town) freePlot(glass bool) int {
	taken := map[int]bool{}
	for _, e := range b.Entities {
		if p := e.ownPlot(glass); p != nil && !e.Dead {
			taken[p.Number] = true
		}
	}
	for n := 1; n <= b.plotsIn(glass); n++ {
		if !taken[n] {
			return n
		}
	}
	return 0
}

// plotOptions are what someone can do on a plot now, and what they could
// enter in the allotment show while it's on (allotment_show.go).
func (b *Town) plotOptions(id string) []string {
	return slices.Concat(b.plotJobs(id), b.showOptions(id), b.swapOptions(id)) // plot_swaps.go
}

// plotJobs are what someone can do on a plot now, the most pressing job
// first after a look.
func (b *Town) plotJobs(id string) []string {
	glass, there := b.ownPlotAt(id)
	if !there || b.isChild(id) || len(b.plotCrops()) == 0 {
		return nil
	}
	e := b.Entities[id]
	if e.ownPlot(glass) == nil {
		if b.freePlot(glass) == 0 {
			return nil
		}
		return []string{"take"}
	}
	p, moves := *e.ownPlot(glass), []string{"check"}
	if p.Crop == "" {
		season := calendarDay(townDay(b.now) - 1).Season
		for _, c := range b.plotCrops() {
			if glass || c.Sown == season {
				moves = append(moves, "sow "+c.Name)
			}
		}
		return append(moves, "give up")
	}
	switch b.plotStage(p, b.now) {
	case "over":
		return append(moves, "clear", "tend")
	case "ripe":
		return append(moves, "pick", "tend")
	case "growing":
		if p.Weeds {
			moves = append(moves, "weed")
		}
		if b.plotDry(id, p, b.now) {
			moves = append(moves, "water")
		}
		if len(moves) > 1 {
			moves = append(moves, "tend")
		}
	}
	return moves
}

func (b *Town) plotLine(id, key string, p AllotmentPlot, c TownCrop) string {
	if own, line := "bench-"+key, "plot-"+key; p.Glass && slices.Contains(plotPhraseIDs, own) {
		key = own
	} else if own = "hydro-" + key; p.Glass && b.Setting == "colony" && slices.Contains(plotPhraseIDs, own) {
		key = own // Trays and pipes, not soil.
	} else {
		key = line
	}
	rest := ""
	if c.ID != "" && key == "plot-grown" {
		first, _ := b.harvestOf(c, p.Sown)
		rest = calendarDay(first * daysPerSeason).Season
	}
	return b.lineAt(key, "", map[string]string{"number": fmt.Sprint(p.Number), "crop": c.cropName(), "bag": b.plotBag(c), "season": rest}, wordMoment{person: id, key: c.ID, tick: b.now})
}

// plotBag is a picking as it's carried: a bag of Nantes carrots.
func (b *Town) plotBag(c TownCrop) string {
	return b.fillPhrase("plot-bag", "bag of {crop}", map[string]string{"crop": c.cropName()})
}

// plotRefusal says why something can't be done on a plot: the wrong place,
// or not what can be sown there now.
func (b *Town) plotRefusal(id, move string, options []string) string {
	if _, there := b.ownPlotAt(id); !there && b.ownPlotPlace(false) != nil {
		return b.phrase("plot-where", plotFail)
	}
	if strings.HasPrefix(move, "enter") {
		return b.phrase("plot-show-fail", plotFail)
	}
	if strings.HasPrefix(move, "sow") {
		var crops []string
		for _, o := range options {
			if crop, ok := strings.CutPrefix(o, "sow "); ok {
				crops = append(crops, crop)
			}
		}
		if len(crops) > 0 {
			return b.fillPhrase("plot-can-sow", plotFail, map[string]string{"crops": listWords(crops)})
		}
	}
	return b.phrase("plot-fail", plotFail)
}

func (b *Town) plotAction(id, move string) (spatialEffect, *actionFailure) {
	options := b.plotOptions(id)
	if i := slices.IndexFunc(options, func(o string) bool { return strings.EqualFold(o, move) }); i >= 0 {
		move = options[i] // Typed in small letters, names and all.
	}
	if !slices.Contains(options, move) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.plotRefusal(id, move, options)}
	}
	if name, ok := strings.CutPrefix(move, "enter "); ok {
		return b.enterShow(id, name), nil
	}
	if strings.HasPrefix(move, "swap ") {
		return b.swapAction(id, move), nil
	}
	e := b.Entities[id]
	glass, _ := b.ownPlotAt(id)
	p := AllotmentPlot{Glass: glass}
	if own := e.ownPlot(glass); own != nil {
		p = *own
	}
	if move == "tend" {
		move = options[1]
		if move != "clear" && !b.check("plot/tend/"+id, uint64(b.now), b.numberOf(id, plotCare), modifier(e.Careful), modifier(e.Coordination), b.BodyModifier(id, b.now)) {
			move = "slow"
		}
	}
	key, kind := move, "plot_tended"
	c, _ := b.plotCrop(p.Crop)
	payload := EventPayload{}
	switch {
	case move == "take":
		p, kind = AllotmentPlot{Number: b.freePlot(glass), Glass: glass}, "plot_taken"
	case move == "give up":
		key, kind = "give-up", "plot_given_up"
	case strings.HasPrefix(move, "sow "):
		crops := b.plotCrops()
		c = crops[slices.IndexFunc(crops, func(c TownCrop) bool { return "sow "+c.Name == move })]
		key = "sow"
		p.HomeGarden = HomeGarden{Crop: c.ID, Sown: b.now, Watered: b.now, Ready: b.minutesOf(id+"/"+c.ID, plotReady), Picked: p.Picked}
		p.Left = 0
	case move == "check":
		kind = "plot_checked"
		switch stage := ""; {
		case p.Crop == "":
			key = "rest"
		default:
			stage = b.plotStage(p, b.now)
			switch {
			case stage != "growing":
				key = stage
			case p.Weeds:
				key = "weedy"
			case b.plotDry(id, p, b.now):
				key = "dry"
			case p.Rain:
				key = "wet"
			case p.Growth >= p.Ready/4:
				key = "small"
			default:
				key = "seeds"
			}
		}
	case move == "water":
		p.Watered, p.Rain = b.now, false
	case move == "weed":
		p.Weeds, p.Weeded = false, true
	case move == "clear":
		p.HomeGarden, p.Left = HomeGarden{Picked: p.Picked}, 0
	case move == "pick":
		if fail := b.canCarry(id, SpatialEntity{Kind: Item, Name: b.plotBag(c), Portable: true, Food: true}, true); fail != nil {
			return spatialEffect{}, fail
		}
		if p.Left == 0 {
			p.Left = b.numberOf(fmt.Sprintf("%s/%s/%d", id, c.ID, p.Sown), plotBags)
		}
		kind = "plot_picked"
		e.Shopping = id != b.playerID() // A townsperson's goes in the larder once home (shop_needs.go).
		payload.ItemID = fmt.Sprintf("%s/%s-%s-%d-%d", url.PathEscape(b.WorldID), map[bool]string{false: "plot", true: "bench"}[glass], url.PathEscape(id), p.Sown, p.Left)
		p.Picked = payload.ItemID
		if p.Left--; p.Left == 0 {
			key, p.HomeGarden = "pick-last", HomeGarden{Picked: p.Picked}
		}
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
	}
	payload.Body = c.ID
	message := b.plotLine(id, key, p, c)
	if kind == "plot_tended" || kind == "plot_picked" {
		e.HandsDirty = b.now + 1               // washing.go
		b.soiled(&e, soiledByEarth, soilOfDay) // laundry.go
	}
	e.keepPlot(glass, &p)
	if move == "give up" {
		e.keepPlot(glass, nil)
	}
	return spatialEffect{kind: kind, entityID: id, entity: e, payload: payload, message: message}, nil
}

// keepsPlot is whether a townsperson is one to keep a plot: a grown-up, by
// their nature.
func (b *Town) keepsPlot(id string) bool {
	e := b.Entities[id]
	return b.isTownsfolk(id) && !b.isChild(id) && b.check("plot/keen/"+id, 0, b.numberOf(id, plotKeen), modifier(e.Careful), modifier(e.Curious))
}

// underGlass is whether someone who'd keep a plot takes to the greenhouse
// instead of the allotments.
func (b *Town) underGlass(id string) bool {
	return b.ownPlotPlace(true) != nil && seededSample(b.Seed, "plot/glass/"+id, 0)%100 < uint64(b.number(glassKeen))
}

// plotTurn takes a keen townsperson to the allotments, or the greenhouse, for a while on a free
// day, to do what their plot needs.
func (b *Town) plotTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day, minute := townDay(tick), b.ClockMinute(tick)
	if e.PlotUntil == 0 {
		if minute != int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), plotSetOff)) || b.worksShifts(id) && !b.offWork(id, day) {
			return spatialEffect{}, false
		}
		glass := b.underGlass(id)
		bz := b.ownPlotPlace(glass)
		if bz == nil || !b.shopOpen(bz, tick) || b.homeAt(e.Placement.Cell) != b.homeOf(id) || b.onShift(id) || b.residentBusy(id, tick) || b.gameOf(id) != "" ||
			b.grieving(id) || b.exhausted(e) || e.needsToilet(tick) || e.Hungry || !b.keepsPlot(id) || e.ownPlot(glass) == nil && b.freePlot(glass) == 0 ||
			!b.check("plot/goes/"+id, uint64(day), b.numberOf(id, plotGoes), modifier(e.Careful), b.BodyModifier(id, tick)) {
			return spatialEffect{}, false
		}
		e.PlotUntil = tick + b.minutesOf(fmt.Sprintf("%s/%d", id, day), plotStay)
		b.Entities[id] = e
	}
	glass := b.underGlass(id)
	bz := b.ownPlotPlace(glass)
	at, there := b.ownPlotAt(id)
	there = there && at == glass
	if bz == nil || tick >= e.PlotUntil || !b.shopOpen(bz, tick) || b.exhausted(e) || e.needsToilet(tick) {
		e.PlotUntil = 0 // Done for the day.
		b.Entities[id] = e
		if !there {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoOut}), true
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	if !there {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}}), true
	}
	if seededSample(b.Seed, "plot/job/"+id, uint64(tick))%uint64(b.numberOf(id, plotJobEvery)) != 0 {
		return spatialEffect{}, true // A breather, or a word over the fence.
	}
	if effect, ok := b.sharePicking(id, e, e.ownPlot(glass), tick); ok {
		return effect, true
	}
	if effect, ok := b.suggestSwap(id, e, tick, act); ok {
		return effect, true
	}
	moves := b.plotOptions(id)
	var sow []string
	for _, m := range moves {
		if strings.HasPrefix(m, "sow ") {
			sow = append(sow, m)
		}
	}
	switch {
	case slices.Contains(moves, "take"):
		return act(Proposal{Action: ActionPlot, Args: ActionArgs{Body: "take"}}), true
	case len(sow) > 0:
		return act(Proposal{Action: ActionPlot, Args: ActionArgs{Body: sow[seededSample(b.Seed, "plot/crop/"+id, uint64(day))%uint64(len(sow))]}}), true
	case slices.Contains(moves, "pick") && b.canCarry(id, SpatialEntity{Kind: Item, Name: "bag", Portable: true}, true) != nil:
		return spatialEffect{}, true // Their hands are full: the rest another day.
	case slices.Contains(moves, "tend"):
		return act(Proposal{Action: ActionPlot, Args: ActionArgs{Body: "tend"}}), true
	}
	return spatialEffect{}, true
}

// sharePicking gives someone there a bag of what was just picked, by nature.
func (b *Town) sharePicking(id string, e SpatialEntity, p *AllotmentPlot, tick int64) (spatialEffect, bool) {
	if p == nil || p.Picked == "" || b.Entities[p.Picked].Placement.HolderID != id ||
		!b.check("plot/share/"+id, uint64(townDay(tick)), b.numberOf(id, plotShareOnes), modifier(e.Warm)) {
		return spatialEffect{}, false
	}
	other := b.petCompany(id)
	if other == "" {
		return spatialEffect{}, false
	}
	effect, failure := b.give(id, e, p.Picked, other)
	return effect, failure == nil
}

// plotBeds is what's growing on the plots as anyone there sees it: up to
// three of the crops, the seed picking which each day. "" with nothing in.
func (b *Town) plotBeds(tick int64, glass bool) string {
	seen := map[string]bool{}
	for _, e := range b.Entities {
		if p := e.ownPlot(glass); p != nil && !e.Dead && p.Crop != "" {
			seen[p.Crop] = true
		}
	}
	var names []string
	for _, c := range b.plotCrops() {
		if seen[c.ID] {
			names = append(names, c.cropName())
		}
	}
	if len(names) == 0 {
		return ""
	}
	at := int(seededSample(b.Seed, "plot/beds", uint64(townDay(tick))) % uint64(len(names)))
	names = append(slices.Clone(names[at:]), names[:at]...)
	line := "plot-beds"
	if glass {
		line = "bench-beds"
	}
	return b.fillPhrase(line, "", map[string]string{"crops": listWords(names[:min(3, len(names))])})
}

func (b *Town) plotWitness(id string, e Event) string {
	if id == e.ActorID || e.Kind != "plot_tended" && e.Kind != "plot_picked" {
		return ""
	}
	sight, err := b.sightOf(e.Scope, id)
	if err != nil || !sight.hasTarget(e.ActorID) {
		return ""
	}
	key := "watch"
	if e.Kind == "plot_picked" {
		key = "watch-pick"
	}
	c, ok := b.plotCrop(e.Payload.Body)
	if !ok {
		return ""
	}
	glass, _ := b.ownPlotAt(e.ActorID)
	return b.plotLine(e.ActorID, key, AllotmentPlot{Glass: glass}, c)
}

func (b *Town) validPlot(id string, e SpatialEntity) error {
	if e.PlotUntil < 0 || e.PlotUntil > 0 && !b.townsperson(id) {
		return fmt.Errorf("invalid allotment visit for %s", id)
	}
	for _, glass := range []bool{false, true} {
		own := e.ownPlot(glass)
		if own == nil {
			continue
		}
		p := *own
		_, ok := b.plotCrop(p.Crop)
		if e.Kind != Actor || p.Glass != glass || p.Number < 1 || p.Number > b.plotsIn(glass) || p.Left < 0 || p.Left > 0 && p.Crop == "" ||
			p.Crop != "" && (!ok || p.Ready <= 0) || p.Sown < 0 || p.Watered < p.Sown || p.Growth < 0 || p.Growth > p.Ready {
			return fmt.Errorf("invalid plot for %s", id)
		}
	}
	return nil
}
