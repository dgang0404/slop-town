// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

const contentPhraseWordingVersion = 159

// contentPackPhraseIDs lists catalog phrase IDs for pack goals, epigraphs and
// settings on this town's merged content that are not already loaded from the base lists.
func (b *Town) contentPackPhraseIDs() []string {
	seen := map[string]bool{}
	for _, id := range scenePresencePhraseIDs {
		if strings.HasPrefix(id, "goal-") {
			seen[id] = true
		}
	}
	for _, id := range epigraphPhraseIDs {
		seen[id] = true
	}
	for _, id := range settingPhraseIDs {
		seen[id] = true
	}
	for _, id := range openingDetailPhraseIDs {
		seen[id] = true
	}
	var extra []string
	for _, g := range b.goalList() {
		for _, suffix := range []string{"-hope", "-pull", "-done"} {
			id := "goal-" + g.ID + suffix
			if seen[id] {
				continue
			}
			extra = append(extra, id)
			seen[id] = true
		}
	}
	for _, e := range b.epigraphList() {
		for _, suffix := range []string{"-text", "-source"} {
			id := "epigraph-" + e.ID + suffix
			if seen[id] {
				continue
			}
			extra = append(extra, id)
			seen[id] = true
		}
	}
	for _, s := range b.settingList() {
		id := "setting-" + s.ID
		if seen[id] {
			continue
		}
		extra = append(extra, id)
		seen[id] = true
	}
	if b.Content != nil {
		for _, n := range b.Content.MysteryNarration {
			id := "mystery-narration-" + n.ID
			if seen[id] {
				continue
			}
			extra = append(extra, id)
			seen[id] = true
		}
	}
	return extra
}

func (b *Town) optionalContentPhraseIDs() map[string]bool {
	if b.ContentVersion < contentPhraseWordingVersion {
		return nil
	}
	optional := map[string]bool{}
	for _, id := range b.contentPackPhraseIDs() {
		optional[id] = true
	}
	return optional
}