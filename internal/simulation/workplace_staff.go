// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func (b *Town) staffPosts() []catalog.StaffPost {
	return b.staff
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
	if len(b.staff) == 0 {
		return fmt.Errorf("missing workplace staff")
	}
	if err := validateShopDuty(b.BusinessDuty); err != nil {
		return err
	}
	if err := validateJobDefinitions(b.staff, b.WorkJobs); err != nil {
		return err
	}
	seen := make(map[string]bool)
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, post := range b.staff {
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

// The workplace's people live in its entry among the businesses, as a
// shop's do (full-town-cleanup.md, step 3, part 4, piece 3, piece 2): the
// keeper is its first post, the helpers its other posts and then its hands,
// each helper with a role, everyone with a station. Town-making hires the
// posts before the entry has its plot, so until then they wait in the
// town's working list, and adding the entry moves them in. Loading reads
// the working lists back from the entry.

// putWorkforce writes the workplace's posts and hands into its entry.
func (b *Town) putWorkforce() {
	bz := b.workplaceEntry()
	if bz == nil || len(b.staff) == 0 {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	bz.Worker, bz.Helpers, bz.Roles, bz.Stations = prefix+b.staff[0].LocalID(), nil, nil, []string{b.staff[0].Station}
	for _, post := range b.staff[1:] {
		bz.Helpers, bz.Roles, bz.Stations = append(bz.Helpers, prefix+post.LocalID()), append(bz.Roles, post.Role), append(bz.Stations, post.Station)
	}
	for _, h := range b.hands {
		bz.Helpers, bz.Roles, bz.Stations = append(bz.Helpers, h.ID), append(bz.Roles, h.Role), append(bz.Stations, h.Station)
	}
	bz.Job, bz.Posts = b.staff[0].Role, len(b.staff)
}

// readWorkforce reads the workplace's posts and hands back from its entry.
func (b *Town) readWorkforce() error {
	bz := b.workplaceEntry()
	if bz == nil {
		return fmt.Errorf("the workplace has no place on the street")
	}
	if err := validWorkforce(bz); err != nil {
		return err
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	people := staffOf(bz)
	b.staff, b.hands = nil, nil
	for i, id := range people {
		role := bz.Job
		if i > 0 {
			role = bz.Roles[i-1]
		}
		if i < bz.Posts {
			local, ok := strings.CutPrefix(id, prefix)
			if !ok {
				return fmt.Errorf("invalid workplace post %q", id)
			}
			b.staff = append(b.staff, catalog.StaffPost{PersonID: local, Role: role, Station: bz.Stations[i]})
			continue
		}
		b.hands = append(b.hands, Hand{ID: id, Role: role, Station: bz.Stations[i]})
	}
	return nil
}

// validWorkforce checks the workplace entry's people: a keeper, a role for
// each helper, a station for everyone, and at least the keeper's post.
func validWorkforce(bz *Business) error {
	if bz.Worker == "" || bz.Job == "" || len(bz.Roles) != len(bz.Helpers) || len(bz.Stations) != 1+len(bz.Helpers) || bz.Posts < 1 || bz.Posts > 1+len(bz.Helpers) {
		return fmt.Errorf("invalid workplace staff")
	}
	for _, s := range bz.Stations {
		if s != "prep" && s != "front" {
			return fmt.Errorf("invalid workplace station %q", s)
		}
	}
	return nil
}

// WorkplacePosts are the workplace's posts, keeper first, read from its
// entry: for tools and tests that read a save.
func (b *Town) WorkplacePosts() []catalog.StaffPost {
	if len(b.staff) > 0 {
		return slices.Clone(b.staff)
	}
	c := *b
	if c.readWorkforce() != nil {
		return nil
	}
	return c.staff
}
