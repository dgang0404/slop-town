// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestMentorSixSkillCap(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		for _, key := range []string{"carrying", "euchre", "football", "chess", "new-trade"} {
			cap := b.skillOf(id, key) + 1
			for range 3 {
				b.practiseSkill(id, key, 5, cap, true)
			}
			if b.skillOf(id, key) != cap {
				t.Fatal(id, key)
			}
		}
	}
	if len(b.Rules.Skills) == 0 || !restores(t, b, c) {
		t.Fatal("skills")
	}
}
