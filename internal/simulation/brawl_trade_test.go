// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// tradeTown is a town with both packs.
func tradeTown(t *testing.T) *Town {
	t.Helper()
	pack := *brawlPack(t)
	pack.Themes = append(slices.Clone(pack.Themes), ThemeCloseCompany)
	slices.Sort(pack.Themes)
	pack.Rules = drinkRules()
	return townWith(t, 7, TownLarge, 0, -1, &pack).town
}

func does(t *testing.T, b *Town, id string, action ActionKind, target string) string {
	t.Helper()
	effect, failure := b.resolveSpatial(id, Proposal{Scope: Scope{"town", "main"}, Action: action, Args: ActionArgs{Target: target}})
	if failure != nil {
		return failure.message
	}
	b.Entities[effect.entityID] = effect.entity
	b.traded(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload})
	t.Log(effect.message)
	return ""
}

func beside(b *Town, id, other string) {
	for _, who := range []string{id, other} {
		withTraits(b, who, func(e *SpatialEntity) {
			e.Asleep, e.Hurt, e.BusyWith, e.Placement = false, 0, "", Placement{Cell: b.Entities[other].Placement.Cell}
		})
	}
}

func moneyAbout(b *Town) (total int64) {
	for _, e := range b.Entities {
		total += e.Money
	}
	for _, g := range b.Gangs {
		total += g.Pot
	}
	return total
}

// The trade needs both packs.
func TestTheTradeNeedsBothPacks(t *testing.T) {
	t.Parallel()
	if townWith(t, 7, TownTown, 0, -1, brawlPack(t)).town.Trade != nil {
		t.Error("a trade with the brawler's pack alone")
	}
	if townWith(t, 7, TownTown, 0, -1, closePack(drinkRules())).town.Trade != nil {
		t.Error("a trade with the grown-up pack alone")
	}
}

// From the maker to the runner to the dealer to a buyer, and every packet and
// coin accounted for.
func TestTheTradesThreeLinks(t *testing.T) {
	t.Parallel()
	b := tradeTown(t)
	if b.Trade == nil {
		t.Fatal("no trade")
	}
	b.now = tickAt(3, 12*60)
	maker, dealer, player := b.Trade.Makers[0], b.Trade.Dealers[0], b.playerID()
	if b.gangOf(maker) >= 0 || b.isOfficer(maker) || b.isChild(maker) || maker == dealer {
		t.Fatal("wrong maker", maker, dealer)
	}
	runner, ready := b.runner(3), b.Trade.Ready
	withTraits(b, dealer, func(e *SpatialEntity) { e.Money = 100000 })
	withTraits(b, player, func(e *SpatialEntity) { e.Money = 100000 })
	money := moneyAbout(b)
	beside(b, player, dealer)
	if why := does(t, b, player, "activity-powder", ""); why == "" {
		t.Error("a dose out of nowhere")
	}
	if why := does(t, b, player, ActionBuyQuiet, dealer); why == "" {
		t.Error("sold what they hadn't got")
	}
	beside(b, runner, maker)
	if why := does(t, b, runner, ActionFetch, maker); why != "" {
		t.Fatal(why)
	}
	n := b.Entities[runner].Packets
	if n == 0 || n+b.Trade.Ready != ready {
		t.Fatal("packets", n, b.Trade.Ready, ready)
	}
	beside(b, runner, dealer)
	if why := does(t, b, runner, ActionHandOver, dealer); why != "" {
		t.Fatal(why)
	}
	beside(b, player, dealer)
	if why := does(t, b, player, ActionBuyQuiet, dealer); why != "" {
		t.Fatal(why)
	}
	if b.Entities[player].Packets != 1 || b.Entities[dealer].Packets != n-1 || b.Entities[runner].Packets != 0 {
		t.Error("packets", b.Entities[player].Packets, b.Entities[dealer].Packets, n)
	}
	if got := moneyAbout(b); got != money {
		t.Error("money", got, money)
	}
	e := b.Entities[player]
	if b.tookDose(player, &e, "activity-powder", b.now); e.Packets != 0 || e.ReliefAt["dose-powder"] == 0 {
		t.Error("the dose didn't come out of the packet", e.Packets)
	}
	if err := b.validTrade(); err != nil {
		t.Error(err)
	}
}

// Down in a fight, a runner loses what they were carrying.
func TestARunnerRobbed(t *testing.T) {
	t.Parallel()
	b := tradeTown(t)
	b.now = tickAt(3, 12*60)
	runner, player := b.runner(3), b.playerID()
	beside(b, player, runner)
	withTraits(b, runner, func(e *SpatialEntity) { e.Packets, e.Money, e.Hurt = 7, 0, 100 })
	if !b.Entities[runner].down() {
		t.Skip("not down at 100 hurt")
	}
	effect, failure := b.resolveSpatial(player, Proposal{Scope: Scope{"town", "main"}, Action: ActionRob, Args: ActionArgs{Target: runner}})
	if failure != nil {
		t.Fatal(failure)
	}
	b.robbed(Event{Kind: effect.kind, ActorID: player, Tick: b.now, Payload: effect.payload})
	if b.Entities[player].Packets != 7 || b.Entities[runner].Packets != 0 {
		t.Error("the packets stayed put")
	}
}

// Asking the wrong person costs you with them.
func TestAskingOnTheQuiet(t *testing.T) {
	t.Parallel()
	b := tradeTown(t)
	b.now = tickAt(3, 12*60)
	player := b.playerID()
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.isChild(id) || b.knowsTrade(id) {
			continue
		}
		beside(b, player, id)
		if why := does(t, b, player, ActionBuyQuiet, id); why != "" {
			t.Fatal(why)
		}
		if why := does(t, b, player, ActionBuyQuiet, id); why == "" {
			t.Error("asked the same person twice")
		}
		return
	}
}

// Informing needs an officer beside you and something you know for certain.
func TestInformingOnTheTrade(t *testing.T) {
	t.Parallel()
	b := tradeTown(t)
	b.now = tickAt(3, 12*60)
	player, dealer := b.playerID(), b.Trade.Dealers[0]
	officer := staffOf(b.station())[0]
	beside(b, player, officer)
	if why := does(t, b, player, ActionInform, dealer); why == "" {
		t.Error("informed on a guess")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.KnowsInTrade = []string{dealer} })
	if why := does(t, b, player, ActionInform, b.Entities[dealer].Name); why != "" {
		t.Fatal(why)
	}
	if len(b.Callouts) == 0 || b.Callouts[0].Offender != dealer {
		t.Fatal("nobody went", b.Callouts)
	}
	withTraits(b, dealer, func(e *SpatialEntity) { e.Packets = 5 })
	b.takenAway(Event{Kind: "actor_arrested", ActorID: officer, Tick: b.now, Payload: EventPayload{Target: dealer, Destination: b.lockUp(), Delta: 60}})
	if e := b.Entities[dealer]; e.Packets != 0 || e.HeldUntil == 0 {
		t.Error("kept the packets in the cell", e.Packets, e.HeldUntil)
	}
}
