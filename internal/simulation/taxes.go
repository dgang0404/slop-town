// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Taxes (owner, 24 December 2026, by the question tool): a share of every
// sale and every wage, taken as it's paid, goes into the council's budget.
// The rate is the town's, seeded, and the council can vote it up or down.
// The budget pays the public workers, the free kitchen, the shelter, approved
// builds and funerals (money.md). Money only goes round: the town's total
// never changes. The same for the player as for anyone.

const (
	taxLeast, taxMost = 5, 15 // The seeded rate, in a hundred.
	taxStep           = 2     // How far a council vote moves it.
	taxFloor          = 1     // The lowest a vote takes it.
	taxCeiling        = 25    // The highest.
)

// budget is the council's budget: its hall's money, or nil in a town with
// no council.
func (b *Town) budget() *int64 {
	if b.Council == nil {
		return nil
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; b.isHall(bz) {
			return &bz.Money
		}
	}
	return nil
}

// taxRate is the share of a wage or sale paid in tax, in a hundred.
func (b *Town) taxRate() int {
	if b.Council == nil {
		return 0
	}
	return b.Council.TaxRate
}

// taxOn is the tax on an amount, rounded down.
func (b *Town) taxOn(n int64) int64 {
	return n * int64(b.taxRate()) / 100
}

// takeSale pays a business for a sale, less the tax, which goes to the
// council's budget.
func (b *Town) takeSale(bz *Business, price int64) {
	if budget := b.budget(); budget != nil && budget != &bz.Money {
		tax := b.taxOn(price)
		*budget += tax
		price -= tax
	}
	bz.Money += price
}

// taxMatter is a meeting's matter of taxes, on some days in place of wages:
// up when the council's budget runs low, down when it's flush, else as the
// seed has it, and never past the floor or the ceiling.
func (b *Town) taxMatter(day int64) (CouncilMatter, bool) {
	budget := b.budget()
	if budget == nil || b.Council.TaxRate == 0 || seededSample(b.Seed, "council/topic", uint64(day))%3 != 0 {
		return CouncilMatter{}, false
	}
	up := seededSample(b.Seed, "council/taxes", uint64(day))%2 == 0
	switch {
	case *budget < fundLeast:
		up = true
	case *budget > 2*fundMost:
		up = false
	}
	if up && b.Council.TaxRate+taxStep > taxCeiling {
		up = false
	} else if !up && b.Council.TaxRate <= taxFloor {
		up = true
	}
	return CouncilMatter{Kind: "taxes", Up: up}, true
}

func (b *Town) validTaxes() bool {
	return b.Council == nil || b.Council.TaxRate >= 0 && b.Council.TaxRate <= taxCeiling
}
