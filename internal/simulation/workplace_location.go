// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

func (b *Town) workplaceKind() string {
	if b.InteriorKind != "" {
		return b.InteriorKind
	}
	return "bakery" // Existing saves and the historical fixture.
}

// The terminal submits a place name. Movement, events and remembered places
// use the location instance, just as they do for other businesses.
func (b *Town) resolveWorkplace(target string) string {
	if b.InteriorID == "" {
		return target
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	switch target {
	case prefix + "bakery", prefix + "shop":
		return b.InteriorID
	}
	if b.InteriorKind != "" && (target == prefix+b.InteriorKind || target == prefix+b.Workplace()) { // By kind or by its name, "tea room".
		return b.InteriorID
	}
	return target
}
