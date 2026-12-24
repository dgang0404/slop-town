// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func likeALot(b *Town, id, other string) {
	e := b.Entities[id]
	e.Affection = setLevel(e.Affection, other, likedLevel)
	e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, other, b.affectionStep())
	b.Entities[id] = e
}

func firstUnattached(b *Town) string {
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.courtshipFree(id) {
			return id
		}
	}
	return ""
}

func TestCourtshipGrowsOneWay(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	a := firstUnattached(b)
	other := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != a && b.courtshipFree(id) && !b.isFamily(a, id) {
			other = id
			break
		}
	}
	if a == "" || other == "" {
		t.Fatal("need two unattached grown-ups")
	}
	likeALot(b, other, a)
	likeALot(b, a, other)
	withTraits(b, a, func(e *SpatialEntity) { e.Attraction = "any"; e.Careful, e.Goal, e.GoalMet = 9, "", 0 })
	careful := 0
	for day := int64(1); day <= 40; day++ {
		e := b.Entities[a]
		e.DrawnDay = nil
		b.Entities[a] = e
		b.growClose(a, other, day)
		careful += b.Entities[a].DrawnTo[other]
	}
	e := b.Entities[a]
	e.DrawnTo, e.DrawnDay, e.DrawnMet, e.DrawnFade = nil, nil, nil, nil
	b.Entities[a] = e
	withTraits(b, a, func(e *SpatialEntity) { e.Careful = 2 })
	easy := 0
	for day := int64(1); day <= 40; day++ {
		e := b.Entities[a]
		e.DrawnDay = nil
		b.Entities[a] = e
		b.growClose(a, other, day)
		easy += b.Entities[a].DrawnTo[other]
	}
	if careful == 0 || easy == 0 || careful >= easy {
		t.Fatal("careful should grow slower", careful, easy)
	}
	if b.Entities[other].DrawnTo[a] != 0 {
		t.Fatal("the feeling is one-way")
	}
	likeALot(b, a, other)
	withTraits(b, a, func(e *SpatialEntity) { e.Careful, e.Goal = 5, goalLove })
	e = b.Entities[a]
	e.DrawnTo, e.DrawnDay, e.DrawnMet, e.DrawnFade, e.GoalMet = nil, nil, nil, nil, 0
	b.Entities[a] = e
	hopeful := 0
	for day := int64(1); day <= 40; day++ {
		e := b.Entities[a]
		e.DrawnDay = nil
		b.Entities[a] = e
		b.growClose(a, other, day)
		hopeful += b.Entities[a].DrawnTo[other]
	}
	if hopeful <= careful {
		t.Fatal("hoping to find love should grow more readily", hopeful, careful)
	}
}

func TestNewCouplesCanDrift(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	a, other := firstUnattached(b), ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != a && b.courtshipFree(id) && !b.isFamily(a, id) {
			other = id
			break
		}
	}
	b.beginWalkingOut(a, other, 2)
	ea, eo := b.Entities[a], b.Entities[other]
	ea.DrawnTo, eo.DrawnTo = nil, nil
	ea.DrawnMet = map[string]int64{other: 2}
	eo.DrawnMet = map[string]int64{a: 2}
	b.Entities[a], b.Entities[other] = ea, eo
	b.now = tickAt(20, 8*60)
	b.fadeDrawn(b.now)
	if b.Entities[a].Partner != "" || b.Entities[other].Partner != "" {
		t.Fatal("they should have drifted", b.Entities[a].Partner)
	}
}

func TestWalkOutIsAChoiceSeenAndSaved(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	upAndAbout(t, b)
	other := ""
	for _, id := range freeTownspeople(b) {
		if b.courtshipFree(id) && b.canFancy(player, id) && b.canFancy(id, player) {
			other = id
			break
		}
	}
	if other == "" || !b.courtshipFree(player) {
		t.Fatal("need someone free")
	}
	likeALot(b, player, other)
	likeALot(b, other, player)
	at := b.Entities[player].Placement.Cell
	moveTo(b, other, Placement{Cell: at})
	view, err := c.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	if _, fail := b.planWalkOut(view, b.Entities[player], Proposal{Args: ActionArgs{Target: other}}); fail == nil {
		t.Fatal("walking out with someone they've never been out with")
	}
	for id, to := range map[string]string{player: other, other: player} { // They've been out once, and are drawn to each other.
		withTraits(b, id, func(e *SpatialEntity) {
			e.DrawnTo, e.DrawnMet = map[string]int{to: maxDrawn}, map[string]int64{to: 1}
			e.Bonds = map[string]Bond{to: {LastDate: 1}}
		})
	}
	day := int64(0)
	for d := int64(1); d <= 80; d++ {
		if b.acceptsWalkOut(other, player, d) {
			day = d
			break
		}
	}
	if day == 0 {
		t.Fatal("they never say yes")
	}
	b.now = tickAt(day, 12*60)
	view, err = c.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	effect, fail := b.planWalkOut(view, b.Entities[player], Proposal{Args: ActionArgs{Target: other}})
	b.beginWalkingOut(player, other, day)
	if fail != nil || effect.kind != "walked_out" || b.Entities[player].Partner != other || b.Entities[other].Partner != player {
		t.Fatal(fail, effect.kind, b.Entities[player].Partner, b.Entities[other].Partner)
	}
	if numberIn(effect.message) || !strings.Contains(effect.message, "walking out") {
		t.Fatal(effect.message)
	}
	// The player reads "You and …", never their own name; the record others
	// see keeps both names (owner's read of the talk printouts).
	if !strings.Contains(effect.message, "You and "+b.personName(other)+" start walking out") || strings.Contains(effect.message, b.personName(player)) ||
		!strings.Contains(effect.payload.Body, b.personName(player)) {
		t.Fatal(effect.message, "|", effect.payload.Body)
	}
	if got := b.walkOutToldLine(other, player); !strings.HasPrefix(got, "You and "+b.personName(other)) {
		t.Fatal("the other way round:", got)
	}
	line := b.WalkOutSightLine(player, other)
	if !strings.Contains(line, "walking out together") || numberIn(line) {
		t.Fatal(line)
	}
	watcher := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != other {
			watcher = id
			break
		}
	}
	moveTo(b, watcher, Placement{Cell: at})
	b.now = 1
	b.recordWitnesses(Event{Scope: c.scope, Tick: 1, Sequence: 900001, ActorID: player, Kind: "walked_out", Payload: EventPayload{Target: other}})
	seen := 0
	for _, entry := range b.Notebooks[watcher] {
		if entry.Action == ActionWalkOut && entry.Subject == player && entry.Target == other {
			seen++
		}
	}
	if seen != 1 {
		t.Fatal("someone close enough should see them", seen, b.Notebooks[watcher])
	}
	for _, owner := range []string{player, other} {
		for _, entry := range b.Notebooks[owner] {
			if entry.Action == ActionWalkOut {
				t.Fatal("the couple does not note themselves", owner)
			}
		}
	}
	b.Notebooks = nil
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	snap, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(snap, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Entities[player].Partner != other || restored.Entities[other].WalkedDay != day {
		t.Fatal("save", restored.Entities[player].Partner, restored.Entities[other].WalkedDay)
	}
}
