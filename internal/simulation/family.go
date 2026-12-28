// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Relationships and families (docs/plans/procedural-towns.md, step 6). When
// a town is made, the seed groups its townsfolk into households: people who
// live alone, couples who are dating, married couples, and families, a
// married couple with one to three children. Every new game is different.
//
//   - A married couple, with any children, share one home: a house for a
//     family, an apartment for a couple. A couple dating lives apart.
//   - A married couple share a family name, and their children take it.
//   - Partners like and trust each other from the start, and so do parents
//     and children. Those bonds use the existing one-way affection and trust;
//     family warmth can change with their lives.
//   - Children don't hold jobs. They go out once a day like anyone else.
//   - A home's front door opens for everyone who lives there.
//
// The baker, the porter, the guest and the clerk keep their own stories.
const (
	maxChildren = 3
)

// startingBond is how much partners and families like and trust each other at first.
var startingBond = map[string]int{"married": 8, "dating": 7, "family": 9}

// Household lists who lives in one home, for developer tools.
func (h Home) household() []string {
	if h.Vacant {
		return nil
	}
	if len(h.Members) == 0 {
		return []string{h.Owner}
	}
	return h.Members
}

// livesIn reports whether this person lives in this home.
func (h Home) livesIn(id string) bool { return slices.Contains(h.household(), id) }

// addFamilies groups the townsfolk into households, from the seed.
func (b *Town) addFamilies() error {
	people := make([]string, b.townsfolkCount())
	for i := range people {
		people[i] = b.TownsfolkID(i + 1)
	}
	shuffle(b.Seed, "family/order", people)
	homeOf := map[string]int{}
	for i, h := range b.Homes {
		homeOf[h.Owner] = i
	}
	keep := map[int]bool{}
	// The workplace hires its staff from the grown-ups (staff.go), so the
	// children leave enough over for them, the law and a shop, as when the
	// staff came on top of the townsfolk.
	childrenLeft := len(people) - len(b.staffPosts()) - 2
	for i, k := 0, uint64(0); i < len(people); k++ {
		left := len(people) - i
		roll := seededSample(b.Seed, "family/kind", k) % 100
		switch {
		case roll < 25 && left >= 3 && childrenLeft > 0:
			kids := 1 + int(seededSample(b.Seed, "family/children", k)%maxChildren)
			kids = min(kids, left-2, childrenLeft)
			childrenLeft -= kids
			household := people[i : i+2+kids]
			b.marry(household[0], household[1])
			for _, child := range household[2:] {
				b.raise(household[0], household[1], child)
			}
			keep[homeOf[household[0]]] = true
			b.shareHome(homeOf[household[0]], household)
			i += 2 + kids
		case roll < 45 && left >= 2:
			b.marry(people[i], people[i+1])
			keep[homeOf[people[i]]] = true
			b.shareHome(homeOf[people[i]], people[i:i+2])
			i += 2
		case roll < 60 && left >= 2:
			b.date(people[i], people[i+1])
			keep[homeOf[people[i]]], keep[homeOf[people[i+1]]] = true, true
			i += 2
		default:
			keep[homeOf[people[i]]] = true
			i++
		}
	}
	var homes []Home
	for i, h := range b.Homes {
		if keep[i] {
			homes = append(homes, h)
		}
	}
	b.Homes, b.homeIndex, b.residentIndex = homes, nil, nil // The indexes of homes are made again (home.go).
	return b.familyNames()
}

// marry makes two people a married couple.
func (b *Town) marry(a, c string) {
	b.tie(a, c, "married")
	for _, pair := range [][2]string{{a, c}, {c, a}} {
		e := b.Entities[pair[0]]
		e.Partner, e.Married = pair[1], true
		b.Entities[pair[0]] = e
	}
}

// date makes two people a couple who are dating.
func (b *Town) date(a, c string) {
	b.tie(a, c, "dating")
	for _, pair := range [][2]string{{a, c}, {c, a}} {
		e := b.Entities[pair[0]]
		e.Partner = pair[1]
		b.Entities[pair[0]] = e
	}
}

// raise makes child the child of two parents.
func (b *Town) raise(mother, father, child string) {
	b.tie(mother, child, "family")
	b.tie(father, child, "family")
	e := b.Entities[child]
	e.Parents = []string{mother, father}
	slices.Sort(e.Parents)
	b.Entities[child] = e
}

// tie gives two people the affection and trust a bond starts with, both ways.
func (b *Town) tie(a, c, bond string) {
	for _, pair := range [][2]string{{a, c}, {c, a}} {
		e := b.Entities[pair[0]]
		level := startingBond[bond]
		if bond == "family" {
			level = b.rangeFor("family/warmth/"+pair[0]+"/"+pair[1], 1, maxAffection)
		}
		e.Affection, e.Trust = setLevel(e.Affection, pair[1], level), setLevel(e.Trust, pair[1], startingBond[bond])
		e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, pair[1], b.affectionStepOf(pair[0]))
		e.TrustFade = b.renewed(e.TrustFade, e.Trust, pair[1], b.trustStep())
		b.Entities[pair[0]] = e
	}
}

func setLevel(levels map[string]int, toward string, level int) map[string]int {
	next := map[string]int{toward: level}
	for k, v := range levels {
		if k != toward {
			next[k] = v
		}
	}
	return next
}

// shareHome moves a household into one home: a house for a family, an
// apartment for a couple. The others' homes are given up.
func (b *Town) shareHome(i int, household []string) {
	h := &b.Homes[i]
	h.Members = slices.Clone(household)
	slices.SortFunc(h.Members, b.byTownsfolkNumber)
	h.Owner = h.Members[0]
	h.FloorID = h.Owner + "-home"
	kind := apartmentHome
	if len(household) > 2 {
		kind = houseHome
	}
	h.Kind = kind
	h.Cells = b.homePlan(kind, h.FloorID, &h.Entry)
	if h.Room != "" {
		h.Cells = b.roomCells(h) // building_room.go
	}
	b.addUpstairs(h, nil) // A family's house has its bedrooms upstairs (upstairs.go).
	for _, id := range household {
		e := b.Entities[id]
		e.Placement = Placement{Cell: h.Entry}
		b.Entities[id] = e
	}
}

// homePlan lays out a townsperson's home of this kind, with its arrival square.
func (b *Town) homePlan(kind, floor string, entry *CellPosition) [][]TownCell {
	cells := newCells(roomHeight)
	for y, line := range homeStyles[kind].plan {
		for x, tile := range line {
			cells[y][x] = TownCell{SpaceID: floor, Wall: tile == '#'}
			if tile == 'e' {
				*entry = CellPosition{FloorID: floor, X: x, Y: y}
			}
		}
	}
	return cells
}

func (b *Town) byTownsfolkNumber(x, y string) int {
	return townsfolkNumber(x) - townsfolkNumber(y)
}

func townsfolkNumber(id string) int {
	_, n, _ := strings.Cut(id, townsfolkPrefix)
	var number int
	fmt.Sscan(n, &number)
	return number
}

// familyNames gives a married couple and their children one family name, the
// first partner's, keeping every name in town different.
func (b *Town) familyNames() error {
	used, firsts := map[string]bool{}, map[string]int{}
	for _, e := range b.Entities {
		used[e.Name] = true
		first, _, _ := strings.Cut(e.Name, " ")
		firsts[first]++
	}
	given := b.givenNameList()
	for _, h := range b.Homes {
		if len(h.household()) < 2 {
			continue
		}
		_, family, _ := strings.Cut(b.Entities[h.Owner].Name, " ")
		for _, id := range h.household()[1:] {
			e := b.Entities[id]
			first, _, _ := strings.Cut(e.Name, " ")
			name := first + " " + family
			// Another first name if the whole name is taken, or, while the
			// list allows, if someone else already has this first name.
			taken := func(name string, try uint64) bool {
				given, _, _ := strings.Cut(name, " ")
				shared := firsts[given] > 1 || given != first && firsts[given] > 0
				return used[name] && name != e.Name || shared && try < firstNameTries
			}
			for try := uint64(0); taken(name, try); try++ {
				if try == firstNameTries+16 {
					return fmt.Errorf("the name lists are too short for this town's families")
				}
				name = pickName(given, seededSample(b.Seed, "name/family-given/"+id, try)).Name + " " + family
			}
			if name != e.Name {
				delete(used, e.Name)
				used[name] = true
				was, _, _ := strings.Cut(e.Name, " ")
				now, _, _ := strings.Cut(name, " ")
				firsts[was]--
				firsts[now]++
				e.Name = name
				b.Entities[id] = e
			}
		}
	}
	return nil
}

// related reports whether two people are married, or parent and child.
func (b *Town) related(a, c string) bool {
	x, y := b.Entities[a], b.Entities[c]
	return x.Married && x.Partner == c || slices.Contains(x.Parents, c) || slices.Contains(y.Parents, a)
}

// Ties describes someone's partner and family, for developer tools: “married
// to Hazel Puddlefoot; parent of Pip Puddlefoot”.
func (b *Town) Ties(id string) string {
	e := b.Entities[id]
	var ties []string
	switch {
	case e.Married:
		ties = append(ties, "married to "+b.namedAs(e.Partner))
	case e.Partner != "":
		ties = append(ties, "dating "+b.namedAs(e.Partner))
	}
	if len(e.Parents) > 0 {
		ties = append(ties, "child of "+b.Entities[e.Parents[0]].Name+" and "+b.Entities[e.Parents[1]].Name)
	}
	var children []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if child := b.TownsfolkID(n); slices.Contains(b.Entities[child].Parents, id) {
			children = append(children, b.Entities[child].Name)
		}
	}
	if len(children) > 0 {
		ties = append(ties, "parent of "+strings.Join(children, ", "))
	}
	return strings.Join(ties, "; ")
}

// isChild reports whether a townsperson is a child.
func (b *Town) isChild(id string) bool { return len(b.Entities[id].Parents) > 0 }

// Household order follows town IDs. Children can precede either parent.
// A divorce ends the marriage, never the family or the children's home.
func (b *Town) validHousehold(members []string) error {
	if len(members) == 1 {
		return nil
	}
	var adults []string
	for _, m := range members {
		if !b.isChild(m) {
			adults = append(adults, m)
		}
	}
	if len(adults) != 2 {
		if b.closeCompany() && len(adults) >= 3 && len(adults) == len(members) {
			return nil
		}
		return fmt.Errorf("invalid household of %d", len(members))
	}
	slices.Sort(adults)
	a, z := adults[0], adults[1]
	if b.Entities[a].Partner != z && !b.Entities[a].Bonds[z].Former {
		return fmt.Errorf("unrelated household %q and %q", a, z)
	}
	for _, m := range members {
		if m != a && m != z && !slices.Equal(b.Entities[m].Parents, adults) {
			return fmt.Errorf("invalid household for %q", m)
		}
	}
	return nil
}

func (b *Town) validFamilies() error {
	for id, e := range b.Entities {
		if e.Partner == "" && !e.Married && len(e.Parents) == 0 {
			continue
		}
		if e.Kind != Actor {
			return fmt.Errorf("invalid family for %q", id)
		}
		p := b.Entities[e.Partner]
		ok := e.Partner != "" && e.Partner != id && p.Kind == Actor
		if e.Partner != "" && (!ok || p.Partner != id || p.Married != e.Married || len(e.Parents) > 0) {
			return fmt.Errorf("invalid partner for %q", id)
		}
		if e.Married && e.Partner == "" {
			return fmt.Errorf("married to nobody: %q", id)
		}
		// Sharing a home is a separate decision.
		if len(e.Parents) > 0 && (len(e.Parents) != 2 || e.Parents[0] == e.Parents[1] || b.homeOf(id) == nil || !b.homeOf(id).livesIn(e.Parents[0]) || !b.homeOf(id).livesIn(e.Parents[1])) {
			return fmt.Errorf("%q doesn't live with their parents", id)
		}
		if len(e.Parents) > 0 {
			if len(e.Parents) != 2 {
				return fmt.Errorf("invalid parents for %q", id)
			}
			a, c := b.Entities[e.Parents[0]], b.Entities[e.Parents[1]]
			if len(e.Parents) != 2 || !slices.IsSorted(e.Parents) || (!a.Married || a.Partner != e.Parents[1] || c.Partner != e.Parents[0]) && !a.Bonds[e.Parents[1]].Former || len(a.Parents) > 0 {
				return fmt.Errorf("invalid parents for %q", id)
			}
		}
	}
	for i := range b.Businesses {
		if b.isChild(b.Businesses[i].Worker) {
			return fmt.Errorf("a child works at the %s", b.Businesses[i].Kind)
		}
	}
	return nil
}
