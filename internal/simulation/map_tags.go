// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
)

// Name tags on the map (owner request, 14 December 2026: "players and NPCs
// need tags somehow on the map so the player can easily see who is who; it
// should look nice and neat and easy to use"). Everyone the observer can see
// gets a number on the map, nearest first, and the observation lists who
// each number is, as the observer sees them. The terminal prints that list
// under the map. People on one square share its number. Past the ninth square, people keep
// the plain "a".
type MapTag struct {
	Tag   string `json:"tag"`
	Ref   string `json:"ref"`
	Name  string `json:"name"`            // As the scene names them: "clerk".
	State string `json:"state,omitempty"` // "sitting", "crouching", "lying still"; "" standing.
}

const mostMapTags = 9

type seenPerson struct {
	id, state string
	at        CellPosition
}

// tagPeople numbers the people seen, nearest first, on the map's squares.
func (b *Town) tagPeople(tiles [][]string, from CellPosition, seen []seenPerson) []MapTag {
	dist := func(c CellPosition) int { return max(abs(c.X-from.X), abs(c.Y-from.Y)) }
	slices.SortStableFunc(seen, func(p, q seenPerson) int {
		if d := dist(p.at) - dist(q.at); d != 0 {
			return d
		}
		return strings.Compare(p.id, q.id)
	})
	var tags []MapTag
	tagged := map[CellPosition]string{} // People sharing a square share its number.
	for _, p := range seen {
		tile := &tiles[p.at.Y][p.at.X]
		tag, ok := tagged[p.at]
		if !ok {
			if len(tagged) == mostMapTags {
				continue // Past the ninth square: the plain "a".
			}
			at := strings.Index(*tile, "a")
			if at < 0 {
				continue // A big town's crowded square shows a pile.
			}
			tag = strconv.Itoa(len(tagged) + 1)
			tagged[p.at] = tag
			*tile = (*tile)[:at] + tag + (*tile)[at+1:]
		} else {
			*tile = strings.Replace(*tile, "a", "", 1)
		}
		state := p.state
		if state == "standing" {
			state = ""
		}
		tags = append(tags, MapTag{Tag: tag, Ref: p.id, Name: b.Entities[p.id].Name, State: state})
	}
	slices.SortStableFunc(tags, func(p, q MapTag) int { // Each number's people together.
		m, _ := strconv.Atoi(p.Tag)
		n, _ := strconv.Atoi(q.Tag)
		return m - n
	})
	return tags
}
