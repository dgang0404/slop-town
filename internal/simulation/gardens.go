// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const ActionGarden ActionKind = "garden"
const gardenFail = "That is not something you can do in your garden just now."

// Each grower has a small patch at home. Growth accrues only while watered
// and clear of weeds, even when the grower is away from the house.
type HomeGarden struct {
	Spare                        string `json:",omitempty"`
	Crop                         string
	Sown, Watered, Growth, Ready int64
	Weeds, Weeded, Rain          bool
	Picked                       string
}

var gardenIDs = []string{"garden-crops", "garden-cress", "garden-parsley", "garden-radish", "garden-lettuce", "garden-box", "garden-yard", "garden-sow", "garden-water", "garden-weed", "garden-wet", "garden-dry", "garden-weedy", "garden-small", "garden-seeds", "garden-ripe", "garden-pick", "garden-slow", "garden-wait", "garden-fail", "garden-watch", "garden-watch-pick"}

func (b *Town) crops() []string {
	return slices.Concat(strings.Fields(b.phraseBody("garden-crops", "")), b.flowers(), b.herbs())
}
func (b *Town) cropData(crop string, tick int64) (string, bool) {
	seasons, yield, _ := strings.Cut(b.phraseBody("garden-"+crop, ""), "|")
	day, _ := minuteClockDay(tick)
	return yield, slices.Contains(strings.Fields(seasons), calendarDay(day).Season)
}
func (b *Town) drySoil(id string, g HomeGarden, tick int64) bool {
	return tick-g.Watered >= b.minutesOf(id, seededNumber{"soil dries", 6 * 60, 14 * 60})
}

func (b *Town) growAtHome(id string, e SpatialEntity, tick int64) {
	if e.Garden == nil || e.Garden.Crop == "" {
		return
	}
	g := *e.Garden
	if g.Growth >= g.Ready {
		return
	}
	if b.drySoil(id, g, tick) && b.weatherAt(tick) == "rain" {
		g.Watered, g.Rain = tick, true
	}
	if !g.Weeded && g.Growth >= g.Ready/2 {
		g.Weeds = true
	}
	if !g.Weeds && !b.drySoil(id, g, tick) {
		if _, season := b.cropData(g.Crop, tick); season {
			g.Growth++
		}
	}
	if g != *e.Garden {
		e.Garden = &g
		b.Entities[id] = e
	}
}

func (b *Town) gardenOptions(id string) []string {
	e := b.Entities[id]
	if b.homeOf(id) == nil || b.homeAt(e.Placement.Cell) != b.homeOf(id) {
		return nil
	}
	if e.Garden == nil || e.Garden.Crop == "" {
		var moves []string
		for _, crop := range b.crops() {
			if yield, season := b.cropData(crop, b.now); season && yield != "" {
				moves = append(moves, "sow "+crop)
			}
		}
		return moves
	}
	g := *e.Garden
	moves := []string{"check"}
	_, season := b.cropData(g.Crop, b.now)
	if g.Growth >= g.Ready && season {
		return append(moves, "pick", "tend")
	}
	if g.Weeds {
		moves = append(moves, "weed")
	}
	if b.drySoil(id, g, b.now) {
		moves = append(moves, "water")
	}
	if len(moves) > 1 {
		moves = append(moves, "tend")
	}
	return moves
}
func (b *Town) gardenLine(id, key, crop string) string {
	plot := "garden-box"
	if h := b.homeOf(id); h != nil && h.Kind == houseHome {
		plot = "garden-yard"
	}
	yield, _ := b.cropData(crop, b.now)
	return b.lineAt("garden-"+key, "", map[string]string{"plot": b.phrase(plot, ""), "crop": crop, "yield": yield}, wordMoment{person: id, key: crop, tick: b.now})
}

func (b *Town) gardenAction(id, move string) (spatialEffect, *actionFailure) {
	options := b.gardenOptions(id)
	if !slices.Contains(options, move) {
		return spatialEffect{}, b.actionUnavailable("garden-fail", gardenFail)
	}
	e := b.Entities[id]
	var g HomeGarden
	if e.Garden != nil {
		g = *e.Garden
	}
	if move == "tend" {
		move = options[1]
		if !b.check("garden/tend/"+id, uint64(b.now), b.numberOf(id, seededNumber{"garden care", 8, 14}), modifier(e.Careful), modifier(e.Coordination), b.BodyModifier(id, b.now)) {
			move = "slow"
		}
	}
	key := move
	if crop, sow := strings.CutPrefix(move, "sow "); sow {
		g = HomeGarden{Crop: crop, Sown: b.now, Watered: b.now, Ready: b.minutesOf(id+"/"+crop, seededNumber{"garden ready", 12 * 60, 30 * 60}), Picked: g.Picked, Spare: g.Spare}
		if h := b.homeOf(id); h != nil && b.hasExtra(h.Door, extraShed) {
			g.Ready -= g.Ready / shedSooner // building_extras.go
		}
		key = "sow"
	}
	crop := g.Crop
	payload := EventPayload{Body: crop}
	kind := "garden_tended"
	switch move {
	case "check":
		kind = "garden_checked"
		_, season := b.cropData(crop, b.now)
		switch {
		case !season:
			key = "wait"
		case g.Growth >= g.Ready:
			key = "ripe"
		case g.Weeds:
			key = "weedy"
		case b.drySoil(id, g, b.now):
			key = "dry"
		case g.Rain:
			key = "wet"
		case g.Growth >= g.Ready/4:
			key = "small"
		default:
			key = "seeds"
		}
	case "water":
		g.Watered, g.Rain = b.now, false
	case "weed":
		g.Weeds, g.Weeded = false, true
	case "pick":
		yield, _ := b.cropData(crop, b.now)
		if fail := b.canCarry(id, SpatialEntity{Kind: Item, Name: yield, Portable: true, Food: !b.planted(yield)}, true); fail != nil {
			return spatialEffect{}, fail
		}
		kind = "garden_picked"
		payload.ItemID = fmt.Sprintf("%s/garden-%s-%d", url.PathEscape(b.WorldID), url.PathEscape(id), g.Sown)
		g = HomeGarden{Picked: payload.ItemID, Spare: g.Spare}
		if b.planted(yield) {
			g.Spare = crop
		}
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
	}
	if kind != "garden_checked" {
		e.HandsDirty = b.now + 1               // washing.go
		b.soiled(&e, soiledByEarth, soilOfDay) // laundry.go
	}
	e.Garden = &g
	return spatialEffect{kind: kind, entityID: id, entity: e, payload: payload, message: b.gardenLine(id, key, crop)}, nil
}

func (b *Town) gardenTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if seededSample(b.Seed, "garden/when/"+id, uint64(tick))%uint64(b.numberOf(id, seededNumber{"garden free", 35, 85})) != 0 || b.onShift(id) || b.grieving(id) || b.residentBusy(id, tick) || b.gameOf(id) != "" || e.needsToilet(tick) || b.exhausted(e) {
		return spatialEffect{}, false
	}
	if e.Garden != nil && e.Garden.Picked != "" {
		item := e.Garden.Picked
		if b.Entities[item].Placement.HolderID == id && b.check("garden/share/"+id, uint64(townDay(tick)), b.numberOf(id, seededNumber{"garden share", 7, 14}), modifier(e.Warm)) {
			if other := b.petCompany(id); other != "" {
				if effect, failure := b.give(id, e, item, other); failure == nil {
					return effect, true
				}
			}
		}
	}
	moves := b.gardenOptions(id)
	if len(moves) == 0 {
		return spatialEffect{}, false
	}
	move := "tend"
	if strings.HasPrefix(moves[0], "sow ") {
		if !b.check("garden/interest/"+id, uint64(townDay(tick)), b.numberOf(id, seededNumber{"garden interest", 12, 18}), modifier(e.Careful), modifier(e.Curious), b.BodyModifier(id, tick)) {
			return spatialEffect{}, false
		}
		move = moves[seededSample(b.Seed, "garden/crop/"+id, uint64(townDay(tick)))%uint64(len(moves))]
	} else if !slices.Contains(moves, move) {
		return spatialEffect{}, false
	}
	return act(Proposal{Action: ActionGarden, Args: ActionArgs{Body: move}}), true
}

func (b *Town) validGarden(id string, e SpatialEntity) error {
	g := e.Garden
	if g == nil {
		return nil
	}
	if e.Kind != Actor || g.Sown < 0 || g.Watered < g.Sown || g.Growth < 0 || g.Growth > g.Ready || g.Crop != "" && (!slices.Contains(b.crops(), g.Crop) || g.Ready <= 0) || g.Picked != "" && !b.Entities[g.Picked].Food && !b.planted(b.Entities[g.Picked].Name) {
		return fmt.Errorf("invalid garden for %s", id)
	}
	return nil
}
func (b *Town) gardenWitness(id string, e Event) string {
	if id == e.ActorID || e.Kind != "garden_tended" && e.Kind != "garden_picked" {
		return ""
	}
	sight, err := b.sightOf(e.Scope, id)
	if err != nil || !sight.hasTarget(e.ActorID) {
		return ""
	}
	key := "watch"
	if e.Kind == "garden_picked" {
		key = "watch-pick"
	}
	return b.gardenLine(e.ActorID, key, e.Payload.Body)
}
