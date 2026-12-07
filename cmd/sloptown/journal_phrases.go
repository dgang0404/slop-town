// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

//go:embed journal.en.json
var journalEnglish []byte

var journalPhrases struct {
	Leads                         struct{ Title, Empty, Question string }
	WalkArrival                   struct{ Live, Journal string }
	Perceptions                   map[simulation.PerceptionKind]string
	Discoveries, LastSeen         map[simulation.DiscoveryLocation]string
	DiscoveryIndex, LastSeenIndex struct{ Title, Empty, NoMatch string }
	Recap                         struct {
		recapWords
		Empty  string
		Voices map[string]recapWords // Each voice's own words, falling back to the plain ones (voice.go).
	}
	Remember map[string]string // A memory recalled on seeing who it's about (remember.go in the simulation).
}

// recapWords are the words of a day's recap, in one voice.
type recapWords struct {
	Journal, Sleep, Story         string
	Beats, Felt, FeltAfter, Quiet map[string]string
}

func init() {
	if err := json.Unmarshal(journalEnglish, &journalPhrases); err != nil {
		panic(err)
	}
}

var ownHome = strings.NewReplacer(" in your living room", " in my living room", " in your bedroom", " in my bedroom",
	" in your house", " in my house", " in your apartment", " in my apartment", " in your van", " in my van")

func rememberedObservation(sight simulation.JournalObservation, town *simulation.Town) string {
	if phrase := journalPhrases.Perceptions[sight.Kind]; phrase != "" {
		return phrase
	}
	return simulation.JournalRemembered(town, sight.Text)
}

func rememberedSighting(sight simulation.Discovery, phrases map[simulation.DiscoveryLocation]string, town *simulation.Town) string {
	phrase := phrases[sight.Location]
	if phrase == "" || (sight.Location == simulation.LocationUnspecified && sight.Text != "") {
		return simulation.JournalRemembered(town, sight.Text)
	}
	if sight.Location == simulation.LocationContainer && sight.Landmark != "" {
		phrase = strings.TrimSuffix(phrase, ".") + " {landmark}."
	}
	return ownHome.Replace(strings.NewReplacer("{landmark}", sight.Landmark, "{object}", sight.Label, "{bearing}", sight.Bearing, "{container}", sight.Container).
		Replace(phrase))
}
