package simulation

import (
	"strings"
	"testing"
)

// In a full town the talk menu's fixed questions leave no room for memories.
// The ones crowded off sit at the very end under “Tell them about…”, after
// every other line so none is renumbered, and can be said like any other.
func TestCrowdedMemoriesSitUnderTellThemAbout(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, player := role(t, c, "baker"), role(t, c, "player")
	// Something to tell: the spare beside them introduces themself. (In the
	// corner room it was the porter opening the painted door; the scene is
	// on the street now.)
	if r := c.Submit(c.town.GivenID("spare"), spatialProposal(c, "meet", ActionIntroduce, ActionArgs{Target: player})); r.Status != "accepted" {
		t.Fatal(r)
	}
	putAt(c, player, c.town.Entities[baker].Placement, false)
	choices, err := c.DialogueChoices(player, baker)
	if err != nil {
		t.Fatal(err)
	}
	var told []DialogueChoice
	for i, choice := range choices {
		if choice.Group == "" {
			if len(told) > 0 {
				t.Fatal("a menu line after the memories", i, choices)
			}
			continue
		}
		if choice.Group != "Tell them about…" {
			t.Fatal(choice)
		}
		told = append(told, choice)
	}
	if len(told) == 0 {
		t.Fatal("no memory under Tell them about…", choices)
	}
	t.Log(told[0].Words)
	if r := c.Submit(player, spatialProposal(c, "told", ActionSpeak, ActionArgs{Target: baker, Speech: told[0].Line})); r.Status != "accepted" || !strings.Contains(r.Message, told[0].Words) {
		t.Fatal(r)
	}
}
