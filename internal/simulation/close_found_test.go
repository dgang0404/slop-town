// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// adultLines are the adult packs' own lines, as they stand in this
// repository. The base download never has them.
func adultLines(t *testing.T) *TownContent {
	t.Helper()
	lines := map[string]string{}
	for _, id := range []string{"grown-up", "toys", "kink"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "adult", id, "lists.json"))
		if err != nil {
			t.Skip("no adult packs here")
		}
		var pack struct {
			Lines map[string]string `json:"lines"`
		}
		if err := json.Unmarshal(data, &pack); err != nil {
			t.Fatal(id, err)
		}
		for k, v := range pack.Lines {
			lines[k] = v
		}
	}
	c, err := ComposeContent([]Pack{{Ref: PackRef{"adult-lines", 1}, Themes: []string{ThemeCloseCompany, ThemeAgreedPlay}, Lines: lines}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func foundPair(t *testing.T, c *TownContent) (*Town, string, string) {
	t.Helper()
	for seed := int64(1); seed <= 40; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, c).town
		if z := closePairSecond(b, b.playerID()); z != "" {
			return b, b.playerID(), z
		}
	}
	t.Fatal("no grown-up the player can fancy")
	return nil, "", ""
}

func setSelf(b *Town, id, identity, phrase, genitals string) {
	e := b.Entities[id]
	e.Identity, e.IdentityPhrase, e.Genitals = identity, phrase, genitals
	b.Entities[id] = e
}

// Every telling is written for the two bodies it's told about, with every
// slot filled and every sentence starting with a capital, and nobody is given
// a body they haven't got.
func TestATellingFitsBothBodies(t *testing.T) {
	t.Parallel()
	b, you, z := foundPair(t, adultLines(t))
	penis, vulva := strings.Split(b.Content.Lines["words-cl_parts_penis"], "|"), strings.Split(b.Content.Lines["words-cl_parts_vulva"], "|")
	has := func(text string, words []string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(text, w) })
	}
	for _, kind := range []string{"", "held", "led", "watched"} {
		for _, p := range []string{you, z} {
			other := z
			if p == z {
				other = you
			}
			b.changeBond(p, other, func(r *Bond) { r.PlayKind = kind })
		}
		for _, bodies := range [][2]string{{GenitalsPenis, GenitalsVulva}, {GenitalsVulva, GenitalsPenis}, {GenitalsPenis, GenitalsPenis}, {GenitalsVulva, GenitalsVulva}, {GenitalsBoth, GenitalsBoth}} {
			for _, ask := range []string{"", "Pin me. Harder.", "From behind.", "Get on top.", "Your mouth.", "Your hand."} {
				for step := 0; step < 8; step++ {
					for tick := int64(0); tick < 40; tick++ {
						setSelf(b, you, "nonbinary person", "nonbinary", bodies[0])
						setSelf(b, z, "nonbinary person", "nonbinary", bodies[1])
						b.now = 20*60 + tick
						b.Closes = []CloseScene{{A: you, Z: z, Tick: b.now, Full: true, Step: step}}
						got := b.closeToldAsked(you, z, ask, "")
						switch {
						case got == "" || strings.ContainsAny(got, "{}|"):
							t.Fatalf("%v, step %d of %q, asked %q: %q", bodies, step+1, kind, ask, got)
						case bodies[0] == bodies[1] && bodies[0] == GenitalsPenis && has(got, vulva), bodies[0] == bodies[1] && bodies[0] == GenitalsVulva && has(got, penis):
							t.Fatalf("a body neither has: %q", got)
						case got != closeSentences(got):
							t.Fatalf("a sentence with no capital: %q", got)
						}
					}
				}
			}
		}
	}
}

// Nobody told, and then their clothes are off: whoever sees it knows from
// then on, is easy about it or keen, and may say so once.
func TestFindingOutUndressed(t *testing.T) {
	t.Parallel()
	c := adultLines(t)
	for _, told := range []bool{false, true} {
		b, you, z := foundPair(t, c)
		setSelf(b, z, "trans man", "a trans man", GenitalsVulva)
		setSelf(b, you, "woman", "a woman", GenitalsVulva)
		for _, p := range [][2]string{{you, z}, {z, you}} { // Not partners from before the game, who'd know.
			e := b.Entities[p[0]]
			e.Partner = ""
			b.Entities[p[0]] = e
		}
		if told {
			b.changeBond(z, you, func(r *Bond) { r.ToldSelf = 1 })
		}
		if !told && !b.findsOut(you, z) {
			t.Fatal("nothing to find out")
		}
		b.Closes = []CloseScene{{A: you, Z: z, Tick: b.now, Full: true, Step: 1}}
		if says := strings.Contains(b.closeTold(you, z), "a trans man"); says == told {
			t.Fatalf("told before: %v, and the telling was %q", told, b.closeTold(you, z))
		}
		b.advanceClose(you, z)
		if !b.alreadyKnows(z, you) {
			t.Fatal("they saw, and don't know")
		}
		lines := b.closeFoundLines(you, z)
		if told {
			if len(lines) != 0 {
				t.Fatal("something to say about what they'd been told")
			}
			continue
		}
		if len(lines) != 2 {
			t.Fatal("the player should pick between easy and keen:", lines)
		}
		b.noteCloseTalk(you, z, lines[1].Line.Topic)
		if len(b.closeFoundLines(you, z)) != 0 {
			t.Fatal("said twice")
		}
		// And the other way round: a townsperson finds out about the player.
		setSelf(b, z, "man", "a man", GenitalsPenis)
		setSelf(b, you, "trans woman", "a trans woman", GenitalsPenis)
		b.Closes = []CloseScene{{A: you, Z: z, Tick: b.now, Full: true, Step: 1}}
		if got := b.closeTold(you, z); !strings.Contains(got, "a trans woman") {
			t.Fatalf("a townsperson found out, and it was told as %q", got)
		}
	}
}

// No safe word unless these two agreed one, and then it's there to say.
func TestASafeWordIsAgreedFirst(t *testing.T) {
	t.Parallel()
	b, you, z := foundPair(t, adultLines(t))
	b.finishPlayAsk(you, z, true)
	if !b.playAgreed(you, z) {
		for _, p := range [][2]string{{you, z}, {z, you}} {
			b.changeBond(p[0], p[1], func(r *Bond) { r.PlayKind = "held" })
		}
	}
	b.Closes = []CloseScene{{A: you, Z: z, Tick: b.now, Full: true, Step: 3}}
	topics := func() (out []string) {
		for _, ch := range b.playLines(you, z) {
			out = append(out, ch.Line.Topic)
		}
		return out
	}
	if got := topics(); !slices.Equal(got, []string{safeAskAll, safeAskOwn}) {
		t.Fatal("before a word is agreed:", got)
	}
	b.agreeWord(you, z, b.ownSafeWord(you, z))
	if got := b.playLines(you, z); len(got) != 1 || got[0].Line.Topic != "safeword" || strings.TrimSuffix(strings.ToLower(got[0].Words), ".") != b.safeWord(you, z) {
		t.Fatal("with their own word agreed:", got)
	}
	b.agreeWord(you, z, safeColours)
	if got := topics(); !slices.Equal(got, []string{safeEase, "safeword"}) {
		t.Fatal("with the colours agreed:", got)
	}
}
