// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Local is a choice under Who you are, with a local's two reasons: a reason
// that doesn't fit the background picked is refused, and a background that
// doesn't fit the reason lets it go (owner, 20 December 2026).
func TestPickingALocal(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	choices := newGameChoices()
	find := func(word string) newGameChoice {
		return choices[slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == word })]
	}
	who, why := find("background"), find("reason")
	if !slices.ContainsFunc(who.options, func(o newGameOption) bool { return o.value == simulation.LocalRole }) {
		t.Fatal("no local", who.options)
	}
	for _, id := range []string{"born-here", "back-home"} {
		if !slices.ContainsFunc(why.options, func(o newGameOption) bool { return o.value == id }) {
			t.Fatal("no", id, why.options)
		}
	}
	if err := who.set(p, "newcomer"); err != nil {
		t.Fatal(err)
	}
	if why.set(p, "born-here") == nil {
		t.Fatal("a newcomer born here")
	}
	if err := why.set(p, "quiet"); err != nil || p.reason != "quiet" {
		t.Fatal(err, p.reason)
	}
	if err := who.set(p, simulation.LocalRole); err != nil || p.reason != "" {
		t.Fatal("a local came for the quiet", err, p.reason)
	}
	if err := why.set(p, "back-home"); err != nil || p.reason != "back-home" {
		t.Fatal(err, p.reason)
	}
	if why.set(p, "work") == nil {
		t.Fatal("a local came looking for work")
	}
	for _, o := range why.field(p).Options { // The form offers a local only what's a local's.
		if o.Value == "reason work" || o.Value == "reason passing-through" {
			t.Fatal("a local is offered", o.Value)
		}
	}
	if err := who.set(p, ""); err != nil || p.reason != "back-home" { // The seed's background follows the reason.
		t.Fatal(err, p.reason)
	}
}
