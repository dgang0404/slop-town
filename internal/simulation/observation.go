// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Observe reads the current scene without submitting a request or advancing time.
func (c *Coordinator) Observe(actorID string) (Observation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.Observe(c.scope, actorID)
}

// Scene carries live presentation details separately from the versioned observation in a receipt.
type Scene struct {
	NamedText string   `json:"-"` // Keep names if the sentences will be read out of order.
	Hobbies   []string // The observing character’s own interests, without skill levels.
	Observation
	MailBook      ContactBook
	PhoneBook     ContactBook
	UnreadLetters int
	ActionTarget  string      // Resolved object of the observer's action. Empty on a look.
	tick          int64       // The timeline's time it was seen at.
	Music         []HeardSong // What can be heard playing from where the observer is, nearest first (songs.go).
	Purse         string      // The observer's money, counted, or "" without money (money.go).
	Date          TownDate
	TimeOfDay     string           // A rough time of day on the minute clock, such as “early morning”.
	You           AboutYou         // Who the observer is: name, age, birthday and address (birthdays.go).
	Clock         string           // The time on the minute clock, as “3:40”, or "".
	Difficulty    string           // The difficulty this timeline was started on.
	Kinda         bool             // Whether it was chosen as a kinda level (difficulty.go).
	KnownBefore   []ObservedTarget // People the observer knew before the story began.
	HomeStory     string           // Why the observer lives where they do, if their home has a story.
	HomeHost      string           // Whose place the observer stays in, if it isn't their own.
	Places        []string         // Places the observer has been into, for fast travel.
	TownMap       *TownMap         // The town's streets and the places on them the observer knows (town_map.go).
	Game          *GameBoard       // The card game the observer is seated at, as they see it (game_board.go).
	Things        []CollectedThing // What the observer has, for the collection viewer (collection.go).
	FastTravel    bool             // Whether this level allows fast travel.
	Tasks         []string         // Requests the observer has heard and not yet done.
	DoneTasks     []string         // Requests the observer brought what was asked for (everyday.go).
	Mods          []PackRef        // The content packs this town was made with.
	Town          string           // The size of town the player chose, or "" when none was chosen.
	Population    int              // How many residents live in town.
	Street        string           // The name of the town's street, if it has one.
	WordDraw      uint64           // A draw from the seed: which everyday words this game\'s terminal takes (cmd/sloptown/words.go).
	Townsfolk     []string         // The townsfolk's names, written without “the”.
	Businesses    []string         // The town's businesses besides the workplace, such as “bookshop”.
	Workplace     string           // What the starting workplace is called, by its own kind (workplace_name.go).
	Self          ObserverDetail
	Details       map[string]VisibleDetail
	Witnessed     []WitnessedAction // During this turn. Empty on a look.
	Watched       []WatchedGame     // Ball games caught this turn (watched_game.go).
	Interrupted   []Interruption    // What stopped the player this turn (interruption.go).

	QuickGreetings bool              // Whether greeting words distinguish familiar people from strangers.
	WorkBench      string            // Name of the workplace prep surface for command hints, if saved.
	Work           map[string]string // The workplace's tasks as commands, by action: "make" is "knead the dough" (work.go).
}

// ObserverDetail contains only the surroundings and sensations described to the actor.
type ObserverDetail struct {
	Cell                             CellPosition
	Place, Condition, Feeling, Light PerceptionKind
	Social                           PerceptionKind // Worn out by people, if so.
	Mood                             PerceptionKind // In good spirits or low, if so.
	MoodWords                        string         `json:",omitempty"` // How that mood reads today, from where it comes from (mood_words.go).
	Need                             PerceptionKind // A strong need felt, if any (needs.go).
	Cover                            string         // Reference to the cover the observer is using.
	Atmosphere                       string         `json:",omitempty"`
	Sky                              string         `json:",omitempty"` // Out of doors, the light and weather (weather.go).
	Weather                          string         `json:",omitempty"` // The weather Sky tells of, such as “frost”.
	ForSale                          string         `json:",omitempty"` // In an open shop, what's for sale and the prices (shops.go).
}

// VisibleDetail describes a target in the observer's field of view.
type VisibleDetail struct {
	First                          bool // Seen for the first time: “a”, not “the” (first_sight.go).
	Label, State, Location, Holder string
	Recognition, Expression        string
	Mood                           PerceptionKind `json:",omitempty"` // A mood that shows, low or good (mood_words.go).
	MoodLook                       string         `json:",omitempty"` // How it shows today, where no fresher face does.
	Cell                           CellPosition
	Line                           string `json:",omitempty"` // The sentence that says where they are.
	Calm                           bool   `json:",omitempty"` // Their face shows nothing wrong: pleased, relieved or in good spirits.
	Doing                          string `json:",omitempty"` // What they're plainly busy with this minute, worded (busy.go).
}

// ChoiceLocation keeps a bearing when disambiguating several visible namesakes.
func (s Scene) ChoiceLocation(b *Town, ref string) string {
	detail := s.Details[ref]
	if s.Landmarks[ref] != "" {
		bearing := relativeLocation(s.Self.Cell, detail.Cell)
		if b != nil {
			bearing = b.relativeLocationPhrase(s.Self.Cell, detail.Cell)
		}
		return detail.Location + ", " + bearing
	}
	return detail.Location
}

// WitnessedAction identifies a firsthand sighting at the moment it occurred.
type WitnessedAction struct {
	Actor, Target, Container                         ObservedTarget
	Action                                           ActionKind
	PronounSubject, PronounObject, PronounPossessive string `json:",omitempty"` // The actor's saved pronouns, in a sized town.
}

func objectPhraseDefault(s WitnessedAction) string {
	objects := "the " + s.Target.Name
	if s.Action == ActionHarvest {
		return "a sprig from " + objects
	}
	if s.Action == ActionKnock {
		return "on " + objects
	}
	if s.Action == ActionHide {
		return "behind " + objects
	}
	if s.Action == ActionPut {
		objects += " in the " + s.Container.Name
	}
	return objects
}

// ObjectPhrase names the visible object and, for a put, its observed destination.
func (s WitnessedAction) ObjectPhrase() string {
	return objectPhraseDefault(s)
}

// ObjectPhrase names the visible object for live narration and journals.
func (b *Town) ObjectPhrase(s WitnessedAction) string {
	return b.objectPhrase(s)
}

func (b *Town) objectPhrase(s WitnessedAction) string {
	name := s.Target.Name
	the := "the " + name
	switch s.Action {
	case ActionHarvest:
		return b.fillPhrase("object-harvest", "a sprig from "+the, map[string]string{"name": name})
	case ActionKnock:
		return b.fillPhrase("object-knock", "on "+the, map[string]string{"name": name})
	case ActionHide:
		return b.fillPhrase("object-hide", "behind "+the, map[string]string{"name": name})
	case ActionPut:
		container := s.Container.Name
		fallback := the + " in the " + container
		return b.fillPhrase("object-put", fallback, map[string]string{"name": name, "container": container})
	default:
		return b.fillPhrase("object-the", the, map[string]string{"name": name})
	}
}

func (b *Town) sceneSeeEntityLine(label, location string) string {
	// "the" stays before a name here: the journal reads these lines back by
	// it (journal.go, discovery_wording.go), and the terminal drops it.
	fallback := "You see the " + label + " " + location + "."
	body, vars := b.phrase("scene-see-entity", fallback), map[string]string{"label": label, "location": location}
	if tracing() {
		b.traceWords("scene-see-entity", body, vars, nil)
	}
	return fillVars(body, vars)
}

func (b *Town) sceneHolderIn(holder string) string {
	fallback := "in the " + holder
	return b.fillPhrase("scene-holder-in", fallback, map[string]string{"holder": holder})
}

func (c *Coordinator) Scene(actorID string) (Scene, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return (State{Clock: c.clock, Town: c.town}).Scene(c.scope, actorID)
}

func (s State) Scene(scope Scope, actorID string) (Scene, error) {
	if s.Clock == nil {
		return Scene{}, errors.New("scene requires a timeline")
	}
	scene := Scene{Details: make(map[string]VisibleDetail), Date: s.Town.dateAt(s.Clock.Tick()), TimeOfDay: s.Town.timeOfDay(s.Clock.Tick()), Difficulty: s.Town.difficulty(), tick: s.Clock.Tick()}
	if s.Town.MinuteClock {
		m := s.Town.ClockMinute(s.Clock.Tick())
		scene.Clock = fmt.Sprintf("%d:%02d", m/60, m%60)
	}
	view, err := s.Town.observe(scope, actorID, &scene)
	scene.Observation = view
	scene.HomeStory = s.Town.HomeStory(actorID)
	scene.Music = s.Town.musicNear(actorID, s.Clock.Tick())
	scene.You = s.Town.aboutYou(actorID, s.Clock.Tick())
	scene.Places, scene.FastTravel = s.Town.PlaceNames(actorID), s.Town.FastTravel()
	scene.TownMap = s.Town.townMap(actorID) // town_map.go
	scene.Game = s.Town.gameBoard(actorID)  // game_board.go
	if scene.Game == nil {
		scene.Game = s.Town.insideBoard(actorID) // building_inside.go
	}
	scene.Things = s.Town.Collection(actorID) // collection.go
	for _, h := range s.Town.Entities[actorID].Hobbies {
		scene.Hobbies = append(scene.Hobbies, s.Town.phrase("hobby-"+h.Kind, h.Kind))
	}
	scene.Tasks = s.Town.OpenTasks(actorID)
	scene.Purse = s.Town.MoneyWords(actorID)
	if debts := append(s.Town.savingsWords(actorID), s.Town.DebtWords(actorID)...); scene.Purse != "" && len(debts) > 0 { // bank.go, loans.go
		scene.Purse += " " + strings.Join(debts, " ") // loans.go
	}
	scene.DoneTasks = s.Town.DoneTasks(actorID)
	if s.Town.MinuteClock {
		today := townDay(s.Clock.Tick())
		scene.Tasks = append(scene.Tasks, s.Town.openWork(actorID, today)...) // Work taken on today (lend_a_hand.go).
		scene.DoneTasks = append(scene.DoneTasks, s.Town.doneWork(actorID, today)...)
	}
	scene.Mods = s.Town.ContentPacks()
	scene.Town, scene.Population = s.Town.TownSize()
	scene.Street = s.Town.StreetName()
	scene.QuickGreetings = true
	scene.Kinda = Kinda(s.Town.Difficulty)

	scene.WorkBench = s.Town.prepBenchName()
	scene.Work = s.Town.WorkCommands()

	scene.WordDraw = seededSample(s.Town.Seed, "terminal/words", 0)
	scene.Townsfolk = s.Town.townsfolkNames()
	scene.Businesses = s.Town.BusinessNames()
	scene.Workplace = s.Town.Workplace()
	if scene.HomeStory != "" {
		scene.HomeHost = s.Town.Home.Host
	}
	for _, id := range s.Town.Entities[actorID].KnownBefore {
		scene.KnownBefore = append(scene.KnownBefore, ObservedTarget{Ref: id, Name: s.Town.Entities[id].Name})
	}
	return scene, err
}

type cellMask [][]bool

// maskFor is an empty mask the size of a floor plan.
func (b *Town) maskFor(floor string) cellMask {
	g := b.grid(floor)
	mask := make(cellMask, len(g))
	for y := range g {
		mask[y] = make([]bool, len(g[y]))
	}
	return mask
}

func (m cellMask) clone() cellMask {
	out := make(cellMask, len(m))
	for y := range m {
		out[y] = slices.Clone(m[y])
	}
	return out
}

func sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

// Trace between cell centers. Crossing a corner is possible if either side
// is clear. The first opaque cell itself is visible.
func (opaque cellMask) canSee(x, y, destX, destY int) bool {
	stepX, stepY := sign(destX-x), sign(destY-y)
	dx, dy := (destX-x)*stepX, (destY-y)*stepY
	for crossedX, crossedY := 0, 0; x != destX || y != destY; {
		// Compare the distances to the next vertical and horizontal edges.
		order := (2*crossedX+1)*dy - (2*crossedY+1)*dx
		if order == 0 && opaque[y][x+stepX] && opaque[y+stepY][x] {
			return false
		}
		if order <= 0 {
			x += stepX
			crossedX++
		}
		if order >= 0 {
			y += stepY
			crossedY++
		}
		if (x != destX || y != destY) && opaque[y][x] {
			return false
		}
	}
	return true
}

// opaqueCells marks what blocks sight and sound on one floor.
func (b *Town) opaqueCells(floor string) cellMask {
	opaque := b.maskFor(floor)
	g := b.grid(floor)
	for y, row := range g {
		for x, cell := range row {
			opaque[y][x] = cell.Wall && !cell.Water
		}
	}
	for _, id := range b.doorsOn(floor) {
		e := b.Entities[id]
		if e.Kind == Door && !e.Open && e.Placement.Cell.FloorID == floor && b.isFloorCell(e.Placement.Cell) {
			cell := e.Placement.Cell
			opaque[cell.Y][cell.X] = true
		}
	}
	return opaque
}

// idsOfKind are the IDs of every door, or every container, in town, worked
// out again whenever the number of things in town or the turn's time changes:
// every home's furniture needn't be looked through each time someone looks
// around or looks in their larder. Callers still check each one as it is now.
func (b *Town) idsOfKind(kind EntityKind) []string {
	key := kindCacheKey{b.now, len(b.Entities)}
	if b.kindCache == nil || b.kindCacheKey != key {
		b.kindCache, b.kindCacheKey = map[EntityKind][]string{}, key
	}
	ids, ok := b.kindCache[kind]
	if !ok {
		ids = []string{}
		for id, e := range b.Entities {
			if e.Kind == kind {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids) // In ID order, so a caller can rely on it (sortedActors).
		b.kindCache[kind] = ids
	}
	return ids
}

// doorsOn are the doors on one floor, from the same cache as idsOfKind.
func (b *Town) doorsOn(floor string) []string { return b.onFloor(Door, floor) }

// containersOn are the containers standing on one floor, the same way.
func (b *Town) containersOn(floor string) []string { return b.onFloor(Container, floor) }

// onFloor groups doors or containers by the floor they stand on, from the
// same cache as idsOfKind, in ID order. They only move with a
// household to a new house, which clears this (building_home.go).
func (b *Town) onFloor(kind EntityKind, floor string) []string {
	ids := b.idsOfKind(kind) // Renews the cache if the turn or the town has changed.
	if b.floorCache == nil || b.floorCacheKey != b.kindCacheKey {
		b.floorCache, b.floorCacheKey = map[EntityKind]map[string][]string{}, b.kindCacheKey
	}
	byFloor, ok := b.floorCache[kind]
	if !ok {
		byFloor = map[string][]string{}
		for _, id := range ids {
			if p := b.Entities[id].Placement; p.HolderID == "" {
				byFloor[p.Cell.FloorID] = append(byFloor[p.Cell.FloorID], id)
			}
		}
		b.floorCache[kind] = byFloor
	}
	return byFloor[floor]
}

type kindCacheKey struct {
	tick  int64
	count int
}

// A standing character can see over the crate. Trace sight at crouching
// height only when it is the observer or the person observed who uses cover.
func (b *Town) withCover(opaque cellMask, coverID string) cellMask {
	if coverID != "" {
		cell := b.Entities[coverID].Placement.Cell
		if cell.Y < len(opaque) && cell.X < len(opaque[cell.Y]) {
			opaque = opaque.clone()
			opaque[cell.Y][cell.X] = true
		}
	}
	return opaque
}

func (b *Town) Observe(scope Scope, actorID string) (Observation, error) {
	return b.observe(scope, actorID, nil)
}

func (b *Town) observe(scope Scope, actorID string, scene *Scene) (Observation, error) {
	return b.observeInto(scope, actorID, scene, nil)
}

// observeInto is observe, also filling in the squares seen when asked (squares.go).
func (b *Town) observeInto(scope Scope, actorID string, scene *Scene, seen *SquareView) (Observation, error) {
	if b == nil || !scope.Valid() || scope.WorldID != b.WorldID {
		return Observation{}, errors.New("there is no spatial scene")
	}
	actor := b.Entities[actorID]
	at := actor.Placement.Cell
	if actor.Kind != Actor || actor.Placement.HolderID != "" || !b.isFloorCell(at) {
		return Observation{}, errors.New("invalid observing character")
	}
	opaque := b.withCover(b.opaqueCells(at.FloorID), actor.HiddenBehind)
	visible := b.maskFor(at.FloorID)
	tiles := make([][]string, len(visible))
	for y := range tiles {
		tiles[y] = make([]string, len(visible[y]))
	}
	for y, row := range b.grid(at.FloorID) {
		for x, cell := range row {
			visible[y][x] = opaque.canSee(at.X, at.Y, x, y)
			switch {
			case !visible[y][x]:
				tiles[y][x] = "?"
			case cell.Water:
				tiles[y][x] = "~"
			case cell.Steps:
				tiles[y][x] = "="
			case cell.Wall:
				tiles[y][x] = "#"
			default:
				tiles[y][x] = "."
			}
		}
	}
	tiles[at.Y][at.X] = "@"
	seen.groundOf(b, actorID, at, visible)
	view := Observation{Scope: scope, Version: contractVersion, ObserverID: actorID}
	doorway := b.Entities[b.workplaceDoorID()].Placement.Cell
	self := ObserverDetail{Cell: at, Place: b.visiblePlace(at, doorway)}
	if actor.Seated && !actor.down() {
		self.Condition = SittingDown
	} else if actor.Fatigue == fatigueLimit {
		self.Condition = TiredLegs
	}
	switch {
	case actor.ReliefTurns == b.reliefLength():
		self.Feeling = FeelingRelieved
	case actor.ReliefTurns > 0:
		self.Feeling = LingeringRelief
	}
	now := b.now
	if scene != nil && scene.tick > 0 {
		now = scene.tick // A scene is seen at the timeline's time.
	}
	if self.Sky = b.skyLine(at, now, actorID); self.Sky != "" {
		self.Weather = b.weatherAt(now)
	}
	if line := b.siteLook(at, actorID); line != "" {
		self.Sky = strings.TrimSpace(self.Sky + " " + line) // building_site.go
	}
	if len(b.Ruins) > 0 && b.outdoors(at) {
		door, _ := b.ruinAt(actorID, ruinAgain) // What's down here, or else what's being pulled about.
		if door == "" {
			door = b.buildingAt(actorID)
		}
		self.Sky = strings.TrimSpace(self.Sky + " " + b.ruinLook(door)) // building_ruin.go
	}
	if line := b.roomLook(at); line != "" {
		self.Sky = strings.TrimSpace(self.Sky + " " + line) // building_room.go
	}
	if line := b.roofLook(actorID, now); line != "" {
		self.Sky = strings.TrimSpace(self.Sky + " " + line) // building_roof.go
	}
	if line := b.fitLook(actorID, now); line != "" {
		self.Sky = strings.TrimSpace(self.Sky + " " + line) // building_fit.go
	}
	lines := []string{b.perceptionDescription(self.Place)}
	if bz := b.businessAt(at); self.Place == InBusiness && bz != nil {
		shop := b.shopName(bz)
		lines[0] = b.fillPhrase("scene-in-shop", "You are in the "+shop+".", map[string]string{"shop": shop})
	}
	if self.Place == OnStreet && len(b.SideStreets) > 0 {
		street := b.streetNameOn(at) // With several streets, which one (long_wait.go).
		lines[0] = b.fillPhrase("scene-on-named-street", "You are on "+street+".", map[string]string{"street": street})
	}
	if self.Place == OnStreet && at.FloorID == b.FloorID && b.openGround()[[2]int{at.X, at.Y}] {
		lines[0] = b.openGroundLine() // The square or green the street goes round (street_plan.go).
	}
	if self.Place == OnStreet && at.FloorID == b.FloorID {
		lines = append(lines, b.riverLines(at, visible)...) // street_plan.go
		if hill := b.hillLine(at); hill != "" {
			lines[0] = hill
		}
	}
	if first, more := b.trailLines(at); self.Place == OnStreet { // The path out of town (trail.go).
		if first != "" {
			lines[0] = first
		}
		lines = append(lines, more...)
	}
	if line := b.gangGround(actorID); line != "" {
		lines = append(lines, line) // gang_talk.go
	}
	if line := b.ringNotice(actorID); line != "" {
		lines = append(lines, line) // brawl_ring.go
	}
	if line := b.fieldLine(b.businessAt(at), townDay(b.now)); line != "" {
		lines = append(lines, line) // The fields, orchard, mill or press through the year (farms.go).
	}
	if home := b.homeAt(at); home != nil && home != b.homeOf(actorID) {
		if members := home.household(); len(members) > 0 {
			who, address := b.theName(members[0]), b.Address(members[0])
			fallback := "You are in " + who + "'s home, at " + address + "."
			lines[0] = b.fillPhrase("scene-in-home", fallback, map[string]string{"who": who, "address": address})
		}
	}
	if r := b.Repair; r != nil && r.Left > 0 {
		if inReach(at, r.Site) {
			lines = append(lines, b.repairWords("site"))
		} else if at.FloorID == r.Floor && b.employedAt(b.businessOn(r.Floor), actorID) {
			lines = append(lines, b.repairWords("order"))
		}
	}
	if z := b.businessAt(at); z != nil && z.Service != nil && z.Kind == "hospital" {
		lines = append(lines, b.phrase("ward-hours", "Visiting is in the afternoon."))
		if b.Entities[actorID].WardUntil > 0 {
			lines = append(lines, b.phrase("ward-stay", "You are on the ward."))
		}
	}
	lines = append(lines, b.sinkingLines(actorID, view)...)              // brawl_dying.go
	lines = append(lines, b.innLines(actorID, b.businessAt(at), now)...) // inn.go
	if b.atShelter(actorID) {
		lines = append(lines, b.shelterLine()) // shelter.go
	}
	if _, ok := b.funeralFor(actorID, "prepare"); ok && b.serviceKind(b.businessAt(at)) == "undertaker" {
		lines = append(lines, b.phrase("undertaker-quiet", "The ward has sent word."))
	}
	if d := b.Drill; d != nil && d.Left > 0 && now < d.Until {
		if z := b.businessOn(d.Floor); z != nil && (at.FloorID == d.Floor || inReach(at, z.Outside)) {
			lines = append(lines, b.phrase("bucket-drill-ready", "A drill is under way."))
		}
	}
	if scene != nil && self.Sky == "" && !b.dimAt(at) {
		self.Atmosphere = b.roomWords(at, false)
		if self.Atmosphere != "" {
			lines = append(lines, self.Atmosphere)
		}
	}
	if self.Sky != "" {
		lines = append(lines, self.Sky)
	}
	if line := b.diningLine(b.businessAt(at), now); line != "" {
		lines = append(lines, line) // dining.go
	}
	if line := b.iceLine(b.businessAt(at), now); line != "" {
		lines = append(lines, line) // ice_cream.go
	}
	if line := b.marketLine(b.businessAt(at), now); line != "" {
		lines = append(lines, line) // market.go
	}
	lines = append(lines, b.stallLines(actorID, now)...)   // market_stall.go
	lines = append(lines, b.laundryLines(actorID, now)...) // laundry.go
	lines = append(lines, b.toothLines(actorID, now)...)   // teeth.go
	if line := b.hallNotice(b.businessAt(at)); line != "" {
		lines = append(lines, line) // hall_jumble.go
	}
	if self.ForSale = b.forSaleWords(at, now); self.ForSale != "" {
		lines = append(lines, self.ForSale) // shops.go
	}
	if actor.HiddenBehind != "" {
		self.Cover = actor.HiddenBehind
		lines = append(lines, b.crouchingBehindPrefix()+b.Entities[self.Cover].Name+".")
	}
	if b.dimAt(at) {
		self.Light = DimLight
		lines = append(lines, b.perceptionDescription(self.Light))
	}
	if self.Condition != "" {
		lines = append(lines, b.perceptionDescription(self.Condition))
	}
	if self.Feeling != "" {
		lines = append(lines, b.perceptionDescription(self.Feeling))
	}
	if b.wornOut(actor) {
		self.Social = HadEnoughOfPeople
		lines = append(lines, b.perceptionDescription(self.Social))
	}
	switch b.moodShift(actor) {
	case 1:
		self.Mood = GoodSpirits
	case -1:
		self.Mood = FeelingLow
	}
	if self.Mood != "" {
		self.MoodWords = b.perceptionDescription(self.Mood)
		if words, ok := b.closeMoodWords(actorID, now); ok {
			self.MoodWords = words // After a private evening, the pack's own line (close_mood.go).
		} else if l, ok := b.moodWords(actorID, now); ok {
			self.MoodWords = b.moodSentence(l, actorID)
		}
		lines = append(lines, self.MoodWords)
	}
	if self.Need = actor.NeedFelt; self.Need != "" {
		lines = append(lines, b.perceptionDescription(self.Need))
	}
	if actor.Hungry && b.hungerOn() {
		lines = append(lines, b.perceptionDescription(Hungry)) // hunger.go
	}
	if b.peckish(actorID, now) {
		lines = append(lines, b.jobLine(actorID, "peckish", nil))
	}
	if line := b.toiletNeedLine(actor, now); line != "" {
		lines = append(lines, line) // toilet.go
	}
	if actor.Irritable && b.sleepQualityOn() {
		lines = append(lines, b.perceptionDescription(Irritable)) // sleep_quality.go
	}
	if b.groggy(actor) {
		lines = append(lines, b.perceptionDescription(Groggy)) // sleep_length.go
	}
	if b.exhausted(actor) {
		lines = append(lines, b.perceptionDescription(Exhausted)) // sleep_length.go
	} else if line := b.longDayLine(actorID, actor, now); line != "" {
		lines = append(lines, line) // long_day.go
	}
	var nearby []string // Anything on another floor that nobody holds is out of sight: no need to sort it.
	for id, e := range b.Entities {
		if e.Placement.HolderID != "" || e.Placement.Cell.FloorID == at.FloorID {
			nearby = append(nearby, id)
		}
	}
	slices.Sort(nearby)
	var people []seenPerson
	type continuation struct {
		at int
		id string
	}
	var following []continuation
	addDetail := func(id, text string) {
		following = append(following, continuation{len(lines), id})
		lines = append(lines, text)
	}
	doingAt, doingWho := map[string]int{}, map[string][]string{} // Who's doing what, said once for all (busy.go).
	for _, id := range nearby {
		if id == actorID {
			continue
		}
		pos, err := b.PositionOf(id)
		if err != nil || pos.FloorID != at.FloorID || !visible[pos.Y][pos.X] || !b.contentsVisible(id, actorID) {
			continue
		}
		e := b.Entities[id]
		if e.Kind == Actor && b.overTheWall(actorID, id) {
			continue // building_extras.go
		}
		if e.HiddenBehind != "" {
			sight := b.withCover(opaque, e.HiddenBehind)
			if !sight.canSee(at.X, at.Y, pos.X, pos.Y) && !b.spotsHidden(actorID, at, pos) {
				continue
			}
		}

		e.Name = b.nameSeenBy(actorID, id) // own_door.go
		view.Targets = append(view.Targets, ObservedTarget{Ref: id, Name: e.Name, Also: e.Ware})
		seen.add(b, actorID, id, e, pos)
		if e.Kind == Plant {
			continue // Seen and on the map, but not told at every step (scenery.go).
		}
		if e.Kind == Planter {
			if view.Plants == nil {
				view.Plants = make(map[string]PlantCondition)
			}
			view.Plants[id] = e.Growth.condition(true)
		}
		if e.Placement.HolderID == actorID {
			if scene != nil {
				scene.Details[id] = VisibleDetail{Label: e.Name, Location: b.sceneInventoryLocation(), Holder: actorID}
			}
			lines = append(lines, b.sceneCarryLine(e.Name))
			continue
		}
		label, glyph, state := b.spatialEntityAppearance(id, e, true)
		location := b.relativeLocationPhrase(at, pos)
		if holder := e.Placement.HolderID; holder != "" {
			location = b.sceneHolderIn(b.Entities[holder].Name)
		}
		if e.Kind != Door {
			place := b.visiblePlace(pos, doorway)
			if place != self.Place {
				if view.Landmarks == nil {
					view.Landmarks = make(map[string]PerceptionKind)
				}
				view.Landmarks[id] = place
				landmark := b.landmarkFor(actorID, place) // Not “your” bedroom in someone else's home (meals.go).
				if e.Placement.HolderID == "" {
					location = landmark
				} else {
					location = b.sceneLocationAtLandmark(location, landmark)
				}
			}
		}
		first := scene != nil && b.firstSight(actorID, id)
		line := b.sceneSeeEntityLine(label, location)
		if first {
			line = b.sceneSeeFirstLine(label, location) // first_sight.go
		}
		lines = append(lines, line)
		detail := VisibleDetail{Label: label, State: state, Location: location, Holder: e.Placement.HolderID, Cell: pos, First: first, Line: line}
		if e.Kind == Actor && b.recognizes(actorID, id) {
			name := e.Name
			detail.Recognition = b.fillPhrase("scene-recognize-intro", "You recognize the "+name+" from their introduction.",
				map[string]string{"name": name})
			if b.knewBefore(actorID, id) && !b.introducedTo(actorID, id) {
				// What they do, as anyone in town would know it (owner request,
				// 2 December 2026): never a feeling or a level. Who they're
				// married to waits for a closer look (examine.go).
				detail.Recognition = b.fillPhrase("scene-familiar-face", "The "+name+" is a familiar face.",
					map[string]string{"name": name})
				if role := b.workRole(id); role != "" {
					fallback := "The " + name + " is a familiar face: " + role + "."
					detail.Recognition = b.fillPhrase("scene-familiar-role", fallback,
						map[string]string{"name": name, "role": role})
				}
			}
			addDetail(id, detail.Recognition)
		}
		if id != actorID {
			if detail.Doing = b.doing(id, e); detail.Doing != "" {
				if _, ok := doingAt[detail.Doing]; !ok {
					doingAt[detail.Doing] = len(lines)
					lines = append(lines, "")
				}
				// The name alone: the label may already say "sitting at the table".
				doingWho[detail.Doing] = append(doingWho[detail.Doing], id)
			}
		}
		if e.ReliefTurns == b.reliefLength() {
			name := e.Name
			detail.Expression = b.fillPhrase("scene-shoulders-relaxed", "The "+name+"'s shoulders look relaxed.",
				map[string]string{"name": name})
			detail.Calm = true
		} else if id != actorID && e.Asleep && b.nightOn() {
			detail.Expression = b.asleepLine(id) // night.go
		} else if id != actorID && !e.Dead {
			if b.faceTold(actorID, id, e) || e.Comic != nil && e.Comic.Tick == b.now {
				detail.Expression = b.sceneExpression(id, e)
				if clue := b.faceClue(id, pos, func(c CellPosition) bool {
					return c.FloorID == at.FloorID && c.Y >= 0 && c.Y < len(visible) && c.X >= 0 && c.X < len(visible[c.Y]) && visible[c.Y][c.X]
				}); detail.Expression != "" && clue != "" {
					detail.Expression += " " + clue
				}
			}
			detail.Calm = detail.Expression != "" && e.Pleased > 0 && e.Embarrassed == 0 && e.Irritated == 0 && (e.Comic == nil || e.Comic.Tick != b.now)
			if detail.Expression == "" {
				detail.Expression = b.griefFace(id) // death_hits.go
			}
			if detail.Expression == "" {
				detail.Mood, detail.MoodLook = b.moodShown(id, now) // mood_words.go
				detail.Calm = detail.Mood == GoodSpirits
			}
		}
		look := detail.Expression
		if look == "" {
			look = detail.MoodLook
		}
		if look != "" {
			// A shared activity may put several names just before this
			// expression. Wait until we know whether it was a group.
			if detail.Doing == "" || doingAt[detail.Doing] != len(lines)-1 {
				addDetail(id, look)
			} else {
				lines = append(lines, look)
			}
		}
		if scene != nil {
			scene.Details[id] = detail
		}
		tile := &tiles[pos.Y][pos.X]
		if strings.Count(*tile, glyph) >= mostOnATile {
			continue // A big town's coop holds a hundred eggs: the map shows a pile, not each one (staff.go).
		}
		if (b.Entities[id].ForSale != "" || b.Entities[id].OnStall != "") && strings.Count(*tile, glyph) >= waresOnATile {
			continue // A shop's counter: a small pile on the map (shops.go).
		}
		*tile = strings.TrimPrefix(*tile, ".") + glyph
		if e.Kind == Actor {
			people = append(people, seenPerson{id: id, state: state, at: pos})
		}
	}
	for what, i := range doingAt {
		who := doingWho[what]
		if len(who) == 1 {
			id := who[0]
			name := capitalFirst(b.calledName(id))
			lines[i] = b.fillPhrase("scene-doing", name+" is "+what+".", map[string]string{"name": name, "doing": what})
			following = append(following, continuation{i, id})
			if i+1 < len(lines) {
				following = append(following, continuation{i + 1, id})
			}
		} else {
			for j, id := range who {
				who[j] = capitalFirst(b.calledName(id))
			}
			names := strings.Join(who[:len(who)-1], ", ") + " and " + who[len(who)-1]
			lines[i] = b.fillPhrase("scene-doing-many", names+" are "+what+".", map[string]string{"names": names, "doing": what})
		}
	}
	view.People = b.tagPeople(tiles, at, people) // map_tags.go
	view.Sightings = b.sightings(actorID, at, visible)
	if seen != nil {
		seen.addStairs(b, at, visible)
		for _, s := range view.Sightings {
			if s.Cell.Y < len(seen.Squares) && s.Cell.X < len(seen.Squares[s.Cell.Y]) {
				seen.Squares[s.Cell.Y][s.Cell.X].Things = append(seen.Squares[s.Cell.Y][s.Cell.X].Things, ObservedThing{Ref: s.Ref, Name: s.Name, Kind: s.Kind, Detail: s.detail()})
			}
		}
	}
	if scene != nil {
		scene.Self = self
		scene.MailBook = b.contactBook(actorID, ActionPost)
		scene.PhoneBook = b.contactBook(actorID, ActionCall)
		for _, l := range b.Letters {
			if l.To == actorID && l.Delivered && l.ReadTick == 0 {
				scene.UnreadLetters++
			}
		}
	}
	if scene != nil && len(following) > 0 {
		scene.NamedText = strings.Join(lines, "\n")
	}
	for _, next := range following {
		lines[next.at] = b.AfterName(next.id, lines[next.at])
	}
	view.Text = strings.Join(lines, "\n")
	view.Grid = renderTiles(tiles)
	return view, nil
}

// PositionOf has already validated this chain. Each enclosing lid must be
// open, and only the observer can inspect their own inventory.
func (b *Town) contentsVisible(id, actorID string) bool {
	if b.buriedBody(id) {
		return false // In the grave, or taken away (funeral.go).
	}
	for holder := b.Entities[id].Placement.HolderID; holder != ""; holder = b.Entities[holder].Placement.HolderID {
		if holder == actorID {
			return true
		}
		e := b.Entities[holder]
		if e.Kind != Container || !e.Open {
			return false
		}
	}
	return true
}

// Keep all symbols on a shared tile, including a spoon dropped at the observer's feet.
func renderTiles(tiles [][]string) string {
	widest := 0
	for _, row := range tiles {
		widest = max(widest, len(row))
	}
	widths := make([]int, widest) // A side street is wider than the workplace (side_streets.go).
	for _, row := range tiles {
		for x, tile := range row {
			widths[x] = max(widths[x], len(tile))
		}
	}
	var lines []string
	for _, row := range tiles {
		var line strings.Builder
		for x, tile := range row {
			line.WriteString(tile)
			if x+1 < len(row) {
				line.WriteString(strings.Repeat(" ", widths[x]-len(tile)+1))
			}
		}
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n")
}

func (v Observation) hasTarget(ref string) bool {
	return slices.ContainsFunc(v.Targets, func(t ObservedTarget) bool { return t.Ref == ref })
}

// MatchingTargets prefers a complete name to a sequence of whole words in a name.
// Targets retain the stable order of this actor's observation.
func (v Observation) MatchingTargets(query string) []ObservedTarget {
	if query == "" {
		return nil
	}
	folded := strings.ToLower(query)
	var exact, foldedExact, short []ObservedTarget
	for _, target := range v.Targets {
		name, also := strings.ToLower(target.Name), strings.ToLower(target.Also)
		switch {
		case target.Name == query:
			exact = append(exact, target)
		case name == folded || also != "" && also == folded:
			foldedExact = append(foldedExact, target)
		case strings.Contains(" "+name+" ", " "+folded+" ") || also != "" && strings.Contains(" "+also+" ", " "+folded+" "):
			short = append(short, target)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	if len(foldedExact) > 0 {
		return foldedExact
	}
	return short
}

// workRole is what someone does in town, as anyone who knows them would know it.
func (b *Town) workRole(id string) string {
	if bz := b.workplaceOf(id); bz != nil {
		return "the " + b.kindOf(bz).Job + " at the " + b.shopName(bz)
	}
	if h := b.handOf(id); h != nil {
		role := h.Role
		if bz := b.workplaceEntry(); bz != nil {
			role = b.roleName(bz.Kind, role)
		}
		return indefinite(role) + " " + role + " at the " + b.Workplace() // “an apprentice” (staff.go)
	}
	return ""
}

// tieRole is who someone is with, or whose child they are, as anyone who
// knows them would know it. It names them, and never says how anyone
// identifies: that's theirs to tell (owner, 20 December 2026).
func (b *Town) tieRole(id string) string {
	e := b.Entities[id]
	switch {
	case e.Married && b.deathKnown(e.Partner): // Once word has spread.
		return "married to the late " + b.theName(e.Partner)
	case e.Married:
		return "married to " + b.theName(e.Partner)
	case e.Partner != "":
		return "walking out with " + b.theName(e.Partner)
	case len(e.Parents) > 0:
		return b.theName(e.Parents[0]) + "'s child"
	}
	return ""
}
