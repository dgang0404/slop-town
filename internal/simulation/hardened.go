// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Hardened by tragedy (docs/plans/inner-life.md, step 8). Only in a town a
// pack made with the death theme: each death someone hears of hardens them a
// little, and the next one lowers their mood a step less than it would have.
//   - Everyone who hears of a death counts it, even someone calm who didn't
//     care for the person and felt nothing.
//   - It hardens them three times at most. A death at home still takes them
//     close to the bottom.
//   - It is hidden like everything else; profile shows it.
const (
	hardenedVersion = 90
	maxHardened     = 3
)

// hardens reports whether deaths harden people in this town.
func (b *Bakery) hardens() bool {
	return b.ContentVersion >= hardenedVersion && b.allows(ThemeDeath)
}

// hardenedSteps is how many steps a death lowers someone's mood, given how
// many they've heard of before.
func (b *Bakery) hardenedSteps(id string, steps int) int {
	if !b.hardens() {
		return steps
	}
	return max(steps-b.Entities[id].Hardened, 0)
}

// HardenedOf is how many deaths have hardened someone, for developer tools.
func (b *Bakery) HardenedOf(id string) int { return b.Entities[id].Hardened }

func (b *Bakery) validHardened(id string, e SpatialEntity) error {
	if e.Hardened != 0 && (!b.hardens() || e.Kind != Actor || e.Hardened < 0 || e.Hardened > maxHardened) {
		return fmt.Errorf("invalid hardening for %q", id)
	}
	return nil
}
