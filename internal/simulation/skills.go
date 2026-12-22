// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

type Skill struct {
	Steps   []Instruction
	Subject string
	Stats   []string
}

// Existing games own their levels. The common accessor and capped
// practice rule let a lesson use the same progress as playing.
func (b *Town) skillOf(id, key string) int {
	e := b.Entities[id]
	switch key {
	case "football":
		return e.FootballSkill
	case "cricket":
		return e.CricketSkill
	case "euchre", "bridge", "poker":
		return e.CardsSkill
	case "fighting":
		return e.Fighting
	case "bugs":
		return e.BugSkill
	case "controls":
		if b.difficulty() == Easy && id == b.Guide {
			return maxStat
		}
		return 0
	}
	if SportName(key) {
		return b.SportSkills[key][id]
	}
	for _, h := range e.Hobbies {
		if h.Kind == key {
			return h.Skill
		}
	}
	return e.Record.Skills[key].Skill
}
func (b *Town) practiseSkill(id, key string, tick int64, cap int, shown bool) {
	limit := min(cap, maxStat)
	if b.skillOf(id, key) >= limit {
		return
	}
	e := b.Entities[id]
	teach := func(level, sessions *int, last *int64) {
		if shown || *level == 0 {
			*level++
			*sessions = 0
			*last = max(1, tick)
			return
		}
		b.practice(level, sessions, last, limit, tick)
	}
	switch key {
	case "cricket":
		teach(&e.CricketSkill, &e.CricketSessions, &e.CricketTick)
	case "football":
		teach(&e.FootballSkill, &e.FootballSessions, &e.FootballTick)
	case "euchre", "bridge", "poker":
		teach(&e.CardsSkill, &e.CardsSessions, &e.CardsTick)
	case "fighting":
		teach(&e.Fighting, &e.FightingPractice, &e.FightingTick)
	case "bugs":
		e.BugSkill++
	case "controls":
		return
	default:
		if SportName(key) {
			b.SportSkills = maps.Clone(b.SportSkills)
			if b.SportSkills == nil {
				b.SportSkills = map[string]map[string]int{}
			}
			levels := maps.Clone(b.SportSkills[key])
			if levels == nil {
				levels = map[string]int{}
			}
			levels[id]++
			b.SportSkills[key] = levels
			return
		}
		if i := slices.IndexFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == key }); i >= 0 {
			e.Hobbies = slices.Clone(e.Hobbies)
			h := &e.Hobbies[i]
			teach(&h.Skill, &h.Sessions, &h.LastPractice)
		} else {
			b.learnTask(id, &e, key, tick, limit, shown)
		}
	}
	b.Entities[id] = e
}
func (b *Town) seedTrades() {
	for _, id := range b.sortedActors() {
		z := b.workplaceOf(id)
		var d catalog.Duty
		if z != nil {
			if task, ok := b.roleTask(z, id); ok {
				d = task.Duty
			}
		} else if j, ok := b.WorkJobs[b.role(id)]; ok {
			d = j.Prep
		}
		if d.Kind == "" {
			continue
		}
		e := b.Entities[id]
		e.Record.Skills = map[string]Proficiency{d.Kind: {Skill: b.rangeFor("experience/"+id, 1, 5)}}
		b.Entities[id] = e
	}
}
func (r ActivityRules) validSkills() error {
	for key, s := range r.Skills {
		if !ValidPackID(key) || s.Subject == "" || len(s.Stats) == 0 {
			return fmt.Errorf("invalid skill %q", key)
		}
		if err := validateStats(s.Stats); err != nil {
			return err
		}
	}
	for kind, tasks := range r.Jobs {
		for _, t := range tasks {
			if kind == "" || len(t.Roles) == 0 {
				return fmt.Errorf("missing role or workplace")
			}
			if err := validateDuty(t.Duty); err != nil {
				return err
			}
			if err := validTaskWords(t.Words); err != nil {
				return err
			}
		}
	}
	return nil
}
