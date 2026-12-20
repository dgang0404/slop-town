// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Every flip pattern is a form of one of the catalog's lines, and every word
// flipped gives another form of the same line, so the menu never loses it.
func TestEveryFlipIsTheSameLine(t *testing.T) {
	t.Parallel()
	k, err := LookBookFrom(lexicon.Pattern)
	if err != nil {
		t.Fatal(err)
	}
	b := &Town{}
	if err := b.loadWords(lexicon.Pattern); err != nil {
		t.Fatal(err)
	}
	for _, part := range LookParts() {
		lines := k.Lines[part]
		for _, w := range b.Words["{phrase:closer-"+part+"-child}"] {
			lines = append(lines, w.Word)
		}
		used := map[string]bool{}
		for _, line := range lines {
			if flip := k.b.lookFlip(part, line); flip != "" {
				used[flip] = true
			}
		}
		for _, flip := range k.b.lookFlips(part) {
			if !used[flip] {
				t.Error("no line for", flip)
			}
		}
		flipped := 0
		for i, line := range k.Lines[part] {
			slots := k.Slots(part, line)
			if len(slots) > 0 {
				flipped++
			}
			for _, s := range slots {
				if !strings.Contains(line, s.Word) || s.Of < 2 {
					t.Error(part, line, s)
				}
				for _, next := range []string{s.Back, s.On} {
					if k.Line(part, next) != i || next == line || strings.ContainsAny(next, "{}") || !strings.HasSuffix(next, ".") || k.Said(part, strings.ToLower(next)) != next {
						t.Error(part, line, "flips to", next)
					}
				}
			}
		}
		if flipped < len(k.Lines[part])/2 {
			t.Error("few lines flip in", part, flipped)
		}
		r := rand.New(rand.NewPCG(1, 2))
		for range 20 {
			if any := k.Any(part, r.IntN); k.Line(part, any) < 0 {
				t.Error(part, any)
			}
		}
	}
}

// Townsfolk's looks are flipped by the seed, the same every time.
func TestTheSeedFlipsLooks(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	eyes := map[string]bool{}
	for _, id := range b.Residents() {
		if b.isChild(id) {
			continue
		}
		said := b.lookPart(id, "eyes")
		if said != b.lookPart(id, "eyes") {
			t.Fatal("changed", said)
		}
		eyes[said] = true
	}
	if len(eyes) <= 12 { // More than the catalog's lines alone.
		t.Fatal(len(eyes), eyes)
	}
}
