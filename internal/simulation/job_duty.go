// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const jobDutyVersion = 123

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
	if b.WorkJobs != nil {
		return b.WorkJobs[role].Skill == "baking"
	}
	return role == "baker"
}

func (b *Town) equipmentInReach(equipment string, at CellPosition) bool {
	var id string
	var kind EntityKind
	switch equipment {
	case "entrance":
		id, kind = b.streetDoorID(), Door
	case "bench":
		if b.Town == "" && b.ContentVersion < roomContentVersion {
			return inReach(at, b.PrepCell)
		}
		id, kind = url.PathEscape(b.WorldID)+"/prep-bench", Bench
	case "supplies":
		id, kind = b.supplyHolderID(), Container
	default:
		return false
	}
	e := b.Entities[id]
	return e.Kind == kind && !e.Gone && e.Placement.HolderID == "" && inReach(at, e.Placement.Cell)
}

// The normal round alternates stations. When one lacks its equipment,
// staff can still do the other duty; when neither is usable the shift is idle.
func (b *Town) shiftStation(id string, tick int64) (at CellPosition, station string) {
	door := b.Entities[b.streetDoorID()].Placement.Cell
	goal := workStation(door, tick, b.routineLeg())
	prep := goal.X > door.X
	if !b.usesCatalogJobs() {
		if !b.workplaceOpen(tick) {
			return
		}
		if prep {
			return goal, "prep"
		}
		return goal, "shopfront"
	}
	job := b.WorkJobs[b.role(id)]
	if (b.MinuteClock || b.Town != "") && !shiftIncludes(job, b.ClockMinute(tick)) {
		return
	}
	for range 2 {
		at = door
		duty := job.Front
		station = "shopfront"
		at.X--
		if prep {
			at.X = door.X + 1
			duty = job.Prep
			station = "prep"
		}
		if b.equipmentInReach(duty.Equipment, at) {
			return at, station
		}
		prep = !prep
	}
	return CellPosition{}, ""
}

func (b *Town) assignedDuty(id, role string, tick int64) catalog.Duty {
	station := b.onDutyAt(id, tick)
	if b.usesCatalogJobs() {
		switch station {
		case "prep":
			return b.WorkJobs[role].Prep
		case "shopfront":
			return b.WorkJobs[role].Front
		}
	} else {
		switch station {
		case "prep":
			d := catalog.Duty{Practice: jobStats[role].prep}
			switch role {
			case "baker":
				d.Action = "bake"
			case "porter":
				d.Action = "restock"
			}
			return d
		case "shopfront":
			return catalog.Duty{Practice: jobStats[role].shopfront}
		}
	}
	return catalog.Duty{}
}

func validateShopDuty(d *catalog.Duty) error {
	if d == nil || d.Equipment != "entrance" {
		return fmt.Errorf("missing entrance duty for shops")
	}
	return validateDuty(*d)
}

func validateDuty(d catalog.Duty) error {
	var equipment string
	switch d.Action {
	case "serve", "watch":
		equipment = "entrance"
	case "bake":
		equipment = "bench"
	case "restock":
		equipment = "supplies"
	default:
		return fmt.Errorf("unknown work action %q", d.Action)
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
	role := b.role(id)
	if b.WorkJobs != nil {
		return (!b.hasPracticeRoster() || b.isStaffMember(id)) && slices.Contains(b.WorkJobs[role].Experience, stat)
	}
	switch stat {
	case "strength":
		return role == "baker" || role == "porter"
	case "intellect", "coordination":
		return role == "baker"
	case "charm":
		return role == "porter"
	}
	return false
}
