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
	self := b.selfOf(id) // carry_on.go
	draw := func(key string, n int) int { return int(seededSample(b.Seed, "shadow/"+self+"/"+key, 0) % uint64(n)) }
	count := r.Counts[draw("count", len(r.Counts))]
	pool := slices.Clone(r.Pool)
	for range count {
		name := pool[draw("pool", len(pool))]
		mix[slices.Index(shadowNames[:], name)] = -1
		pool = slices.DeleteFunc(pool, func(s string) bool { return s == name })
	}
	if asked := b.asked().Shadow; len(asked) > 0 && self == b.playerID() { // self.go
		mix = shadowMix{}
		for i, name := range shadowNames {
			if slices.Contains(asked, name) {
				mix[i] = -1
			}
		}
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

// ShadowReading is for simulation rules and developer inspection. A showing
// can colour an available action. It never makes an action permissible.
type ShadowReading struct {
	Name                          string
	Strength, Chance, OutOf, Roll int
	Cause                         string
	Shows                         bool
}

func (b *Town) ShadowAt(id, other string) [shadowCount]ShadowReading {
	var readings [shadowCount]ShadowReading
	a := b.Entities[id]
	if b.Shadow == nil || a.Kind != Actor || id == other || b.Entities[other].Kind != Actor {
		return readings
	}
	tired := a.Fatigue > 0
	low := a.Mood < 0 || a.NeedFelt != "" || b.focus(id, b.now) < 0
	familiar := a.Partner == other || b.trusts(id, other)
	work := b.workplaceOf(id)
	together := work != nil && worksAt(work, other) || b.isStaffMember(id) && b.isStaffMember(other)
	public := false
	for _, who := range b.circleOf(id) {
		if who != id && who != other {
			public = true
			break
		}
	}
	for i, n := range b.shadowMix(id) {
		r := ShadowReading{Name: shadowNames[i], Strength: n, Chance: n, OutOf: b.Shadow.Rest, Cause: "at rest"}
		trigger := func(when bool, why string, extra int) {
			if !when {
				return
			}
			if r.Cause == "at rest" {
				r.Cause = why
			} else {
				r.Cause += ", " + why
			}
			r.OutOf = b.Shadow.Triggered
			r.Chance += extra
		}
		if n > 0 {
			trigger(low, "low mood or need", a.Nerves)
			trigger(tired, "tired", a.Fatigue)
			switch i {
			case admiration:
				trigger(public, "audience", a.Outgoing)
				trigger(a.Embarrassed > 0, "slight", a.Embarrassed)
			case hardship:
				trigger(a.Loss.Strength > 0, "loss", a.Loss.Strength)
				trigger(familiar && low, "someone to lean on", a.Warm)
			case control:
				trigger(together, "shared work", a.Careful)
				trigger(a.Partner == other, "close company", a.Nerves)
			case fault:
				trigger(a.Irritated > 0, "irritated", maxOutgoing-a.Warm)
				trigger(together && b.holds(id, "craft"), "craft matters", a.Careful)
			case extremes:
				trigger(a.Irritated > 0 || a.Pleased > 0, "feeling strongly", a.Irritated+a.Pleased)
				trigger(b.distrusts(id, other), "distrust", a.Nerves)
			case flare:
				trigger(a.Irritated > 0 || a.Embarrassed > 0, "upset", a.Nerves)
				trigger(public && !b.holds(id, valuePrivacy), "company", a.Outgoing)
			case denial:
				trigger(a.Embarrassed > 0 || b.distrusts(id, other), "on guard", a.Nerves)
				if b.holds(id, valueHonesty) {
					r.OutOf += b.Shadow.Rest
				}
			}
			r.Chance = min(r.Chance, r.OutOf)
			r.Roll = int(seededSample(b.Seed, "shadow/show/"+id+"/"+other+"/"+r.Name, uint64(b.now)) % uint64(r.OutOf))
			r.Shows = r.Roll < r.Chance
		}
		readings[i] = r
	}
	return readings
}

// ShadowEvidence keeps a developer explanation with the accepted event.
// Later drift, mood and relationships cannot change the account.
type ShadowEvidence struct {
	Speaker, Listener ShadowReading `json:",omitzero"`
}

func (b *Town) traceShadow(id, other string, r ShadowReading) {
	if Note != nil {
		Note(TraceNote{Kind: "shadow", Text: fmt.Sprintf("%s · %s → %s: %d in %d, rolled %d, %s", r.Name, b.Entities[id].Name, b.Entities[other].Name, r.Chance, r.OutOf, r.Roll, r.Cause)})
	}
}

// A small, infrequent change on the event itself. Copy before writing as
// speculative turns share the committed character's previous history.
func (b *Town) driftShadow(id string, lean, step int, seq uint64) {
	if b.Shadow == nil || !b.chance("shadow/drift/"+id, seq, uint64(b.Shadow.Change), 1) {
		return
	}
	a := b.Entities[id]
	if a.Kind != Actor {
		return
	}
	if lean < 0 {
		lean = int(seededSample(b.Seed, "shadow/harden/"+id, seq) % shadowCount)
	}
	level := b.shadowMix(id)[lean]
	if level+step < 0 || level+step > maxOutgoing {
		return
	}
	var next shadowMix
	if a.ShadowDrift != nil {
		next = *a.ShadowDrift
	}
	next[lean] += step
	a.ShadowDrift = &next
	b.Entities[id] = a
	if Note != nil {
		Note(TraceNote{Kind: "shadow", Text: fmt.Sprintf("%s · %s %d → %d", a.Name, shadowNames[lean], level, level+step)})
	}
}

func (b *Town) shadowAfter(e Event, r reaction) {
	if r.steps > 0 && !r.recall && (r.kind == memoryDeath || r.feeling == feelEmbarrassed) {
		b.driftShadow(r.who, -1, 1, e.Sequence)
	}
}
