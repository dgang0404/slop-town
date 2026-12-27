// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
)

// Townsfolk go to sit at the table for company, the outgoing for the street
// air too: on seed 42's village, someone sits down with the pair in the first
// three days (step 3, part 2).
func TestTownsfolkSitAtTheTable(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	sat := map[string]bool{}
	for tick := int64(1); tick < 3*minutesPerDay && len(sat) == 0; tick++ {
		waitUntilTick(t, c, tick)
		for _, id := range c.town.tableCircle() {
			if c.town.isTownsfolk(id) {
				sat[c.town.Entities[id].Name] = true
			}
		}
	}
	if len(sat) == 0 {
		t.Fatal("nobody sat at the table in three days")
	}
	t.Log("sat at the table by tick", c.clock.Tick(), sat)
}

// A café's, a tea room's or a pub's table is the room: anyone sitting down
// in it is at the table, and two of them talk there as at the street's
// (step 3, part 2c).
func TestTeaRoomHasATable(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	var room *Business
	for seed := int64(1); room == nil && seed < 60; seed++ { // A village whose seed gave it a tea room.
		c = villageAt(t, Easy, seed)
		for i := range c.town.Businesses {
			if c.town.Businesses[i].Kind == "tea-room" {
				room = &c.town.Businesses[i]
			}
		}
	}
	b := c.town
	if room == nil || !b.hasTable(room.FloorID) || len(b.tables()) < 2 {
		t.Fatal("no village has a tea room table")
	}
	street := b.tableCircle()
	first, second := b.TownsfolkID(1), b.TownsfolkID(2)
	for _, id := range []string{first, second} {
		e := b.Entities[id]
		e.Placement, e.Seated = Placement{Cell: room.Entry}, true
		b.Entities[id] = e
	}
	if !b.atTheTable(b.Entities[first]) || len(b.circleOf(first)) != 2 || !slices.Equal(b.tableCircle(), street) {
		t.Fatal(b.circleOf(first), b.tableCircle())
	}
	if label, _, _ := b.catalogEntityAppearance(first, b.Entities[first], true); label != b.Entities[first].Name+" sitting at the table" {
		t.Fatal(label)
	}
	tea := b.tables()[1]
	if a, z, ok := b.tablePair(Event{ActorID: b.playerID(), Tick: 5}, tea); !ok || !slices.Equal(slices.Sorted(slices.Values([]string{a, z})), []string{first, second}) {
		t.Fatal(a, z, ok)
	}
	talk := b.tableTalk(Event{Scope: Scope{"town", "main"}, ActorID: b.playerID(), Tick: 5}, tea)
	if talk.entityID != first && talk.entityID != second {
		t.Fatal(talk.kind, talk.entityID)
	}
}

// Townsfolk choose a tea room for its table and talk there: in seed 1's
// large town, by noon on the first day.
func TestTownsfolkTalkAtTheTeaRoomTable(t *testing.T) {
	if testing.Short() {
		t.Skip("a large town's morning")
	}
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	sat, talked := 0, 0
	for c.clock.Tick() < 6*60 && talked == 0 { // Until one in the afternoon.
		before := len(c.events)
		waitUntilTick(t, c, c.clock.Tick()+1)
		b := c.town
		for _, ev := range c.events[before:] {
			e := b.Entities[ev.ActorID]
			if t, ok := b.tableOf(e); !ok || t.street {
				continue
			}
			switch ev.Kind {
			case "actor_rested":
				sat++
			case "actors_conversed":
				talked++
			}
		}
	}
	if sat == 0 || talked == 0 {
		t.Fatal("sat", sat, "talked", talked)
	}
}

// The workplace's staff, done with their shift, go out by need like anyone,
// then home, and are back at work the next morning (step 3, part 3).
func TestTheStaffHaveAnEvening(t *testing.T) {
	t.Parallel()
	left := 0
	for _, seed := range []int64{42, 7, 11} {
		c := villageAt(t, Easy, seed)
		prefix := url.PathEscape(c.town.WorldID) + "/"
		away, back := map[string]bool{}, map[string]bool{}
		for c.clock.Tick() < 33*60 { // Until four the next afternoon: a pub opens late.
			waitUntilTick(t, c, c.clock.Tick()+1)
			b := c.town
			tick := c.clock.Tick()
			for _, post := range b.staffPosts() {
				id := prefix + post.LocalID()
				e := b.Entities[id]
				opens, end, _, _ := b.workShift(id)
				minute := b.ClockMinute(tick)
				switch {
				case townDay(tick) == 1 && minute >= end+60 && !away[id] && !b.atWork(e.Placement.Cell):
					away[id] = true
					left++
					t.Log(seed, e.Name, "away from work at", minute, "out:", e.Outing, "home:", b.homeAt(e.Placement.Cell) == b.homeOf(id))
				case townDay(tick) == 2 && away[id] && !back[id] && b.atWork(e.Placement.Cell) && minute < 10*60+max(0, opens-9*60):
					back[id] = true
					t.Log(seed, e.Name, "back at work at", minute)
				}
			}
		}
		for id := range away {
			if !back[id] && !c.town.offWork(id, 2) { // Unless it's their day off.
				t.Error(seed, id, "never came back to work")
			}
		}
		if err := c.town.Validate(); err != nil {
			t.Fatal(seed, err)
		}
	}
	if left == 0 {
		t.Fatal("nobody left work after their shift")
	}
}

// The workplace's staff have days off like anyone, while someone else there
// is working, and spend them out by need (step 3, part 3).
func TestTheStaffHaveDaysOff(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	var off []string
	for day := int64(1); day <= 7; day++ {
		working := 0
		for _, post := range b.staffPosts() {
			id := prefix + post.LocalID()
			if b.offWork(id, day) {
				off = append(off, fmt.Sprint(day, " ", b.Entities[id].Name))
			} else {
				working++
			}
		}
		if working == 0 {
			t.Fatal("nobody at work on day", day)
		}
	}
	t.Log("days off:", off)
	if len(off) == 0 {
		t.Fatal("the staff never have a day off")
	}
	// Follow the first day off: never at work, and out of the house.
	var who string
	var day int64
	fmt.Sscan(off[0], &day)
	for _, post := range b.staffPosts() {
		if id := prefix + post.LocalID(); b.offWork(id, day) {
			who = id
		}
	}
	out := false
	for c.clock.Tick() < (day-1)*minutesPerDay+14*60 { // Until nine that evening.
		waitUntilTick(t, c, c.clock.Tick()+1)
		tick := c.clock.Tick()
		if townDay(tick) != day {
			continue
		}
		e := c.town.Entities[who]
		if c.town.onDutyAt(who, tick) != "" { // At the table or in the shop as anyone may be, but not at their post.
			t.Fatal(e.Name, "went to work on a day off at", b.ClockMinute(tick))
		}
		if b.homeAt(e.Placement.Cell) != b.homeOf(who) && !out {
			out = true
			t.Log(e.Name, "out at", b.ClockMinute(tick), "for", e.Outing)
		}
	}
	if !out {
		t.Error("stayed in all day off")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Whoever sits at the table talks there: with the guest gone home, a
// townsperson who sat down talks with the clerk (step 3, part 2).
func TestAnyoneAtTheTableTalks(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	upAndAbout(t, b)
	prefix := url.PathEscape(b.WorldID) + "/"
	spot, ok := b.tableSpot()
	if !ok {
		t.Fatal("no table")
	}
	guest := b.Entities[prefix+"guest"]
	guest.Placement, guest.Seated = Placement{Cell: b.homeOf(prefix + "guest").Outside}, false
	b.Entities[prefix+"guest"] = guest
	neighbour := b.TownsfolkID(1)
	n := b.Entities[neighbour]
	n.Placement, n.Seated = spot, true
	b.Entities[neighbour] = n
	first, second, ok := b.tablePair(Event{ActorID: b.playerID(), Tick: 5}, b.tables()[0])
	if !ok || first != prefix+"clerk" || second != neighbour || !b.atTheTable(b.Entities[neighbour]) || b.atTheTable(b.Entities[prefix+"guest"]) {
		t.Fatal(first, second, ok)
	}
	var talk spatialEffect
	for tick := int64(5); talk.kind == "" && tick < 5+10*60; tick++ { // They don't talk every minute (second_table.go).
		talk = b.tableTalk(Event{Scope: Scope{"town", "main"}, ActorID: b.playerID(), Tick: tick}, b.tables()[0])
	}
	if talk.kind != "actors_conversed" || (talk.entityID != first && talk.entityID != second) {
		t.Fatal(talk.kind, talk.entityID)
	}
	t.Log(talk.entityID, "spoke to", talk.payload.Target, ":", talk.message)
}

// Someone who keeps the street's table, dealt into a game there, plays their
// hands, so the game ends and nobody is kept at the table for good (step 3,
// part 2c): they're home that evening.
func TestTheRegularsPlayTheirHands(t *testing.T) {
	t.Parallel()
	c := townWith(t, 37, TownTown, 0, -1, nil)
	awayFromIt(c)
	waitUntilTick(t, c, tickAt(1, 11*60))
	b := c.town
	b.now = c.clock.Tick()
	upAndAbout(t, b)
	awayFromIt(c)
	clerk, free := b.worldPrefix()+"clerk", freeTownspeople(b)
	i := slices.IndexFunc(free, func(id string) bool { return b.footballFree(id, b.now) })
	if i < 0 {
		t.Fatal("nobody is free for cards")
	}
	dealer := free[i]
	for _, id := range []string{clerk, dealer} {
		withTraits(b, id, func(e *SpatialEntity) { e.Money = int64(b.pokerReserve() + 4*b.pokerStake()) })
	}
	moveTo(b, dealer, Placement{Cell: b.Entities[clerk].Placement.Cell})
	dealt := false
	for range 200 {
		if effect, fail := b.offerPoker(dealer); fail == nil && effect.payload.Poker != nil {
			effect.payload.Poker.TownGame = true
			b.installPoker(effect.payload.Poker, b.now)
			dealt = b.Poker != nil
			break
		}
		b.now++
	}
	if !dealt {
		t.Fatal("no hand was dealt")
	}
	seats := slices.Clone(b.Poker.Seats)
	if !slices.ContainsFunc(seats, b.keepsTable) {
		t.Fatal("neither regular is in the game", seats)
	}
	waitUntilTick(t, c, tickAt(1, 22*60))
	b = c.town
	if b.Poker != nil && slices.Equal(b.Poker.Seats, seats) {
		t.Fatal("the hand never ended", b.Poker)
	}
	for _, role := range tableRoles {
		if id := b.worldPrefix() + role; b.atTheTable(b.Entities[id]) {
			t.Fatal(role, "is still at the table at ten in the evening")
		}
	}
}

// After the table, the two who keep it go out like anyone, by what presses
// most, before they go home: a shop, the street's end, someone they're fond
// of, or straight home (step 3, part 2c). Over a few towns' first afternoons
// at least one goes somewhere first, and the saves stay sound.
func TestThePairGoOutAfterTheTable(t *testing.T) {
	t.Parallel()
	went := 0
	for _, seed := range []int64{42, 7, 11} {
		c := villageAt(t, Easy, seed)
		prefix := url.PathEscape(c.town.WorldID) + "/"
		chose := map[string]string{}
		for c.clock.Tick() < tickAt(1, 19*60) { // Until seven in the evening.
			waitUntilTick(t, c, c.clock.Tick()+1)
			b := c.town
			for _, role := range tableRoles {
				id := prefix + role
				e := b.Entities[id]
				if e.OutingDay == 1 && chose[role] == "" {
					chose[role] = e.Outing
					t.Log(seed, e.Name, "chose", e.Outing, "at", b.ClockMinute(c.clock.Tick()))
				}
				if e.OutingDay == 1 && e.Outing != outingHome && e.VisitedDay == 1 && chose[role] != "arrived" {
					t.Log(seed, e.Name, "got to", e.Outing, "at", b.ClockMinute(c.clock.Tick()))
					chose[role] = "arrived"
					went++
				}
			}
		}
		b := c.town
		for _, role := range tableRoles {
			id := prefix + role
			if !b.keepsTable(id) || chose[role] == "" {
				t.Fatal(seed, role, "chose nothing after the table")
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
	}
	if went == 0 {
		t.Fatal("nobody went anywhere after the table")
	}
}

// The two at the table keep it until a time of their own each afternoon, then
// go home, and are back the next morning (docs/plans/full-town-cleanup.md,
// step 3, part 2).
func TestTheTableEmptiesInTheAfternoon(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town // Read again after each wait: the coordinator keeps a new copy.
	prefix := url.PathEscape(b.WorldID) + "/"
	left := map[string]int64{}
	for _, role := range tableRoles {
		id := prefix + role
		for tick := int64(0); tick < minutesPerDay; tick++ {
			if b.tableDayOver(id, tick) {
				left[role] = b.ClockMinute(tick)
				break
			}
		}
		if left[role] < tableLeavesFrom || left[role] >= tableLeavesFrom+tableLeavesRange {
			t.Fatal(role, "leaves at", left[role])
		}
	}
	t.Log("they leave the table at minutes", left)
	waitUntilTick(t, c, tickAt(1, 19*60)) // Seven in the evening.
	b = c.town
	for _, role := range tableRoles {
		if e := b.Entities[prefix+role]; b.atTheTable(e) || b.homeAt(e.Placement.Cell) != b.homeOf(prefix+role) {
			t.Fatal(role, "isn't home by evening", e.Placement)
		}
	}
	waitUntilTick(t, c, tickAt(2, 11*60)) // Eleven the next morning.
	b = c.town
	for _, role := range tableRoles {
		if e := b.Entities[prefix+role]; !b.atTheTable(e) {
			t.Fatal(role, "isn't back at the table", e.Placement)
		}
	}
}
