// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// A sighting lasts only at the same spot. A catch belongs to its finder
// until they decide what to do with it.
type BugCatch struct {
	Seen       string
	At         CellPosition
	Until      int64
	Caught     string
	InJar      bool
	Collection []string
}

var catchIDs = []string{"observed-bug-catch", "bug-caught", "bug-escaped", "bug-released", "bug-held", "bug-saved", "bug-collection", "bug-gone", "bug-witness-look", "bug-witness-catch", "bug-witness-release", "bug-witness-hold"}

// SightBugCatch is seeing someone catch a bug: news worth telling (owner,
// 22 December 2026: "seeing someone do a hobby or get a bug at least";
// worth_telling.go).
const SightBugCatch ActionKind = "caught_bug"

func bugTool(name string) bool { return name == "bug net" || name == "bug jar" }
func (b *Town) bugKit(id string) (net, jar bool) {
	for _, item := range b.Entities {
		if item.Gone || item.Placement.HolderID != id || item.Kind != Item {
			continue
		}
		net = net || item.wareName() == "bug net"
		jar = jar || item.wareName() == "bug jar"
	}
	return
}

func (b *Town) bugChoices(id string) []string {
	e := b.Entities[id]
	c := e.Collecting
	if c == nil {
		return nil
	}
	var options []string
	home := b.homeOf(id) != nil && b.homeAt(e.Placement.Cell) == b.homeOf(id)
	if c.Caught != "" {
		options = append(options, "let go")
		if !c.InJar {
			if _, jar := b.bugKit(id); jar {
				options = append(options, "keep for a while")
			}
		}
		if home && !slices.Contains(c.Collection, c.Caught) {
			options = append(options, "keep for good")
		}
	} else if c.Seen != "" && c.At == e.Placement.Cell && b.now <= c.Until {
		if net, jar := b.bugKit(id); net || jar {
			options = append(options, "catch")
		}
	}
	if home && len(c.Collection) > 0 {
		options = append(options, "collection")
	}
	return options
}

func (b *Town) bugAction(id, move string) (spatialEffect, *actionFailure) {
	if !slices.Contains(b.bugChoices(id), move) {
		return spatialEffect{}, b.actionUnavailable("bug-gone", "You can’t do that with a bug just now.")
	}
	e := b.Entities[id]
	c := *e.Collecting
	e.Collecting = &c
	label := func(key string) string {
		for _, g := range b.Bugs {
			if g.ID == key {
				if g.Record != nil {
					return g.Name
				}
				return g.Detail + " " + g.Name
			}
		}
		return ""
	}
	vars := map[string]string{"bug": label(c.Caught)}
	key := ""
	switch move {
	case "catch":
		vars["bug"] = label(c.Seen)
		key = "bug-escaped"
		if b.check("bugs/catch/"+id, uint64(b.now), b.numberOf(id, seededNumber{"bug catch", 10, 16}), modifier(e.Coordination), e.BugSkill/2, b.BodyModifier(id, b.now)) {
			key = "bug-caught"
			c.Caught = c.Seen
		}
		c.Seen = ""
	case "let go":
		// It lingers where it was let go a little, as a bug just found does, so the map shows it (sightings.go).
		c.Seen, c.At, c.Until = c.Caught, e.Placement.Cell, b.now+b.minutesOf(id, seededNumber{"bug lingers", 1, 4})
		c.Caught, c.InJar = "", false
		key = "bug-released"
	case "keep for a while":
		c.InJar = true
		key = "bug-held"
	case "keep for good":
		c.Collection = append(slices.Clip(c.Collection), c.Caught)
		c.Caught, c.InJar = "", false
		key = "bug-saved"
	case "collection":
		var list []string
		for _, g := range c.Collection {
			entry := indefinite(label(g)) + " " + label(g)
			for _, bug := range b.Bugs {
				if bug.ID == g && bug.Record != nil {
					entry = b.speciesName(bug.Record)
					if bug.Record.Common != "" {
						entry += " (" + bug.Record.Scientific + ")"
					}
					break
				}
			}
			list = append(list, entry)
		}
		vars["list"] = strings.Join(list, ", ")
		key = "bug-collection"
	}
	return spatialEffect{entityID: id, entity: e, kind: "bug_handled", payload: EventPayload{Body: key}, message: b.fillPhrase(key, "", vars)}, nil
}

func (b *Town) bugDecision(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	c := e.Collecting
	// A collector on a walk may stop by a planter or a wall too.
	at := e.Placement.Cell
	street := b.inPlace(at, b.StreetID) || b.sideStreetOn(at.FloorID) != nil
	if (c == nil && !street) || b.bugFeeling(id) != bugsLoved || b.onShift(id) || b.gameOf(id) != "" || b.residentBusy(id, tick) || b.grieving(id) || e.needsToilet(tick) {
		return spatialEffect{}, false
	}
	options := b.bugChoices(id)
	do := func(move string) (spatialEffect, bool) {
		return act(Proposal{Action: ActionBugs, Args: ActionArgs{Body: move}}), true
	}
	if slices.Contains(options, "catch") {
		return do("catch")
	}
	if c == nil || c.Caught == "" {
		if street && !b.onField(id) && e.SmallTalkWith == "" && seededSample(b.Seed, "bugs/walk/"+id, uint64(tick))%uint64(b.numberOf(id, bugLookChanceIn)) == 0 {
			if net, jar := b.bugKit(id); net || jar {
				return do("")
			}
		}
		return spatialEffect{}, false
	}
	if c.Caught != "" {
		if slices.Contains(options, "keep for good") && b.check("bugs/keep/"+id, uint64(tick), b.rangeFor("bugs/keep/"+id, 8, 15), modifier(e.Curious)) {
			return do("keep for good")
		}
		if slices.Contains(options, "keep for a while") {
			return do("keep for a while")
		}
		if !c.InJar || slices.Contains(options, "keep for good") || tick > c.Until+b.minutesOf(id, seededNumber{"bug hold", minutesPerDay, 2 * minutesPerDay}) {
			return do("let go")
		}
	}
	return spatialEffect{}, false
}

func (b *Town) bugWitness(id string, event Event) string {
	if event.ActorID == id || !b.Entities[id].aware() {
		return ""
	}
	key := ""
	switch event.Kind {
	case "bugs_looked":
		key = "bug-witness-look"
	case "bug_handled":
		switch event.Payload.Body {
		case "bug-escaped", "bug-caught":
			key = "bug-witness-catch"
		case "bug-released":
			key = "bug-witness-release"
		case "bug-held":
			key = "bug-witness-hold"
		}
	}
	if key == "" {
		return ""
	}
	view, err := b.sightOf(event.Scope, id)
	if err != nil || !view.hasTarget(event.ActorID) {
		return ""
	}
	return b.phrase(key, "")
}

// A keen collector can make a trip for equipment. The counter can still
// close or sell out on their way there.
func (b *Town) bugErrand(id string, tick int64) string {
	if !b.hasMoney() || len(b.Bugs) == 0 || b.bugFeeling(id) != bugsLoved {
		return ""
	}
	e := b.Entities[id]
	day := townDay(tick)
	if !b.check("bugs/errand/"+id, uint64(day), b.numberOf(id, seededNumber{"bug errand", 8, 14}), modifier(e.Curious), b.BodyModifier(id, tick)) {
		return ""
	}
	if net, jar := b.bugKit(id); net || jar {
		return ""
	}
	var shops []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) || !b.shopOpen(bz, tick) || b.employedAt(bz, id) || b.barred(id, bz, tick) {
			continue
		}
		if len(b.stockOf(bz)["bug jar"]) > 0 && e.Money-b.priceFor(id, bz, "bug jar", day) >= b.minutesOf(id, shopperKeeps) {
			shops = append(shops, bz.FloorID)
		}
	}
	if len(shops) == 0 {
		return ""
	}
	return shops[seededSample(b.Seed, "bugs/shop/"+id, uint64(day))%uint64(len(shops))]
}
