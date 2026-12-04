// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const workplaceLocationVersion = 120

func (b *Bakery) workplaceKind() string {
	if b.InteriorKind != "" {
		return b.InteriorKind
	}
	return "bakery" // Existing saves and the historical fixture.
}

// The terminal submits a place name. Movement, events and remembered places
// use the location instance, just as they do for other businesses.
func (b *Bakery) resolveWorkplace(target string) string {
	if b.InteriorKind != "" && target == url.PathEscape(b.WorldID)+"/"+b.InteriorKind {
		return b.InteriorID
	}
	return target
}
