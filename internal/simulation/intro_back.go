// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Names swapped (owner's read of the talk printouts, 24 December 2026: two
// strangers met and "no names are swapped"). Someone who has just been told
// a newcomer's name gives their own in turn, a minute or so after, if the
// one who introduced themselves is still beside them and doesn't know them
// yet. The same for everyone: the player introduces themselves back from
// the menu, by the same act.

// introBackWithin is how many minutes after an introduction the name comes back.
const introBackWithin = 3

// introBackTurn is a townsperson giving their own name to someone who has
// just introduced themselves to them.
func (b *Town) introBackTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	if id == b.playerID() || e.Kind != Actor || !e.aware() {
		return spatialEffect{}, false
	}
	notes := b.Notebooks[id]
	for i := len(notes) - 1; i >= 0; i-- {
		n := notes[i]
		if tick-n.Tick > introBackWithin {
			break
		}
		if n.Action != ActionIntroduce || n.Subject == "" || n.Subject == id {
			continue
		}
		other := n.Subject
		if b.introducedTo(other, id) || b.knowsGreeting(other, id) || !b.Entities[other].aware() || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) {
			return spatialEffect{}, false
		}
		effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionIntroduce, Args: ActionArgs{Target: other}})
		return effect, failure == nil && effect.kind != ""
	}
	return spatialEffect{}, false
}
