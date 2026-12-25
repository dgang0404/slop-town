// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Once skilled, someone gets the harder jobs: the check is harder, and a
// harder job done well counts twice toward practice (work_check.go).
func TestHarderWorkTeachesTwice(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	d, _ := taskOfKind(t, "keeping")
	practiced := func(skill int) (int, bool) {
		e := b.Entities[me]
		e.Record.Skills = map[string]Proficiency{d.Kind: {Skill: skill}}
		b.Entities[me] = e
		harder := b.harderWork(me, d.Kind)
		b.resolveTaskDie(me, &e, d, b.now, "", 0, 20) // A natural 20: done well either way.
		return e.Record.Skills[d.Kind].Practice + 10*(e.Record.Skills[d.Kind].Skill-skill), harder
	}
	if got, harder := practiced(0); harder || got != 1 {
		t.Fatal("a beginner: harder", harder, "practice", got)
	}
	if got, harder := practiced(3); !harder || got != 2 && got != 10 && got != 11 {
		t.Fatal("skilled: harder", harder, "practice", got)
	}
}
