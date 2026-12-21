// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

var loreIDs = []string{"lore-mint", "lore-chamomile", "lore-lavender", "lore-nettle"}

func (b *Town) herbStories(id string) []string {
	if b.plantSeller(id, "herb-shop") == "" {
		return nil
	}
	var choices []string
	for _, crop := range b.herbs() {
		if b.Phrases["lore-"+crop] != "" {
			choices = append(choices, "ask "+crop)
		}
	}
	return choices
}

func (b *Town) herbStory(id, crop string) (spatialEffect, bool) {
	if !slices.Contains(b.herbStories(id), "ask "+crop) {
		return spatialEffect{}, false
	}
	teacher := b.plantSeller(id, "herb-shop")
	story := b.phrase("lore-"+crop, "“That is an old story here.”")
	return spatialEffect{kind: "herb_story", entityID: id, entity: b.Entities[id], payload: EventPayload{Target: teacher, Body: crop}, message: b.fillPhrase("flower-seller", "{who} says, {meaning}", map[string]string{"who": capitalize(b.theName(teacher)), "meaning": story})}, true
}
