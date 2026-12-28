// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Dying of a fight, from hard up (docs/plans/mods.md, "A brawler's pack";
// owner, 24 December 2026). The same for the player and everyone else.
//
//   - Badly hurt. Someone knocked down may only be out cold, or it may be
//     worse than that: a check of theirs decides, better for the strong. Then
//     they have most of an hour, or a little over, to be got to the hospital.
//     Whoever sees it knows it, and people hurry more to carry them.
//   - In time. Being on the ward, or in somebody's arms on the way there, is
//     in time: they live, and mend there as anyone does.
//   - Too late. They die where they lie, and all that follows a death follows
//     (passing.go). Whoever was looking on saw it.
//   - The law. If anyone saw who did it, the law comes for them, and they're
//     held for days, not hours.
//
// Nobody dies in a town with no hospital, where nobody could be saved, nor in
// a bout, nor before a mystery is done with them.
type Sinking struct {
	By    string `json:",omitempty"`
	From  int64
	Until int64 // Dead by then, if nobody gets them there.
}

// Seeded: each draws its own (seeded_number.go).
var (
	sinksFor      = seededNumber{"sinks for", 45, 80}                  // Minutes from the blow to be got to the hospital in.
	killingServed = seededNumber{"killing served", 2 * 1440, 4 * 1440} // Minutes held for a death.
)

const urgent = 5 // On a passer-by's check to carry someone dying rather than only down.

// deadly reports whether a fight can kill here.
func (b *Town) deadly() bool {
	switch LevelName(b.Difficulty) {
	case "", Easy, Medium:
		return false
	}
	return b.brawls() && b.allows(ThemeDeath) && b.publicPlace("hospital") != nil
}

// canDie leaves out children, and whoever a mystery still needs.
func (b *Town) canDie(id string) bool {
	if m := b.Mystery; m != nil && (!m.Done && id == m.Victim || !m.over() && id == m.Culprit) {
		return false
	}
	return !b.isChild(id)
}

// sink decides, as someone goes down, whether it's worse than being out cold.
func (b *Town) sink(id, by string, tick int64) {
	e := b.Entities[id]
	if !b.deadly() || !b.canDie(id) || e.Sinking != nil || e.WardUntil != 0 ||
		b.check("sinks/"+id, uint64(tick), b.rangeFor("sinks/"+id, 9, 14), modifier(e.Strength)) {
		return
	}
	e.Sinking = &Sinking{By: by, From: tick, Until: tick + b.minutesOf(id, sinksFor)}
	b.Entities[id] = e
}

// sinkAway is time running out for the badly hurt.
func (b *Town) sinkAway(tick int64) {
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.Sinking == nil {
			continue
		}
		s := *e.Sinking
		if e.WardUntil != 0 || !e.down() {
			e.Sinking = nil
			b.Entities[id] = e
			continue
		}
		if tick < s.Until || b.escort(id) != "" {
			continue
		}
		b.die(id, s.By, b.phrase("death-mark", "no breath, and the marks of a fight"), tick)
		b.note(id, ActorDied, EventPayload{Target: id})
	}
}

// ActorDied is someone dying of their wounds.
const ActorDied = "actor_died"

// sawDie gives those looking on a memory of it, with whoever did it if
// they're still there.
func (b *Town) sawDie(event Event) {
	p, ok := b.deathOf(event.Payload.Target)
	if !ok {
		return
	}
	for _, id := range b.sortedActors() {
		if id == p.Victim || id == p.By || !b.Entities[id].aware() {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(p.Victim) {
			continue
		}
		entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: p.Victim, Action: SightFall}
		if p.By != "" && view.hasTarget(p.By) {
			entry.Target = p.By
		}
		b.appendSighting(id, entry)
	}
}

// killingSeen reports whether anyone living knows whose doing a death was.
func (b *Town) killingSeen(p Passing) bool {
	if p.By == "" {
		return false
	}
	for _, id := range b.sortedActors() {
		if id != p.By && !b.Entities[id].Dead && slices.ContainsFunc(b.Notebooks[id], func(n NotebookEntry) bool {
			return n.Target == p.Victim && n.Subject == p.By && n.Action == SightAttack || n.Subject == p.Victim && n.Target == p.By && n.Action == SightFall
		}) {
			return true
		}
	}
	return false
}

// answerKilling sends the law after whoever did it, once word is out and if
// anyone saw. Someone in the cell for the fight already is kept there.
func (b *Town) answerKilling(tick int64) {
	if b.station() == nil {
		return
	}
	for _, p := range b.passings() {
		if !p.Found || p.Answered || p.By == "" || b.ofMystery(p) {
			continue
		}
		killer := b.Entities[p.By]
		if killer.Dead {
			p.Answered = true
			b.setPassing(p)
			continue
		}
		if killer.HeldUntil > 0 {
			killer.HeldUntil = max(killer.HeldUntil, tick+b.minutes(killingServed))
			b.Entities[p.By] = killer
			p.Answered = true
			b.setPassing(p)
			continue
		}
		if b.shopDown(b.station()) || killer.down() || killer.WardUntil != 0 || !b.killingSeen(p) || slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Offender == p.By }) {
			continue
		}
		for _, id := range staffOf(b.station()) {
			if id == p.By || !b.Entities[id].aware() || b.Entities[id].HeldUntil > 0 || b.bearing(id) {
				continue
			}
			b.endCallout(id)
			b.Callouts = append(slices.Clip(b.Callouts), Callout{Officer: id, At: killer.Placement.Cell, Since: tick, Offender: p.By, Victim: p.Victim, Harm: mostHurt})
		}
	}
}

// sinkingTold is someone going down badly, or dying, as the player sees it
// happen, or feels it.
func (b *Town) sinkingTold(viewer string, view sightOfWho, tick int64) string {
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		vars := map[string]string{"Name": capitalize(b.theName(id))}
		switch p, dead := b.deathOf(id); {
		case e.Sinking != nil && e.Sinking.From == tick && id == viewer:
			return b.packLine("brawl-sink-you", "This isn't only a knock. You're badly hurt, and you need the hospital, soon. Shout, if there's anyone to hear.")
		case e.Sinking != nil && e.Sinking.From == tick && view.hasTarget(id):
			return fillVars(b.packLine("brawl-sink", "{Name} isn't only knocked out. It's bad, and they need the hospital, soon."), vars)
		case dead && !b.ofMystery(p) && p.CrimeTick == tick && id != viewer && view.hasTarget(id):
			return fillVars(b.packLine("brawl-died", "{Name} stops breathing. Nobody came in time."), vars)
		}
	}
	return ""
}

type sightOfWho interface{ hasTarget(string) bool }

// sinkingLines are what anyone there can see: who needs the hospital now.
func (b *Town) sinkingLines(id string, view sightOfWho) []string {
	var out []string
	for _, other := range b.sortedActors() {
		switch {
		case b.Entities[other].Sinking == nil:
		case other == id:
			out = append(out, b.packLine("brawl-sinking-you", "You're badly hurt, and need the hospital, soon."))
		case view.hasTarget(other):
			out = append(out, fillVars(b.packLine("brawl-sinking", "{Name} is badly hurt, and needs the hospital, soon."), map[string]string{"Name": capitalize(b.theName(other))}))
		}
	}
	return out
}

func (b *Town) validSinking(id string, e SpatialEntity) error {
	if s := e.Sinking; s != nil && (!b.deadly() || e.Kind != Actor || e.Dead || s.From < 0 || s.Until <= s.From || s.By != "" && b.Entities[s.By].Kind != Actor) {
		return fmt.Errorf("invalid state of dying for %q", id)
	}
	return nil
}
