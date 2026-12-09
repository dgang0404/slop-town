// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// From version 235 being told someone was having a hard time draws concern,
// worded by the listener's warmth, and isn't thanks; other news still is,
// and older towns thank for both.
func TestHardNewsDrawsConcern(t *testing.T) {
	b := &Town{ContentVersion: hardNewsVersion, Seed: 42,
		Entities: map[string]SpatialEntity{
			"town/teller": {Kind: Actor}, "town/warm": {Kind: Actor, Warm: 9}, "town/prickly": {Kind: Actor, Warm: 2},
		},
		Notebooks: map[string][]NotebookEntry{"town/teller": {
			{SourceSequence: 5, Action: ActionSpeak, Condition: shaken},
			{SourceSequence: 6, Action: ActionSpeak, Condition: doingFine},
		}},
	}
	hard, fine := Exchange{SpeakerSource: 5}, Exchange{SpeakerSource: 6}
	for listener, ways := range map[string][]string{
		"town/warm":    {hardNewsFallback["reply-hard-news-warm"], hardNewsFallback["reply-hard-news-warm-2"]},
		"town/prickly": {hardNewsFallback["reply-hard-news-prickly"], hardNewsFallback["reply-hard-news-prickly-2"]},
	} {
		got := b.reportReply("town/teller", listener, hard)
		if got != ways[0] && got != ways[1] || thanks(got) {
			t.Fatal(listener, "answered hard news with", got)
		}
		if got := b.reportReply("town/teller", listener, fine); got != b.reportThanks() {
			t.Fatal(listener, "didn't thank for other news:", got)
		}
	}
	b.ContentVersion = hardNewsVersion - 1
	if got := b.reportReply("town/teller", "town/warm", hard); got != b.reportThanks() {
		t.Fatal("an older town changed:", got)
	}
}
