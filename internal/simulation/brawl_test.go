// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// brawlPack is the pack as it ships (adult/brawler).
func brawlPack(t *testing.T) *TownContent {
	t.Helper()
	data, err := os.ReadFile("../../adult/brawler/lists.json")
	if err != nil {
		t.Fatal(err)
	}
	var lists struct {
		Themes     []string
		Lines      map[string]string
		Businesses *ListEdit[BusinessKind]
	}
	if err := json.Unmarshal(data, &lists); err != nil {
		t.Fatal(err)
	}
	c, err := ComposeContent([]Pack{{Ref: PackRef{"brawler", 1}, Themes: lists.Themes, Lines: lists.Lines, Businesses: lists.Businesses}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The numbers as the plan has them (docs/plans/mods.md, "Shared battle rules").
func TestBlowNumbers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		die, bonus, defence int
		want                string
	}{{1, 30, 10, blowMiss}, {20, 0, 40, blowDouble}, {9, 0, 10, blowMiss}, {10, 0, 10, blowGlance}, {12, 0, 10, blowGlance}, {13, 0, 10, blowClean}, {19, 0, 10, blowClean}, {18, 2, 10, blowDouble}} {
		if got := blowHow(c.die, c.bonus, c.defence); got != c.want {
			t.Error(c, got)
		}
	}
	for _, c := range []struct {
		clean int
		how   string
		heavy bool
		want  int
	}{{5, blowMiss, true, 0}, {5, blowGlance, false, 2}, {5, blowClean, false, 5}, {5, blowDouble, false, 10}, {5, blowClean, true, 7}, {5, blowGlance, true, 3}, {5, blowDouble, true, 15}, {1, blowGlance, false, 1}} {
		if got := blowHarm(c.clean, c.how, c.heavy); got != c.want {
			t.Error(c, got)
		}
	}
	for health, want := range map[int]int{20: 0, 19: 1, 16: 1, 15: 2, 12: 2, 11: 3, 8: 3, 7: 4, 4: 4, 3: 5, 1: 5, 0: downAt} {
		if got := woundsFor(health, 20); got != want {
			t.Error("health", health, got, want)
		}
	}
	for hurt := range downAt + 1 {
		if got := woundsFor(healthFor(hurt, 20), 20); got != hurt {
			t.Error("wounds", hurt, "come back as", got)
		}
	}
	harm, roll, defence := []int{}, []int{}, []int{}
	for skill := range 11 {
		harm, roll, defence = append(harm, practiceHarm(skill)), append(roll, practiceRoll(skill)), append(defence, practiceDefence(skill))
	}
	if fmt.Sprint(harm, roll, defence) != "[0 1 1 1 2 2 2 3 3 3 4] [0 0 1 1 1 2 2 2 3 3 3] [0 0 0 1 1 1 2 2 2 3 3]" {
		t.Error(harm, roll, defence)
	}
}

// brawlTown is a town with the pack, the player beside someone who isn't an officer.
func brawlTown(t *testing.T) (*Coordinator, func(ActionKind, ActionArgs) Result, string) {
	t.Helper()
	const player = "town/player"
	c := townWith(t, 42, TownTown, 0, -1, brawlPack(t))
	turn := 0
	submit := func(action ActionKind, args ActionArgs) Result {
		turn++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("turn-", turn), action, args))
	}
	for range 2*60 + 20 {
		submit(ActionWait, ActionArgs{})
	}
	b := c.town
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); b.Entities[id].aware() && !slices.Contains(staffOf(b.station()), id) {
			moveTo(b, player, Placement{Cell: b.Entities[id].Placement.Cell})
			return c, submit, id
		}
	}
	t.Fatal("nobody about")
	return nil, nil, ""
}

func TestABrawl(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, victim := brawlTown(t)
	if n := c.town.Entities[player].Fighting; n < 4 {
		t.Fatal("the player hasn't been in a fight before", n)
	}
	if r := submit(ActionDefend, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("guarding against nobody", r)
	}
	shown, answered, blows := false, false, 0
	for range 80 {
		b := c.town
		if b.Entities[victim].down() || b.Entities[player].down() || b.Entities[player].HeldUntil > 0 {
			break
		}
		args := ActionArgs{Target: victim}
		if blows%2 == 1 {
			args.Body = heavyBlow
		}
		r := submit(ActionAttack, args)
		if r.Status != "accepted" {
			moveTo(c.town, player, Placement{Cell: c.town.Entities[victim].Placement.Cell})
			continue
		}
		blows++
		if strings.ContainsAny(r.Message, "{}~") {
			t.Fatal("unfilled words", r.Message)
		}
		shown = shown || strings.Contains(r.Message, " of 20.")
		answered = answered || slices.ContainsFunc(c.town.Fights, func(f Fight) bool { return f.Attacker != player })
		for id, e := range c.town.Entities {
			if f := e.Fighter; f != nil && woundsFor(f.Health, 20) != e.Hurt {
				t.Fatal(id, "looks", e.Hurt, "at", *f)
			}
		}
	}
	if !shown || blows == 0 {
		t.Fatal("no fight", shown, blows)
	}
	if !c.town.Entities[victim].down() && !c.town.Entities[player].down() && c.town.Entities[player].HeldUntil == 0 {
		t.Fatal("nobody won in 80 turns", c.town.Entities[victim].Fighter)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	t.Log("blows", blows, "struck back", answered)
}

// A guard makes someone harder to hit until their next turn, and being busy
// with another makes them easier.
func TestGuardAndFlank(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, victim := brawlTown(t)
	if r := submit(ActionAttack, ActionArgs{Target: victim}); r.Status != "accepted" {
		t.Fatal(r)
	}
	bare := c.town.brawlDefence(player, 0)
	if r := submit(ActionDefend, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r)
	}
	c.town.now = c.clock.Tick()
	if got := c.town.brawlDefence(player, 0); got != bare+guardAdds {
		t.Fatal("guarding is worth", got-bare)
	}
	submit(ActionWait, ActionArgs{})
	c.town.now = c.clock.Tick()
	if got := c.town.brawlDefence(player, 0); got != bare {
		t.Fatal("still guarding", got-bare)
	}
	b := c.town
	other := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != victim && b.Entities[id].aware() {
			other = id
			break
		}
	}
	moveTo(b, victim, Placement{Cell: b.Entities[player].Placement.Cell})
	moveTo(b, other, Placement{Cell: b.Entities[player].Placement.Cell})
	b.now = c.clock.Tick()
	b.Fights = []Fight{{Attacker: other, Victim: victim, Tick: b.now, At: b.Entities[victim].Placement.Cell}}
	if !b.flanked(victim, player) || b.flanked(victim, other) || b.flanked(player, victim) {
		t.Fatal("flanking", b.flanked(victim, player), b.flanked(victim, other), b.flanked(player, victim))
	}
}

// The law has no edge with the pack on: an officer's grip can be shaken off,
// again and again or not at all, and they can be put down.
func TestTheLawCanBeBeaten(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, victim := brawlTown(t)
	b := c.town
	officers := staffOf(b.station())
	for range 10 {
		r := submit(ActionAttack, ActionArgs{Target: victim})
		if r.Status == "accepted" {
			break
		}
		moveTo(c.town, player, Placement{Cell: c.town.Entities[victim].Placement.Cell})
	}
	b = c.town
	p := b.Entities[player]
	p.Hurt, p.Fighter = 0, nil
	b.Entities[player] = p
	free, held := 0, 0
	for n := range int64(200) {
		b.now = 1000 + n
		if b.shakesOff(officers[0], b.Entities[officers[0]], player) {
			free++
		} else {
			held++
		}
	}
	if free == 0 || held == 0 {
		t.Fatal("the grip always goes one way", free, held)
	}
	p.Hurt = downAt
	b.Entities[player] = p
	if b.shakesOff(officers[0], b.Entities[officers[0]], player) {
		t.Fatal("shaken off while down")
	}
}

func TestNoBrawlWithoutThePack(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	for _, p := range []Proposal{{Action: ActionDefend}, {Action: ActionAttack, Args: ActionArgs{Target: c.town.TownsfolkID(1), Body: heavyBlow}}} {
		if r := c.Submit("town/player", spatialProposal(c, "x"+string(p.Action), p.Action, p.Args)); r.Status == "accepted" {
			t.Fatal(p, r)
		}
	}
}

func TestNumbersAndPosition(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, brawlPack(t)).town
	g, err := b.StartCombatSport(2, 0)
	if err != nil {
		t.Fatal(err)
	}
	b = g.town
	a, d := g.sides[0], g.sides[1]
	at := b.Entities[a[0]].Placement.Cell
	beside := b.Entities[d[0]].Placement.Cell
	for _, id := range append(a, d...) {
		moveTo(b, id, Placement{Cell: at})
	}
	if b.flanked(d[0], a[0]) {
		t.Fatal("even square")
	}
	moveTo(b, a[0], Placement{Cell: beside})
	if !b.flanked(d[0], a[0]) || b.flanked(d[0], a[1]) {
		t.Fatal("only the free attacker has the advantage")
	}
	b.practiceSide = nil
	b.Fights = []Fight{{Attacker: a[1], Victim: d[0], Tick: b.now}}
	if !b.flanked(d[0], a[0]) {
		t.Fatal("adjacent reinforcement")
	}
	b.Fights = append(b.Fights, Fight{Attacker: d[1], Victim: a[1], Tick: b.now})
	moveTo(b, a[0], Placement{Cell: at})
	if b.flanked(d[0], a[0]) {
		t.Fatal("defender has help")
	}
	b.Fights[1].Attacker = d[0]
	b.Fights[1].Victim = d[1]
	if !b.flanked(d[0], a[0]) {
		t.Fatal("three against one")
	}
}
