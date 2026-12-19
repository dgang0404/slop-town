// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"bytes"
	"path/filepath"
	"sync"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The last committed state is kept between turns, so a turn needn't decode
// and check a whole town that this program wrote itself a moment ago. The
// save stays the authority: what's kept is used only while the save holds,
// byte for byte, what it was made from. A save changed by another program,
// or another file put in its place, is read and checked in full.
//
// Resolving a turn stages a new town and leaves the old one as it was, as
// the in-memory coordinator relies on too (simulation/coordinator.go).
type keptState struct {
	path        string
	scope       simulation.Scope
	clock, town []byte
	state       timelineState
	rows        map[rowKey]townRow // What town_rows.go last wrote; nil when not known.
	turns       int                // Turns taken since it was last read and checked in full.
}

// checkEvery is how many turns pass between full reads, so a town that has
// gone wrong is still caught within the hour.
const checkEvery = 60

var kept struct {
	sync.Mutex
	last *keptState
}

// holds reports whether this is what the save says.
func (k *keptState) holds(path string, scope simulation.Scope, clock, town []byte, sequence uint64) bool {
	return k != nil && k.path == path && k.scope == scope && k.state.sequence == sequence &&
		bytes.Equal(k.clock, clock) && bytes.Equal(k.town, town)
}

// keptFor gives the state kept for a save whose stored bytes are these.
func keptFor(path string, scope simulation.Scope, clock, town []byte, sequence uint64) *keptState {
	kept.Lock()
	defer kept.Unlock()
	if kept.last.holds(path, scope, clock, town, sequence) {
		return kept.last
	}
	return nil
}

func keep(k *keptState) {
	kept.Lock()
	defer kept.Unlock()
	kept.last = k
}

// savePath is one name for a save, however it was written.
func savePath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// keepWritten keeps what turns just written on top of was came to, unless
// it's time the save was read and checked in full again.
func keepWritten(next, was *keptState, turns int) {
	next.path, next.scope = was.path, was.scope
	if next.turns = was.turns + turns; next.turns < checkEvery && next.state.Town != nil {
		keep(next)
	}
}
