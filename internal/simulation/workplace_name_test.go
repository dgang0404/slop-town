// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Before workplaceNameVersion a confectionery town keeps calling its
// workplace the bakery; from it, catalog lines name it by its kind.
func TestWorkplaceNameIsVersioned(t *testing.T) {
	b := &Town{InteriorKind: "confectionery", ContentVersion: workplaceNameVersion - 1}
	if b.Workplace() != "bakery" || b.namedWorkplace("You enter the bakery.") != "You enter the bakery." {
		t.Fatal("an older town changed")
	}
	b.ContentVersion = workplaceNameVersion
	if got := b.namedWorkplace("Bakery hours. In the bakery doorway, by the bakery's ovens; the baker waits."); got != "Confectionery hours. In the confectionery doorway, by the confectionery's ovens; the baker waits." {
		t.Fatal(got)
	}
	b.InteriorKind = ""
	if b.Workplace() != "bakery" {
		t.Fatal("a town with no kind isn't a bakery", b.Workplace())
	}
}

// The day's batch is told by what the workplace bakes from version 231;
// an older town, or one that bakes bread, says bread.
func TestWorkplaceGoodsIsVersioned(t *testing.T) {
	b := &Town{WorkplaceGoods: "cake", ContentVersion: workplaceGoodsVersion - 1}
	if b.breadWords() != "How's the bread today?" {
		t.Fatal("an older town changed:", b.breadWords())
	}
	b.ContentVersion = workplaceGoodsVersion
	if b.breadWords() != "How's the cake today?" {
		t.Fatal(b.breadWords())
	}
	b.WorkplaceGoods = "bread"
	if b.goods() != "" || b.breadWords() != "How's the bread today?" {
		t.Fatal("bread isn't the default:", b.breadWords())
	}
}
