// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The day in a few lines (docs/plans/narration-engine.md, step 3). The
// simulation picks the lines of a day's recap; these word them, in the first
// person, from the phrase file.

// The frames a recap is told in.
const (
	frameJournal = "journal"
	frameSleep   = "sleep"
	frameStory   = "story"
)

// voiced picks a word from a voice's own words, or else the plain ones.
func voiced(voice string, pick func(recapWords) string) string {
	if w, ok := journalPhrases.Recap.Voices[voice]; ok {
		if s := pick(w); s != "" {
			return s
		}
	}
	return pick(journalPhrases.Recap.recapWords)
}

// recapText words a day's recap in its voice, inside one of the frames, or
// "" for a day with nothing to tell.
func recapText(frame string, recap simulation.DayRecap) string {
	var said []string
	for _, l := range metTogether(recap.Lines) {
		if s := recapSentence(recap.Voice, l); s != "" {
			said = append(said, s)
		}
	}
	if len(said) == 0 {
		return ""
	}
	words := voiced(recap.Voice, func(w recapWords) string {
		return map[string]string{frameJournal: w.Journal, frameSleep: w.Sleep, frameStory: w.Story}[frame]
	})
	return strings.ReplaceAll(words, "{lines}", strings.Join(said, " "))
}

// recapSentence words one line of a recap, in a voice.
func recapSentence(voice string, l simulation.RecapLine) string {
	var phrase string
	switch {
	case l.Kind == simulation.RecapQuiet:
		phrase = voiced(voice, func(w recapWords) string { return w.Quiet[l.Part] })
		if l.Where == "" {
			phrase = strings.ReplaceAll(phrase, " {where}", "")
		}
	case l.Kind == simulation.BeatFelt:
		phrase = voiced(voice, func(w recapWords) string { return w.Felt[l.Feeling] })
		if l.Who == "" {
			phrase = voiced(voice, func(w recapWords) string { return w.FeltAfter[l.Feeling] })
		}
	default:
		phrase = voiced(voice, func(w recapWords) string { return w.Beats[l.Kind] })
		if after := voiced(voice, func(w recapWords) string { return w.FeltAfter[l.Feeling] }); phrase != "" && after != "" {
			phrase += " " + after
		}
	}
	if phrase == "" {
		return ""
	}
	subject := phraseSubject(l.Subject)
	return strings.NewReplacer(
		"{Who}", capitalizeFirst(l.Who),
		"{who}", l.Who,
		"{where}", l.Where,
		"{subject}", subject,
		"{possessive}", phrasePossessive(l.Possessive),
		"{were}", phraseWere(subject),
		"{werent}", phraseWerent(subject),
		"{theyd}", phraseTheyd(subject),
	).Replace(phrase)
}

// An empty pronoun stays they, them or their. she and he take the matching verb.
func phraseSubject(s string) string {
	if s == "" {
		return "they"
	}
	return s
}

func phraseObject(s string) string {
	if s == "" {
		return "them"
	}
	return s
}

func phrasePossessive(s string) string {
	if s == "" {
		return "their"
	}
	return s
}

func phraseReflexive(subject string) string {
	switch phraseSubject(subject) {
	case "she":
		return "herself"
	case "he":
		return "himself"
	default:
		return "themselves"
	}
}

func phraseWere(subject string) string {
	if phraseSubject(subject) == "they" {
		return "were"
	}
	return "was"
}

func phraseWerent(subject string) string {
	if phraseSubject(subject) == "they" {
		return "weren't"
	}
	return "wasn't"
}

func phraseTheyd(subject string) string {
	switch phraseSubject(subject) {
	case "she":
		return "she'd"
	case "he":
		return "he'd"
	default:
		return "they'd"
	}
}

// metTogether folds meetings told one after another into one line, so the
// day reads “I met the porter, the clerk, and the guest.” rather than three
// sentences of “I met”. A meeting with a feeling kept about it stays apart.
func metTogether(lines []simulation.RecapLine) []simulation.RecapLine {
	var out []simulation.RecapLine
	var names []string
	for i, l := range lines {
		plain := l.Kind == simulation.BeatMet && l.Feeling == "" && l.Who != ""
		if plain {
			names = append(names, l.Who)
		}
		if plain && i+1 < len(lines) {
			continue
		}
		if len(names) > 0 {
			met := simulation.RecapLine{Kind: simulation.BeatMet, Who: proseList(names)}
			out, names = append(out, met), nil
		}
		if !plain {
			out = append(out, l)
		}
	}
	return out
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
