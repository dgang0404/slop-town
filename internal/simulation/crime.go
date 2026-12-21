// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
)

// The crime (docs/plans/murder-mystery.md, step 4). On the evening the seed
// chose (mystery.go), the culprit and the victim take their turns by the
// ordinary rules, one step a minute:
//   - The victim. Out on the street, they step out of their front door for
//     some evening air and stroll to the far end of the street, away from the
//     corner, and linger there. At home, they stay in.
//   - The culprit fetches the weapon from home, then goes to the victim: along
//     the street, or knocking at the victim's door and being let in as a
//     neighbour (visit.go).
//   - Unseen. Within reach of the victim, they strike only if nobody else
//     close by (three squares, in the evening light) can see them. Struck, the victim dies; the harm is on the body and the
//     weapon's trace on the weapon, for anyone who examines them. The blow
//     makes a heavy thud that anyone close enough hears.
//   - Afterwards the culprit goes home and puts the weapon down there.
//   - If the evening runs out (23:00) before they can, the culprit takes the
//     weapon home and tries again the next evening.
//
// Whoever comes across the body finds it (body_found.go), and the next
// morning the mod's own “found” line tells the town. Nobody else is guided by any of this: witnesses see, hear
// and remember only what the rules let them.
const (
	crimeGivesUp = 23 * 60
	foundMinute  = 7 * 60 // When the night after the deed is over, for what the culprit does next.
	Thud         = PerceptionKind("thud")
	closeWatch   = 3 // In the evening the culprit minds only people this close.
)

// mysteryTurn is the victim's or the culprit's move this minute while the
// mystery is under way. handled reports whether it replaces their routine.
func (b *Town) mysteryTurn(scope Scope, id string, tick int64) (effect spatialEffect, handled bool) {
	m := b.Mystery
	if m == nil || (id != m.Victim && id != m.Culprit) || tick < m.Evening {
		return spatialEffect{}, false
	}
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		e, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return e
	}
	e := b.Entities[id]
	at := e.Placement.Cell
	holding := b.Entities[m.Weapon].Placement.HolderID == id
	ownHome := b.homeOf(id)
	late := b.ClockMinute(tick) >= crimeGivesUp || townDay(tick) > townDay(m.Evening)
	if id == m.Victim {
		switch {
		case m.Done || !e.aware():
			return spatialEffect{}, true
		case m.Place == PlaceHome && b.homeAt(at) != ownHome:
			if b.businessAt(at) != nil || b.atHome(at) {
				return act(Proposal{Action: ActionGoOut}), true
			}
			return act(Proposal{Action: ActionGoHome}), true
		case m.Place == PlaceStreet && !late && b.atHome(at):
			return act(Proposal{Action: ActionGoOut}), true // Some evening air.
		case m.Place == PlaceStreet && late && !b.atHome(at):
			return act(Proposal{Action: ActionGoHome}), true
		case m.Place == PlaceStreet && !late && at != b.streetEnd():
			// A quiet stroll to the far end of the street, away from the corner.
			if next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == b.streetEnd() }); ok {
				if effect, failure := b.walkTowards(id, e, next, dir, "", "", false); failure == nil {
					return effect, true
				}
			}
		}
		return spatialEffect{}, true
	}
	// The culprit.
	if e.HeldUntil > 0 {
		return spatialEffect{}, true // In the cell (arrest.go).
	}
	if effect, ok := b.ownUpTurn(id, e, act); ok {
		return effect, true // On their way to own up (mystery_law.go).
	}
	if len(m.Feared) > 0 && b.disposing(tick) && b.fearWayOf(id).disposal == fearAtOnce {
		return b.disposeTurn(scope, id, act), true
	}
	if b.confiding(tick) {
		return b.confideTurn(scope, id, act), true // Going to tell someone (confide.go).
	}
	if b.disposing(tick) {
		return b.disposeTurn(scope, id, act), true // Getting rid of the weapon (fear.go).
	}
	if m.Done && !holding {
		return spatialEffect{}, false // The deed done and the weapon put away, they go back to their life (talk_pause.go).
	}
	if m.Done || late {
		switch {
		case holding && b.homeAt(at) == ownHome:
			return act(Proposal{Action: ActionDrop, Args: ActionArgs{Target: m.Weapon}}), true
		case b.homeAt(at) != nil && b.homeAt(at) != ownHome:
			return act(Proposal{Action: ActionGoOut}), true
		case b.homeAt(at) == ownHome:
			if !m.Done {
				next := *m
				next.Evening += minutesPerDay // Try again tomorrow evening.
				b.Mystery = &next
			}
			return spatialEffect{}, true
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	victim := b.Entities[m.Victim]
	switch {
	case !holding && b.homeAt(at) == ownHome:
		if w, err := b.PositionOf(m.Weapon); err == nil && b.mealHabits() && !inReach(at, w) {
			// Over to it first: breakfast may have left them by the larder (meal_habits.go).
			return act(Proposal{Action: ActionApproach, Args: ActionArgs{Target: m.Weapon}}), true
		}
		return act(Proposal{Action: ActionTake, Args: ActionArgs{Target: m.Weapon}}), true
	case !holding:
		return act(Proposal{Action: ActionGoHome}), true
	case inReach(at, victim.Placement.Cell) && !victim.Dead && (m.Place == PlaceHome && b.homeAt(victim.Placement.Cell) == b.homeOf(m.Victim) || m.Place == PlaceStreet && victim.Placement.Cell == b.streetEnd()):
		if b.watched(scope, id, m.Victim) {
			return spatialEffect{}, true // Wait for a moment nobody sees.
		}
		return b.strike(id, m.Victim), true
	case b.homeAt(at) != nil && b.homeAt(at) != b.homeOf(m.Victim):
		return act(Proposal{Action: ActionGoOut}), true
	case b.homeAt(at) != nil && b.homeAt(victim.Placement.Cell) != b.homeAt(at):
		// Living with the victim, who has gone out: follow them (solvable.go).
		return act(Proposal{Action: ActionGoOut}), true
	case b.homeAt(at) != nil && b.mealHabits() && !inReach(at, victim.Placement.Cell):
		// In the victim's home but across the room: over to them (meal_habits.go).
		return act(Proposal{Action: ActionApproach, Args: ActionArgs{Target: m.Victim}}), true
	case b.homeAt(at) != nil:
		return spatialEffect{}, true // In the victim's home, beside them: wait.
	}
	// Out on the street: go to the victim, or to their door.
	door := b.homeOf(m.Victim)
	goal := door.Outside
	if m.Place == PlaceStreet {
		goal = victim.Placement.Cell
	}
	if at == door.Outside && m.Place == PlaceHome {
		return act(Proposal{Action: ActionKnock, Args: ActionArgs{Target: door.Door}}), true
	}
	if inReach(at, goal) && m.Place == PlaceStreet {
		return spatialEffect{}, true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == goal || m.Place == PlaceStreet && inReach(c, goal) })
	if !ok {
		return spatialEffect{}, true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// streetEnd is the far end of the street, where an evening stroll ends.
func (b *Town) streetEnd() CellPosition {
	return b.streetPlan(b.streetStations()).end() // street_plan.go
}

// watched reports whether anyone but the two of them, close enough to see
// clearly in the evening, can see the culprit.
func (b *Town) watched(scope Scope, culprit, victim string) bool {
	at := b.Entities[culprit].Placement.Cell
	for id, e := range b.Entities {
		if id == culprit || id == victim || !e.aware() || e.Placement.Cell.FloorID != at.FloorID || manhattanDistance(e.Placement.Cell, at) > closeWatch {
			continue
		}
		if s, err := b.sightOf(scope, id); err == nil && s.hasTarget(culprit) {
			return true
		}
	}
	return false
}

// strike is the blow.
func (b *Town) strike(culprit, victim string) spatialEffect {
	return spatialEffect{kind: "crime_committed", payload: EventPayload{Target: victim, ItemID: b.Mystery.Weapon},
		entityID: culprit, entity: b.Entities[culprit]}
}

// commitCrime records the blow's effects: the victim dies, and the harm and
// the trace are there to find.
func (b *Town) commitCrime(event Event) {
	m := *b.Mystery
	weapon := b.Entities[m.Weapon]
	kind, _ := b.weaponKind(weapon)
	v := b.Entities[m.Victim]
	if v.BusyWith == ActionStudy && v.ReadingFrom != 0 {
		b.finishStudy(m.Victim, &v, event.Tick) // Count the sitting cut short (reading.go).
	}
	v.Dead, v.Seated, v.HiddenBehind, v.BusyWith, v.BusyUntil, v.ReadingFrom = true, false, "", "", 0, 0
	v.Asleep, v.WakeAt, v.SleptNight, v.Pause = false, 0, 0, Pause{} // Their nights and breaks are over (validNight).
	v.CloseDetail = b.weaponHarmText(kind)
	b.Entities[m.Victim] = v
	weapon.CloseDetail = b.weaponTraceText(kind)
	b.Entities[m.Weapon] = weapon
	m.Done, m.CrimeTick = true, event.Tick
	b.Mystery = &m
}

// FoundLine is the mod's line for the discovery, filled in.
func (b *Town) FoundLine() string {
	m := b.Mystery
	if m == nil || !m.Found {
		return ""
	}
	return b.foundLineFor("")
}

// foundLineFor is the discovery as one person hears it: the mod's line, then
// who found them.
func (b *Town) foundLineFor(viewer string) string {
	line := b.narration("found", map[string]string{"{victim}": b.Entities[b.Mystery.Victim].Name, "{place}": b.crimePlace()})
	if line == "" {
		return ""
	}
	return line + " " + b.finderLine(viewer)
}

// crimePlace is where the body lies, as the town would say it: in the
// victim's home, or by the nearest door on the street.
func (b *Town) crimePlace() string {
	street := b.StreetName()
	if b.Mystery.Place == PlaceHome {
		return b.crimePlaceAtHome(b.pronounPossessive(b.Mystery.Victim), b.Address(b.Mystery.Victim))
	}
	at := b.Entities[b.Mystery.Victim].Placement.Cell
	if b.Mystery.FellAt != (CellPosition{}) {
		at = b.Mystery.FellAt // Carried home since (laying_out.go).
	}
	if at == b.streetEnd() {
		return b.crimePlaceStreetFarEnd(street) // Not by the door of whoever lives there (reread.go).
	}
	for _, h := range b.Homes {
		if h.Outside == at {
			return b.crimePlaceOutsideHome(strconv.Itoa(h.Number), street)
		}
	}
	for _, bz := range b.Businesses {
		if bz.Outside == at {
			return b.crimePlaceOutsideShop(b.shopName(&bz))
		}
	}
	if at == b.streetEnd() {
		return b.crimePlaceFarEnd(street)
	}
	return b.crimePlaceOnStreet(street)
}

// narration fills in one of the mod's narrator lines.
func (b *Town) narration(moment string, fill map[string]string) string {
	if text := b.mysteryNarrationText(moment, fill); text != "" {
		return text
	}
	return ""
}

func (b *Town) validCrime() error {
	m := b.Mystery
	if m == nil {
		return nil
	}
	victim := b.Entities[m.Victim]
	if victim.Dead != m.Done || (m.Found && !m.Done) || (m.Done && (m.CrimeTick < m.Evening || victim.CloseDetail == "")) || (!m.Done && m.CrimeTick != 0) || !b.validFinder() {
		return fmt.Errorf("invalid crime")
	}
	if (len(m.Feared) > 0 || m.Disposed) && (!m.Found) || m.Disposed && len(m.Feared) == 0 {
		return fmt.Errorf("invalid fear") // fear.go
	}

	if len(m.Feared) == 0 && m.FearTick != 0 || len(m.Feared) > 0 && (m.FearTick <= 0 || m.FearTick < m.CrimeTick) {
		return fmt.Errorf("invalid fear onset")
	}

	if m.Confided != "" && (len(m.Feared) == 0 || b.Entities[m.Confided].Kind != Actor || m.Confided == m.Culprit) {
		return fmt.Errorf("invalid confidence") // confide.go
	}
	for _, id := range m.Feared {
		if b.Entities[id].Kind != Actor || id == m.Culprit {
			return fmt.Errorf("invalid fear")
		}
	}
	return nil
}
