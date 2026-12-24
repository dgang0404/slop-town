// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A contract is separate from the permanent posts. It travels with a save.
type Contract struct {
	Floor, Role string
	Duty        catalog.Duty
}

func (b *Town) listJobs() {
	add := func(floor, role string, d catalog.Duty) {
		if b.serviceKind(b.businessOn(floor)) == "builders-yard" && !b.yardTrade(role) {
			return
		}
		if role == "" || d.Action == "" || slices.ContainsFunc(b.Postings, func(c Contract) bool { return c.Floor == floor && c.Role == role }) {
			return
		}
		b.Postings = append(b.Postings, Contract{Floor: floor, Role: role, Duty: d})
	}
	for _, p := range b.staff {
		add(b.InteriorID, p.Role, b.WorkJobs[p.Role].Prep)
	}
	for _, h := range b.handRoles {
		if h.Duty != nil {
			add(b.InteriorID, h.Job, *h.Duty)
		}
	}
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.notShop(z) && z.Service == nil {
			continue
		}
		for _, task := range b.PlaceWork[z.Kind] {
			for _, role := range task.Roles {
				if role == "" {
					role = b.kindOf(z).Job
				}
				add(z.FloorID, role, task.Duty)
			}
		}
	}
}
func (b *Town) jobTitle(j Contract) string {
	if z := b.businessOn(j.Floor); z != nil {
		return b.roleName(z.Kind, j.Role) + " at the " + b.shopName(z)
	}
	return j.Role
}
func (b *Town) StartingJobs() []string {
	var jobs []string
	for _, j := range b.Postings {
		jobs = append(jobs, b.jobTitle(j))
	}
	return jobs
}

// Zero keeps the seed's job. A blank contract leaves the person free to apply.
func (b *Town) startJob(n int) error {
	if n == 0 {
		if b.PlayerWork != nil {
			id := b.playerID()
			e := b.Entities[id]
			b.appoint(id, &e, Contract{Floor: b.InteriorID, Role: b.PlayerJob, Duty: *b.PlayerWork})
			b.Entities[id] = e
		}
		return nil
	}
	if n < -1 || n > len(b.Postings) {
		return fmt.Errorf("unknown starting job")
	}
	id := b.playerID()
	e := b.Entities[id]
	b.PlayerJob, b.PlayerWork = "", nil
	if n > 0 {
		j := b.Postings[n-1]
		b.appoint(id, &e, j)
		if j.Floor == b.InteriorID {
			b.PlayerJob, b.PlayerWork = j.Role, &j.Duty
		}
	} else {
		e.Contract, e.SecondJob = nil, nil
	}
	b.Entities[id] = e
	return nil
}
func (b *Town) contractedTask(id string) (catalog.PlaceTask, bool) {
	e := b.Entities[id]
	j := b.contractOn(id, townDay(b.now))
	if j == nil || j.Floor == b.InteriorID || e.Placement.Cell.FloorID != j.Floor {
		return catalog.PlaceTask{}, false
	}
	if z := b.businessOn(j.Floor); z != nil {
		for _, t := range b.PlaceWork[z.Kind] {
			if t.Duty.Action == j.Duty.Action {
				return t, true
			}
		}
	}
	return catalog.PlaceTask{}, false
}
func (b *Town) hasTask(action string) bool {
	if _, ok := b.Tasks[action]; ok {
		return true
	}
	for _, tasks := range b.PlaceWork {
		for _, t := range tasks {
			if t.Duty.Action == action {
				return true
			}
		}
	}
	return false
}
