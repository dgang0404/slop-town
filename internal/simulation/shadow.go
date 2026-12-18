// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"slices"
)

// These keys are for rules and developer inspection only.
const (
	admiration = iota
	hardship
	control
	fault
	extremes
	flare
	denial
	shadowCount
)

var shadowNames = [shadowCount]string{"admiration", "hardship", "control", "fault", "extremes", "flare", "denial"}

type ShadowRates struct {
	Counts    []int    `json:"counts"`
	Quiet     []int    `json:"quiet"`
	Strong    []int    `json:"strong"`
	Pool      []string `json:"pool"`
	Rest      int      `json:"rest"`
	Triggered int      `json:"triggered"`
	Change    int      `json:"change"`
}

func (r *ShadowRates) validate() error {
	if r == nil || len(r.Counts) == 0 || len(r.Quiet) == 0 || len(r.Strong) == 0 || r.Rest < 1 || r.Triggered < 1 || r.Change < 1 {
		return fmt.Errorf("incomplete shadow rates")
	}
	for _, name := range r.Pool {
		if !slices.Contains(shadowNames[:], name) {
			return fmt.Errorf("unknown shadow key %q", name)
		}
	}
	for _, name := range shadowNames {
		if !slices.Contains(r.Pool, name) {
			return fmt.Errorf("missing shadow key %q", name)
		}
	}
	if slices.Min(r.Counts) < 0 || slices.Max(r.Counts) > shadowCount || slices.Min(r.Quiet) < 0 || slices.Max(r.Quiet) > maxOutgoing || slices.Min(r.Strong) < 0 || slices.Max(r.Strong) > maxOutgoing {
		return fmt.Errorf("invalid shadow counts or strengths")
	}
	return nil
}

func (b *Town) loadShadows(pattern func(string) (string, error)) error {
	if b.Content != nil && b.Content.Shadow != nil {
		b.Shadow = b.Content.Shadow
	} else {
		raw, err := pattern("shadow-rates")
		if err != nil {
			return err
		}
		if err = json.Unmarshal([]byte(raw), &b.Shadow); err != nil {
			return err
		}
	}
	return b.Shadow.validate()
}

// Derive the initial mix by ID even for people supplied after town creation.
// Only changes over a lifetime need storing on the person.
type shadowMix [shadowCount]int

func (b *Town) shadowMix(id string) (mix shadowMix) {
	r := b.Shadow
	if r == nil || b.Entities[id].Kind != Actor {
		return
	}
	draw := func(key string, n int) int { return int(seededSample(b.Seed, "shadow/"+id+"/"+key, 0) % uint64(n)) }
	count := r.Counts[draw("count", len(r.Counts))]
	pool := slices.Clone(r.Pool)
	for range count {
		name := pool[draw("pool", len(pool))]
		mix[slices.Index(shadowNames[:], name)] = -1
		pool = slices.DeleteFunc(pool, func(s string) bool { return s == name })
	}
	drift := b.Entities[id].ShadowDrift
	for i, name := range shadowNames {
		levels := r.Quiet
		if mix[i] < 0 {
			levels = r.Strong
		}
		mix[i] = levels[draw(name, len(levels))]
		if drift != nil {
			mix[i] = max(0, min(maxOutgoing, mix[i]+drift[i]))
		}
	}
	return
}

func (b *Town) ShadowProfile(id string) []Trait {
	if b.Shadow == nil || b.Entities[id].Kind != Actor {
		return nil
	}
	var profile []Trait
	for i, level := range b.shadowMix(id) {
		profile = append(profile, Trait{shadowNames[i], level})
	}
	return profile
}
