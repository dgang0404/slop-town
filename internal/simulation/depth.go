// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// More roads through a mystery (docs/plans/depth.md). From depthVersion:
//   - Road 3, things. A weapon has a look, its build, that examining it shows
//     wherever it is: “It's a heavy marble block, with sharp corners.” The
//     pack's harms describe the wound's shape, so the body points at the
//     weapon by what it looks like, and a player can match the two without
//     anyone telling them. Older towns keep their pack text, saved with them.
const depthVersion = 99

// weaponLook is what examining a mystery weapon shows of its build, or "".
func (b *Bakery) weaponLook(e SpatialEntity) string {
	if b.ContentVersion < depthVersion || e.Weapon == "" {
		return ""
	}
	w, ok := b.weaponKind(e)
	if !ok || w.Look == "" {
		return ""
	}
	return "It's " + w.Look
}
