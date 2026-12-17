package simulation

import "testing"

// In each minute the most outgoing take their turns first, so of two who go
// up to each other at once, the more outgoing one speaks; those as outgoing
// as each other go in an order the seed shuffles from minute to minute.
func TestTheMoreOutgoingSpeakFirst(t *testing.T) {
	t.Parallel()
	b := townWith(t, 5, TownTown, 0, -1, nil).town
	var ids []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		ids = append(ids, b.TownsfolkID(n))
	}
	firsts := map[string]bool{}
	for tick := int64(1); tick <= 60; tick++ {
		order := b.turnOrder(ids, tick)
		for i := 1; i < len(order); i++ {
			if b.Entities[order[i]].Outgoing > b.Entities[order[i-1]].Outgoing {
				t.Fatal(tick, "a more outgoing person went after a less outgoing one")
			}
		}
		firsts[order[0]] = true
	}
	most := 0
	for _, id := range ids {
		if b.Entities[id].Outgoing == b.Entities[b.turnOrder(ids, 1)[0]].Outgoing {
			most++
		}
	}
	if most > 1 && len(firsts) < 2 {
		t.Fatal("the most outgoing always went in the same order")
	}
}
