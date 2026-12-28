// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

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

// A workplace the setup picks for itself has its spoken name, not its ID.
func TestAPickedWorkplaceIsNamed(t *testing.T) {
	t.Parallel()
	setup := fullTown(TownSetup{Difficulty: Hard})
	setup.Workplace = func(_ string, draw func(string) uint64) (catalog.Workplace, error) {
		return lexicon.Workplace("music-room", draw)
	}
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 41)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.InteriorKind != "music-room" || strings.Contains(b.Workplace(), "-") {
		t.Fatal(b.InteriorKind, b.Workplace())
	}
}
