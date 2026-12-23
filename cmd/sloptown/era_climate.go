// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Era and Climate in the new-game menu (owner, 21 December 2026, by the
// question tool), each with Surprise me leaving it to the seed. An era picks
// any setting in it; a setting is that time and place exactly.

var eraNames = map[string]string{"historical": "some time in the past", "present": "the present day", "future": "some time in the future"}

// eraOptions are the eras, each followed by its settings.
func eraOptions() []newGameOption {
	settings, _ := lexicon.Settings()
	var out []newGameOption
	for _, era := range []string{"historical", "present", "future"} {
		var in []newGameOption
		for _, s := range settings {
			if s.Era == era {
				in = append(in, newGameOption{s.Name, s.ID})
			}
		}
		if len(in) > 1 {
			out = append(out, newGameOption{eraNames[era] + ", any", era})
		}
		out = append(out, in...)
	}
	return out
}

func eraValues() []string {
	var out []string
	for _, o := range eraOptions() {
		out = append(out, o.value)
	}
	return out
}

func knownEra(v string) bool { return slices.Contains(eraValues(), v) }

// splitEra is an era pick as the town takes it: an era, or a setting.
func splitEra(v string) (era, setting string) {
	if _, ok := eraNames[v]; ok {
		return v, ""
	}
	return "", v
}

var climateNames = map[string]string{"cold": "cold: long winters, snow, frost", "temperate": "temperate: a bit of everything",
	"hot": "hot: sun, and no snow", "dry": "dry: little rain", "wet": "wet: rain, cloud and fog"}

func eraChoice() newGameChoice {
	options := eraOptions()
	c := newGameChoice{word: "era", title: "When", options: options,
		explain: "When the town is set: its places, its words and its slang follow the time."}
	c.now = func(p *newGamePicks) string { return p.era }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !knownEra(v) {
			return errChooseFromList
		}
		p.era = v
		return nil
	}
	return c
}

func climateChoice() newGameChoice {
	var options []newGameOption
	for _, cl := range simulation.Climates() {
		options = append(options, newGameOption{climateNames[cl], cl})
	}
	c := newGameChoice{word: "climate", title: "Climate", options: options,
		explain: "The town's weather, and the trees, flowers and birds that suit it."}
	c.now = func(p *newGamePicks) string { return p.climate }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(simulation.Climates(), v) {
			return errChooseFromList
		}
		p.climate = v
		return nil
	}
	return c
}

var errChooseFromList = choiceError("Choose one from the list.")

type choiceError string

func (e choiceError) Error() string { return string(e) }

var regionNames = map[string]string{"english": "English: tea rooms, pavements and mum", "midwest": "Midwest: diners, sidewalks, mom and \"ope\""}

func regionChoice() newGameChoice {
	var options []newGameOption
	for _, r := range simulation.Regions() {
		options = append(options, newGameOption{regionNames[r], r})
	}
	c := newGameChoice{word: "region", title: "Region",
		options: options, explain: "Where the town is: its places, its streets, its money and how people talk."}
	c.now = func(p *newGamePicks) string { return p.region }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(simulation.Regions(), v) {
			return errChooseFromList
		}
		p.region = v
		return nil
	}
	return c
}

// Who talks which way (owner, 23 December 2026, by the question tool): how
// someone talks comes from where they grew up. The town's mix is a choice;
// the player picks where they grew up, the town's region unless they choose
// another, so they can be the incomer.
var talkNames = map[string]string{"local": "mostly the town's way, with a few who grew up elsewhere", "mixed": "an even mix of both ways"}

func talkChoice() newGameChoice {
	var options []newGameOption
	for _, m := range simulation.TalkMixes() {
		options = append(options, newGameOption{talkNames[m], m})
	}
	c := newGameChoice{word: "talk", title: "How people talk", options: options,
		explain: "People talk the way of where they grew up. Most grew up here, or the town is an even mix."}
	c.now = func(p *newGamePicks) string { return p.talk }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(simulation.TalkMixes(), v) {
			return errChooseFromList
		}
		p.talk = v
		return nil
	}
	return c
}

func grewUpChoice() newGameChoice {
	var options []newGameOption
	for _, r := range simulation.Regions() {
		options = append(options, newGameOption{strings.SplitN(regionNames[r], ":", 2)[0], r})
	}
	c := newGameChoice{word: "upbringing", title: "Where you grew up", options: options,
		explain: "How you talk. Pick the other region to be the one from out of town."}
	c.now = func(p *newGamePicks) string { return p.grewUp }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(simulation.Regions(), v) {
			return errChooseFromList
		}
		p.grewUp = v
		return nil
	}
	return c
}
