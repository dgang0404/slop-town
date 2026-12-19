// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"net/url"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

type control struct {
	Key    simulation.ActionKind       `json:"key"`
	Target string                      `json:"target,omitempty"`
	Label  string                      `json:"label"`
	Count  int                         `json:"count,omitempty"`
	Lines  []simulation.DialogueChoice `json:"lines,omitempty"`
}

// The menu names come from AvailableActions. Bind people and things to the
// references in this player's observation, including names shared by two things.
func offeredControls(src Source, obs simulation.Observation) ([]control, error) {
	options, err := src.Actions()
	if err != nil {
		return nil, err
	}
	_, terminal := src.(interface{ Terminal() *Terminal })
	var controls []control
	seen := map[simulation.ActionKind]map[string]bool{}
	for _, o := range options {
		if seen[o.Action] == nil {
			seen[o.Action] = map[string]bool{}
		}
		if seen[o.Action][o.Args.Target] {
			continue
		}
		seen[o.Action][o.Args.Target] = true
		switch o.Action {
		case simulation.ActionGoHome:
			controls = append(controls, control{Key: o.Action, Label: "Go home"})
		case simulation.ActionGoInto:
			// Same named-place spelling accepted by the terminal's go-into command.
			dest := strings.NewReplacer(" ", "-", "'", "", "’", "").Replace(o.Args.Target)
			controls = append(controls, control{Key: o.Action, Target: url.PathEscape(obs.WorldID) + "/" + dest, Label: o.Args.Target})
		case simulation.ActionApproach:
			// AvailableActions offers each observed name once. Keep a real
			// reference for the walk, in the observation's stable order.
			targets := obs.MatchingTargets(o.Args.Target)
			if len(targets) > 0 {
				controls = append(controls, control{Key: o.Action, Target: targets[0].Ref, Label: targets[0].Name, Count: len(targets)})
			}
		case simulation.ActionSpeak:
			if terminal {
				continue // The page talks through the terminal's own menu, so there is one conversation, not two.
			}
			for _, t := range obs.MatchingTargets(o.Args.Target) {
				action := control{Key: o.Action, Target: t.Ref, Label: t.Name}
				action.Lines, err = src.Dialogue(t.Ref)
				if err != nil {
					return nil, err
				}
				if len(action.Lines) == 0 {
					continue
				}
				controls = append(controls, action)
			}
		}
	}
	return controls, nil
}
