// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "strings"

// Breed is one of the thirty slops. Names, magic, grades and stats are from
// docs/plans/mods.md, "First stat choices for all 30 slops"; what each does in a
// fight is from "Thirty slops, thirty ways to fight". The rest is ours: sizes,
// distances and the numbers of how each moves.
type Breed struct {
	Name  string
	Grade int
	Magic Magic
	Stats Stats
	// Tall and Girth are its size in feet, girth from the middle to the side.
	// It's hit where it's drawn. Every grade 5 is over 8 feet one way or the other
	// (owner, 28 December 2026).
	Tall, Girth float64
	trade       trade
	// near and far are how close it likes to be. With no far it closes in.
	near, far float64
	every     int // Steps between spells. Nought is never.
	gait      gait
}

// gait is how a slop moves when it's after someone: none of the thirty are the
// same. Times are in steps and nought is never.
type gait struct {
	weave  int     // It swings 45 degrees each way, this often.
	hop    int     // It jumps this often.
	goes   int     // It goes for this long,
	stops  int     // and then stops for this long.
	circle int     // It goes round someone it's close enough to, changing way this often.
	runs   float64 // It walks until this near, and then runs. Nought is always runs.
	high   float64 // How far over the ground, or whoever it's after, it flies.
}

// trade is what a slop does besides going for whoever is nearest.
type trade int

const (
	rushes      trade = iota // Straight in.
	scouts                   // Keeps off, high up, and calls the others from further.
	ambushes                 // Keeps still out of sight until someone comes close.
	harasses                 // Teleports off when someone comes close.
	scavenges                // Hangs back and heals.
	chases                   // Straight in, at fire's speed, the hurt or running first.
	leadsRound               // Goes round behind while its followers go in.
	perches                  // Goes to another place after each spell.
	headsOff                 // Teleports in front of someone on the move.
	lures                    // Comes close, then goes back to its waiting friends.
	stands                   // Walks to and fro at its place, calls out, and keeps to it.
	disrupts                 // Goes round behind whoever heals or guards.
	coordinates              // Goes for whoever is nearest its leader, after a water ally.
	guards                   // Stays between its leader and whoever is coming.
	heals                    // Looks to the most hurt first.
	hunts                    // Follows from above and dives on someone in the open.
	breaks                   // Teleports past cover to whoever guards most.
	times                    // Throws just after a gas ally does.
	commands                 // Holds the line and blasts to heal the hurt.
	redirects                // Watches from above and sends the others round.
	besieges                 // Leads in, and sends the hurt back for a rest.
	fallsBack                // From one hidden place to the next.
	gathers                  // Fetches the next group, then comes with it.
	executes                 // Teleports behind whoever is hurt.
	holds                    // Keeps its lair and sends its guards out by halves.
	broods                   // Keeps its lair, heals and blasts.
	conquers                 // Sprints in behind.
	oversees                 // Teleports from one high place to the next.
	charges                  // Lumbers up, waits, and charges.
	beckons                  // Watches from high up and calls the others back to hide.
)

// Breeds are the thirty, by grade.
var Breeds = [...]Breed{
	{"Swarmer", 1, Water, Stats{4, 2, 3, 3, 1, 0}, 2.3, .9, rushes, 0, 0, 240, gait{hop: 34}},
	{"Scout", 1, Gas, Stats{2, 4, 2, 4, 0, 1}, 2.4, .9, scouts, 25, 45, 150, gait{weave: 50, circle: 90, high: 9}},
	{"Ambusher", 1, Ice, Stats{4, 2, 2, 4, 1, 0}, 4, 1.3, ambushes, 0, 0, 0, gait{goes: 70, stops: 14}},
	{"Harasser", 1, Electric, Stats{2, 4, 4, 2, 0, 1}, 4.4, 1.4, harasses, 35, 65, 120, gait{goes: 24, stops: 20, circle: 70}},
	{"Scavenger", 1, Slop, Stats{3, 3, 2, 4, 0, 1}, 2.8, 1.5, scavenges, 15, 35, 150, gait{goes: 40, stops: 30}},
	{"Pursuer", 1, Fire, Stats{4, 2, 4, 2, 1, 0}, 5.2, 1.4, chases, 0, 0, 180, gait{}},

	{"Pack leader", 2, Fire, Stats{4, 4, 4, 4, 2, 2}, 4.4, 1.6, leadsRound, 0, 0, 150, gait{hop: 90, weave: 120}},
	{"Skirmisher", 2, Gas, Stats{3, 5, 5, 3, 1, 3}, 3.2, 1.3, perches, 20, 50, 100, gait{weave: 24, high: 7}},
	{"Interceptor", 2, Electric, Stats{5, 3, 5, 3, 3, 1}, 3.6, 1.4, headsOff, 0, 0, 180, gait{weave: 20}},
	{"Lure", 2, Water, Stats{4, 4, 3, 5, 2, 2}, 4.5, 1.7, lures, 0, 0, 120, gait{weave: 80, runs: 18}},
	{"Sentry", 2, Ice, Stats{5, 3, 3, 5, 3, 1}, 5.4, 1.9, stands, 0, 0, 120, gait{runs: 14}},
	{"Disruptor", 2, Slop, Stats{3, 5, 4, 4, 1, 3}, 2.4, 1.4, disrupts, 0, 0, 120, gait{weave: 36, goes: 60, stops: 12}},

	{"Coordinator", 3, Ice, Stats{4, 6, 5, 5, 3, 5}, 6.4, 1.3, coordinates, 25, 50, 90, gait{circle: 160, runs: 30}},
	{"Bodyguard", 3, Water, Stats{6, 4, 4, 6, 5, 3}, 5, 2.1, guards, 0, 0, 120, gait{runs: 26}},
	{"Healer", 3, Slop, Stats{4, 6, 4, 6, 3, 5}, 5.2, 1.4, heals, 25, 50, 75, gait{weave: 60, goes: 50, stops: 10}},
	{"Hunter", 3, Gas, Stats{6, 4, 5, 5, 5, 3}, 3.8, 1.3, hunts, 0, 0, 150, gait{weave: 90, high: 13}},
	{"Breaker", 3, Electric, Stats{5, 5, 6, 4, 4, 4}, 6.4, 2.6, breaks, 0, 0, 120, gait{goes: 90, stops: 25}},
	{"Elementalist", 3, Fire, Stats{4, 6, 6, 4, 3, 5}, 7.6, 1.7, times, 12, 26, 90, gait{circle: 110, weave: 44}},

	{"Commander", 4, Slop, Stats{5, 7, 6, 6, 5, 7}, 7.4, 1.8, commands, 18, 40, 90, gait{runs: 40}},
	{"Strategist", 4, Gas, Stats{5, 7, 5, 7, 5, 7}, 5, 1.7, redirects, 18, 38, 100, gait{circle: 240, high: 16}},
	{"Siegemaster", 4, Water, Stats{7, 5, 6, 6, 7, 5}, 5, 2.1, besieges, 0, 0, 120, gait{runs: 22, goes: 110, stops: 20}},
	{"Warden", 4, Ice, Stats{7, 5, 5, 7, 7, 5}, 8, 2.2, fallsBack, 14, 45, 90, gait{goes: 80, stops: 40}},
	{"Reinforcement leader", 4, Fire, Stats{6, 6, 5, 7, 6, 6}, 6.5, 2, gathers, 0, 0, 120, gait{hop: 150}},
	{"Executioner", 4, Electric, Stats{7, 5, 7, 5, 7, 5}, 8.4, 1.2, executes, 0, 0, 150, gait{runs: 12}},

	{"Overlord", 5, Ice, Stats{7, 7, 6, 8, 8, 8}, 9.9, 2.6, holds, 0, 45, 90, gait{runs: 16, goes: 140, stops: 60}},
	{"Broodmaster", 5, Slop, Stats{6, 8, 7, 7, 7, 9}, 5.7, 3.9, broods, 0, 45, 75, gait{runs: 10, weave: 100}},
	{"Conqueror", 5, Fire, Stats{8, 6, 7, 7, 9, 7}, 8.4, 1.8, conquers, 0, 0, 120, gait{hop: 200, weave: 160}},
	{"Archmage", 5, Electric, Stats{6, 8, 8, 6, 7, 9}, 8.6, 1.9, oversees, 40, 85, 75, gait{circle: 300, goes: 30, stops: 60}},
	{"Behemoth", 5, Water, Stats{8, 6, 6, 8, 9, 7}, 8.8, 3, charges, 0, 0, 0, gait{runs: 1}},
	{"Puppetmaster", 5, Gas, Stats{7, 7, 8, 6, 8, 8}, 9.2, 2, beckons, 25, 45, 90, gait{circle: 200, weave: 70, high: 11}},
}

// BreedNamed finds a breed by its name, however it's typed, or gives -1.
func BreedNamed(name string) int {
	for i := range Breeds {
		if strings.EqualFold(Breeds[i].Name, strings.TrimSpace(name)) {
			return i
		}
	}
	return -1
}

// breedOf is the breed of a grade and a kind of magic: there's one of each.
func breedOf(grade int, m Magic) int {
	for i := range Breeds {
		if Breeds[i].Grade == grade && Breeds[i].Magic == m {
			return i
		}
	}
	return -1
}

// health is a grade's health, and its shield: 3, and twice as much each grade
// (docs/plans/mods.md, "How much practice a slop gives").
func (b *Breed) health() int { return 3 << (b.Grade - 1) }
