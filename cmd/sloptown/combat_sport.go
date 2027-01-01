// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func combatSportMenu() menuChoice {
	var sizes []menuChoice
	for n := 2; n <= 5; n++ {
		sizes = append(sizes, menuChoice{label: fmt.Sprintf("%d against %d", n, n), value: fmt.Sprintf("combat sport %d", n)})
	}
	return opens("Combat sports", "arcade practice anywhere, with no real injuries or time spent", sizes)
}

// Only use positions supplied by the observer's view.
func fightPosition(from, to simulation.CellPosition) string {
	if from.FloorID == "" || from.FloorID != to.FloorID {
		return ""
	}
	x, y := to.X-from.X, to.Y-from.Y
	if x == 0 && y == 0 {
		return "on your square"
	}
	ns, ew := "", ""
	if y < 0 {
		ns = "north"
	} else if y > 0 {
		ns = "south"
	}
	if x < 0 {
		ew = "west"
	} else if x > 0 {
		ew = "east"
	}
	return fmt.Sprintf("%.0f ft %s%s", 5*math.Hypot(float64(x), float64(y)), ns, ew)
}

func practiceChoices(g *simulation.CombatSport, group bool) []menuChoice {
	var choices []menuChoice
	groups := map[string]int{}
	positions := map[string]string{}
	if group {
		if v, err := g.Squares(); err == nil {
			for y, row := range v.Squares {
				for x, sq := range row {
					for _, thing := range sq.Things {
						if thing.Kind == string(simulation.Actor) {
							positions[thing.Ref] = fightPosition(v.You, simulation.CellPosition{FloorID: v.You.FloorID, X: x, Y: y})
						}
					}
				}
			}
		}
	}
	moves := g.Moves()
	for i, m := range moves {
		label := ""
		switch m.Action {
		case simulation.ActionAttack:
			label = "Strike " + m.Name
			if m.Body != "" {
				label = "Heavy blow against " + m.Name
			}
		case simulation.ActionCast:
			label = "Cast at " + m.Name
		case simulation.ActionHide:
			label = "Take cover behind " + m.Name
		case simulation.ActionDefend:
			label = "Guard"
		case simulation.ActionWait:
			label = "Watch this round"
		case simulation.ActionMove:
			label = "Move " + m.Body
		case simulation.ActionApproach:
			label = "Move towards " + m.Name
		case simulation.ActionPower:
			label = "Use your power"
			if m.Name != "" {
				label = "Teleport beside " + m.Name
			}
		case simulation.ActionSwitch:
			label = "Switch to " + m.Body
		case simulation.ActionLand:
			label = "Land"
		}
		choice := menuChoice{label: label, value: strconv.Itoa(i + 1)}
		// Preserve the printed move numbers inside the target buttons.
		key, title := m.Target, m.Name
		if m.Action == simulation.ActionMove {
			key, title = "move", "Move"
		}
		if m.Action == simulation.ActionSwitch {
			key, title = "magic", "Change magic"
		}
		if !group || key == "" || m.Action == simulation.ActionHide {
			choices = append(choices, choice)
			continue
		}
		at, ok := groups[key]
		if !ok {
			at = len(choices)
			groups[key] = at
			heading := menuChoice{label: title + "…"}
			if where := positions[key]; where != "" {
				heading = opens(title, where, nil)
			}
			choices = append(choices, heading)
		}
		choices[at].items = append(choices[at].items, choice)
	}
	return append(choices, menuChoice{label: "Leave combat sports", value: "leave"})
}

func practiceTurn(g *simulation.CombatSport, line string, out io.Writer) bool {
	if line == "quit" || line == "exit" || line == "leave" {
		fmt.Fprintln(out, "You leave the practice match.")
		return true
	}
	done := false
	if line != "" {
		moves := g.Moves()
		n, err := strconv.Atoi(line)
		if err == nil && n == len(moves)+1 {
			return practiceTurn(g, "leave", out)
		}
		if err == nil && n > 0 && n <= len(moves) {
			var words string
			words, done, err = g.Play(moves[n-1])
			if err != nil {
				fmt.Fprintln(out, err)
			} else if words != "" {
				fmt.Fprintln(out, words)
			}
		} else {
			fmt.Fprintln(out, "Choose a practice move by number, or leave.")
		}
	} else {
		fmt.Fprintln(out, "Combat sports. You control your own character. The others play for themselves. This practice leaves the town unchanged.")
	}
	round, teams, self := g.Standing()
	if done {
		result := "Draw."
		if len(teams[0]) > 0 && len(teams[1]) == 0 {
			result = "Your team wins."
		}
		if len(teams[1]) > 0 && len(teams[0]) == 0 {
			result = "The other team wins."
		}
		fmt.Fprintf(out, "%s Practice over after %d rounds.\n", result, round)
		return true
	}
	fmt.Fprintf(out, "Round %d. Still in the match\nYour team — %s\nOpponents — %s\n%s\n", round+1, strings.Join(teams[0], ", "), strings.Join(teams[1], ", "), self)
	for i, c := range practiceChoices(g, false) {
		fmt.Fprintf(out, "%d. %s\n", i+1, c.label)
	}
	return false
}
