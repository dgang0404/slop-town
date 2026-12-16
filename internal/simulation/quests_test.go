// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// Every new town has the mirror quest: a resident chosen by the seed keeps the
// mirror out of sight and wants something a new town can supply.
func TestEveryTownHasTheMirrorQuest(t *testing.T) {
	t.Parallel()
	givers, wants, kinds := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for seed := range int64(24) {
		b := fullFeelingsTown(t, seed).town
		if len(b.Quests) != 1 {
			t.Fatal(seed, b.Quests)
		}
		q := b.Quests[0]
		mirror := b.Entities[q.Reward]
		kind, _ := b.keepsakeOf(mirror)
		kinds[kind.ID] = true
		if q.ID != mirrorQuest || q.Reward != keepsakeID || mirror.Name != kind.Name || !mirror.ShowsSelf || mirror.Placement.HolderID != q.Giver || len(q.Told) != 0 || q.DoneBy != "" {
			t.Fatal(seed, q, mirror)
		}
		if b.Entities[q.Giver].Kind != Actor || q.Giver == "town/player" {
			t.Fatal(seed, q.Giver)
		}
		givers[q.Giver], wants[q.Want] = true, true
		if view, _ := b.Observe(Scope{"town", "main"}, "town/player"); view.hasTarget(q.Reward) {
			t.Fatal("the mirror is on show")
		}
	}
	if len(givers) < 3 || len(wants) != len(questWants) || len(kinds) < 4 {
		t.Fatal("the seed doesn't vary the quest", givers, wants, kinds)
	}
}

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

// Asking the resident who keeps the mirror tells you what they want; bringing
// it and giving it to them earns the mirror, which shows your own numbers.
func TestTheMirrorQuest(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	for _, want := range []string{"wooden-spoon", "mint-sprig"} {
		c, item := questTown(t, want)
		thing, _ := c.town.wantFor(want)
		// Giving it before being asked is just a gift.
		if r := c.Submit(player, spatialProposal(c, "ask-clerk", ActionSpeak, ActionArgs{Target: "town/clerk", Speech: HelpLine})); r.Status != "accepted" || !saysAny(c.town, r.Message, "help-no") {
			t.Fatal(r)
		}
		if tasks := c.town.OpenTasks(player); len(tasks) != 0 {
			t.Fatal(tasks)
		}
		reply := askForHelp(t, c, player, guest, "ask-guest")
		if !strings.Contains(reply, "If you could bring me a "+thing.Item+", I'd give you my old pocket mirror.") {
			t.Fatal(reply)
		}
		tasks := c.town.OpenTasks(player)
		if len(tasks) != 1 || tasks[0] != named(c.town, "Bring the guest a ")+thing.Item+" for their pocket mirror." {
			t.Fatal(tasks)
		}
		scene, _ := c.Scene(player)
		if !slices.Equal(scene.Tasks, tasks) {
			t.Fatal(scene.Tasks)
		}
		affection := c.town.Entities[guest].Affection[player]
		r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: item, Container: guest}))
		if r.Status != "accepted" || !strings.Contains(r.Message, "You give the "+thing.Item+named(c.town, " to the guest.\nThe guest smiles and hands you the pocket mirror.")) {
			t.Fatal(r)
		}
		b := c.town
		if b.Entities[item].Placement.HolderID != guest || b.Entities[keepsakeID].Placement.HolderID != player || b.Quests[0].DoneBy != player {
			t.Fatal(b.Quests[0])
		}
		if b.Entities[guest].Pleased == 0 || b.Entities[guest].Affection[player] <= affection {
			t.Fatal(named(c.town, "the guest isn't glad of the help"), b.Entities[guest])
		}
		if tasks := b.OpenTasks(player); len(tasks) != 0 {
			t.Fatal(tasks)
		}
		if reply := askForHelp(t, c, player, guest, "ask-again"); !strings.Contains(reply, "Not any more. Thank you again for the "+thing.Item+".") {
			t.Fatal(reply)
		}
		tick := c.clock.Tick()
		r = c.Submit(player, spatialProposal(c, "look", ActionUse, ActionArgs{Target: keepsakeID}))
		if r.Status != "accepted" || c.clock.Tick() != tick+1 {
			t.Fatal(r, c.clock.Tick()-tick)
		}
		p := b.Entities[player]
		for _, line := range []string{
			"You spend a minute looking yourself over in the pocket mirror.",
			fmt.Sprintf("Personality: outgoing %d, curious %d, careful %d, warm %d, nerves %d (out of 10).", p.Outgoing, p.Curious, p.Careful, p.Warm, p.Nerves),
			fmt.Sprintf("Emotional endurance: %d of 10, with %d spent.", p.EmotionalEndurance, p.SocialWear),
			"Mood: ",
		} {
			if !strings.Contains(r.Message, line) {
				t.Fatal(line, "\n", r.Message)
			}
		}
		if !restores(t, b, c) {
			t.Fatal("a finished quest doesn't restore")
		}
	}
}

// Giving the thing without having been asked is a gift, and the resident keeps
// their mirror. Only a mirror can be used, and only by whoever carries it.
func TestQuestNeedsTheRequest(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c, item := questTown(t, "wooden-spoon")
	if r := c.Submit(player, spatialProposal(c, "use-mirror", ActionUse, ActionArgs{Target: keepsakeID})); r.Status == "accepted" {
		t.Fatal("used a mirror in someone else's pocket")
	}
	thing, _ := c.town.Entities[item]
	if r := c.Submit(player, spatialProposal(c, "use-spoon", ActionUse, ActionArgs{Target: item})); r.Status == "accepted" || r.Message != "There's nothing to do with the "+thing.Name+"." {
		t.Fatal(r)
	}
	r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: item, Container: guest}))
	if r.Status != "accepted" || strings.Contains(r.Message, "mirror") {
		t.Fatal(r)
	}
	if b := c.town; b.Entities[keepsakeID].Placement.HolderID != guest || b.Quests[0].DoneBy != "" {
		t.Fatal(b.Quests[0])
	}
	if r := c.Submit(player, spatialProposal(c, "give-again", ActionGive, ActionArgs{Target: item, Container: guest})); r.Status == "accepted" {
		t.Fatal("gave something the player no longer has")
	}
}

// The same rules hold for residents: the clerk can ask, bring the thing and
// earn the mirror.
func TestResidentsCanDoTheQuest(t *testing.T) {
	t.Parallel()
	const clerk, guest = "town/clerk", "town/guest"
	c, item := questTown(t, "wooden-spoon")
	moveTo(c.town, item, Placement{HolderID: clerk})
	wantName := c.town.Entities[item].Name
	if reply := askForHelp(t, c, clerk, guest, "clerk-asks"); !strings.Contains(reply, wantName) {
		t.Fatal(reply)
	}
	if r := c.Submit(clerk, spatialProposal(c, "clerk-gives", ActionGive, ActionArgs{Target: item, Container: guest})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b := c.town
	if b.Quests[0].DoneBy != clerk || b.Entities[keepsakeID].Placement.HolderID != clerk {
		t.Fatal(b.Quests[0])
	}
	if reply := askForHelp(t, c, "town/player", guest, "player-asks"); !strings.Contains(reply, "Someone already brought me the "+wantName+".") {
		t.Fatal(reply)
	}
	if tasks := b.OpenTasks("town/player"); len(tasks) != 0 {
		t.Fatal(tasks)
	}
}

// A save that breaks the quest is rejected.
func TestBrokenQuestsAreRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"unknown want":     func(b *Town) { b.Quests[0].Want = "golden-egg" },
		"lost reward":      func(b *Town) { moveTo(b, keepsakeID, Placement{HolderID: "town/player"}) },
		"done untold":      func(b *Town) { b.Quests[0].DoneBy = "town/player" },
		"giver not actor":  func(b *Town) { b.Quests[0].Giver = "town/workplace-1/supplies" },
		"told twice":       func(b *Town) { b.Quests[0].Told = []string{"town/player", "town/player"} },
		"mirror on a door": func(b *Town) { withTraits(b, "town/door", func(e *SpatialEntity) { e.ShowsSelf = true }) },
	} {
		b := fullFeelingsTown(t, 42).town
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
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
				seen = append(seen, fmt.Sprint(id, e.Placement, e.Seated, e.BakingBouts))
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

// Each keepsake shows its owner themselves in its own way, and a save with an
// unknown kind is rejected. Towns from before keepsakeVersion keep the mirror.
func TestKeepsakesVary(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, kind := range keepsakes {
		c := fullFeelingsTown(t, 42)
		b := c.town
		b.Quests[0].DoneBy, b.Quests[0].Told = player, []string{player}
		withTraits(b, keepsakeID, func(e *SpatialEntity) {
			e.Name, e.Keepsake, e.Placement = kind.Name, kind.ID, Placement{HolderID: player}
		})
		r := c.Submit(player, spatialProposal(c, "use", ActionUse, ActionArgs{Target: keepsakeID}))
		if r.Status != "accepted" || !strings.HasPrefix(r.Message, kind.Use+"\nStrength: ") {
			t.Fatal(kind.ID, r.Message)
		}
	}
	b := fullFeelingsTown(t, 42).town
	withTraits(b, keepsakeID, func(e *SpatialEntity) { e.Keepsake = "crystal-ball" })
	if b.Validate() == nil {
		t.Fatal("an unknown keepsake was accepted")
	}
	if kind, ok := fullFeelingsTown(t, 42).town.keepsakeOf(SpatialEntity{Name: "pocket mirror", Kind: Item, ShowsSelf: true}); !ok || kind.ID != "pocket-mirror" {
		t.Fatal("a version 63 mirror isn't a pocket mirror", kind)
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
