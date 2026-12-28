// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func thingFor(b *Town, id, name, material string, condition int) string {
	key := "town/test-" + strings.ReplaceAll(name, " ", "-")
	b.Entities[key] = SpatialEntity{Kind: Item, Name: name, Portable: true, Material: material, Condition: condition, Placement: Placement{HolderID: id}}
	return key
}

// China breaks about one drop in three, wool never does, paper spoils in the
// rain, and a tool lasts weeks of use.
func TestThingsWear(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownVillage, 0, -1, nil).town
	me := b.playerID()
	broken := map[string]int{}
	clumsy := b.Entities[me]
	clumsy.Coordination = 3
	const drops = 300
	for _, m := range []string{"china", "wool", "oak"} {
		id := thingFor(b, me, "mug", m, 0)
		for i := range int64(drops) {
			b.now = tickAt(2, 600) + i
			if e, line := b.droppedThing(clumsy, id, b.Entities[id]); e.Condition == conditionBroken {
				broken[m]++
				if !strings.Contains(line, "somebody might mend it") {
					t.Fatal(line)
				}
			}
		}
	}
	t.Log("broken of", drops, broken)
	if broken["china"] < drops/4 || broken["china"] > drops*2/5 || broken["wool"] > 0 || broken["oak"] > 0 {
		t.Error("drops", broken)
	}
	deft := clumsy
	deft.Coordination = deftLevel
	id := thingFor(b, me, "mug", "china", 0)
	for i := range int64(50) {
		b.now = tickAt(2, 600) + i
		if e, _ := b.droppedThing(deft, id, b.Entities[id]); e.Condition != 0 {
			t.Fatal("deft hands broke it")
		}
	}
	days := []int{}
	for n := range 40 {
		id := thingFor(b, me, fmt.Sprint("hammer ", n), "steel", 0)
		b.Entities[id] = SpatialEntity{Kind: Item, Name: "hammer", Material: "steel", Portable: true}
		day := int64(2)
		for ; day < 400 && b.Entities[id].Condition < conditionDamaged; day++ {
			b.usedThing(id, tickAt(day, 600))
			b.usedThing(id, tickAt(day, 700)) // Once a day counts.
		}
		days = append(days, int(day))
	}
	slices.Sort(days)
	t.Log("days of use before a steel hammer is damaged, middle", days[len(days)/2], "least", days[0])
	if days[len(days)/2] < 21 {
		t.Error("tools wear out too fast")
	}
}

func TestRainSpoilsWhatsLeftOut(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownVillage, 0, -1, nil).town
	at := b.Businesses[0].Outside
	for !b.outdoors(at) {
		t.Skip("no street")
	}
	out := map[string]string{}
	for name, m := range map[string]string{"letter": "paper", "stone": "granite"} {
		id := thingFor(b, "", name, m, 0)
		e := b.Entities[id]
		e.Placement = Placement{Cell: at}
		b.Entities[id] = e
		out[m] = id
	}
	wet := 0
	for hour := int64(0); hour < 24*40; hour++ {
		tick := tickAt(2, 0) + hour*60
		if w := b.weatherAt(tick); w == "rain" || w == "snow" {
			wet++
		}
		b.conditionRounds(tick)
	}
	t.Log(wet, "wet hours")
	if b.Entities[out["paper"]].Condition != conditionBroken || b.Entities[out["granite"]].Condition != 0 {
		t.Error(b.Entities[out["paper"]].Condition, b.Entities[out["granite"]].Condition)
	}
}

// A trade mends for money and never fails; by yourself it can go either way.
func TestMending(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	var bz *Business
	for i := range b.Businesses {
		if slices.Contains(mendersOf["pottery"], b.Businesses[i].Kind) || slices.Contains(mendersOf["smithy"], b.Businesses[i].Kind) {
			bz = &b.Businesses[i]
		}
	}
	if bz == nil {
		t.Fatal("nobody to mend anything")
	}
	name, material := "hammer", "steel"
	if bz.Kind == "pottery" {
		name, material = "mug", "china"
	}
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	freeAt(b, me, b.counterOf(bz))
	freeAt(b, bz.Worker, b.counterOf(bz))
	id := thingFor(b, me, name, material, conditionBroken)
	e := b.Entities[me]
	e.Money = 10
	b.Entities[me] = e
	total := b.moneyTotal()
	if len(b.mendable(me)) != 2 {
		t.Error("ways", b.mendable(me))
	}
	r := c.Submit("town/player", spatialProposal(c, "mend", ActionMend, ActionArgs{Target: id, Body: mendTrade}))
	b = c.town
	t.Log(r.Message)
	if r.Status != "accepted" || b.Entities[id].Condition != 0 || b.Entities[me].Money != 10-b.coins(conditionBroken) || b.moneyTotal() != total || strings.ContainsAny(r.Message, "{}") {
		t.Fatal(r.Status, r.Message, b.Entities[id].Condition, b.Entities[me].Money, total, b.moneyTotal())
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	craft := b.craftOf(b.Entities[id])
	if b.skillOf(bz.Worker, craft) < 1 || len(b.Rules.Skills[craft].Stats) == 0 {
		t.Error("the keeper has no craft", craft, b.skillOf(bz.Worker, craft))
	}
	for n := range int64(40) { // Mending things yourself makes you better at it.
		thing := b.Entities[id]
		thing.Condition = conditionWorn
		b.Entities[id] = thing
		actor := b.Entities[me]
		b.mended(Event{Kind: thingMended, ActorID: me, Tick: tickAt(4+n, 600), Payload: EventPayload{Target: id}}, &actor)
		b.Entities[me] = actor
	}
	skilled := b.skillOf(me, craft)
	t.Log(craft, "after 40 mendings", skilled)
	if skilled < 5 {
		t.Error("no better for it")
	}
	forget := b.Entities[me]
	forget.Record.Skills = nil
	b.Entities[me] = forget
	ends := map[uint64]int{}
	for n := range int64(200) {
		b.now = tickAt(3, 600) + n
		thing := b.Entities[id]
		thing.Condition, thing.MendDay = conditionDamaged, 0
		b.Entities[id] = thing
		me := b.Entities[me]
		me.Placement, me.Coordination = Placement{Cell: b.homeOf("town/player").Entry}, 5
		b.Entities["town/player"] = me
		effect, no := b.planMend("town/player", me, id, "")
		if no != nil {
			t.Fatal(no)
		}
		ends[effect.payload.Value]++
	}
	t.Log("mended, no better, worse:", ends[0], ends[conditionDamaged], ends[conditionBroken])
	if ends[0] < 40 || ends[conditionDamaged] == 0 || ends[conditionBroken] == 0 {
		t.Error(ends)
	}
}

// Breaking a thing of somebody's: they mind or laugh by their nature, and
// mending it puts it right. In a town that gets slop material a broken thing
// is gone, unless it has some in it.
func TestBreakingWhatsTheirs(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	b.now = tickAt(3, 11*60)
	me, minded, laughed := b.playerID(), 0, 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Shut || bz.Worker == "" || bz.Worker == me {
			continue
		}
		freeAt(b, me, b.counterOf(bz))
		freeAt(b, bz.Worker, b.counterOf(bz))
		id := bz.FloorID + "/test-mug"
		b.Entities[id] = SpatialEntity{Kind: Item, Name: "mug", Material: "china", Portable: true, Placement: Placement{HolderID: me}}
		before := *b
		before.Entities = map[string]SpatialEntity{id: b.Entities[id]}
		e := b.Entities[id]
		e.Condition, e.Placement = conditionBroken, Placement{Cell: b.counterOf(bz)}
		b.afterDrop(Event{Kind: "item_dropped", ActorID: me, Tick: b.now, Payload: EventPayload{Target: id}}, &e)
		b.Entities[id] = e
		line := b.brokeLine(&before, me, id)
		if line == "" {
			t.Fatal(bz.Kind)
		}
		if err := b.validCondition(id, e); err != nil {
			t.Fatal(err)
		}
		if b.Entities[bz.Worker].Breakages[id].By != me {
			laughed++
			continue
		}
		minded++
		fond, half := b.Entities[bz.Worker].Affection[me], b.Entities[bz.Worker].HalfWarm[me]
		actor := b.Entities[me]
		b.mended(Event{Kind: thingMended, ActorID: me, Tick: b.now, Payload: EventPayload{Target: id}}, &actor)
		b.Entities[me] = actor
		if after := b.Entities[bz.Worker].Affection[me]; after <= fond && b.Entities[bz.Worker].HalfWarm[me] == half || b.Entities[bz.Worker].Breakages != nil {
			t.Error("not put right", fond, after)
		}
	}
	t.Log("minded", minded, "laughed", laughed)
	if minded == 0 || laughed == 0 {
		t.Error("everybody the same")
	}

	lists, err := ComposeContent([]Pack{{Ref: PackRef{"deep", 1}, Materials: &ListEdit[Material]{Mode: ListAdd, Entries: []Material{{ID: "slop-glass", Name: "slop glass", Family: slopFamily, Density: 2, Brittle: true, Harms: map[string]int{harmDrop: 5}, Looks: []string{"slop glass"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	b = townWith(t, 7, TownVillage, 0, -1, lists).town
	for _, m := range []string{"china", "slop-glass"} {
		id := thingFor(b, me, "mug", m, 0)
		e := b.Entities[id]
		e.Condition = conditionBroken
		b.afterDrop(Event{ActorID: me, Tick: 1, Payload: EventPayload{Target: id}}, &e)
		if e.Gone != (m == "china") {
			t.Error(m, "gone", e.Gone)
		}
	}
}

// A cup dropped and picked up, turn after turn, breaks and says so, and the
// town saves and loads with the pieces in it.
func TestDroppingACupInPlay(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownVillage, 0, -1, nil)
	me := c.town.playerID()
	c.clock.tick = tickAt(3, 11*60)
	c.town.now = c.clock.tick
	bz := &c.town.Businesses[0]
	freeAt(c.town, me, c.town.counterOf(bz))
	e := c.town.Entities[me]
	e.Coordination = 3
	c.town.Entities[me] = e
	id := thingFor(c.town, me, "mug", "china", 0)
	for turn := range 60 {
		r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("drop", turn), ActionDrop, ActionArgs{Target: id}))
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if c.town.Entities[id].Condition == conditionBroken {
			t.Log(turn, r.Message)
			if !strings.Contains(r.Message, "breaks") || !restores(t, c.town, c) {
				t.Error(r.Message, c.town.Validate())
			}
			if look := c.town.conditionLook(id); look != "It's broken." {
				t.Error(look)
			}
			return
		}
		thing := c.town.Entities[id]
		thing.Placement = Placement{HolderID: me}
		c.town.Entities[id] = thing
		c.clock.tick++
	}
	t.Error("never broke")
}

// Every kind of thing's craft is a skill in the list, so it can be learned.
func TestEveryCraftIsASkill(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownVillage, 0, -1, nil).town
	for _, k := range thingKinds {
		if k.Craft != "" && b.Rules.Skills[craftSkill(k.Craft)].Subject == "" {
			t.Error(k.ID, "is made by", k.Craft, "which isn't a skill")
		}
		if k.Craft != "" && len(mendersOf[k.Craft]) == 0 {
			t.Error("nobody mends", k.ID)
		}
	}
}
