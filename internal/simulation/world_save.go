// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
)

// The version 1 encoding uses row-major cells and JSON's sorted entity keys.
// Keep the encoded fields and their order stable within this format version.
type townSnapshot struct {
	Version int   `json:"version"`
	Town    *Town `json:"town"`
}

func (b *Town) Snapshot() ([]byte, error) {
	return json.Marshal(townSnapshot{1, b})
}

func RestoreTown(data []byte, world string, clock *Timeline) (*Town, error) {
	var saved townSnapshot
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, err
	}
	b := saved.Town
	if saved.Version != 1 || b == nil || b.GeneratorVersion != 1 || b.ContentVersion < oldestSaveVersion || b.ContentVersion > latestContentVersion {
		return nil, fmt.Errorf("unsupported workplace snapshot or content version")
	}
	if clock == nil || b.WorldID != world || b.Seed != clock.seed || clock.draws["geography"] != 1 {
		return nil, fmt.Errorf("workplace does not match the committed world and clock")
	}
	if b.Mystery != nil && b.Mystery.FearTick > clock.Tick() {
		return nil, fmt.Errorf("fear onset is in the future")
	}
	for _, game := range b.Contests {
		if game.Started > clock.Tick() {
			return nil, fmt.Errorf("game starts in the future")
		}
	}
	// Unmarshal alone accepts duplicate keys and pads or truncates fixed arrays.
	canonical, err := b.Snapshot()
	if err != nil || !bytes.Equal(data, canonical) {
		return nil, fmt.Errorf("invalid canonical workplace snapshot")
	}
	// Earlier shop attacks left destroyed stock listed for sale. Keep it gone.
	for id, item := range b.Entities {
		if item.Kind == Item && item.Gone && item.ForSale != "" && item.Placement == (Placement{}) {
			item.ForSale = ""
			b.Entities[id] = item
		}
	}
	if err := b.readWorkforce(); err != nil { // The workplace's people, from its entry (workplace_staff.go).
		return nil, err
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	prefix := url.PathEscape(world) + "/"
	if !b.validSecondTable(prefix) {
		return nil, fmt.Errorf("missing second table")
	}
	starts := map[string]int{}

	for _, role := range tableRoles {
		start := seededOutgoing(seededSample(b.Seed, "confidence/"+role, 0))
		if b.Entities[prefix+role].Outgoing != start+b.Entities[prefix+role].Grown || clock.draws["confidence/"+role] != 1 {
			return nil, fmt.Errorf("invalid outgoing level for the %s", role)
		}
		starts[prefix+role] = start
	}
	// The player starts in the middle of the scale from tableWaysVersion,
	// unless a sized town drew their outgoing from the seed.
	want := 0

	want = middleOutgoing
	if b.Town != "" {
		if start := b.Entities[prefix+"player"].OutgoingStart; start != 0 {
			want = start
		}
	}

	if b.Entities[prefix+"player"].Outgoing != want+b.Entities[prefix+"player"].Grown {
		return nil, fmt.Errorf("invalid outgoing level for the player")
	}
	starts[prefix+"player"] = want

	// Everyone else starts where the seed put them, or where they were given
	// from outside (given.go), and grows from there like anyone.
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.isGiven(id) || b.livedBefore(id) {
			starts[id] = b.Entities[id].Outgoing - b.Entities[id].Grown
			continue
		}
		starts[id] = seededOutgoing(seededSample(b.Seed, "confidence/"+id, 0))
	}

	for id, e := range b.Entities {
		if err := b.validateGrowth(id, e, starts[id]); err != nil {
			return nil, err
		}
	}
	if b.Entities[prefix+"street-phone"].Kind != Telephone || b.Entities[b.workplaceFixtureID(phoneSlot)].Kind != Telephone {
		return nil, fmt.Errorf("missing telephone")
	}

	if b.Entities[prefix+"mint"].Kind != Planter {
		return nil, fmt.Errorf("missing mint planter")
	}
	for id, e := range b.Entities {
		if e.Kind == Planter && !e.Growth.valid(clock.Tick(), b.leafDelay(id), b.regrowthDelay(id), true) {
			return nil, fmt.Errorf("invalid saved growth for %q", id)
		}
	}

	if err := b.validTakenRounds(); err != nil {
		return nil, err
	}
	if err := b.validateCorrespondence(clock.Tick()); err != nil {
		return nil, err
	}
	if err := b.validateNotebooks(clock.Tick()); err != nil {
		return nil, err
	}
	required := map[string]EntityKind{"player": Actor}
	if b.Entities[b.workplaceDoorID()].Kind != Door { // The workplace's own door, on its plot (workplace_floor.go).
		return nil, fmt.Errorf("missing workplace door")
	}
	if b.SupplyHolder == "" {
		return nil, fmt.Errorf("missing supply holder")
	} else if b.SupplyHolder != b.workplaceFixtureID(suppliesSlot) || b.Entities[b.SupplyHolder].Kind != Container || b.Entities[b.startingUtensilID()].Kind != Item {
		return nil, fmt.Errorf("invalid supply holder")
	}
	for name, kind := range required {
		if b.Entities[prefix+name].Kind != kind {
			return nil, fmt.Errorf("invalid saved workplace entity %q", name)
		}
	}
	b.fillMissingGenitals() // A save from before bodies (body.go). After the canonical check: filling changes the snapshot.
	b.addScenery()          // So does a game begun before its trees (scenery.go).
	b.addComforts()         // A game begun before them gets them now (room_comforts.go).
	return b, nil
}
