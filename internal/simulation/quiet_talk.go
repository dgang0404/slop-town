// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Everyday exchanges, step two: quieter scene notes (owner decision,
// 8 December 2026). From quietTalkVersion, while someone is talking, the
// terminal holds back who came into view, who went out of sight and where
// people now stand, and tells what changed once the talk pauses. Faces,
// expressions and what people do are still told as they happen.
const quietTalkVersion = 217

// HoldsSceneDuringTalk reports whether minor scene changes wait until a
// conversation pauses.
func (b *Town) HoldsSceneDuringTalk() bool {
	return b != nil && b.ContentVersion >= quietTalkVersion
}
