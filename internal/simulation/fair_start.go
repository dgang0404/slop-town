// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"fmt"
	"slices"
)

// A fair start (docs/plans/stats.md, "A fair start"; owner, 27 December 2026):
// nothing the player picks for themselves is free and better than the rest.

// Fair says what has to give before a new game can start with these picks, or
// nil when they're fair:
//   - each skill picked as a strong point needs one picked as not one;
//   - from hard up, a purse with plenty in it, a house and being known by
//     everyone are one or another, never two.
func (s *Self) Fair(difficulty string) error {
	if s == nil {
		return nil
	}
	if strong, weak := s.SkillsPicked(); strong > weak {
		return fmt.Errorf("Each strong point needs a skill that's not a strong point to go with it. You have %d and %d, so change one or the other.", strong, weak)
	}
	if !easyGoing(difficulty) && s.easyStarts() > 1 {
		return errors.New("On hard and up you can start with one of these: plenty of money, a house, or everyone in town knowing you.")
	}
	return nil
}

// SkillsPicked is how many skills were picked as a strong point, and how many
// as not one.
func (s *Self) SkillsPicked() (strong, weak int) {
	for _, name := range SelfAbilities() {
		switch s.Nature[name] {
		case SelfHigh:
			strong++
		case SelfLow:
			weak++
		}
	}
	return strong, weak
}

func (s *Self) easyStarts() (n int) {
	for _, easy := range []bool{s.Purse == SelfHigh, s.Home == houseHome, s.Known == KnownByAll} {
		if easy {
			n++
		}
	}
	return n
}

func easyGoing(difficulty string) bool {
	return slices.Contains([]string{"", Easy, Medium}, LevelName(difficulty))
}
