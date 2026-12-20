// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A name someone in town has is asked for again, and the rest of the picks stay.
func TestATakenNameIsAskedAgain(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	setup := measureSetup(30)
	c, err := setup.NewCoordinator(scope, 5)
	if err != nil {
		t.Fatal(err)
	}
	taken := c.Town().PersonName(c.Town().TownsfolkID(1))
	var out bytes.Buffer
	p := &newGamePicks{seed: 5, town: "30", businesses: -1, setup: &setup}
	in := newLineInput(strings.NewReader("name "+taken+"\nattraction women\nsee the town\nsee the town\nbegin\n"), io.Discard, nil)
	if _, _, err := p.newGame(scope, in, &out, false); err != nil || p.self.Name != "" || p.self.Attraction != "women" || !strings.Contains(out.String(), "already called "+taken) || !strings.Contains(out.String(), "You're drawn to women.") {
		t.Fatal(err, p.self, out.String())
	}
}

// Several boxes in one choice: none clears the rest, three hobbies are the
// most, and “choose everything” waits for the player to go on.
func TestSeveralBoxes(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	var out bytes.Buffer
	if err := p.choose(newLineInput(strings.NewReader("shadow flare\nshadow none\nhobby music\nhobby dancing\nhobby painting\nhobby yo-yo\nsee the town\n"), io.Discard, nil), &out, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.self.Shadow, []string{simulation.NoShadow}) || len(p.self.Hobbies) != 3 || slices.Contains(p.self.Hobbies, "yo-yo") || !strings.Contains(out.String(), "as many as you can have") {
		t.Fatal(p.self, out.String())
	}
	choices := newGameChoices()
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "shadow" })
	lines := "choose everything\n"
	for _, c := range choices[:at] {
		lines += c.word + " seed\n"
	}
	out.Reset()
	p = &newGamePicks{businesses: -1}
	if err := p.choose(newLineInput(strings.NewReader(lines+"shadow flare\nshadow denial\nshadow done\nstrength high\nsee the town\n"), io.Discard, nil), &out, false); err != nil {
		t.Fatal(err)
	}
	if len(p.self.Shadow) != 2 || p.self.Nature["strength"] != simulation.SelfHigh || p.step != at+2 {
		t.Fatal(p.self, p.step, at, out.String())
	}
}

func TestTheYouFlagSaysWhatsWrong(t *testing.T) {
	for _, bad := range []string{"", "name", "name 123", "height tall", "attraction dragons", "hope nothing"} {
		if err := (&newGamePicks{}).askYou([]string{bad}); err == nil {
			t.Error("took", bad)
		}
	}
}

// Part of a look can be picked, or all of it drawn and drawn again.
func TestPickingALook(t *testing.T) {
	p := &newGamePicks{}
	if err := p.askYou([]string{"hair the hair is red, and catches the light", "eyes the eyes are green."}); err != nil || len(p.self.Look) != 2 || p.self.Look["eyes"] != "The eyes are green." {
		t.Fatal(err, p.self.Look)
	}
	choices := selfChoices(nil)
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "look" })
	looks := map[string]bool{}
	for range 20 {
		if err := choices[at].set(p, "surprise"); err != nil || len(p.self.Look) != len(simulation.LookParts()) {
			t.Fatal(err, p.self.Look)
		}
		looks[p.self.Look["hair"]+p.self.Look["build"]] = true
	}
	if len(looks) < 2 {
		t.Fatal("the same look every time")
	}
	if err := choices[at].set(p, ""); err != nil || p.self.Look != nil {
		t.Fatal(err, p.self.Look)
	}
	if err := p.askYou([]string{"hair made of string"}); err == nil {
		t.Fatal("took hair that isn't there")
	}
}
