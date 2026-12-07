// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The story command tells the day so far, or that nothing much has happened;
// going to sleep looks back on the day; the journal looks back on each day
// that has ended.
func TestTheDayInAFewLines(t *testing.T) {
	save := filepath.Join(t.TempDir(), "day.sqlite")
	input := "story\ngo home\nwalk to bed\n" + strings.Repeat("wait an hour\n", 4) + "sleep\nstory\n"
	out := playSave(t, save, input, "-second-table", "-seed", "42", "-town", "village")
	for _, want := range []string{
		"Nothing much has happened today.",
		"You lie down and go to sleep.\nLooking back on the day: The morning passed quietly at home.",
		"The day so far: The day passed quietly at home.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, "\n", out)
		}
	}
	out = playSave(t, save, strings.Repeat("wait an hour\n", 14)+"journal\n", "-second-table", "-seed", "42", "-town", "village")
	journal := out[strings.LastIndex(out, "My journal"):]
	recap := strings.Index(journal, "Looking back on the day: ")
	if recap < 0 || recap > strings.Index(journal, "Day 2 of spring") {
		t.Fatal("the journal didn't look back on day 1 before day 2:\n", journal)
	}
}

// Every kind of beat and quiet stretch has words, and a feeling kept about a
// beat follows it.
func TestEveryRecapLineHasWords(t *testing.T) {
	for _, kind := range []string{simulation.BeatMet, simulation.BeatPlace, simulation.BeatLetIn, simulation.BeatRumor, simulation.BeatLieFound,
		simulation.BeatSlip, simulation.BeatDeath, simulation.BeatGoal, simulation.BeatAccused, simulation.BeatSolved, simulation.BeatEscaped, simulation.BeatAccusedBy, simulation.BeatHope} {
		if s := recapSentence(simulation.VoicePlain, simulation.RecapLine{Kind: kind, Who: "the baker", Where: "the bakery"}, nil); s == "" || strings.Contains(s, "{") {
			t.Fatal(kind, s)
		}
	}
	for _, part := range []string{simulation.QuietMorning, simulation.QuietAfternoon, simulation.QuietEvening, simulation.QuietNight, simulation.QuietDay, simulation.QuietDays} {
		if s := recapSentence(simulation.VoicePlain, simulation.RecapLine{Kind: simulation.RecapQuiet, Part: part, Where: "at home"}, nil); !strings.HasSuffix(s, " quietly at home.") {
			t.Fatal(part, s)
		}
	}
	if s := recapSentence(simulation.VoicePlain, simulation.RecapLine{Kind: simulation.BeatDeath, Who: "Alder Teacombe", Feeling: "low"}, nil); s != "Word came that Alder Teacombe had died. It weighed on me." {
		t.Fatal(s)
	}
	if s := recapSentence(simulation.VoicePlain, simulation.RecapLine{Kind: simulation.BeatLetIn, Who: "the baker"}, nil); s != "The baker let me into their home." {
		t.Fatal(s)
	}
	if s := recapSentence(simulation.VoicePlain, simulation.RecapLine{Kind: simulation.BeatLetIn, Who: "the baker", Subject: "she", Possessive: "her"}, nil); s != "The baker let me into her home." {
		t.Fatal(s)
	}
	if s := recapSentence(simulation.VoicePlain, simulation.RecapLine{Kind: simulation.BeatFoundDead, Who: "the baker", Subject: "he"}, nil); s != "I found the baker lying still, and he wasn't breathing." {
		t.Fatal(s)
	}
	if s := recapSentence(simulation.VoiceBright, simulation.RecapLine{Kind: simulation.BeatLetIn, Who: "the baker", Possessive: "his"}, nil); s != "The baker kindly let me into his home." {
		t.Fatal(s)
	}
}

// Each memory a player can recall on meeting someone has words; a hope come
// true is about themselves and is never recalled that way.
func TestRememberedMemoriesHaveWords(t *testing.T) {
	for _, kind := range []string{"help", "drawn-in", "lie", "death", "quarrel", "wedding"} {
		if s := rememberText(simulation.RecapLine{Kind: kind, Who: "Wren Wickerby"}, nil); !strings.Contains(s, "Wren Wickerby") || strings.Contains(s, "{") {
			t.Fatal(kind, s)
		}
	}
	if s := rememberText(simulation.RecapLine{Kind: "help", Who: "Wren Wickerby"}, nil); s != "You remember the day Wren Wickerby brought you what you'd asked for." {
		t.Fatal(s)
	}
}

// Each voice words only what the plain words have, falls back to them for the
// rest, and keeps the facts.
func TestTheVoices(t *testing.T) {
	plain := journalPhrases.Recap.recapWords
	for voice, w := range journalPhrases.Recap.Voices {
		for name, pair := range map[string][2]map[string]string{"beats": {w.Beats, plain.Beats}, "felt": {w.Felt, plain.Felt}, "feltAfter": {w.FeltAfter, plain.FeltAfter}, "quiet": {w.Quiet, plain.Quiet}} {
			for key := range pair[0] {
				if _, ok := pair[1][key]; !ok {
					t.Fatal(voice, name, key, "has no plain words")
				}
			}
		}
	}
	quiet := simulation.RecapLine{Kind: simulation.RecapQuiet, Part: simulation.QuietMorning, Where: "at home"}
	met := simulation.RecapLine{Kind: simulation.BeatMet, Who: "the baker"}
	for _, c := range []struct {
		voice string
		line  simulation.RecapLine
		want  string
	}{
		{simulation.VoicePlain, quiet, "The morning passed quietly at home."},
		{simulation.VoiceLow, quiet, "The morning dragged by at home."},
		{simulation.VoiceBright, quiet, "The morning passed pleasantly at home."},
		{simulation.VoiceBlunt, met, "Met the baker."},
		{simulation.VoiceWarm, met, "I was glad to meet the baker."},
		{simulation.VoiceBlunt, simulation.RecapLine{Kind: simulation.BeatDeath, Who: "Alder Teacombe"}, "Word came that Alder Teacombe had died."}, // Falls back.
		{"sing-song", met, "I met the baker."},
	} {
		if got := recapSentence(c.voice, c.line, nil); got != c.want {
			t.Fatal(c.voice, got)
		}
	}
	recap := simulation.DayRecap{Voice: simulation.VoiceLow, Lines: []simulation.RecapLine{quiet}}
	if got := recapText(frameStory, recap, nil); got != "The day so far: The morning dragged by at home." {
		t.Fatal(got)
	}
}

func TestMeetingsInARowAreOneLine(t *testing.T) {
	lines := []simulation.RecapLine{
		{Kind: simulation.BeatMet, Who: "the porter"}, {Kind: simulation.BeatMet, Who: "the clerk"}, {Kind: simulation.BeatMet, Who: "Kenji Kowalski"},
		{Kind: simulation.RecapQuiet, Part: simulation.QuietMorning, Where: "on the street"},
		{Kind: simulation.BeatMet, Who: "Ruth Ali"},
		{Kind: simulation.BeatMet, Who: "the guest", Feeling: "pleased"},
	}
	got := recapText(frameStory, simulation.DayRecap{Lines: lines}, nil)
	want := "The day so far: I met the porter, the clerk, and Kenji Kowalski. The morning passed quietly on the street. I met Ruth Ali. I met the guest. It gladdened me."
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
