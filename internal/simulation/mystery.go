// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// The murder mystery's lists (docs/plans/murder-mystery.md, step 3). The
// mystery is mod-only content: its rules live here in the simulation, and are
// switched on only by a pack whose lists.json sets the "mystery" theme, which
// needs the "death" theme too. Its words are the pack's own:
//   - weapons: each with a name, the harm it leaves, told plainly and without
//     gore, and a trace that examining it can find;
//   - motives: why someone might have done it, with {victim} for the victim;
//   - mystery_narration: the mod's own narrator lines for the discovery, a
//     wrong accusation, the mystery solved, and the culprit getting away.
//
// The base game has none of these, and a mystery pack must supply them all.
const (
	ThemeMystery = "mystery"

	minWeapons = 3
)

// Weapon is one thing a mystery's culprit might have used.
type Weapon struct {
	ID    string
	Name  string // Such as “rolling pin”.
	Harm  string // What examining the victim finds, such as “a bruise at the temple”.
	Trace string // What examining the weapon finds, such as “a smear of flour on its handle”.
}

// Motive is one reason someone might have done it.
type Motive struct{ ID, Text string }

// NarrationLine is one of the mod's own narrator lines, by the moment it is for.
type NarrationLine struct{ ID, Text string }

// mysteryMoments are the narrator lines a mystery needs, and the
// placeholders each may use.
var mysteryMoments = map[string][]string{
	"found":   {"{victim}", "{place}"},
	"wrong":   {"{accused}"},
	"solved":  {"{culprit}", "{victim}", "{place}", "{weapon}"},
	"escaped": {"{culprit}"},
}

// validMystery checks a town's mystery lists against its themes.
func (c *TownContent) validMystery() error {
	mystery := slices.Contains(c.Themes, ThemeMystery)
	if !mystery {
		if len(c.Weapons) > 0 || len(c.Motives) > 0 || len(c.MysteryNarration) > 0 {
			return fmt.Errorf("mystery lists without the mystery theme")
		}
		return nil
	}
	if !slices.Contains(c.Themes, ThemeDeath) {
		return fmt.Errorf("the mystery theme needs the death theme")
	}
	if len(c.Weapons) < minWeapons {
		return fmt.Errorf("a mystery needs at least %d weapons", minWeapons)
	}
	if err := checkList("weapons", c.Weapons, func(w Weapon) string { return w.ID }, func(w Weapon) bool {
		return plainText(w.Name, 40) && plainText(w.Harm, 120) && plainText(w.Trace, 120) && !strings.ContainsAny(w.Name+w.Harm+w.Trace, "{}")
	}); err != nil {
		return err
	}
	if err := checkList("motives", c.Motives, func(m Motive) string { return m.ID }, func(m Motive) bool {
		return plainText(m.Text, 200) && onlyPlaceholders(m.Text, "{victim}")
	}); err != nil {
		return err
	}
	if err := checkList("mystery narration", c.MysteryNarration, func(n NarrationLine) string { return n.ID }, func(n NarrationLine) bool {
		allowed, known := mysteryMoments[n.ID]
		return known && plainText(n.Text, 300) && onlyPlaceholders(n.Text, allowed...)
	}); err != nil {
		return err
	}
	for moment := range mysteryMoments {
		if !slices.ContainsFunc(c.MysteryNarration, func(n NarrationLine) bool { return n.ID == moment }) {
			return fmt.Errorf("mystery narration needs a %q line", moment)
		}
	}
	return nil
}

// onlyPlaceholders reports whether text uses no braces but these placeholders.
func onlyPlaceholders(text string, allowed ...string) bool {
	for _, p := range allowed {
		text = strings.ReplaceAll(text, p, "")
	}
	return !strings.ContainsAny(text, "{}")
}
