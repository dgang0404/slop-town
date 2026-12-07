// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

const openingDetailWordingVersion = 163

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
	if b.ContentVersion >= openingDetailWordingVersion {
		return b.fillPhrase("setting-town-workplace-age", fallback, map[string]string{
			"workplace": workplace,
			"years":     years,
		})
	}
	return fallback
}

func (b *Town) shopAgeLine(shop, years string, first bool) string {
	if first {
		fallback := "the " + shop + " opened " + years + " years ago"
		if b.ContentVersion >= openingDetailWordingVersion {
			return b.fillPhrase("setting-town-shop-opened", fallback, map[string]string{
				"shop":  shop,
				"years": years,
			})
		}
		return fallback
	}
	fallback := "the " + shop + " " + years
	if b.ContentVersion >= openingDetailWordingVersion {
		return b.fillPhrase("setting-town-shop-age", fallback, map[string]string{
			"shop":  shop,
			"years": years,
		})
	}
	return fallback
}

func (b *Town) lastingQuarrelLine(one, other, when string) string {
	fallback := one + " and " + other + " haven't got on since they quarrelled, " + when + "."
	if b.ContentVersion >= openingDetailWordingVersion {
		return b.fillPhrase("setting-lasting-quarrel", "{one} and {other} haven't got on since they quarrelled, {when}.", map[string]string{
			"one": one, "other": other, "when": when,
		})
	}
	return fallback
}

func (b *Town) lastingMarriageLine(couple, when string) string {
	fallback := couple + " married " + when + "."
	if b.ContentVersion >= openingDetailWordingVersion {
		return b.fillPhrase("setting-lasting-married", "{couple} married {when}.", map[string]string{
			"couple": couple, "when": when,
		})
	}
	return fallback
}

func (b *Town) mysteryNarrationText(moment string, fill map[string]string) string {
	if b.Content == nil {
		return ""
	}
	for _, n := range b.Content.MysteryNarration {
		if n.ID != moment {
			continue
		}
		if b.ContentVersion >= openingDetailWordingVersion {
			vars := map[string]string{}
			for k, v := range fill {
				vars[strings.Trim(k, "{}")] = v
			}
			return b.fillPhrase("mystery-narration-"+moment, n.Text, vars)
		}
		text := n.Text
		for k, v := range fill {
			text = strings.ReplaceAll(text, k, v)
		}
		return text
	}
	return ""
}
