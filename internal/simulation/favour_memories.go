// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Remembered favours, told specifically (docs/plans/depth.md, later play
// notes). From favourMemoryVersion a kept memory of being brought what one
// asked for keeps what it was and, for a request with a reason, why they
// couldn't fetch it themselves. Told back, it is that favour and no other:
// “I keep thinking of the day Oskar Novak brought me the carrot I'd asked
// for, when I couldn't get away from work.” Memories kept before, or from
// before the story, are told as they were.
const favourMemoryVersion = 209

var favourMemoryPhraseIDs = []string{"memory-reply-help-item", "memory-reply-help-why-work", "memory-reply-help-why-home"}

// noteFavour adds what was given, and why it was asked for, to a help memory.
func (b *Town) noteFavour(e Event, m *KeptMemory) {
	if b.ContentVersion < favourMemoryVersion || m.Kind != memoryHelp || e.Kind != "item_given" {
		return
	}
	m.Item = b.Entities[e.Payload.Target].Name
	if i := slices.IndexFunc(b.Quests, func(q Quest) bool { return q.ID == e.Payload.Errand }); e.Payload.Errand != "" && i >= 0 {
		m.Why = b.Quests[i].Reason
	}
}

// favourWords is the specific telling of a help memory, if it kept the favour.
func (b *Town) favourWords(m KeptMemory, who string) (string, bool) {
	if m.Item == "" {
		return "", false
	}
	vars := map[string]string{"who": who, "item": m.Item}
	words := b.fillPhrase("memory-reply-help-item", "I keep thinking of the day "+who+" brought me the "+m.Item+" I'd asked for", vars)
	switch m.Why {
	case reasonWork:
		words += b.phrase("memory-reply-help-why-work", ", when I couldn't get away from work")
	case reasonHome:
		words += b.phrase("memory-reply-help-why-home", ", when I'd rather not have gone out")
	}
	return words + ".", true
}

func (b *Town) validFavour(k KeptMemory) bool {
	if k.Item == "" && k.Why == "" {
		return true
	}
	return b.ContentVersion >= favourMemoryVersion && k.Kind == memoryHelp && k.Item != "" && (k.Why == "" || k.Why == reasonWork || k.Why == reasonHome)
}
