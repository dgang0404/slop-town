// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From shiftTalkVersion a worker who heard both circles answers a check-in
// with the shift's news (“Two trays.”) only when a coworker asked it. Before, the
// chef and the salesperson of a seed-11 confectionery overheard the player
// ask the guest “How are you holding up?” and each said “Two trays.” to the
// player: words told nowhere, that stopped the player's wait with a bare
// “You stop waiting.” (found reading a fresh ordinary day).
const shiftTalkVersion = 239

// shiftTalkTo reports whether a worker's answer to an overheard check-in may be said to its asker.
func (b *Town) shiftTalkTo(to string) bool {
	return b.ContentVersion < shiftTalkVersion || b.isStaffMember(to)
}
