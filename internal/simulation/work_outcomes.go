// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Work outcomes (docs/plans/stats.md: a job draws on the stats it uses). What
// the workers do on duty now makes something, and how it turns out depends on
// them:
//   - The day's bread. The first time each town day the baker is on duty at
//     the prep bench, they bake the day's batch. Its quality draws on
//     strength (kneading), coordination (shaping), intellect (timing and the
//     recipe) and whether they've learned the knead. An excellent batch
//     pleases the baker, so it shows in their face. Anyone can ask the baker
//     how the bread is today.
//   - A sack of flour. When the crate holds no sack of flour, a porter strong
//     enough to carry one brings a new one in during their stint at the prep
//     area, once a town day. A porter who isn't strong enough can't.
//
// Like job practice, outcomes run on town time only.
const (
	workOutcomesVersion = 71
	breadIntent         = "ask_bread"
)

// Batches of bread, from worst to best.
const (
	denseBatch = 1 + iota
	plainBatch
	goodBatch
	excellentBatch
)

// BreadLine asks the baker about the day's bread.
var BreadLine = SpeechLine{Topic: "bread", Intent: breadIntent, Tone: "curious"}

// townDay numbers the town days on the minute clock, from 1.
func townDay(tick int64) int64 {
	day, _ := minuteClockDay(tick)
	return day + 1
}

// batchQuality is how a baker's bread turns out, from their stats.
func batchQuality(e SpatialEntity) int {
	score := e.Strength + e.Coordination + e.Intellect + 3*e.BakingBouts
	switch {
	case score >= 24:
		return excellentBatch
	case score >= 18:
		return goodBatch
	case score >= 12:
		return plainBatch
	}
	return denseBatch
}

// workOutcomes lets each worker's day of work make something.
func (b *Town) workOutcomes(tick int64) {
	if b.ContentVersion < workOutcomesVersion || !b.MinuteClock {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	today := townDay(tick)
	for _, post := range b.staffPosts() {
		id := prefix + post.LocalID()
		switch b.assignedDuty(id, post.Role, tick).Action {
		case "bake":
			baker := id
			if e := b.Entities[baker]; e.BakedDay != today {
				e.BakedDay, e.Batch = today, min(max(batchQuality(e)+b.focus(baker, tick), denseBatch), excellentBatch) // Focus tips it a grade (needs.go).
				b.useFlour(baker)                                                                                       // In a town that changes, baking uses flour (changes.go).
				b.note(baker, "bread_baked", EventPayload{Batch: e.Batch})
				if e.Batch == excellentBatch {
					feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(baker), FeltPleased, FeltMorePleased, FeltEased)
				}
				b.Entities[baker] = e
			}
		case "restock":
			porter := id
			if e := b.Entities[porter]; e.RestockedDay != today && !b.hasStoredFlour() &&
				b.Entities[b.supplyHolderID()].Kind == Container && e.Strength >= flourSackWeight {
				e.RestockedDay = today
				b.Entities[porter] = e
				b.Entities[prefix+"flour-day-"+strconv.FormatInt(today, 10)] = SpatialEntity{Name: "sack of flour", Kind: Item, Portable: true,
					Weight: flourSackWeight, Placement: Placement{HolderID: b.supplyHolderID()}}
				b.note(porter, "flour_restocked", EventPayload{Target: prefix + "flour-day-" + strconv.FormatInt(today, 10)})
			}
		}
	}
}

func (b *Town) hasStoredFlour() bool {
	for _, e := range b.Entities {
		if e.Placement.HolderID == b.supplyHolderID() && e.Name == "sack of flour" {
			return true
		}
	}
	return false
}

// breadReply is how the baker answers being asked about the day's bread.
func (b *Town) breadReply(baker string) string {
	e := b.Entities[baker]
	if e.BakedDay == 0 || e.BakedDay != townDay(b.now) {
		return b.phrase("reply-bread-not-yet", "I haven't baked today's batch yet.")
	}
	switch e.Batch {
	case excellentBatch:
		return b.phrase("reply-bread-excellent", "Light and springy today, if I say so myself.")
	case goodBatch:
		return b.phrase("reply-bread-good", "Good today. It came out well.")
	case plainBatch:
		if goods := b.goods(); goods != "" {
			return b.fillPhrase("reply-goods-plain", "Plain, honest "+goods+" today.", map[string]string{"goods": goods})
		}
		return b.phrase("reply-bread-plain", "Plain, honest bread today.")
	}
	return b.phrase("reply-bread-dense", "A bit dense today, I'm afraid.")
}

func (b *Town) isBaker(id string) bool {
	if b.usesCatalogJobs() && b.ContentVersion >= workOutcomesVersion {
		if b.hasPracticeRoster() && !b.isStaffMember(id) {
			return false
		}
		j := b.WorkJobs[b.role(id)]
		return j.Prep.Action == "bake" || j.Front.Action == "bake"
	}
	return b.ContentVersion >= workOutcomesVersion && b.role(id) == "baker"
}

func (b *Town) validWorkOutcomes(id string, e SpatialEntity) error {
	if (e.BakedDay != 0 || e.Batch != 0 || e.RestockedDay != 0) && e.Kind != Actor {
		return fmt.Errorf("invalid work for %q", id)
	}
	if e.BakedDay < 0 || e.RestockedDay < 0 || (e.BakedDay == 0) != (e.Batch == 0) || e.Batch < 0 || e.Batch > excellentBatch {
		return fmt.Errorf("invalid work for %q", id)
	}
	if local, ok := strings.CutPrefix(id, url.PathEscape(b.WorldID)+"/flour-day-"); ok {
		if day, err := strconv.ParseInt(local, 10, 64); err != nil || day < 1 || e.Name != "sack of flour" || e.Kind != Item || e.Weight != flourSackWeight {
			return fmt.Errorf("invalid sack of flour %q", id)
		}
	}
	return nil
}
