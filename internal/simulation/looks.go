// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// How someone looks (owner, 20 December 2026): the same parts for everyone,
// each a seeded pick from the words, the same for life. The player can pick
// any of theirs in the new game, and what they pick is what everybody sees.
// No part says or hints how someone identifies.

// LookParts are the parts of a look, in the order they're told.
func LookParts() []string { return []string{"build", "hair", "face", "eyes", "mark", "carriage"} }

// Of a child only these are told.
var childLook = []string{"hair", "eyes"}

// lookPart is one part of how someone looks, in a sentence.
func (b *Town) lookPart(id, part string) string {
	if id == b.playerID() {
		if asked := b.asked().Look[part]; asked != "" {
			return asked
		}
	}
	key := "closer-" + part
	if b.isChild(id) {
		key += "-child"
	}
	m := wordMoment{person: id, key: id, tick: b.now, stable: true}
	if said := b.lineAt(key, "", nil, m); said != "" {
		return said
	}
	return plainLooks[part][seededSample(b.Seed, "look/"+part+"/"+id, 0)%uint64(len(plainLooks[part]))]
}

// looks is all of it.
func (b *Town) looks(id string) []string {
	parts := LookParts()
	if b.isChild(id) {
		parts = childLook
	}
	var said []string
	for _, part := range parts {
		said = append(said, b.lookPart(id, part))
	}
	return said
}

// LookWords are the sentences the player can pick from for each part, from
// the catalog that pattern reads.
func LookWords(pattern func(string) (string, error)) (map[string][]string, error) {
	b := &Town{}
	if err := b.loadWords(pattern); err != nil {
		return nil, err
	}
	words := map[string][]string{}
	for _, part := range LookParts() {
		for _, w := range b.Words["{phrase:closer-"+part+"}"] {
			if len(w.Tags) == 0 && !slices.Contains(words[part], w.Word) {
				words[part] = append(words[part], w.Word)
			}
		}
	}
	return words, nil
}

func validLook(look map[string]string) bool {
	for part, said := range look {
		if !slices.Contains(LookParts(), part) || said == "" || strings.ContainsAny(said, "{}") || !plainText(said, 120) {
			return false
		}
	}
	return true
}

// plainLooks are for a town saved before closer.sql had these words.
var plainLooks = map[string][]string{
	"build":    {"Tall, and stoops a little in doorways.", "Short and square, and stands very solidly.", "Slight, and takes up very little room.", "Of middling height, with a straight back."},
	"hair":     {"The hair is dark, and cut short.", "The hair is long, and tied back.", "The hair is curly, and does as it likes.", "The hair is going grey at the sides."},
	"face":     {"The face is long and narrow.", "The cheeks are round, with a dimple in one.", "The eyebrows are thick and nearly meet.", "The ears stick out a little."},
	"eyes":     {"The eyes are dark and deep-set.", "The eyes are green.", "The eyes are pale, with lines at the corners.", "The eyes are brown and steady."},
	"mark":     {"There’s a small scar on the chin.", "There’s a mole high on one cheek.", "There are freckles across the nose.", "There’s a gap between the front teeth."},
	"carriage": {"Walks with long, easy strides.", "Never quite stands still.", "Leans in to listen.", "Holds both hands behind the back."},
}
