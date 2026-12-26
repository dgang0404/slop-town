// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Swaps (docs/plans/growing.md): at the allotments or in the greenhouse,
// two people who know each other and each have something they grew can swap,
// one bag for a different one, each their own growing. Nobody swaps with someone they distrust. It's
// a small kindness both ways, so both warm to the other.

var plotSwapOdds = seededNumber{"plot swaps", 8, 13} // How readily a townsperson there suggests a swap.

var swapPhraseIDs = []string{"plot-swap", "plot-swap-watch"}

// swap is one bag for another, with whom.
type swap struct{ mine, theirs, who string }

// swapsFor are the swaps someone could make where they stand, by the words
// that ask for each: "swap bag of leeks for bag of peas with Edgar Vega".
func (b *Town) swapsFor(id string) map[string]swap {
	if _, there := b.ownPlotAt(id); !there || b.isChild(id) {
		return nil
	}
	mine := b.showable(id)
	if len(mine) == 0 {
		return nil
	}
	out := map[string]swap{}
	for _, other := range b.sortedActors() {
		e := b.Entities[other]
		if other == id || !e.aware() || b.isChild(other) || !inReach(b.Entities[id].Placement.Cell, e.Placement.Cell) || !b.knowsForTalk(id, other) ||
			b.distrusts(other, id) || b.gameOf(other) != "" {
			continue
		}
		theirs := b.showable(other)
		for give, item := range mine {
			for get, back := range theirs {
				if give != get && mine[get] == "" && theirs[give] == "" { // Something each of them hasn't got.
					out[fmt.Sprintf("swap %s for %s with %s", give, get, b.theName(other))] = swap{item, back, other}
				}
			}
		}
	}
	return out
}

func (b *Town) swapOptions(id string) []string {
	var moves []string
	for move := range b.swapsFor(id) {
		moves = append(moves, move)
	}
	slices.Sort(moves)
	return moves
}

func (b *Town) swapAction(id, move string) spatialEffect {
	s := b.swapsFor(id)[move]
	return spatialEffect{kind: "plot_swapped", entityID: id, entity: b.Entities[id], payload: EventPayload{ItemID: s.mine, Target: s.theirs, HolderID: s.who},
		message: b.fillPhrase("plot-swap", "", map[string]string{"item": b.Entities[s.mine].Name, "other": b.Entities[s.theirs].Name, "who": b.theName(s.who)})}
}

// installSwap changes the two bags over.
func (b *Town) installSwap(event Event) error {
	p := event.Payload
	mine, theirs := b.Entities[p.ItemID], b.Entities[p.Target]
	if mine.Gone || theirs.Gone || p.HolderID == event.ActorID || mine.Placement.HolderID != event.ActorID || theirs.Placement.HolderID != p.HolderID {
		return fmt.Errorf("bad swap of %q for %q", p.ItemID, p.Target)
	}
	mine.Placement, theirs.Placement = theirs.Placement, mine.Placement
	b.Entities[p.ItemID], b.Entities[p.Target] = mine, theirs
	b.warmTo(event.ActorID, p.HolderID)
	b.warmTo(p.HolderID, event.ActorID)
	return nil
}

// suggestSwap has a townsperson there swap with another, by nature, once a
// day at most tried. They never take the player's things unasked.
func (b *Town) suggestSwap(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	swaps := b.swapsFor(id)
	for _, move := range b.swapOptions(id) {
		if swaps[move].who != b.playerID() && b.check("plot/swap/"+id, uint64(townDay(tick)), b.numberOf(id, plotSwapOdds), modifier(e.Outgoing), modifier(e.Warm)) {
			return act(Proposal{Action: ActionPlot, Args: ActionArgs{Body: move}}), true
		}
	}
	return spatialEffect{}, false
}

// swapWitness is a swap as someone near sees it.
func (b *Town) swapWitness(viewer string, e Event) string {
	if e.Kind != "plot_swapped" || viewer == e.ActorID {
		return ""
	}
	sight, err := b.sightOf(e.Scope, viewer)
	if err != nil || !sight.hasTarget(e.ActorID) {
		return ""
	}
	who := strings.TrimSpace(b.theName(e.ActorID))
	return b.fillPhrase("plot-swap-watch", "", map[string]string{"who": capitalize(who), "other": b.theName(e.Payload.HolderID), "item": b.Entities[e.Payload.ItemID].Name, "back": b.Entities[e.Payload.Target].Name})
}
