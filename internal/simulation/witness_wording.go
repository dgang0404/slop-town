// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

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

const witnessWordingVersion = 165

var witnessPhraseIDs []string

func init() {
	for _, id := range observedVerbPhraseID {
		witnessPhraseIDs = append(witnessPhraseIDs, id)
	}
	for _, id := range batchQualityPhraseID {
		witnessPhraseIDs = append(witnessPhraseIDs, id)
	}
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