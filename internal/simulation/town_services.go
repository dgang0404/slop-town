// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Public doors have their own rows, like the graveyard. They don't use up
// the shops chosen for a small village or move anyone's home.
func (b *Town) publicPlace(kind string) *Business {
	for i := range b.Businesses {
		if b.Businesses[i].Kind == kind && b.Businesses[i].Service != nil {
			return &b.Businesses[i]
		}
	}
	return nil
}
func (b *Town) publicRows() int {
	n := 0
	for i := range b.Businesses {
		if b.Businesses[i].Service != nil {
			n++
		}
	}
	return n
}
func (b *Town) serviceName(kind string) string {
	names := strings.Split(b.phraseBody(kind+"-names", ""), "|")
	for _, pair := range names {
		setting, choices, ok := strings.Cut(pair, "=")
		if ok && (setting == b.Setting || setting == "*") {
			small, large, _ := strings.Cut(choices, "/")
			if b.Population > villageLargest && large != "" {
				return large
			}
			return small
		}
	}
	return ""
}

// Use the same floor and door rules as the graveyard. The places keep
// their catalog tasks even when the corresponding shop isn't in this era.
func (b *Town) addService(k BusinessKind, tasks []catalog.PlaceTask, roles []string, fixture string, reserved int) {
	if k.Name == "" || b.streetRows() == 0 || len(tasks) == 0 {
		return
	}
	for _, z := range b.Businesses {
		if z.Kind == k.ID {
			return
		}
	}
	z := Business{Service: &k, Kind: k.ID, FloorID: b.shopFloorID(len(b.Businesses), k.ID)}
	z.Money = b.coinsBetween("money/fund/"+z.FloorID, 0, fundLeast, fundMost)
	spare := b.spareGrownUps("service/" + k.ID)
	// Leave room for people supplied by the caller and for someone to
	// answer the notices. In a tiny village the ward can share cover.
	free := max(1, reserved)
	for j, i := range spare[:max(0, len(spare)-free)] {
		if j == 0 {
			z.Worker = b.TownsfolkID(i)
			continue
		}
		if j > len(roles) {
			break
		}
		z.Helpers = append(z.Helpers, b.TownsfolkID(i))
		z.Roles = append(z.Roles, roles[j-1])
	}
	b.addPublicDoor(z, b.streetStations())
	if b.PlaceWork == nil {
		b.PlaceWork = map[string][]catalog.PlaceTask{}
	}
	b.PlaceWork[k.ID] = tasks
	if b.PlaceRoles == nil {
		b.PlaceRoles = map[string][]catalog.PlaceRole{}
	}
	for _, role := range roles {
		b.PlaceRoles[k.ID] = append(b.PlaceRoles[k.ID], catalog.PlaceRole{Role: role, Least: 1, Most: 1})
	}
	entry := b.publicPlace(k.ID).Entry
	entry.X++
	b.Entities[z.FloorID+"/station"] = SpatialEntity{Kind: Bench, Name: fixture, Placement: Placement{Cell: entry}}
}

func (b *Town) addServices(setup TownSetup) error {
	if setup.StreetBusinesses == nil || b.Town == "" {
		return nil
	}
	rows, err := setup.StreetBusinesses()
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.ID != "surgery" {
			continue
		}
		tasks := slices.Clone(row.Work)
		for i, t := range tasks {
			if slices.Contains(t.Roles, "receptionist") {
				tasks[i].Roles = []string{b.phrase("hospital-porter", "porter")}
			}
		}
		var roles []string
		if b.Population > villageLargest {
			roles = []string{b.phrase("hospital-nurse", "nurse"), b.phrase("hospital-porter", "porter")}
			if b.Population > townLargest {
				for range b.rangeFor("ward/nurses", 1, 3) {
					roles = append(roles, roles[0])
				}
			}
		}
		k := BusinessKind{"hospital", b.serviceName("hospital"), row.Job, b.rangeFor("ward/open", 7, 8), b.rangeFor("ward/close", 18, 21), row.Station}
		b.addService(k, tasks, roles, b.phrase("hospital-bed", "ward bed"), len(setup.Given))
	}
	for _, row := range rows {
		if row.ID == "carpenter" {
			b.addUndertaker(row, len(setup.Given))
		}
		if row.ID == "library" {
			b.addExchange(row, len(setup.Given))
		}
	}
	for _, row := range rows {
		if row.ID == "library" {
			b.addShelter(row, len(setup.Given)) // shelter.go
		}
	}
	// The sexton was hired first, but the gate still belongs at the far end.
	if g := b.graveyard(); g != nil && b.publicRows() > 0 {
		last := &b.Businesses[len(b.Businesses)-1]
		g.Number, last.Number = last.Number, g.Number
		g.Outside, last.Outside = last.Outside, g.Outside
		gate, door := b.Entities[g.Door], b.Entities[last.Door]
		gate.Placement, door.Placement = door.Placement, gate.Placement
		b.Entities[g.Door], b.Entities[last.Door] = gate, door
	}
	return nil
}
