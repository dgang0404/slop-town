// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Empty rules mean nearby facilities, no replacement, free to step away.
type Activity struct {
	Label                     string
	Minutes, Interval         int
	Leave                     string
	Cover, FarFood, FarToilet bool
	Exertion                  int // minutes per point of fatigue
}
type NeedStage struct{ After, Low, High int }
type NeedRule struct {
	Relief ActionKind
	Stages []NeedStage
}
type ActivityRules struct {
	Skills     map[string]Skill
	Jobs       map[string][]catalog.PlaceTask
	Activities map[string]Activity
	Needs      map[string]NeedRule
}

func (r *ActivityRules) merge(other ActivityRules) error {
	if r.Activities == nil {
		r.Activities = map[string]Activity{}
	}
	if r.Needs == nil {
		r.Needs = map[string]NeedRule{}
	}
	if r.Skills == nil {
		r.Skills = map[string]Skill{}
	}
	if r.Jobs == nil {
		r.Jobs = map[string][]catalog.PlaceTask{}
	}
	maps.Copy(r.Skills, other.Skills)
	for k, t := range other.Jobs {
		r.Jobs[k] = append(r.Jobs[k], t...)
	}
	maps.Copy(r.Activities, other.Activities)
	maps.Copy(r.Needs, other.Needs)
	return r.validate()
}
func (r ActivityRules) validate() error {
	for k, a := range r.Activities {
		if k == "" || a.Minutes < 0 || a.Interval < 0 || a.Minutes > 0 && a.Label == "" || a.Exertion < 0 || !slices.Contains([]string{"", "turn", "risk"}, a.Leave) {
			return fmt.Errorf("invalid activity %q", k)
		}
	}
	for k, n := range r.Needs {
		if k == "" || n.Relief == "" || len(n.Stages) == 0 {
			return fmt.Errorf("incomplete need %q", k)
		}
		last := 0
		for _, s := range n.Stages {
			if s.After <= last || s.Low < 0 || s.High < s.Low {
				return fmt.Errorf("invalid stage for %q", k)
			}
			last = s.After
		}
	}
	return r.validSkills()
}
func (b *Town) loadActivities(pattern func(string) (string, error)) error {
	if pattern != nil {
		skills, err := pattern("skill-data")
		if err != nil {
			return err
		}
		if err = json.Unmarshal([]byte(skills), &b.Rules.Skills); err != nil {
			return err
		}
		if err := b.loadLessons(pattern); err != nil {
			return err
		}
		raw, err := pattern("activity-data")
		if err != nil {
			return err
		}
		if err = json.Unmarshal([]byte(raw), &b.Rules.Activities); err != nil {
			return err
		}
	}
	if b.Content != nil {
		if err := b.Rules.merge(b.Content.Rules); err != nil {
			return err
		}
		for k, jobs := range b.Rules.Jobs {
			if b.PlaceWork == nil {
				b.PlaceWork = map[string][]catalog.PlaceTask{}
			}
			b.PlaceWork[k] = append(b.PlaceWork[k], jobs...)
		}
	}
	return b.Rules.validate()
}
func (b *Town) activity(action ActionKind) Activity {
	if a, ok := b.extraActivity(action); ok {
		return a
	}
	if a, ok := b.Rules.Activities[string(action)]; ok {
		return a
	}
	if action.Hobby() != "" {
		return b.Rules.Activities["practice"]
	}
	return Activity{}
}
func (b *Town) needStage(e SpatialEntity, key string, tick int64) NeedStage {
	var stage NeedStage
	since := max(e.WokeAt, e.ReliefAt[key])
	// A dose, a heavy drink and a habit keep their own clock, so waking
	// does not put them right. Until they start, they are not felt (heavy_drink.go).
	if impairingNeed(key) || strings.HasPrefix(key, "habit-") {
		if e.ReliefAt[key] == 0 {
			return stage
		}
		since = e.ReliefAt[key]
	}
	if key == "hangover" && (e.HangoverUntil == 0 || tick >= e.HangoverUntil) {
		return stage
	}
	for _, s := range b.Rules.Needs[key].Stages {
		if tick-since < int64(s.After) {
			break
		}
		stage = s
	}
	return stage
}
func (b *Town) relieve(e *SpatialEntity, action ActionKind, tick int64) {
	copied := false
	for key, n := range b.Rules.Needs {
		if n.Relief != action {
			continue
		}
		if !copied {
			e.ReliefAt = maps.Clone(e.ReliefAt)
			copied = true
		}
		if e.ReliefAt == nil {
			e.ReliefAt = map[string]int64{}
		}
		// Rest puts a heavy drink, a hangover or a dose right. The clock
		// for those starts only when the drink or the dose does (heavy_drink.go).
		if impairingNeed(key) || key == "hangover" {
			e.ReliefAt[key] = 0
			if key == "hangover" {
				e.HangoverUntil = 0
			}
			continue
		}
		e.ReliefAt[key] = tick
	}
}
