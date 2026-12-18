package simulation

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

// The turn-time budget (roadmap step 3, G2), set from a played day on the
// largest town and recorded with how it was measured in
// docs/plans/test-speed.md. The test fails when either passes its budget
// by the margin, which leaves room for a slower machine or a busy one.
const (
	budgetAverage = 46 * time.Millisecond  // A turn on average over the day.
	budgetSlowest = 131 * time.Millisecond // The day's slowest turn.
	budgetMargin  = 2
)

// A day on the largest town stays within the turn-time budget: in timed
// hard mode, lag costs the player. Not parallel, so the package's other
// tests wait while it is timed.
func TestTurnsStayWithinTheBudget(t *testing.T) {
	scenario(t)
	c := townWith(t, 42, TownCustom, MaxPopulation, -1, nil)
	var total, slowest time.Duration
	turns := 24 * 60
	for i := range turns {
		start := time.Now()
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("budget-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(i, r.Message)
		}
		took := time.Since(start)
		total, slowest = total+took, max(slowest, took)
	}
	average := total / time.Duration(turns)
	runtime.GC() // Memory is noted beside the times, with no limit (owner, 16 December 2026).
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	runtime.KeepAlive(c)
	t.Logf("a day on %d townsfolk: %v a turn on average, %v the slowest (budget %v and %v); %d MB in use at the day's end",
		MaxPopulation, average.Round(time.Millisecond/10), slowest.Round(time.Millisecond), budgetAverage, budgetSlowest, memory.HeapAlloc>>20)
	if average > budgetAverage*budgetMargin {
		t.Errorf("turns average %v, over the budget of %v by more than %d times", average, budgetAverage, budgetMargin)
	}
	if slowest > budgetSlowest*budgetMargin {
		t.Errorf("the slowest turn took %v, over the budget of %v by more than %d times", slowest, budgetSlowest, budgetMargin)
	}
}
