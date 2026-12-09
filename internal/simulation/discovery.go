// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Discovery describes a target as it appeared in one recorded observation.
// A container's visible name is all a version-one receipt establishes about it.
type Discovery struct {
	Target    ObservedTarget
	Label     string // Includes visible details such as "closed" or "sitting".
	Location  DiscoveryLocation
	Bearing   string
	Landmark  string // A visible place across a threshold, recorded at the time.
	Container string
	Text      string // Original observation, including any unfamiliar wording.
	First     bool   `json:",omitempty"` // Seen as “a”, for the first time (first_sight.go).
}

type DiscoveryLocation string

const (
	LocationUnspecified DiscoveryLocation = "unspecified"
	LocationLandmark    DiscoveryLocation = "landmark"
	LocationHere        DiscoveryLocation = "here"
	LocationBearing     DiscoveryLocation = "bearing"
	LocationContainer   DiscoveryLocation = "container"
	LocationInventory   DiscoveryLocation = "inventory"
)
