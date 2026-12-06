// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"
)

const actionWordingVersion = 128

var kneadPhraseIDs = []string{"knead-dense", "knead-springy", "knead-unavailable", "knead-need-bench"}

func (setup BakerySetup) addActionPhrases(b *Bakery) error {
	if b.ContentVersion < actionWordingVersion || setup.Phrases == nil {
		return nil
	}
	b.Phrases = map[string]string{}
	for _, id := range kneadPhraseIDs {
		body, err := setup.Phrases(id)
		if err != nil {
			return err
		}
		b.Phrases[id] = body
	}
	return nil
}

func (b *Bakery) phrase(id, fallback string) string {
	if b.ContentVersion >= actionWordingVersion && b.Phrases != nil {
		if body := b.Phrases[id]; body != "" {
			return body
		}
	}
	return fallback
}

func (b *Bakery) prepBenchName() string {
	id := url.PathEscape(b.WorldID) + "/prep-bench"
	if e, ok := b.Entities[id]; ok && e.Name != "" {
		return e.Name
	}
	return "prep bench"
}

func (b *Bakery) kneadMessage(light bool) string {
	if light {
		return b.phrase("knead-springy", "You knead the dough until it feels light and springy.")
	}
	return b.phrase("knead-dense", "You knead the dough into a dense loaf.")
}

func (b *Bakery) kneadUnavailableHere() string {
	return b.phrase("knead-unavailable", "You can't knead dough here.")
}

func (b *Bakery) kneadNeedBench() string {
	fallback := "You need to stand at the prep bench to knead dough."
	text := b.phrase("knead-need-bench", fallback)
	return strings.NewReplacer("{bench}", b.prepBenchName()).Replace(text)
}

func (b *Bakery) validatePhrases() error {
	if b.ContentVersion < actionWordingVersion {
		return nil
	}
	for _, id := range kneadPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	return nil
}