// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

const chronicleWordingVersion = 164

var chroniclePhraseIDs = []string{
	"chronicle-leave-shop",
	"chronicle-set-off",
	"chronicle-go-out",
	"chronicle-go-into-shop",
	"chronicle-go-into-workplace",
	"chronicle-goal-reached",
	"chronicle-go-home",
	"chronicle-item-given",
	"chronicle-item-given-reward",
	"chronicle-request-made",
	"chronicle-request-dropped",
	"chronicle-bread-baked",
	"chronicle-flour-restocked",
	"chronicle-flour-used-up",
	"chronicle-crime-committed",
	"chronicle-item-wilted",
	"chronicle-accuse",
	"chronicle-accuse-truth",
	"chronicle-accuse-wrong",
	"chronicle-accuse-escaped",
}

func (b *Town) chroniclePhrase(id, fallback string, vars map[string]string) string {
	if b.ContentVersion >= chronicleWordingVersion {
		return b.fillPhrase(id, fallback, vars)
	}
	parts := make([]string, 0, len(vars)*2)
	for key, val := range vars {
		parts = append(parts, "{"+key+"}", val)
	}
	return strings.NewReplacer(parts...).Replace(fallback)
}

// chronicleEventLine is the sentence for one event, or "" if it isn't one the
// chronicle tells.
func (b *Town) chronicleEventLine(e Event) string {
	who := capitalize(b.called(e.ActorID))
	p := e.Payload
	switch e.Kind {
	case "actor_went_out":
		if bz := b.businessOn(p.Target); bz != nil {
			shop := b.shopName(bz)
			return b.chroniclePhrase("chronicle-leave-shop", "{who} leaves the {shop}.", map[string]string{"who": who, "shop": shop})
		}
		if address := b.Address(e.ActorID); address != "" && b.homeOf(e.ActorID).FloorID == p.Target {
			return b.chroniclePhrase("chronicle-set-off", "{who} sets off from {address}.", map[string]string{"who": who, "address": address})
		}
		return b.chroniclePhrase("chronicle-go-out", "{who} goes out.", map[string]string{"who": who})
	case "actor_went_in":
		if bz := b.businessOn(p.Target); bz != nil {
			shop := b.shopName(bz)
			return b.chroniclePhrase("chronicle-go-into-shop", "{who} goes into the {shop}.", map[string]string{"who": who, "shop": shop})
		}
	case "actor_moved":
		if p.Target == b.InteriorID && b.inPlace(p.Destination, b.InteriorID) {
			workplace := b.workplaceKind()
			fallback := "{who} goes into the " + workplace + "."
			return b.chroniclePhrase("chronicle-go-into-workplace", fallback, map[string]string{"who": who, "workplace": workplace})
		}
	case goalReached:
		if g, ok := b.goalOf(e.ActorID); ok {
			return b.chroniclePhrase("chronicle-goal-reached", "{who}'s hope comes true: {goal}.", map[string]string{"who": who, "goal": g.Name})
		}
	case "mystery_accused":
		return b.accusationLine(e)
	case "actor_went_home":
		return b.chroniclePhrase("chronicle-go-home", "{who} goes home.", map[string]string{"who": who})
	case "item_given":
		if p.Errand == "" && p.Reward == "" {
			return ""
		}
		holder := b.called(p.HolderID)
		item := b.Entities[p.Target].Name
		line := b.chroniclePhrase("chronicle-item-given", "{who} brings {holder} the {item}, as they asked", map[string]string{
			"who": who, "holder": holder, "item": item,
		})
		if p.Reward != "" {
			reward := b.Entities[p.Reward].Name
			line += b.chroniclePhrase("chronicle-item-given-reward", ", and is given the {reward}", map[string]string{"reward": reward})
		}
		return line + "."
	case "request_made", "request_dropped":
		want := ""
		for _, q := range b.Quests {
			if q.ID == p.Errand {
				w, _ := b.wantFor(q.Want)
				want = w.Item
			}
		}
		if e.Kind == "request_made" {
			return b.chroniclePhrase("chronicle-request-made", "{who} would like a {want}.", map[string]string{"who": who, "want": want})
		}
		return b.chroniclePhrase("chronicle-request-dropped", "{who} gives up on the {want}.", map[string]string{"who": who, "want": want})
	case "bread_baked":
		batch := b.batchQualityWord(p.Batch)
		if goods := b.goods(); goods != "" {
			return b.chroniclePhrase("chronicle-goods-baked", "{who} bakes the day's "+goods+". It turns out {batch}.", map[string]string{"who": who, "batch": batch, "goods": goods})
		}
		return b.chroniclePhrase("chronicle-bread-baked", "{who} bakes the day's bread. It turns out {batch}.", map[string]string{"who": who, "batch": batch})
	case "flour_restocked":
		return b.chroniclePhrase("chronicle-flour-restocked", "{who} brings in a new sack of flour.", map[string]string{"who": who})
	case "item_used_up":
		return b.chroniclePhrase("chronicle-flour-used-up", "The last of a sack of flour is used up.", nil)
	case "crime_committed":
		return b.chroniclePhrase("chronicle-crime-committed", "{who} strikes {target} with the {weapon}. Nobody sees.", map[string]string{
			"who": who, "target": b.called(p.Target), "weapon": b.Entities[p.ItemID].Name,
		})
	case "body_found":
		return b.FoundLine()
	case "item_wilted":
		item := b.Entities[e.ActorID].Name
		return b.chroniclePhrase("chronicle-item-wilted", "A {item} wilts away.", map[string]string{"item": item})
	}
	return ""
}
