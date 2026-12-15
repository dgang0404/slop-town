package simulation

import (
	"bytes"
	"net/url"
	"reflect"
	"sort"
	"testing"
)

// makeTown makes the seed's full village for a world, and checks it is valid.
func makeTown(t *testing.T, world string, timeline *Timeline) *Town {
	t.Helper()
	b, err := fullTown(TownSetup{}).Generate(world, timeline)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	return b
}

// heldItem is an item that starts inside a container, and that container,
// whatever the seed put where.
func heldItem(t *testing.T, b *Town) (item, holder string) {
	t.Helper()
	var ids []string
	for id, e := range b.Entities {
		if e.Kind == Item && e.Placement.HolderID != "" && b.Entities[e.Placement.HolderID].Kind == Container {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		t.Fatal("no item starts in a container")
	}
	sort.Strings(ids)
	return ids[0], b.Entities[ids[0]].Placement.HolderID
}

// wallCell is a wall square on the player's floor.
func wallCell(t *testing.T, b *Town, floor string) CellPosition {
	t.Helper()
	for y, row := range b.grid(floor) {
		for x, cell := range row {
			if cell.Wall {
				return CellPosition{floor, x, y}
			}
		}
	}
	t.Fatal("no wall on", floor)
	return CellPosition{}
}

func TestTownReproducesFromItsSeed(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{42, 43} {
		first, second := NewTimeline(seed), NewTimeline(seed)
		b := makeTown(t, "town", first)
		repeated := makeTown(t, "town", second)
		if !reflect.DeepEqual(b, repeated) || !bytes.Equal(snapshot(t, first), snapshot(t, second)) {
			t.Fatalf("seed %d did not reproduce the same state", seed)
		}
		if b.Seed != seed || b.ContentVersion != latestContentVersion || first.Tick() != 0 || first.draws["geography"] != 1 {
			t.Fatalf("unexpected generation state for seed %d: version %d, tick %d, draws %v", seed, b.ContentVersion, first.Tick(), first.draws)
		}
	}
}

func TestTownStreamIsolation(t *testing.T) {
	t.Parallel()
	clean, busy := NewTimeline(42), NewTimeline(42)
	draw(t, busy, "weather")
	a, b := makeTown(t, "one/two", clean), makeTown(t, "one/two", busy)
	if !reflect.DeepEqual(a, b) || busy.draws["weather"] != 1 || busy.draws["geography"] != 1 {
		t.Fatal("geography and weather interfered")
	}
	other := makeTown(t, "one%2Ftwo", NewTimeline(42))
	for id := range a.Entities {
		if _, found := other.Entities[id]; found {
			t.Fatalf("ID shared by distinct worlds: %s", id)
		}
	}
	before := snapshot(t, busy)
	if _, err := fullTown(TownSetup{}).Generate("one/two", busy); err == nil || !bytes.Equal(before, snapshot(t, busy)) {
		t.Fatal("regeneration should fail without consuming a draw")
	}
	late := NewTimeline(42)
	if err := late.Advance(1); err != nil {
		t.Fatal(err)
	}
	before = snapshot(t, late)
	if _, err := fullTown(TownSetup{}).Generate("town", late); err == nil || !bytes.Equal(before, snapshot(t, late)) {
		t.Fatal("late generation changed state or succeeded")
	}
}

func TestTownEffectivePosition(t *testing.T) {
	t.Parallel()
	b := makeTown(t, "town", NewTimeline(42))
	player := b.playerID()
	item, _ := heldItem(t, b)
	e := b.Entities[item]
	e.Placement = Placement{HolderID: player}
	b.Entities[item] = e
	pos, err := b.PositionOf(item)
	if err != nil || pos != b.Entities[player].Placement.Cell {
		t.Fatalf("carried %s at %+v, %v; the player is at %+v", item, pos, err, b.Entities[player].Placement.Cell)
	}
	t.Log(item, "carried at", pos)
}

func TestTownInvalidPlacements(t *testing.T) {
	t.Parallel()
	b := makeTown(t, "town", NewTimeline(42))
	player := b.playerID()
	item, holder := heldItem(t, b)
	floor := b.Entities[player].Placement.Cell.FloorID
	door := ""
	for id, e := range b.Entities {
		if e.Kind == Door && (door == "" || id < door) {
			door = id
		}
	}
	t.Log("item", item, "in", holder, "door", door, "floor", floor)
	for _, tc := range []struct {
		name, entity string
		parent       Placement
	}{
		{"two parents", item, Placement{Cell: CellPosition{floor, 0, 0}, HolderID: holder}},
		{"missing parent", item, Placement{}},
		{"missing holder", item, Placement{HolderID: url.PathEscape(b.WorldID) + "/missing"}},
		{"wrong holder kind", item, Placement{HolderID: door}},
		{"cycle", holder, Placement{HolderID: holder}},
		{"out of bounds", player, Placement{Cell: CellPosition{floor, -1, 2}}},
		{"foreign floor", player, Placement{Cell: CellPosition{"other/ground", 0, 2}}},
		{"wall", player, Placement{Cell: wallCell(t, b, floor)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := makeTown(t, "town", NewTimeline(42))
			entity := b.Entities[tc.entity]
			entity.Placement = tc.parent
			b.Entities[tc.entity] = entity
			if err := b.Validate(); err == nil {
				t.Fatal("accepted invalid placement")
			}
		})
	}
}

func TestTownInvalidReferences(t *testing.T) {
	t.Parallel()
	b := makeTown(t, "town", NewTimeline(42))
	item, _ := heldItem(t, b)
	for _, id := range []string{"elsewhere/thing", "town/", b.FloorID, b.StreetID} {
		b := makeTown(t, "town", NewTimeline(42))
		b.Entities[id] = b.Entities[item]
		if err := b.Validate(); err == nil {
			t.Fatalf("accepted invalid entity ID %q", id)
		}
	}
	b = makeTown(t, "town", NewTimeline(42))
	b.Cells[0][0].SpaceID = "town/unknown"
	if err := b.Validate(); err == nil {
		t.Fatal("accepted a cell in an unknown space")
	}
}
