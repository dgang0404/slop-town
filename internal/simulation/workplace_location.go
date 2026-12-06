// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const (
	workplaceLocationVersion = 120
	workplaceKindsVersion    = 125 // Multiple catalog baking-workplace kinds in new towns.
	bakeryFreePlayVersion      = 126 // Legacy “bakery” commands reach the saved starting workplace.
)

func (b *Bakery) workplaceKind() string {
	if b.InteriorKind != "" {
		return b.InteriorKind
	}
	return "bakery" // Existing saves and the historical fixture.
}

// The terminal submits a place name. Movement, events and remembered places
// use the location instance, just as they do for other businesses.
func (b *Bakery) resolveWorkplace(target string) string {
	if b.ContentVersion < workplaceLocationVersion || b.InteriorID == "" {
		return target
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	if target == prefix+"bakery" || target == prefix+"shop" {
		return b.InteriorID
	}
	if b.InteriorKind != "" && target == prefix+b.InteriorKind {
		return b.InteriorID
	}
	return target
}
