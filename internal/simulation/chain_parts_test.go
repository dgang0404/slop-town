// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Each part of a chain moves along the crew every day, and nobody packs what
// they carry where there's anybody else to.
func TestChainPartsChangeHands(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	same, moved, both, parts := 0, 0, 0, map[string]map[string]bool{}
	last := map[string]string{}
	for day := int64(1); day <= 14; day++ {
		for _, c := range b.supplyChainsOn(day) {
			if len(c.customer.Helpers) == 0 || b.isWorkplace(c.customer) {
				continue
			}
			to := c.customer.FloorID
			if was := last[to]; was != "" {
				if was == c.carrying() {
					same++
				} else {
					moved++
				}
			}
			last[to] = c.carrying()
			packer := b.packerOf(c, day)
			if packer == c.carrying() {
				both++
			}
			for who, part := range map[string]string{c.carrying(): partCarry, packer: partPack, b.putterOf(c, day): partPutOut} {
				if parts[who] == nil {
					parts[who] = map[string]bool{}
				}
				parts[who][part] = true
			}
		}
	}
	varied := 0
	for who, p := range parts {
		if bz := b.workplaceOf(who); bz != nil && bz.Worker == who {
			delete(parts, who) // The keeper only fills in.
		} else if len(p) > 1 {
			varied++
		}
	}
	t.Log("same carrier two days running", same, "of", same+moved, "packed and carried by one", both, "people with more than one part", varied, "of", len(parts))
	if moved < same || both > 0 || varied*3 < len(parts)*2 {
		t.Fatal("the parts don't change hands")
	}
}

// The player has their own parts, by the same rota: they're listed, can be
// done, and are nobody's trouble when they're left.
func TestThePlayersPartOfAChain(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	n := 0
	for i, j := range b.Postings {
		if bz := b.businessOn(j.Floor); bz != nil && !b.isWorkplace(bz) && len(bz.Helpers) > 0 && slices.ContainsFunc(b.supplyChainsOn(1), func(c supplyChain) bool { return c.supplier.floor == j.Floor }) {
			n = i + 1
			break
		}
	}
	if n == 0 {
		t.Fatal("no job on a chain")
	}
	if err := b.startJob(n); err != nil {
		t.Fatal(err)
	}
	place := b.Postings[n-1].Floor
	got := map[string]bool{}
	for day := int64(1); day <= 12; day++ {
		b.now = tickAt(day, openingMinute+180)
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.counterOf(b.businessOn(place))} })
		list := b.chainPartsOf(player, day)
		if len(list) > partsMost {
			t.Fatal("too many parts", list)
		}
		for _, p := range list {
			got[p.Part] = true
			if p.Part != partPack || !p.Ready || !b.onShiftHere(player) {
				continue
			}
			effect, no := b.planChainPart(player, b.Entities[player], partPack)
			if no != nil {
				t.Fatal(no)
			}
			b.chainPartKept(Event{Kind: effect.kind, ActorID: player, Tick: b.now, Payload: effect.payload})
			if turn := b.chainTurn(effect.payload.Target, day); turn.PackedBy != player || turn.Packed == 0 {
				t.Fatal(turn)
			}
			if again := b.chainPartsOf(player, day); !slices.ContainsFunc(again, func(q ChainPart) bool { return q.To == effect.payload.Target && q.Done }) {
				t.Fatal("not marked done", again)
			}
		}
	}
	t.Log(got)
	if !got[partPack] || !got[partCarry] {
		t.Fatal("the player's parts don't change", got)
	}
	if !restores(t, b, c) {
		t.Fatal("the save lost it")
	}
}

// A shift offers a few things to pick from, one game across all jobs.
func TestAShiftToPickFrom(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	for i, j := range b.Postings {
		if bz := b.businessOn(j.Floor); j.Duty.Kind == "making" && bz != nil && !b.isWorkplace(bz) && len(bz.Helpers) > 0 {
			if err := b.startJob(i + 1); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	j := b.Entities[player].Contract
	z := b.businessOn(j.Floor)
	for day := int64(1); day < 8; day++ {
		b.now = tickAt(day, 0)
		if _, _, start, _, ok := b.workShiftOf(player); ok && !b.offWork(player, day) {
			b.now = tickAt(day, start+60)
			break
		}
	}
	for _, task := range b.PlaceWork[z.Kind] {
		if spot, ok := b.taskSpot(z, task); ok && task.Duty.Action == j.Duty.Action {
			withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: spot} })
		}
	}
	// Planning never spends a minute. Rejoining picks up the current effort.
	scene := Scene{Observation: Observation{ObserverID: player}, tick: b.now - 1}
	parts := b.WorkParts(scene)
	if len(parts) == 0 {
		t.Fatal("missing shift")
	}
	saved := b.now
	defaults := b.WorkPaces(scene, ShiftEffort{})
	if _, due := b.ShiftDue(scene); !due || b.now != saved {
		t.Fatal("missing shift reminder or planning changed time")
	}
	for _, part := range parts {
		if part.Number == 0 {
			continue
		}
		var effort ShiftEffort
		effort[part.Number-1] = "hard"
		scene.tick = tickAt(townDay(saved), part.Start) - 1
		b.now = scene.tick + 1
		if b.WorkPaces(scene, ShiftEffort{}) != defaults || b.WorkPaces(scene, effort)[part.Number-1] != "hard" {
			t.Fatal("changed plan", part)
		}
		auto := b.blockWork(player, b.Entities[player], BlockSoFar{}, func(action ActionKind, args ActionArgs) (BlockStep, bool) {
			return BlockStep{Action: action, Args: args}, true
		})
		if defaults[part.Number-1] == "" || auto.Args.Stream != defaults.mode(part.Number) {
			t.Fatal("automatic pace", part, auto.Args.Stream, defaults)
		}
		remaining := b.WorkParts(scene)
		if len(remaining) == 0 || remaining[0] != part {
			t.Fatal("wrong part", part, remaining)
		}
		step := b.blockWork(player, b.Entities[player], BlockSoFar{Effort: effort}, func(action ActionKind, args ActionArgs) (BlockStep, bool) {
			return BlockStep{Action: action, Args: args}, true
		})
		if step.Action != ActionWork || step.Args.Stream != "hard" {
			t.Fatal(part, step)
		}
	}
	b.now = saved
	scene.tick = tickAt(townDay(saved), parts[len(parts)-1].End) - 1
	if _, due := b.ShiftDue(scene); due {
		t.Fatal("still due at payroll")
	}
	if step := b.NextInBlock(scene, BlockWork, BlockSoFar{Hurt: b.Entities[player].Hurt}); step.Action != ActionWait {
		t.Fatal("left before payroll", step)
	}
	scene.tick++
	if step := b.NextInBlock(scene, BlockWork, BlockSoFar{Hurt: b.Entities[player].Hurt}); !step.Over {
		t.Fatal("worked past payroll", step)
	}
	list := func() (says string, games int) {
		scene := Scene{Observation: Observation{ObserverID: player}, tick: b.now}
		for _, item := range b.ShiftItems(scene) {
			says += item.Say + " [" + item.Command + "]\n"
			if item.Command == "work game" {
				games++
			}
		}
		return says, games
	}
	says, games := list()
	t.Log("\n" + says)
	if games != 1 || !strings.Contains(says, "work until something happens") {
		t.Fatal("not much of a shift")
	}
	view := Observation{ObserverID: player}
	first, fail := b.doWork(b.Entities[player], view, ActionArgs{Stream: "game"})
	if fail != nil || first.entity.Choice.Game == nil {
		t.Fatal("no daily board", fail)
	}
	if first.entity.Choice.Task != j.Duty.Action {
		t.Fatal("game changed the job")
	}
	handed, fail := b.doWork(first.entity, view, ActionArgs{Stream: "auto"})
	if fail != nil || handed.entity.Choice.Game != nil || handed.entity.WorkTask != j.Duty.Action {
		t.Fatal("delegation lost the duty", fail)
	}
	if _, fail = b.doWork(handed.entity, view, ActionArgs{Stream: "game"}); fail == nil {
		t.Fatal("typed command offered another game")
	}
	b.Entities[player] = handed.entity
	if _, games := list(); games != 0 {
		t.Fatal("a second game")
	}
}

// The shop's own helper goes for a delivery, brings it back, and it's taken
// in and put out.
func TestAShopFetchesItsDelivery(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	fetching := map[string]string{}
	for minute := range 11 * 60 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("p-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		for _, d := range c.town.Deliveries {
			if to := c.town.businessOn(d.To); to != nil && d.Helper != "" && slices.Contains(to.Helpers, d.Helper) {
				fetching[d.To] = d.Helper
			}
		}
	}
	b, came := c.town, 0
	for to, who := range fetching {
		turn := b.ChainTurns[to]
		t.Logf("%s fetched for the %s: %+v", b.Entities[who].Name, b.businessOn(to).Kind, turn)
		if turn.In && turn.Packed != 0 {
			came++
		}
	}
	if came == 0 {
		t.Fatal("nothing was fetched")
	}
	if !restores(t, b, c) {
		t.Fatal("the save lost it", b.Validate())
	}
}

// A shop's own hand fetches only what they can lift. What's too much for them
// waits, free for whoever else can take it.
func TestFetchingWhatTheyCanLift(t *testing.T) {
	t.Parallel()
	for _, strong := range []bool{true, false} {
		b := townWith(t, 42, TownLarge, 0, -1, nil).town
		var c supplyChain
		day := int64(0)
		for d := int64(1); d < 14 && day == 0; d++ {
			for _, x := range b.supplyChainsOn(d) {
				if x.collector != "" && b.townsperson(x.collector) && len(x.supplier.carriers) > 0 {
					c, day = x, d
					break
				}
			}
		}
		if day == 0 {
			t.Fatal("nobody ever fetches")
		}
		b.now = tickAt(day, c.expected)
		withTraits(b, c.collector, func(e *SpatialEntity) {
			e.Placement, e.Strength = Placement{Cell: b.counterOf(c.customer)}, 1
			e.Asleep = false
			if strong {
				e.Strength = maxStat
			}
		})
		if !strong { // With their hands full already.
			b.Entities["town/test-stone"] = SpatialEntity{Kind: Item, Name: "block of stone", Portable: true, Placement: Placement{HolderID: c.collector}}
		}
		from := b.businessOn(c.supplier.floor)
		if from == nil {
			t.Skip("from the workplace")
		}
		withTraits(b, c.supplier.carriers[0], func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: b.counterOf(from)}, false })
		if !b.sendCollector(c, "town/test-goods", b.now, c.expected, day) {
			t.Fatal("not put by for them")
		}
		d := b.Deliveries[len(b.Deliveries)-1]
		fits := b.canCarryThing(c.collector, d.Item, b.Entities[d.Item], false) == nil
		t.Log(c.goods, b.weightOf(d.Item, b.Entities[d.Item]), "strong", strong, "fits", fits, "helper", d.Helper)
		if !d.Waiting || (d.Helper == c.collector) != fits || !strong && fits {
			t.Fatal("sent for what they can't lift", d)
		}
	}
}
