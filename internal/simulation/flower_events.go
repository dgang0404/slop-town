// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

const ActionFlowers ActionKind = "flowers"

var arrangementIDs = []string{"flower-posy", "flower-sorry", "flower-wreath", "flower-birthday", "flower-festival", "flower-apology"}

// Use the current calendar's year, without giving away a birthday in the menu.
func (b *Town) flowerDay(key string) bool {
	d := b.dateAt(b.now)
	season := seasonNames[b.rangeFor("celebration/season/"+key, 0, len(seasonNames)-1)]
	return d.Season == season && d.Day == int64(b.rangeFor("celebration/day/"+key, 1, daysPerSeason))
}

func (b *Town) flowerOccasion(a, z string, item SpatialEntity) string {
	switch item.Arrangement {
	case "posy":
		if b.flowerDay(z) {
			return "birthday"
		}
		if b.flowerDay("town") {
			return "festival"
		}
	case "sorry":
		if b.Entities[z].Bonds[a].AtOdds {
			return "apology"
		}
	}
	return ""
}

func (b *Town) flowerCommands(id string) []string {
	var commands []string
	if b.Phrases["flower-posy"] == "" {
		return nil
	}
	if b.plantSeller(id, "florist") != "" {
		for _, crop := range b.flowers() {
			if b.Phrases["meaning-"+crop] != "" {
				commands = append(commands, "ask "+crop)
			}
		}
	}
	if b.heldFlower(id) == "" {
		return commands
	}
	for _, key := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[key]
		if e.Placement.HolderID != id || e.Gone || b.flowerKind(e.Name) == "" {
			continue
		}
		for _, move := range b.arrangements(id, e) {
			cmd := move + " " + e.Name
			if !slices.Contains(commands, cmd) {
				commands = append(commands, cmd)
			}
		}
	}
	return commands
}

func (b *Town) arrangements(id string, item SpatialEntity) []string {
	var moves []string
	if item.FadeAt > 0 {
		if !item.InWater {
			moves = append(moves, "water")
		}
		moves = append(moves, "dry")
	}
	if b.funeralOn(b.now) && b.Entities[id].Placement.Cell.FloorID == b.funeralPlace() {
		moves = append(moves, "wreath")
	}
	if item.Arrangement == "" {
		moves = append(moves, "posy", "sorry")
	}
	return moves
}

func (b *Town) arrangeFlowers(id, command string) (spatialEffect, *actionFailure) {
	move, name, _ := strings.Cut(command, " ")
	if move == "ask" {
		return b.askFlower(id, name)
	}
	if b.Phrases["flower-posy"] != "" {
		for _, key := range slices.Sorted(maps.Keys(b.Entities)) {
			item := b.Entities[key]
			if item.Gone || item.Placement.HolderID != id || !strings.EqualFold(name, item.Name) || b.flowerKind(item.Name) == "" || !slices.Contains(b.arrangements(id, item), move) {
				continue
			}
			switch move {
			case "water":
				item.InWater = true
				item.FadeAt += minutesPerDay * b.minutesOf(key, seededNumber{"vase", 2, 5})
			case "dry":
				item.FadeAt = 0
				item.InWater = false
			default:
				item.Arrangement = move
			}
			if move == "wreath" {
				item.Placement = Placement{Cell: b.Entities[id].Placement.Cell}
				item.Portable = false
			}
			return spatialEffect{kind: "flowers_arranged", entityID: key, entity: item, payload: EventPayload{Target: key, Body: move}, message: b.fillPhrase("flower-"+move, "You arrange the flowers.", map[string]string{"item": item.Name})}, nil
		}
	}
	return spatialEffect{}, b.actionUnavailable("flower-busy", "This is a bad moment for flowers.")
}
