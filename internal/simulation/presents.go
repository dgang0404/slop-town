// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A present (owner, 27 December 2026; docs/plans/town-calendar.md,
// "Birthdays"): something handed over as a gift, with "I have something for
// you", where giving is only handing over. It's between people who know each
// other, and pleases once a day. On their birthday it pleases more, and
// whoever gave it is easier company for a week: a little more charm. Anyone
// can, townsfolk too, who remember the birthdays they've been told or don't.

// ActionGift hands a carried thing to somebody as a present: the thing is the
// target, or nothing for the only thing carried, and they're the container.
const ActionGift ActionKind = "gift"

// Seeded: it draws its own (seeded_number.go).
var glowOf = seededNumber{"birthday glow", 1, 2} // How much more charm someone has for a week, having given a birthday present.

var presentIDs = []string{"words-present_given", "words-present_birthday", "present-glow", "present-made", "present-birthday-received", "present-which", "fail-present-none", "fail-present-stranger", "fail-present-again"}

// birthdayToday reports whether it's somebody's birthday.
func (b *Town) birthdayToday(id string, tick int64) bool {
	d, ok := b.Birthday(id)
	today := b.dateAt(tick)
	return ok && today.Day == d.Day && today.Season == d.Season
}

// canGift reports whether someone could make a present of a thing they carry.
func (b *Town) canGift(id, item, to string) bool {
	it := b.Entities[item]
	return it.Kind == Item && it.Portable && !it.Gone && it.Placement.HolderID == id && b.Entities[to].aware() && id != to && b.knowsForTalk(id, to) && b.Entities[id].Bonds[to].GiftDay != townDay(b.now)
}

// planGift is giving somebody a present.
func (b *Town) planGift(id string, actor SpatialEntity, item, to string) (spatialEffect, *actionFailure) {
	name := b.theName(to)
	switch {
	case !b.knowsForTalk(id, to):
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-present-stranger", "You don't know "+name+" yet.", map[string]string{"name": name})
	case actor.Bonds[to].GiftDay == townDay(b.now):
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-present-again", "You've given "+name+" something today.", map[string]string{"name": name})
	}
	if item == "" { // "I have something for you", and not what.
		var have, names []string
		for _, key := range slices.Sorted(maps.Keys(b.Entities)) {
			if b.canGift(id, key, to) {
				have, names = append(have, key), append(names, b.Entities[key].Name)
			}
		}
		switch len(have) {
		case 0:
			return spatialEffect{}, b.actionUnavailable("fail-present-none", "You aren't carrying anything to give.")
		case 1:
			item = have[0]
		default:
			return spatialEffect{}, b.namedActionFail("action_unavailable", "present-which", "Which: the "+strings.Join(names, ", or the ")+"? Say gift, and the one you mean, to "+name+".", map[string]string{"things": strings.Join(names, ", or the "), "name": name})
		}
	}
	effect, no := b.give(id, actor, item, to)
	if no != nil || effect.kind != "item_given" || effect.payload.Body != "" || effect.payload.Errand != "" || effect.payload.Reward != "" {
		return effect, no // Flowers, and things they'd asked for, are taken in their own way.
	}
	effect.payload.Body = "gift"
	list := "present_given"
	if b.birthdayToday(to, b.now) {
		list = "present_birthday"
	}
	words := map[string]string{"name": name, "Name": capitalize(name), "item": b.Entities[item].Name}
	effect.message = fillVars(b.pickWord(list, id+"/"+to), words) + b.giveIceLine(id, to, b.Entities[item])
	if b.Entities[item].MadeBy == id {
		effect.message += " " + b.fillPhrase("present-made", "{Name} can tell that you made it.", words) // crafting_home.go
	}
	if list == "present_birthday" {
		effect.message += "\n" + b.phrase("present-glow", "You did that well, and it'll show on you all week.")
	}
	return effect, nil
}

// birthdayPresent is what a present does on somebody's birthday: they warm to
// whoever gave it once more, and the giver has a lift for a week.
func (b *Town) birthdayPresent(giver, to string, tick int64) {
	if !b.MinuteClock || !b.birthdayToday(to, tick) {
		return
	}
	b.warmTo(to, giver)
	e := b.Entities[giver]
	e.Glow, e.GlowUntil = b.numberOf(giver, glowOf), tick+weekLength*minutesPerDay
	b.gladden(giver, &e)
	b.Entities[giver] = e
}

// glow is the lift someone still has from giving a birthday present.
func (b *Town) glow(e SpatialEntity) int {
	if b.now >= e.GlowUntil {
		return 0
	}
	return e.Glow
}

func (b *Town) validGlow(id string, e SpatialEntity) error {
	if e.Glow == 0 && e.GlowUntil == 0 {
		return nil
	}
	if e.Kind != Actor || e.Glow < glowOf.least || e.Glow > glowOf.most || e.GlowUntil <= 0 {
		return fmt.Errorf("invalid glow for %q", id)
	}
	return nil
}

// birthdayToMind is whoever a townsperson likes whose birthday it is, if they
// know and remember it.
func (b *Town) birthdayToMind(id string, tick int64) string {
	e, day := b.Entities[id], townDay(tick)
	for _, other := range b.sortedActors() {
		bond := e.Bonds[other]
		if other == id || e.Affection[other] < likedLevel || !bond.KnowsBirthday && !b.isFamily(id, other) || b.Entities[other].Dead || !b.knowsForTalk(id, other) || bond.GiftDay == day || !b.birthdayToday(other, tick) {
			continue
		}
		if b.check("gift/birthday/"+id+"/"+other, uint64(day), b.rangeFor("gift/remembers/"+id, 6, 13), modifier(e.Warm), modifier(e.Careful), modifier(e.Affection[other])) {
			return other
		}
	}
	return ""
}
