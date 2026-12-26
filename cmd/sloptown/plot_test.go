// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"
)

// A plot at the allotments, played: there by name, a plot taken, a crop
// sown, and its things to do under one entry of the menu.
func TestAPlotInPlay(t *testing.T) {
	t.Parallel()
	var out, diag bytes.Buffer
	in := "go to the allotments\nplot take\nwait until 7\ngo to the allotments\nplot sow wheat\nplot take\nplot sow wheat\nplot check\nplot sow sweet potatoes\nplot check\nplot pick\nquit\n"
	if code := runTown([]string{"-play", "-echo", "-difficulty", "easy", "-town", "large", "-seed", "1"}, strings.NewReader(in), &out, &diag); code != 0 {
		t.Fatal(code, &diag)
	}
	s := out.String()
	for _, want := range []string{"Plots are at the allotments", "You can sow ", "The gate to the allotments is closed.", "Plot 1 is yours", "Plot 1 is empty and raked", "You put in a row of sweet potatoes", "No sign of the sweet potatoes yet.", "That isn’t something you can do on a plot"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q", want)
		}
	}
	plot, rest := plotMenu([]menuChoice{{value: "wait"}, {value: "plot check"}, {value: "read"}, {value: "plot water"}})
	if len(plot) != 2 || len(rest) != 2 {
		t.Error(plot, rest)
	}
}
