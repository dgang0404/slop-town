// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strconv"

// The town map (docs/plans/travel.md, owner request of 14 December 2026: "the
// mini map of the whole town should have some tags, and we should be able to
// use fast travel from the mini map"). The town's streets, the main one first
// and the side streets off it, are signposted, so anyone knows them. The
// places on them are only those the character has been into, numbered for
// fast travel, and the street they're on now is marked. Nothing here is more
// than the character knows.
type TownMap struct {
	Streets []MapStreet `json:"streets"`
}

type MapStreet struct {
	Name   string     `json:"name"`
	Main   bool       `json:"main,omitempty"`
	Here   bool       `json:"here,omitempty"` // The character is on it, or inside a place on it.
	Places []MapPlace `json:"places,omitempty"`
}

type MapPlace struct {
	Ref  string `json:"ref"`  // What fast travel takes as its target.
	Tag  string `json:"tag"`  // Its number, for "travel to 3".
	Name string `json:"name"` // As the places list reads: "the post office", "home: your apartment".
	Here bool   `json:"here,omitempty"`
}

// townMap is what the character knows of the town, laid out by street.
func (b *Town) townMap(actorID string) *TownMap {
	if !b.sized() {
		return nil
	}
	m := &TownMap{Streets: []MapStreet{{Name: b.StreetName(), Main: true}}}
	index := map[string]int{b.FloorID: 0} // The main street, with the workplace, on the ground floor.
	for _, s := range b.SideStreets {
		index[s.FloorID] = len(m.Streets)
		m.Streets = append(m.Streets, MapStreet{Name: b.sideStreetName(s.Name)})
	}
	at := b.Entities[actorID].Placement.Cell
	streetOf := func(c CellPosition) int {
		if i, ok := index[c.FloorID]; ok {
			return i
		}
		return 0 // Inside the workplace, which opens on the main street.
	}
	m.Streets[streetOf(b.streetSquareOf(at))].Here = true
	names := b.PlaceNames(actorID)
	for i, place := range b.Entities[actorID].Places {
		front, _, ok := b.placeFront(place)
		if !ok || i >= len(names) {
			continue
		}
		s := &m.Streets[streetOf(front)]
		s.Places = append(s.Places, MapPlace{Ref: place, Name: names[i], Here: b.inPlaceNamed(at, place)})
	}
	n := 0
	for i := range m.Streets { // Numbered in the order they read.
		for j := range m.Streets[i].Places {
			n++
			m.Streets[i].Places[j].Tag = strconv.Itoa(n)
		}
	}
	return m
}

// streetSquareOf is the street square someone is on, or the one in front of
// the place they're in.
func (b *Town) streetSquareOf(at CellPosition) CellPosition {
	switch {
	case at.FloorID == b.FloorID || b.sideStreetOn(at.FloorID) != nil:
		return at
	case b.businessOn(at.FloorID) != nil:
		return b.businessOn(at.FloorID).Outside
	case b.Home != nil && b.atHome(at):
		return b.Home.Outside
	}
	return CellPosition{FloorID: b.FloorID} // Anywhere else opens on the main street.
}

// inPlaceNamed reports whether someone is inside one of the places fast
// travel knows.
func (b *Town) inPlaceNamed(at CellPosition, place string) bool {
	switch place {
	case homePlace:
		return b.atHome(at)
	case b.InteriorID:
		return b.inPlace(at, b.InteriorID)
	}
	return at.FloorID == place
}
