// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Faces differ (docs/plans/depth.md, feelings audit item 4). A person's way
// of showing each feeling comes from the seed and their starting nature.
// It stays the same through personality drift, save/reload and repeated
// looks. Hidden expressions leave no sighting or clue to a conversation.

type expressionForm struct{ kind, look, memory string }

var personalExpressions = map[string][]expressionForm{
	flushed: {
		{flushed, "'s face is flushed.", "'s face redden."},
		{"lowered_eyes", " looks down, lips pressed together.", "'s eyes lower and lips press together."},
		{"uneven_smile", " gives a brief, uneven smile.", " give a brief, uneven smile."},
	},
	setJaw: {
		{setJaw, "'s jaw is set.", "'s jaw tighten."},
		{"tight_lips", "'s lips are pressed thin.", "'s lips press thin."},
		{"drawn_brows", "'s brows are drawn together.", "'s brows draw together."},
	},
	smiling: {
		{smiling, " is smiling.", " smile."},
		{"bright_eyes", "'s eyes have brightened.", "'s eyes brighten."},
		{"small_smile", " has a small smile at the corners of their mouth.", " give a small smile."},
	},
}

// personalExpression is a description of an observable face, never a label
// for the hidden feeling. Old expression identities retain their wording.
func personalExpression(kind string) (expressionForm, bool) {
	for _, forms := range personalExpressions {
		for _, form := range forms {
			if form.kind == kind {
				return form, true
			}
		}
	}
	return expressionForm{}, false
}

func (b *Town) expressionKindFor(id, feeling string) string {
	forms := personalExpressions[feeling]
	if len(forms) == 0 {
		return ""
	}
	hides := uint64(20) // In a hundred.
	lean := 0
	switch feeling {
	case flushed:
		switch n := b.startingTrait(id, "nerves"); {
		case n >= focusedLevel:
			hides, lean = 10, 0
		case n <= calmLevel:
			hides, lean = 35, 1
		}
	case setJaw:
		if b.startingTrait(id, "careful") >= focusedLevel {
			hides, lean = 60, 1
		}
	case smiling:
		switch w := b.startingTrait(id, "warm"); {
		case w >= focusedLevel:
			hides, lean = 10, 1
		case w <= calmLevel:
			hides, lean = 35, 2
		}
	}
	stream := "face/" + feeling + "/" + id
	if b.chance(stream+"/hidden", 0, uint64(100), int64(hides)) {
		return ""
	}
	// The fourth place weights a way of showing it by nature; the seed
	// still gives people with the same nature different faces.
	which := int(seededSample(b.Seed, stream+"/way", 0) % 4)
	if which == 3 {
		which = lean
	}
	return forms[which].kind
}

func (b *Town) visibleFaceKind(id string, e SpatialEntity) string {
	switch {
	case e.Embarrassed > 0:
		return b.expressionKindFor(id, flushed)
	case e.Irritated > 0:
		return b.expressionKindFor(id, setJaw)
	case e.Pleased > 0:
		return b.expressionKindFor(id, smiling)
	}
	return ""
}

func expressionPhrase(kind string) string {
	if words, ok := expressionMemory[kind]; ok {
		return words
	}
	form, _ := personalExpression(kind)
	return form.memory
}

// FaceWaysOf lists a person's stable expression styles for developer tools.
// It discloses the styles even when the character has no feeling to show.
func (b *Town) FaceWaysOf(id string) []string {
	if b.Entities[id].Kind != Actor {
		return nil
	}
	var ways []string
	for _, feeling := range []struct{ kind, name string }{{flushed, "embarrassment"}, {setJaw, "irritation"}, {smiling, "pleasure"}} {
		kind := b.expressionKindFor(id, feeling.kind)
		look := "hidden"
		if kind != "" {
			form, _ := personalExpression(kind)
			look = "The person" + form.look
		}
		ways = append(ways, feeling.name+": "+look)
	}
	return ways
}

// A face is told when it matters (owner, 23 December 2026): a feeling this
// strong shows to anyone, a milder one only to someone who knows the person.
// The same for townsfolk and the player: a face not told isn't remembered.
const faceStrong = 2

func (b *Town) faceTold(watcher, id string, e SpatialEntity) bool {
	return max(e.Embarrassed, e.Irritated, e.Pleased) >= faceStrong || b.knewBefore(watcher, id) || b.introducedTo(watcher, id)
}
