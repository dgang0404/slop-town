// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const workplaceStaffVersion = 121

var fixtureStaff = []catalog.StaffPost{{Role: "baker", Station: "inside"}, {Role: "porter", Station: "street"}}

func (b *Town) staffPosts() []catalog.StaffPost {
	if b.Staff != nil {
		return b.Staff
	}
	return fixtureStaff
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

// Practice modes keep their own content versions. The saved roster distinguishes
// new practice games from existing saves that use the original two workers.
func (b *Town) hasPracticeRoster() bool { return b.Town == "" && b.Staff != nil }

func (b *Town) usesCatalogJobs() bool {
	return b.ContentVersion >= jobDutyVersion || b.hasPracticeRoster()
}

func (b *Town) validateStaff() error {
	practice := b.hasPracticeRoster()
	if practice && (b.SupplyHolder == "" || b.ContentVersion < groupConversationVersion) {
		return fmt.Errorf("unexpected practice roster")
	}
	if b.ContentVersion < workplaceStaffVersion && !practice {
		if b.Staff != nil || b.WorkJobs != nil || b.BusinessDuty != nil {
			return fmt.Errorf("unexpected workplace staff")
		}
		return nil
	}
	if len(b.Staff) == 0 {
		return fmt.Errorf("missing workplace staff")
	}
	if b.usesCatalogJobs() {
		if err := validateShopDuty(b.BusinessDuty); err != nil {
			return err
		}
		if err := validateJobDefinitions(b.Staff, b.WorkJobs); err != nil {
			return err
		}
	}
	seen := make(map[string]bool)
	prefix := url.PathEscape(b.WorldID) + "/"
	numbered := b.ContentVersion >= workerIdentityVersion || practice
	for _, post := range b.Staff {
		if post.Role == "" || strings.Contains(post.Role, "/") || seen[post.LocalID()] || (post.Station != "inside" && post.Station != "street") {
			return fmt.Errorf("invalid workplace post for %q", post.Role)
		}
		if (numbered && workerNumber(post.PersonID) == 0) || (!numbered && post.PersonID != "") {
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
	inside := b.Entities[b.streetDoorID()].Placement
	inside.Cell.X++
	street := b.Entities[b.playerID()].Placement
	street.Cell.Y = roomHeight - 1
	for _, post := range b.staffPosts() {
		var at Placement
		switch post.Station {
		case "street":
			at = street
		case "inside":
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
