// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// The base game played alone (docs/printouts/README.md, 2 December 2026).
// Playing seed 42 without a mod, on the foundation only, showed what the
// base game still told badly. From foundationVersion:
//   - Waits. Someone the waiter already knows stops a long wait only by coming
//     right up to them, not by passing within three squares, and the wait says
//     who: “You stop waiting. Ruth Ali comes up to you.” When the hour waited
//     for arrives, that is what's said. Voices name the talk that stopped the
//     wait, not the bakery's own chatter heard first (long_wait.go, reread.go).
//   - Errands. Bringing someone what they asked for is a moment of both
//     characters' stories: “I brought the porter what they'd asked for.” and
//     “The player brought me what I'd asked for.” (beats.go).
//   - A held answer. Someone seated and watched who holds their answer to
//     “How are you holding up?” is seen not to answer straight away, instead
//     of the question going unremarked (dialogue.go).
const foundationVersion = 102
