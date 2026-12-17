// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func (b *Town) staffPosts() []catalog.StaffPost {
	return b.Staff
}

func (b *Town) staffRole(localID string) bool {
	return b.staffSlot(localID) > 0
}

// staffSlot is 1 for the first saved workplace post, 2 for the next, or 0.
func (b *Town) staffSlot(localID string) int {
	for i, post := range b.staffPosts() {
		if post.LocalID() == localID {
			return i + 1
		}
	}
	return 0
}

func (b *Town) validateStaff() error {
	if len(b.Staff) == 0 {
		return fmt.Errorf("missing workplace staff")
	}
	if err := validateShopDuty(b.BusinessDuty); err != nil {
		return err
	}
	if err := validateJobDefinitions(b.Staff, b.WorkJobs); err != nil {
		return err
	}
	seen := make(map[string]bool)
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, post := range b.Staff {
		if post.Role == "" || strings.Contains(post.Role, "/") || seen[post.LocalID()] || (post.Station != "prep" && post.Station != "front") {
			return fmt.Errorf("invalid workplace post for %q", post.Role)
		}
		if id := prefix + post.PersonID; !b.isTownsfolk(id) || b.isChild(id) { // Hired from the townsfolk (staff.go).
			return fmt.Errorf("invalid staff person ID %q", post.PersonID)
		}
		e := b.Entities[prefix+post.LocalID()]
		if e.Kind != Actor || !b.isFloorCell(e.Placement.Cell) {
			return fmt.Errorf("invalid workplace actor for %q", post.Role)
		}
		seen[post.LocalID()] = true
	}
	return nil
}

func (b *Town) addWorkplaceStaff() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	inside := b.Entities[b.playerID()].Placement // Until the workplace has its floor (workplace_floor.go).
	street := b.Entities[b.playerID()].Placement
	street.Cell.Y = roomHeight - 1
	for _, post := range b.staffPosts() {
		var at Placement
		switch post.Station {
		case "front": // By the door: the street, until the workplace has its floor.
			at = street
		case "prep":
			at = inside
		default:
			return fmt.Errorf("unknown starting station %q", post.Station)
		}
		id := prefix + post.LocalID()
		if _, exists := b.Entities[id]; exists || post.Role == "" || strings.Contains(post.Role, "/") {
			return fmt.Errorf("invalid workplace role %q", post.Role)
		}
		b.Entities[id] = SpatialEntity{Name: post.Role, Kind: Actor, Placement: at}
	}
	b.ContentVersion = notebookContentVersion
	return nil
}
