// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// The public workers and funerals, paid by the council (owner, 24 December
// 2026, by the question tool: "the council's budget pays the public
// workers (the hospital, fire station, council and job centre), the free
// kitchen, the shelter, approved builds and funerals"):
//   - The staff of every place the town keeps are paid from the council's
//     budget, untaxed, the same for the player as for anyone.
//   - Each burial, the council pays the undertaker's a seeded fee, so no
//     family pays, and the funeral's notice says so.
// In a town with no council, a place pays from its own money, as before.

var funeralFee = seededNumber{"funeral fee", 30, 60} // What the council pays the undertaker's for a funeral.

var publicPayIDs = []string{"funeral-council-pays"}

// wageFund is where a place's wages come from: the council's budget for one
// the town keeps, its own money for any other.
func (b *Town) wageFund(bz *Business) *int64 {
	if b.townKept(bz) {
		if budget := b.budget(); budget != nil {
			return budget
		}
	}
	return &bz.Money
}

// payFuneral pays the undertaker's for a burial from the council's budget.
func (b *Town) payFuneral() {
	u, budget := b.publicPlace("undertaker"), b.budget()
	if !b.hasMoney() || u == nil || budget == nil {
		return
	}
	fee := min(*budget, b.coins(int64(b.number(funeralFee))))
	*budget -= fee
	u.Money += fee
}

// funeralPaidWords is the notice's line that the council pays, in a town
// whose council does.
func (b *Town) funeralPaidWords() string {
	if !b.hasMoney() || b.budget() == nil || b.publicPlace("undertaker") == nil {
		return ""
	}
	return " " + b.phrase("funeral-council-pays", "The council pays for it, as it does for every funeral.")
}
