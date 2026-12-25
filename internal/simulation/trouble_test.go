// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A business running low goes on short time, asks the council, and closes
// for a while if the council says no; its helpers look for work, and it
// opens again with its keeper's money. Money only goes round (trouble.go).
func TestABusinessInTrouble(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var bz *Business
	for i := range b.Businesses {
		if z := &b.Businesses[i]; b.troubleWatched(z) && len(z.Helpers) > 0 {
			bz = z
			break
		}
	}
	if bz == nil {
		t.Fatal("no shop with helpers")
	}
	total := b.moneyTotal()
	*b.budget() += bz.Money // Its money gone elsewhere: to the council, so the total holds.
	bz.Money = 0
	day := int64(2)
	b.checkTrouble(bz, day)
	if !b.shortTime(bz) {
		t.Fatal("no short time with an empty till")
	}
	k := b.kindOf(bz)
	if b.shopOpen(bz, tickAt(day, int64(k.Closes*60-30))) {
		t.Fatal("open its usual hours on short time")
	}
	if b.troubleWage(bz, 100) != 75 {
		t.Fatal("short time's wage:", b.troubleWage(bz, 100))
	}
	day += int64(b.numberOf(bz.FloorID, troubleWait))
	b.checkTrouble(bz, day)
	if bz.Trouble != troubleAsked {
		t.Fatal("the council wasn't asked")
	}
	x, ok := b.helpMatter()
	if !ok || x.Subject != bz.FloorID || b.matterWords(x) == "" {
		t.Fatal("no matter for the council")
	}
	// Lost: closed for a while.
	b.helpDecided(bz.FloorID, false, day)
	bz = b.businessOn(bz.FloorID)
	if !b.closedForAWhile(bz) || b.shopOpen(bz, tickAt(day, int64(k.Opens*60+30))) {
		t.Fatal("not closed after the council said no")
	}
	helper := bz.Helpers[0]
	if !b.offWork(helper, day) || b.troubleWage(bz, 100) != 0 {
		t.Fatal("a helper still working, or paid, while it's closed")
	}
	if b.isChild(helper) == false && b.workplaceOf(helper) != nil && b.workplaceOf(helper).Worker != helper {
		withTraits(b, helper, func(e *SpatialEntity) { e.AppliedDay = 0 })
		if !b.lookingForWork(helper, tickAt(day, 10*60)) && !b.worksShifts(helper) {
			t.Fatal("a helper of a closed shop isn't looking for work")
		}
	}
	// Opens again on its day, with the keeper's money.
	withTraits(b, bz.Worker, func(e *SpatialEntity) { e.Money += 200; *b.budget() -= 200 })
	b.checkTrouble(bz, bz.TroubleDay)
	if b.closedForAWhile(bz) || bz.Money == 0 {
		t.Fatal("didn't open again with the keeper's money", bz.Trouble, bz.Money)
	}
	// Carried: the council makes up the shortfall.
	bz.Trouble, bz.TroubleDay = troubleAsked, day
	*b.budget() += bz.Money
	bz.Money = 0
	had := *b.budget()
	b.helpDecided(bz.FloorID, true, day)
	bz = b.businessOn(bz.FloorID)
	if bz.Trouble != 0 || bz.Money == 0 || *b.budget() != had-bz.Money {
		t.Fatal("the council's help didn't come", bz.Trouble, bz.Money)
	}
	if b.moneyTotal() != total {
		t.Fatal("money made or lost:", b.moneyTotal()-total)
	}
}
