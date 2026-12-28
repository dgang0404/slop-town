// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

// Sneaking is ducking, on the ground: slow, low and quiet ("the speed I was
// walking at was a good stealth speed", the owner, 27 December 2026). Nobody
// hears it, and a slop that hasn't noticed anyone only sees it from close by,
// closer still from the side and from behind. The full check with its rolls and
// the eye on the screen are docs/plans/arcade-underslop.md, step 6. These
// distances are ours, next to 100 feet for someone who isn't sneaking.
const (
	sneakSeenFront  = 30.0
	sneakSeenSide   = 15.0
	sneakSeenBehind = 5.0
	sideWidth       = Turn(65536 / 3) // Beyond 120 degrees either side is behind.

	// A first blow from someone unnoticed is reckoned as the town's is
	// (internal/simulation/brawl_unseen.go): as easy to land as from a flank and
	// counted once with it, with no guard up in time, and half as much harm again.
	unseenHarder = 3 // Halves.
)

// Sneaking says whether they're keeping low and quiet.
func (p *Fighter) Sneaking() bool { return p.Ducking && p.Grounded }

// seenFrom is how near a slop has to be to see a player, if nothing is in the
// way.
func (c *Creature) seenFrom(p *Fighter) float64 {
	if c.awake || !p.Sneaking() {
		return noticeReach
	}
	switch b := c.bearing(p.Feet); {
	case within(b, frontWidth):
		return sneakSeenFront
	case within(b, sideWidth):
		return sneakSeenSide
	}
	return sneakSeenBehind
}

// unnoticed says whether somebody hadn't noticed anyone at a step, or since.
func (g *Game) unnoticed(o *Fighter, step int64) bool {
	c := g.creature(o.ID)
	return c != nil && (!c.awake || c.woke > step)
}
