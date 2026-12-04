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

func (b *Bakery) staffPosts() []catalog.StaffPost {
	if b.Staff != nil {
		return b.Staff
	}
	return fixtureStaff
}

func (b *Bakery) staffRole(localID string) bool {
	for _, post := range b.staffPosts() {
		if post.LocalID() == localID {
			return true
		}
	}
	return false
}

func (b *Bakery) validateStaff() error {
	if b.ContentVersion < workplaceStaffVersion {
		if b.Staff != nil {
			return fmt.Errorf("unexpected workplace staff")
		}
		return nil
	}
	if len(b.Staff) == 0 {
		return fmt.Errorf("missing workplace staff")
	}
	if b.ContentVersion >= jobDutyVersion {
		if err := validateShopDuty(b.BusinessDuty); err != nil {
			return err
		}
		if err := validateJobDefinitions(b.Staff, b.WorkJobs); err != nil {
			return err
		}
	}
	seen := make(map[string]bool)
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, post := range b.Staff {
		if post.Role == "" || strings.Contains(post.Role, "/") || seen[post.LocalID()] || (post.Station != "inside" && post.Station != "street") {
			return fmt.Errorf("invalid workplace post for %q", post.Role)
		}
		if b.ContentVersion >= workerIdentityVersion && workerNumber(post.PersonID) == 0 || b.ContentVersion < workerIdentityVersion && post.PersonID != "" {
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

func (b *Bakery) addWorkplaceStaff() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	inside := b.Entities[b.streetDoorID()].Placement
	inside.Cell.X++
	street := b.Entities[b.playerID()].Placement
	street.Cell.Y = bakeryHeight - 1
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
