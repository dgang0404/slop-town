// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Every job on the new-game screen can say what its work is and how a shift
// of it plays (job_work.go): serving is talk, and the rest have choices or
// sorting to play.
func TestEveryStartingJobHasItsWork(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{42, 7} {
		b := villageAt(t, Easy, seed).town
		sorting, moments := 0, 0
		for n := range b.StartingJobs() {
			w, ok := b.StartingJobWork(n + 1)
			if !ok || w.Doing == "" || w.Kind == "" {
				t.Fatalf("seed %d job %d: %+v", seed, n+1, w)
			}
			if w.Serving && (w.Sorts || w.Moment != "") {
				t.Fatalf("seed %d job %d: serving with a game: %+v", seed, n+1, w)
			}
			if w.Sorts {
				sorting++
			}
			if w.Moment != "" {
				moments++
			}
		}
		if sorting == 0 && moments == 0 {
			t.Fatal("seed", seed, "has no job with a game to play")
		}
	}
	if _, ok := villageAt(t, Easy, 42).town.StartingJobWork(0); ok {
		t.Fatal("job 0 is the town's pick, not a job")
	}
}
