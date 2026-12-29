// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

const ActionWildlife ActionKind = "wildlife"

var wildlifeIDs = append([]string{"wild-kinds", "wild-rarity", "wild-inside", "wild-miss", "wild-quiet"}, wildKindIDs()...)

// wildKinds are every animal a town's streets can have (wildlife.sql); a
// town has a few of them, the rare ones seldom.
var wildKinds = strings.Fields(`sparrow squirrel fox pigeon blackbird robin starling magpie crow gull mouse rabbit
	hedgehog wren thrush jackdaw duck bat frog owl badger heron woodpecker kingfisher hare weasel toad swift`)

// How many kinds of animal live about a town's streets.
var wildKindsInTown = seededNumber{"wild kinds", 4, 9}

// wildKindIDs are each kind's round and its word lists.
func wildKindIDs() []string {
	var ids []string
	for _, kind := range wildKinds {
		ids = append(ids, "wild-"+kind)
		for _, list := range []string{"sound", "next", "leaves", "haunt"} {
			ids = append(ids, wordListPrefix+"wild_"+list+"_"+kind)
		}
	}
	return ids
}

type wildRoutine struct {
	kind           string
	active, stages []string
}

// wildResidentsAt are the animals about this floor: the town's, or out on
// the trail more kinds of them, and the rare ones less rare (hiking.go).
func (b *Town) wildResidentsAt(floor string) []wildRoutine {
	if b.Trail != nil && floor == b.Trail.FloorID {
		return b.wildPick("wild/trail/pick/", b.number(wildKindsOnTrail), 1)
	}
	return b.wildResidents()
}

// How many kinds of animal live along the trail.
var wildKindsOnTrail = seededNumber{"wild kinds on trail", 10, 16}

// Draw the town's species before checking the time, so the inhabitants
// don't change when night falls. No observation advances their rounds.
func (b *Town) wildResidents() []wildRoutine {
	return b.wildPick("wild/pick/", b.number(wildKindsInTown), 0)
}

// wildPick draws count of the setting's animals by rarity, each rarer one
// counted as commoner by wilder steps.
func (b *Town) wildPick(stream string, count, wilder int) []wildRoutine {
	var animals []wildRoutine
	for _, kind := range strings.Fields(b.phraseBody("wild-kinds", "")) {
		row := strings.Split(b.phraseBody("wild-"+kind, ""), "|")
		if len(row) < 3 || row[0] != "all" && !slices.Contains(strings.Fields(row[0]), b.Setting) {
			continue
		}
		animals = append(animals, wildRoutine{kind, strings.Split(row[1], ","), row[2:]})
	}
	if len(animals) == 0 {
		return nil
	}
	count = min(len(animals), count)
	rarity := map[string]string{} // Rare finds (owner, 22 December 2026): a rare animal lives in few towns.
	for _, pair := range strings.Fields(b.phraseBody("wild-rarity", "")) {
		if kind, r, ok := strings.Cut(pair, ":"); ok {
			rarity[kind] = r
		}
	}
	tiers := []string{rarityCommon, rarityUncommon, rarityRare, rarityVeryRare}
	weight := func(kind string) uint64 {
		tier := slices.Index(tiers, rarity[kind])
		if tier < 0 {
			tier = 0
		}
		return rarityWeight[tiers[max(0, tier-wilder)]]
	}
	for i := range count {
		var total uint64
		for _, a := range animals[i:] {
			total += weight(a.kind)
		}
		at, j := seededSample(b.Seed, stream+animals[i].kind, 0)%total, i
		for ; j < len(animals)-1 && at >= weight(animals[j].kind); j++ {
			at -= weight(animals[j].kind)
		}
		animals[i], animals[j] = animals[j], animals[i]
	}
	return animals[:count]
}

// A street has its own local animals. Two people there at the same
// minute can see the same behaviour even if one of them misses it.
func (b *Town) wildStage(a wildRoutine, street string, tick int64) string {
	if !slices.Contains(a.active, b.timeOfDay(tick)) {
		return ""
	}
	key := street + "/" + a.kind
	span := b.minutesOf(key, seededNumber{"animal pauses", 2, 7})
	phase := b.rangeFor("wild/phase/"+key, 0, len(a.stages)-1)
	line := a.stages[(int(tick/span)+phase)%len(a.stages)]
	if line == "-" {
		return ""
	}
	return line
}

func (b *Town) canWatchWildlife(id string) bool {
	return b.MinuteClock && b.outdoors(b.Entities[id].Placement.Cell) && b.Phrases["wild-kinds"] != ""
}

func (b *Town) watchWildlife(id string) (spatialEffect, *actionFailure) {
	if !b.canWatchWildlife(id) {
		return spatialEffect{}, b.actionUnavailable("wild-inside", "Go outside to look for wildlife.")
	}
	e := b.Entities[id]
	if w := b.watching(id, b.now); w != nil {
		result := b.followWatch(id, &e, *w) // What it does next, or where it goes (wildlife_watch.go).
		result.entity = e
		return result, nil
	}
	return b.lookForWildlife(id, e, 0), nil
}

// lookForWildlife is a look about for a wild animal, with a modifier: less, when it's
// a search for anything at all (look_around.go).
func (b *Town) lookForWildlife(id string, e SpatialEntity, extra int) spatialEffect {
	e.Watch = nil
	heard := b.heardHere(id, b.now) // A sound to go after (wildlife_watch.go).
	e.Heard = nil
	result := spatialEffect{entityID: id, entity: e, kind: "wildlife_watched", message: b.phrase("wild-quiet", "")}
	floor := e.Placement.Cell.FloorID
	for _, a := range b.wildResidentsAt(floor) {
		if heard != nil && a.kind != heard.Kind {
			continue // Only after what they heard.
		}
		line := b.wildStage(a, e.Placement.Cell.FloorID, b.now)
		if line == "" && heard != nil {
			line = b.wildFound(a, id) // Heard, then found where it's keeping out of sight (wildlife_watch.go).
		}
		if line == "" {
			continue
		}
		knows := e.knowsHaunt(floor, a.kind)
		help := 0
		if knows {
			help = wildHauntHelp // They know where to look.
		}

		if heard == nil && !b.check("wild/notice/"+id+"/"+a.kind, uint64(b.now), b.numberOf(a.kind, seededNumber{"wild caution", 9, 16}), b.eye(id), modifier(e.Curious), b.BodyModifier(id, b.now), help, extra) {
			result.message = b.phrase("wild-miss", "")
			continue
		}
		result.kind = "wildlife_seen"
		result.payload.Body = a.kind
		result.message = line
		if heard != nil {
			result.message = b.fillPhrase("wild-tracked", "You follow the sound. It's {a} {kind}.", map[string]string{"kind": a.kind, "a": indefinite(a.kind)}) + " " + line
		}
		if knows {
			result.message += " " + b.fillPhrase("wild-back", "It's by {haunt} again, where it lives.", map[string]string{"haunt": b.wildHaunt(floor, a.kind)})
		}
		spot := b.wildSpot(id, e.Placement.Cell, a.kind)
		e.Watch = &WildWatch{Kind: a.kind, Floor: floor, At: b.now, Spot: &spot} // Look again to follow it (wildlife_watch.go).
		result.entity = e
		break
	}
	return result
}

func (b *Town) stopsForWildlife(id string, e SpatialEntity, tick int64) bool {
	if (b.watching(id, tick) != nil || b.heardHere(id, tick) != nil) && b.canWatchWildlife(id) && !b.residentBusy(id, tick) {
		return true // Following the animal they're watching, or a sound they heard (wildlife_watch.go).
	}
	if !b.canWatchWildlife(id) || seededSample(b.Seed, "wild/when/"+id, uint64(tick))%uint64(b.numberOf(id, seededNumber{"wild stroll", 6, 18})) != 0 ||
		b.onShift(id) || b.grieving(id) || b.residentBusy(id, tick) || b.gameOf(id) != "" || e.needsToilet(tick) || b.exhausted(e) {
		return false
	}
	return b.check("wild/curious/"+id, uint64(tick), b.numberOf(id, seededNumber{"wild interest", 9, 16}), modifier(e.Curious), b.BodyModifier(id, tick))
}

// wildlifeAction is how someone who stops for wildlife goes about it: to
// what they're watching or heard; otherwise some stop and listen first, by
// their own seeded habit, more often the careful than the curious.
func (b *Town) wildlifeAction(id string, e SpatialEntity, tick int64) Proposal {
	if b.watching(id, tick) != nil || b.heardHere(id, tick) != nil {
		return Proposal{Action: ActionWildlife}
	}
	odds := b.numberOf(id, seededNumber{"wild listen", 2, 5})
	if e.Careful > e.Curious {
		odds--
	}
	if seededSample(b.Seed, "wild/listen/"+id, uint64(tick))%uint64(max(odds, 1)) == 0 {
		return Proposal{Action: ActionListen}
	}
	return Proposal{Action: ActionWildlife}
}
