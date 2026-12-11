// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const (
	actionWordingVersion             = 128
	longActionWordingVersion         = 129
	questWordingVersion              = 130
	dialogueWordingVersion           = 133
	talkMenuWordingVersion           = 141
	dialogueReplyWordingVersion      = 142
	dialogueComposedWordingVersion   = 143
	dialogueAnswerWordingVersion     = 144
	dialogueMemoryWordingVersion     = 145
	sceneNarrationWordingVersion     = 146
	dialogueRelayWordingVersion      = 147
	sightingClauseWordingVersion     = 148
	witnessDetailWordingVersion      = 149
	scenePresenceWordingVersion      = 150
	narrationWordingVersion          = 151
	narrationDiscoveryWordingVersion = 152
	journalProseWordingVersion       = 153
	journalOutcomeWordingVersion     = 154
	journalIndexWordingVersion       = 155
)

var kneadPhraseIDs = []string{"knead-dense", "knead-springy", "knead-unavailable", "knead-need-bench"}

var questPhraseIDs = []string{
	"task-open-errand", "task-open-keepsake", "task-done-errand", "task-done-keepsake",
	"help-ask-errand", "help-ask-keepsake", "help-no", "help-done-speaker", "help-done-other",
}

var dialoguePhraseIDs = []string{
	"help-intent", "give-base", "give-errand-thanks", "give-reward-thanks",
	"preview-arrived-unknown", "preview-arrived-known", "intro-already-knows", "intro-self-to",
}

var talkMenuPhraseIDs = []string{
	"talk-greet", "talk-check-in", "talk-mind", "talk-apology", "talk-bread", "talk-news",
	"talk-console", "talk-console-reply", "talk-more-news", "talk-short", "talk-short-reply",
}

var dialogueReplyPhraseIDs = []string{
	"reply-private", "reply-report-thanks", "reply-apology", "reply-quiet", "reply-greet", "reply-greet-known",
	"reply-all-right", "reply-witness-denied",
	"check-in-fine", "check-in-needs-seat", "check-in-resting", "check-in-relieved", "check-in-shaken",
	"rumor-made-up", "rumor-reply", "rumor-sit-down",
}

var dialogueComposedPhraseIDs = []string{
	"reply-no-hearsay", "reply-no-hearsay-firsthand", "reply-no-news", "reply-no-more-news", "reply-no-conversation", "reply-no-intro",
	"rumor-retell-pass-on", "rumor-retell-passed-claim",
	"rumor-retell-witness-ask", "rumor-retell-witness-ask-from",
	"rumor-retell-table-own", "rumor-retell-table-to-me", "rumor-retell-table-at",
	"rumor-retell-table-pass-own", "rumor-retell-table-pass-to-me", "rumor-retell-table-pass-at",
}

var dialogueAnswerPhraseIDs = []string{
	"reply-confirm-source", "reply-confirm-said", "reply-confirm-yes",
	"reply-notice-no", "reply-notice-yes",
	"reply-contact-keep-number", "reply-contact-address", "reply-contact-keep-address",
	"reply-supply-need", "reply-supply-have", "reply-supply-asked", "reply-supply-saw-drawer",
	"check-in-breather-offer", "check-in-breather-yes",
}

var sceneNarrationPhraseIDs = []string{
	"scene-in-workroom", "scene-in-apartment", "scene-in-van", "scene-in-basement", "scene-in-hosted-basement",
	"scene-in-porters-basement", "scene-in-house", "scene-in-living-room", "scene-in-bedroom", "scene-on-street",
	"scene-in-bakery-doorway", "scene-in-bakery", "scene-sitting-down", "scene-tired-legs", "scene-feeling-relieved",
	"scene-lingering-relief", "scene-footsteps", "scene-door-creak", "scene-clatter", "scene-knock", "scene-thud", "scene-shout-for-help", "scene-scuffle",
	"scene-dim-light", "scene-good-spirits", "scene-feeling-low", "scene-had-enough-of-people", "scene-want-company",
	"scene-want-solitude", "scene-want-air", "scene-want-family", "scene-want-ease", "scene-want-work", "scene-crouching-behind",
	"perceived-saw-prefix", "perceived-heard-prefix", "observed-rest", "observed-fall", "observed-fall-with",
}

var dialogueRelayPhraseIDs = []string{
	"relay-confirm-self", "relay-confirm-other", "relay-report-self", "relay-report-other",
	"overheard-relay-confirm-self", "overheard-relay-confirm-other",
	"overheard-relay-report-self", "overheard-relay-report-other",
	"overheard-passed",
	"overheard-checkin-open", "overheard-account-confirm", "overheard-account-report",
}

var sightingClausePhraseIDs = []string{
	"sighting-confirm", "sighting-report", "witness-said-you",
	"observed-evening-go-out", "observed-evening-go-home", "observed-evening-move",
	"observed-generic", "observed-hand-move", "observed-hand-near",
	"observed-expression-my", "observed-expression-your", "observed-expression-possessive", "observed-expression-plain",
	"scene-in-shop", "scene-in-home",
}

var witnessDetailPhraseIDs = []string{
	"sound-footsteps", "sound-door-creak", "sound-clatter", "sound-knock", "sound-thud", "sound-shout-for-help", "sound-scuffle",
	"object-the", "object-harvest", "object-knock", "object-hide", "object-put",
	"scene-see-entity", "scene-holder-in",
	"account-expression-saw",
	"correction-full-direct", "correction-full-passed",
}

var scenePresencePhraseIDs = []string{
	"scene-recognize-intro", "scene-familiar-face", "scene-familiar-role",
	"scene-shoulders-relaxed", "scene-preoccupied", "scene-smiling", "scene-jaw-set",
	"scene-flushed", "scene-red-face", "scene-face-look",
	"scene-grief-face",
	"clue-ask-last-night", "clue-alibi", "clue-alibi-witness", "clue-last-night-empty", "clue-last-night-done", "clue-last-night-at",
	"goal-find-love-hope", "goal-find-love-pull", "goal-find-love-done",
	"goal-well-liked-hope", "goal-well-liked-pull", "goal-well-liked-done",
	"goal-trusted-hope", "goal-trusted-pull", "goal-trusted-done",
	"goal-learned-hope", "goal-learned-pull", "goal-learned-done",
}

var narrationPhraseIDs = []string{
	"condole-warm", "condole-outgoing", "condole-introverted", "condole-prickly", "condole-careful",
	"narr-social-ready", "narr-relief-passes", "narr-get-up", "narr-sit-down", "narr-good-spirits-settle", "narr-not-low",
	"narr-leave-cover", "narr-daylight-doorway",
	"narr-see-hand", "narr-actor-sits", "narr-actor-hides", "narr-actor-knocks", "narr-actor-does",
	"journal-saw-hand", "journal-saw-intro", "journal-saw-rest", "journal-saw-fall", "journal-saw-fall-with", "journal-saw-action",
}

var narrationDiscoveryPhraseIDs = []string{
	"narr-enter-place", "narr-reach-place", "narr-step-onto",
	"narr-carry", "narr-person-return", "narr-notice-person", "narr-see-thing",
	"narr-subject-is", "narr-subject-now", "narr-closer", "narr-closer-bearing",
	"narr-farther", "narr-step", "narr-beside-you",
	"narr-out-of-sight", "narr-no-longer-see",
	"narr-pick-up-saw", "narr-one-step",
}

var containerRevealPhraseIDs = []string{
	"narr-open-find", "narr-inside-lies", "narr-inside-lie",
}

var journalProsePhraseIDs = []string{
	"journal-empty",
	"journal-wait", "journal-wait-while",
	"journal-chapter-begin", "journal-chapter-bakery", "journal-chapter-introductions", "journal-chapter-meeting",
	"journal-call-out", "journal-call-in",
	"journal-ask-other-open", "journal-answer-first",
	"journal-table-ask", "journal-talked-over",
	"journal-cutin-try", "journal-cutin-on", "journal-table-none",
	"journal-complain",
	"journal-heard-out", "journal-heard-out-reply",
	"journal-quiet-ask", "journal-quiet-reply",
	"journal-drew-in",
	"journal-ask-with", "journal-reply-with", "journal-held-reply",
	"journal-said-to", "journal-said-to-me", "journal-i-replied",
}

var dialogueMemoryPhraseIDs = []string{
	"reply-mind-embarrassed", "reply-mind-irritated", "reply-mind-worn-out", "reply-mind-pleased",
	"reply-mind-going-well", "reply-mind-feeling-low", "reply-mind-empty",
	"reply-bread-not-yet", "reply-bread-excellent", "reply-bread-good", "reply-bread-plain", "reply-bread-dense",
	"memory-reply-goal", "memory-reply-goal-done", "memory-reply-death", "memory-reply-lie", "memory-reply-wed",
	"memory-reply-quarrel", "memory-reply-help", "memory-reply-default",
	"sighting-intro-self-confirm", "sighting-intro-self", "sighting-intro-other-confirm", "sighting-intro-other",
	"narr-walk-within-reach",
}

var longActionPhraseIDs = []string{
	"long-keep-resting", "long-finish-resting", "long-stop-resting",
	"long-keep-kneading", "long-finish-kneading", "long-stop-kneading",
	"long-keep-watering", "long-finish-watering", "long-stop-watering",
	"rest-turn", "rest-begin", "water-plant", "wake-up",
}

func (setup TownSetup) addActionPhrases(b *Town) error {
	if b.ContentVersion < actionWordingVersion || setup.Phrases == nil {
		return nil
	}
	ids := append([]string{}, kneadPhraseIDs...)
	if b.ContentVersion >= longActionWordingVersion {
		ids = append(ids, longActionPhraseIDs...)
	}
	if b.ContentVersion >= questWordingVersion {
		ids = append(ids, questPhraseIDs...)
	}
	if b.ContentVersion >= dialogueWordingVersion {
		ids = append(ids, dialoguePhraseIDs...)
	}
	if b.ContentVersion >= talkMenuWordingVersion {
		ids = append(ids, talkMenuPhraseIDs...)
	}
	if b.ContentVersion >= dialogueReplyWordingVersion {
		ids = append(ids, dialogueReplyPhraseIDs...)
	}
	if b.ContentVersion >= dialogueComposedWordingVersion {
		ids = append(ids, dialogueComposedPhraseIDs...)
	}
	if b.ContentVersion >= dialogueAnswerWordingVersion {
		ids = append(ids, dialogueAnswerPhraseIDs...)
	}
	if b.ContentVersion >= dialogueMemoryWordingVersion {
		ids = append(ids, dialogueMemoryPhraseIDs...)
	}
	if b.ContentVersion >= sceneNarrationWordingVersion {
		ids = append(ids, sceneNarrationPhraseIDs...)
	}
	if b.ContentVersion >= dialogueRelayWordingVersion {
		ids = append(ids, dialogueRelayPhraseIDs...)
	}
	if b.ContentVersion >= sightingClauseWordingVersion {
		ids = append(ids, sightingClausePhraseIDs...)
	}
	if b.ContentVersion >= witnessDetailWordingVersion {
		ids = append(ids, witnessDetailPhraseIDs...)
	}
	if b.ContentVersion >= scenePresenceWordingVersion {
		ids = append(ids, scenePresencePhraseIDs...)
	}
	if b.ContentVersion >= narrationWordingVersion {
		ids = append(ids, narrationPhraseIDs...)
	}
	if b.ContentVersion >= narrationDiscoveryWordingVersion {
		ids = append(ids, narrationDiscoveryPhraseIDs...)
	}
	if b.ContentVersion >= journalProseWordingVersion {
		ids = append(ids, journalProsePhraseIDs...)
		ids = append(ids, containerRevealPhraseIDs...)
	}
	if b.ContentVersion >= journalOutcomeWordingVersion {
		ids = append(ids, journalOutcomePhraseIDs...)
	}
	if b.ContentVersion >= journalIndexWordingVersion {
		ids = append(ids, journalIndexPhraseIDs...)
	}
	if b.ContentVersion >= journalRecapWordingVersion {
		ids = append(ids, journalRecapPhraseIDs...)
	}
	if b.ContentVersion >= journalRecapVoiceWordingVersion {
		ids = append(ids, journalRecapVoicePhraseIDs...)
	}
	if b.ContentVersion >= journalOutcomeVerbWordingVersion {
		ids = append(ids, journalOutcomeVerbPhraseIDs...)
	}
	if b.ContentVersion >= epigraphWordingVersion {
		ids = append(ids, epigraphPhraseIDs...)
	}
	if b.ContentVersion >= contentPhraseWordingVersion {
		ids = append(ids, b.contentPackPhraseIDs()...)
	}
	if b.ContentVersion >= settingWordingVersion {
		ids = append(ids, settingPhraseIDs...)
	}
	if b.ContentVersion >= openingDetailWordingVersion {
		ids = append(ids, openingDetailPhraseIDs...)
	}
	if b.ContentVersion >= chronicleWordingVersion {
		ids = append(ids, chroniclePhraseIDs...)
	}
	if b.ContentVersion >= witnessWordingVersion {
		ids = append(ids, witnessPhraseIDs...)
	}
	if b.ContentVersion >= spatialWordingVersion {
		ids = append(ids, spatialPhraseIDs...)
	}
	if b.ContentVersion >= dialogueShellWordingVersion {
		ids = append(ids, dialogueShellPhraseIDs...)
	}
	if b.ContentVersion >= playerMomentWordingVersion {
		ids = append(ids, playerMomentPhraseIDs...)
	}
	if b.ContentVersion >= actionFailureWordingVersion {
		ids = append(ids, actionFailurePhraseIDs...)
	}
	if b.ContentVersion >= packListWordingVersion {
		ids = append(ids, b.packListPhraseIDs()...)
	}
	if b.ContentVersion >= mysteryPackWordingVersion {
		ids = append(ids, b.mysteryPackPhraseIDs()...)
	}
	if b.ContentVersion >= playStageWordingVersion {
		ids = append(ids, crimePlacePhraseIDs...)
		ids = append(ids, "phone-share-number")
		ids = append(ids, b.playStagePhraseIDs()...)
	}
	if b.ContentVersion >= checkInAccountWordingVersion {
		ids = append(ids, checkInAccountPhraseIDs...)
	}
	if b.ContentVersion >= verbAgreementVersion {
		ids = append(ids, verbAgreementPhraseIDs...)
	}
	if b.ContentVersion >= closerLookVersion {
		ids = append(ids, closerLookPhraseIDs...)
	}
	if b.ContentVersion >= quietSoundVersion {
		ids = append(ids, quietSoundPhraseIDs...)
	}
	if b.ContentVersion >= needfulRequestsVersion {
		ids = append(ids, needfulRequestPhraseIDs...)
	}
	if b.ContentVersion >= lendHandVersion {
		ids = append(ids, lendHandPhraseIDs...)
	}
	if b.ContentVersion >= handTaskVersion {
		ids = append(ids, handTaskPhraseIDs...)
	}
	if b.ContentVersion >= reportNamesVersion {
		ids = append(ids, reportNamePhraseIDs...)
	}
	if b.ContentVersion >= favourMemoryVersion {
		ids = append(ids, favourMemoryPhraseIDs...)
	}
	if b.ContentVersion >= tableSeatVersion {
		ids = append(ids, tableSeatPhraseIDs...)
	}
	if b.ContentVersion >= followUpVersion {
		ids = append(ids, followUpPhraseIDs...)
	}
	if b.ContentVersion >= followUpThingVersion {
		ids = append(ids, followUpThingPhraseIDs...)
	}
	if b.ContentVersion >= followUpMoreVersion {
		ids = append(ids, followUpMorePhraseIDs...)
	}
	if b.ContentVersion >= everydayVoiceVersion {
		ids = append(ids, everydayVoicePhraseIDs...)
	}
	if b.ContentVersion >= connectedBeatsVersion {
		ids = append(ids, connectedBeatsPhraseIDs...)
	}
	if b.ContentVersion >= replyGestureVersion {
		ids = append(ids, replyGesturePhraseIDs...)
	}
	if b.ContentVersion >= retoldVersion {
		ids = append(ids, retoldPhraseIDs...)
	}
	if b.ContentVersion >= indoorFloorVersion {
		ids = append(ids, indoorFloorPhraseIDs...)
	}
	if b.ContentVersion >= alibiBeatVersion {
		ids = append(ids, alibiBeatPhraseIDs...)
	}
	if b.ContentVersion >= alibiPronounVersion {
		ids = append(ids, alibiPronounPhraseIDs...)
	}
	if b.ContentVersion >= workplaceGoodsVersion {
		ids = append(ids, workplaceGoodsPhraseIDs...)
	}
	if b.ContentVersion >= heardSympathyVersion {
		ids = append(ids, heardSympathyPhraseIDs...)
	}
	if b.ContentVersion >= passingByVersion {
		ids = append(ids, passingByPhraseIDs...)
	}
	if b.ContentVersion >= hardNewsVersion {
		ids = append(ids, hardNewsPhraseIDs...)
	}
	if b.ContentVersion >= notInSightVersion {
		ids = append(ids, notInSightPhraseIDs...)
	}
	if b.ContentVersion >= walkOverVersion {
		ids = append(ids, walkOverPhraseIDs...)
	}
	if b.ContentVersion >= eatingVersion {
		ids = append(ids, eatingPhraseIDs...)
	}
	if b.ContentVersion >= foodEggVersion {
		ids = append(ids, foodEggPhraseIDs...)
		if b.ContentVersion >= eggKindsVersion {
			ids = append(ids, eggKindPhraseIDs...)
		}
		if b.ContentVersion >= eggTalkVersion {
			ids = append(ids, eggTalkPhraseIDs...)
		}
		if b.ContentVersion >= nightVersion {
			ids = append(ids, nightPhraseIDs...)
		}
		if b.ContentVersion >= hungerVersion {
			ids = append(ids, hungerPhraseIDs...)
		}
	}
	if b.ContentVersion >= mealsVersion {
		ids = append(ids, mealsPhraseIDs...)
	}
	if b.ContentVersion >= firstSightVersion {
		ids = append(ids, firstSightPhraseIDs...)
	}
	if b.ContentVersion >= reputationVersion {
		ids = append(ids, reputationPhraseIDs...)
	}
	if b.ContentVersion >= lookAroundVersion {
		ids = append(ids, lookAroundPhraseIDs...)
	}
	if b.ContentVersion >= residentFramingVersion {
		ids = append(ids, residentFramingPhraseIDs...)
		ids = append(ids, b.residentStagePhraseIDs()...)
	}
	if b.ContentVersion >= coordinatorWordingVersion {
		ids = append(ids, coordinatorPhraseIDs...)
	}
	if b.ContentVersion >= tableSocialWordingVersion {
		ids = append(ids, tableSocialPhraseIDs...)
	}
	if b.ContentVersion >= sceneAppearanceWordingVersion {
		ids = append(ids, sceneAppearancePhraseIDs...)
	}
	if b.ContentVersion >= sceneLocationWordingVersion {
		ids = append(ids, sceneLocationPhraseIDs...)
	}
	if b.ContentVersion >= plantJournalWordingVersion {
		ids = append(ids, plantJournalPhraseIDs...)
	}
	if b.ContentVersion >= landmarkWordingVersion {
		ids = append(ids, landmarkPhraseIDs...)
	}
	if b.ContentVersion >= identityPronounWordingVersion {
		ids = append(ids, identityPronounPhraseIDs...)
	}
	if b.ContentVersion >= griefConfessionWordingVersion {
		ids = append(ids, griefConfessionPhraseIDs...)
	}
	if b.ContentVersion >= journalPerceptionWordingVersion {
		ids = append(ids, journalPerceptionPhraseIDs...)
	}
	if b.ContentVersion >= griefReplyWordingVersion {
		ids = append(ids, griefReplyPhraseIDs...)
	}
	optional := b.optionalContentPhraseIDs()
	b.Phrases = map[string]string{}
	for _, id := range ids {
		body, err := setup.Phrases(id)
		if err != nil {
			if optional != nil && optional[id] {
				continue
			}
			return err
		}
		b.Phrases[id] = body
	}
	return nil
}

// FillPhrase substitutes placeholders in a catalog line for terminal adapters.
func (b *Town) FillPhrase(id, fallback string, vars map[string]string) string {
	return b.fillPhrase(id, fallback, vars)
}

func (b *Town) fillPhrase(id, fallback string, vars map[string]string) string {
	return fillVars(b.phrase(id, fallback), vars)
}

// fillVars puts each {key} in text's place, in one pass from the left, as a
// strings.Replacer of every "{key}" would, without building one each time.
func fillVars(text string, vars map[string]string) string {
	if len(vars) == 0 || !strings.Contains(text, "{") {
		return text
	}
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '{' {
			if j := strings.IndexByte(text[i+1:], '}'); j >= 0 {
				if val, ok := vars[text[i+1:i+1+j]]; ok {
					out.WriteString(val)
					i += j + 2
					continue
				}
			}
		}
		out.WriteByte(text[i])
		i++
	}
	return out.String()
}

func (b *Town) phrase(id, fallback string) string {
	return b.namedWorkplace(b.phraseBody(id, fallback)) // workplace_name.go
}

// phraseBody is the catalog's phrase for id, or the fallback where the town's
// version predates it. Whether it does depends only on the id and the
// version, so each answer is remembered (not saved).
func (b *Town) phraseBody(id, fallback string) string {
	if b.ContentVersion < actionWordingVersion || b.Phrases == nil {
		return fallback
	}
	body := b.Phrases[id]
	if body == "" {
		return fallback
	}
	key := phraseKey{b.ContentVersion, id}
	use, ok := b.phraseUse[key]
	if !ok {
		use = b.phraseBodyChecked(id, "") != ""
		if b.phraseUse == nil {
			b.phraseUse = map[phraseKey]bool{}
		}
		b.phraseUse[key] = use
	}
	if use {
		return body
	}
	return fallback
}

type phraseKey struct {
	version int
	id      string
}

func (b *Town) phraseBodyChecked(id, fallback string) string {
	if b.ContentVersion >= actionWordingVersion && b.Phrases != nil {
		if body := b.Phrases[id]; body != "" {
			if strings.HasPrefix(id, "talk-") && b.ContentVersion < talkMenuWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "reply-no-") || strings.HasPrefix(id, "rumor-retell-")) &&
				b.ContentVersion < dialogueComposedWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "reply-confirm") || strings.HasPrefix(id, "reply-notice") || strings.HasPrefix(id, "reply-contact") ||
				strings.HasPrefix(id, "reply-supply") || strings.HasPrefix(id, "check-in-breather")) &&
				b.ContentVersion < dialogueAnswerWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "reply-mind-") || strings.HasPrefix(id, "reply-bread-") || strings.HasPrefix(id, "memory-reply-") ||
				strings.HasPrefix(id, "sighting-intro-") || strings.HasPrefix(id, "narr-walk-")) &&
				b.ContentVersion < dialogueMemoryWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "scene-") || strings.HasPrefix(id, "perceived-") || strings.HasPrefix(id, "observed-")) &&
				b.ContentVersion < sceneNarrationWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "relay-") || strings.HasPrefix(id, "overheard-")) &&
				b.ContentVersion < dialogueRelayWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "sighting-") || strings.HasPrefix(id, "witness-said-") ||
				strings.HasPrefix(id, "observed-evening-") || strings.HasPrefix(id, "observed-hand-") ||
				strings.HasPrefix(id, "observed-expression-") || id == "observed-generic" ||
				id == "scene-in-shop" || id == "scene-in-home") && b.ContentVersion < sightingClauseWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "sound-") || strings.HasPrefix(id, "object-") ||
				strings.HasPrefix(id, "account-expression-") || strings.HasPrefix(id, "correction-full-") ||
				id == "scene-see-entity" || id == "scene-holder-in") && b.ContentVersion < witnessDetailWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "scene-recognize-") || strings.HasPrefix(id, "scene-familiar-") ||
				strings.HasPrefix(id, "scene-shoulders-") || strings.HasPrefix(id, "scene-preoccupied") ||
				strings.HasPrefix(id, "scene-smiling") || strings.HasPrefix(id, "scene-jaw-") ||
				strings.HasPrefix(id, "scene-flushed") || strings.HasPrefix(id, "scene-red-") ||
				id == "scene-face-look" || id == "scene-grief-face" ||
				strings.HasPrefix(id, "clue-") || strings.HasPrefix(id, "goal-")) && b.ContentVersion < scenePresenceWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "condole-") || strings.HasPrefix(id, "journal-saw-")) &&
				b.ContentVersion < narrationWordingVersion {
				return fallback
			}
			if slices.Contains(journalIndexPhraseIDs, id) && b.ContentVersion < journalIndexWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "recap-voice-") && b.ContentVersion < journalRecapVoiceWordingVersion {
				return fallback
			}
			if slices.Contains(journalRecapPhraseIDs, id) && b.ContentVersion < journalRecapWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "journal-outcome-verb-") && b.ContentVersion < journalOutcomeVerbWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "journal-outcome-") && b.ContentVersion < journalOutcomeWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "epigraph-") && b.ContentVersion < epigraphWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "observed-verb-") && b.ContentVersion < witnessWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "chronicle-batch-") && b.ContentVersion < witnessWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "expression-memory-") || id == "witness-perceived-clause") && b.ContentVersion < witnessWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "spatial-") && b.ContentVersion < spatialWordingVersion {
				return fallback
			}
			if slices.Contains(dialogueShellPhraseIDs, id) && b.ContentVersion < dialogueShellWordingVersion {
				return fallback
			}
			if slices.Contains(playerMomentPhraseIDs, id) && b.ContentVersion < playerMomentWordingVersion {
				return fallback
			}
			if slices.Contains(actionFailurePhraseIDs, id) && b.ContentVersion < actionFailureWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "basement-reason-") || strings.HasPrefix(id, "keepsake-use-")) && b.ContentVersion < packListWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "weapon-harm-") || strings.HasPrefix(id, "weapon-trace-") || strings.HasPrefix(id, "weapon-look-") || strings.HasPrefix(id, "motive-")) &&
				b.ContentVersion < mysteryPackWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "crime-place-") || id == "phone-share-number" || strings.HasPrefix(id, "play-stage-") || strings.HasPrefix(id, "play-line-")) &&
				b.ContentVersion < playStageWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "check-in-state-") || strings.HasPrefix(id, "check-in-confirm") || strings.HasPrefix(id, "check-in-report") ||
				strings.HasPrefix(id, "check-in-early") || strings.HasPrefix(id, "check-in-answered") || strings.HasPrefix(id, "check-in-unanswered") ||
				id == "check-in-repeat" || id == "check-in-fragment" || id == "check-in-murmur" || strings.HasPrefix(id, "check-in-aside") ||
				id == "check-in-stood" || strings.HasPrefix(id, "confront-reply-") || id == "mail-address-box") &&
				b.ContentVersion < checkInAccountWordingVersion {
				return fallback
			}
			if (id == "confront-prompt" || strings.HasPrefix(id, "check-in-aside-witness") ||
				strings.HasPrefix(id, "plant-label-") || strings.HasPrefix(id, "plant-state-")) &&
				b.ContentVersion < coordinatorWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "complaint-") || strings.HasPrefix(id, "correction-reply") || id == "correction-prompt" ||
				id == "table-talk-question" || strings.HasPrefix(id, "table-retell-")) &&
				b.ContentVersion < tableSocialWordingVersion {
				return fallback
			}
			if (id == "play-line-quoted" || strings.HasPrefix(id, "visible-label-") || strings.HasPrefix(id, "visible-state-")) &&
				b.ContentVersion < sceneAppearanceWordingVersion {
				return fallback
			}
			if (id == "scene-carry-line" || id == "scene-inventory-location" ||
				strings.HasPrefix(id, "visible-location-") || strings.HasPrefix(id, "examine-container-") ||
				strings.HasPrefix(id, "examine-item-")) && b.ContentVersion < sceneLocationWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "journal-plant-") || id == "scene-location-at-landmark" || id == "examine-landmark-suffix") &&
				b.ContentVersion < plantJournalWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "scene-landmark-") && b.ContentVersion < landmarkWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "examine-not-breathing") || id == "cast-identity-sentence" ||
				strings.HasPrefix(id, "overhear-")) && b.ContentVersion < identityPronounWordingVersion {
				return fallback
			}
			if (id == "sympathy-heard" || strings.HasPrefix(id, "confession-")) && b.ContentVersion < griefConfessionWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "reread-") && b.ContentVersion < journalPerceptionWordingVersion {
				return fallback
			}
			if (strings.HasPrefix(id, "grief-reply-") || strings.HasPrefix(id, "condole-reply-")) && b.ContentVersion < griefReplyWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "chronicle-") && b.ContentVersion < chronicleWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "mystery-narration-") && b.ContentVersion < openingDetailWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "setting-lasting-") || id == "setting-town-workplace-age" || id == "setting-town-shop-opened" || id == "setting-town-shop-age" {
				if b.ContentVersion < openingDetailWordingVersion {
					return fallback
				}
			} else if strings.HasPrefix(id, "setting-") && b.ContentVersion < settingWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "journal-") && !strings.HasPrefix(id, "journal-saw-") && !strings.HasPrefix(id, "journal-outcome-") &&
				b.ContentVersion < journalProseWordingVersion {
				return fallback
			}
			if slices.Contains(containerRevealPhraseIDs, id) && b.ContentVersion < journalProseWordingVersion {
				return fallback
			}
			if strings.HasPrefix(id, "narr-") {
				if slices.Contains(narrationDiscoveryPhraseIDs, id) && b.ContentVersion < narrationDiscoveryWordingVersion {
					return fallback
				}
				if !slices.Contains(narrationDiscoveryPhraseIDs, id) && !slices.Contains(containerRevealPhraseIDs, id) &&
					!slices.Contains(journalRecapPhraseIDs, id) && b.ContentVersion < narrationWordingVersion {
					return fallback
				}
			}
			if (strings.HasPrefix(id, "reply-") || strings.HasPrefix(id, "check-in-") || strings.HasPrefix(id, "rumor-")) &&
				b.ContentVersion < dialogueReplyWordingVersion {
				return fallback
			}
			return body
		}
	}
	return fallback
}

func (b *Town) prepBenchName() string {
	id := url.PathEscape(b.WorldID) + "/prep-bench"
	if e, ok := b.Entities[id]; ok && e.Name != "" {
		return e.Name
	}
	return "prep bench"
}

func (b *Town) kneadMessage(light bool) string {
	if light {
		return b.phrase("knead-springy", "You knead the dough until it feels light and springy.")
	}
	return b.phrase("knead-dense", "You knead the dough into a dense loaf.")
}

func (b *Town) kneadUnavailableHere() string {
	return b.phrase("knead-unavailable", "You can't knead dough here.")
}

func (b *Town) kneadNeedBench() string {
	fallback := "You need to stand at the prep bench to knead dough."
	text := b.phrase("knead-need-bench", fallback)
	return strings.NewReplacer("{bench}", b.prepBenchName()).Replace(text)
}

func (b *Town) longKeepMessage(action ActionKind) string {
	verb := longActionVerb[action]
	return b.phrase("long-keep-"+verb, "You keep "+verb+".")
}

func (b *Town) longFinishMessage(action ActionKind) string {
	if action == ActionSleep {
		return b.phrase("wake-up", wakeMessage)
	}
	verb := longActionVerb[action]
	return b.phrase("long-finish-"+verb, "You finish "+verb+".")
}

func (b *Town) longStopMessage(action ActionKind) string {
	verb := longActionVerb[action]
	return "\n" + b.phrase("long-stop-"+verb, "You stop "+verb+".")
}

func (b *Town) restMessage() string {
	if b.longMinutes(ActionRest) > 0 {
		return b.phrase("rest-begin", "You sit down to rest.")
	}
	return b.phrase("rest-turn", "You rest for a turn.")
}

func (b *Town) waterPlantMessage(name string) string {
	text := b.phrase("water-plant", "You water the {plant} using its spout.")
	return strings.NewReplacer("{plant}", name).Replace(text)
}

func (b *Town) validatePhrases() error {
	if b.ContentVersion < actionWordingVersion {
		return nil
	}
	for _, id := range kneadPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < longActionWordingVersion {
		return nil
	}
	for _, id := range longActionPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < questWordingVersion {
		return nil
	}
	for _, id := range questPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < dialogueWordingVersion {
		return nil
	}
	for _, id := range dialoguePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < talkMenuWordingVersion {
		return nil
	}
	for _, id := range talkMenuPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < dialogueReplyWordingVersion {
		return nil
	}
	for _, id := range dialogueReplyPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < dialogueComposedWordingVersion {
		return nil
	}
	for _, id := range dialogueComposedPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < dialogueAnswerWordingVersion {
		return nil
	}
	for _, id := range dialogueAnswerPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < dialogueMemoryWordingVersion {
		return nil
	}
	for _, id := range dialogueMemoryPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < sceneNarrationWordingVersion {
		return nil
	}
	for _, id := range sceneNarrationPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < dialogueRelayWordingVersion {
		return nil
	}
	for _, id := range dialogueRelayPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < sightingClauseWordingVersion {
		return nil
	}
	for _, id := range sightingClausePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < witnessDetailWordingVersion {
		return nil
	}
	for _, id := range witnessDetailPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < scenePresenceWordingVersion {
		return nil
	}
	for _, id := range scenePresencePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < narrationWordingVersion {
		return nil
	}
	for _, id := range narrationPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < narrationDiscoveryWordingVersion {
		return nil
	}
	for _, id := range narrationDiscoveryPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < journalProseWordingVersion {
		return nil
	}
	for _, id := range journalProsePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	for _, id := range containerRevealPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < journalOutcomeWordingVersion {
		return nil
	}
	for _, id := range journalOutcomePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < journalIndexWordingVersion {
		return nil
	}
	for _, id := range journalIndexPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < journalRecapWordingVersion {
		return nil
	}
	for _, id := range journalRecapPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	if b.ContentVersion < journalRecapVoiceWordingVersion {
		return nil
	}
	for _, id := range journalRecapVoicePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}
	return nil
}

func (b *Town) greetWords() string {
	return b.phrase("talk-greet", "Hello.")
}

func (b *Town) checkInWords() string {
	return b.phrase("talk-check-in", "How are you holding up?")
}

func (b *Town) mindWords() string {
	return b.phrase("talk-mind", "What's been on your mind lately?")
}

func (b *Town) apologyWords() string {
	return b.phrase("talk-apology", "I'm sorry if I upset you.")
}

func (b *Town) breadWords() string {
	if goods := b.goods(); goods != "" { // workplace_goods.go
		return b.fillPhrase("talk-goods", "How's the "+goods+" today?", map[string]string{"goods": goods})
	}
	return b.phrase("talk-bread", "How's the bread today?")
}

func (b *Town) newsQuestionWords() string {
	return b.phrase("talk-news", "What have you seen around here?")
}

func (b *Town) consoleWords() string {
	return b.phrase("talk-console", "Don't be hard on yourself. It happens to everyone.")
}

func (b *Town) consoleReply() string {
	return b.phrase("talk-console-reply", "Thank you. That helps.")
}

func (b *Town) moreNewsWords() string {
	return b.phrase("talk-more-news", "What else have you noticed?")
}

func (b *Town) shortWords() string {
	return b.phrase("talk-short", "I won't keep you. Take care.")
}

func (b *Town) shortReply() string {
	return b.phrase("talk-short-reply", "You too.")
}

func (b *Town) privateReply() string {
	return b.phrase("reply-private", "I'd rather keep that to myself.")
}

func (b *Town) reportThanks() string {
	return b.phrase("reply-report-thanks", "Thanks for telling me.")
}

func (b *Town) apologyAcceptance() string {
	return b.phrase("reply-apology", "No harm done.")
}

func (b *Town) quietTalkReply() string {
	return b.phrase("reply-quiet", "I don't feel like talking just now.")
}

func (b *Town) greetReply() string {
	return b.phrase("reply-greet", "Hello.")
}

func (b *Town) greetKnownReply() string {
	return b.phrase("reply-greet-known", "Good to see you again.")
}

func (b *Town) allRightReply() string {
	return b.phrase("reply-all-right", "All right.")
}

func (b *Town) witnessDeniedReply() string {
	return b.phrase("reply-witness-denied", "I don't remember seeing that.")
}

func (b *Town) checkInReply(c workCondition) string {
	switch c {
	case doingFine:
		return b.phrase("check-in-fine", "Doing all right, thank you.")
	case needsSeat:
		return b.phrase("check-in-needs-seat", "I could use a place to sit.")
	case resting:
		return b.phrase("check-in-resting", "I'm taking a breather.")
	case relieved:
		return b.phrase("check-in-relieved", "Better. I needed that rest.")
	case shaken:
		return b.phrase("check-in-shaken", "Not so good, to be honest. It's been a hard day.")
	default:
		return ""
	}
}

func (b *Town) rumorSitDownAct() string {
	return b.phrase("rumor-sit-down", " sit down")
}

func (b *Town) spokenLines(x Exchange) (string, string) {
	if x.Words != "" || x.Condition == "" {
		return x.Words, x.Reply
	}
	return b.checkInWords(), b.checkInReply(x.Condition)
}

func (b *Town) confirmSourceReply() string {
	return b.phrase("reply-confirm-source", "Yes. That's who told me.")
}

func (b *Town) confirmSaidReply() string {
	return b.phrase("reply-confirm-said", "Yes. That's what I said.")
}

func (b *Town) confirmYesPrefix() string {
	return b.phrase("reply-confirm-yes", "Yes. ")
}

func (b *Town) noticeNoReply() string {
	return b.phrase("reply-notice-no", "I can't see it from here.")
}

func (b *Town) noticeYesReply() string {
	return b.phrase("reply-notice-yes", "Yes, I can see it from here.")
}

func (b *Town) contactKeepNumberReply() string {
	return b.phrase("reply-contact-keep-number", "Thank you. I’ll keep your number.")
}

func (b *Town) contactAddressReply(address string) string {
	text := b.phrase("reply-contact-address", "You can write to me at {address}.")
	return strings.NewReplacer("{address}", address).Replace(text)
}

func (b *Town) contactKeepAddressReply() string {
	return b.phrase("reply-contact-keep-address", "Thank you. I’ll keep your address.")
}

func (b *Town) supplyNeedReply(tool string) string {
	return b.fillPhrase("reply-supply-need", "I could use the "+tool+". Please leave it in the workbench drawer.", map[string]string{"tool": tool})
}

func (b *Town) supplyHaveReply(tool string) string {
	return b.fillPhrase("reply-supply-have", "I have the "+tool+" I need for the workroom.", map[string]string{"tool": tool})
}

func (b *Town) supplyAskedReply(tool string) string {
	return b.fillPhrase("reply-supply-asked", "I asked for the "+tool+".", map[string]string{"tool": tool})
}

func (b *Town) supplySawDrawerThanks() string {
	return b.phrase("reply-supply-saw-drawer", " I saw you put it in the drawer. Thank you.")
}

func (b *Town) checkInBreatherOffer(name string) string {
	return b.fillPhrase("check-in-breather-offer", "The "+name+" is taking a breather.", map[string]string{"name": name})
}

func (b *Town) checkInBreatherYes() string {
	return b.phrase("check-in-breather-yes", "Yes. I was taking a breather.")
}

func (b *Town) walkWithinReachMessage(name string) string {
	return b.fillPhrase("narr-walk-within-reach", "You are within reach of the "+name+".", map[string]string{"name": name})
}

func (b *Town) dialogueMessage(x Exchange, listenerName string) string {
	words, reply := b.spokenLines(x)
	if x.Gesture != "" && reply != "" && b.ContentVersion >= replyGestureVersion {
		return b.gestureMessage(listenerName, words, x.Gesture, reply) // reply_gestures.go
	}
	if b.ContentVersion >= everydayVoiceVersion && strings.HasSuffix(words, "?") {
		// A question is told as asked (everyday_voice.go).
		if reply == "" {
			return b.askLineMessage(words)
		}
		return b.askReplyMessage(listenerName, words, reply)
	}
	if reply == "" {
		return b.sayLineMessage(words)
	}
	return b.sayReplyMessage(listenerName, words, reply)
}
