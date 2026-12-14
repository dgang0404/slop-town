// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A confectionery town's catalog lines name its workplace by its kind.
func TestWorkplaceNameIsVersioned(t *testing.T) {
	t.Parallel()
	b := &Town{InteriorKind: "confectionery", ContentVersion: latestContentVersion}
	if got := b.namedWorkplace("Bakery hours. In the bakery doorway, by the bakery's ovens; the baker waits."); got != "Confectionery hours. In the confectionery doorway, by the confectionery's ovens; the baker waits." {
		t.Fatal(got)
	}
	b.InteriorKind = ""
	if b.Workplace() != "bakery" {
		t.Fatal("a town with no kind isn't a bakery", b.Workplace())
	}
}

// The day's batch is told by what the workplace bakes; one that bakes
// bread says bread.
func TestWorkplaceGoodsIsVersioned(t *testing.T) {
	t.Parallel()
	b := &Town{WorkplaceGoods: "cake", ContentVersion: latestContentVersion}
	if b.breadWords() != "How's the cake today?" {
		t.Fatal(b.breadWords())
	}
	b.WorkplaceGoods = "bread"
	if b.goods() != "" || b.breadWords() != "How's the bread today?" {
		t.Fatal("bread isn't the default:", b.breadWords())
	}
}
