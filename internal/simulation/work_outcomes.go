// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"github.com/dgang0404/slop-town/internal/simulation/catalog"

	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// A maker finishes the day's work once. A carrier replenishes missing stock
// if they can lift it. Both duties come from the workplace's own roster.
const (
	goodsIntent = "ask_goods"
)

// Batches of bread, from worst to best.
const (
	denseBatch = 1 + iota
	plainBatch
	goodBatch
	excellentBatch
)

// GoodsLine asks a maker about their work.
var GoodsLine = SpeechLine{Topic: "goods", Intent: goodsIntent, Tone: "curious"}

// townDay numbers the town days on the minute clock, from 1.
func townDay(tick int64) int64 {
	day, _ := minuteClockDay(tick)
	return day + 1
}

// batchQuality is how the work turns out, from their stats.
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
		if b.Entities[id].away(tick) {
			continue
		}
		duty := b.assignedDuty(id, post.Role, tick)
		switch {
		case duty.Action != "" && duty.Action == b.makingAction():

			if e := b.Entities[id]; e.BakedDay != today {
				grade := b.resolveTask(id, &e, duty, tick, "", b.focus(id, tick))
				e.BakedDay, e.Batch = today, max(denseBatch, grade-1) // Focus tips it a grade (needs.go).
				b.useStock(id)                                        // In a town that changes, the work uses the stock (changes.go).
				b.note(id, "work_completed", EventPayload{Batch: e.Batch})
				if e.Batch == excellentBatch {
					feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
				}
				b.Entities[id] = e
				b.afterTask(id, tick)
			}
		case duty.Kind == "carrying" && duty.Equipment == "supplies":

			if e := b.Entities[id]; e.RestockedDay != today && !b.hasStoredStock() &&
				b.Entities[b.supplyHolderID()].Kind == Container && e.Strength >= b.stockWeight() {
				e.RestockedDay = today
				b.Entities[id] = e
				b.Entities[prefix+"stock-day-"+strconv.FormatInt(today, 10)] = SpatialEntity{Name: b.Stock.Name, Kind: Item, Portable: true,
					Weight: b.stockWeight(), Placement: Placement{HolderID: b.supplyHolderID()}}
				b.note(id, "stock_restocked", EventPayload{Target: prefix + "stock-day-" + strconv.FormatInt(today, 10)})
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

// goodsReply is how a maker describes the day's work.
func (b *Town) goodsReply(id string) string {
	e := b.Entities[id]
	if e.BakedDay == 0 || e.BakedDay != townDay(b.now) {
		return b.phrase("reply-work-not-yet", "I haven't finished today's work yet.")
	}
	switch e.Batch {
	case excellentBatch:
		return b.phrase("reply-work-excellent", "My best work in ages, if I say so myself.")
	case goodBatch:
		return b.phrase("reply-work-good", "Good today. It came out well.")
	case plainBatch:
		return b.fillPhrase("reply-goods-plain", "Nothing unusual about the {goods} today.", map[string]string{"goods": b.goods()})
	}
	return b.phrase("reply-work-dense", "A rough day today, I'm afraid.")
}

func (b *Town) makesGoods(id string) bool {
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
