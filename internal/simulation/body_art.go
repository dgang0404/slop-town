// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Tattoos, piercings and other changes to the body (owner, 28 December 2026):
// parts of a look (looks.go) that not everybody has. The player picks theirs, or
// picks none, and the seed gives some of the town theirs, for life. What's under
// the clothes is told to whoever it belongs to and to nobody else.

// bodyArtMost is how many of each somebody can have.
var bodyArtMost = map[string]int{"tattoo": 10, "piercing": 10, "bodymod": 5}

// bodyArtNone is the line for having none.
var bodyArtNone = map[string]string{"tattoo": "No tattoos.", "piercing": "No piercings.", "bodymod": "No other changes."}

// NoBodyArt is a part's line for having none of it, or "" for a part of a look
// that everybody has.
func NoBodyArt(part string) string { return bodyArtNone[part] }

// How many in a hundred of a town's grown-ups have any.
var bodyArtShare = map[string]seededNumber{
	"tattoo":   {"body-art-tattoo", 15, 40},
	"piercing": {"body-art-piercing", 30, 60},
	"bodymod":  {"body-art-other", 2, 8},
}

const (
	bodyArtSeen  = 3        // Any more, and others say there are more than they can take in.
	bodyArtUnder = "under " // Before what a line's about, if clothes cover it.
)

// bodyArt is what the seed gives somebody of a part, a line each and no two in one
// place. Most who have any have one or two.
func (b *Town) bodyArt(id, part string) []string {
	self := b.selfOf(id)
	draw := func(what string, of int) int {
		return int(seededSample(b.Seed, "look/art/"+part+"/"+what+"/"+self, 0) % uint64(of))
	}
	if b.isChild(id) || draw("has", 100) >= b.number(bodyArtShare[part]) {
		return nil
	}
	most := bodyArtMost[part]
	n := 1 + min(draw("many", most), draw("fewer", most), draw("fewest", most))
	var lines, about []string
	for try := 0; len(lines) < n && try < n*markTries; try++ {
		line := b.oneLook(id, part, fmt.Sprintf("%s/art/%d", self, try))
		if line == "" {
			break
		}
		if feature := b.lookFeature(part, line); line != bodyArtNone[part] && !slices.Contains(about, feature) {
			lines, about = append(lines, line), append(about, feature)
		}
	}
	return lines
}

// artTold is a part's lines without the one that says there are none.
func (b *Town) artTold(part string, lines []string) []string {
	if none := bodyArtNone[part]; none != "" {
		lines = slices.DeleteFunc(lines, func(l string) bool { return l == none })
	}
	return lines
}

// looksSeen is what others see of somebody up close: all of a look but what's under
// their clothes.
func (b *Town) looksSeen(id string) []string {
	if b.isChild(id) {
		return b.looks(id)
	}
	var said []string
	for _, part := range LookParts() {
		if bodyArtMost[part] == 0 {
			if line := b.lookPart(id, part); line != "" {
				said = append(said, line)
			}
			continue
		}
		lines := b.artLines(id, part)
		lines = slices.DeleteFunc(lines, func(l string) bool { return strings.HasPrefix(b.lookFeature(part, l), bodyArtUnder) })
		more := ""
		if len(lines) > bodyArtSeen {
			lines, more = lines[:bodyArtSeen], b.lineAt("closer-"+part+"-more", "", nil, wordMoment{person: id, key: id, tick: b.now, stable: true})
		}
		if said = append(said, lines...); more != "" {
			said = append(said, more)
		}
	}
	return said
}

// artLines are somebody's lines of a part, picked or the seed's.
func (b *Town) artLines(id, part string) []string {
	if b.selfOf(id) == b.playerID() {
		if asked := b.asked().Look[part]; asked != "" {
			return b.artTold(part, LookLines(asked))
		}
	}
	if !b.manyLooksOn(part) {
		return nil
	}
	return b.bodyArt(id, part)
}
