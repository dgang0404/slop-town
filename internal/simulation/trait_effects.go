// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// First effects of Warm, Careful and Curious (docs/plans/stats.md). Each end
// of a trait is worth having:
//   - Warm (7 or more) is liked sooner: whoever warms to them warms an extra step.
//   - Prickly (Warm 3 or less) is honest: they never make up a rumor.
//   - Careful (7 or more) gets more from practice: recovering from being worn
//     out by people raises their emotional endurance two steps, not one.
//   - Easygoing (Careful 3 or less) shrugs off conflict: being talked over,
//     cut in on or complained to costs them no extra strain.
//   - Curious (7 or more) notices more: they hear a conversation from one
//     square farther away.
//   - Set in their ways (Curious 3 or less) isn't taken in by a new story:
//     they never pass on a rumor they haven't checked.
//
// The same rules hold for the player, who starts in the middle of each.
const traitEffectsVersion = 61

func (b *Bakery) traitHigh(level int) bool {
	return b.ContentVersion >= traitEffectsVersion && level >= focusedLevel
}

func (b *Bakery) traitLow(level int) bool {
	return b.ContentVersion >= traitEffectsVersion && level != 0 && level <= calmLevel
}

func (b *Bakery) warm(id string) bool      { return b.traitHigh(b.Entities[id].Warm) }
func (b *Bakery) prickly(id string) bool   { return b.traitLow(b.Entities[id].Warm) }
func (b *Bakery) careful(id string) bool   { return b.traitHigh(b.Entities[id].Careful) }
func (b *Bakery) easygoing(id string) bool { return b.traitLow(b.Entities[id].Careful) }
func (b *Bakery) curious(id string) bool   { return b.traitHigh(b.Entities[id].Curious) }
func (b *Bakery) setInWays(id string) bool { return b.traitLow(b.Entities[id].Curious) }
