// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	_ "embed"
	"encoding/json"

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

func rememberedObservation(sight simulation.JournalObservation, town *simulation.Town) string {
	return simulation.JournalObservationPhrase(town, sight.Kind, sight.Text)
}

func rememberedSighting(sight simulation.Discovery, lastSeen bool, town *simulation.Town) string {
	return simulation.JournalSightingLine(town, sight, lastSeen)
}
