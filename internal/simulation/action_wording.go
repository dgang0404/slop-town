// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var makePhraseIDs = []string{"work-need-station", "station-door"}

var questPhraseIDs = []string{
	"task-open-errand", "task-open-keepsake", "task-done-errand", "task-done-keepsake",
	"help-ask-errand", "help-ask-keepsake", "help-no", "help-done-speaker", "help-done-other",
}

var dialoguePhraseIDs = []string{
	"help-intent", "give-base", "give-errand-thanks", "give-reward-thanks",
	"preview-arrived-unknown", "preview-arrived-known", "intro-already-knows", "intro-self-to",
}

// laterPhraseIDs came after saves that are still played. A new town keeps
// them; a save without them opens all the same, and says the line in the code.
var laterPhraseIDs = append(slices.Concat(shiftIDs, jobTipIDs, longDayIDs, bankPhraseIDs, timeOffPhraseIDs, jobArcadeIDs, cabinetPhraseIDs, closedInPhraseIDs, trailPhraseIDs, hikePhraseIDs, farmPhraseIDs, plotPhraseIDs, showPhraseIDs, swapPhraseIDs, goodsYardIDs, diningPhraseIDs, shelterIDs, renamePhraseIDs, publicPayIDs, troublePhraseIDs, shopNeedIDs, undertakerIDs, jobsIDs, careIDs, wildFollowIDs, wildNewsIDs, threadIDs, threadLists(), feelBackIDs, lookBackIDs, dishBackIDs, songPhraseIDs, musicianPhraseIDs, togetherPhraseIDs, meetPlayPhraseIDs, doorPhraseIDs, bandPhraseIDs, musicPassedIDs, carriedMusicIDs, musicOrderIDs, singPhraseIDs, gigPhraseIDs, bandstandPhraseIDs, bandLeavingPhraseIDs, buskPhraseIDs, musicNoticeIDs, showTalkIDs, worryIDs, loopListIDs(), wildHearIDs, yardIDs, drillIDs, loreIDs, brewIDs, remedyIDs, herbIDs, flowerKnowledgeIDs, flowerCareIDs, arrangementIDs, flowerGiftIDs, flowerIDs, aboutPhraseIDs(), washingPhraseIDs, tellingPhraseIDs, dominoPhraseIDs, bingoPhraseIDs, fieldIDs, courtIDs, baseballIDs, gridironIDs, wildlifeIDs, gardenIDs, petIDs, speciesIDs, catchIDs, lookFlipIDs(), lookFeatureIDs(), feelIDs()), []string{"rough-week", "rough-sick", "rough-weave", "overheard-no-answer", "help-ask-errand-cool", "help-ask-chain-cool", "greeted-already", "council-open", "words-t_lately", "words-t_seen", "words-t_about", "words-t_take_care", "words-t_soon", "words-t_good", "words-t_happens", "words-t_days", "words-t_busy", "words-t_happy", "words-t_thanks_ask", "words-t_soon_day", "words-t_weather", "words-t_movement", "words-t_no_animal", "ware-bug-jar", "words-bug_keep_age", "words-bug_keep", "words-wild_news_reply", "shift-asked", "shift-asked-you", "shift-lapsed-you", "shift-hand-yes", "shift-hand-no", "shift-hand-no-you-a", "shift-hand-yes-you-a", "shift-hand-yes-you-b", "shift-hand-returned", "shift-hand-returned-you-b", "shift-slip-caught", "shift-slip-caught-you-a", "shift-slip-caught-you-b", "shift-slip-missed-you-a", "shift-joke-first", "shift-joke-again", "shift-joke-old", "shift-joke-first-you-a", "shift-joke-again-you-a", "shift-joke-old-you-a", "shift-joke-first-you-b", "shift-joke-again-you-b", "shift-joke-old-you-b", "shift-rush", "shift-rush-you", "shift-chat", "shift-chat-you", "shift-dropin", "shift-dropin-you-a", "shift-dropin-you-b", "words-shift_chat", "words-shift_quiet", "words-shift_word", "spatial-walk-square", "building-yours", "building-number", "building-house", "fail-square-here", "fail-square-unseen", "words-ws_walk", "words-ws_there", "words-ws_already", "words-ws_spot", "fail-shift-hand", "fail-shift-pitch", "words-shift_hand", "words-shift_slip", "words-shift_joke", "kitchen-meal", "kitchen-ration", "kitchen-seen", "fail-kitchen", "fail-kitchen-fed", "fail-kitchen-out", "words-kitchen_meal", "words-kitchen_side", "words-kitchen_ration", "council-matter-seat", "council-matter-seat-empty", "council-raise-seat", "council-raise-seat-none", "council-tally", "council-raise-own", "council-raise-own-none", "council-stands-says", "council-say-self", "council-you-self", "council-seat-gone", "council-seat-empty", "council-seat-kept", "council-seat-you", "council-seat-held", "council-seat-won", "council-seat-you-lost", "council-stand", "fail-council-standing", "fail-council-stand", "council-close", "council-raise", "council-matter-carrier", "council-matter-wages-up", "council-matter-wages-down", "council-matter-taxes-up", "council-matter-taxes-down", "council-voice-for", "council-voice-against", "council-carried", "council-lost", "council-no-hands", "council-say-for", "council-say-against", "council-sit", "council-now", "council-you-for", "council-you-against", "fail-council", "fail-council-speak", "closer-height", "closer-skin", "closer-voice", "closer-hands", "closer-limbs", "narr-running", "preview-arrived-work", "preview-local-unknown", "preview-drawn-to", "preview-drawn-to-no-one",
	"spatial-fly-square",
	"social-flirt-friendly", "social-look-friendly", "social-banter-friendly", "social-flirt-boundary",
	"social-flirt-back-friendly", "social-flirt-back-yes", "social-flirt-back-no",
	"talk-group-asks", "talk-group-invite", "talk-group-interrupt",
	"shop-counter-wait", "words-counter_wait",
	"shelf-ferry", "shelf-snow", "shelf-pear", "shelf-coat", "shelf-wash", "shelf-window",
	"rest-down", "words-rest_down",
	"toilet-detail", "toilet-walk", "toilet-public", "sitting-table-name", "sitting-table-detail", // room_comforts.go
	"scenery-tree-name", "scenery-bush-name", "scenery-flowers-name", "scenery-tree-detail", "scenery-bush-detail", "scenery-flowers-detail", "words-sc_tree", "words-sc_bush", "words-sc_flowers", // scenery.go
	"walk-ask", "walk-ask-place", "walk-yes", "walk-no", "walk-busy", "walk-off", "walk-fine", "walk-part", "walk-bye", "walk-beside", "walk-set-off", "walk-along", "walk-alone", "walk-says", "walk-passing", "walk-remark", "walk-end-arrived", "walk-end-due", "walk-end-tired", "walk-end-time", "walk-end-home", "walk-end-lost", "walk-end-gone", "walk-ask-us", "walk-join", "walk-join-yes", "walk-join-no", "walk-join-thanks", "walk-joined", "walk-part-all", "walk-end-due-many", "walk-end-tired-many", "walk-end-time-many", "walk-end-lost-many", "walk-run-ask", "walk-run-place", "walk-run-yes", "walk-run-no", "walk-run-start", "walk-run-slow", "walk-run-spent", "walk-run-says", "walk-run-remark", "walk-end-pace", "walk-end-pace-many", "fail-run-stop", "fail-run-already", "fail-run-inside", "fail-run-following", "fail-run-tired", "fail-run-walking", "fail-run-args", "fail-walk-full", "fail-walk-with", "fail-walk-taken", "fail-walk-leading", "fail-walk-alone", // Walking with someone (walk_together.go).
	"closer-build", "closer-face", "closer-hair", "closer-eyes", "closer-mark", "closer-tattoo", "closer-piercing", "closer-bodymod", "closer-tattoo-more", "closer-piercing-more", "closer-carriage", "closer-hair-child", "closer-eyes-child", // What someone looks like (closer.go).
	"job-moment", "job-serve-school", "job-order-school", "job-serve-surgery", "job-order-surgery", "job-serve-optician", "job-order-optician", "job-serve-museum", "job-order-museum", "job-serve-table", "job-order-table", "job-serve-pub", "job-order-pub", // moments.sql
	"examine-known-tie", "job-trays", "job-trays-right", "job-trays-wrong", "job-choice-right", "job-choice-wrong", "job-browse", // Examining, and work (work_choices.go).
	"rest-in-seat", "rest-at-table", "rest-on-bed", "rest-in-home", "rest-indoors", "rest-outdoors"}...)

var talkMenuPhraseIDs = []string{
	"rough-line", "rough-verb", "rough-doing", "rough-done", "rough-noun", "rough-funny", "rough-cold",
	"talk-greet", "talk-check-in", "talk-mind", "talk-apology", "talk-news",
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
	"scene-in-apartment", "scene-in-van", "scene-in-basement", "scene-in-hosted-basement",
	"scene-in-house", "scene-in-living-room", "scene-in-bedroom", "scene-on-street", "scene-on-green", "scene-in-square", "scene-on-bridge", "scene-river-seen", "scene-on-steps", "scene-on-steep-lane",
	"scene-in-workplace-doorway", "scene-in-workplace", "scene-sitting-down", "scene-tired-legs", "scene-feeling-relieved",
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
	"journal-chapter-begin", "journal-chapter-workplace", "journal-chapter-introductions", "journal-chapter-meeting",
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
	"reply-work-not-yet", "reply-work-excellent", "reply-work-good", "reply-work-dense",
	"memory-reply-goal", "memory-reply-goal-done", "memory-reply-death", "memory-reply-lie", "memory-reply-wed",
	"memory-reply-quarrel", "memory-reply-help", "memory-reply-default",
	"sighting-intro-self-confirm", "sighting-intro-self", "sighting-intro-other-confirm", "sighting-intro-other",
	"narr-walk-within-reach",
}

var longActionPhraseIDs = []string{
	"long-keep-resting", "long-finish-resting", "long-stop-resting",
	"long-keep-working", "long-finish-working", "long-stop-working",
	"long-keep-watering", "long-finish-watering", "long-stop-watering",
	"rest-turn", "rest-begin", "water-plant", "wake-up",
}

func (setup TownSetup) addActionPhrases(b *Town) error {
	if err := b.loadActivities(setup.Phrases); err != nil {
		return err
	}
	if setup.Phrases == nil {
		return nil
	}
	if err := b.loadShadows(setup.Phrases); err != nil {
		return err
	}
	if err := b.loadWords(setup.Phrases); err != nil {
		return err
	}
	ids := append([]string{}, makePhraseIDs...)

	ids = append(ids, longActionPhraseIDs...)

	ids = append(ids, questPhraseIDs...)

	ids = append(ids, dialoguePhraseIDs...)
	ids = append(ids, laterPhraseIDs...)

	ids = append(ids, talkMenuPhraseIDs...)

	ids = append(ids, dialogueReplyPhraseIDs...)

	ids = append(ids, dialogueComposedPhraseIDs...)

	ids = append(ids, dialogueAnswerPhraseIDs...)

	ids = append(ids, dialogueMemoryPhraseIDs...)

	ids = append(ids, sceneNarrationPhraseIDs...)

	ids = append(ids, dialogueRelayPhraseIDs...)

	ids = append(ids, sightingClausePhraseIDs...)

	ids = append(ids, witnessDetailPhraseIDs...)

	ids = append(ids, scenePresencePhraseIDs...)

	ids = append(ids, narrationPhraseIDs...)

	ids = append(ids, narrationDiscoveryPhraseIDs...)

	ids = append(ids, journalProsePhraseIDs...)
	ids = append(ids, containerRevealPhraseIDs...)

	ids = append(ids, journalOutcomePhraseIDs...)

	ids = append(ids, journalIndexPhraseIDs...)

	ids = append(ids, journalRecapPhraseIDs...) // The people you have met, and memories on meeting them.

	ids = append(ids, "sport-rugby", "rugby-command-note")
	ids = append(ids, "sport-athletics", "athletics-command-note")
	ids = append(ids, "sport-hide-and-seek", "hide-and-seek-command-note")
	ids = append(ids, "sport-marbles", "marbles-command-note")
	ids = append(ids, "sport-skipping", "skipping-command-note")
	ids = append(ids, "sport-hopscotch", "hopscotch-command-note")
	ids = append(ids, "sport-tag", "tag-command-note")
	ids = append(ids, "sport-draughts", "draughts-command-note")
	ids = append(ids, "sport-chess", "chess-command-note")
	ids = append(ids, "sport-skittles", "skittles-command-note")
	ids = append(ids, "sport-darts")
	ids = append(ids, "journal-outcome-verb-give", "journal-passers")

	ids = append(ids, journalOutcomeVerbPhraseIDs...)

	ids = append(ids, b.contentPackPhraseIDs()...)

	ids = append(ids, settingPhraseIDs...)

	ids = append(ids, openingDetailPhraseIDs...)

	ids = append(ids, witnessPhraseIDs...)

	ids = append(ids, spatialPhraseIDs...)

	ids = append(ids, dialogueShellPhraseIDs...)

	ids = append(ids, playerMomentPhraseIDs...)

	ids = append(ids, actionFailurePhraseIDs...)

	ids = append(ids, b.packListPhraseIDs()...)

	ids = append(ids, b.mysteryPackPhraseIDs()...)

	ids = append(ids, crimePlacePhraseIDs...)
	ids = append(ids, "phone-share-number")

	ids = append(ids, checkInAccountPhraseIDs...)

	ids = append(ids, verbAgreementPhraseIDs...)

	ids = append(ids, closerLookPhraseIDs...)

	ids = append(ids, quietSoundPhraseIDs...)

	ids = append(ids, needfulRequestPhraseIDs...)

	ids = append(ids, lendHandPhraseIDs...)

	ids = append(ids, "talk-tell-about")

	ids = append(ids, handTaskPhraseIDs...)

	ids = append(ids, reportNamePhraseIDs...)

	ids = append(ids, favourMemoryPhraseIDs...)

	ids = append(ids, tableSeatPhraseIDs...)

	ids = append(ids, followUpPhraseIDs...)

	ids = append(ids, thanksPhraseIDs...)

	ids = append(ids, talkActIDs...)

	ids = append(ids, feelTellIDs()...)

	ids = append(ids, kindnessIDs...)

	ids = append(ids, opinionIDs...)

	ids = append(ids, bornIDs...)
	ids = append(ids, seenIDs...)

	ids = append(ids, gangTalkIDs...)

	ids = append(ids, crimeTalkIDs...)

	ids = append(ids, viewPhraseIDs...)

	ids = append(ids, followUpThingPhraseIDs...)

	ids = append(ids, followUpMorePhraseIDs...)

	ids = append(ids, everydayVoicePhraseIDs...)

	ids = append(ids, connectedBeatsPhraseIDs...)

	ids = append(ids, replyGesturePhraseIDs...)

	ids = append(ids, retoldPhraseIDs...)

	ids = append(ids, indoorFloorPhraseIDs...)

	ids = append(ids, alibiPronounPhraseIDs...)

	ids = append(ids, workplaceGoodsPhraseIDs...)
	ids = append(ids, supplyChainPhraseIDs...)
	ids = append(ids, skyPhraseIDs()...)
	ids = append(ids, moodPhraseIDs()...)
	ids = append(ids, moodLookIDs()...)
	ids = append(ids, wordListIDs()...)
	ids = append(ids, descriptionIDs()...)
	ids = append(ids, toneIDs()...)
	ids = append(ids, socialIDs...)
	ids = append(ids, jobIDs...)
	for _, topic := range asideIDs {
		ids = append(ids, "aside-"+topic)
	}
	ids = append(ids, moneyPhraseIDs...)
	ids = append(ids, shopPhraseIDs...)
	ids = append(ids, loanPhraseIDs...)
	ids = append(ids, postRoundPhraseIDs...)
	ids = append(ids, bugPhraseIDs...)

	ids = append(ids, passingByPhraseIDs...)

	ids = append(ids, hardNewsPhraseIDs...)

	ids = append(ids, notInSightPhraseIDs...)

	ids = append(ids, walkOverPhraseIDs...)

	ids = append(ids, eatingPhraseIDs...)

	ids = append(ids, foodEggPhraseIDs...)

	ids = append(ids, eggKindPhraseIDs...)

	ids = append(ids, eggTalkPhraseIDs...)

	ids = append(ids, nightPhraseIDs...)

	ids = append(ids, hungerPhraseIDs...)
	ids = append(ids, toiletPhraseIDs...)
	ids = append(ids, veganPhraseIDs...)
	ids = append(ids, famishedPhraseIDs...)
	ids = append(ids, sleepPhraseIDs...)
	ids = append(ids, sleepLengthPhraseIDs...)
	ids = append(ids, seekPhraseIDs...)
	ids = append(ids, playerChatPhraseIDs...)
	ids = append(ids, storyPullPhraseIDs...)
	ids = append(ids, hobbyPhraseIDs...)
	ids = append(ids, hobbyPracticePhraseIDs...)
	ids = append(ids, busyPhraseIDs...)                                // busy.go
	ids = append(ids, overheardIDs...)                                 // overheard_talk.go
	ids = append(ids, keepBackIDs...)                                  // talk_topics.go
	ids = append(ids, followUpIDs...)                                  // follow_ups.go
	ids = append(ids, missedIDs...)                                    // follow_ups.go
	ids = append(ids, warnIDs...)                                      // warnings.go
	ids = append(ids, wrongIDs...)                                     // wrong.go
	ids = append(ids, "words-midwest_spelling", "words-yeah_no_means") // region.go
	ids = append(ids, emojiIDs...)                                     // emoji.go
	ids = append(ids, heldAnswerIDs...)                                // held_answer.go
	ids = append(ids, toldAgainIDs...)                                 // dialogue.go
	ids = append(ids, teaseIDs...)                                     // humour.go
	ids = append(ids, freeIDs...)                                      // free_lines.go
	ids = append(ids, promiseIDs...)                                   // promises.go
	ids = append(ids, spokenTimeIDs...)                                // spoken_time.go
	ids = append(ids, lieIDs...)                                       // lies_told.go
	ids = append(ids, secretIDs...)                                    // confidences.go
	ids = append(ids, hobbySharePhraseIDs...)
	ids = append(ids, hobbyShowPhraseIDs...)
	ids = append(ids, hobbyEarningIDs...)
	ids = append(ids, coachingIDs...)
	ids = append(ids, danceIDs...)
	ids = append(ids, swimIDs...)
	ids = append(ids, switchIDs...)
	ids = append(ids, glassesIDs...)
	ids = append(ids, spectaclesIDs...)
	ids = append(ids, innIDs...)
	ids = append(ids, firesideIDs...)
	ids = append(ids, starIDs...)
	ids = append(ids, iceIDs...)
	ids = append(ids, presentIDs...)
	ids = append(ids, outingNewsIDs...)
	ids = append(ids, classIDs...)
	ids = append(ids, marketIDs...)
	ids = append(ids, stallIDs...)
	ids = append(ids, laundryIDs...)
	ids = append(ids, teethIDs...)
	ids = append(ids, materialIDs...)
	ids = append(ids, conditionIDs...)
	ids = append(ids, brokeSorryIDs...)
	ids = append(ids, craftingIDs...)
	ids = append(ids, gatherIDs...)
	ids = append(ids, buildingIDs...)
	ids = append(ids, plotAskIDs...)
	ids = append(ids, siteIDs...)
	ids = append(ids, builtIDs...)
	ids = append(ids, buildDayIDs...)
	ids = append(ids, siteLeftIDs...)
	ids = append(ids, siteGameIDs...)
	ids = append(ids, fitIDs...)
	ids = append(ids, ruinIDs...)
	ids = append(ids, neglectIDs...)
	ids = append(ids, ownBuildIDs...)
	ids = append(ids, extraIDs...)
	ids = append(ids, roomIDs...)
	ids = append(ids, insideIDs...)
	ids = append(ids, cellarIDs...)
	ids = append(ids, tallIDs...)
	ids = append(ids, allDayIDs...)
	ids = append(ids, dayBlockIDs...)
	ids = append(ids, noiseIDs...)
	ids = append(ids, downHelpIDs...)
	ids = append(ids, roofIDs...)
	ids = append(ids, "building-site", "building-site-yours")
	ids = append(ids, chainPartIDs...)
	ids = append(ids, shiftListIDs...)
	ids = append(ids, jumbleIDs...)
	ids = append(ids, euchrePhraseIDs...)
	ids = append(ids, bridgePhraseIDs...)
	ids = append(ids, footballPhraseIDs...)
	ids = append(ids, cricketPhraseIDs...)
	ids = append(ids, pokerPhraseIDs...)
	ids = append(ids, autoplayPhraseIDs...)
	ids = append(ids, readingPhraseIDs...)
	ids = append(ids, courtshipPhraseIDs...)
	ids = append(ids, layingOutPhraseIDs...)
	ids = append(ids, funeralPhraseIDs...)
	ids = append(ids, bodyFoundPhraseIDs...)
	ids = append(ids, gravesidePhraseIDs...)
	ids = append(ids, oldDaysPhraseIDs...)

	ids = append(ids, mealsPhraseIDs...)

	ids = append(ids, firstSightPhraseIDs...)

	ids = append(ids, reputationPhraseIDs...)

	ids = append(ids, lookAroundPhraseIDs...)

	ids = append(ids, coordinatorPhraseIDs...)

	ids = append(ids, tableSocialPhraseIDs...)

	ids = append(ids, sceneAppearancePhraseIDs...)

	ids = append(ids, sceneLocationPhraseIDs...)

	ids = append(ids, plantJournalPhraseIDs...)

	ids = append(ids, landmarkPhraseIDs...)

	ids = append(ids, identityPronounPhraseIDs...)

	ids = append(ids, griefConfessionPhraseIDs...)

	ids = append(ids, journalPerceptionPhraseIDs...)

	ids = append(ids, griefReplyPhraseIDs...)

	if b.hasLoss() {
		ids = append(ids, lossPhraseIDs...)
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
	b.loadLookLists(setup.Phrases) // looks.go
	b.loadSlotLists(setup.Phrases) // word_slots.go
	return nil
}

// FillPhrase substitutes placeholders in a catalog line for terminal adapters.
func (b *Town) FillPhrase(id, fallback string, vars map[string]string) string {
	return b.fillPhrase(id, fallback, vars)
}

func (b *Town) fillPhrase(id, fallback string, vars map[string]string) string {
	return b.dropTheBeforeNames(fillVars(b.phraseWith(id, fallback, vars), vars), vars)
}

// dropTheBeforeNames takes "the" from before someone's own name in a filled
// line, from the catalog or a fallback alike: "the baker" keeps it, "the
// Marcus Morales" loses it. Only a slot's value that is a person's full name
// counts, so a capitalised thing keeps its "the".
func (b *Town) dropTheBeforeNames(text string, vars map[string]string) string {
	for _, val := range vars {
		if r, _ := utf8.DecodeRuneInString(val); !unicode.IsUpper(r) || !strings.Contains(text, "he "+val) || !b.isPersonName(val) {
			continue
		}
		text = strings.ReplaceAll(strings.ReplaceAll(text, "the "+val, val), "The "+val, val)
	}
	return text
}

// fillPeoplePhrase is fillPhrase for lines about people, where the catalog
// says "the {name}" for "the baker": a townsperson's own name takes no "the".
func (b *Town) fillPeoplePhrase(id, fallback string, vars map[string]string) string {
	return b.dropTheBeforeNames(fillVars(b.namesWithoutThe(b.phraseWith(id, fallback, vars), vars), vars), vars)
}

// namesWithoutThe drops "the" before a slot that holds someone's own name:
// the catalog says "the {name}" for "the baker", which with a townsperson
// would read "the Arjun Farah". Only a person's full name counts, so a
// capitalised thing keeps its "the".
func (b *Town) namesWithoutThe(text string, vars map[string]string) string {
	if !strings.Contains(text, "he {") {
		return text
	}
	for key, val := range vars {
		if r, _ := utf8.DecodeRuneInString(val); !unicode.IsUpper(r) || !b.isPersonName(val) {
			continue
		}
		text = strings.ReplaceAll(text, "the {"+key+"}", "{"+key+"}")
		text = strings.ReplaceAll(text, "The {"+key+"}", "{"+key+"}")
	}
	return text
}

// isPersonName reports whether someone in town is called exactly this.
func (b *Town) isPersonName(name string) bool {
	for _, id := range b.idsOfKind(Actor) {
		if b.Entities[id].Name == name || name != "" && b.Entities[id].IdentityName == name {
			return true
		}
	}
	return false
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
	return b.phraseWith(id, fallback, nil)
}

// phraseWith is the catalog's line with its word slots filled (word_slots.go),
// seeded on the line, the values going into its other slots, and the day.
func (b *Town) phraseWith(id, fallback string, vars map[string]string) string {
	return b.spelled(b.wordsAt(b.phraseBody(id, fallback), id, vars, wordMoment{tick: b.now}), b.region()) // region.go
}

// phraseBody is the catalog's phrase for id, or the fallback where the
// catalog has none.
func (b *Town) phraseBody(id, fallback string) string { return b.phraseBodyBy(id, fallback, "") }

// phraseBodyBy is phraseBody as someone says it, or whoever is talking when
// the line doesn't say (speech_mods.go).
func (b *Town) phraseBodyBy(id, fallback, person string) string {
	body := b.Phrases[id]
	own, pack := b.speechLine(id, cmp.Or(person, b.talker))
	body = cmp.Or(own, body)
	// Older saves carry their own copies of the seated group prompts.
	switch id {
	case "dialogue-table-ask-silent", "dialogue-table-ask-reply", "dialogue-table-talked-over":
		body = strings.Replace(body, "You ask the table,", "You ask the group,", 1)
		body = strings.Replace(body, "Nobody at the table answers.", "Nobody answers.", 1)
	case "fail-no-table-nearby", "fail-ask-table-args":
		if strings.Contains(body, "a table near you") || strings.Contains(body, "say to the table") {
			body = fallback
		}
	}
	if tracing() {
		line := TraceLine{ID: id, Text: cmp.Or(body, fallback), Fallback: body == ""}
		if b.Content != nil && body != "" {
			line.Pack = cmp.Or(pack, b.Content.VoiceFrom[id]) // pack_voice.go
		}
		tellTrace(line)
	}
	return cmp.Or(body, fallback)
}

func (b *Town) prepBenchName() string {
	id := b.workplaceFixtureID(benchSlot)
	if e, ok := b.Entities[id]; ok && e.Name != "" {
		return e.Name
	}
	return "prep bench"
}

// makingMessage is how a session at the bench turns out, in the task's own words.
func (b *Town) makingMessage(good bool) string {
	if good {
		return b.making().Good
	}
	return b.making().Rough
}

func (b *Town) makeNeedBench() string {
	return b.fillPhrase("work-need-station", "You need to stand at the {bench} to {verb} {thing}.", b.makingWords(nil))
}

func (b *Town) longKeepMessage(id string, action ActionKind) string {
	verb := longActionVerb[action]
	return b.fillPhrase("long-keep-"+verb, "You keep "+b.longDoing(id, action)+".", b.longWords(id))
}

// longDoing is how a long action is told: its verb, or the task's own.
func (b *Town) longDoing(id string, action ActionKind) string {
	if action == ActionWork {
		if t, ok := b.contractedTask(id); ok {
			return t.Words.Doing
		}
		return b.Tasks[b.workingAt(id)].Doing
	}
	return longActionVerb[action]
}

// workingAt is the task someone is at: the one they last worked, or the making.
func (b *Town) workingAt(id string) string {
	if task := b.Entities[id].WorkTask; task != "" {
		return task
	}
	return b.makingAction()
}

// longWords are a long action's slots: the words of the task someone is at.
func (b *Town) longWords(id string) map[string]string {
	words := b.taskWords(b.workingAt(id), nil)
	if t, ok := b.contractedTask(id); ok {
		m := t.Words
		words["verb"], words["thing"], words["doing"], words["done"] = m.Verb, m.Thing, m.Doing, m.Done
	}
	return words
}

func (b *Town) longFinishMessage(id string, action ActionKind) string {
	if action == ActionSleep {
		return b.phrase("wake-up", wakeMessage)
	}
	verb := longActionVerb[action]
	return b.fillPhrase("long-finish-"+verb, "You finish "+b.longDoing(id, action)+".", b.longWords(id))
}

func (b *Town) longStopMessage(id string, action ActionKind) string {
	verb := longActionVerb[action]
	return "\n" + b.fillPhrase("long-stop-"+verb, "You stop "+b.longDoing(id, action)+".", b.longWords(id))
}

func (b *Town) restMessage(id string) string {
	if b.longMinutes(ActionRest) > 0 {
		return b.sitMessage(id) // room_comforts.go
	}
	return b.phrase("rest-turn", "You rest for a turn.")
}

func (b *Town) waterPlantMessage(name string) string {
	text := b.phrase("water-plant", "You water the {plant} using its spout.")
	return strings.NewReplacer("{plant}", name).Replace(text)
}

func (b *Town) validatePhrases() error {
	for _, id := range makePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range longActionPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range questPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range dialoguePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range talkMenuPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range dialogueReplyPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range dialogueComposedPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range dialogueAnswerPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range dialogueMemoryPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range sceneNarrationPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range dialogueRelayPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range sightingClausePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range witnessDetailPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range scenePresencePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range narrationPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range narrationDiscoveryPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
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

	for _, id := range journalOutcomePhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range journalIndexPhraseIDs {
		if b.Phrases[id] == "" {
			return fmt.Errorf("missing phrase %q", id)
		}
	}

	for _, id := range journalRecapPhraseIDs {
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

func (b *Town) goodsWords() string {
	return b.fillPhrase("talk-goods", "How's the {goods} today?", map[string]string{"goods": b.goods()})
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

func (b *Town) shortReply(speaker string) string {
	return b.saidBy("talk-short-reply", "You too.", speaker)
}

func (b *Town) privateReply() string {
	return b.phrase("reply-private", "I'd rather keep that to myself.")
}

func (b *Town) reportThanks(speaker string) string {
	return b.saidBy("reply-report-thanks", "Thanks for telling me.", speaker)
}

func (b *Town) apologyAcceptance(speaker string) string {
	return b.saidBy("reply-apology", "No harm done.", speaker)
}

func (b *Town) quietTalkReply(speaker string) string {
	return b.saidBy("reply-quiet", "I don't feel like talking just now.", speaker)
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

func (b *Town) witnessDeniedReply(speaker string) string {
	return b.saidBy("reply-witness-denied", "I don't remember seeing that.", speaker)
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
	return b.fillPeoplePhrase("check-in-breather-offer", b.theWhoCap(name)+" is taking a breather.", map[string]string{"name": name})
}

func (b *Town) checkInBreatherYes() string {
	return b.phrase("check-in-breather-yes", "Yes. I was taking a breather.")
}

func (b *Town) walkWithinReachMessage(name string) string {
	return b.fillPhrase("narr-walk-within-reach", "You are within reach of the "+name+".", map[string]string{"name": name})
}

func (b *Town) dialogueMessage(x Exchange, listenerName string) string {
	message := b.exchangeMessage(x, listenerName)
	switch {
	case x.ThreadOn != "" && x.ThreadLast != "": // A thread talked through (threads.go).
		message += "\n" + b.sayReplyMessage(listenerName, x.ThreadOn, x.ThreadLast)
	case x.ThreadOn != "": // A closing word (feel_back.go).
		message += "\n" + b.sayLineMessage(x.ThreadOn)
	}
	for i := 0; i+1 < len(x.Loop) && x.Loop[i] != ""; i += 2 { // A loop talked through (loops.go).
		message += "\n" + b.sayReplyMessage(listenerName, x.Loop[i], x.Loop[i+1])
	}
	return message
}

func (b *Town) exchangeMessage(x Exchange, listenerName string) string {
	words, reply := b.spokenLines(x)
	if x.Gesture != "" && reply != "" {
		return b.gestureMessage(listenerName, words, x.Gesture, reply) // reply_gestures.go
	}
	if strings.HasSuffix(words, "?") {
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
