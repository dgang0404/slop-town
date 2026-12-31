// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

// A plaque remembers one thing, so no two doors in a town carry the same one.
// The rest of the doors have a sign for their trade.
var plaques = []string{"plaque-first", "plaque-bench", "plaque-flood", "plaque-quarrel", "plaque-dog", "plaque-lamp", "plaque-nothing", "plaque-bell"}
var signs = []string{"sign-painted", "sign-carved", "sign-window"}
var songs = []string{"refrain-home", "refrain-fair", "refrain-cup", "refrain-hill", "refrain-courting"}
var poems = []string{"poem-gate", "poem-bell", "poem-blue-room", "poem-moon", "poem-lost", "poem-rain", "poem-planting"}
var shelfPoems = []string{"shelf-ferry", "shelf-snow", "shelf-pear", "shelf-coat", "shelf-wash", "shelf-window"}
var books = [][]string{{"book-tree", "book-fruit", "book-crowd", "book-shade"}, {"book-road", "book-inn", "book-supper", "book-close"},
	{"book-light-1", "book-light-2", "book-light-3", "book-light-4"},
	{"book-clock-1", "book-clock-2", "book-clock-3", "book-clock-4"},
	{"book-birds-1", "book-birds-2", "book-birds-3", "book-birds-4"},
	{"book-climb-1", "book-climb-2", "book-climb-3", "book-climb-4"},
	{"book-ghost-1", "book-ghost-2", "book-ghost-3", "book-ghost-4"},
	{"book-garden-1", "book-garden-2", "book-garden-3", "book-garden-4"},
	{"book-manners-1", "book-manners-2", "book-manners-3", "book-manners-4"},
	{"book-inspector-1", "book-inspector-2", "book-inspector-3", "book-inspector-4"},
	{"book-stars-1", "book-stars-2", "book-stars-3", "book-stars-4"}}
var recipes = [][]string{{"book-recipe", "book-recipe-note", "book-recipe-end"},
	{"book-batter-1", "book-batter-2", "book-batter-3"},
	{"book-soup-1", "book-soup-2", "book-soup-3"}}
var notes = []string{"note-brief", "note-warm", "note-chat", "note-care", "note-kept", "note-drafts", "note-thought", "note-gruff", "note-paper"}

func passageIDs() []string {
	return slices.Concat(plaques, signs, songs, poems, notes, slices.Concat(recipes...), slices.Concat(books...))
}

// A sign belongs to the door, so someone need not go in to read it.
func (b *Town) doorText(ref string) string {
	for _, bz := range b.Businesses {
		if bz.Door != ref || b.isGraveyard(&bz) {
			continue
		}
		m := wordMoment{key: "door/" + ref, place: bz.Kind, stable: true}
		if b.isWorkplace(&bz) {
			m.place = b.workplaceKind()
		}
		if i := b.doorPlace(ref); i < len(b.worded(plaques)) {
			return b.lineAt(b.worded(plaques)[i], "", nil, m)
		}
		if m.place == "pub" {
			return b.fragment(songs, m, nil)
		}
		if m.place == "library" || m.place == "bookshop" {
			return b.fragment(poems, m, nil)
		}
		return b.fragment(signs, m, nil)
	}
	return ""
}

// doorPlace is where a door comes in the town's seeded order of doors.
func (b *Town) doorPlace(ref string) (place int) {
	draw := func(door string) uint64 { return seededSample(b.Seed, "plaque/"+door, 0) }
	for _, bz := range b.Businesses {
		if !b.isGraveyard(&bz) && bz.Door != ref && draw(bz.Door) < draw(ref) {
			place++
		}
	}
	return place
}

// The volume determines the text. Only the bookmark belongs to the reader.
// Work on a copy while planning, so a declined proposal never turns a page.
func (b *Town) nextPassage(reader *SpatialEntity, volume string) string {
	shelf := books
	doorVerse := false
	if home := b.homeAt(reader.Placement.Cell); home != nil && volume == "shelf/"+reader.Placement.Cell.FloorID {
		// A household shares an anthology. Each reader keeps their own page.
		pages := b.worded(shelfPoems)
		if len(pages) == 0 {
			// Older towns carry short verses with an introduction for a door.
			pages = b.worded(poems)
			doorVerse = true
		}
		if len(pages) > 0 {
			start := int(seededSample(b.Seed, "anthology/"+volume, 0) % uint64(len(pages)))
			shelf = [][]string{slices.Concat(pages[start:], pages[:start])}
		}
	} else if strings.Contains(b.Entities[volume].Name, "recipe") {
		shelf = recipes
	}
	shelf = slices.DeleteFunc(slices.Clone(shelf), func(pages []string) bool { return len(b.worded(pages)) != len(pages) })
	if len(shelf) == 0 {
		return ""
	}
	pages := shelf[seededSample(b.Seed, "volume/"+volume, 0)%uint64(len(shelf))]
	at := reader.Bookmarks[volume] % uint64(len(pages))
	line := b.lineAt(pages[at], "", map[string]string{"street": b.StreetName()}, wordMoment{key: volume, stable: true})
	if doorVerse {
		if _, verse, found := strings.Cut(line, "“"); found {
			line = "“" + verse
		}
	}
	if line == "" {
		return ""
	}
	reader.Bookmarks = maps.Clone(reader.Bookmarks)
	if reader.Bookmarks == nil {
		reader.Bookmarks = map[string]uint64{}
	}
	reader.Bookmarks[volume] = at + 1
	return " " + line
}

func (b *Town) replyNote(actor, to string) string {
	e := b.Entities[actor]
	choices := []string{"note-brief"}
	if e.Outgoing >= outgoingLevel {
		choices = append(choices, "note-chat", "note-drafts")
	}
	if e.Warm >= traitMiddle {
		choices = append(choices, "note-warm", "note-kept")
	}
	if e.Careful >= traitMiddle {
		choices = append(choices, "note-care", "note-thought")
	}
	if e.Warm <= introvertedLevel {
		choices = append(choices, "note-gruff")
	}
	if e.Outgoing <= introvertedLevel {
		choices = append(choices, "note-paper")
	}
	return b.fragment(choices, wordMoment{person: actor, tick: b.now, key: "post/" + actor + "/" + to}, nil)
}
