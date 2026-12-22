// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Small wording helpers shared by the narration.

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

func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// rememberText words a memory recalled on seeing who it's about, or "" for a
// kind of memory with no words.
func rememberText(l simulation.RecapLine, town *simulation.Town) string {
	return simulation.RememberOnMeeting(town, l.Kind, l.Who)
}
