// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var openingDetailPhraseIDs = []string{
	"setting-town-workplace-age",
	"setting-town-shop-opened",
	"setting-town-shop-age",
	"setting-lasting-quarrel",
	"setting-lasting-married",
	"mystery-narration-found",
	"mystery-narration-wrong",
	"mystery-narration-solved",
	"mystery-narration-escaped",
}

func (b *Town) workplaceAgeLine(years string) string {
	workplace := b.workplaceKind()
	fallback := "The " + workplace + " has stood here for " + years + " years"

	return b.fillPhrase("setting-town-workplace-age", fallback, map[string]string{
		"workplace": workplace,
		"years":     years,
	})
}

func (b *Town) shopAgeLine(shop, years string, first bool) string {
	if first {
		fallback := "the " + shop + " opened " + years + " years ago"

		return b.fillPhrase("setting-town-shop-opened", fallback, map[string]string{
			"shop":  shop,
			"years": years,
		})
	}
	fallback := "the " + shop + " " + years

	return b.fillPhrase("setting-town-shop-age", fallback, map[string]string{
		"shop":  shop,
		"years": years,
	})
}

func (b *Town) lastingQuarrelLine(one, other, when string) string {

	return b.fillPhrase("setting-lasting-quarrel", "{one} and {other} haven't got on since they quarrelled, {when}.", map[string]string{
		"one": one, "other": other, "when": when,
	})
}

func (b *Town) lastingMarriageLine(couple, when string) string {

	return b.fillPhrase("setting-lasting-married", "{couple} married {when}.", map[string]string{
		"couple": couple, "when": when,
	})
}

func (b *Town) mysteryNarrationText(moment string, fill map[string]string) string {
	if b.Content == nil {
		return ""
	}
	for _, n := range b.Content.MysteryNarration {
		if n.ID != moment {
			continue
		}

		vars := map[string]string{}
		for k, v := range fill {
			vars[strings.Trim(k, "{}")] = v
		}
		return b.fillPhrase("mystery-narration-"+moment, n.Text, vars)
	}
	return ""
}
