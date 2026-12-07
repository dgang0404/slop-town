// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var observedVerbPhraseID = map[ActionKind]string{
	ActionOpen:    "observed-verb-open",
	ActionClose:   "observed-verb-close",
	ActionKnock:   "observed-verb-knock",
	ActionHarvest: "observed-verb-harvest",
	ActionTake:    "observed-verb-take",
	ActionPut:     "observed-verb-put",
	ActionDrop:    "observed-verb-drop",
	ActionHide:    "observed-verb-hide",
}

var batchQualityPhraseID = map[int]string{
	denseBatch:      "chronicle-batch-dense",
	plainBatch:      "chronicle-batch-plain",
	goodBatch:       "chronicle-batch-good",
	excellentBatch:  "chronicle-batch-excellent",
}

const witnessWordingVersion = 166

var witnessPhraseIDs []string

func init() {
	for _, id := range observedVerbPhraseID {
		witnessPhraseIDs = append(witnessPhraseIDs, id)
	}
	for _, id := range batchQualityPhraseID {
		witnessPhraseIDs = append(witnessPhraseIDs, id)
	}
	seen := map[string]bool{}
	for _, forms := range personalExpressions {
		for _, form := range forms {
			id := expressionMemoryPhraseID(form.kind)
			if !seen[id] {
				witnessPhraseIDs = append(witnessPhraseIDs, id)
				seen[id] = true
			}
		}
	}
	for _, id := range []string{expressionMemoryPhraseID(glancedAway), "witness-perceived-clause"} {
		if !seen[id] {
			witnessPhraseIDs = append(witnessPhraseIDs, id)
			seen[id] = true
		}
	}
}

func expressionMemoryPhraseID(kind string) string {
	return "expression-memory-" + strings.ReplaceAll(kind, "_", "-")
}

func (b *Town) expressionMemoryPhrase(kind string) string {
	form, fromForms := personalExpression(kind)
	fallback := ""
	if fromForms {
		fallback = form.memory
	} else if words, ok := expressionMemory[kind]; ok {
		fallback = words
	}
	if b.ContentVersion >= witnessWordingVersion && fallback != "" {
		return b.phrase(expressionMemoryPhraseID(kind), fallback)
	}
	if words, ok := expressionMemory[kind]; ok {
		return words
	}
	if fromForms {
		return form.memory
	}
	return ""
}

func (b *Town) witnessedPerceivedClause(prefixID, prefixFallback, clause string) string {
	prefix := b.phrase(prefixID, prefixFallback)
	if b.ContentVersion >= witnessWordingVersion {
		return b.fillPhrase("witness-perceived-clause", prefix+clause, map[string]string{"prefix": prefix, "clause": clause})
	}
	return prefix + clause
}

func (b *Town) observedActionVerb(action ActionKind) string {
	fallback := string(action)
	if id, ok := observedVerbPhraseID[action]; ok && b.ContentVersion >= witnessWordingVersion {
		return b.phrase(id, fallback)
	}
	return fallback
}

func (b *Town) batchQualityWord(batch int) string {
	fallback := batchWords[batch]
	if id, ok := batchQualityPhraseID[batch]; ok && b.ContentVersion >= witnessWordingVersion {
		return b.phrase(id, fallback)
	}
	return fallback
}