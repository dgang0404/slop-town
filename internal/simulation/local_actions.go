// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// LocalTarget connects an observed name with the actions offered here.
// Namesakes keep the usual choice of which one at the time of acting.
type LocalTarget struct {
	ObservedTarget
	InReach bool
	Options []ActionOption
}

// LocalActions takes the already validated offers. A handover belongs to
// both the thing in hand and the person who could take it.
func (s Scene) LocalActions(b *Town, options []ActionOption) []LocalTarget {
	byName := map[string][]ActionOption{}
	for _, o := range options {
		a := o.Args
		if o.Action == ActionGoInto || o.Action == ActionTravel {
			continue
		}
		if o.Action == ActionWork && b != nil {
			a.Target = s.workStation(b, a.Task)
		}
		if o.Action == ActionCare && strings.HasPrefix(a.Body, "help ") && strings.HasSuffix(a.Body, " to hospital") {
			a.Target = strings.TrimSuffix(strings.TrimPrefix(a.Body, "help "), " to hospital")
		}
		if a.Target != "" {
			byName[a.Target] = append(byName[a.Target], o)
		}
		if a.Container != "" && a.Container != a.Target {
			byName[a.Container] = append(byName[a.Container], o)
		}
	}
	type nearby struct {
		LocalTarget
		distance int
	}
	var ordered []nearby
	for _, t := range s.Targets {
		choices := byName[t.Name]
		if len(choices) == 0 {
			continue
		}
		d := s.Details[t.Ref]
		at := d.Cell
		if d.Holder != "" && d.Holder == s.ObserverID {
			at = s.Self.Cell
		}
		ordered = append(ordered, nearby{LocalTarget{t, inReach(s.Self.Cell, at), choices}, manhattanDistance(s.Self.Cell, at)})
	}
	slices.SortStableFunc(ordered, func(a, b nearby) int {
		if a.InReach != b.InReach {
			if a.InReach {
				return -1
			}
			return 1
		}
		return a.distance - b.distance
	})
	var out []LocalTarget
	seen := map[string]bool{}
	for _, t := range ordered {
		if !seen[t.Name] {
			out = append(out, t.LocalTarget)
			seen[t.Name] = true
		}
	}
	return out
}

// A work command has a task instead of a target. Associate it with the
// station only if the worker can see that fixture.
func (s Scene) workStation(b *Town, action string) string {
	now := *b
	now.now = s.tick
	for _, d := range now.tasksInReach(s.ObserverID) {
		if d.Action != action {
			continue
		}
		var id string
		switch d.Equipment {
		case "supplies":
			id = b.supplyHolderID()
			if s.Self.Cell.FloorID != b.InteriorID {
				id, _ = b.shopSuppliesAt(s.Self.Cell)
			}
		case "bench", "chair", "desk":
			id = b.workplaceFixtureID(benchSlot)
			if s.Self.Cell.FloorID != b.InteriorID {
				id, _ = b.shopStationAt(d.Equipment, s.Self.Cell)
			}
		case "entrance":
			for _, t := range s.Targets {
				if b.Entities[t.Ref].Kind == Door && inReach(s.Self.Cell, s.Details[t.Ref].Cell) {
					return t.Name
				}
			}
		}
		if s.hasTarget(id) {
			return b.nameSeenBy(s.ObserverID, id)
		}
	}
	return ""
}
