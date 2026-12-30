// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// street is a scene with these people in it, and the lines a look gives them.
func street(people ...simulation.VisibleDetail) simulation.Scene {
	scene := simulation.Scene{Details: map[string]simulation.VisibleDetail{}}
	lines := []string{"You are on the street."}
	for i, d := range people {
		ref := fmt.Sprint("town/", i)
		name, _, _ := strings.Cut(d.Label, " sitting")
		d.Line = "You see the " + d.Label + " " + d.Location + "."
		scene.Details[ref] = d
		scene.Targets = append(scene.Targets, simulation.ObservedTarget{Ref: ref, Name: name})
		for _, line := range []string{d.Line, d.Recognition, d.Expression, d.MoodLook} {
			if line != "" {
				lines = append(lines, line)
			}
		}
	}
	scene.Text = strings.Join(append(lines, "You see the closed door to the west."), "\n")
	return scene
}

// A crowd is told by where they are. Who each one is and a contented face wait
// for a closer look; trouble keeps its own line. One or two people are told
// in full.
func TestACrowdIsToldTogether(t *testing.T) {
	ada := simulation.VisibleDetail{Label: "Ada Moss", State: "standing", Location: "to the north",
		Recognition: "The Ada Moss is a familiar face.", Expression: "The Ada Moss is smiling.", Calm: true}
	ben := simulation.VisibleDetail{Label: "Ben Reed", State: "standing", Location: "to the north", Expression: "The Ben Reed's jaw is set."}
	cy := simulation.VisibleDetail{Label: "Cy Vale sitting", State: "sitting", Location: "to the east", MoodLook: "Cy Vale hums.", Calm: true}
	clerk := simulation.VisibleDetail{Label: "clerk", State: "standing", Location: "to the east", First: true}
	dead := simulation.VisibleDetail{Label: "Di Ash lying still", State: "lying still", Location: "to the south", Recognition: "The Di Ash is a familiar face."}

	two := street(ada, ben)
	if got := ShortText(two, true); got != two.Text {
		t.Fatal(got)
	}
	crowd := street(ada, ben, cy, clerk, dead)
	want := `You are on the street.
Ada Moss and Ben Reed are to the north.
Cy Vale is sitting to the east.
A clerk is to the east.
The Ben Reed's jaw is set.
You see the Di Ash lying still lying still to the south.
The Di Ash is a familiar face.
You see the closed door to the west.`
	want = strings.Replace(want, "lying still lying still", "lying still", 1)
	if got := ShortText(crowd, true); got != want {
		t.Fatal(got)
	}
	// The tidy terminal groups by place itself, so each keeps a line.
	if got := ShortText(crowd, false); !strings.Contains(got, "You see the Ada Moss to the north.") || strings.Contains(got, "Ada Moss is") || !strings.Contains(got, "jaw is set") {
		t.Fatal(got)
	}
}

// Six kinds of egg or more are one sentence; a handful stays as it was.
func TestManyKindsOfEggAreToldTogether(t *testing.T) {
	var lines []string
	for _, kind := range []string{"bacon", "nugget", "lamb chop", "steak", "meatloaf"} {
		lines = append(lines, "You see the "+kind+" egg in the laying coop.", "You see a "+kind+" egg in the laying coop.")
	}
	if got := FoldEggs(lines); len(got) != len(lines) {
		t.Fatal(got)
	}
	lines = append(lines, "You see the closed door to the west.", "\x1b[1mYou see the turkey leg egg in the laying coop.\x1b[0m")
	if got := strings.Join(FoldEggs(lines), "|"); got != "The laying coop holds eggs: bacon, nugget, lamb chop and three other kinds.|You see the closed door to the west." {
		t.Fatal(got)
	}
	for range 20 {
		lines = append(lines, "You see the steak egg in the laying coop.")
	}
	if got := FoldEggs(lines)[0]; !strings.HasPrefix(got, "The laying coop is full of eggs: ") {
		t.Fatal(got)
	}
}

// More people in one place than a handful are counted.
func TestACrowdInOnePlaceIsCounted(t *testing.T) {
	names := []string{"Ada", "Ben", "Cy", "Di", "Eve"}
	if got := FewNamed(names); len(got) != 5 {
		t.Fatal(got)
	}
	if got := list(FewNamed(append(names, "Flo"))); got != "Ada, Ben, Cy and three others" {
		t.Fatal(got)
	}
}

func TestMovedDescriptionsKeepNames(t *testing.T) {
	ada := simulation.VisibleDetail{Label: "Ada Moss", State: "standing", Location: "to the north", Expression: "Ada Moss is frowning."}
	ben := simulation.VisibleDetail{Label: "Ben Reed", State: "standing", Location: "to the west"}
	cy := simulation.VisibleDetail{Label: "Cy Vale", State: "standing", Location: "to the east"}
	for _, s := range []simulation.Scene{street(ada, ben), street(ada, ben, cy)} {
		s.NamedText = s.Text
		s.Text = strings.Replace(s.Text, ada.Expression, "She is frowning.", 1)
		for _, grouped := range []bool{true, false} {
			got := ShortText(s, grouped)
			if strings.Contains(got, "She is frowning.") != (grouped && len(s.Targets) < crowdFrom) || !strings.Contains(got, "is frowning.") {
				t.Fatal(got)
			}
		}
	}
}
