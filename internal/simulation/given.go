package simulation

import (
	"fmt"
	"sort"
)

// People given from outside (docs/plans/full-town-cleanup.md, step 1). A test,
// or a game carrying Slop Town inside it, can ask for people of its own in a
// town the seed has made: a name, how they're spoken of, a few traits fixed,
// and where they start. Each takes the place of one of the seed's grown-ups
// who doesn't work, so a given person is townsfolk to every rule, with a
// home, a family and everything else the seed gave them; only what was asked
// for is changed. Who they replace is the seed's pick.

// GivenPerson is one person asked for from outside.
type GivenPerson struct {
	Key      string         // How the asker finds them again (GivenID); not shown to anyone.
	Name     string         // Their full name, unique in town. Empty keeps the seed's.
	Pronouns string         // "she", "he" or "they". Empty keeps the seed's.
	Traits   map[string]int // curious, careful, warm, nerves, outgoing; the rest stay seeded.
	At       string         // Where they start: "street", a kind of place in town such as "bookshop", or "" for home.
	With     string         // Or start on the same square as someone or something: an earlier given person's key, or an ID in town. Overrides At.
	Seated   bool           // Start sitting down, rested.
}

// givenPronouns are the sets a given person can have.
var givenPronouns = map[string][3]string{
	"she":  {"she", "her", "her"},
	"he":   {"he", "him", "his"},
	"they": {"they", "them", "their"},
}

// addGiven puts the given people into the town. It runs last, once the town
// has its places and everyone has been seeded.
func (b *Town) addGiven(given []GivenPerson) error {
	if len(given) == 0 {
		return nil
	}
	spare := b.spareGrownUps("town/given")
	if len(spare) < len(given) {
		return fmt.Errorf("the town has %d grown-ups without work to be given, not %d: ask for a bigger town", len(spare), len(given))
	}
	used := map[string]bool{}
	for _, e := range b.Entities {
		used[e.Name] = true
	}
	b.Given = map[string]string{}
	for i, g := range given {
		if g.Key == "" || b.Given[g.Key] != "" {
			return fmt.Errorf("a given person needs a key of their own, not %q", g.Key)
		}
		id := b.TownsfolkID(spare[i])
		e := b.Entities[id]
		if g.Name != "" && g.Name != e.Name {
			if used[g.Name] {
				return fmt.Errorf("the name %q is taken", g.Name)
			}
			used[g.Name] = true
			e.Name = g.Name
		}
		if g.Pronouns != "" {
			p, ok := givenPronouns[g.Pronouns]
			if !ok {
				return fmt.Errorf("unknown pronouns %q", g.Pronouns)
			}
			e.PronounSubject, e.PronounObject, e.PronounPossessive = p[0], p[1], p[2]
		}
		names := make([]string, 0, len(g.Traits))
		for name := range g.Traits {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			v := g.Traits[name]
			switch {
			case name == "outgoing":
				e.Outgoing = v
			case name == "curious" || name == "careful" || name == "warm" || name == "nerves":
				*e.trait(name) = v
			default:
				return fmt.Errorf("unknown trait %q", name)
			}
		}
		switch {
		case g.With != "":
			with := b.Given[g.With]
			if with == "" {
				with = g.With
			}
			other, ok := b.Entities[with]
			if !ok || with == id || other.Placement.HolderID != "" || other.Placement.Cell.FloorID == "" {
				return fmt.Errorf("nothing to start beside called %q", g.With)
			}
			e.Placement = Placement{Cell: other.Placement.Cell}
		case g.At != "":
			at, err := b.givenStart(g.At)
			if err != nil {
				return err
			}
			e.Placement = Placement{Cell: at}
		}
		if e.Asleep && (g.With != "" || g.At != "") { // Put somewhere, so up: nobody's left asleep on the street.
			e.Asleep, e.WakeAt = false, 0
			b.woke(id, &e, b.now) // hunger.go
		}
		if g.Seated {
			e.Seated, e.Fatigue, e.Strides = true, 0, 0
		}
		b.Entities[id] = e
		b.Given[g.Key] = id
	}
	for i := range b.Homes { // A door reads by its household's name, which a given name may change.
		h := &b.Homes[i]
		if door, ok := b.Entities[h.Door]; ok {
			door.Name = b.doorName(h)
			b.Entities[h.Door] = door
		}
	}
	return nil
}

// givenStart is the square a given person starts on.
func (b *Town) givenStart(at string) (CellPosition, error) {
	if at == "street" {
		return b.Entities[b.playerID()].Placement.Cell, nil
	}
	for i := range b.Businesses {
		if b.Businesses[i].Kind == at {
			return b.Businesses[i].Entry, nil
		}
	}
	return CellPosition{}, fmt.Errorf("the town has no %q to start in", at)
}

// GivenID is the ID of the person given under a key, or "".
func (b *Town) GivenID(key string) string { return b.Given[key] }

// isGiven reports whether someone was given from outside, whose asked-for
// traits needn't match the seed's.
func (b *Town) isGiven(id string) bool {
	for _, given := range b.Given {
		if given == id {
			return true
		}
	}
	return false
}
