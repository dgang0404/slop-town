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

// What a carried or loose thing is, by a word in its name, for the map's
// picture (owner, 22 December 2026: use more of the open sprites). The
// first kind whose word is in the name wins; a name with none is drawn as a
// plain item. Food eggs keep their own picture, and a bug jar its jar.
var itemLooks = []struct{ look, words string }{
	{"tin", "tin"},
	{"meat", "sausages pork bacon ham"},
	{"fish", "kippers crab fish"},
	{"fruit", "apple apples carrots strawberries pear"},
	{"baked", "loaf bun pasty scone cake pie bread"},
	{"bowl", "stew soup eggs crisps"},
	{"herbs", "sprig bundle chamomile lavender nettle heather mint"},
	{"flowers", "tulips rose fern flowers"},
	{"drink", "ale coffee tea tonic draught oil"},
	{"book", "book novel notebook guidebook bookmark"},
	{"paper", "newspaper magazine poster postcard envelopes stamps photograph"},
	{"jewellery", "ring earrings"},
	{"hat", "hat"},
	{"clothes", "scarf gloves laces"},
	{"candle", "candles candle"},
	{"clock", "clock watch"},
	{"pen", "pen"},
	{"key", "key padlock"},
	{"music", "fiddle"},
	{"cards", "cards"},
	{"toy", "jigsaw top kite"},
	{"sewing", "thread ribbon buttons string"},
}

func itemLook(name string) string {
	words := strings.Fields(strings.ToLower(name))
	for _, l := range itemLooks {
		for _, w := range strings.Fields(l.words) {
			for _, n := range words {
				if n == w {
					return l.look
				}
			}
		}
	}
	return ""
}
