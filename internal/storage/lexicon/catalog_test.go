// SPDX-License-Identifier: GPL-3.0-or-later
package lexicon

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Catalog lines keep their apostrophes. Seven rows had lost them (“Luis
// Moreau doesnt remember seeing you”), found replaying the asking printout.
func TestPatternsKeepApostrophes(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	missing := regexp.MustCompile(`(?i:\b(dont|doesnt|didnt|isnt|wasnt|arent|werent|couldnt|wouldnt|shouldnt|havent|hasnt|hadnt|youre|theyre|youve|theyve|weve|its you)\b)|\b(Im|Ive|Id|Youd)\b`)
	placeholder := regexp.MustCompile(`\{[^}]*\}`) // {werent} is filled in by the game.
	var ids []string
	for id := range c.patterns {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if body := c.patterns[id]; missing.MatchString(placeholder.ReplaceAllString(body, "")) {
			t.Errorf("%s: %q", id, body)
		}
	}
}

// No workplace staff role is called what the second table's people are, so
// “the clerk” is never two people.
func TestStaffRolesDontClashWithTheTable(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	for _, workplace := range c.workplaceKinds {
		w, err := Workplace(workplace, func(string) uint64 { return 0 })
		if err != nil || len(w.Staff) == 0 {
			t.Fatal(workplace, "has no staff", err)
		}
		for _, post := range w.Staff {
			if post.Role == "clerk" || post.Role == "guest" {
				t.Errorf("the %s has a %s", workplace, post.Role)
			}
		}
	}
	if len(c.workplaceKinds) == 0 {
		t.Fatal("no workplace kinds")
	}
}

// A town draws from these kinds of business, the five food places last
// (piece 6), and
// a big town's hands work at the workplace in its posts' roles and its
// other roles, each with its task (hands are drawn from both, staff.go).
func TestBigTownCareers(t *testing.T) {
	kinds, err := StreetBusinesses()
	if err != nil || len(kinds) != 73 || kinds[72].ID != "dentist" || kinds[71].ID != "laundry" || kinds[70].ID != "market-hall" || kinds[69].ID != "town-inn" || kinds[68].ID != "ice-cream-parlour" || kinds[67].ID != "observatory" || kinds[66].ID != "baths" || kinds[65].ID != "village-hall" || kinds[62].ID != "music-room" || kinds[64].ID != "sports-club" || kinds[59].ID != "goods-yard" || kinds[58].ID != "greenhouse" || kinds[53].ID != "farm" || kinds[56].ID != "press" || kinds[57].ID != "allotments" || kinds[46].ID != "fire-station" || kinds[47].ID != "builders-yard" || kinds[45].ID != "herb-shop" || kinds[48].ID != "arcade" || kinds[49].ID != "wood" || kinds[52].ID != "clay-pit" || kinds[9].ID != "library" || kinds[40].ID == "" {
		t.Fatal(len(kinds), err)
	}
	workplaces, err := WorkplaceKinds()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range workplaces {
		w, err := Workplace(kind, func(string) uint64 { return 0 })
		if err != nil {
			t.Fatal(kind, err)
		}
		for _, hand := range w.Hands {
			if hand.Duty == nil || w.Tasks[hand.Duty.Action].Verb == "" {
				t.Fatal(kind, hand.Job, "has no task")
			}
		}
	}
}

// Every craft's keeper has its own making work at its station's bench, with its own
// words and the stats it trains (full-town-cleanup.md, step 3, part 4,
// piece 4).
func TestCraftsHaveTheirMaking(t *testing.T) {
	kinds, err := StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	crafts := []string{"florist", "smithy", "tailor", "pottery", "print-shop", "cobbler", "carpenter", "bindery", "brewery", "chandler", "milliner",
		"upholsterer", "watchmaker", "jeweller", "locksmith", "sweet-shop", "tea-room", "cafe", "toyshop", "photographer", "pharmacy", "optician"}
	found := 0
	for _, k := range kinds {
		if !slices.Contains(crafts, k.ID) {
			continue
		}
		found++
		making := 0
		for _, task := range k.Work {
			w := task.Words
			if task.Duty.Kind != "making" || !slices.Contains(task.Roles, "") {
				continue // The keeper's craft; a cook or a pot washer may work the bench too.
			}
			making++
			if task.Duty.Equipment != "bench" || k.Station != "bench" || len(task.Duty.Practice) == 0 || w.Verb == "" || w.Doing == "" || w.Done == "" || w.Thing == "" ||
				!strings.HasPrefix(w.Rough, "You "+w.Verb+" "+w.Thing) || !strings.HasPrefix(w.Good, "You "+w.Verb+" "+w.Thing) || w.MinutesLeast < 1 || w.MinutesMost < w.MinutesLeast {
				t.Fatalf("%s: %+v", k.ID, task)
			}
		}
		if making != 1 {
			t.Fatal(k.ID, "has", making, "making tasks")
		}
	}
	if found != len(crafts) {
		t.Fatal("crafts in the catalog:", found)
	}
}

// No place or role in the catalog is without work: every street kind's
// keeper and each of its roles has exactly one task, worded whole, at a
// station the place has (full-town-cleanup.md, step 3, part 4, piece 5).
func TestEveryPlaceAndRoleHasWork(t *testing.T) {
	kinds, err := StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	roles, err := PlaceRoles()
	if err != nil {
		t.Fatal(err)
	}
	kindsOfWork := map[string]bool{}
	for _, k := range kinds {
		want := []string{""}
		for _, r := range roles[k.ID] {
			want = append(want, r.Role)
		}
		got := map[string]int{}
		for _, task := range k.Work {
			w, d := task.Words, task.Duty
			if w.Verb == "" || w.Doing == "" || w.Done == "" || w.Thing == "" || !strings.HasPrefix(w.Rough, "You "+w.Verb+" "+w.Thing) || !strings.HasPrefix(w.Good, "You "+w.Verb+" "+w.Thing) ||
				len(d.Practice) == 0 || (d.Equipment != k.Station && d.Equipment != "supplies" && d.Equipment != "entrance") {
				t.Fatalf("%s: %+v", k.ID, task)
			}
			for _, r := range task.Roles {
				got[r]++
			}
			if len(task.Roles) > 0 {
				kindsOfWork[d.Kind] = true
			}
		}
		for _, r := range want {
			if got[r] != 1 {
				t.Fatalf("%s's %q has %d tasks", k.ID, r, got[r])
			}
		}
		if len(got) != len(want) {
			t.Fatal(k.ID, "has work for roles it hasn't:", got)
		}
	}
	if len(kindsOfWork) != 6 {
		t.Fatal("not all six kinds of work on the street:", kindsOfWork)
	}
}

// The places added since step 12 began, and the crafts, have two kinds of work between their
// people, so a helper's shift isn't the keeper's over again, each with its own
// three moments (owner, 24 December 2026: "two or three tasks a place").
func TestNewPlacesHaveTwoKindsOfWork(t *testing.T) {
	kinds, err := StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	places := []string{"music-room", "dance-studio", "sports-club", "village-hall", "baths", "observatory",
		"tailor", "cobbler", "watchmaker", "smithy", "carpenter", "milliner", "photographer", "locksmith", "upholsterer", "bindery"}
	for _, k := range kinds {
		if !slices.Contains(places, k.ID) {
			continue
		}
		sorts := map[string]bool{}
		for _, task := range k.Work {
			if len(task.Roles) == 0 {
				continue
			}
			sorts[task.Duty.Kind] = true
			if len(task.Words.Moments) < 3 {
				t.Error(k.ID, task.Duty.Kind, "has", len(task.Words.Moments), "moments")
			}
		}
		if len(sorts) < 2 {
			t.Error(k.ID, "has only", sorts)
		}
		places = slices.DeleteFunc(places, func(p string) bool { return p == k.ID })
	}
	if len(places) > 0 {
		t.Error("not in the catalog:", places)
	}
}

// Every kind of place can be the player's workplace: it has its posts, jobs,
// stock and its four things (piece 6).
func TestEveryKindCanBeTheWorkplace(t *testing.T) {
	kinds, err := StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	draw := func(string) uint64 { return 0 }
	for _, k := range kinds {
		w, err := Workplace(k.ID, draw)
		if err != nil || len(w.Staff) == 0 || w.Stock.Name == "" {
			t.Fatal(k.ID, err, w.Staff, w.Stock)
		}
		for _, post := range w.Staff {
			if _, ok := w.Jobs[post.Role]; !ok {
				t.Fatal(k.ID, "has no job for its", post.Role)
			}
		}
		fixtures, err := RoomFixtures(k.ID, draw)
		placements := map[string]bool{}
		for _, f := range fixtures {
			placements[f.Placement] = true
		}
		if err != nil || len(placements) != 4 || !placements["bench"] || !placements["supplies"] || !placements["tool"] || !placements["phone"] {
			t.Fatal(k.ID, err, placements)
		}
		for _, post := range w.Staff {
			if post.Role == "clerk" || post.Role == "guest" {
				t.Fatal(k.ID, "has a", post.Role, "like the second table's")
			}
		}
	}
}

// A word in a list is put after a space, so none starts with an apostrophe
// ("Not that I 've heard."), found reading round 3's field printout.
func TestWordsDontStartWithAnApostrophe(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	for id, body := range c.patterns {
		if !strings.HasPrefix(id, "words-") {
			continue
		}
		for _, w := range strings.Split(body, "|") {
			if strings.HasPrefix(w, "'") || strings.HasPrefix(w, "’") {
				t.Errorf("%s: %q", id, w)
			}
		}
	}
}
