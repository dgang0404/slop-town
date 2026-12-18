// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Workplace names the starting workplace, including names supplied by a host.
func (b *Town) Workplace() string {
	if b == nil {
		return "workplace"
	}
	if b.InteriorName != "" {
		return b.InteriorName
	}
	return b.workplaceKind()
}

// nameWorkplacePhone names a new town's workplace phone for the workplace:
// “the confectionery phone”.
func (b *Town) nameWorkplacePhone() {
	id := b.workplaceFixtureID(phoneSlot)
	if e, ok := b.Entities[id]; ok {
		e.Name = b.Workplace() + " " + e.Name
		b.Entities[id] = e
	}
}
