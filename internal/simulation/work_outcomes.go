// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"github.com/dgang0404/slop-town/internal/simulation/catalog"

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
	breadIntent = "ask_bread"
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
	score := e.Strength + e.Coordination + e.Intellect + 3*e.MakingBouts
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
	if !b.MinuteClock {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	today := townDay(tick)
	for _, post := range b.staffPosts() {
		id := prefix + post.LocalID()
		duty := b.assignedDuty(id, post.Role, tick)
		switch {
		case duty.Action != "" && duty.Action == b.makingAction():
			baker := id
			if e := b.Entities[baker]; e.BakedDay != today {
				e.BakedDay, e.Batch = today, min(max(batchQuality(e)+b.focus(baker, tick), denseBatch), excellentBatch) // Focus tips it a grade (needs.go).
				b.useStock(baker)                                                                                       // In a town that changes, the work uses the stock (changes.go).
				b.note(baker, "bread_baked", EventPayload{Batch: e.Batch})
				if e.Batch == excellentBatch {
					feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(baker), FeltPleased, FeltMorePleased, FeltEased)
				}
				b.Entities[baker] = e
			}
		case duty.Kind == "carrying" && duty.Equipment == "supplies":
			porter := id
			if e := b.Entities[porter]; e.RestockedDay != today && !b.hasStoredStock() &&
				b.Entities[b.supplyHolderID()].Kind == Container && e.Strength >= b.stockWeight() {
				e.RestockedDay = today
				b.Entities[porter] = e
				b.Entities[prefix+"stock-day-"+strconv.FormatInt(today, 10)] = SpatialEntity{Name: b.Stock.Name, Kind: Item, Portable: true,
					Weight: b.stockWeight(), Placement: Placement{HolderID: b.supplyHolderID()}}
				b.note(porter, "stock_restocked", EventPayload{Target: prefix + "stock-day-" + strconv.FormatInt(today, 10)})
			}
		}
	}
}

func (b *Town) hasStoredStock() bool {
	for _, e := range b.Entities {
		if e.Placement.HolderID == b.supplyHolderID() && e.Name == b.Stock.Name {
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
	j := b.WorkJobs[b.role(id)]
	making := b.makingAction()
	return making != "" && (j.Prep.Action == making || j.Front.Action == making)
}

func (b *Town) validWorkOutcomes(id string, e SpatialEntity) error {
	if (e.BakedDay != 0 || e.Batch != 0 || e.RestockedDay != 0) && e.Kind != Actor {
		return fmt.Errorf("invalid work for %q", id)
	}
	if e.BakedDay < 0 || e.RestockedDay < 0 || (e.BakedDay == 0) != (e.Batch == 0) || e.Batch < 0 || e.Batch > excellentBatch {
		return fmt.Errorf("invalid work for %q", id)
	}
	if local, ok := strings.CutPrefix(id, url.PathEscape(b.WorldID)+"/stock-day-"); ok {
		if day, err := strconv.ParseInt(local, 10, 64); err != nil || day < 1 || e.Name != b.Stock.Name || e.Kind != Item || e.Weight != b.stockWeight() {
			return fmt.Errorf("invalid stock %q", id)
		}
	}
	return nil
}

// stockWeight is how heavy the workplace's stock is in this town, and
// stockDays how many days of the bench's work it lasts, each from its range.
func (b *Town) stockWeight() int {
	s := b.Stock
	return s.WeightLeast + int(seededSample(b.Seed, "stock/weight", 0)%uint64(max(1, s.WeightMost-s.WeightLeast+1)))
}

func (b *Town) stockDays() int {
	s := b.Stock
	return s.DaysLeast + int(seededSample(b.Seed, "stock/days", 0)%uint64(max(1, s.DaysMost-s.DaysLeast+1)))
}

func validStock(s catalog.Stock) error {
	if !plainText(s.Name, 40) || s.WeightLeast < 1 || s.WeightMost < s.WeightLeast || s.WeightMost > maxStat || s.DaysLeast < 1 || s.DaysMost < s.DaysLeast {
		return fmt.Errorf("invalid workplace stock %q", s.Name)
	}
	return nil
}
