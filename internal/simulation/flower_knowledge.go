// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

var flowerKnowledgeIDs = []string{"meaning-tulips", "meaning-fern", "meaning-rose", "meaning-heather", "flower-sale", "flower-seller"}

// An assistant on a break cannot answer for the counter or witness a sale.
func (b *Town) plantSeller(id, kind string) string {
	at := b.Entities[id].Placement.Cell
	bz := b.businessAt(at)
	if bz == nil || b.plantTrade(bz) != kind {
		return ""
	}
	for _, other := range staffOf(bz) {
		e := b.Entities[other]
		if other != id && b.plantDuty(bz, other, b.now) && inReach(at, e.Placement.Cell) && e.WalkWith == nil && b.gameOf(other) == "" && !b.grieving(other) {
			return other
		}
	}
	return ""
}

func (b *Town) rememberSale(bz *Business, buyer, name string, tick int64) {
	if b.plantTrade(bz) != "florist" {
		return
	}
	crop := b.flowerKind(name)
	if crop == "" {
		return
	}
	for _, id := range staffOf(bz) {
		e := b.Entities[id]
		if buyer == id || !b.plantDuty(bz, id, tick) || !inReach(e.Placement.Cell, b.Entities[buyer].Placement.Cell) || !b.recognizes(id, buyer) {
			continue
		}
		e.FlowerSales = maps.Clone(e.FlowerSales)
		if e.FlowerSales == nil {
			e.FlowerSales = map[string]string{}
		}
		e.FlowerSales[crop] = buyer
		b.Entities[id] = e
	}
}

func (b *Town) askFlower(id, crop string) (spatialEffect, *actionFailure) {
	seller := b.plantSeller(id, "florist")
	if seller == "" || !slices.Contains(b.flowers(), crop) || b.Phrases["meaning-"+crop] == "" {
		return spatialEffect{}, b.actionUnavailable("flower-busy", "This is a bad moment for flowers.")
	}
	meaning := b.phrase("meaning-"+crop, "“It depends who gives it.”")
	line := b.fillPhrase("flower-seller", "{who} says, {meaning}", map[string]string{"who": capitalize(b.theName(seller)), "meaning": meaning})
	if buyer := b.Entities[seller].FlowerSales[crop]; buyer != "" && buyer != id && b.recognizes(id, buyer) && b.check("flower/talk/"+seller+"/"+id+"/"+crop, uint64(townDay(b.now)), b.rangeFor("flower/discretion/"+seller, 9, 16), modifier(b.Entities[seller].Outgoing), -modifier(b.Entities[seller].Careful)) {
		line += " " + b.fillPhrase("flower-sale", "“I remember {buyer} buying some.”", map[string]string{"buyer": b.theName(buyer)})
	}
	return spatialEffect{entityID: id, entity: b.Entities[id], kind: "flower_explained", payload: EventPayload{Target: seller, Body: crop}, message: line}, nil
}

func (b *Town) plantDuty(bz *Business, id string, tick int64) bool {
	if !b.serves(bz, id, tick) {
		return false
	}
	here, _, _, on := b.shiftHere(id, tick)
	return on && here == bz
}
