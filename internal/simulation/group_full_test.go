// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"sync"
	"testing"
)

// circles is a full town's scene of two conversations at once: the baker
// checks in on the seated player in the workplace, and someone standing with
// them answers first; the town's own second table (the clerk and the guest,
// out on the street) starts talking in the same turn; the porter stands where
// both are in sight, within earshot of the street table.
type circles struct {
	c                                          *Coordinator
	baker, porter, player, asker, clerk, guest string
	spot, door, table, between                 Placement
}

func fullCircles(t *testing.T, seed int64) circles {
	t.Helper()
	return fullCirclesWith(t, seed, TownTown)
}

// fullCirclesWith is the scene in a town of the given size, with more given
// people (keys "extra-1", "extra-2"…) waiting at home for the test to place.
func fullCirclesWith(t *testing.T, seed int64, size string, extra ...string) circles {
	t.Helper()
	return fullCirclesNear(t, seed, size, nil, extra...)
}

// fullCirclesNear is fullCirclesWith with some of the given people (by key)
// standing by the workplace's circle from the start, so they hear the check-in.
func fullCirclesNear(t *testing.T, seed int64, size string, near []string, extra ...string) circles {
	t.Helper()
	given := []GivenPerson{{Key: "asker"}}
	for _, key := range extra {
		given = append(given, GivenPerson{Key: key})
	}
	c, err := fullTown(TownSetup{Town: size, Given: given}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	upAndAbout(t, c.town)
	s := circles{c: c, player: "town/player", asker: c.town.GivenID("asker")}
	s.baker, s.porter = workerID(t, c.town, 0), workerID(t, c.town, 1)
	s.clerk, s.guest = castID(t, c.town, "clerk"), castID(t, c.town, "guest")
	s.table = c.town.Entities[s.clerk].Placement
	s.spot = Placement{Cell: s.table.Cell} // The circle meets on the street, by the table; the search below finds its square.
	if c.town.Entities[s.guest].Placement != s.table {
		t.Fatal("the second table's pair aren't together", s.table, c.town.Entities[s.guest].Placement)
	}
	s.place(s.baker, s.spot, false)
	s.place(s.porter, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(s.player, s.spot, true)
	for _, key := range near {
		s.place(c.town.GivenID(key), s.spot, false)
	}
	if r := c.Submit(s.baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: s.player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	// Everyone back where the scene needs them, after the town's own turn:
	// the workplace's circle on a street square, the street table's pair at
	// their table if it fits the scene or on the nearest square out of the
	// circle's sight that does, and the porter where both circles are in
	// sight and within earshot. The seed's street decides where; the circle
	// tries its own square first (workplace_floor.go).
	g := c.town.grid(s.spot.Cell.FloorID)
	var squares []Placement
	for y := range g {
		for x := range g[y] {
			at := s.spot
			at.Cell.X, at.Cell.Y = x, y
			if c.town.isFloorCell(at.Cell) {
				squares = append(squares, at)
			}
		}
	}
	seated := c.town.Entities[s.guest].Seated
	found := false
	for _, spot := range append([]Placement{s.spot}, squares...) {
		if found {
			break
		}
		s.place(s.baker, spot, false)
		s.place(s.asker, spot, false)
		s.place(s.player, spot, true)
		for _, table := range append([]Placement{s.table}, squares...) {
			if found {
				break
			}
			if table == spot || !c.town.soundReaches(spot.Cell, table.Cell, murmurReach) { // The other table is within a murmur (resident.go).
				continue
			}
			s.place(s.clerk, table, false)
			s.place(s.guest, table, seated)
			if view, err := c.town.Observe(c.scope, s.clerk); err != nil || view.hasTarget(s.baker) || view.hasTarget(s.player) {
				continue
			}
			for _, at := range squares {
				if at == table || !c.town.soundReaches(table.Cell, at.Cell, conversationReach) || !c.town.soundReaches(spot.Cell, at.Cell, conversationReach) {
					continue
				}
				s.place(s.porter, at, false)
				view, err := c.town.Observe(c.scope, s.porter)
				if err == nil && view.hasTarget(s.baker) && view.hasTarget(s.player) && view.hasTarget(s.clerk) && view.hasTarget(s.guest) {
					s.spot, s.table, s.between, found = spot, table, at, true
					break
				}
			}
		}
	}
	if !found {
		t.Fatal("nowhere sees and hears both circles")
	}
	if c.town.apartFrom(Event{Scope: c.scope, ActorID: s.asker, Payload: EventPayload{Target: s.baker}}, s.clerk, s.guest) == false {
		t.Fatal("the street table can see the workplace's circle")
	}
	return s
}

// place puts someone on a square of the live town, standing or seated.
func (s circles) place(id string, at Placement, seated bool) {
	e := s.c.town.Entities[id]
	e.Placement, e.Seated = at, seated
	// Put there, not walked: the practice workplace's walking practice
	// (endurance.go) would otherwise find a route that misses the square.
	e.WalkedCells = 0
	if seated { // Sitting is resting.
		e.Fatigue, e.Strides = 0, 0
	}
	s.c.town.Entities[id] = e
}

// answerFirst has the asker answer the baker for the player.
func (s circles) answerFirst(t *testing.T) Result {
	t.Helper()
	choices, err := s.c.DialogueChoices(s.asker, s.baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if strings.HasSuffix(choice.Words, "is taking a breather.") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	r := s.c.Submit(s.asker, spatialProposal(s.c, "answer", ActionSpeak, ActionArgs{Target: s.baker, Speech: answer}))
	if r.Status != "accepted" {
		t.Fatal(r)
	}
	return r
}

// sceneRoles maps each scene's coordinator to who plays the practice cast's
// parts in it: the old group tests name named(c.town, "the guest") or "the spare", and in a
// full town those are the scene's given people and the town's own street
// table.
var sceneRoles sync.Map

// sceneExtras are the given people every group scene has waiting at home,
// under the practice parts' names; "teller" plays the old hand-made clerk.
var sceneExtras = []string{"spare", "teller", "calm", "visitor", "zeal", "murmur", "patron"}

// role is who plays the practice part in the scene, as old tests named it.
func role(t *testing.T, c *Coordinator, part string) string {
	t.Helper()
	parts, ok := sceneRoles.Load(c)
	if !ok {
		t.Fatal("not a group scene")
	}
	id, ok := parts.(map[string]string)[part]
	if !ok {
		t.Fatalf("no one plays %q in the scene", part)
	}
	return id
}

// remember records who plays each part in the scene.
func (s circles) remember() {
	parts := map[string]string{
		"baker": s.baker, "porter": s.porter, "player": s.player, "guest": s.asker,
		"customer": s.clerk, "neighbor": s.guest, "door": "town/door",
	}
	for _, key := range sceneExtras {
		if id := s.c.town.GivenID(key); id != "" {
			parts[key] = id
		}
	}
	parts["clerk"] = parts["teller"]
	sceneRoles.Store(s.c, parts)
	sceneTables.Store(s.c, s.table)
	sceneBetween.Store(s.c, s.between)
}

// sceneBetween is where each scene's bystander sees and hears both circles.
var sceneBetween sync.Map

// betweenCircles is the square that sees and hears both circles.
func betweenCircles(t *testing.T, c *Coordinator) Placement {
	t.Helper()
	at, ok := sceneBetween.Load(c)
	if !ok {
		t.Fatal("not a group scene")
	}
	return at.(Placement)
}

// sceneTables is where each scene's other table is.
var sceneTables sync.Map

// standTable puts the street table's pair back at their table, standing, as
// the old tests' other table stood still: in a full town the table's guest
// rests between turns, and two voices starting at once are missed. A scene
// made with overlap keeps the guest seated.
func standTable(t *testing.T, c *Coordinator) {
	t.Helper()
	at, ok := sceneTables.Load(c)
	if !ok {
		t.Fatal("not a group scene")
	}
	_, overlap := sceneOverlap.Load(c)
	putAt(c, role(t, c, "customer"), at.(Placement), false)
	putAt(c, role(t, c, "neighbor"), at.(Placement), overlap)
}

// sceneSubmit is c.Submit for the old group tests. Their hand-made people
// stood still between moves; a full town's given people go about their day.
// So straight after each move, anyone in the scene other than the baker, the
// porter, the player and whoever acted is put back where they stood, and the
// street table's pair stand at their table.
func sceneSubmit(t *testing.T, c *Coordinator, actor string, p Proposal) Result {
	t.Helper()
	parts, ok := sceneRoles.Load(c)
	if !ok {
		t.Fatal("not a group scene")
	}
	standTable(t, c)
	before := map[string]SpatialEntity{}
	for part, id := range parts.(map[string]string) {
		switch part {
		case "baker", "porter", "player", "door":
		default:
			before[id] = c.town.Entities[id]
		}
	}
	r := c.Submit(actor, p)
	for id, was := range before {
		if now := c.town.Entities[id]; id != actor && (now.Placement != was.Placement || now.Seated != was.Seated) {
			putAt(c, id, was.Placement, was.Seated)
		}
	}
	standTable(t, c)
	return r
}

// sceneOverlap holds the scenes whose other table starts at once.
var sceneOverlap sync.Map

// putAt puts someone on a square, standing or seated, as the old tests made
// their hand-made people there.
func putAt(c *Coordinator, id string, at Placement, seated bool) {
	e := c.town.Entities[id]
	e.Placement, e.Seated, e.WalkedCells = at, seated, 0
	if seated { // Sitting is resting.
		e.Fatigue, e.Strides = 0, 0
	}
	c.town.Entities[id] = e
}

// breatherWords is "… is taking a breather." about someone in the scene.
func breatherWords(t *testing.T, c *Coordinator, part string) string {
	t.Helper()
	return c.town.theWhoCap(c.town.Entities[role(t, c, part)].Name) + " is taking a breather."
}

// fullResidentBetween is residentBetween on a full town: the baker checks in
// on the seated player, the asker (the old guest) answers first, and the
// street table starts talking in the same turn. The porter stands where both
// are in sight and the street table within earshot. With overlap, the
// table's guest is seated and both start at once; weighted, the porter is
// already occupied, with "calm" beside them; spare, the spare sits by the
// circle.
func fullResidentBetween(t *testing.T, overlap, weighted, spare bool) *Coordinator {
	t.Helper()
	var near []string
	if spare {
		near = []string{"spare"}
	}
	s := fullCirclesNear(t, 42, TownLarge, near, sceneExtras...)
	c := s.c
	s.remember()
	if spare {
		s.place(c.town.GivenID("spare"), s.spot, false)
	}
	if overlap {
		sceneOverlap.Store(c, true)
	}
	standTable(t, c)
	if weighted {
		who := c.town.Entities[s.porter]
		who.Occupied = true
		c.town.Entities[s.porter] = who
		s.place(c.town.GivenID("calm"), who.Placement, false)
	}
	r := s.answerFirst(t)
	t.Log(r.Message)
	return c
}

// yieldWords is how the street table's yield is told: its guest let the
// clerk speak first.
func yieldWords(t *testing.T, c *Coordinator) string {
	t.Helper()
	return c.town.theWhoCap(c.town.Entities[role(t, c, "neighbor")].Name) + " let " + c.town.pronounObject(role(t, c, "customer")) + " go first."
}

// checkInAccount reports whether a reply is someone's own account of a
// check-in. The old tests expected the baker's check-in with the player; in
// a full town the workers also check in on each other between turns, and the
// baker may tell that one, the newest.
func checkInAccount(reply string) bool {
	return strings.Contains(reply, "You checked in on me. I told you I felt fine.") ||
		(strings.Contains(reply, "I checked in on") && strings.Contains(reply, " felt fine."))
}

// separateScene says who in a full town listens to the other table, for the
// tests that once used the practice town's separateCircle: an overlapping
// start, a bystander between the circles, someone who sees the table from
// beyond earshot, someone whose attention is on the workplace's circle, someone
// who hears words without seeing who spoke, and someone who hears only a
// murmur.
type separateScene struct {
	overlap, between, far, attend, fragment, murmur bool
}

// fullSeparateCircle is the workplace's check-in and the street table starting
// at once, as on the practice town: the person asked steps over to the
// street table before anyone answers, and someone else answers for them.
// The parts: "porter" is the person asked, now beside the other table;
// "player" answers for them; "customer" and "neighbor" are the street
// table's clerk and guest; "guest" is the bystander between the circles, and
// "zeal", "visitor" and "murmur" the listeners further off.
func fullSeparateCircle(t *testing.T, scene separateScene) *Coordinator {
	t.Helper()
	var near []string
	if scene.between {
		near = []string{"spare"}
	}
	s := fullCirclesNear(t, 42, TownLarge, near, sceneExtras...)
	c := s.c
	parts := map[string]string{
		"baker": s.baker, "porter": s.player, "player": s.asker,
		"customer": s.clerk, "neighbor": s.guest, "door": "town/door",
	}
	for _, key := range sceneExtras {
		parts[key] = c.town.GivenID(key)
	}
	parts["guest"], parts["clerk"] = parts["spare"], parts["teller"]
	sceneRoles.Store(c, parts)
	sceneTables.Store(c, s.table)
	sceneBetween.Store(c, s.between)
	if scene.overlap {
		sceneOverlap.Store(c, true)
	}
	// The workplace's porter goes to the far end of the street, out of the scene.
	g := c.town.grid(s.spot.Cell.FloorID)
	var squares []Placement
	for y := range g {
		for x := range g[y] {
			at := s.spot
			at.Cell.X, at.Cell.Y = x, y
			if c.town.isFloorCell(at.Cell) {
				squares = append(squares, at)
			}
		}
	}
	gone := squares[len(squares)-1]
	putAt(c, s.porter, gone, false)
	if scene.between {
		putAt(c, parts["guest"], s.between, false)
	}
	// fits puts a listener on the first square that suits them.
	fits := func(key string, table Placement, suits func(at Placement, view Observation) bool) bool {
		id := parts[key]
		for _, at := range squares {
			if at == table || at == s.between || at == gone {
				continue
			}
			putAt(c, id, at, false)
			view, err := c.town.Observe(c.scope, id)
			if err == nil && suits(at, view) {
				return true
			}
		}
		return false
	}
	if scene.attend {
		who := c.town.Entities[parts["zeal"]]
		who.Attention = s.baker
		c.town.Entities[parts["zeal"]] = who
	}
	// The street table stays where it is if every listener the scene needs
	// finds a square; if not, the next square out of the workplace circle's
	// sight is tried as the other table.
	tables := append([]Placement{s.table}, squares...)
	if scene.between {
		tables = tables[:1]
	}
	found := false
	for _, table := range tables {
		if table == s.between || table == gone {
			continue
		}
		putAt(c, s.player, table, false)
		sceneTables.Store(c, table)
		standTable(t, c)
		if view, err := c.town.Observe(c.scope, s.player); err != nil || view.hasTarget(s.baker) || view.hasTarget(s.asker) {
			continue
		}
		sees := func(view Observation) bool { return view.hasTarget(s.clerk) && view.hasTarget(s.guest) }
		hears := func(at Placement, reach int) bool { return c.town.soundReaches(table.Cell, at.Cell, reach) }
		if scene.far && !fits("zeal", table, func(at Placement, view Observation) bool {
			return sees(view) && !hears(at, conversationReach+1)
		}) {
			continue
		}
		if scene.attend && !fits("zeal", table, func(at Placement, view Observation) bool {
			return sees(view) && hears(at, conversationReach)
		}) {
			continue
		}
		if scene.fragment && !fits("visitor", table, func(at Placement, view Observation) bool {
			return !view.hasTarget(s.clerk) && hears(at, fragmentReach)
		}) {
			continue
		}
		if scene.murmur && !fits("murmur", table, func(at Placement, view Observation) bool {
			return !view.hasTarget(s.clerk) && !hears(at, fragmentReach) && hears(at, murmurReach)
		}) {
			continue
		}
		found = true
		break
	}
	if !found {
		t.Fatal("no other table that suits the scene's listeners")
	}
	s.answerFirst(t)
	return c
}

// cast puts the scene's people into a line written for the practice town's
// cast: "the customer" becomes named(c.town, "the clerk"), "the porter" the player, and so
// on, and "let them go first" takes the speaker's own pronoun.
func cast(t *testing.T, c *Coordinator, line string) string {
	t.Helper()
	parts, ok := sceneRoles.Load(c)
	if !ok {
		t.Fatal("not a group scene")
	}
	names := map[string]string{}
	for part, id := range parts.(map[string]string) {
		if e, ok := c.town.Entities[id]; ok && part != "door" {
			names[part] = e.Name
		}
	}
	line = strings.ReplaceAll(line, "let them go first", "let "+c.town.pronounObject(parts.(map[string]string)["customer"])+" go first")
	var out strings.Builder
	for i := 0; i < len(line); {
		matched := false
		for _, the := range []string{"the ", "The "} {
			if !strings.HasPrefix(line[i:], the) {
				continue
			}
			rest := line[i+len(the):]
			for part, name := range names {
				if strings.HasPrefix(rest, part) && (len(rest) == len(part) || !isWordByte(rest[len(part)])) {
					if the == "The " {
						out.WriteString(c.town.theWhoCap(name))
					} else {
						out.WriteString(c.town.theWho(name))
					}
					i += len(the) + len(part)
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			out.WriteByte(line[i])
			i++
		}
	}
	return out.String()
}

func isWordByte(b byte) bool {
	return b == '_' || b == '-' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// Someone with a name of their own is spoken of by it, without "the": the
// check-in lines were written for the practice cast ("the spare"), and in a
// full town read "The Arjun Farah is taking a breather."
func TestNamedPeopleTakeNoThe(t *testing.T) {
	t.Parallel()
	s := fullCirclesWith(t, 42, TownLarge, "spare")
	c := s.c
	spare := c.town.GivenID("spare")
	name := c.town.Entities[spare].Name
	s.place(s.player, s.spot, false)
	s.place(s.asker, s.spot, false)
	s.place(spare, s.spot, true)
	r := c.Submit(s.player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "\n"+name+" doesn't answer straight away.") {
		t.Fatal(r)
	}
	choices, err := c.DialogueChoices(s.asker, s.player)
	if err != nil {
		t.Fatal(err)
	}
	offer := ""
	for _, choice := range choices {
		if strings.HasSuffix(choice.Words, "is taking a breather.") {
			offer = choice.Words
		}
	}
	if offer != name+" is taking a breather." {
		t.Fatal(offer, choices)
	}
	pages, err := c.Journal(s.asker)
	if err != nil {
		t.Fatal(err)
	}
	if text := journalSpeech(pages); !strings.Contains(text, "I heard the player ask "+name+" how") || strings.Contains(text, "the "+name) {
		t.Fatal(text)
	}
	t.Log(name, "|", offer)
}

// With the street table out of hearing, nobody farther off takes its place:
// before, a pair in a house down the street did.
func TestNoOtherTableOutOfHearing(t *testing.T) {
	t.Parallel()
	s := fullCircles(t, 42)
	b := s.c.town
	far := s.table
	for y, row := range b.grid(far.Cell.FloorID) { // The open square farthest off.
		for x := range row {
			at := CellPosition{FloorID: far.Cell.FloorID, X: x, Y: y}
			if b.isFloorCell(at) && manhattanDistance(at, s.spot.Cell) > manhattanDistance(far.Cell, s.spot.Cell) {
				far.Cell = at
			}
		}
	}
	if b.soundReaches(s.spot.Cell, far.Cell, murmurReach) {
		t.Fatal("the whole street is within hearing", far)
	}
	before := len(s.c.History()) // The scene was set with the two tables close.
	s.place(s.clerk, far, false)
	s.place(s.guest, far, true)
	s.answerFirst(t)
	b = s.c.town
	asides := 0
	for _, e := range s.c.History()[before:] {
		if e.Kind != "actors_conversed" || e.Payload.Dialogue.Statement.Intent != "aside" {
			continue
		}
		asides++
		t.Log("aside", e.ActorID, e.Payload.Target, b.Entities[e.ActorID].Placement)
		for _, id := range []string{e.ActorID, e.Payload.Target} {
			if !b.soundReaches(s.spot.Cell, b.Entities[id].Placement.Cell, murmurReach) {
				t.Fatal(id, "spoke at the other table from out of hearing", b.Entities[id].Placement)
			}
		}
	}
	t.Log(asides, "asides within hearing")
}

// The other table is the one nearby. Before, the second circle was the
// first two people anywhere in town who couldn't see the first: on seed 42,
// two neighbours in a house down the street said "Hello from the other table."
func TestTheOtherTableIsNearby(t *testing.T) {
	t.Parallel()
	s := fullCircles(t, 42)
	s.answerFirst(t)
	b := s.c.town
	var asides []Event
	for _, e := range s.c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Statement.Intent == "aside" {
			asides = append(asides, e)
		}
	}
	if len(asides) == 0 {
		t.Fatal("nobody spoke at the other table")
	}
	for _, e := range asides {
		if pair := []string{e.ActorID, e.Payload.Target}; !slices.Contains(pair, s.clerk) || !slices.Contains(pair, s.guest) {
			t.Fatal("someone else spoke at the other table", pair)
		}
	}
	for _, id := range []string{s.clerk, s.guest} {
		if !b.soundReaches(s.spot.Cell, b.Entities[id].Placement.Cell, murmurReach) {
			t.Fatal(id, "spoke at the other table from out of hearing", b.Entities[id].Placement)
		}
	}
	pages, err := s.c.Journal(s.porter)
	if err != nil {
		t.Fatal(err)
	}
	if text := journalSpeech(pages); !strings.Contains(text, named(b, "The clerk and the guest spoke at once. I missed what they said.")) {
		t.Fatal(text)
	}
}
