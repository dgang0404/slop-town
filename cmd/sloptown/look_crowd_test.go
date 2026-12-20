package main

import "testing"

// A look at a busy street counts the crowd, keeps the things there, and puts
// how you feel, and people's faces, on one line each.
func TestALookAtACrowdIsShort(t *testing.T) {
	text := "You are on the street.\nYou see the river to the north.\nThe sky is clear.\nYour legs feel tired.\n"
	for _, who := range []string{"Ada Moss", "Ben Reed", "Cy Vale", "Di Ash", "Eve Lark", "Flo Penn"} {
		text += "You see the " + who + " to the north.\n"
	}
	text += "Ada Moss's jaw is set.\nBen Reed sighs."
	want := "You are on the street.\n  • To the north: the river, Ada Moss, Ben Reed, Cy Vale, and three others.\n" +
		"  • The sky is clear. Your legs feel tired. Ada Moss's jaw is set. Ben Reed sighs."
	if got := tidyScene(text, plain); got != want {
		t.Fatal(got)
	}
}
