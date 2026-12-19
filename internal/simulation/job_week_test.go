// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Give a village an experienced and friendly keeper wherever a newcomer
// finds a job. Leave the visits, decisions, shifts and lessons to the town.
func TestJobsVillageWeek(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	for _, place := range b.Businesses {
		if place.Worker == "" {
			continue
		}
		e := b.Entities[place.Worker]
		e.Warm = maxStat
		e.Record.Skills = map[string]Proficiency{}
		for _, job := range b.Postings {
			if job.Floor == place.FloorID {
				e.Record.Skills[job.Duty.Kind] = Proficiency{Skill: maxStat}
			}
		}
		b.Entities[place.Worker] = e
	}
	hires := map[string]string{}
	lessons := 0
	for i := range weekLength * minutesPerDay {
		start := len(c.events)
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("job-", i), ActionWait, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(i, r.Status, r.Message)
		}
		for _, v := range c.events[start:] {
			if v.Kind == "job_asked" {
				if job := c.town.Entities[v.ActorID].Contract; job != nil {
					hires[v.ActorID] = job.Duty.Kind
				}
			}
			if v.Payload.Verdict == "taught" || v.Payload.Verdict == "shown-skill" {
				if v.ActorID != player && v.Payload.Target != player && c.town.Entities[v.ActorID].Teaching.Heard[v.Payload.Body] > 0 {
					lessons++
				}
			}
		}
		if (i+1)%minutesPerDay == 0 && !restores(t, c.town, c) {
			t.Fatal("day", townDay(c.clock.Tick()))
		}
		if lessons > 0 && len(hires) > 0 {
			if !restores(t, c.town, c) {
				t.Fatal("new worker and lesson")
			}
			return
		}
	}
	t.Fatal("no hire or lesson during the week", hires, lessons)
}
