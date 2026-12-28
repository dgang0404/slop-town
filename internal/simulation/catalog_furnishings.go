// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func (b *Town) startingUtensilID() string { return b.workplaceFixtureID(toolSlot) }

func (b *Town) supplyHolderID() string { return b.SupplyHolder }
func (setup TownSetup) generateStartingRoom(world string, clock *Timeline) (*Town, error) {
	if setup.Workplace == nil {
		return nil, fmt.Errorf("missing generation context for room furnishings")
	}
	if clock == nil {
		return nil, fmt.Errorf("missing generation context for room furnishings")
	}
	b, _, err := generateStreet(world, clock)
	if err != nil {
		return nil, err
	}
	place, err := setup.workplaceKind(b) // street_business.go
	if err != nil {
		return nil, err
	}
	work, err := setup.Workplace(place.ID, func(role string) uint64 { return seededSample(clock.seed, "workplace/"+role, 0) })
	if err != nil {
		return nil, err
	}
	if place.ID != work.Kind { // The setup chose another kind: that one's name.
		place.Name = strings.ReplaceAll(work.Kind, "-", " ")
		for _, k := range b.businessList() {
			if k.ID == work.Kind && k.Name != "" {
				place.Name = k.Name
			}
		}
	}
	if place.Name != work.Kind { // Its name in the setting.
		b.InteriorName = place.Name
	}
	prefix := url.PathEscape(world) + "/"
	if len(work.Staff) == 0 {
		return nil, fmt.Errorf("workplace %q has no staff", work.Kind)
	}
	b.InteriorKind = work.Kind
	b.handRoles = slices.Clone(work.Hands) // staff.go
	if work.Kind == "builders-yard" {
		b.handRoles = slices.DeleteFunc(b.handRoles, func(h catalog.HandRole) bool { return !b.yardTrade(h.Job) })
		work.Hands = b.handRoles
	}
	b.pickPlayerJob(work) // player_job.go
	b.WorkplaceGoods = work.Goods
	for _, words := range work.Tasks {
		if err := validTaskWords(words); err != nil {
			return nil, err
		}
	}
	b.Tasks = work.Tasks                                                  // making.go
	b.WorkplaceInputs, b.WorkplaceCustomers = work.Inputs, work.Customers // supply_chains.go
	if err := validStock(work.Stock); err != nil {
		return nil, err
	}
	b.Stock = work.Stock // work_outcomes.go
	b.BusinessDuty = &work.BusinessEntrance
	if err := validateShopDuty(b.BusinessDuty); err != nil {
		return nil, err
	}
	b.WorkJobs = maps.Clone(work.Jobs)
	if err := validateJobDefinitions(work.Staff, b.WorkJobs); err != nil {
		return nil, err
	}
	b.staff = slices.Clone(work.Staff)
	for i := range b.staff {
		b.staff[i].PersonID = "person-" + strconv.Itoa(i+1)
	}
	// Its floor and its things come once it has a plot (workplace_floor.go).
	b.InteriorID = prefix + "workplace-1"
	return b, nil
}
