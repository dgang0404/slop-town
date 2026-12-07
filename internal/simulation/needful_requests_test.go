// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Morning requests come from people's needs: those tied to work or home ask
// first, someone at work asks for lunch from the stand, and each says why.
func TestRequestsComeFromNeeds(t *testing.T) {
	reasons, lunches := map[string]int{}, 0
	for seed := range int64(8) {
		c := villageAt(t, Easy, seed)
		b := c.town
		food, hasFood := b.streetFoodWantFor()
		for day := int64(1); day <= 6; day++ {
			before := len(b.Quests)
			b.morningErrands(day)
			for _, q := range b.Quests[before:] {
				if q.Reason != b.requestReason(q.Giver) {
					t.Fatal("reason doesn't match the giver's needs", q)
				}
				reasons[q.Reason]++
				if _, ok := b.wantFor(q.Want); !ok {
					t.Fatal("unknown want", q.Want)
				}
				if q.Reason == reasonWork && hasFood && q.Want == streetFoodWant {
					lunches++
				}
				words, _ := b.helpReply(player, q.Giver)
				if q.Reason != "" && !strings.HasSuffix(words, strings.TrimSpace(b.reasonWords(q))) {
					t.Fatal("the reason isn't said", words)
				}
				if q.Want == streetFoodWant && !strings.Contains(words, food.Item) {
					t.Fatal("lunch not named", words)
				}
			}
			// Someone with a reason asks before anyone without one.
			var day1 []Quest
			for _, q := range b.Quests[before:] {
				day1 = append(day1, q)
			}
			for i := 1; i < len(day1); i++ {
				if day1[i-1].Reason == "" && day1[i].Reason != "" {
					t.Fatal("someone without a reason asked first", day1)
				}
			}
		}
		if !restores(t, b, c) {
			t.Fatal("requests with reasons don't restore")
		}
	}
	if reasons[reasonWork] == 0 || reasons[reasonHome] == 0 || lunches == 0 {
		t.Fatal("needs don't shape requests", reasons, lunches)
	}
	// An older town asks as before, without reasons or lunch.
	c := villageAt(t, Easy, 1)
	b := c.town
	b.ContentVersion = quietSoundVersion
	b.morningErrands(1)
	for _, q := range b.Quests {
		if q.Reason != "" || q.Want == streetFoodWant {
			t.Fatal("older town changed", q)
		}
	}
	if _, ok := b.streetFoodWantFor(); ok {
		t.Fatal("older town has lunch to ask for")
	}
}
