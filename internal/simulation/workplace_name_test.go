// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestWorkplaceSlot(t *testing.T) {
	t.Parallel()
	b := &Town{InteriorKind: "confectionery", InteriorName: "Rose House"}
	if got := b.phrase("example", "A workplace. Inside {workplace}."); got != "A workplace. Inside Rose House." {
		t.Fatal(got)
	}
	b.InteriorName = ""
	if b.Workplace() != b.InteriorKind {
		t.Fatal(b.Workplace())
	}
}

// The day's batch is told by what the workplace bakes; one that bakes
// bread says bread.
func TestWorkplaceGoodsIsVersioned(t *testing.T) {
	t.Parallel()
	b := &Town{WorkplaceGoods: "cake", ContentVersion: latestContentVersion}
	if b.goodsWords() != "How's the cake today?" {
		t.Fatal(b.goodsWords())
	}
	b.WorkplaceGoods = "bread"
	if b.goods() != "bread" || b.goodsWords() != "How's the bread today?" {
		t.Fatal("wrong goods:", b.goodsWords())
	}
}
