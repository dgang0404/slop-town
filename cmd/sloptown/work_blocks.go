// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

var effortOptions = []struct{ mode, label, note string }{
	{"normal", "Work normally", "balance energy and results"},
	{"easy", "Take it easy", "save energy with more risk of poor work"},
	{"hard", "Work hard", "better chance of excellent work, more tiring"},
}

func (d *dayPlan) workMenu(parts []simulation.ShiftPart) menuChoice {
	items := []menuChoice{explained("Start my shift", "plan work", "carry on through quiet blocks")}
	for _, p := range parts {
		times := clockText(p.Start) + "–" + clockText(p.End)
		if p.Number == 0 {
			items = append(items, explained(times+" Lunch", "shift", "automatic break, show my hours"))
			continue
		}
		label := fmt.Sprintf("Block %d, %s", p.Number, times)
		var choices []menuChoice
		for _, o := range effortOptions {
			if o.mode == d.effort[p.Number-1] || d.effort[p.Number-1] == "" && o.mode == "normal" {
				label += " — " + o.label
			}
			choices = append(choices, explained(o.label, fmt.Sprintf("plan effort %d %s", p.Number, o.mode), o.note))
		}
		if p.Number == d.gameBlock {
			label += " — daily game"
			choices = append(choices, explained("Skip the game", "plan game off", "let my character work"))
		} else {
			choices = append(choices, explained("Play the daily game here", fmt.Sprintf("plan game %d", p.Number), "one game across all jobs"))
		}
		for i := range choices {
			choices[i].stay = true
		}
		items = append(items, menuChoice{label: label, items: choices})
	}
	return menuChoice{label: "Plan my shift", items: items}
}

func (d *dayPlan) setEffort(out io.Writer, line string, parts []simulation.ShiftPart) {
	fields := strings.Fields(line)
	if len(fields) == 4 {
		n, err := strconv.Atoi(fields[2])
		for _, p := range parts {
			if err != nil || n < 1 || p.Number != n {
				continue
			}
			for _, o := range effortOptions {
				if fields[3] == o.mode {
					d.effort[n-1] = o.mode
					d.so.Effort = d.effort
					fmt.Fprintf(out, "Block %d — %s. Type “plan work” to start.\n", n, o.label)
					return
				}
			}
		}
	}
	fmt.Fprintln(out, "Choose a remaining work block with “plan effort 2 hard”, using easy, normal or hard.")
}

func (d *dayPlan) setGame(out io.Writer, line string, parts []simulation.ShiftPart) {
	if line == "plan game off" {
		d.gameBlock, d.so.GameBlock = 0, 0
		fmt.Fprintln(out, "Automatic work in every block.")
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "plan game ")))
	for _, p := range parts {
		if err == nil && n > 0 && p.Number == n {
			d.gameBlock, d.so.GameBlock = n, n
			fmt.Fprintf(out, "Daily game in block %d. Type “plan work” to start.\n", n)
			return
		}
	}
	fmt.Fprintln(out, "Choose a remaining work block with “plan game 2”, or use “plan game off”.")
}
