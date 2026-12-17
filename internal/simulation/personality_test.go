// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// workersAtBreak is a full town whose two workers are worn out on the
// workplace's floor during their shift, two and three squares from its
// resting place (restCell, workplace_floor.go). Each can either rest where
// they stand or step toward it, and neither has used their rest-place
// stream yet. The walk inside is short, so the tiredness is put on them.
func workersAtBreak(t *testing.T) (*Coordinator, []string) {
	t.Helper()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	rest := c.town.restCell()
	workers := []string{workerID(t, c.town, 0), workerID(t, c.town, 1)}
	for i, id := range workers {
		var at Placement
		for y, row := range c.town.workplaceEntry().Cells {
			for x := range row {
				cell := CellPosition{FloorID: rest.FloorID, X: x, Y: y}
				if at.Cell.FloorID == "" && c.town.isFloorCell(cell) && manhattanDistance(cell, rest) == 2+i {
					at = Placement{Cell: cell}
				}
			}
		}
		if at.Cell.FloorID == "" {
			t.Fatal("no square that far from the resting place", rest)
		}
		putAt(c, id, at, false)
		worker := c.town.Entities[id]
		worker.Fatigue = fatigueLimit
		c.town.Entities[id] = worker
		local := id[strings.LastIndex(id, "/")+1:]
		if _, station := c.town.shiftStation(id, c.clock.Tick()+1); station == "" || c.clock.draws["rest-place/"+local] != 0 {
			t.Fatalf("%s is off shift or has already chosen: %q", id, station)
		}
	}
	return c, workers
}

func restStream(id string) string { return "rest-place/" + id[strings.LastIndex(id, "/")+1:] }
