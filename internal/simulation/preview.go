// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// A look at the town before you start (docs/plans/inner-life.md, step 10).
// The terminal's new-game screen asks the simulation for a short preview of
// what a seed made, in the narrator's words and without hidden numbers:
//   - the world: its era, genre and feel (setting.go);
//   - the town: its size, its street and its businesses;
//   - the town's own story: how its street began, how long its shops have
//     stood, and one thing from its past that still holds (setting.go);
//   - some of its people, as anyone in town would know them: their work,
//     and who they're married to or walking out with;
//   - the player's own situation: new in town (or, on easy, known), and the pull of their life
//     goal (goals.go), told as a feeling.
//
// Regenerating draws the next seed from this one (NextSeed), so a run of
// regenerations is the same every time from the same start. Whether the
// player may regenerate belongs to the terminal: from hard up they can't.
const (
	previewPeople = 3
)

// NextSeed is the seed a regenerated town is made with.
func NextSeed(seed int64) int64 {
	return int64(seededSample(seed, "regenerate", 0) >> 1)
}

// Preview describes what this town's seed made, before the story begins.
// In a sized town, (docs/plans/big-town.md, step 5) a town can be large,
// 150 to 200 people, or a city, 250 to 420. A big town's opening names its
// side streets and a few of its many businesses, not all of them; the rest
// are for walking around to find.
const (
	mostShopsNamed = 8 // The most businesses a town's opening names before it names only a few.
)

func (c *Coordinator) Preview() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.preview()
}

func (b *Town) preview() []string {
	if b.Town == "" {
		return nil
	}
	// The world first: era, genre and feel (setting.go).
	var lines []string
	if world := b.settingLine(settingWorld); world != "" {
		lines = append(lines, world)
	}
	town := fmt.Sprintf("A %s of %d people", map[string]string{TownVillage: "village", TownTown: "town", TownLarge: "large town", TownCity: "city"}[b.Town], b.Population)
	if b.Town != TownVillage && b.Town != TownTown && b.Town != TownLarge && b.Town != TownCity {
		town = fmt.Sprintf("A town of %d people", b.Population)
	}
	if street := b.StreetName(); street != "" {
		town += " on " + street
		if n := len(b.SideStreets); n > 0 {
			if n == 1 {
				town += " and a street off it" // side_streets.go
			} else {
				town += " and the " + numberWords(n) + " streets off it"
			}
		}
	}
	var shops []string
	for i := range b.Businesses {
		if b.isWorkplace(&b.Businesses[i]) {
			continue // Named first, on its own.
		}
		name := b.shopName(&b.Businesses[i])
		shops = append(shops, indefinite(name)+" "+name) // “an optician's” (staff.go's catalog kinds).
	}
	switch n := len(shops); {
	case n > mostShopsNamed && b.bigTown():
		// A big town's opening names a few: the rest are for walking around to find.
		town += fmt.Sprintf(", with the %s and %s other places of business, among them %s, %s and %s.",
			b.Workplace(), numberWords(n), shops[0], shops[1], shops[2])
	case n == 0:
		town += ", with the " + b.Workplace() + " at its heart."
	case n == 1:
		town += ", with the " + b.Workplace() + " and " + shops[0] + "."
	default:
		town += ", with the " + b.Workplace() + ", " + strings.Join(shops[:n-1], ", ") + " and " + shops[n-1] + "."
	}
	lines = append(lines, town)
	if line := b.veganLine(); line != "" {
		lines = append(lines, line)
	}

	// Then the town's own story: how the street began, how long its shops
	// have stood, and one thing from its past that still holds. Small
	// personal events stay in the town's past, not here (owner request,
	// 2 December 2026).
	for _, line := range []string{b.settingLine(settingOrigin), b.closedInLine(), b.townAges(), b.lastingTie()} {
		if line != "" {
			lines = append(lines, line)
		}
	}

	// Some of its people, as the town knows them.
	grown := b.grownTownsfolk()
	order := slices.Clone(grown)
	shuffle(b.Seed, "preview/people", order)
	for _, id := range order[:min(previewPeople, len(order))] {
		e := b.Entities[id]
		line := e.Name
		var about []string
		if bz := b.workplaceOf(id); bz != nil {
			about = append(about, "the "+b.kindOf(bz).Job+" at the "+b.shopName(bz))
		}
		switch {
		case e.Married:
			about = append(about, "married to "+b.theName(e.Partner))
		case e.Partner != "":
			about = append(about, "walking out with "+b.theName(e.Partner))
		}
		if address := b.Address(id); address != "" {
			if bz := b.overShop(b.homeOf(id)); bz != nil {
				address = "over the " + b.shopName(bz) + " at " + address // flats.go
			} else {
				address = "at " + address
			}
			about = append(about, "lives "+address)
		}
		if len(about) > 0 {
			line += ": " + strings.Join(about, ", ")
		}
		lines = append(lines, line+".")
	}

	// The player's own situation.
	if intro := b.playerIntroLine(); intro != "" {
		if b.Arrival != nil {
			intro += " " + b.Arrival.Line
		}
		if drawn := b.attractionLine(); drawn != "" {
			intro += " " + drawn
		}
		lines = append(lines, intro)
	}
	you := b.phrase("preview-arrived-unknown", "You've just arrived in town, and nobody here knows you yet.")
	if b.playerLocal() { // A local hasn't just arrived.
		you = b.phrase("preview-local-unknown", "You know these streets, but nobody here really knows you.")
	}
	if b.knownAtWorkOnly() {
		you = b.phrase("preview-arrived-work", "You've lived here a while, and know the people you work with.")
	} else if b.startsAsResident() {
		you = b.phrase("preview-arrived-known", "You've lived here a while, and know most faces.") // On easy, everyone is known from the start (known_before.go).
	}
	if g, ok := b.hoping(b.playerID()); ok {
		you += " " + g.Pull
	}
	return append(lines, you)
}
