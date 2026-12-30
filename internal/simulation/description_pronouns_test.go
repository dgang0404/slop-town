// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestDescriptionAfterName(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	id := b.TownsfolkID(1)
	e := b.Entities[id]
	name := e.Name
	for _, p := range []struct{ subject, possessive, work, face, pause string }{
		{"she", "her", "She is working.", "Her face is flushed.", "She stops to stretch."},
		{"he", "his", "He is working.", "His face is flushed.", "He stops to stretch."},
		{"they", "their", "They are working.", "Their face is flushed.", "They stop to stretch."},
		{"", "", "They are working.", "Their face is flushed.", "They stop to stretch."},
	} {
		e.PronounSubject, e.PronounPossessive = p.subject, p.possessive
		b.Entities[id] = e
		for line, want := range map[string]string{
			name + " is working.":                 p.work,
			name + "'s face is flushed.":          p.face,
			"The " + name + "’s face is flushed.": p.face,
			name + " stops to stretch.":           p.pause,
			name + "son is working.":              name + "son is working.",
			name + " and Sam are working.":        name + " and Sam are working.",
			"I saw " + name + ".":                 "I saw " + name + ".",
		} {
			if got := b.AfterName(id, line); got != want {
				t.Errorf("%q became %q, want %q", line, got, want)
			}
		}
	}
	e.Asleep, e.Placement = false, b.Entities[player].Placement
	e.BusyWith, e.BusyUntil = ActionWork, b.now+1
	b.Entities[id] = e
	scene, err := c.Scene(player)
	if err != nil {
		t.Fatal(err)
	}
	d := scene.Details[id]
	if d.Doing == "" || !strings.Contains(scene.Text, name) || !strings.Contains(scene.Text, "They are "+d.Doing+".") {
		t.Fatal(scene.Text)
	}
}
