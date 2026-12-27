// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func init() {
	if ApplyBundledLexicon == nil {
		ApplyBundledLexicon = func(setup *TownSetup) { *setup = townCatalog(*setup) }
	}
}

// townCatalog fills catalog callbacks sized towns need from version 127 onward.
func townCatalog(setup TownSetup) TownSetup {
	if setup.Workplace == nil {
		setup.Workplace = lexicon.Workplace
	}
	if setup.FoodCatalog == nil {
		setup.FoodCatalog = lexicon.Food
	}
	if setup.RoomFixtures == nil {
		setup.RoomFixtures = lexicon.RoomFixtures
	}
	if setup.Phrases == nil {
		setup.Phrases = lexicon.Pattern
	}
	if setup.Pronouns == nil {
		setup.Pronouns = lexicon.Pronouns
	}
	if setup.PlayerProfile == nil {
		setup.PlayerProfile = newcomerProfile
	}
	if setup.PlayerRoleAbilities == nil {
		setup.PlayerRoleAbilities = lexicon.PlayerRoleAbilities
	}
	if setup.CastIdentity == nil {
		setup.CastIdentity = lexicon.CastIdentity
	}
	if setup.Identities == nil {
		setup.Identities = lexicon.Identities
	}
	if setup.StreetBusinesses == nil {
		setup.StreetBusinesses = lexicon.StreetBusinesses
		setup.Settings = lexicon.Settings
		setup.RegionPlaces = lexicon.RegionPlaces
		setup.PlaceRoles = lexicon.PlaceRoles
	}
	if setup.VeganFood == nil {
		setup.VeganFood = lexicon.VeganFood
	}
	if setup.Wares == nil {
		setup.Wares = lexicon.Wares
		setup.Bugs = lexicon.Bugs
		setup.Crops = lexicon.Crops
	}
	return setup
}

// fullTown is a test's town: a full town from the seed, a village unless the
// setup asks for another size, with the word catalog. Tests build their
// scenes in it with people given from outside (given.go), not in the old
// practice workplace (docs/plans/full-town-cleanup.md).
func fullTown(setup TownSetup) TownSetup {
	if setup.Town == "" {
		setup.Town = TownVillage
	}
	return townCatalog(setup)
}

// castID is the ID of the one person in town called by a role's name, such
// as the baker or the porter: in a full town they're numbered townsfolk-like
// IDs, not town/baker. A test that needs someone the town hasn't got gives
// them (given.go).
func castID(t *testing.T, b *Town, name string) string {
	t.Helper()
	if slices.Contains(tableRoles, name) { // The two at the table have names of their own now.
		return url.PathEscape(b.WorldID) + "/" + name
	}
	found := ""
	for _, post := range b.staffPosts() { // So do the workplace's staff, found by role.
		if post.Role == name {
			if found != "" {
				t.Fatalf("two people called %q", name)
			}
			found = url.PathEscape(b.WorldID) + "/" + post.LocalID()
		}
	}
	if found != "" {
		return found
	}
	for id, e := range b.Entities {
		if e.Kind == Actor && e.Name == name {
			if found != "" {
				t.Fatalf("two people called %q", name)
			}
			found = id
		}
	}
	if found == "" {
		t.Fatalf("nobody called %q", name)
	}
	return found
}

// mustTown makes the setup's town on a seed, or fails the test.
func (setup TownSetup) mustTown(t *testing.T, seed int64) *Town {
	t.Helper()
	c, err := setup.NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c.town
}

// workerID is the workplace's i-th worker (0 for the first, where the baker
// was, 1 for the second, where the porter was), whatever the seed made their
// job: on some seeds the workplace isn't a workplace.
func workerID(t *testing.T, b *Town, i int) string {
	t.Helper()
	if i >= len(b.staff) || b.staff[i].PersonID == "" {
		t.Fatalf("the workplace has no worker %d", i)
	}
	return url.PathEscape(b.WorldID) + "/" + b.staff[i].PersonID
}

// fullFeelingsTown is the seed's full town on hard.
func fullFeelingsTown(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// midPlayer puts the player in the middle of the outgoing scale, as the
// practice workplace's player was: in a full town the seed puts them anywhere
// (seed 42's is very outgoing), and tests of the table's ways need the middle
// to show both sides.
func midPlayer(c *Coordinator) {
	e := c.town.Entities["town/player"]
	e.Outgoing, e.OutgoingStart, e.Leaning, e.Grown = middleOutgoing, middleOutgoing, 0, 0
	c.town.Entities["town/player"] = e
}

// freeTownspeople are the grown-up townsfolk outside the workplace's staff,
// who are hired from the townsfolk and may be at work (staff.go).
func freeTownspeople(b *Town) []string {
	var free []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); !b.isStaffMember(id) && !b.isChild(id) {
			free = append(free, id)
		}
	}
	return free
}

// freeTownsperson is the first of them.
func freeTownsperson(b *Town) string { return freeTownspeople(b)[0] }

// streetKind is a kind of place the seed's town has on its street, besides
// its workplace and the law's: a smaller town picks its places by seed from
// its setting (full-town-cleanup.md, step 4), so no one kind is sure to be
// there.
func streetKind(t *testing.T, setup TownSetup, seed int64) string {
	t.Helper()
	c, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	for i := range b.Businesses {
		if !b.isStation(&b.Businesses[i]) && !b.isWorkplace(&b.Businesses[i]) {
			return b.Businesses[i].Kind
		}
	}
	t.Fatal("the town has no street places")
	return ""
}

// newcomerProfile is the seed's player drawn as before there were locals:
// most tests are about how someone from out of town starts, and a local
// starts known (local_test.go tests a local with the catalog's own draw).
func newcomerProfile(draw func(string) uint64) (catalog.PlayerProfile, error) {
	p, err := lexicon.PlayerProfile(draw)
	if err != nil {
		return p, err
	}
	roles, err := lexicon.PlayerRoles()
	if err != nil {
		return p, err
	}
	roles = slices.DeleteFunc(roles, func(r catalog.PlayerRole) bool { return r.ID == LocalRole })
	r := roles[draw("role")%uint64(len(roles))]
	p.RoleID, p.Role = r.ID, r.Label
	return p, nil
}
