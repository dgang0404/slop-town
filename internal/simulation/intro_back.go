// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Names swapped (owner's read of the talk printouts, 24 December 2026: two
// strangers met and "no names are swapped"). Someone who has just been told
// a newcomer's name gives their own in turn, a minute or so after, if the
// one who introduced themselves is still beside them and doesn't know them
// yet. The same for everyone: the player introduces themselves back from
// the menu, by the same act.

// introBackWithin is how many minutes after an introduction the name comes back.
const introBackWithin = 3

// ToldName is who last introduced themselves to someone, and when.
type ToldName struct {
	By string
	At int64
}

// toldName keeps who just introduced themselves to id.
func (b *Town) toldName(id, by string, tick int64) {
	e, ok := b.Entities[id]
	if !ok || e.Kind != Actor || id == by {
		return
	}
	e.ToldName = &ToldName{By: by, At: tick}
	b.Entities[id] = e
}

func validToldName(b *Town, id string, t *ToldName) error {
	if t == nil {
		return nil
	}
	if o, ok := b.Entities[t.By]; !ok || o.Kind != Actor || t.By == id || t.At < 0 {
		return fmt.Errorf("invalid name told to %q", id)
	}
	return nil
}

// introBackTurn is a townsperson giving their own name to someone who has
// just introduced themselves to them.
func (b *Town) introBackTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	e := b.Entities[id]
	t := e.ToldName
	if t == nil || id == b.playerID() || e.Kind != Actor || !e.aware() {
		return spatialEffect{}, false
	}
	if tick-t.At > introBackWithin {
		e.ToldName = nil // Gone past: the moment for it's over.
		b.Entities[id] = e
		return spatialEffect{}, false
	}
	other := t.By
	if b.introducedTo(other, id) || b.knowsGreeting(other, id) || !b.Entities[other].aware() || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) {
		return spatialEffect{}, false
	}
	effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionIntroduce, Args: ActionArgs{Target: other}})
	if failure != nil || effect.kind == "" {
		return spatialEffect{}, false
	}
	e.ToldName = nil
	b.Entities[id] = e
	effect.entity = e
	return effect, true
}
