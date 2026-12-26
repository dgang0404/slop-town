package main

import (
	"bytes"
	"strings"
	"testing"
)

func seenDoing(kind, what string, who ...string) (lines []string, doings map[string]doing) {
	doings = map[string]doing{}
	for _, name := range who {
		line := "You see " + name + " practising " + what + "."
		switch kind {
		case doingSit:
			line = name + " sits down."
		case doingCarry:
			line = "You see " + name + " carrying " + what + " to the north."
		}
		lines = append(lines, line)
		doings[line] = doing{kind: kind, who: name, what: what, line: line}
	}
	return lines, doings
}

// What several people do on a walk is told once, when it ends. The names left
// out are in the list.
func TestHobbiesOnAWalkAreToldTogether(t *testing.T) {
	var out bytes.Buffer
	f := &walkNotices{interactive: true}
	a, dance := seenDoing(doingHobby, "dancing", "Ana", "Ben", "Cai", "Dev", "Eli", "Fay")
	b, carve := seenDoing(doingHobby, "whittling", "Gus")
	f.walk(&out, append([]string{"You set off."}, a...), nil, nil, nil, dance, true, false, plain)
	f.walk(&out, append(b, "You reach the café."), nil, nil, nil, carve, false, true, plain)
	want := "You set off.\nYou see Ana, Ben, Cai, and three others practising dancing; Gus practising whittling. Type “noticed” for everyone you noticed.\nYou reach the café.\n"
	if out.String() != want {
		t.Fatal(out.String())
	}
	out.Reset()
	if f.open(&out, "sights 1"); strings.Count(out.String(), "\n") != 7 {
		t.Fatal(out.String())
	}
	// With everyone named there's no list to offer, however many they are.
	out.Reset()
	c, yoyo := seenDoing(doingHobby, "yo-yo", "Hal", "Ivy", "Jo")
	d, sing := seenDoing(doingHobby, "singing", "Kit", "Lou", "Max")
	for line, what := range sing {
		yoyo[line] = what
	}
	f.walk(&out, append(c, d...), nil, nil, nil, yoyo, true, true, plain)
	if got := out.String(); got != "You see Hal, Ivy, and Jo practising yo-yo; Kit, Lou, and Max practising singing.\n" {
		t.Fatal(got)
	}
	// One alone is told as it always was.
	out.Reset()
	f.walk(&out, b, nil, nil, nil, carve, true, true, plain)
	if strings.TrimSpace(out.String()) != b[0] {
		t.Fatal(out.String())
	}
}

// On a wait, sitting down and deliveries are told together before how it
// ended, the same person once, and one alone stays where it happened.
func TestDoingsOnAWaitAreToldTogether(t *testing.T) {
	for _, interactive := range []bool{true, false} {
		var out bytes.Buffer
		f := &walkNotices{interactive: interactive}
		sits, sitting := seenDoing(doingSit, "", "Ana", "Ben", "Cai", "Dev", "Eli", "Fay")
		carries, carrying := seenDoing(doingCarry, "a box of nails", "Gus", "Hal")
		hobby, whittling := seenDoing(doingHobby, "whittling", "Ivy")
		wait := func(lines []string, doings map[string]doing) {
			f.write(&out, lines, nil, nil, nil, nil, doings, true, plain)
		}
		wait(sits, sitting)
		wait(sits[:1], sitting)
		wait(hobby, whittling)
		wait(carries, carrying)
		wait([]string{"It is noon now."}, nil)
		f.flush()
		names, hint := "Ana, Ben, Cai, and three others", " Type “noticed” for everyone you noticed."
		if !interactive {
			names, hint = "Ana, Ben, Cai, Dev, Eli, and Fay", ""
		}
		want := hobby[0] + "\n" + names + " sit down.\nYou see Gus with a box of nails and Hal with a box of nails." + hint + "\nIt is noon now.\n"
		if out.String() != want {
			t.Fatal(out.String())
		}
	}
}
