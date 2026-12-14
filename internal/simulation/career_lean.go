// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// A career's starting lean. Baking jobs already start a little higher, from
// the workplace catalog: that is why a baker's intellect and coordination
// sit above most people. Every other career draws on the stats the work
// uses, and the seed decides the extra. None, one point, or two. Someone
// already at 8 gains nothing more, and a baker does not get a second helping
// on top of the catalog's band.

func (b *Town) careerJob(id string) string {
	career := b.Career(id)
	const at = " at the "
	if i := strings.Index(career, at); i > 0 {
		return career[:i]
	}
	return ""
}

// careerLeans is which stats a job draws on. The bakery's own posts are
// absent on purpose: their starting band is the catalog's, in job_experience.
var careerLeans = map[string][]string{
	"tea maker":        {"charm"},
	"bookseller":       {"intellect"},
	"greengrocer":      {"strength"},
	"florist":          {"charm", "coordination"},
	"tailor":           {"coordination"},
	"shopkeeper":       {"charm"},
	"confectioner":     {"coordination", "intellect"},
	"cobbler":          {"coordination", "strength"},
	"barber":           {"charm", "coordination"},
	"librarian":        {"intellect"},
	"butcher":          {"strength"},
	"fishmonger":       {"strength"},
	"pharmacist":       {"intellect"},
	"postmaster":       {"perception"},
	"publican":         {"charm"},
	"haberdasher":      {"charm", "coordination"},
	"stationer":        {"intellect"},
	"watchmaker":       {"coordination", "intellect"},
	"jeweller":         {"coordination", "perception"},
	"potter":           {"coordination", "strength"},
	"blacksmith":       {"strength"},
	"carpenter":        {"strength", "coordination"},
	"schoolteacher":    {"intellect", "charm"},
	"doctor":           {"intellect", "perception"},
	"waiter":           {"charm"},
	"milliner":         {"coordination", "charm"},
	"teller":           {"intellect", "perception"},
	"newsagent":        {"charm"},
	"photographer":     {"perception", "coordination"},
	"curator":          {"intellect"},
	"locksmith":        {"coordination", "perception"},
	"printer":          {"coordination"},
	"brewer":           {"strength"},
	"optician":         {"perception", "intellect"},
	"vet":              {"intellect", "charm"},
	"pawnbroker":       {"intellect", "charm"},
	"upholsterer":      {"coordination", "strength"},
	"bookbinder":       {"coordination", "intellect"},
	"chandler":         {"strength"},
	"police constable": {"perception", "strength"},
	"sexton":           {"strength"},
	"apprentice":       {"strength", "coordination"},
	"shop assistant":   {"charm"},
	"cashier":          {"intellect", "charm"},
	"courier":          {"strength"},
	"pastry cook":      {"coordination"},
	"dishwasher":       {"strength"},
}

// leanStat adds the seed's extra for this career, or leaves the level as it
// was. The player's difficulty, a child, and a job the catalog already
// starts higher are left alone.
func (b *Town) leanStat(id, stat string, base int) int {
	if base == 0 || id == b.playerID() && !b.seedsPlayerStats() || b.experiencedAt(id, stat) || b.isChild(id) {
		return base
	}
	if !slices.Contains(careerLeans[b.careerJob(id)], stat) {
		return base
	}
	extra := int(seededSample(b.Seed, "lean/"+stat+"/"+id, 0) % 3) // 0, 1 or 2.
	if extra == 0 || base >= 8 {
		return base
	}
	got := base + extra
	if got > 8 {
		got = 8
	}
	return got
}
