// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// questTown seats the quest with the guest at the table and puts the player
// beside them, carrying what the guest wants.
func questTown(t *testing.T, want string) (*Coordinator, string) {
	t.Helper()
	c := fullFeelingsTown(t, 42)
	b := c.town
	const guest = "town/guest"
	q := b.Quests[0]
	if want == "wooden-spoon" && b.SupplyHolder != "" {
		want = "starting-utensil"
	}
	q.Giver, q.Want = guest, want
	b.Quests[0] = q
	moveTo(b, q.Reward, Placement{HolderID: guest})
	withTraits(b, q.Reward, func(e *SpatialEntity) { e.Name, e.Keepsake = "pocket mirror", "pocket-mirror" }) // Fixed wording for these checks.
	at := b.Entities[guest].Placement.Cell
	for _, step := range []CellPosition{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		next := at
		next.X, next.Y = at.X+step.X, at.Y+step.Y
		if b.isFloorCell(next) && !b.Cells[next.Y][next.X].Wall {
			moveTo(b, "town/player", Placement{Cell: next})
			break
		}
	}
	item := b.startingUtensilID()
	if want == "mint-sprig" {
		item = "town/mint-sprig-1"
		b.Entities[item] = SpatialEntity{Name: "mint sprig", Kind: Item, Portable: true}
	}
	moveTo(b, item, Placement{HolderID: "town/player"})
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	return c, item
}

const keepsakeID = "town/keepsake"

func moveTo(b *Town, id string, at Placement) {
	e := b.Entities[id]
	e.Placement = at
	b.Entities[id] = e
}

func askForHelp(t *testing.T, c *Coordinator, actor, listener, request string) string {
	t.Helper()
	r := c.Submit(actor, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: listener, Speech: HelpLine}))
	if r.Status != "accepted" {
		t.Fatal(r)
	}
	return r.Message
}

// The baker and porter keep to their work whatever their outgoing level and
// however worn out by people they are (the owner's check, 30 November 2026):
// personality changes how they talk, never whether they do their job.
func TestWorkersWorkWhateverTheirOutgoingLevel(t *testing.T) {
	t.Parallel()
	scenario(t)
	b := fullFeelingsTown(t, 42).town
	workers := []string{workerID(t, b, 0), workerID(t, b, 1)}
	routine := func(outgoing int, wornOut bool) []string {
		c := fullFeelingsTown(t, 42)
		for _, id := range workers {
			withTraits(c.town, id, func(e *SpatialEntity) {
				e.Outgoing = outgoing
				if wornOut {
					e.SocialWear, e.SocialWearFade, e.SocialWornOut = e.EmotionalEndurance, 30, true
				}
			})
		}
		var seen []string
		for i := range 180 {
			if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
			for _, id := range workers {
				e := c.town.Entities[id]
				seen = append(seen, fmt.Sprint(id, e.Placement, e.Seated, e.MakingBouts))
			}
		}
		return seen
	}
	introvert, outgoing, worn := routine(1, false), routine(maxOutgoing, false), routine(1, true)
	if !slices.Equal(introvert, outgoing) || !slices.Equal(introvert, worn) {
		t.Fatal("the workers' routine depends on how outgoing they are")
	}
	// Both walk their routine between the shopfront and the prep area.
	for _, id := range workers {
		places := map[string]bool{}
		for _, s := range introvert {
			if strings.HasPrefix(s, id) {
				places[s] = true
			}
		}
		if len(places) < 3 {
			t.Fatal(id, "didn't go about their work", len(places))
		}
	}
}

// besidePlanter stands someone on an open square beside the street's
// planter, which the seed places (street_furniture.go).
func besidePlanter(t *testing.T, b *Town, id string) {
	t.Helper()
	planter := b.Entities[url.PathEscape(b.WorldID)+"/mint"].Placement.Cell
	for _, dir := range []Direction{North, East, South, West} {
		if next, ok := planter.neighbor(dir); ok && b.isFloorCell(next) {
			moveTo(b, id, Placement{Cell: next})
			return
		}
	}
	t.Fatal("no open square beside the planter")
}

// A town whose own want list still names the wooden spoon, with a supply
// holder, keeps a request for it valid (found in a two-day run, 23 December 2026).
func TestAWoodenSpoonRequestStaysValid(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	if b.SupplyHolder == "" {
		t.Skip("no supply holder in this town")
	}
	content := TownContent{}
	if b.Content != nil {
		content = *b.Content
	}
	content.QuestWants = []QuestWant{{"wooden-spoon", "old wooden spoon"}}
	b.Content = &content
	if _, ok := b.wantFor("wooden-spoon"); !ok {
		t.Fatal("the town's own wooden spoon want wasn't found")
	}
	b.Content = nil
	if w, ok := b.wantFor("wooden-spoon"); !ok || w.ID != "starting-utensil" {
		t.Fatal("an older request didn't follow the generated utensil", w)
	}
}
