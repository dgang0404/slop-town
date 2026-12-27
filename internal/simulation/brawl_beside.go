// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// Stronger beside people you're close to (owner, 26 December 2026;
// docs/plans/mods.md, "A brawler's pack"). Whoever is near and in the same
// fight on someone's side takes some of the harm out of it, by their bond,
// and every one of them adds up. It comes off before the shield and the
// health, so losing it is never a wound. The same for townsfolk.
const (
	friendAdds, closeAdds, dearAdds = 1, 2, 3 // Friends, close friends and the closest; a couple are the last.

	closeFriend = 6 // Of 10, each for the other. It fades when they drift apart, so the closest slip back to close.
	dearFriend  = 9
	besideReach = 3 // Squares off that still counts as beside someone.
	partyMost   = 5 // People on one side who count, themselves included.
)

var leansFor = seededNumber{"leans for", 10, 20} // Minutes before what the others take is whole again.

// bondAdds is what two people fighting side by side add for each other.
func (b *Town) bondAdds(id, other string) int {
	r, back := b.Entities[id].Bonds[other], b.Entities[other].Bonds[id]
	if r.Estranged || back.Estranged {
		return 0
	}
	fond := min(b.Entities[id].Affection[other], b.Entities[other].Affection[id])
	apart := r.AtOdds || back.AtOdds || r.Separated || back.Separated
	switch {
	case b.Entities[id].Partner == other:
		if apart || fond < closeFriend { // By how they stand just now.
			return closeAdds
		}
		return dearAdds
	case apart || fond < likedLevel || b.distrusts(id, other) || b.distrusts(other, id):
		return 0
	case fond >= dearFriend:
		return dearAdds
	case fond >= closeFriend:
		return closeAdds
	}
	return friendAdds
}

// beside is who's in the fight on someone's side and what they add, the most
// first.
func (b *Town) beside(id string) (with []string, adds int) {
	recent := func(f Fight) bool { return f.Tick <= b.now && b.now-f.Tick <= 3 }
	foes := map[string]map[string]bool{}
	for _, f := range b.Fights {
		if !recent(f) {
			continue
		}
		for _, p := range [][2]string{{f.Attacker, f.Victim}, {f.Victim, f.Attacker}} {
			if foes[p[0]] == nil {
				foes[p[0]] = map[string]bool{}
			}
			foes[p[0]][p[1]] = true
		}
	}
	at := b.Entities[id].Placement.Cell
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other == id || foes[id][other] || !o.aware() || o.Placement.Cell.FloorID != at.FloorID || chebyshev(o.Placement.Cell, at) > besideReach || b.bondAdds(id, other) == 0 {
			continue
		}
		for foe := range foes[other] {
			if foes[id][foe] {
				with = append(with, other)
				break
			}
		}
	}
	slices.SortStableFunc(with, func(x, y string) int { return b.bondAdds(id, y) - b.bondAdds(id, x) })
	with = with[:min(len(with), partyMost-1)]
	for _, other := range with {
		adds += b.bondAdds(id, other)
	}
	return with, adds
}

// besideLeft is how much of that hasn't been used up yet.
func (b *Town) besideLeft(id string, f Fighter) int {
	_, adds := b.beside(id)
	return max(0, adds-f.Leant)
}

// besideTold is what having someone beside them took out of a blow.
func (b *Town) besideTold(blow Blow, whom string) string {
	if blow.Beside == 0 {
		return ""
	}
	if whom != "you" {
		return " " + fillVars(b.packLine("brawl-beside-them", "{Name} isn't alone in this, and it does less than it might."), map[string]string{"Name": capitalize(b.theName(whom))})
	}
	with, _ := b.beside(b.playerID())
	if len(with) == 0 {
		return ""
	}
	return " " + fillVars(b.packLine("brawl-beside-you", "With {name} beside you, it does less than it might."), map[string]string{"name": b.theName(with[0])})
}

func (b *Town) besideStanding(id string, f Fighter) string {
	left := b.besideLeft(id, f)
	if left == 0 {
		return ""
	}
	return " " + fillVars(b.packLine("brawl-standing-beside", "{n} more for who's beside you."), map[string]string{"n": strconv.Itoa(left)})
}
