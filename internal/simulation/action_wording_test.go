// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestKneadPhrasesSeed42(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	if c.town.ContentVersion < longActionWordingVersion || c.town.Phrases["knead-dense"] == "" || c.town.Phrases["long-finish-kneading"] == "" {
		t.Fatal("missing saved action phrases", c.town.ContentVersion, c.town.Phrases)
	}
	if got := c.town.longFinishMessage(ActionKnead); got != "You finish kneading." {
		t.Fatal(got)
	}
	if got := c.town.kneadMessage(false); got != "You knead the dough into a dense loaf." {
		t.Fatal(got)
	}
	if c.town.ContentVersion < talkMenuWordingVersion || c.town.Phrases["talk-check-in"] == "" || c.town.checkInWords() != "How are you holding up?" {
		t.Fatal("missing talk menu phrases", c.town.ContentVersion, c.town.Phrases["talk-check-in"], c.town.checkInWords())
	}
	if c.town.ContentVersion < dialogueReplyWordingVersion || c.town.Phrases["reply-private"] == "" || c.town.privateReply() != "I'd rather keep that to myself." {
		t.Fatal("missing dialogue reply phrases", c.town.ContentVersion, c.town.Phrases["reply-private"], c.town.privateReply())
	}
	if c.town.ContentVersion < dialogueComposedWordingVersion || c.town.Phrases["reply-no-news"] == "" || c.town.noMemoryReply("news") != "Nothing comes to mind." {
		t.Fatal("missing composed dialogue phrases", c.town.ContentVersion, c.town.noMemoryReply("news"))
	}
	if c.town.ContentVersion < dialogueAnswerWordingVersion || c.town.Phrases["reply-notice-no"] == "" || c.town.noticeNoReply() != "I can't see it from here." {
		t.Fatal("missing dialogue answer phrases", c.town.noticeNoReply())
	}
	if c.town.ContentVersion < dialogueMemoryWordingVersion || c.town.Phrases["reply-mind-empty"] == "" || c.town.walkWithinReachMessage("clerk") != "You are within reach of the clerk." {
		t.Fatal("missing dialogue memory phrases", c.town.walkWithinReachMessage("clerk"))
	}
	if c.town.ContentVersion < sceneNarrationWordingVersion || c.town.Phrases["scene-on-street"] == "" || c.town.perceptionDescription(OnStreet) != "You are on the street." {
		t.Fatal("missing scene narration phrases", c.town.perceptionDescription(OnStreet))
	}
	if c.town.ContentVersion < dialogueRelayWordingVersion || c.town.Phrases["relay-report-self"] == "" {
		t.Fatal("missing relay dialogue phrases", c.town.ContentVersion)
	}
	if c.town.ContentVersion < sightingClauseWordingVersion || c.town.Phrases["sighting-report"] == "" {
		t.Fatal("missing sighting clause phrases", c.town.ContentVersion)
	}
	if c.town.ContentVersion < witnessDetailWordingVersion || c.town.Phrases["sound-footsteps"] == "" || c.town.soundPhrase(Footsteps) != "footsteps" {
		t.Fatal("missing witness detail phrases", c.town.soundPhrase(Footsteps))
	}
	if c.town.ContentVersion < narrationWordingVersion || c.town.Phrases["journal-saw-rest"] == "" {
		t.Fatal("missing narration phrases")
	}
	if c.town.ContentVersion < narrationDiscoveryWordingVersion || c.town.Phrases["narr-notice-person"] == "" {
		t.Fatal("missing narration discovery phrases")
	}
	if c.town.ContentVersion < journalProseWordingVersion || c.town.Phrases["journal-wait"] == "" {
		t.Fatal("missing journal prose phrases")
	}
	if c.town.ContentVersion < journalOutcomeWordingVersion || c.town.Phrases["journal-outcome-rest-turn"] == "" {
		t.Fatal("missing journal outcome phrases")
	}
	if JournalRemembered(c.town, "You rest for a turn.") != "I rested." {
		t.Fatal("journal outcome phrase")
	}
	if c.town.ContentVersion < journalOutcomeVerbWordingVersion || c.town.Phrases["journal-outcome-verb-walk"] == "" {
		t.Fatal("missing journal outcome verb phrases")
	}
	if JournalRemembered(c.town, "You are in your apartment.") != "I was in my apartment." {
		t.Fatal("journal outcome verb phrase")
	}
	if c.town.ContentVersion < epigraphWordingVersion || c.town.Phrases["epigraph-worlds-a-stage-text"] == "" {
		t.Fatal("missing epigraph phrases")
	}
	if c.town.ContentVersion < contentPhraseWordingVersion {
		t.Fatal("content phrase version", c.town.ContentVersion)
	}
	if c.town.ContentVersion < settingWordingVersion || c.town.Phrases["setting-everyday-hours"] == "" {
		t.Fatal("missing setting phrases")
	}
	if c.town.ContentVersion < openingDetailWordingVersion || c.town.Phrases["setting-town-workplace-age"] == "" {
		t.Fatal("missing opening detail phrases")
	}
	if c.town.ContentVersion < chronicleWordingVersion || c.town.Phrases["chronicle-go-out"] == "" {
		t.Fatal("missing chronicle phrases")
	}
	if c.town.ContentVersion < witnessWordingVersion || c.town.Phrases["observed-verb-open"] == "" {
		t.Fatal("missing witness wording phrases")
	}
	if c.town.DayOpening(60*24) == "" {
		t.Fatal("expected day opening")
	}
	if c.town.ContentVersion < journalIndexWordingVersion || c.town.Phrases["journal-leads-title"] == "" {
		t.Fatal("missing journal index phrases")
	}
	if JournalSightingLine(c.town, Discovery{Label: "spoon", Location: LocationHere}, false) != "I saw the spoon here." {
		t.Fatal("journal sighting phrase")
	}
	if c.town.ContentVersion < journalRecapWordingVersion || c.town.Phrases["recap-empty"] == "" {
		t.Fatal("missing journal recap phrases")
	}
	if RecapEmpty(c.town) != "Nothing much has happened today." {
		t.Fatal("recap empty phrase")
	}
	if c.town.ContentVersion < journalRecapVoiceWordingVersion || c.town.Phrases["recap-voice-low-quiet-morning"] == "" {
		t.Fatal("missing voiced recap phrases")
	}
	if c.town.RecapVoiceQuiet(VoiceLow, QuietMorning) != "The morning dragged by {where}." {
		t.Fatal("voiced quiet phrase")
	}
	if c.town.ContentVersion < scenePresenceWordingVersion || c.town.Phrases["clue-ask-last-night"] == "" ||
		c.town.Phrases["goal-find-love-hope"] == "" || c.town.catalogGoal(Goal{ID: goalLove, Hope: "x"}).Hope != "I'd like to find someone to love, one day." {
		t.Fatal("missing scene presence phrases", c.town.Phrases["clue-ask-last-night"])
	}
	if got := c.town.kneadNeedBench(); !strings.Contains(got, "prep bench") {
		t.Fatal(got)
	}
	_, err := lexicon.CommandHints()
	if err != nil {
		t.Fatal(err)
	}
}
