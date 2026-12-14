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
	if saved.Version != 1 || b == nil || b.GeneratorVersion < 1 || b.GeneratorVersion > 4 || b.ContentVersion < 1 || b.ContentVersion > latestContentVersion ||
		b.ContentVersion > latestTableVersion && b.ContentVersion < latestContentVersion || // A town from before the clean-up.

		(b.GeneratorVersion >= 3 && b.ContentVersion >= workroomRoundsVersion && b.GeneratorVersion != 4) {
		return nil, fmt.Errorf("unsupported bakery snapshot or content version")
	}
	if clock == nil || b.WorldID != world || b.Seed != clock.seed || clock.draws["geography"] != 1 {
		return nil, fmt.Errorf("bakery does not match the committed world and clock")
	}
	if b.GeneratorVersion >= 2 && (b.ContentVersion < phoneContentVersion || clock.draws["furnishing"] != 5) {
		return nil, fmt.Errorf("invalid furnished bakery version or stream")
	}
	if b.Mystery != nil && b.Mystery.FearTick > clock.Tick() {
		return nil, fmt.Errorf("fear onset is in the future")
	}
	for _, game := range b.Contests {
		if game.Started > clock.Tick() {
			return nil, fmt.Errorf("game starts in the future")
		}
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	prefix := url.PathEscape(world) + "/"
	if b.GeneratorVersion >= 3 && !b.validWorkroom(prefix) {
		return nil, fmt.Errorf("invalid saved workroom")
	}
	if b.GeneratorVersion == 4 {
		order := b.Entities[prefix+"order"]
		tool := b.Entities[order.RequestedItem]
		if order.Kind != Item || order.Portable || order.Placement != b.Entities[prefix+"workbench"].Placement || tool.Kind != Item || !tool.Portable {
			return nil, fmt.Errorf("invalid workroom supply order")
		}
	}
	if b.ContentVersion >= secondTableVersion && !b.validSecondTable(prefix) {
		return nil, fmt.Errorf("missing second table")
	}
	starts := map[string]int{}
	if b.ContentVersion >= outgoingVersion {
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
		if b.ContentVersion >= tableWaysVersion {
			want = middleOutgoing
			if b.sized() && b.Town != "" {
				if start := b.Entities[prefix+"player"].OutgoingStart; start != 0 {
					want = start
				}
			}
		}
		if b.Entities[prefix+"player"].Outgoing != want+b.Entities[prefix+"player"].Grown {
			return nil, fmt.Errorf("invalid outgoing level for the player")
		}
		starts[prefix+"player"] = want
		if b.ContentVersion >= workerOutgoingVersion {
			for _, post := range b.staffPosts() {
				role := post.LocalID()
				start := b.workerOutgoing(role)
				if b.Entities[prefix+role].Outgoing != start+b.Entities[prefix+role].Grown {
					return nil, fmt.Errorf("invalid outgoing level for the %s", role)
				}
				starts[prefix+role] = start
			}
		}
	}
	for id, e := range b.Entities {
		if err := b.validateGrowth(id, e, starts[id]); err != nil {
			return nil, err
		}
	}
	if b.ContentVersion >= phoneContentVersion && (b.Entities[prefix+"street-phone"].Kind != Telephone || b.Entities[prefix+"bakery-phone"].Kind != Telephone) {
		return nil, fmt.Errorf("missing telephone")
	}
	if b.ContentVersion >= plantContentVersion {
		if b.Entities[prefix+"mint"].Kind != Planter {
			return nil, fmt.Errorf("missing mint planter")
		}
		for id, e := range b.Entities {
			if e.Kind == Planter && !e.Growth.valid(clock.Tick(), b.leafDelay(id), b.regrowthDelay(id), b.ContentVersion >= regrowthContentVersion) {
				return nil, fmt.Errorf("invalid saved growth for %q", id)
			}
		}
	}
	if b.ContentVersion >= notebookContentVersion && !b.usesCatalogJobs() {
		porter := b.Entities[b.firstWorker("porter")]
		if porter.Kind != Actor || !b.isFloorCell(porter.Placement.Cell) {
			return nil, fmt.Errorf("invalid saved porter")
		}
	}
	if err := b.validateCorrespondence(clock.Tick()); err != nil {
		return nil, err
	}
	if err := b.validateNotebooks(clock.Tick()); err != nil {
		return nil, err
	}
	if b.ContentVersion >= residentContentVersion && !b.usesCatalogJobs() {
		baker := b.Entities[b.firstWorker("baker")]
		if baker.Kind != Actor || !b.isFloorCell(baker.Placement.Cell) {
			return nil, fmt.Errorf("invalid saved baker")
		}
	}
	required := map[string]EntityKind{"player": Actor, "door": Door}
	if b.SupplyHolder == "" {
		if b.sized() {
			return nil, fmt.Errorf("missing supply holder")
		}
		required["crate"] = Container
		required["spoon"] = Item
	} else if b.SupplyHolder != prefix+"object-1" || b.Entities[b.SupplyHolder].Kind != Container || b.Entities[b.startingUtensilID()].Kind != Item {
		return nil, fmt.Errorf("invalid supply holder")
	}
	for name, kind := range required {
		if b.Entities[prefix+name].Kind != kind {
			return nil, fmt.Errorf("invalid saved bakery entity %q", name)
		}
	}
	// Unmarshal alone accepts duplicate keys and pads or truncates fixed arrays.
	canonical, err := b.Snapshot()
	if err != nil || !bytes.Equal(data, canonical) {
		return nil, fmt.Errorf("invalid canonical bakery snapshot")
	}
	return b, nil
}
