// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A death hits each person differently (docs/plans/depth.md, the feelings
// audit, item 1). The owner: every emotion differs by person, by nature and
// the seed: how strongly, how long, how it shows, and whether it shows at
// all. Before deathHitsVersion everyone in the dead's home fell to the
// bottom of their mood and stayed in the next day, anyone who liked them
// fell two steps, and everyone else one (the calm none). From it, each
// person's fall is drawn from their way of grieving (grief.go), their
// nerves and the seed:
//   - At home with the dead: raw grief falls to the bottom; open and quiet
//     grief two to five steps; brisk grief one to three, and often goes out
//     the next day to keep busy.
//   - Someone who liked the dead: one to three steps.
//   - Anyone else: the calm aren't moved, the nervous are a step, and in
//     between the seed decides.
//
// And grief shows, while it weighs (low spirits or worse), in each person's
// own way: open grief in red eyes, quiet grief in a far-off look, brisk grief
// in a tired face kept busy, raw grief in a face set hard. Some people's
// grief doesn't show at all: careful people's more often. Nobody remembers
// seeing it; it's only how they look.
const deathHitsVersion = 109

func (b *Town) hasDeathHits() bool { return b.ContentVersion >= deathHitsVersion }

// deathSteps is how many steps the news of a death lowers someone's mood.
func (b *Town) deathSteps(id, victim string, atHome bool) int {
	e := b.Entities[id]
	nerves := 0
	switch {
	case e.Nerves >= focusedLevel:
		nerves = 1
	case e.Nerves > 0 && e.Nerves <= calmLevel:
		nerves = -1
	}
	draw := func(name string, n uint64) int {
		return int(seededSample(b.Seed, "death-hits/"+name+"/"+id+"/"+victim, 0) % n)
	}
	switch {
	case atHome:
		switch b.griefWay(id) {
		case griefRaw:
			return 2 * maxMood
		case griefBrisk:
			return min(max(1+draw("brisk", 2)+nerves, 1), 3)
		}
		return min(max(3+draw("close", 3)-1+nerves, 2), 5)
	case b.likes(id, victim):
		return min(max(2+draw("liked", 3)-1+nerves, 1), 3)
	case nerves < 0:
		return 0
	case nerves > 0:
		return 1
	}
	return draw("others", 2)
}

// griefFaces are how each way of grieving shows.
var griefFaces = map[string]string{
	griefOpen:  "'s eyes are red.",
	griefQuiet: " has a far-off look.",
	griefBrisk: " looks tired, and keeps busy.",
	griefRaw:   "'s face is set hard.",
}

// griefFace is how someone's grief shows to others now, or "".
func (b *Town) griefFace(id string) string {
	e := b.Entities[id]
	if !b.hasDeathHits() || e.Kind != Actor || e.Dead || !b.feelsLow(e) || b.mourns(id) == "" {
		return ""
	}
	if b.hidesGrief(id) {
		return ""
	}
	name := e.Name
	grief := griefFaces[b.griefWay(id)]
	fallback := "The " + name + grief
	return b.fillPhrase("scene-grief-face", fallback, map[string]string{"name": name, "grief": grief})
}

// hidesGrief reports whether someone's grief never shows on their face: one
// in five, and one in two of the careful.
func (b *Town) hidesGrief(id string) bool {
	hides := uint64(20) // In a hundred.
	if b.careful(id) {
		hides = 50
	}
	return seededSample(b.Seed, "death-hits/hides/"+id, 0)%100 < hides
}

// GriefWayOf is how someone grieves, and whether it shows on their face,
// for developer tools: "" before griefVersion.
func (b *Town) GriefWayOf(id string) (way string, shows bool) {
	if !b.hasGrief() || b.Entities[id].Kind != Actor {
		return "", false
	}
	return b.griefWay(id), !b.hasDeathHits() || !b.hidesGrief(id)
}
