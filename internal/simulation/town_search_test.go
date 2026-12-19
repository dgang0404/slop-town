// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"sync"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// seedWhere is the first seed whose village fits. A test says what its town
// needs to have, and never which town it is.
func seedWhere(t *testing.T, what string, fits func(*Town) bool) int64 {
	t.Helper()
	for seed := int64(1); seed <= 200; seed++ {
		if fits(villageAt(t, Easy, seed).town) {
			return seed
		}
	}
	t.Fatal("no seed has", what)
	return 0
}

var stocked struct {
	sync.Mutex
	seed int64
}

// stockedSeed is a town whose workplace makes its goods from a stock: its
// first worker makes them and serves, and its second fetches the stock in.
func stockedSeed(t *testing.T) int64 {
	t.Helper()
	stocked.Lock()
	defer stocked.Unlock()
	if stocked.seed == 0 {
		stocked.seed = seedWhere(t, "a workplace that makes goods from a stock", func(b *Town) bool {
			jobs := []catalog.Job{}
			for _, post := range b.staffPosts() {
				jobs = append(jobs, b.WorkJobs[post.Role])
			}
			return len(jobs) >= 2 && jobs[0].Prep.Kind == "making" && jobs[0].Front.Kind == "serving" && jobs[1].Prep.Action == "restock"
		})
	}
	return stocked.seed
}
