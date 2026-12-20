// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

type teamMatch interface {
	comparable
	players() []string
	sideOf(string) int
}

func matches[T teamMatch](first T, others []T) []T {
	var zero T
	if first == zero {
		return nil
	}
	return append([]T{first}, others...)
}

func teamOf[T teamMatch](id string, first T, others []T) T {
	var zero T
	if first != zero && first.sideOf(id) >= 0 {
		return first
	}
	for _, g := range others {
		if g.sideOf(id) >= 0 {
			return g
		}
	}
	return zero
}

// The first player stays with their side from invitation to final whistle.
// Keep a new invitation at the front for the existing answer commands.
func recordMatch[T teamMatch](first T, others []T, next T, phase string) (T, []T) {
	var zero T
	all := matches(first, others)
	ids := next.players()
	i := slices.IndexFunc(all, func(g T) bool { return len(ids) > 0 && g.sideOf(ids[0]) >= 0 })
	switch {
	case phase == "over":
		if i >= 0 {
			all = slices.Delete(all, i, i+1)
		}
	case i >= 0:
		all[i] = next
	case phase == "ask":
		all = slices.Insert(all, 0, next)
	default:
		all = append(all, next)
	}
	if len(all) == 0 {
		return zero, nil
	}
	return all[0], all[1:]
}

func validateMatches[T teamMatch](first T, others []T, validate func(T) error) error {
	var zero T
	if first == zero && len(others) > 0 {
		return fmt.Errorf("missing first match")
	}
	seen := map[string]bool{}
	for _, g := range matches(first, others) {
		if g == zero {
			return fmt.Errorf("missing match")
		}
		if err := validate(g); err != nil {
			return err
		}
		for _, id := range g.players() {
			if seen[id] {
				return fmt.Errorf("duplicate team member")
			}
			seen[id] = true
		}
	}
	return nil
}
