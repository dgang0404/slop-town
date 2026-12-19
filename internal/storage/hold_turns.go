// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"bytes"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A long wait, a night's sleep or a walk is one command and many turns.
// While a save is held, the turns of a command that goes on by itself are
// written together, in order and in one transaction: at least once every
// holdFor, with the command's last turn, and before anything else reads the
// save. A turn that ends its command is always written before it's returned,
// so nothing is waiting once the player is asked for something.

// holdFor is the most real time a turn waits to be written, and so the most
// a program stopped in the middle of a long wait can lose.
const holdFor = time.Second

// storedTurn is one resolved turn, as it goes into the save.
type storedTurn struct {
	actor   string
	events  []simulation.Event
	receipt simulation.Receipt
}

type heldSave struct {
	path  string
	base  *keptState // What the save on disk holds. Nil when nothing is waiting.
	state timelineState
	turns []storedTurn
	since time.Time
	reads *sql.DB // For earlier receipts.
}

var held struct {
	sync.Mutex
	saves map[string]*heldSave
}

// HoldTurns lets one command's turns be written together until the returned
// function is called, which writes any still waiting. The caller is the
// only one playing this save in this program while it's held.
func HoldTurns(path string) (release func() error) {
	path = savePath(path)
	held.Lock()
	defer held.Unlock()
	if held.saves[path] != nil {
		return func() error { return nil } // Held already, by a command around this one.
	}
	h := &heldSave{path: path}
	if held.saves == nil {
		held.saves = map[string]*heldSave{}
	}
	held.saves[path] = h
	return func() error {
		err := h.write()
		if h.reads != nil {
			h.reads.Close()
		}
		held.Lock()
		defer held.Unlock()
		delete(held.saves, path)
		return err
	}
}

func heldFor(path string) *heldSave {
	held.Lock()
	defer held.Unlock()
	return held.saves[savePath(path)]
}

// waiting reports whether turns of this timeline are resolved and unwritten.
func (h *heldSave) waiting(scope simulation.Scope) bool {
	return h != nil && h.base != nil && h.base.scope == scope
}

// begin holds the first turn of a command that goes on.
func (h *heldSave) begin(base keptState, scope simulation.Scope) {
	base.path, base.scope = h.path, scope
	h.base, h.state, h.since = &base, base.state, time.Now()
}

func (h *heldSave) add(turn storedTurn, state simulation.State) {
	h.turns = append(h.turns, turn)
	h.state = timelineState{state, turn.events[len(turn.events)-1].Sequence}
}

// submit resolves a turn on top of those waiting.
func (h *heldSave) submit(actor string, p simulation.Proposal, input *simulation.CommandInput) (simulation.Turn, error) {
	prior, err := h.receipt(actor, p.RequestID)
	if err != nil {
		return simulation.Turn{}, err
	}
	result, step := h.state.Resolve(h.base.scope, h.state.sequence, actor, p, prior)
	if step == nil {
		err := h.write()
		keep(nil)
		return simulation.Turn{Result: result, Repeated: prior != nil && result.Status == "accepted"}, err
	}
	h.add(storedTurn{actor, step.Events, simulation.Receipt{Proposal: p, Result: result, Input: input}}, step.State)
	if !result.ContinueWalk || time.Since(h.since) >= holdFor {
		if err := h.write(); err != nil {
			return simulation.Turn{}, err
		}
	}
	return simulation.Turn{Result: result, Scene: step.Scene}, nil
}

func (h *heldSave) receipt(actor, request string) (*simulation.Receipt, error) {
	for _, turn := range h.turns {
		if turn.actor == actor && turn.receipt.Proposal.RequestID == request {
			return &turn.receipt, nil
		}
	}
	if h.reads == nil {
		db, err := openDB(h.path, true)
		if err != nil {
			return nil, err
		}
		h.reads = db
	}
	return loadReceipt(h.reads, h.base.scope, actor, request)
}

// write commits the waiting turns, if any.
func (h *heldSave) write() error {
	if h == nil || h.base == nil {
		return nil
	}
	keep(nil)
	db, err := openDB(h.path, false)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := migrate(tx); err != nil {
		return fmt.Errorf("migrate save: %w", err)
	}
	clock, town, sequence, err := storedState(tx, h.base.scope, 4)
	if err != nil {
		return err
	}
	if sequence != h.base.state.sequence || !bytes.Equal(clock, h.base.clock) || !bytes.Equal(town, h.base.town) {
		return fmt.Errorf("another program changed this save during a wait")
	}
	next, err := writeTurns(tx, h.base.scope, h.state, h.turns, h.base.rows)
	if err != nil {
		return fmt.Errorf("save turns: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	keepWritten(next, h.base, len(h.turns))
	h.base, h.turns = nil, nil
	return nil
}
