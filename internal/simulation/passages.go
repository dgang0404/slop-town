// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

var plaques = []string{"plaque-first", "plaque-bench"}
var songs = []string{"refrain-home", "refrain-fair"}
var poems = []string{"poem-gate", "poem-bell"}
var books = [][]string{{"book-tree", "book-fruit", "book-crowd", "book-shade"}, {"book-road", "book-inn", "book-supper", "book-close"}}
var recipes = []string{"book-recipe", "book-recipe-note", "book-recipe-end"}
var notes = []string{"note-brief", "note-warm", "note-chat", "note-care"}

func passageIDs() []string {
	return slices.Concat(plaques, songs, poems, recipes, notes, slices.Concat(books...))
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
		if m.place == "pub" {
			return b.fragment(songs, m, nil)
		}
		if m.place == "library" || m.place == "bookshop" {
			return b.fragment(poems, m, nil)
		}
		return b.fragment(plaques, m, nil)
	}
	return ""
}

// The volume determines the text. Only the bookmark belongs to the reader.
// Work on a copy while planning, so a declined proposal never turns a page.
func (b *Town) nextPassage(reader *SpatialEntity, volume string) string {
	pages := books[seededSample(b.Seed, "volume/"+volume, 0)%uint64(len(books))]
	if strings.Contains(b.Entities[volume].Name, "recipe") {
		pages = recipes
	}
	at := reader.Bookmarks[volume] % uint64(len(pages))
	line := b.lineAt(pages[at], "", map[string]string{"street": b.StreetName()}, wordMoment{key: volume, stable: true})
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
		choices = append(choices, "note-chat")
	}
	if e.Warm >= traitMiddle {
		choices = append(choices, "note-warm")
	}
	if e.Careful >= traitMiddle {
		choices = append(choices, "note-care")
	}
	return b.fragment(choices, wordMoment{person: actor, tick: b.now, key: "post/" + actor + "/" + to}, nil)
}
