// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func validateJobDefinitions(posts []catalog.StaffPost, jobs map[string]catalog.Job) error {
	for _, post := range posts {
		if _, ok := jobs[post.Role]; !ok {
			return fmt.Errorf("missing job for %q", post.Role)
		}
	}
	for role, j := range jobs {
		if role == "" || j.Start < 0 || j.Start >= minutesPerDay || j.End < 0 || j.End > minutesPerDay || j.Start == j.End || (j.Skill != "" && j.Skill != "baking") {
			return fmt.Errorf("invalid shift or skill for %q", role)
		}
		if err := validateStats(j.Experience); err != nil {
			return err
		}
		for _, d := range []catalog.Duty{j.Front, j.Prep} {
			if err := validateDuty(d); err != nil {
				return err
			}
		}
	}
	return nil
}

func shiftIncludes(j catalog.Job, minute int64) bool {
	if j.End < j.Start {
		return minute >= j.Start || minute < j.End
	}
	return minute >= j.Start && minute < j.End
}

func (b *Town) startsWithBaking(role string) bool {
	return b.WorkJobs[role].Skill == "baking" // From the job table (step 3, part 3).
}

func (b *Town) equipmentInReach(equipment string, at CellPosition) bool {
	var id string
	var kind EntityKind
	switch equipment {
	case "entrance": // The shopfront: inside the door, where callers come in (workplace_floor.go).
		front := b.frontCell()
		return front != (CellPosition{}) && inReach(at, front)
	case "bench", "desk", "chair": // A shop's station (shop_floor.go), or the workplace's bench.
		station, ok := b.shopStationAt(equipment, at)
		if !ok && (equipment == "bench" || at.FloorID == b.InteriorID) {
			station = b.workplaceFixtureID(benchSlot) // The workplace's one station, whatever it's for (piece 6).
		}
		id, kind = station, Bench
	case "supplies":
		if id, kind = b.supplyHolderID(), Container; at.FloorID != b.InteriorID {
			if supplies, ok := b.shopSuppliesAt(at); ok {
				id = supplies
			}
		}
	default:
		return false
	}
	e := b.Entities[id]
	return e.Kind == kind && !e.Gone && e.Placement.HolderID == "" && inReach(at, e.Placement.Cell)
}

// The normal round alternates stations. When one lacks its equipment,
// staff can still do the other duty; when neither is usable the shift is idle.
func (b *Town) shiftStation(id string, tick int64) (at CellPosition, station string) {
	goal := b.workGoal(tick, b.routineLeg()) // workplace_floor.go
	prep := goal == b.PrepCell
	job := b.WorkJobs[b.role(id)]
	if (b.MinuteClock || b.Town != "") && !shiftIncludes(job, b.ClockMinute(tick)) {
		return
	}
	for range 2 {
		duty := job.Front
		station = "shopfront"
		if prep {
			duty = job.Prep
			station = "prep"
		}
		at = b.dutySpot(duty.Equipment) // Where its equipment stands (workplace_floor.go).
		if b.equipmentInReach(duty.Equipment, at) {
			return at, station
		}
		prep = !prep
	}
	return CellPosition{}, ""
}

func (b *Town) assignedDuty(id, role string, tick int64) catalog.Duty {
	switch b.onDutyAt(id, tick) {
	case "prep":
		return b.WorkJobs[role].Prep
	case "shopfront":
		return b.WorkJobs[role].Front
	}
	return catalog.Duty{}
}

func validateShopDuty(d *catalog.Duty) error {
	if d == nil || d.Equipment != "entrance" {
		return fmt.Errorf("missing entrance duty for shops")
	}
	return validateDuty(*d)
}

// dutyEquipment is where each kind of work is done: making at a bench,
// keeping at a desk, tending at a chair (a shop's station says which it is,
// shop_floor.go), carrying at the supplies, serving and watching at the
// entrance.
var dutyEquipment = map[string]string{"making": "bench", "keeping": "desk", "tending": "chair", "carrying": "supplies", "serving": "entrance", "watching": "entrance"}

func validateDuty(d catalog.Duty) error {
	equipment, ok := dutyEquipment[d.Kind]
	if !ok || d.Action == "" || strings.Contains(d.Action, "/") {
		return fmt.Errorf("unknown work %q of kind %q", d.Action, d.Kind)
	}
	if d.Equipment != equipment {
		return fmt.Errorf("invalid equipment for %q", d.Action)
	}
	return validateStats(d.Practice)
}

func validateStats(stats []string) error {
	for i, stat := range stats {
		if !slices.Contains([]string{"strength", "coordination", "intellect", "perception", "charm"}, stat) || slices.Contains(stats[:i], stat) {
			return fmt.Errorf("invalid job stat %q", stat)
		}
	}
	return nil
}

func (b *Town) experiencedAt(id, stat string) bool {
	return slices.Contains(b.WorkJobs[b.role(id)].Experience, stat) // From the job table (step 3, part 3).
}
