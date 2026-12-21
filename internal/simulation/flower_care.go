// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var flowerCareIDs = []string{"flower-water", "flower-dry", "flower-fade"}

// Keep the same deadline through gifts, drops and saves. Only the first
// watering extends it. A pressed flower no longer has a deadline.
func (b *Town) cutFlower(item SpatialEntity, key string, tick int64) SpatialEntity {
	if kind := b.flowerKind(item.Name); kind != "" && kind != "fern" && b.Phrases["flower-water"] != "" {
		item.FadeAt = tick + minutesPerDay*b.minutesOf(key, seededNumber{"cut flowers", 1, 3})
	}
	return item
}

func (b *Town) preserveFlowers(id, key string) (spatialEffect, bool) {
	item := b.Entities[key]
	if item.FadeAt == 0 || item.InWater || !b.check("flower/keep/"+key+"/"+id, uint64(townDay(b.now)), b.rangeFor("flower/care/"+id, 8, 15), modifier(b.Entities[id].Careful), b.BodyModifier(id, b.now)) {
		return spatialEffect{}, false
	}
	move := "water"
	if b.flowerTaste(id, b.flowerKind(item.Name)) > 0 && b.check("flower/press/"+id, uint64(townDay(b.now)), b.rangeFor("flower/press/"+key, 7, 14), modifier(b.Entities[id].Curious)) {
		move = "dry"
	}
	effect, fail := b.arrangeFlowers(id, move+" "+item.Name)
	return effect, fail == nil
}
