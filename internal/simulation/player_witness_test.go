// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

func namingThePlayer(c *Coordinator) (named, passed []Event) {
	for _, e := range c.History() {
		x := e.Payload.Dialogue
		if e.Kind != "actors_conversed" || x.RumorWitness != "town/player" {
			continue
		}
		if x.RumorFrom == "" {
			named = append(named, e)
		} else {
			passed = append(passed, e)
		}
	}
	return named, passed
}
