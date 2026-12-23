package simulation

import (
	"strings"
	"testing"
)

// In a full town the talk menu's fixed questions leave no room for memories.
// The ones crowded off sit under “Tell them about…”, and can be said like any
// other.
func TestCrowdedMemoriesSitUnderTellThemAbout(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, player := role(t, c, "baker"), role(t, c, "player")
	// Something to tell: the spare beside them introduces themself. (In the
	// corner room it was the porter opening the painted door; the scene is
	// on the street now.)
	for _, key := range []string{"spare", "asker", "calm"} { // More news than the menu itself has room for.
		id := c.town.GivenID(key)
		putAt(c, id, c.town.Entities[player].Placement, false)
		if r := c.Submit(id, spatialProposal(c, "meet-"+key, ActionIntroduce, ActionArgs{Target: player})); r.Status != "accepted" {
			t.Fatal(key, r)
		}
	}
	// Meeting people isn't news to pass on (worth_telling.go); seeing them at
	// a hobby is.
	for i, key := range []string{"spare", "asker", "calm"} {
		remember(c.town, player, NotebookEntry{Tick: c.town.now, SourceSequence: uint64(900000 + i), Subject: c.town.GivenID(key), Action: hobbyAction("painting")})
	}
	putAt(c, player, c.town.Entities[baker].Placement, false)
	choices, err := c.DialogueChoices(player, baker)
	if err != nil {
		t.Fatal(err)
	}
	var told []DialogueChoice
	for _, choice := range choices {
		if strings.HasPrefix(choice.Group, "Ask ") || choice.Group == "About someone…" { // The ways of asking are lists of their own.
			continue
		}
		if choice.Group == "" {
			continue
		}
		if !strings.HasPrefix(choice.Group, "Tell them about…") {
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
