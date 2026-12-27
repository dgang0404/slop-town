// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// A stage show belongs to a pack that switches on the theme. One place in
// town has a stage, and shows are put on there and nowhere else. One of the
// people who work there is its performer, whose show is part of the job, the
// player's included. On a night they're not on, a grown-up who wants to may
// take the stage. The night goes well or badly by a check, and whoever is on
// the floor sees it. Being on the stage is not consent to anything else. A
// child is left out. The same for the player and the townsfolk. The telling
// follows the evening setting: it cuts away unless the player asked for the
// full scene.

const ThemeStageShow = "stage-show"

const (
	showActivityKind ActionKind = "activity-show"
	performerRole               = "performer"
	showFrom                    = 18 * 60 // No show before the evening.
	showWaitMost                = 3 * 60  // Minutes after six a guest waits for tonight's act.
)

// stageKinds are the places a stage may stand in, the likeliest first.
var stageKinds = []string{"cabaret", "music-hall", "club", "inn", "pub"}

func (b *Town) stageShow() bool { return b.allows(ThemeStageShow) && b.closeCompany() }

func (b *Town) wantsShow(id string) bool {
	return b.stageShow() && b.drinkGrown(id) && b.rangeFor("show/want/"+id, 0, 10) >= 6
}

func (b *Town) showActivity() bool {
	_, ok := b.Rules.Activities["show"]
	return ok
}

// stagePlace is the place with the stage, or nil.
func (b *Town) stagePlace() *Business {
	if !b.stageShow() {
		return nil
	}
	for _, kind := range stageKinds {
		for i := range b.Businesses {
			if bz := &b.Businesses[i]; bz.Kind == kind && !bz.Shut && !b.isWorkplace(bz) {
				return bz
			}
		}
	}
	return nil
}

func stageID(bz *Business) string { return bz.FloorID + "/stage" }

// addStage stands the stage on its floor, clear of any stair.
func (b *Town) addStage() error {
	bz := b.stagePlace()
	if bz == nil {
		return nil
	}
	var stairs []CellPosition
	for _, s := range b.Stairs {
		stairs = append(stairs, s.Foot)
	}
	if at, ok := b.spareSpot(bz, stairs...); ok {
		b.Entities[stageID(bz)] = SpatialEntity{Name: "stage", Kind: Item, Placement: Placement{Cell: at}}
	}
	return nil
}

// hirePerformer makes the first helper at the stage its performer.
func (b *Town) hirePerformer() {
	bz := b.stagePlace()
	if bz == nil || len(bz.Helpers) == 0 {
		return
	}
	for len(bz.Roles) < len(bz.Helpers) {
		bz.Roles = append(bz.Roles, "usher")
	}
	bz.Roles[0] = performerRole
}

// onStage reports whether someone stands at the stage.
func (b *Town) onStage(e SpatialEntity) bool {
	bz := b.stagePlace()
	if bz == nil || e.Placement.Cell.FloorID != bz.FloorID {
		return false
	}
	stage, ok := b.Entities[stageID(bz)]
	return ok && inReach(e.Placement.Cell, stage.Placement.Cell)
}

// performs reports whether the show is this person's job.
func (b *Town) performs(id string) bool {
	if b.stagePlace() == nil {
		return false
	}
	if j := b.Entities[id].Contract; j != nil {
		return j.Floor == b.stagePlace().FloorID && j.Role == performerRole
	}
	return roleOf(b.stagePlace(), id) == performerRole
}

// showGoes judges a show: the same answer when it's planned and when it's given.
func (b *Town) showGoes(id string) bool {
	e := b.Entities[id]
	return b.check("show/night/"+id, uint64(max(b.now, 1)), b.rangeFor("show/target/"+id, 11, 15),
		e.Mood, modifier(e.Warm), b.outgoingNow(id), b.BodyModifier(id, b.now))
}

// planShow is taking the stage: where, when, and once an evening.
func (b *Town) planShow(id string, e SpatialEntity) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	switch {
	case !b.stageShow() || !b.drinkGrown(id) || b.stagePlace() == nil || e.Placement.Cell.FloorID != b.stagePlace().FloorID:
		return no("show-no-stage", "There's no stage to take here.")
	case !b.onStage(e):
		return no("show-over-there", "You'd have to go over to the stage first.")
	case e.BusyWith == showActivityKind && e.BusyUntil >= b.now: // Carrying on with it.
		return spatialEffect{kind: "actor_waited", activity: showActivityKind, entityID: id, entity: e, message: b.jobLine(id, "start", map[string]string{"activity": b.Rules.Activities["show"].Label})}, nil
	case b.ClockMinute(b.now) < showFrom:
		return no("show-too-early", "It's too early for the show. It starts from six.")
	case b.StageDay == townDay(b.now):
		return no("show-had", "Tonight's show has been and gone.")
	case b.showChildNear():
		return spatialEffect{}, &actionFailure{"action_unavailable", b.showChildStop()}
	}
	message := b.jobLine(id, "start", map[string]string{"activity": b.Rules.Activities["show"].Label})
	if id == b.playerID() {
		message += " " + b.showLine(b.showGoes(id))
	}
	return spatialEffect{kind: "actor_waited", activity: showActivityKind, entityID: id, entity: e, message: message}, nil
}

// tookShow records a performance and judges the night once. Those watching
// share in a good one.
func (b *Town) tookShow(id string, e *SpatialEntity, action ActionKind) {
	if action != showActivityKind || !b.stageShow() || !b.drinkGrown(id) || !b.showActivity() || !b.onStage(*e) {
		return
	}
	day := townDay(b.now)
	if b.StageDay == day {
		return
	}
	if b.showChildNear() {
		b.StageDay, b.StageBy, b.StageWell = day, id, false
		return
	}
	b.StageWell = b.showGoes(id)
	b.StageDay, b.StageBy = day, id
	if !b.StageWell {
		e.Mood = max(e.Mood-1, -maxMood)
		return
	}
	b.gladden(id, e)
	for _, other := range b.peopleOn(e.Placement.Cell.FloorID) {
		w := b.Entities[other]
		if other == id || !w.aware() || !b.drinkGrown(other) {
			continue
		}
		b.gladden(other, &w)
		b.Entities[other] = w
	}
}

func (b *Town) showLine(well bool) string {
	if b.ScenesFull && b.Content != nil { // Told in full: the act as it goes, with nothing cut.
		id := "show-badly-full"
		if well {
			id = "show-well-full"
		}
		if b.Content.Lines[id] != "" {
			return b.packLine(id, "")
		}
	}
	if well {
		return b.packLine("show-well", "The show goes well.")
	}
	return b.packLine("show-badly", "The show goes badly.")
}

// showWatched is what someone on the floor sees of a show that began this turn.
func (b *Town) showWatched(before *Town, viewer string) string {
	if b.StageDay == 0 || b.StageDay == before.StageDay || b.StageBy == viewer {
		return ""
	}
	bz := b.stagePlace()
	e := b.Entities[viewer]
	if bz == nil || !e.aware() || !b.drinkGrown(viewer) || e.Placement.Cell.FloorID != bz.FloorID {
		return ""
	}
	if b.showChildNear() {
		return b.showChildStop()
	}
	return fillVars(b.packLine("show-watch", "{name} takes the stage."), map[string]string{"name": capitalize(b.theName(b.StageBy))}) + " " + b.showLine(b.StageWell)
}

// showTurn takes a townsperson to the stage and has them perform, when it's
// their job or their nature wants it and the evening has come.
func (b *Town) showTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	job := b.performs(id)
	if !job && !b.wantsShow(id) || !b.showActivity() || !e.aware() || b.residentBusy(id, b.now) && e.BusyWith != ActionRest && !(job && e.BusyWith == ActionWork) {
		return spatialEffect{}, false
	}
	day, minute := townDay(b.now), b.ClockMinute(b.now)
	bz := b.stagePlace()
	if bz == nil || b.StageDay == day || e.Placement.Cell.FloorID != bz.FloorID {
		return spatialEffect{}, false
	}
	// The performer goes on first. Others may once the performer has had the time.
	start := int64(showFrom + b.rangeFor("show/start/"+bz.FloorID, 30, 90))
	if !job && slices.Contains(bz.Roles, performerRole) {
		start += 90
	}
	if minute < start || b.gameOf(id) != "" || b.showChildNear() {
		return spatialEffect{}, false
	}
	if !b.onStage(e) {
		next, dir, ok := b.routeStep(e.Placement.Cell, func(c CellPosition) bool { return inReach(c, b.Entities[stageID(bz)].Placement.Cell) })
		if !ok {
			return spatialEffect{}, false
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		return effect, failure == nil
	}
	if effect := act(Proposal{Action: showActivityKind}); effect.kind != "" {
		return effect, true
	}
	return spatialEffect{}, false
}

// waitsForAct is a grown-up guest in the room with the stage on a show
// night, before tonight's act: they've come for it, so they wait for it
// rather than wander off, until it's been on or it's plainly not coming.
// Not the staff, and not anyone who needs to eat. The player decides for
// themselves.
func (b *Town) waitsForAct(id string, tick int64) bool {
	bz, e := b.stagePlace(), b.Entities[id]
	if bz == nil || !b.showActivity() || !b.isTownsfolk(id) || !b.drinkGrown(id) || !e.aware() || e.Placement.Cell.FloorID != bz.FloorID {
		return false
	}
	if b.StageDay == townDay(tick) || b.isStaffMember(id) || b.onShift(id) || b.famished(id) || b.performs(id) || b.wantsShow(id) {
		return false
	}
	minute := b.ClockMinute(tick)
	return minute >= showFrom && minute < showFrom+showWaitMost
}
