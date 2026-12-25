// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// befriend warms id to other until they like them.
func befriend(b *Town, id, other string) {
	for i := 0; i < 40 && !b.likes(id, other); i++ {
		b.warmTo(id, other)
	}
}

// TestLoans: someone running short asks a friend face to face; a friend
// lends, a stranger doesn't; paying back in part and in full; a late loan
// costs trust once; townsfolk borrow and pay back by the same rules; the
// town's money never changes, and the save restores (loans.go).
func TestLoans(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	upAndAbout(t, b)
	player, friend := b.playerID(), "town/guest"
	start := b.moneyTotal()
	moveTo(b, player, Placement{Cell: b.Entities[friend].Placement.Cell})
	n := 0
	submit := func(action ActionKind, target string) Result {
		n++
		return c.Submit(player, spatialProposal(c, fmt.Sprint(action, n), action, ActionArgs{Target: target}))
	}

	// Not short: no asking.
	if r := submit(ActionBorrow, friend); r.Status == "accepted" {
		t.Fatal("borrowed with money to spare:", r.Message)
	}
	b = c.town
	withTraits(b, player, func(e *SpatialEntity) { e.Money = b.coins(5) })
	withTraits(b, friend, func(e *SpatialEntity) { e.Money = b.coins(200) })
	befriend(b, friend, player)
	start = b.moneyTotal()

	// A friend lends.
	r := submit(ActionBorrow, friend)
	b = c.town
	amount := b.loanAmount()
	if r.Status != "accepted" || !strings.Contains(r.Message, "lends you") || b.Entities[player].Money != b.coins(5)+amount || len(b.Debts) != 1 {
		t.Fatal("no loan:", r.Message, b.Entities[player].Money, b.Debts)
	}
	if b.moneyTotal() != start {
		t.Fatal("a loan made or lost money")
	}
	if words := b.DebtWords(player); len(words) != 1 || !strings.Contains(words[0], "You owe") {
		t.Fatal("counting doesn't say what's owed:", words)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore:", c.town.Validate())
	}

	// Paying back in part, then in full, on time: trusted a step more.
	withTraits(b, player, func(e *SpatialEntity) { e.Money = amount - 3 })
	start = b.moneyTotal()
	if r := submit(ActionRepay, friend); r.Status != "accepted" || !strings.Contains(r.Message, "still owe") {
		t.Fatal("no part payment:", r.Message)
	}
	b = c.town
	trust := b.Entities[friend].Trust[player]
	withTraits(b, player, func(e *SpatialEntity) { e.Money = b.coins(10) })
	start = b.moneyTotal()
	if r := submit(ActionRepay, friend); r.Status != "accepted" || !strings.Contains(r.Message, "square") {
		t.Fatal("not paid off:", r.Message)
	}
	b = c.town
	if len(b.Debts) != 0 || b.Entities[friend].Trust[player] <= trust || b.moneyTotal() != start {
		t.Fatal("paying back didn't settle it", b.Debts, trust, b.Entities[friend].Trust[player])
	}

	// A stranger says no.
	stranger := "town/clerk"
	withTraits(b, stranger, func(e *SpatialEntity) { e.Money = b.coins(200) })
	if b.likes(stranger, player) || b.trusts(stranger, player) {
		t.Fatal(named(c.town, "the clerk already likes the player"))
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Money = b.coins(5) })
	moveTo(b, player, Placement{Cell: b.Entities[stranger].Placement.Cell})
	if r := submit(ActionBorrow, stranger); r.Status != "accepted" || !strings.Contains(r.Message, "can't") || len(c.town.Debts) != 0 {
		t.Fatal("a stranger lent:", r.Message)
	}

	// Late: a step of trust, once.
	b = c.town
	b.lend(friend, player, 10, 0)
	trust = b.Entities[friend].Trust[player]
	late := (b.Debts[0].Due + 1) * minutesPerDay
	b.loanRounds(late)
	b.loanRounds(late + 1)
	if b.Entities[friend].Trust[player] != trust-1 || !b.Debts[0].Late {
		t.Fatal("a late loan didn't cost trust once", trust, b.Entities[friend].Trust[player])
	}
	b.Debts = nil

	// Townsfolk: one running short borrows from a friend in the same
	// place, and pays back when face to face with money to spare.
	withTraits(b, stranger, func(e *SpatialEntity) { e.Money = b.coins(3) })
	befriend(b, friend, stranger)
	start = b.moneyTotal()
	if !b.askForLoan(stranger, []string{friend}, 0) || len(b.Debts) != 1 || b.moneyTotal() != start {
		t.Fatal("a townsperson didn't borrow")
	}
	withTraits(b, stranger, func(e *SpatialEntity) { e.Money = b.coins(100) })
	moveTo(b, stranger, Placement{Cell: b.Entities[friend].Placement.Cell})
	start = b.moneyTotal()
	b.loanRounds(1)
	if len(b.Debts) != 0 || b.moneyTotal() != start {
		t.Fatal("a townsperson didn't pay back", b.Debts)
	}
}
