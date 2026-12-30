// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// AfterName shortens a detail immediately following the same person's
// name. Keep standalone observations intact for map labels and later turns.
// Only change known sentence openings, never a name within a longer name,
// another person's speech or an unfamiliar construction from a pack.
func (b *Town) AfterName(id, line string) string {
	if b == nil || line == "" {
		return line
	}
	e := b.Entities[id]
	if e.Kind != Actor || e.Name == "" {
		return line
	}
	name := b.calledName(id)
	if !strings.HasPrefix(line, name) && !strings.HasPrefix(line, "The "+name) {
		return line
	}
	rest, ok := strings.CutPrefix(line, name)
	if !ok {
		rest = strings.TrimPrefix(line, "The "+name)
	}
	for _, suffix := range []string{"'s ", "’s "} {
		if what, ok := strings.CutPrefix(rest, suffix); ok {
			return capitalized(b.pronounPossessive(id)) + " " + what
		}
	}
	verb, tail, ok := strings.Cut(strings.TrimPrefix(rest, " "), " ")
	if !ok || !strings.HasPrefix(rest, " ") {
		return line
	}
	subject := b.pronounSubject(id)
	var plural string
	switch verb {
	case "is":
		plural = "are"
	case "has":
		plural = "have"
	case "looks", "keeps", "stops", "wears", "seems":
		plural = strings.TrimSuffix(verb, "s")
	default:
		return line
	}
	if subject == "they" {
		verb = plural
	}
	return capitalized(subject) + " " + verb + " " + tail
}
