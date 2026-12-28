// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Procedural towns (docs/plans/procedural-towns.md, step 1, owner decisions
// of 1 December 2026). Starting a new game, the player chooses how big the
// town is: a village (7 to 12 residents), a town (13 to 24), or a number of
// residents of their own up to MaxPopulation, which comes from measuring what
// a minute of town time costs (step 4, the measure developer tool).
//
// The baker, the porter, the guest and the clerk are four of the residents.
// The seed makes the rest, the townsfolk: each gets a name from the town's
// name lists, which content packs can change, and every trait and stat by the
// same rules as everyone else, from seed streams of their own, so a bigger
// town never changes the four. Each lives alone in a home of their own, a
// small apartment on its own floor plan, with a front door on the street
// (street.go), and goes out each day (outings.go). Families and more kinds of
// buildings are later steps.
const (
	townVersion = 73

	TownVillage = "village"
	TownTown    = "town"
	TownLarge   = "large"  // 150 to 200 residents (docs/plans/big-town.md, step 5).
	TownCity    = "city"   // 250 to 420.
	TownCustom  = "custom" // A number of residents the player chose.

	MinPopulation  = 7
	MaxPopulation  = 420 // The owner's sizes go up to 420 (docs/plans/big-town.md, step 5); 100 before.
	villageLargest = 12
	townLargest    = 24 // A town the seed sizes; a custom one can be bigger.
	largeLeast     = 150
	largeMost      = 200
	cityLeast      = 250
	cityMost       = 420

	townsfolkPrefix = "townsfolk-"
)

// firstNameTries is how many draws a new resident gets to find a first name
// nobody in town has. Only past it may a first name repeat.
const firstNameTries = 48

// NameEntry is one name on a name list. Its ID is what a mod's list can change.
type NameEntry struct {
	ID, Name string
	Rarity   string `json:",omitempty"` // How often it comes up: none is common (rarity.go).
}

// givenNames and familyNames are the base game's name lists: varied names
// from many places, ordinary and unusual alike (owner request, 2 December
// 2026: “the important part is they are varied”). They replace a list of
// whimsical English ones such as Tansy Mossgrove, a few of which stay.
// Each is one word, so a family's name is a person's last word.
var givenNames = []NameEntry{
	{ID: "maya", Name: "Maya"}, {ID: "daniel", Name: "Daniel"}, {ID: "amara", Name: "Amara"}, {ID: "luis", Name: "Luis"}, {ID: "priya", Name: "Priya"}, {ID: "samuel", Name: "Samuel"}, {ID: "mei", Name: "Mei"}, {ID: "omar", Name: "Omar"},
	{ID: "hana", Name: "Hana"}, {ID: "kofi", Name: "Kofi"}, {ID: "sofia", Name: "Sofia"}, {ID: "arjun", Name: "Arjun"}, {ID: "leila", Name: "Leila"}, {ID: "mateo", Name: "Mateo"}, {ID: "grace", Name: "Grace"}, {ID: "tomas", Name: "Tomas"},
	{ID: "aisha", Name: "Aisha"}, {ID: "kenji", Name: "Kenji"}, {ID: "nadia", Name: "Nadia"}, {ID: "diego", Name: "Diego"}, {ID: "fatima", Name: "Fatima"}, {ID: "ivan", Name: "Ivan"}, {ID: "zara", Name: "Zara"}, {ID: "elena", Name: "Elena"},
	{ID: "malik", Name: "Malik"}, {ID: "rosa", Name: "Rosa"}, {ID: "wei", Name: "Wei"}, {ID: "ingrid", Name: "Ingrid"}, {ID: "tariq", Name: "Tariq"}, {ID: "lucia", Name: "Lucia"}, {ID: "noah", Name: "Noah"}, {ID: "yuki", Name: "Yuki"},
	{ID: "sara", Name: "Sara"}, {ID: "ravi", Name: "Ravi"}, {ID: "anya", Name: "Anya"}, {ID: "marcus", Name: "Marcus"}, {ID: "imani", Name: "Imani"}, {ID: "felipe", Name: "Felipe"}, {ID: "nora", Name: "Nora"}, {ID: "hassan", Name: "Hassan"},
	{ID: "lina", Name: "Lina"}, {ID: "jonas", Name: "Jonas"}, {ID: "ama", Name: "Ama"}, {ID: "kai", Name: "Kai"}, {ID: "esther", Name: "Esther"}, {ID: "ahmed", Name: "Ahmed"}, {ID: "clara", Name: "Clara"}, {ID: "rahul", Name: "Rahul"},
	{ID: "julia", Name: "Julia"}, {ID: "emeka", Name: "Emeka"}, {ID: "mira", Name: "Mira"}, {ID: "pablo", Name: "Pablo"}, {ID: "ruth", Name: "Ruth"}, {ID: "sven", Name: "Sven"}, {ID: "leah", Name: "Leah"}, {ID: "dev", Name: "Dev"},
	{ID: "alma", Name: "Alma"}, {ID: "kwame", Name: "Kwame"}, {ID: "ana", Name: "Ana"}, {ID: "oskar", Name: "Oskar"}, {ID: "thaddeus", Name: "Thaddeus"}, {ID: "ottilie", Name: "Ottilie"}, {ID: "isolde", Name: "Isolde"}, {ID: "caspian", Name: "Caspian"},
	{ID: "anouk", Name: "Anouk"}, {ID: "oluwaseun", Name: "Oluwaseun"}, {ID: "xiomara", Name: "Xiomara"}, {ID: "leopold", Name: "Leopold"}, {ID: "saffron", Name: "Saffron"}, {ID: "wren", Name: "Wren"}, {ID: "bartholomew", Name: "Bartholomew"}, {ID: "soraya", Name: "Soraya"},
}

var familyNames = []NameEntry{
	{ID: "garcia", Name: "Garcia"}, {ID: "nguyen", Name: "Nguyen"}, {ID: "okafor", Name: "Okafor"}, {ID: "patel", Name: "Patel"}, {ID: "kim", Name: "Kim"}, {ID: "silva", Name: "Silva"}, {ID: "haddad", Name: "Haddad"}, {ID: "novak", Name: "Novak"},
	{ID: "mensah", Name: "Mensah"}, {ID: "rossi", Name: "Rossi"}, {ID: "tanaka", Name: "Tanaka"}, {ID: "kowalski", Name: "Kowalski"}, {ID: "fischer", Name: "Fischer"}, {ID: "rahman", Name: "Rahman"}, {ID: "murphy", Name: "Murphy"}, {ID: "johansson", Name: "Johansson"},
	{ID: "mendoza", Name: "Mendoza"}, {ID: "chowdhury", Name: "Chowdhury"}, {ID: "adeyemi", Name: "Adeyemi"}, {ID: "petrov", Name: "Petrov"}, {ID: "santos", Name: "Santos"}, {ID: "moreau", Name: "Moreau"}, {ID: "yilmaz", Name: "Yilmaz"}, {ID: "sato", Name: "Sato"},
	{ID: "lopez", Name: "Lopez"}, {ID: "ali", Name: "Ali"}, {ID: "cohen", Name: "Cohen"}, {ID: "brown", Name: "Brown"}, {ID: "osei", Name: "Osei"}, {ID: "kaur", Name: "Kaur"}, {ID: "dubois", Name: "Dubois"}, {ID: "bianchi", Name: "Bianchi"},
	{ID: "reyes", Name: "Reyes"}, {ID: "nakamura", Name: "Nakamura"}, {ID: "jensen", Name: "Jensen"}, {ID: "abebe", Name: "Abebe"}, {ID: "shah", Name: "Shah"}, {ID: "morales", Name: "Morales"}, {ID: "walsh", Name: "Walsh"}, {ID: "wong", Name: "Wong"},
	{ID: "hughes", Name: "Hughes"}, {ID: "castillo", Name: "Castillo"}, {ID: "lindqvist", Name: "Lindqvist"}, {ID: "farah", Name: "Farah"}, {ID: "torres", Name: "Torres"}, {ID: "popescu", Name: "Popescu"},
	{ID: "thistlewood", Name: "Thistlewood"}, {ID: "okonkwo", Name: "Okonkwo"}, {ID: "vasquez", Name: "Vasquez"}, {ID: "achterberg", Name: "Achterberg"}, {ID: "featherstone", Name: "Featherstone"}, {ID: "delacroix", Name: "Delacroix"}, {ID: "blackwood", Name: "Blackwood"}, {ID: "zielinski", Name: "Zielinski"},
}

// ParseTown reads a player's choice of town: village, town, or a number of
// residents from MinPopulation to MaxPopulation. Empty is today's workplace
// with its four residents.

// sized reports whether this is a sized town, with townsfolk, shops and a
// law, rather than a practice workplace or an older room. Since the old-save
// clean-up (docs/plans/law-and-combat.md), a sized town has every rule up to
// latestContentVersion; it was once a version check per feature.
func (b *Town) sized() bool { return b.ContentVersion >= townVersion }

func ParseTown(choice string) (size string, population int, err error) {
	switch choice {
	case "", TownVillage, TownTown, TownLarge, TownCity:
		return choice, 0, nil
	}
	n, err := strconv.Atoi(choice)
	if err != nil || n < MinPopulation || n > MaxPopulation {
		return "", 0, fmt.Errorf("a town is village, town, large, city, or %d to %d residents", MinPopulation, MaxPopulation)
	}
	return TownCustom, n, nil
}

// populationRange is how many residents a size of town can have.
func populationRange(size string) (least, most int) {
	switch size {
	case TownVillage:
		return MinPopulation, villageLargest
	case TownTown:
		return villageLargest + 1, townLargest
	case TownLarge:
		return largeLeast, largeMost
	case TownCity:
		return cityLeast, cityMost
	case TownCustom:
		return MinPopulation, max(MaxPopulation, measureCeiling)
	}
	return 0, 0
}

// NameLists are the townsfolk names a town without packs drew from the
// word store, kept with the save so later draws (children, stories) match.
type NameLists struct {
	Given, Family []NameEntry
}

// NamesFromWords reads the townsfolk names kept in the word store
// (words-given_names and words-family_names, names.sql), or nil.
func NamesFromWords(pattern func(string) (string, error)) (given, family []NameEntry) {
	read := func(id string) []NameEntry {
		body, err := pattern(wordListPrefix + id)
		if err != nil {
			return nil
		}
		var names []NameEntry
		seen := map[string]bool{}
		for name := range strings.SplitSeq(body, "|") {
			name = strings.TrimSpace(name)
			key := strings.ToLower(name)
			if name == "" || seen[key] || !ValidPackID(key) || len(names) == maxListEntries {
				continue
			}
			seen[key] = true
			names = append(names, NameEntry{ID: key, Name: name})
		}
		return names
	}
	if pattern == nil {
		return nil, nil
	}
	given, family = read("given_names"), read("family_names")
	if len(given) == 0 || len(family) == 0 {
		return nil, nil
	}
	return withRarity(given, read, "given_names"), withRarity(family, read, "family_names")
}

func (b *Town) givenNameList() []NameEntry {
	if b.Content != nil && len(b.Content.GivenNames) > 0 {
		return b.Content.GivenNames
	}
	if b.Names != nil && len(b.Names.Given) > 0 {
		return b.Names.Given
	}
	return givenNames
}

func (b *Town) familyNameList() []NameEntry {
	if b.Content != nil && len(b.Content.FamilyNames) > 0 {
		return b.Content.FamilyNames
	}
	if b.Names != nil && len(b.Names.Family) > 0 {
		return b.Names.Family
	}
	return familyNames
}

// townsfolkCount is how many residents the seed makes beyond the four.
func (b *Town) townsfolkCount() int {
	if b.Population == 0 {
		return 0
	}
	return b.Population - len(tableRoles) // The workplace's staff are townsfolk, hired (staff.go).
}

// TownsfolkID is the ID of the nth of the seed's residents, counting from 1.
func (b *Town) TownsfolkID(n int) string {
	return b.worldPrefix() + townsfolkPrefix + strconv.Itoa(n)
}

// addTownsfolk makes the town the player chose: its population, and a home
// and a person for each resident beyond the four.
func (b *Town) addTownsfolk(size string, population int) error {
	least, most := populationRange(size)
	switch {
	case least == 0:
		return fmt.Errorf("unknown town size %q", size)
	case b.ContentVersion != latestTableVersion || !b.MinuteClock:
		return fmt.Errorf("a town needs the second table and the minute clock")
	case size == TownCustom && (population < least || population > most):
		return fmt.Errorf("a town has %d to %d residents", least, most)
	case size != TownCustom:
		population = least + int(seededSample(b.Seed, "town/population", 0)%uint64(most-least+1))
	}
	b.ContentVersion = townVersion
	b.Town, b.Population = size, population
	given, family := b.givenNameList(), b.familyNameList()
	used, usedFirst := map[string]bool{}, map[string]bool{}
	for _, e := range b.Entities {
		used[e.Name] = true
	}
	street := b.Entities[b.playerID()].Placement.Cell
	draw := func(id string) (string, error) {
		for try := range uint64(firstNameTries + 16) {
			first := pickName(given, seededSample(b.Seed, "name/given/"+id, try))
			last := pickName(family, seededSample(b.Seed, "name/family/"+id, try))
			// A first name already in town is drawn again, unless the list
			// runs short (owner request, 2 December 2026).
			if full := first.Name + " " + last.Name; !used[full] && (!usedFirst[first.Name] || try >= firstNameTries) {
				used[full], usedFirst[first.Name] = true, true
				return full, nil
			}
		}
		return "", fmt.Errorf("the name lists are too short for a town of %d", population)
	}
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		name, err := draw(id)
		if err != nil {
			return err
		}
		home := Home{Kind: apartmentHome, Owner: id, FloorID: id + "-home", Outside: street, Cells: newCells(roomHeight)}
		for y, line := range homeStyles[apartmentHome].plan {
			for x, tile := range line {
				home.Cells[y][x] = TownCell{SpaceID: home.FloorID, Wall: tile == '#'}
				if tile == 'e' {
					home.Entry = CellPosition{FloorID: home.FloorID, X: x, Y: y}
				}
			}
		}
		person := SpatialEntity{Name: name, Kind: Actor, Placement: Placement{Cell: home.Entry}}
		person.Outgoing = seededOutgoing(seededSample(b.Seed, "confidence/"+id, 0))
		b.seedTraits(id, &person)
		b.Entities[id] = person
		b.Homes = append(b.Homes, home)
	}
	// The two at the table are people of the town too, with names from the
	// same lists, drawn after everyone else's so theirs change nothing
	// (docs/plans/full-town-cleanup.md, step 3, part 2).
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, role := range tableRoles {
		person, ok := b.Entities[prefix+role]
		if !ok {
			continue
		}
		name, err := draw(prefix + role)
		if err != nil {
			return err
		}
		person.Name = name
		b.Entities[prefix+role] = person
	}
	return nil // The workplace's staff are townsfolk, with names already (step 3, part 3).
}

// isTownsfolk reports whether an ID is one of the seed's residents.
func (b *Town) isTownsfolk(id string) bool {
	rest, inTown := strings.CutPrefix(id, b.worldPrefix())
	local, ok := strings.CutPrefix(rest, townsfolkPrefix)
	ok = ok && inTown
	n, err := strconv.Atoi(local)
	return ok && err == nil && n >= 1 && n <= b.townsfolkCount() && id == b.TownsfolkID(n)
}

// Resident is one person who lives in town, for developer tools.
type Resident struct {
	ID, Name, Home string
	Career         string // Such as “bookseller at the bookshop”, if they work.
	Ties           string // Such as “married to Hazel Puddlefoot”, if they have a partner or family.
	Dead           bool   // In a town made with the death theme (death.go).
}

// Census lists everyone who lives in town, the four first, for developer tools.
func (b *Town) Census() []Resident {
	var people []Resident
	for _, id := range b.residentIDs() {
		if !b.isTownsfolk(id) {
			person := Resident{ID: id, Name: b.Entities[id].Name, Dead: b.Entities[id].Dead}
			if h := b.homeOf(id); h != nil && b.castHome(h) {
				person.Home = "an " + h.Kind + " at " + b.Address(id) // A flat of their own (cast_homes.go).
			}
			people = append(people, person)
			continue
		}
		kind := b.homeOf(id).Kind
		home := "a " + kind
		if kind == apartmentHome {
			home = "an " + kind
		}
		if bz := b.overShop(b.homeOf(id)); bz != nil {
			home += " over the " + b.shopName(bz) // flats.go
		}
		if address := b.Address(id); address != "" {
			home += " at " + address
		}
		people = append(people, Resident{ID: id, Name: b.Entities[id].Name, Home: home, Career: b.Career(id), Ties: b.Ties(id), Dead: b.Entities[id].Dead})
	}
	return people
}

// TownSize is the size of town the player chose and how many live there, or
// "" for today's workplace.
func (b *Town) TownSize() (string, int) { return b.Town, b.Population }

func (b *Town) validTown() error {
	if b.Town == "" {
		return fmt.Errorf("a town needs its size") // A new game is a full town (docs/plans/full-town-cleanup.md).
	}
	least, most := populationRange(b.Town)
	if least == 0 || b.Population < least || b.Population > most {
		return fmt.Errorf("invalid town")
	}
	if b.Town != TownCustom {
		if want := least + int(seededSample(b.Seed, "town/population", 0)%uint64(most-least+1)); b.Population != want {
			return fmt.Errorf("the town's population doesn't match its seed")
		}
	}
	names := map[string]bool{}
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		if e.Kind != Actor || !plainText(e.Name, 81) || names[e.Name] || (e.Outgoing != seededOutgoing(seededSample(b.Seed, "confidence/"+id, 0))+e.Grown && !b.isGiven(id) && !b.livedBefore(id)) {
			return fmt.Errorf("invalid resident %q", id)
		}
		names[e.Name] = true
	}
	lives := map[string]int{}
	if b.Home != nil {
		if err := b.validGiven(b.Home); err != nil {
			return err
		}
	}
	if b.Home != nil && len(b.Home.Members) > 0 {
		if err := b.validHousehold(b.Home.Members); err != nil {
			return err
		}
		for _, m := range b.Home.Members {
			lives[m]++
		}
	}
	for _, h := range b.Homes {
		id := h.Owner
		kind := apartmentHome
		cast := b.castHome(&h)
		if err := b.validGiven(&h); err != nil {
			return err
		}
		if h.built() { // building_home.go
			if err := b.validBuilt(&h); err != nil {
				return err
			}
			kind = h.Kind
		} else if cast {
			if err := b.validCastHome(&h); err != nil {
				return err
			}
		} else if (h.Post != CellPosition{}) {
			return fmt.Errorf("invalid home for %q", id)
		} else {
			members := h.household()
			if h.Vacant {
				if len(h.Members) != 0 {
					return fmt.Errorf("occupied vacant home")
				}
			} else if h.given() {
				kind = h.Kind // As it was built, for whoever has it now.
			} else if len(h.Members) == 1 || !b.livedIn(&h) && (!slices.IsSortedFunc(members, b.byTownsfolkNumber) || members[0] != id) {
				return fmt.Errorf("invalid household for %q", id)
			}
			if err := b.validHousehold(members); !h.Vacant && err != nil {
				return err
			}
			if len(members) > 2 || h.Vacant && h.Kind == houseHome {
				kind = houseHome
			}
		}
		if h.Over != "" {
			if err := b.validFlat(&h); err != nil || cast || len(h.household()) > 2 && !h.OpenHouse { // flats.go
				return fmt.Errorf("invalid flat for %q", id)
			}
			kind = flatHome
		}
		for _, m := range h.household() {
			lives[m]++
		}
		if h.Kind != kind || !(b.townsperson(id) || cast || h.built()) || h.FloorID != id+"-home" && !b.livedIn(&h) && !h.built() || h.Host != "" || h.Reason != "" || len(h.Cells) != len(h.planRows(kind)) {
			return fmt.Errorf("invalid home for %q", id)
		}
		for y, line := range h.planRows(kind) {
			if len(h.Cells[y]) != len(line) {
				return fmt.Errorf("invalid home for %q", id)
			}
			for x, tile := range line {
				if h.Cells[y][x] != (TownCell{SpaceID: h.FloorID, Wall: tile == '#'}) {
					return fmt.Errorf("invalid home for %q", id)
				}
			}
		}
		if !h.onFloor(h.Entry.FloorID) || !b.isFloorCell(h.Entry) || !b.isFloorCell(h.Outside) || b.cellAt(h.Outside).SpaceID != b.StreetID {
			return fmt.Errorf("invalid way into the home of %q", id)
		}
		if err := b.validUpstairs(&h); err != nil { // upstairs.go
			return err
		}
	}
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); lives[id] != 1 && !b.livedBefore(id) {
			return fmt.Errorf("%q needs exactly one home", b.TownsfolkID(n))
		}
	}
	for id, e := range b.Entities {
		if strings.HasPrefix(id, url.PathEscape(b.WorldID)+"/"+townsfolkPrefix) && !b.isTownsfolk(id) && e.Kind == Actor {
			return fmt.Errorf("unexpected resident %q", id)
		}
	}
	return nil
}
