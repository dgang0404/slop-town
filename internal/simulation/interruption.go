// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Interruption is something that stopped what the player was doing and leaves
// the next move to them, apart from what they only notice in passing. Line is
// as the turn's message says it.
type Interruption struct {
	By, Line   string
	NeedsReply bool   // An actual request, even from somebody just met.
	Who        string // Whoever spoke, when it was a person (day_blocks.go).
}

// What can stop the player.
const (
	StoppedByPerson = "person" // Someone speaks to them, or asks them to join in.
	StoppedByDanger = "danger" // They're struck or arrested, or an officer comes to them.
	StoppedByDuty   = "duty"   // A recruit is called to trouble.
	StoppedByShow   = "show"   // A show on the stage in front of them.
	StoppedByCall   = "call"   // A knock at their door, or a time they've agreed (door_knock.go, meet_to_play.go).
)
