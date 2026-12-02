// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The day in a few lines (docs/plans/narration-engine.md, step 3). The
// simulation picks the lines of a day's recap; these word them, in the first
// person, from the phrase file.

// recapText words a day's recap inside one of the phrase file's frames, or
// "" for a day with nothing to tell.
func recapText(frame string, lines []simulation.RecapLine) string {
	var said []string
	for _, l := range lines {
		if s := recapSentence(l); s != "" {
			said = append(said, s)
		}
	}
	if len(said) == 0 {
		return ""
	}
	return strings.ReplaceAll(frame, "{lines}", strings.Join(said, " "))
}

// recapSentence words one line of a recap.
func recapSentence(l simulation.RecapLine) string {
	p := journalPhrases.Recap
	var phrase string
	switch {
	case l.Kind == simulation.RecapQuiet:
		phrase = p.Quiet[l.Part]
		if l.Where == "" {
			phrase = strings.ReplaceAll(phrase, " {where}", "")
		}
	case l.Kind == simulation.BeatFelt:
		phrase = p.Felt[l.Feeling]
		if l.Who == "" {
			phrase = p.FeltAfter[l.Feeling]
		}
	default:
		phrase = p.Beats[l.Kind]
		if after := p.FeltAfter[l.Feeling]; phrase != "" && after != "" {
			phrase += " " + after
		}
	}
	if phrase == "" {
		return ""
	}
	return strings.NewReplacer("{Who}", capitalizeFirst(l.Who), "{who}", l.Who, "{where}", l.Where).Replace(phrase)
}

func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// rememberText words a memory recalled on seeing who it's about, or "" for a
// kind of memory with no words.
func rememberText(l simulation.RecapLine) string {
	phrase := journalPhrases.Remember[l.Kind]
	if phrase == "" {
		return ""
	}
	return strings.ReplaceAll(phrase, "{who}", l.Who)
}
