// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// What a fixed thing is, in one plain word, for whoever draws the map
// (owner, 22 December 2026: give the sink, the armchair, the loo, the
// cupboard, the coop and the work station each their own picture). The word
// says what the thing is, never how it looks: a seat is a seat whether the
// catalog calls it an armchair or a settee, and a town's toilet is a toilet
// whatever its era calls it. Things the world makes from elsewhere, with no
// such word, have none, and are drawn by their kind alone.
var thingLooks = map[string]string{
	"toilet": "toilet", "conveniences": "toilet",
	"washstand": "washstand",
	"table":     "table",
	"seat":      "seat",
	"picture":   "picture",
	"bedside":   "bedside",
	"bench":     "station", "station": "station",
	"counter":  "counter",
	"supplies": "supplies",
	"cupboard": "cupboard", "wardrobe": "wardrobe", "pantry": "pantry",
	"laying-coop": "coop",
	"food-stand":  "stand",
	"stage":       "stage",
	"tool":        "tool",
	"tree":        "tree", "bush": "bush", "flowers": "flowers", // scenery.go
}

// fixedLook is a fixed thing's plain word, from the last part of its id.
func fixedLook(id string) string {
	last := id[strings.LastIndexAny(id, "/-")+1:]
	if look, ok := thingLooks[last]; ok {
		return look
	}
	if i := strings.LastIndex(id, "/"); i >= 0 { // Two-word ends, such as laying-coop.
		if look, ok := thingLooks[id[i+1:]]; ok {
			return look
		}
	}
	return ""
}
