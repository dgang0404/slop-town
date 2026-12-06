// SPDX-License-Identifier: GPL-3.0-or-later
package catalog

// RoomFixture is one catalog furnishing placed when a location is generated.
type RoomFixture struct {
	ID          string
	EntityKind  string
	Placement   string
	Name        string
	CloseDetail string
}
