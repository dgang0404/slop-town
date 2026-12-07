// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

const contentPhraseWordingVersion = 159

const packListWordingVersion = 175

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
	baseReason := map[string]bool{}
	for _, r := range basementReasons {
		baseReason[r.ID] = true
	}
	for _, r := range b.reasonList() {
		id := "basement-reason-" + r.ID
		if baseReason[r.ID] || seen[id] {
			continue
		}
		extra = append(extra, id)
		seen[id] = true
	}
	baseKeepsake := map[string]bool{}
	for _, k := range keepsakes {
		baseKeepsake[k.ID] = true
	}
	for _, k := range b.keepsakeKinds() {
		id := "keepsake-use-" + k.ID
		if baseKeepsake[k.ID] || seen[id] {
			continue
		}
		extra = append(extra, id)
		seen[id] = true
	}
	basePlay := map[string]bool{}
	for _, p := range plays {
		basePlay[p.ID] = true
	}
	for _, p := range b.playList() {
		if basePlay[p.ID] {
			continue
		}
		for i := range p.Stages {
			id := playStageTitleID(p.ID, i)
			if seen[id] {
				continue
			}
			extra = append(extra, id)
			seen[id] = true
		}
		for _, s := range p.Stages {
			for _, l := range s.Lines {
				for _, id := range []string{playLineTextID(l.ID), playLineSourceID(l.ID)} {
					if seen[id] {
						continue
					}
					extra = append(extra, id)
					seen[id] = true
				}
			}
		}
	}
	if b.Content != nil {
		for _, w := range b.Content.Weapons {
			for _, id := range []string{"weapon-harm-" + w.ID, "weapon-trace-" + w.ID} {
				if seen[id] {
					continue
				}
				extra = append(extra, id)
				seen[id] = true
			}
			if w.Look != "" {
				id := "weapon-look-" + w.ID
				if !seen[id] {
					extra = append(extra, id)
					seen[id] = true
				}
			}
		}
		for _, m := range b.Content.Motives {
			id := "motive-" + m.ID
			if seen[id] {
				continue
			}
			extra = append(extra, id)
			seen[id] = true
		}
	}
	return extra
}

func (b *Town) packListPhraseIDs() []string {
	var ids []string
	for _, r := range b.reasonList() {
		ids = append(ids, "basement-reason-"+r.ID)
	}
	for _, k := range b.keepsakeKinds() {
		ids = append(ids, "keepsake-use-"+k.ID)
	}
	return ids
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
