// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// befriend warms id to other until they like them.
func befriend(b *Town, id, other string) {
	for i := 0; i < 40 && !b.likes(id, other); i++ {
		b.warmTo(id, other)
	}
}
