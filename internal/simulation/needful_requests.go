// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
)

// Requests from real needs (docs/plans/depth.md, item 9, first step; owner
// decision of 7 December 2026: requests first). From needfulRequestsVersion
// the morning's requests come from people's situations rather than at random:
//   - Who asks. Someone tied to their work (a job they need, weight 5 or
//     more) or keeping to home (time to themselves or with family, weight 10)
//     asks first, since they can't easily fetch things themselves. Anyone
//     else may still ask once they have.
//   - What they ask for. Someone at work asks for food from the street stand
//     when the town has one, as a lunch they can't go out for. Otherwise
//     requests draw from the town's usual wants.
//   - Why. They say so when asked: “I can't get away from work.” or “I'd
//     rather not go out today.”
//
// The same rules hold for everyone who asks and everyone who brings.
const needfulRequestsVersion = 201

const (
	reasonWork = "work"
	reasonHome = "home"

	streetFoodWant = "street-food"
)

var needfulRequestPhraseIDs = []string{"help-reason-work", "help-reason-home"}

// streetFoodWantFor is the stand's food as something to ask for, if the town has a stand.
func (b *Town) streetFoodWantFor() (QuestWant, bool) {
	if b.ContentVersion < needfulRequestsVersion {
		return QuestWant{}, false
	}
	food, ok := b.Entities[url.PathEscape(b.WorldID)+"/stand-food"]
	if !ok || food.Kind != Item {
		return QuestWant{}, false
	}
	return QuestWant{streetFoodWant, food.Name}, true
}

// requestReason is why someone would ask another to fetch for them, if anything.
func (b *Town) requestReason(id string) string {
	w := b.needWeights(id)
	switch {
	case b.hasJob(id) && w[needWork] >= strongNeed:
		return reasonWork
	case w[needSolitude] >= 10 || w[needFamily] >= 10:
		return reasonHome
	}
	return ""
}

// needfulErrands gives the morning's askers their requests, those with a
// reason first.
func (b *Town) needfulErrands(today int64, askers []string, wants []QuestWant) {
	day := uint64(today)
	var first, rest []string
	for _, id := range askers {
		if b.requestReason(id) != "" {
			first = append(first, id)
		} else {
			rest = append(rest, id)
		}
	}
	askers = append(first, rest...) // Each group keeps the seeded shuffle.
	n := min(int(seededSample(b.Seed, "errand/count", day)%(maxDailyErrands+1)), len(askers), len(wants))
	used := make([]bool, len(wants))
	for i, giver := range askers[:n] {
		reason := b.requestReason(giver)
		pick := slices.IndexFunc(wants, func(w QuestWant) bool { return w.ID == streetFoodWant })
		if reason != reasonWork || pick < 0 || used[pick] {
			pick = slices.Index(used, false)
		}
		used[pick] = true
		id := errandPrefix + strconv.FormatUint(day, 10) + "-" + strconv.Itoa(i+1)
		b.Quests = append(b.Quests, Quest{ID: id, Giver: giver, Want: wants[pick].ID, Day: today, Reason: reason})
		b.note(giver, "request_made", EventPayload{Errand: id})
	}
}

// reasonWords is why the giver asks, said after the request.
func (b *Town) reasonWords(q Quest) string {
	switch q.Reason {
	case reasonWork:
		return " " + b.phrase("help-reason-work", "I can't get away from work.")
	case reasonHome:
		return " " + b.phrase("help-reason-home", "I'd rather not go out today.")
	}
	return ""
}

func (b *Town) validRequestReason(q Quest) error {
	if q.Reason == "" {
		return nil
	}
	if b.ContentVersion < needfulRequestsVersion || !q.isErrand() || (q.Reason != reasonWork && q.Reason != reasonHome) {
		return fmt.Errorf("invalid reason for request %q", q.ID)
	}
	return nil
}
