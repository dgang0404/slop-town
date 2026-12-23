// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Loans (docs/plans/money.md, step 4: running short). Nobody goes hungry in
// the base game (free meals, shops.go), but someone short of money can ask
// a friend for a loan, face to face, and pay it back the same way. The same
// rules for the player and the townsfolk:
//   - Asking. Only someone running short asks (under what a shopper keeps
//     back). The amount is the town's: a seeded pick from a list.
//   - Lending. The person asked lends if they like or trust the asker, can
//     spare it and still keep what they keep back, and aren't owed by them
//     already. Otherwise they say no, kindly.
//   - Paying back. Face to face, as much as the borrower has, until it's
//     paid. Paid in full by the day it was due, the lender trusts them a step
//     more.
//   - Overdue. A loan not paid by its seeded day costs a step of the
//     lender's trust, once. It stays owed.
//   - Townsfolk. A townsperson running short who is in a shop with someone
//     who'd lend asks them; one who owes and has money to spare pays back
//     when they're face to face with their lender.
//   - Counting money says what you owe and what you're owed.
//
// Money still only goes round: a loan moves it, never makes it.

const (
	ActionBorrow ActionKind = "borrow"
	ActionRepay  ActionKind = "repay"
)

const dueLeast, dueMost = 5, 9 // Days until a loan is due.

var loanAmounts = []int64{10, 15, 20, 25}

var loanPhraseIDs = []string{"loan-yes", "loan-no", "loan-owed", "loan-not-short", "repay-done", "repay-part", "fail-nothing-owed", "fail-no-money", "money-you-owe", "money-owed-you"}

// Debt is money one person lent another.
type Debt struct {
	Lender, Borrower string
	Amount           int64 // Still owed.
	Day, Due         int64 // Lent on, and due by.
	Late             bool  `json:",omitempty"` // The lender's trust has already gone down for it.
	Promised         bool  `json:",omitempty"` // The borrower promised, face to face, to pay it back by the day (promises.go).
}

func (b *Town) loanAmount() int64 {
	return loanAmounts[seededSample(b.Seed, "loan/amount", 0)%uint64(len(loanAmounts))]
}

func (b *Town) owed(lender, borrower string) int {
	return slices.IndexFunc(b.Debts, func(d Debt) bool { return d.Lender == lender && d.Borrower == borrower })
}

// wouldLend reports whether lender would lend to borrower now.
func (b *Town) wouldLend(lender, borrower string) bool {
	l := b.Entities[lender]
	return l.aware() && !b.isChild(lender) && b.owed(lender, borrower) < 0 && l.Money-b.loanAmount() >= b.minutesOf(lender, shopperKeeps) &&
		(b.likes(lender, borrower) || b.trusts(lender, borrower)) && !b.distrusts(lender, borrower)
}

// borrow plans asking someone face to face for a loan.
func (b *Town) borrow(actorID string, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	them := b.Entities[target]
	if !b.hasMoney() || them.Kind != Actor || target == actorID || !them.aware() || !inReach(actor.Placement.Cell, them.Placement.Cell) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-give-reach", "You need someone within reach to give it to.")
	}
	name := capitalized(b.theName(target))
	if actor.Money >= b.minutesOf(actorID, shopperKeeps) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase("loan-not-short", "You have enough to be going on with.")}
	}
	if i := b.owed(target, actorID); i >= 0 {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("loan-owed", "You still owe {name} {amount}.", map[string]string{"name": b.theName(target), "amount": b.amount(b.Debts[i].Amount)})}
	}
	if !b.wouldLend(target, actorID) {
		return spatialEffect{kind: "loan_refused", payload: EventPayload{Target: target}, entityID: actorID, entity: actor,
			message: b.fillPhrase("loan-no", "{name} says, “I'm sorry, I can't just now.”", map[string]string{"name": name})}, nil
	}
	amount := b.loanAmount()
	return spatialEffect{kind: "money_lent", payload: EventPayload{Target: target, Delta: amount}, entityID: actorID, entity: actor,
		message: b.fillPhrase("loan-yes", "{name} lends you {amount}. “Pay me back when you can.”", map[string]string{"name": name, "amount": b.amount(amount)})}, nil
}

// repay plans paying back a loan face to face.
func (b *Town) repay(actorID string, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	them := b.Entities[target]
	if !b.hasMoney() || them.Kind != Actor || target == actorID || !them.aware() || !inReach(actor.Placement.Cell, them.Placement.Cell) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-give-reach", "You need someone within reach to give it to.")
	}
	i := b.owed(target, actorID)
	if i < 0 {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-nothing-owed", "You don't owe {name} anything.", map[string]string{"name": b.theName(target)})
	}
	pay := min(actor.Money, b.Debts[i].Amount)
	if pay <= 0 {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-no-money", "You have nothing to pay with.")
	}
	vars := map[string]string{"name": b.theName(target), "amount": b.amount(pay), "left": b.amount(b.Debts[i].Amount - pay)}
	message := b.fillPhrase("repay-done", "You pay {name} back {amount}. You're square.", vars)
	if pay < b.Debts[i].Amount {
		message = b.fillPhrase("repay-part", "You pay {name} {amount}. You still owe {left}.", vars)
	}
	return spatialEffect{kind: "money_repaid", payload: EventPayload{Target: target, Delta: pay}, entityID: actorID, entity: actor, message: message}, nil
}

// lend moves a loan's money once it's agreed (notebook.go).
func (b *Town) lend(lender, borrower string, amount int64, tick int64) {
	l, r := b.Entities[lender], b.Entities[borrower]
	if amount <= 0 || l.Money < amount || b.owed(lender, borrower) >= 0 {
		return
	}
	l.Money -= amount
	r.Money += amount
	b.Entities[lender], b.Entities[borrower] = l, r
	b.keepPokerPurse(lender, -amount)
	b.keepPokerPurse(borrower, amount)
	day := townDay(tick)
	due := day + dueLeast + int64(seededSample(b.Seed, "loan/due/"+lender+"/"+borrower, uint64(day))%(dueMost-dueLeast+1))
	b.Debts = append(slices.Clip(b.Debts), Debt{Lender: lender, Borrower: borrower, Amount: amount, Day: day, Due: due})
}

// paidBack moves a repayment once it's made (notebook.go).
func (b *Town) paidBack(borrower, lender string, amount int64, tick int64) {
	i := b.owed(lender, borrower)
	r, l := b.Entities[borrower], b.Entities[lender]
	if i < 0 || amount <= 0 || r.Money < amount {
		return
	}
	amount = min(amount, b.Debts[i].Amount)
	r.Money -= amount
	l.Money += amount
	b.Entities[borrower], b.Entities[lender] = r, l
	b.keepPokerPurse(borrower, -amount)
	b.keepPokerPurse(lender, amount)
	b.Debts = slices.Clone(b.Debts)
	b.Debts[i].Amount -= amount
	if b.Debts[i].Amount > 0 {
		return
	}
	if !b.Debts[i].Late && townDay(tick) <= b.Debts[i].Due {
		b.trustMore(lender, borrower) // Paid as promised.
		if b.Debts[i].Promised {
			b.warmTo(lender, borrower) // And they'd said so to their face (promises.go).
		}
	}
	b.Debts = slices.Delete(b.Debts, i, i+1)
	if len(b.Debts) == 0 {
		b.Debts = nil
	}
}

// loanRounds runs each minute: overdue loans cost trust, once; townsfolk
// who owe and can pay pay back when face to face with their lender.
func (b *Town) loanRounds(tick int64) {
	if !b.hasMoney() || len(b.Debts) == 0 {
		return
	}
	day := townDay(tick)
	for i := 0; i < len(b.Debts); i++ {
		d := b.Debts[i]
		if !d.Late && day > d.Due {
			b.Debts = slices.Clone(b.Debts)
			b.Debts[i].Late = true
			steps := 1
			if d.Promised {
				steps++ // A promise to pay it back, broken (promises.go).
			}
			b.trustLess(d.Lender, d.Borrower, steps)
		}
		r, l := b.Entities[d.Borrower], b.Entities[d.Lender]
		if d.Borrower == b.playerID() || !r.aware() || !l.aware() || r.Money <= b.minutesOf(d.Borrower, shopperKeeps) ||
			r.Placement.HolderID != "" || l.Placement.HolderID != "" || !inReach(r.Placement.Cell, l.Placement.Cell) {
			continue
		}
		b.paidBack(d.Borrower, d.Lender, min(d.Amount, r.Money-b.minutesOf(d.Borrower, shopperKeeps)), tick)
		i = -1 // The list may have changed; start again.
		if len(b.Debts) == 0 {
			return
		}
	}
}

// askForLoan has a townsperson running short ask someone in the same shop
// who would lend (shoppersBuy, shops.go). It reports whether they borrowed.
func (b *Town) askForLoan(id string, around []string, tick int64) bool {
	if b.Entities[id].Money >= b.minutesOf(id, shopperKeeps) || b.isChild(id) {
		return false
	}
	for _, other := range around {
		if other != id && other != b.playerID() && b.owed(other, id) < 0 && b.wouldLend(other, id) {
			b.lend(other, id, b.loanAmount(), tick)
			return true
		}
	}
	return false
}

// DebtWords are what someone knows they owe and are owed, for counting money.
func (b *Town) DebtWords(id string) []string {
	var lines []string
	for _, d := range b.Debts {
		switch id {
		case d.Borrower:
			lines = append(lines, b.fillPhrase("money-you-owe", "You owe {name} {amount}.", map[string]string{"name": b.theName(d.Lender), "amount": b.amount(d.Amount)}))
		case d.Lender:
			lines = append(lines, b.fillPhrase("money-owed-you", "{name} owes you {amount}.", map[string]string{"name": capitalized(b.theName(d.Borrower)), "amount": b.amount(d.Amount)}))
		}
	}
	return lines
}

func (b *Town) validDebts() error {
	seen := map[[2]string]bool{}
	for _, d := range b.Debts {
		key := [2]string{d.Lender, d.Borrower}
		if !b.hasMoney() || d.Lender == d.Borrower || b.Entities[d.Lender].Kind != Actor || b.Entities[d.Borrower].Kind != Actor ||
			d.Amount <= 0 || d.Due <= d.Day || seen[key] {
			return fmt.Errorf("invalid debt from %q to %q", d.Lender, d.Borrower)
		}
		seen[key] = true
	}
	return nil
}
