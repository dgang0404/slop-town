// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const roomWidth, roomHeight = 5, 4

// CellPosition addresses one cell on a world-scoped floor.
type CellPosition struct {
	FloorID string
	X, Y    int
}

type TownCell struct {
	SpaceID string
	Wall    bool
}

func (b *Town) isFloorCell(cell CellPosition) bool {
	g := b.grid(cell.FloorID)
	return cell.Y >= 0 && cell.Y < len(g) && cell.X >= 0 && cell.X < len(g[cell.Y]) && !g[cell.Y][cell.X].Wall
}

// newCells makes an empty floor plan, bakeryWidth squares wide.
func newCells(height int) [][]TownCell {
	cells := make([][]TownCell, height)
	for y := range cells {
		cells[y] = make([]TownCell, roomWidth)
	}
	return cells
}

// Placement has one direct parent. A holder is either an inventory owner or
// a container. Its contents derive their effective position from that holder.
type Placement struct {
	Cell     CellPosition
	HolderID string
}

type EntityKind string

const (
	Telephone EntityKind = "telephone"
	Actor     EntityKind = "actor"
	Door      EntityKind = "door"
	Container EntityKind = "container"
	Item      EntityKind = "item"
	Planter   EntityKind = "planter" // A fixed outdoor planter with its own watering spout.
	Bed       EntityKind = "bed"     // Somewhere to sleep at home.
)

type SpatialEntity struct {
	RequestedItem        string `json:",omitempty"` // Tool named on a workroom supply order.
	Name                 string
	IdentityName         string `json:",omitempty"` // The player's person name, when seeded separately from the role id.
	PlayerRole           string `json:",omitempty"` // How the opening describes their situation, from the catalog.
	PlayerRoleID         string `json:",omitempty"` // Catalog id for the role, for saved ability nudges.
	PronounSubject       string `json:",omitempty"`
	PronounObject        string `json:",omitempty"`
	PronounPossessive    string `json:",omitempty"`
	Identity             string `json:",omitempty"` // Grown person's saved identity, such as "trans woman". Not derived from name, personality or pronouns.
	IdentityPhrase       string `json:",omitempty"` // How a sentence says it: "a trans woman".
	Attraction           string `json:",omitempty"` // Who they are drawn to, drawn separately from identity.
	LowAt                int    `json:",omitempty"` // Mood at or below -LowAt is low spirits. Empty keeps the shared line of 2.
	GoodAt               int    `json:",omitempty"` // Mood at or above GoodAt is good spirits. Empty keeps the shared line of 2.
	OutgoingStart        int    `json:",omitempty"` // Outgoing at creation, for growth checks when the role set it.
	Kind                 EntityKind
	Placement            Placement
	Open                 bool
	Portable             bool
	Fatigue              int              `json:",omitempty"`
	Strides              int              `json:",omitempty"` // On town time, steps taken toward the next fatigue level.
	Seated               bool             `json:",omitempty"`
	RestInPlacePercent   int              `json:",omitempty"`
	Outgoing             int              `json:"Confidence,omitempty"` // Hidden trait, 1 to 10: introverted to outgoing. Saved under its first name, outgoing level.
	Curious              int              `json:",omitempty"`           // Hidden personality trait, 1 to 10: set in their ways to curious.
	Careful              int              `json:"Steady,omitempty"`     // Hidden personality trait, 1 to 10: easygoing to careful. Saved under its first name.
	Warm                 int              `json:",omitempty"`           // Hidden personality trait, 1 to 10: prickly to warm.
	Nerves               int              `json:",omitempty"`           // Hidden personality trait, 1 to 10: calm to focused.
	EmotionalEndurance   int              `json:",omitempty"`           // How much listening, conflict and crowds this actor can take, 1 to 10. Hidden.
	SocialWear           int              `json:",omitempty"`           // Strain from people so far, up to EmotionalEndurance.
	SocialWearFade       int              `json:",omitempty"`           // Minutes on town time, or turns, until a point of strain eases.
	SocialWornOut        bool             `json:",omitempty"`           // Worn out since last fully recovered; recovering trains the level.
	Mood                 int              `json:",omitempty"`           // Running balance of recent feelings, -3 to +3. Hidden.
	MoodFade             int              `json:",omitempty"`           // Minutes on town time, or turns, until the mood drifts a step toward even.
	BusyWith             ActionKind       `json:",omitempty"`           // A long action on town time that is still going on.
	BusyUntil            int64            `json:",omitempty"`           // The last tick of that action.
	SeekingRestSpot      bool             `json:",omitempty"`
	WalkedCells          uint32           `json:",omitempty"`
	EnduranceBouts       int              `json:",omitempty"`
	BakingBouts          int              `json:",omitempty"`
	BakingKneads         int              `json:",omitempty"`
	KneadTick            int64            `json:",omitempty"` // On town time, when the last knead that counted as practice began.
	ReliefTurns          int              `json:",omitempty"` // Turns of relief left, or minutes on town time.
	Occupied             bool             `json:",omitempty"` // A heavy answer is still on this actor's mind.
	WeightTurns          int              `json:",omitempty"` // Turns left before that heavy answer fades, or minutes on town time.
	Attention            string           `json:",omitempty"` // The actor this listener is following.
	Embarrassed          int              `json:",omitempty"` // Intensity 1 to 3.
	EmbarrassedFade      int              `json:",omitempty"` // Turns, or minutes on town time, until it drops a step.
	Pleased              int              `json:",omitempty"` // Intensity 1 to 3.
	PleasedFade          int              `json:",omitempty"` // Turns, or minutes on town time, until it drops a step.
	Irritated            int              `json:",omitempty"` // Intensity 1 to 3, from being talked over.
	IrritatedFade        int              `json:",omitempty"` // Turns, or minutes on town time, until it drops a step.
	Leaning              int              `json:",omitempty"` // Experience toward outgoing (positive) or introverted (negative).
	Grown                int              `json:",omitempty"` // Levels moved along the scale since the start.
	Affection            map[string]int   `json:",omitempty"` // How much this actor likes each other actor, 1 to 10. One-way and hidden.
	Trust                map[string]int   `json:",omitempty"` // How far this actor trusts each other actor's word, 1 to 10, or -10 to -1 for distrust. One-way and hidden.
	KnownBefore          []string         `json:",omitempty"` // People this actor knew before the story began, sorted.
	Places               []string         `json:",omitempty"` // Entrances the player has been through, for fast travel: place IDs, sorted.
	AffectionFade        map[string]int   `json:",omitempty"` // Minutes on town time, or turns, until each level of affection fades a step.
	HalfWarm             map[string]bool  `json:",omitempty"` // Half a step of warming toward someone this actor is at odds with (kinship.go).
	Values               map[string]int   `json:",omitempty"` // What this person cares about, by value ID, from -3 to +3 (values.go).
	QuietWord            map[string]int   `json:",omitempty"` // The town day of this introvert's last quiet word with each person (manners.go).
	Condoled             []string         `json:",omitempty"` // Who has offered this grieving person sympathy (manners.go).
	TrustFade            map[string]int   `json:",omitempty"` // Minutes on town time, or turns, until each level of trust or distrust fades a step toward zero.
	HeardComplaints      int              `json:",omitempty"` // Complaining heard lately, 1 to 3. It wears on the listener.
	HeardComplaintsFade  int              `json:",omitempty"` // Minutes on town time, or turns, until it drops a step.
	WorkroomToolUseTick  int64            `json:",omitempty"` // Last workroom bench use on this actor's timeline.
	DropSound            PerceptionKind   `json:",omitempty"` // Sound made when this item hits the floor.
	StealthPractice      stealthPractice  `json:",omitzero"`
	ProvidesCover        bool             `json:",omitempty"`
	HiddenBehind         string           `json:",omitempty"` // Reference to the cover beside a crouching actor.
	CloseDetail          string           `json:",omitempty"` // A visible distinguishing mark within arm's reach.
	SubtleDetail         string           `json:",omitempty"` // A smaller detail found only by looking closer (closer_look.go).
	Noticed              []string         `json:",omitempty"` // Things whose smaller detail this person has found.
	QuietSound           string           `json:",omitempty"` // A sound only a careful listener catches (quiet_sounds.go).
	HelpingFor           string           `json:",omitempty"` // The worker this person said they'd help (lend_a_hand.go).
	HelpingDay           int64            `json:",omitempty"` // The town day they said so.
	HelpedDay            int64            `json:",omitempty"` // The town day they finished it.
	HeardOf              string           `json:",omitempty"` // Who someone just told them a memory about (follow_up.go).
	HeardFrom            string           `json:",omitempty"` // Who told it.
	HeardDay             int64            `json:",omitempty"` // The town day they told it.
	HeardSeq             uint64           `json:",omitempty"` // The memory told: its event (follow_up_thing.go).
	HeardAt              int64            `json:",omitempty"` // And its tick.
	HeardAsked           bool             `json:",omitempty"` // They asked what happened.
	TalkedTo             string           `json:",omitempty"` // Who they last said something to (connected_beats.go).
	TalkedAt             int64            `json:",omitempty"` // When.
	Disconnected         bool             `json:",omitempty"` // A fixed telephone whose line is out of service.
	Growth               plantGrowth      `json:",omitzero"`
	ShowsSelf            bool             `json:",omitempty"` // A keepsake: using it shows the user their own hidden numbers.
	Keepsake             string           `json:",omitempty"` // Which kind of keepsake, from the keepsakes list. Empty is the pocket mirror.
	Weight               int              `json:",omitempty"` // How heavy an item is, 1 to 10; 1 when unset. Hidden.
	Strength             int              `json:",omitempty"` // What this actor can lift and carry, 1 to 10. Hidden.
	StrengthPractice     int              `json:",omitempty"` // Sessions of practice toward the next level.
	StrengthTick         int64            `json:",omitempty"` // Last session of strength practice, on town time.
	Intellect            int              `json:",omitempty"` // How well this actor reads and works things out, 1 to 10. Hidden.
	IntellectPractice    int              `json:",omitempty"` // Sessions of study toward the next level.
	IntellectTick        int64            `json:",omitempty"` // Last session of study, on town time.
	ReadingLevel         int              `json:",omitempty"` // The intellect it takes to read this item, if it has writing.
	Charm                int              `json:",omitempty"` // This actor's way with people, 1 to 10. Hidden.
	CharmPractice        int              `json:",omitempty"` // Sessions of friendly conversation toward the next level.
	CharmTick            int64            `json:",omitempty"` // Last session of charm practice, on town time.
	Coordination         int              `json:",omitempty"` // How deft this actor's hands are, 1 to 10. Hidden.
	CoordinationPractice int              `json:",omitempty"` // Sessions of fine work toward the next level.
	Fighting             int              `json:",omitempty"` // Hidden stat, 1 to 10, from masterVersion (master.go).
	FightingPractice     int              `json:",omitempty"` // Lessons toward the next level.
	FightingTick         int64            `json:",omitempty"`
	LessonDay            int64            `json:",omitempty"` // The town day of their last lesson.
	FormsDay             int64            `json:",omitempty"` // The town day they last practised forms.
	DrillDay             int64            `json:",omitempty"` // The town day of a recruit's last drill (join_law.go).
	CoordinationTick     int64            `json:",omitempty"` // Last session of fine work, on town time.
	Perception           int              `json:",omitempty"` // How sharp this actor's eyes and ears are, 1 to 10. Hidden.
	Hurt                 int              `json:",omitempty"` // Wounds, 0 to 8: bruised from 1, hurt from 3, down from 6 (fight.go). Hidden.
	HurtTick             int64            `json:",omitempty"` // The last blow or healing step, on town time.
	HeldUntil            int64            `json:",omitempty"` // In the cell at the station until this tick (arrest.go).
	PerceptionPractice   int              `json:",omitempty"` // Sessions of looking and listening closely toward the next level.
	PerceptionTick       int64            `json:",omitempty"` // Last session of looking and listening closely, on town time.
	BakedDay             int64            `json:",omitempty"` // The town day this baker last baked a batch.
	Batch                int              `json:",omitempty"` // How that batch turned out, from dense (1) to excellent (4).
	RestockedDay         int64            `json:",omitempty"` // The town day this porter last brought in a sack of flour.
	Dead                 bool             `json:",omitempty"` // Mod towns only: this character has died.
	VisitedDay           int64            `json:",omitempty"` // The town day this townsperson last came into the bakery.
	VisitUntil           int64            `json:",omitempty"` // The last minute of that visit.
	Met                  map[string]int64 `json:",omitempty"` // When each need was last met (needs.go).
	NeedFelt             PerceptionKind   `json:",omitempty"` // The strong need this person feels now, if any.
	Outing               string           `json:",omitempty"` // Where this townsperson chose to go on OutingDay (outings.go).
	OutingDay            int64            `json:",omitempty"`
	Kept                 []KeptMemory     `json:",omitempty"` // The few strongest memories this person keeps (memories.go).
	Goal                 string           `json:",omitempty"` // What this person hopes for in life (goals.go).
	GoalMet              int64            `json:",omitempty"` // When it came true.
	Hardened             int              `json:",omitempty"` // Deaths this person has heard of, up to 3 (hardened.go).
	RecalledDay          map[string]int64 `json:",omitempty"` // The town day the player last recalled a memory of each person (remember.go).
	DayVoices            map[int64]string `json:",omitempty"` // The voice each of the player\'s days ended in, when not plain (voice.go).
	PausedUntil          int64            `json:",omitempty"` // A townsperson spoken to stays put until this minute (talk_pause.go).
	Asleep               bool             `json:",omitempty"` // Asleep: sees and hears nothing, and can't be talked to (night.go).
	WakeAt               int64            `json:",omitempty"` // When a sleeping townsperson wakes (night.go).
	SleptNight           int64            `json:",omitempty"` // The day whose night they last went to bed (night.go).
	WokeAt               int64            `json:",omitempty"` // When they last woke (hunger.go).
	Hungry               bool             `json:",omitempty"` // Not eaten for a waking day: tires sooner, weaker. Hidden but felt (hunger.go).
	Partner              string           `json:",omitempty"` // Who this townsperson is dating or married to.
	Married              bool             `json:",omitempty"`
	Parents              []string         `json:",omitempty"` // A child's parents, sorted.
	Gone                 bool             `json:",omitempty"` // Used up or worn away: on record, but nowhere in the world.
	Food                 bool             `json:",omitempty"` // Something to eat (eating.go).
	Egg                  string           `json:",omitempty"` // The animal that laid this food egg (food_eggs.go).
	AteBy                int64            `json:",omitempty"` // The tick by which this person last finished eating: the meal's tick plus one, so never zero (eating.go).
	PickedTick           int64            `json:",omitempty"` // When a sprig was picked; it wilts a day later.
	Measures             int              `json:",omitempty"` // Measures of flour left in a sack that has been used.
	Weapon               string           `json:",omitempty"` // A mystery weapon's ID on the pack's list (mystery.go).
}

// Town is the authoritative world. Cells are in row-major order and entity
// IDs are independent of position, inventory and timeline. The save snapshot
// key and the SQLite column are both town. A workplace called a bakery is
// catalog data, not this type.
type Town struct {
	SupplyHolder      string `json:",omitempty"`
	WorldID           string
	FloorID           string
	StreetID          string
	BusinessDuty      *catalog.Duty          `json:",omitempty"`
	WorkJobs          map[string]catalog.Job `json:",omitempty"`
	Staff             []catalog.StaffPost    `json:",omitempty"`
	CatalogBusinesses []BusinessKind         `json:",omitempty"` // Street places and jobs from the catalog.
	InteriorID        string
	InteriorKind      string `json:",omitempty"`
	WorkplaceGoods    string `json:",omitempty"` // What the workplace bakes, from workplaceGoodsVersion (workplace_goods.go).
	Seed              int64
	GeneratorVersion  int
	ContentVersion    int
	Cells             [][]TownCell            // Rows north to south; bakeryHeight rows, and more for a town's street.
	Home              *Home                   `json:",omitempty"` // The player's place to live, on a floor of its own.
	Quests            []Quest                 `json:",omitempty"` // Residents' requests and what they give back.
	Content           *TownContent            `json:",omitempty"` // Lists changed by content packs, and the packs. Nil is the base game's.
	Town              string                  `json:",omitempty"` // The size of town the player chose: village, town or custom. Empty is today's bakery.
	Population        int                     `json:",omitempty"` // How many residents live in town, the four included.
	Homes             []Home                  `json:",omitempty"` // The townsfolk's homes, in order: the nth belongs to townsfolk-n.
	Street            string                  `json:",omitempty"` // The ID of the street's name, from the street names list.
	Businesses        []Business              `json:",omitempty"` // The town's businesses besides the bakery.
	kindCache         map[EntityKind][]string // Doors' and containers' IDs (observation.go); not saved.
	kindCacheKey      kindCacheKey
	phraseUse         map[phraseKey]bool          // Whether each phrase applies at this version (action_wording.go); not saved.
	lawOfficers       []int                       // The townsfolk the law takes on, while a town is made (law.go).
	handRoles         []catalog.HandRole          // The workplace's extra roles for hands, from the catalog, while a town is made (staff.go).
	Law               *catalog.LawOffice          `json:",omitempty"` // The town's law, from lawVersion (law.go).
	Callouts          []Callout                   `json:",omitempty"` // Officers on their way to a shout for help (alarm.go).
	Fights            []Fight                     `json:",omitempty"` // Blows of the last hour (fight.go).
	Reactions         []Reaction                  `json:",omitempty"` // What people are doing about a fight (fight.go).
	Record            []Offence                   `json:",omitempty"` // Everyone taken away, and for what (arrest.go).
	Deed              *Deed                       `json:",omitempty"` // The town before the player's blow, while it can still be undone (rewind.go).
	Keepsake          string                      `json:",omitempty"` // The keepsake offering to turn time back.
	Master            string                      `json:",omitempty"` // The martial-arts master, from masterVersion (master.go).
	Sworn             []string                    `json:",omitempty"` // Who has joined the law since the town was made (join_law.go).
	Note              *RewindNote                 `json:",omitempty"` // The note kept through every turning back.
	Hands             []Hand                      `json:",omitempty"` // Townsfolk working at the workplace, in a big town (staff.go).
	SideStreets       []SideStreet                `json:",omitempty"` // Streets branching off the main street, in a big town (side_streets.go).
	ErrandsDay        int64                       `json:",omitempty"` // The last town day requests came and went (changes.go).
	LaidDay           int64                       `json:",omitempty"` // The last town day the laying coop's animals laid (food_eggs.go).
	FirstSeen         map[string]map[string]int64 `json:",omitempty"` // When each observer first saw each thing, tick+1 (first_sight.go).
	Mystery           *Mystery                    `json:",omitempty"` // What the seed decided for a mystery pack's town (mystery.go).
	PrepCell          CellPosition                `json:",omitempty"`
	Phrases           map[string]string           `json:",omitempty"` // Saved player-facing lines from the catalog (action_wording.go).
	Entities          map[string]SpatialEntity
	Contacts          []sharedContact            `json:"Addresses,omitempty"` // Original save field for contact disclosures.
	Letters           []letter                   `json:",omitempty"`
	Notebooks         map[string][]NotebookEntry `json:",omitempty"`
	History           []PastEvent                `json:",omitempty"` // What happened before the story, oldest first (history.go).
	MinuteClock       bool                       `json:",omitempty"` // One turn is one minute, from 7:00 on day one. Otherwise a day is 24 turns.
	ClockRules        int                        `json:",omitempty"` // On the minute clock, how many turn-counted rules run on town time instead.
	Difficulty        string                     `json:",omitempty"` // Easy, hard or super-hard. Medium is saved as empty, as in older saves.

	// now is the tick of the action being resolved. It is not saved; the
	// coordinator sets it before each turn so chance rules replay the same.
	now   int64
	notes []townNote // This turn's changes to the town, to record as events (narrator.go).
}

// TownSetup selects the content of a new timeline. The save supplies the
// content version when resuming an existing timeline.
type TownSetup struct {
	Workplace           func(func(string) uint64) (catalog.Workplace, error)              `json:"-"`
	Furnishings         func(func(string) uint64) (string, string, string, string, error) `json:"-"`
	FoodCatalog         func(func(string) uint64) (string, string, string, error)         `json:"-"`
	RoomFixtures        func(string, func(string) uint64) ([]catalog.RoomFixture, error)  `json:"-"`
	Phrases             func(string) (string, error)                                      `json:"-"`
	Pronouns            func(func(string) uint64) (string, string, string, error)         `json:"-"`
	PlayerProfile       func(func(string) uint64) (catalog.PlayerProfile, error)          `json:"-"`
	PlayerRoleAbilities func(string) ([]catalog.RoleAbilityDelta, error)                  `json:"-"`
	CastIdentity        func(func(string) uint64) (catalog.CastIdentity, error)           `json:"-"`
	StreetBusinesses    func() ([]catalog.StreetBusiness, error)                          `json:"-"`
	LawOffices          func() ([]catalog.LawOffice, error)                               `json:"-"`
	Resident            bool
	Practice            bool // Includes both workers in a bakery with use-based endurance.
	Workroom            bool // Add a linked workroom to a generated bakery.
	Generated           bool // Furnish a new practice bakery from its seed.
	// SecondTable seats a guest and a clerk around the corner in a practice bakery.
	SecondTable bool
	// MinuteClock makes each turn one minute of town time, starting at 7:00.
	MinuteClock bool
	// Difficulty is easy, medium, hard or super-hard. Empty means medium.
	Difficulty string
	// Content is the lists from content packs, made by ComposeContent. Nil
	// keeps the base game's.
	Content *TownContent
	// Town is the size of town to make: village, town or custom, with
	// Population for custom (ParseTown). Empty is today's bakery.
	Town       string
	Population int
	// Businesses is how many businesses besides the bakery the player chose,
	// when BusinessesChosen; otherwise the seed picks.
	Businesses       int
	BusinessesChosen bool
	// beforeFamilies makes a town as towns were made before familyVersion,
	// for tests of older saves.
	beforeFamilies    bool
	beforeLocationIDs bool // Generate a legacy town for compatibility checks.
	// LegacyRoom keeps the historical v1 bakery room for tests that pin crate/spoon IDs.
	LegacyRoom bool
	// PreviousPracticeStaff reconstructs unsized practice scenarios from before saved rosters.
	PreviousPracticeStaff bool
}

const (
	residentContentVersion        = 2 // The original work routine.
	restContentVersion            = 3
	notebookContentVersion        = 4
	personalityContentVersion     = 5
	practiceContentVersion        = 6
	emotionContentVersion         = 7
	relationshipContentVersion    = 8
	conversationContentVersion    = 9
	reportContentVersion          = 10
	itemWitnessContentVersion     = 11
	discreetTakeContentVersion    = 12
	listenContentVersion          = 13
	soundAccountContentVersion    = 14
	dropSoundContentVersion       = 15
	daylightContentVersion        = 16
	stealthPracticeContentVersion = 17
	coverContentVersion           = 18
	knockContentVersion           = 19
	examineContentVersion         = 20
	plantContentVersion           = 21
	harvestContentVersion         = 22
	landmarkContentVersion        = 23
	mailContentVersion            = 24
	phoneContentVersion           = 25
	workroomRoundsVersion         = 26
	supplyQuestionVersion         = 27
	helperGreetingVersion         = 28
	regrowthContentVersion        = 29
	bakingContentVersion          = 30 // Learnable kneading at the prep bench.
	workroomToolUseVersion        = 31 // Baker maintains the bench after collecting the order.
	groupConversationVersion      = 32 // A bystander can remember a check-in they can see.
	answerFirstVersion            = 33 // A bystander can answer a visible check-in before the person asked.
	secondTableVersion            = 34 // A second table talks on its own during the check-in lulls.
	outgoingVersion               = 35 // A seeded outgoing level decides who speaks up at the second table.
	chimeInVersion                = 36 // An outgoing person at the table answers for someone who doesn't know.
	speakUpChanceVersion          = 37 // Outgoing is a seeded chance to answer first, not a fixed threshold.
	tableOpenerVersion            = 38 // Outgoing weighs a seeded chance of who opens the second table's talk.
	readinessVersion              = 39 // Readiness, the outgoing level moved by feelings, replaces it at the second table.
	groupFeelingsVersion          = 40 // Being thanked pleases, and a silent table embarrasses; both fade and move readiness.
	companyShiftVersion           = 41 // Familiar company makes someone readier to speak, and strangers less ready.
	tableWaysVersion              = 42 // The player starts mid-scale, and introverted and outgoing moments offer different ways to ask.
	cutInVersion                  = 43 // The player can cut in on the table's talk; it lands or is talked over.
	growthVersion                 = 44 // Speaking up when introverted, or gardening alone, moves someone along the scale.
	expressionsVersion            = 45 // Residents' feelings show in their faces, and onlookers remember what they saw.
	talkOverVersion               = 46 // An irritated or very outgoing person at the table can talk over the player.
	tableTalkOverVersion          = 47 // An irritated person at the table can talk over the other; talking over lets off steam.
	calmerTalkOverVersion         = 48 // Being talked over by someone you know irritates less, and letting off steam speeds the fade.
	affectionVersion              = 49 // Someone who pleases you is liked a little more, and liked company makes you readier to speak.
	complainVersion               = 50 // Someone irritated complains at the table; hearing them out makes them like you, but it can wear on you.
	trustVersion                  = 51 // Someone whose word checks out is trusted a little more, and trusted company makes you readier to speak.
	lieVersion                    = 52 // Made-up rumors can be checked with the named witness; a lie found out costs trust, down into distrust.
	passRumorVersion              = 53 // Residents pass on rumors they haven't checked; passing on an untrue one costs a step of trust.
	playerWitnessVersion          = 54 // A resident's made-up rumor can name the player as its witness.
	correctionVersion             = 55 // Someone who overhears a rumor naming them can set the record straight with whoever heard it.
	witnessReactsVersion          = 56 // A witness whose name was used in a lie likes the teller less, and finds out when asked about it.
	fadeVersion                   = 57 // Affection and trust fade a step toward nothing when nothing renews them.
	// traitsVersion (58, in traits.go): characters have five personality traits, and Nerves sets how long unsettling feelings last.
	// emotionalEnduranceVersion (59, in emotional_endurance.go): people wear on each other, and wearing out and recovering trains it.
	// workerOutgoingVersion (60, in traits.go): the workers have an outgoing level too.
	// traitEffectsVersion (61, in trait_effects.go): Warm, Careful and Curious have their first effects, at both ends.
	// moodVersion (62, in mood.go): a running mood moves readiness and how long slights last.
	// questVersion (63, in quests.go): a resident keeps a mirror and asks for something in return.
	// strengthVersion (64, in strength.go): everyone has a strength, and everything has a weight.
	// keepsakeVersion (65, in quests.go): the seed picks the quest's keepsake, not always a mirror.
	// intellectVersion (66, in intellect.go): everyone has an intellect; reading trains it and it opens a line.
	// charmVersion (67, in charm.go): everyone has a charm; it smooths things over and makes a first impression.
	// coordinationVersion (68, in coordination.go): everyone has a coordination; it hides a discreet take and quiets a drop.
	// perceptionVersion (69, in perception_stat.go): everyone has a perception; it notices, hears farther and spots the hidden.
	// jobsVersion (70, in jobs.go): the workers' jobs train the stats they use.
	// workOutcomesVersion (71, in work_outcomes.go): the baker bakes bread and the porter restocks flour, drawing on their stats.
	// tuningVersion (72, in strength.go): each stat level takes as many sessions of practice as the level.
	// townVersion (73, in town.go): the player chooses the town's size, and the seed makes its townsfolk.
	// streetVersion (74, in street.go): the townsfolk's homes line a street with numbered front doors.
	// outingVersion (75, in outings.go): the townsfolk go out each day to visit the bakery.
	// businessVersion (76, in business.go): businesses line the street, each with a townsperson working there.
	// familyVersion (77, in family.go): the townsfolk live as singles, couples and families.
	// changeVersion (78, in changes.go): flour is used up, sprigs wilt, and requests come and go.
	// narratorVersion (79, in narrator.go): the town's changes are events, and each day opens with a line.
	// visitVersion, mysteryVersion (80, in visit.go and mystery.go): someone home lets in a knocker they know, and a mystery pack's town gets its setup.
	// clueVersion (81, in clues.go): a mystery's evening is seen and remembered, anyone can be asked about last night, and the culprit lies.
	// accuseVersion (82, in accuse.go): a mystery can be solved, or lost, by accusing someone.
	// kinshipVersion (83, in kinship.go): people whose natures clash warm to each other more slowly, and kindred spirits faster.
	// waysVersion (84, in ways.go): consoling, speaking plainly, drawing someone out and keeping it short come from a speaker's nature.
	// reactVersion (85, in react.go): one rule decides how people feel, and adds being helped, a lie found out and bad news.
	// valuesVersion (86, in values.go): people hold values, from the town's culture through their household, and honesty, family and privacy guide them.
	// needsVersion (87, in needs.go): people have needs; focus, mood and the townsfolk's outings follow them.
	// keptVersion (88, in memories.go): feelings are remembered, the strongest are kept, told and shape people.
	// goalsVersion (89, in goals.go): grown-ups and the player hope for something in life; it colours needs and talk, pulls at the player and guides the narrator.
	// hardenedVersion (90, in hardened.go): in a town with death, each death heard of softens the next.
	// historyVersion (91, in history.go): the seed runs a town forward for years before the story, and relationships and memories come from it.
	// slipsVersion (92, in slips.go): a lie's teller may slip, and a sharp-eyed listener who knows them sees it.
	// solvableVersion (93, in solvable.go): a mystery the seed draws is drawn again until it can be solved, and a culprit living with the victim follows them out.
	// familyPastVersion (94, in history.go): a couple's past fits their home and children.
	// livedInVersion (95, in livedin.go): the workers keep each station an hour, a death wipes smiles, and the grieving stay home.
	// rereadVersion (96, in reread.go): the street crime is at the far end, motives fit the past, and no two people ask for the same thing.
	// talkPauseVersion (97, in talk_pause.go): a townsperson greeted or spoken to stops a few minutes to talk.
	// readableVersion (98, in readable.go): front doors carry the family's name, and waits stop only for someone who comes close.
	// depthVersion (99, in depth.go): a mystery weapon's build shows when examined, to match against the wound.
	// confrontVersion (100, in confront.go): someone who found out a lie can confront its teller, players and townsfolk alike.
	// hostVersion (101, in depth.go): a host stays a few minutes with the visitor they let in.
	// foundationVersion (102, in foundation.go): waits pass people you know and say who stopped them, and errands are told.
	// stackVersion (103, in stacking.go): a day's meetings share one place in its recap.
	// everydayVersion (104, in everyday.go): following at pace, a prep bench, no second introductions, and done errands remembered.
	// fearVersion (105, in fear.go): the culprit fears who asks, keeps them out and gets rid of the weapon, and seeing the fall is remembered.
	// confideVersion (106, in confide.go): the frightened culprit tells the one they trust most, and others may overhear.
	// mannersVersion (107, in manners.go): outgoing people offer news unasked, introverts open up in a quiet word, and the grieving are offered sympathy.
	// griefVersion (108, in grief.go): grief and sympathy differ by person, the bereaved are called on, and sympathy is a moment of the story.
	// deathHitsVersion (109, in death_hits.go): a death lowers each person's mood by their way of grieving, nerves and the seed, and grief shows on the face.
	// moodPaceVersion (110, in mood_pace.go): moods fade at each person's pace, by nerves, warmth and the seed, and some swing two steps a feeling.
	// pleasureVersion (111, in pleasure.go): pleasure lasts by warmth and the seed, thanks can leave prickly people unmoved, and goals lift each person differently.
	// facesVersion (112, in faces.go): each person shows or conceals feelings in their own seeded way.
	// fearWaysVersion (113, in fear_ways.go): fear varies by person in weapon disposal, confiding and shutting out or going quiet.
	// longActionWordingVersion (129, in action_wording.go): long rests, kneads and watering lines come from the catalog.
	// ordinaryPlayProofVersion (192, in ordinary_play_proof.go): multi-seed bakery-free ordinary play proof for depth item 4.
	// sleepBreaksVersion (237, in talk_breaks.go): lying down to sleep ends a quiet stretch.
	// toldOnceVersion (238, in told_once.go): a long wait or walk doesn't repeat its last step's lines.
	// shiftTalkVersion (239, in shift_talk.go): a worker answers an overheard check-in only to a coworker.
	// notInSightVersion (240, in not_in_sight.go): naming what isn't in view is told “You can't see that from here.”
	// knownPlacesVersion (241, in known_places.go): someone long in town has no first visit to its shops.
	// walkOverVersion (242, in walk_over.go): what's in view but out of reach says to walk over first.
	// waitOpensVersion (243, in told_once.go): a long wait always opens with “You wait.”
	// eatingVersion (244, in eating.go): anyone can eat food they carry.
	// foodEggVersion (245, in food_eggs.go): the laying coop's food eggs, and a stocked pantry.
	// mealsVersion (246, in meals.go): townsfolk eat breakfast at home, and eating together pleases.
	// firstSightVersion (247, in first_sight.go): a thing first seen is “a”, then “the”.
	// mealHabitsVersion (248, in meal_habits.go): breakfast habits, and grief at a meal that comes and goes.
	// eggKindsVersion (249, in egg_kinds.go): many kinds of egg, each holding a cooked dish, from a coop of three animals.
	// eggTalkVersion (250, in egg_talk.go): remarking on the eggs, answered in each person's own take.
	// nightVersion (251, in night.go): everyone goes home to sleep at their own time, and sleepers miss what happens.
	// masterVersion (268, in master.go): a fighting stat, the martial-arts master, and lessons.
	// mysteryLawVersion (267, in mystery_law.go): a named culprit is taken away; one never named owns up or gets away.
	// rewindVersion (266, in rewind.go): a keepsake in the cell offers to turn time back to before the deed.
	// arrestVersion (265, in arrest.go): the law comes for whoever started a fight, and holds them a while.
	// fightVersion (264, in fight.go): attacks settled by rolls, wounds that heal, and reactions by nature.
	// alarmVersion (263, in alarm.go): shouting for help, and an officer who hears it coming.
	// lawVersion (262, in law.go): a police station, its constables on patrol, and its number.
	// busyStreetVersion (261, in long_wait.go): in a big town only someone who matters stops a wait by passing.
	// sizesVersion (260, in preview.go): large towns of 150 to 200 and cities of 250 to 420, with a shorter opening.
	// workForAllVersion (259, in staff.go): a big town's businesses hire until about two in three grown-ups work.
	// handsAtWorkVersion (258, in staff.go): a big town's hands work at a station by the bench or the door, and train at it.
	// catalogHandsVersion (257, in staff.go): a big town draws from forty kinds of business, has more of them, and hires hands in roles such as apprentice.
	// handsVersion (256, in staff.go): in a big town the workplace has hands from the townsfolk, on shifts.
	// staffVersion (255, in staff.go): in a town bigger than the town size, businesses have helpers working shifts.
	// sideStreetVersion (254, in side_streets.go): a town too big for one street has side streets branching off it.
	// castHomesVersion (253, in cast_homes.go): the staff and the second table have flats on the street, and eat, sleep and wake like anyone.
	// hungerVersion (252, in hunger.go): once a day from waking, the hungry ailment, and supper at home.
	// longQuietVersion (236, in long_quiet.go): a long quiet stretch mostly in one part is named for it.
	// hardNewsVersion (235, in hard_news.go): hard news passed on draws concern, not thanks.
	// passingByVersion (234, in passing_by.go): known townsfolk passing by don't stop a wait.
	// talkBreaksVersion (233, in talk_breaks.go): a conversation ends a quiet stretch.
	// heardSympathyVersion (232, in heard_sympathy.go): overheard sympathy ends a quiet stretch.
	// workplaceGoodsVersion (231, in workplace_goods.go): talk of the batch names what's baked.
	// familyNamesVersion (230, in family_names.go): close family are told of by first name.
	// alibiPronounVersion (229, in alibi_pronoun.go): an alibi names its witness's pronoun.
	// griefVoiceVersion (228, in grief_voice.go): mourners answer small talk without a bright voice or gesture.
	// workplaceNameVersion (227, in workplace_name.go): the starting workplace goes by its own kind.
	// alibiBeatVersion (226, in mystery_replay.go): an alibi is a beat of its own, not a rumor.
	// indoorFloorVersion (225, in mystery_replay.go): something lying indoors is on the floor.
	// lastNightEndVersion (224, in mystery_replay.go): “last night” ends at 6:00 the next morning.
	// quietWalkVersion (223, in connected_beats.go): walking doesn't relist what stayed where it was.
	// packVoiceVersion (222, in pack_voice.go): packs can tell catalog lines in their own voice.
	// retoldVersion (221, in retold_questions.go): questions retold in a running conversation.
	// replyGestureVersion (220, in reply_gestures.go): small gestures with everyday replies.
	// connectedBeatsVersion (219, in connected_beats.go): noticed coming, back to work, no relisting on the way in.
	// shortMenuVersion (218, in short_menu.go): a short menu of what to say next after something is said.
	// quietTalkVersion (217, in quiet_talk.go): scene notes wait while someone talks.
	// everydayVoiceVersion (216, in everyday_voice.go): own words for greetings and news questions; small-talk replies in the listener's voice.
	// tableFollowUpVersion (215, in resident_follow_up.go): the two at the second table follow the thread too.
	// residentFollowUpVersion (214, in resident_follow_up.go): coworkers may ask what's on each other's mind and follow the thread.
	// followUpMoreVersion (213, in follow_up_more.go): the dead are asked about in the past; ask about a lie or a wedding.
	// followUpThingVersion (212, in follow_up_thing.go): after a memory, ask about what happened too.
	// followUpVersion (211, in follow_up.go): after hearing a memory about someone, ask what they're like.
	// tableSeatVersion (210, in table_seats.go): people at the second table show as sitting at the table.
	// favourMemoryVersion (209, in favour_memories.go): a remembered favour keeps what was brought and why, and is told that way.
	// kneadShapingVersion (208, in coordination.go): kneading practises coordination as well as strength.
	// reportNamesVersion (207, in report_names.go): reports name townsfolk without “the” and the player by their own name.
	// handTaskVersion (206, in lend_a_hand.go): lending a hand asks for the stats the task uses; someone short is turned down kindly.
	// townsfolkFurnishingVersion (205, in home_furnishings.go): each townsperson's flat is furnished from the catalog, seeded per household.
	// lookAroundVersion (204, in look_around.go): search looks around a room and may find smaller details, by perception.
	// reputationVersion (203, in reputation.go): good turns are witnessed and retold, and each person thinks better of the helper from what they saw or heard.
	// lendHandVersion (202, in lend_a_hand.go): anyone can ask a worker on duty for work, knead for them and be thanked.
	// needfulRequestsVersion (201, in needful_requests.go): morning requests come from people's work and home needs, with lunch from the stand.
	// quietSoundVersion (200, in quiet_sounds.go): careful listening may catch a furnishing's quiet sound, by perception.
	// closerLookVersion (199, in closer_look.go): looking closer at furniture may find a smaller detail, by perception.
	// homeFurnishingVersion (198, in home_furnishings.go): the player's home is furnished from the catalog, details on a closer look.
	// recalledFeelingsVersion (197, in recalled_feelings.go): a retold memory brings back its feeling by person and memory.
	// unsettlingWaysVersion (196, in unsettling_ways.go): embarrassment and irritation land, grow and last by person.
	// residentFramingVersion (195, in resident_framing.go): the book calls a player known in town a neighbour, not a stranger.
	// verbAgreementVersion (194, in verb_agreement.go): “she was having a hard time” agrees with its speaker.
	// streetBusinessCatalogVersion (193, in street_business.go): street jobs come from catalog places.
	// perceptionReceiptWordingVersion (191, in perception_receipt_wording.go): receipt sensation kinds audit against scene-* catalog phrases.
	// homeStyleWordingVersion (190, in home_style_wording.go): home enter and exit lines resolve through spatial-home phrases only.
	// griefReplyWordingVersion (189, in grief_reply_wording.go): sympathy answers by grief way and family tie come from the catalog.
	// journalPerceptionWordingVersion (188, in journal_perception_wording.go): journal personal sensations and wait reread shells come from the catalog.
	// griefConfessionWordingVersion (187, in grief_confession_wording.go): sympathy overheard lines and confession wording come from the catalog.
	// identityPronounWordingVersion (186, in identity_pronoun_wording.go): not-breathing lines, cast identity and confession overhear leads come from the catalog.
	// landmarkWordingVersion (185, in landmark_wording.go): cross-threshold sight landmark phrases come from the catalog.
	// plantJournalWordingVersion (184, in plant_journal_wording.go): planter change journal lines and landmark location joins come from the catalog.
	// discoveryWordingVersion (183, in discovery_wording.go): journal discovery labels and location parsing use catalog sight wording.
	// sceneLocationWordingVersion (182, in scene_location_wording.go): relative bearings, carry lines and examination placement states come from the catalog.
	// sceneAppearanceWordingVersion (181, in scene_appearance_wording.go): visible entity labels, examination states and play-line quote shells come from the catalog.
	// tableSocialWordingVersion (180, in table_social_wording.go): table complaints, correction replies and default table talk come from the catalog.
	// coordinatorWordingVersion (179, in coordinator_wording.go): confront prompts, table-aside witness lines and plant observation labels come from the catalog.
	// checkInAccountWordingVersion (178, in check_in_wording.go): check-in accounts, confront replies and mail addresses come from the catalog.
	// playerMomentWordingVersion (171, in player_moment_wording.go): sleep and examination finding shells come from the catalog.
	// dialogueShellWordingVersion (170, in dialogue_shell_wording.go): composed say, tell, table and cut-in dialogue shells come from the catalog.
	// spatialWordingVersion (169, in spatial_wording.go): read, mail, phone, harvest and other live action lines come from the catalog.
	// witnessWordingVersion (166, in witness_wording.go): expression memories, perceived-clause glue, batch adjectives and witnessed-action verbs come from the catalog.
	// chronicleWordingVersion (164, in chronicle_wording.go): developer chronicle sentences for town events come from the catalog.
	// openingDetailWordingVersion (163, in opening_detail_wording.go): shop-age blurbs, lasting ties and mystery narrator lines come from the catalog.
	// settingWordingVersion (161, in setting_wording.go): world and origin opening lines come from the catalog.
	// contentPhraseWordingVersion (159, in content_phrase_wording.go): pack goal and epigraph lines load from the catalog when present.
	// epigraphWordingVersion (158, in epigraph_wording.go): base-game day-opening lines and sources come from the catalog.
	// journalOutcomeVerbWordingVersion (158, in journal_outcome_verb_wording.go): dynamic journal mirrors of “You {verb} …” outcomes come from the catalog.
	// journalRecapVoiceWordingVersion (157, in journal_recap_voice_wording.go): low, bright, blunt and warm recap overrides come from the catalog.
	// journalRecapWordingVersion (156, in journal_recap_wording.go): plain recap and remember lines, journal people copy and walk arrival narration come from the catalog.
	// journalIndexWordingVersion (155, in journal_index_wording.go): journal indexes, leads, accounts, sighting templates and sensations come from the catalog.
	// journalOutcomeWordingVersion (154, in journal_outcome_wording.go): fixed journal mirrors of common action outcomes come from the catalog.
	// journalProseWordingVersion (153, in action_wording.go): journal conversation lines, chapter titles, waits and opening a container come from the catalog.
	// narrationDiscoveryWordingVersion (152, in action_wording.go): discovery, movement and place narration comes from the catalog.
	// narrationWordingVersion (151, in action_wording.go): sympathy, journal witness lines and live narration shells come from the catalog.
	// scenePresenceWordingVersion (150, in action_wording.go): recognition, faces, grief, mystery questions and base goal hopes come from the catalog.
	// witnessDetailWordingVersion (149, in action_wording.go): sound and object sighting fragments, scene visibility and rumor corrections come from the catalog.
	// sightingClauseWordingVersion (148, in action_wording.go): sighting reports and observed-action clauses come from the catalog.
	// dialogueRelayWordingVersion (147, in action_wording.go): relay and overheard report templates come from the catalog.
	// sceneNarrationWordingVersion (146, in action_wording.go): scene sensations and perceived-action sighting fragments come from the catalog.
	// dialogueMemoryWordingVersion (145, in action_wording.go): mind and bread answers, kept-memory retellings, intro sightings and walk reach narration come from the catalog.
	// dialogueAnswerWordingVersion (144, in action_wording.go): confirm, notice, contact and supply answers come from the catalog.
	// dialogueComposedWordingVersion (143, in action_wording.go): empty-topic replies and rumor retellings come from the catalog.
	// dialogueReplyWordingVersion (142, in action_wording.go): common replies, check-in answers and rumor phrasing come from the catalog.
	// talkMenuWordingVersion (141, in action_wording.go): the ordinary talk menu and nature lines come from the catalog.
	// playerSeededStatsVersion (140, in player_stats.go): a sized town draws the player's starting stats from the seed, as residents do.
	// roleLinkedVersion (139, in role_abilities.go): the player's seeded role nudges starting abilities and their nature is drawn, not fixed at the middle.
	// moodThresholdVersion (138, in mood_threshold.go): where low and good spirits begin differs by person.
	// familyIdentityVersion (137, in cast_identity.go): a sentence about a partner names their saved identity.
	// castIdentityVersion (136, in cast_identity.go): a grown person has a saved identity and attraction, drawn apart from name, personality and pronouns.
	// narrationPronounVersion (135, in speech_pronouns.go): check-ins, introductions and narration use the person's saved pronouns.
	// speechPronounVersion (134, in speech_pronouns.go): rumors and reported sightings use the person's saved pronouns.
	// castPronounVersion (133, in cast_pronouns.go): every grown actor gets seeded pronouns in sized towns.
	// dialogueWordingVersion (133, in action_wording.go): preview, introductions and give dialogue come from the catalog.
	// playerIdentityVersion (131, in player_identity.go): the player has a seeded name, role and pronouns.
	// questWordingVersion (130, in action_wording.go): errand and request wording comes from the catalog.
	// actionWordingVersion (128, in action_wording.go): knead feedback and easy command hints come from the catalog.
	// roomContentVersion (127, in room_contents.go): workplace and shop fixtures come from the catalog.
	// residentContactVersion (124, in resident_contacts.go): hosts and contacts come from the residents.
	// jobDutyVersion (123, in job_duty.go): workplace shifts, experience and duties come from catalog jobs.
	// workerIdentityVersion (122, in worker_identity.go): staff posts refer to separate people.
	// workplaceStaffVersion (121, in workplace_staff.go): saved catalog posts govern staffing.
	// workplaceLocationVersion (120, in workplace_location.go): the starting workplace has a location ID, catalog kind and entrance.
	// furnishingCatalogVersion (119, in catalog_furnishings.go): generated room objects have catalog names and instance IDs.
	// lexiconVersion (118, in lexicon_version.go): seeded food content comes from the offline SQLite lexicon.
	// streetFoodVersion (117, in street_food.go): each new town starts with food on its public street.
	// perceivedActionsVersion (116, in perceived_actions.go): action hints follow the observer’s view.
	// locationIDVersion (115, in location_id.go): a shop has its own identity independent of its kind.
	// greetingsVersion (114, in greetings.go): familiar greetings use ordinary conversation without another introduction.
	// latestTableVersion is the version new second-table towns use.
	latestTableVersion = tuningVersion
	// latestContentVersion is the newest version any town can have: a town the player sized.
	latestContentVersion = joinLawVersion
	fatigueLimit         = 5 // Steps since the last rest, capped during a break.
)

func (setup TownSetup) Generate(worldID string, clock *Timeline) (*Town, error) {
	if ApplyBundledLexicon != nil && !setup.LegacyRoom && !setup.beforeFamilies && !setup.beforeLocationIDs {
		ApplyBundledLexicon(&setup)
	}
	difficulty, ok := savedDifficulty(setup.Difficulty)
	if !ok {
		return nil, fmt.Errorf("unknown difficulty %q", setup.Difficulty)
	}
	b, err := setup.generate(worldID, clock)
	practice := setup.Practice || setup.Generated || setup.Workroom || setup.SecondTable
	if err == nil && b != nil && setup.MinuteClock {
		b.MinuteClock, b.ClockRules = true, latestClockRules
	}
	if err == nil && b != nil && setup.Content != nil {
		if b.ContentVersion < relationshipContentVersion {
			return nil, fmt.Errorf("content packs need a practice town")
		}
		if err := setup.Content.validate(); err != nil {
			return nil, err
		}
		b.Content = setup.Content // Before the home and the quest, which draw from its lists.
	}
	if err == nil && b != nil {
		err = b.applyStreetBusinesses(setup)
	}
	if err == nil && b != nil && setup.Town != "" {
		if err := b.addTownsfolk(setup.Town, setup.Population); err != nil { // Before the stats, so everyone gets them.
			return nil, err
		}
		if !setup.beforeFamilies {
			if err := b.addFamilies(); err != nil {
				return nil, err
			}
		}
		chosen := -1
		if setup.BusinessesChosen {
			chosen = setup.Businesses
		}
		if !setup.beforeFamilies && !setup.beforeLocationIDs {
			b.ContentVersion = locationIDVersion
		}
		withLaw := !setup.beforeFamilies && !setup.beforeLocationIDs && latestContentVersion >= lawVersion
		if withLaw {
			b.lawOfficers = b.pickOfficers() // Before the shops, which take whoever's left (law.go).
		}
		if err := b.addBusinesses(chosen); err != nil {
			return nil, err
		}
		if withLaw {
			office, err := setup.lawOffice(b.Seed)
			if err != nil {
				return nil, err
			}
			b.addLaw(office) // Its station after the shops, last on the list.
		}
		b.addStreet()
		b.ContentVersion = latestContentVersion
		if setup.beforeLocationIDs {
			b.ContentVersion = greetingsVersion
		}
		b.addHands() // staff.go
		b.addHelpers()
		if err := b.addBusinessRoomFixtures(setup, clock); err != nil {
			return nil, err
		}
		b.nameDoors()                                     // For their households (readable.go).
		afterThePast := b.ContentVersion >= rereadVersion // The mystery draws on the town's past (reread.go).
		if !afterThePast {
			if err := b.addMystery(); err != nil {
				return nil, err
			}
		}
		if setup.beforeFamilies {
			b.ContentVersion = businessVersion
		}
		if err := b.addPrepBench(setup, clock); err != nil { // After any step back to an older version, which has none (everyday.go).
			return nil, err
		}
		if err := setup.addActionPhrases(b); err != nil {
			return nil, err
		}
		if err := b.applyPackVoice(); err != nil { // How the packs tell it (pack_voice.go).
			return nil, err
		}
		b.nameWorkplacePhone() // workplace_name.go
		if b.ContentVersion < workplaceGoodsVersion {
			b.WorkplaceGoods = "" // Older towns save no such thing (workplace_goods.go).
		}
		if err := setup.addPlayerIdentity(b); err != nil {
			return nil, err
		}
		if err := setup.seedCastPronouns(b); err != nil {
			return nil, err
		}
		if err := setup.seedCastIdentity(b); err != nil {
			return nil, err
		}
		b.addValues()  // After the families, whose households pass values on.
		b.addHistory() // After the values, which the past's lies weigh; before the goals, which the past may have met.
		if afterThePast {
			if err := b.addMystery(); err != nil {
				return nil, err
			}
		}
		if b.ContentVersion >= streetFoodVersion {
			if setup.FoodCatalog == nil {
				return nil, fmt.Errorf("missing town content catalog")
			}
			if err := b.addStreetFood(setup); err != nil {
				return nil, err
			}
			b.markFood() // eating.go
		}
		b.addGoals() // After the families: someone with a partner doesn't hope to find one.
	}
	if err == nil && b != nil {
		b.Difficulty = difficulty
		b.giveEmotionalEndurance() // The player's level depends on the difficulty.
		b.giveStrength()
		b.giveIntellect()
		b.giveCharm()
		b.giveCoordination()
		b.givePerception()
		b.giveFighting() // master.go
		if err := setup.applyPlayerRoleAbilities(b); err != nil {
			return nil, err
		}
		if practice {
			b.addHome()      // Before the history: a basement's host knows the player.
			b.addCastHomes() // After the player's home, whose host is one of the townsfolk (cast_homes.go).
			if b.ContentVersion >= busyStreetVersion && len(b.SideStreets) > 0 {
				b.nameDoors() // Their flats can make two doors' names clash (readable.go).
			}
			if err := b.addHomeFurnishings(setup, clock); err != nil {
				return nil, err
			}
			if err := b.addTownsfolkFurnishings(setup, clock); err != nil {
				return nil, err
			}
			b.addFood() // food_eggs.go
		}
		b.startKnown()
		b.addQuests()
	}
	if err == nil && b != nil {
		b.seedMoodThresholds()
	}
	return b, err
}

func (setup TownSetup) generate(worldID string, clock *Timeline) (*Town, error) {
	setup.Generated = setup.Generated || setup.Workroom
	if setup.SecondTable && setup.Generated {
		return nil, fmt.Errorf("the second table needs a plain practice bakery")
	}
	setup.Practice = setup.Practice || setup.SecondTable
	if (!setup.Resident && !setup.Practice && !setup.Generated) || clock == nil {
		return setup.generateStartingRoom(worldID, clock)
	}
	// Publish the geography and both profile draws together.
	staged := *clock
	staged.draws = maps.Clone(clock.draws)
	b, err := setup.generateStartingRoom(worldID, &staged)
	if err == nil {
		err = b.addWorkplaceStaff()
	}
	if err != nil {
		return nil, err
	}
	for _, post := range b.staffPosts() {
		role := post.LocalID()
		draw, err := staged.Draw("personality/" + role)
		if err != nil {
			return nil, err
		}
		id := url.PathEscape(worldID) + "/" + role
		resident := b.Entities[id]
		resident.RestInPlacePercent = 1 + int(draw%99)
		b.Entities[id] = resident
	}
	b.ContentVersion = personalityContentVersion
	if setup.Practice || setup.Generated {
		// One version number for a new town. Phone, mail, harvest, and the
		// other practice rules stay active because each check is >= its own version.
		b.ContentVersion = groupConversationVersion
		prefix := url.PathEscape(worldID) + "/"
		for _, post := range b.Staff {
			if detail := townCloseDetails[post.Role]; setup.Town == "" && detail != "" {
				id := prefix + post.LocalID()
				person := b.Entities[id]
				person.CloseDetail = detail
				b.Entities[id] = person
			}
		}
		for localID, detail := range townCloseDetails {
			id := prefix + localID
			entity, ok := b.Entities[id]
			if !ok {
				continue
			}
			entity.CloseDetail = detail
			b.Entities[id] = entity
		}
		if b.SupplyHolder == "" {
			utensil := b.Entities[prefix+"spoon"]
			utensil.DropSound = Clatter
			b.Entities[prefix+"spoon"] = utensil
		}
		id := b.supplyHolderID()
		holder := b.Entities[id]
		holder.ProvidesCover = true
		b.Entities[id] = holder
		streetPhone := b.Entities[prefix+"player"].Placement
		streetPhone.Cell.Y++
		insidePhone := b.Entities[b.streetDoorID()].Placement
		insidePhone.Cell.X++
		insidePhone.Cell.X++
		b.Entities[prefix+"street-phone"] = SpatialEntity{Name: "street phone", Kind: Telephone, Placement: streetPhone}
		b.Entities[prefix+"bakery-phone"] = SpatialEntity{Name: "bakery phone", Kind: Telephone, Placement: insidePhone}
		at := b.Entities[prefix+"player"].Placement
		at.Cell.X--
		b.Entities[prefix+"mint"] = SpatialEntity{Name: "mint planter", Kind: Planter, Placement: at,
			CloseDetail: "a brass watering spout over the soil"}
		b.PrepCell = b.Entities[b.streetDoorID()].Placement.Cell
		b.PrepCell.X++
		for _, post := range b.staffPosts() {
			if b.startsWithBaking(post.Role) {
				id := prefix + post.LocalID()
				baker := b.Entities[id]
				baker.BakingBouts = 1
				b.Entities[id] = baker
			}
		}
		if setup.SecondTable {
			b.ContentVersion = latestTableVersion
			if err := b.addSecondTable(prefix); err != nil {
				return nil, err
			}
			for _, role := range tableRoles {
				draw, err := staged.Draw("confidence/" + role)
				if err != nil {
					return nil, err
				}
				person := b.Entities[prefix+role]
				person.Outgoing = seededOutgoing(draw)
				b.Entities[prefix+role] = person
			}
			player := b.Entities[prefix+"player"]
			player.Outgoing = middleOutgoing
			b.Entities[prefix+"player"] = player
			b.giveTraits()
		}
		if setup.Generated {
			if setup.Workroom {
				if err := b.addWorkroom(prefix); err != nil {
					return nil, err
				}
			}
			if err := b.furnish(&staged, prefix); err != nil {
				return nil, err
			}
		}
	}
	*clock = staged
	return b, nil
}

// generateNotebookTown builds a starting room with workplace staff for notebook tests.
func generateNotebookTown(setup TownSetup, worldID string, clock *Timeline) (*Town, error) {
	b, err := setup.generateStartingRoom(worldID, clock)
	if err != nil {
		return nil, err
	}
	return b, b.addWorkplaceStaff()
}

// GenerateTown builds the historical content-version-1 room (town/bakery, town/crate,
// town/spoon) so published old-save hashes and the v1 layout tests can reconstruct
// those snapshots. New games use generateStartingRoom.
func GenerateTown(worldID string, timeline *Timeline) (*Town, error) {
	b, streetEntry, err := generateStreet(worldID, timeline)
	if err != nil {
		return nil, err
	}
	b.addWorkplaceInterior(streetEntry)
	return b, nil
}

func (b *Town) addInteriorWalls(row int, spaceID, doorName string) {
	b.InteriorID = spaceID
	for y, cells := range b.Cells {
		for x := 2; x < len(cells); x++ {
			cells[x] = TownCell{SpaceID: b.InteriorID, Wall: x == 2 && y != row}
		}
	}
	b.Entities[b.streetDoorID()] = SpatialEntity{Name: doorName, Kind: Door, Placement: Placement{Cell: CellPosition{b.FloorID, 2, row}}}
}
func (b *Town) addWorkplaceInterior(row int) {
	prefix := url.PathEscape(b.WorldID) + "/"
	b.addInteriorWalls(row, prefix+"bakery", "bakery door")
	onFloor := func(x, y int) Placement {
		return Placement{Cell: CellPosition{FloorID: b.FloorID, X: x, Y: y}}
	}
	for id, e := range map[string]SpatialEntity{
		prefix + "crate": {Name: "crate", Kind: Container, Placement: onFloor(3, row-1)},
		prefix + "spoon": {Name: "wooden spoon", Kind: Item, Portable: true, Placement: Placement{HolderID: prefix + "crate"}},
	} {
		b.Entities[id] = e
	}
}

// PositionOf follows the placement chain to its floor cell, checking each
// reference. The holder's position determines the position of its contents.
func (b *Town) PositionOf(id string) (CellPosition, error) {
	seen := make(map[string]bool)
	for {
		entity, ok := b.Entities[id]
		if !ok {
			return CellPosition{}, fmt.Errorf("unknown entity %q", id)
		}
		if seen[id] {
			return CellPosition{}, fmt.Errorf("placement cycle at %q", id)
		}
		seen[id] = true
		p := entity.Placement
		if p.HolderID == "" {
			cell := p.Cell
			if !b.isFloorCell(cell) {
				return CellPosition{}, fmt.Errorf("invalid floor cell for %q", id)
			}
			return cell, nil
		}
		if p.Cell != (CellPosition{}) {
			return CellPosition{}, fmt.Errorf("entity %q has both a cell and a holder", id)
		}
		holder, ok := b.Entities[p.HolderID]
		if !ok || (holder.Kind != Container && holder.Kind != Actor) {
			return CellPosition{}, fmt.Errorf("invalid holder %q for %q", p.HolderID, id)
		}
		id = p.HolderID
	}
}

// Validate checks space references and every entity's chain of parents.
func (b *Town) Validate() error {
	prefix := url.PathEscape(b.WorldID) + "/"
	if err := b.validateGround(); err != nil {
		return err
	}
	if err := b.validFirstSeen(); err != nil { // first_sight.go
		return err
	}
	expectedInterior := prefix + "bakery"
	switch b.InteriorID {
	case prefix + "workplace-1":
		expectedInterior = prefix + "workplace-1"
		if b.InteriorKind == "" {
			return fmt.Errorf("missing workplace kind")
		}
	case prefix + "bakery":
	default:
		return fmt.Errorf("invalid bakery space identities")
	}
	if b.ContentVersion >= workplaceLocationVersion && expectedInterior == prefix+"bakery" {
		return fmt.Errorf("invalid bakery space identities")
	}
	if err := b.validHistory(); err != nil {
		return err
	}
	if _, ok := savedDifficulty(b.Difficulty); !ok || b.Difficulty == Medium {
		return fmt.Errorf("invalid difficulty %q", b.Difficulty)
	}
	if b.ClockRules < 0 || b.ClockRules > latestClockRules || (b.ClockRules > 0 && !b.MinuteClock) {
		return fmt.Errorf("invalid town time rules %d", b.ClockRules)
	}
	for y, row := range b.Cells {
		for x, cell := range row {
			if cell.SpaceID != b.StreetID && cell.SpaceID != b.InteriorID && !(b.GeneratorVersion >= 3 && cell.SpaceID == prefix+"workroom") {
				return fmt.Errorf("cell (%d,%d) references unknown space %q", x, y, cell.SpaceID)
			}
		}
	}
	if err := b.validHome(); err != nil {
		return err
	}
	if err := b.validBed(); err != nil {
		return err
	}
	if err := b.validContent(); err != nil {
		return err
	}
	if err := b.validateStaff(); err != nil {
		return err
	}
	if err := b.validTown(); err != nil {
		return err
	}
	if err := b.validStreet(); err != nil {
		return err
	}
	if err := b.validFights(); err != nil { // fight.go
		return err
	}
	if err := b.validArrests(); err != nil { // arrest.go
		return err
	}
	if err := b.validRewind(); err != nil { // rewind.go
		return err
	}
	if !b.validMysteryLaw() { // mystery_law.go
		return fmt.Errorf("invalid mystery outcome")
	}
	if err := b.validMaster(); err != nil { // master.go
		return err
	}
	if err := b.validJoinLaw(); err != nil { // join_law.go
		return err
	}
	if !b.validCallouts() { // alarm.go
		return fmt.Errorf("invalid callouts")
	}
	if err := b.validBusinesses(); err != nil {
		return err
	}
	if err := b.validFamilies(); err != nil {
		return err
	}
	if err := b.validMysterySetup(); err != nil {
		return err
	}
	if err := b.validAccusations(); err != nil {
		return err
	}
	if err := b.validCrime(); err != nil {
		return err
	}
	if err := b.validQuests(); err != nil {
		return err
	}
	if err := b.validatePhrases(); err != nil {
		return err
	}
	if err := b.validatePlayerIdentity(); err != nil {
		return err
	}
	if err := b.validateCastPronouns(); err != nil {
		return err
	}
	if err := b.validateCastIdentity(); err != nil {
		return err
	}
	if err := b.validateMoodLines(); err != nil {
		return err
	}
	if err := b.validatePlayerRoleAbilities(); err != nil {
		return err
	}
	if b.ContentVersion >= bakingContentVersion {
		if !b.isFloorCell(b.PrepCell) || b.Cells[b.PrepCell.Y][b.PrepCell.X].SpaceID != b.InteriorID {
			return fmt.Errorf("invalid prep bench cell")
		}
	}
	for id, e := range b.Entities {
		if e.RequestedItem != "" && (b.GeneratorVersion != 4 || id != prefix+"order") {
			return fmt.Errorf("unexpected supply order on %q", id)
		}
		localID, inWorld := strings.CutPrefix(id, prefix)
		if !inWorld || !validID(localID) {
			return fmt.Errorf("invalid entity ID %q for world %q", id, b.WorldID)
		}
		if id == b.FloorID || id == b.StreetID || id == b.InteriorID {
			return fmt.Errorf("entity ID %q is already used by a space", id)
		}
		if err := b.validDeath(id, e); err != nil {
			return err
		}
		if err := b.validNeeds(id, e); err != nil {
			return err
		}
		if err := b.validKept(id, e); err != nil {
			return err
		}
		if err := b.validGoal(id, e); err != nil {
			return err
		}
		if err := b.validHardened(id, e); err != nil {
			return err
		}
		if err := b.validRecalled(id, e); err != nil {
			return err
		}
		if err := b.validNoticed(id, e); err != nil {
			return err
		}
		if err := b.validHelping(id, e); err != nil {
			return err
		}
		if err := b.validTalk(id, e); err != nil {
			return err
		}
		if err := b.validHeard(id, e); err != nil {
			return err
		}
		if e.SubtleDetail != "" && (b.ContentVersion < closerLookVersion || e.Kind != Bench) {
			return fmt.Errorf("invalid smaller detail on %q", id)
		}
		if e.QuietSound != "" && (b.ContentVersion < quietSoundVersion || e.Kind != Bench) {
			return fmt.Errorf("invalid quiet sound on %q", id)
		}
		if err := b.validDayVoices(id, e); err != nil {
			return err
		}
		if e.PausedUntil != 0 && (b.ContentVersion < talkPauseVersion || e.PausedUntil < 0 || !b.isTownsfolk(id)) {
			return fmt.Errorf("invalid pause for %q", id)
		}
		if err := b.validOuting(id, e); err != nil {
			return err
		}
		if err := b.validNight(id, e); err != nil { // night.go
			return err
		}
		if err := b.validHunger(id, e); err != nil { // hunger.go
			return err
		}
		if err := b.validFood(id, e); err != nil { // eating.go
			return err
		}
		if err := b.validEgg(id, e); err != nil { // food_eggs.go
			return err
		}
		if err := b.validChanges(id, e); err != nil {
			return err
		}
		if _, err := b.PositionOf(id); err != nil && !e.Gone {
			return err
		}
		if e.Kind == Bench && (b.ContentVersion < everydayVersion || e.Portable || e.Placement.HolderID != "" || !b.validBenchPlacement(id, e)) {
			return fmt.Errorf("invalid bench %q", id)
		}
		if e.Kind == Telephone && (b.ContentVersion < phoneContentVersion || e.Portable || e.Placement.HolderID != "") {
			return fmt.Errorf("invalid telephone %q", id)
		}
		if e.Outgoing != 0 && (e.Kind != Actor || b.ContentVersion < outgoingVersion || e.Outgoing < 1 || e.Outgoing > maxOutgoing) {
			return fmt.Errorf("invalid outgoing level for %q", id)
		}
		if (e.BusyWith != "" || e.BusyUntil != 0) && (e.Kind != Actor || !b.MinuteClock || b.ClockRules < longActionsOnTownTime ||
			longActionMinutes[e.BusyWith] == 0 || e.BusyUntil <= 0) {
			return fmt.Errorf("invalid long action for %q", id)
		}
		if e.Disconnected && e.Kind != Telephone {
			return fmt.Errorf("unexpected telephone state for %q", id)
		}
		if e.Kind == Planter {
			if b.ContentVersion < plantContentVersion || e.Portable || e.Placement.HolderID != "" ||
				b.Cells[e.Placement.Cell.Y][e.Placement.Cell.X].SpaceID != b.StreetID {
				return fmt.Errorf("invalid outdoor planter %q", id)
			}
			if b.ContentVersion >= harvestContentVersion {
				for harvest := 1; harvest <= e.Growth.HarvestCount; harvest++ {
					item, exists := b.Entities[sprigID(id, harvest)]
					if !exists || item.Kind != Item || !item.Portable || item.Name != "mint sprig" {
						return fmt.Errorf("invalid harvested sprig %d for %q", harvest, id)
					}
				}
				if b.ContentVersion < regrowthContentVersion {
					item, exists := b.Entities[sprigID(id, 1)]
					if exists != e.Growth.Harvested || (exists && (item.Kind != Item || !item.Portable || item.Name != "mint sprig")) {
						return fmt.Errorf("invalid harvested sprig for %q", id)
					}
				} else if e.Growth.Harvested && e.Growth.HarvestCount == 0 {
					return fmt.Errorf("missing harvest count for %q", id)
				}
			} else if e.Growth.Harvested {
				return fmt.Errorf("unexpected harvest for %q", id)
			}
		} else if e.Growth != (plantGrowth{}) {
			return fmt.Errorf("unexpected plant growth for %q", id)
		}
		if e.CloseDetail != "" && b.ContentVersion < examineContentVersion {
			return fmt.Errorf("unexpected examination detail for %q", id)
		}
		if e.ProvidesCover && (b.ContentVersion < coverContentVersion || e.Kind != Container || e.Portable || e.Placement.HolderID != "") {
			return fmt.Errorf("invalid cover for %q", id)
		}
		if e.HiddenBehind != "" && (e.Kind != Actor || e.Seated || !b.canHideBehind(e, e.HiddenBehind)) {
			return fmt.Errorf("invalid hiding place for %q", id)
		}
		if e.DropSound != "" && (b.ContentVersion < dropSoundContentVersion || e.Kind != Item || !e.Portable || e.DropSound != Clatter) {
			return fmt.Errorf("invalid drop sound for %q", id)
		}
		if e.StealthPractice != (stealthPractice{}) && (e.Kind != Actor || b.ContentVersion < stealthPracticeContentVersion) {
			return fmt.Errorf("unexpected stealth practice for %q", id)
		}
		if e.Attention != "" && (e.Kind != Actor || b.ContentVersion < answerFirstVersion || e.Attention == id || b.Entities[e.Attention].Kind != Actor) {
			return fmt.Errorf("invalid attention for %q", id)
		}
		if e.Occupied && (e.Kind != Actor || b.ContentVersion < answerFirstVersion) {
			return fmt.Errorf("unexpected weight for %q", id)
		}
		if e.WeightTurns != 0 && (e.Kind != Actor || b.ContentVersion < answerFirstVersion || e.WeightTurns < 0 || e.WeightTurns > b.weightLength()) {
			return fmt.Errorf("invalid weight for %q", id)
		}
		if !b.validHeardComplaints(e) {
			return fmt.Errorf("invalid complaints heard for %q", id)
		}
		if !b.validAffection(id, e) {
			return fmt.Errorf("invalid affection for %q", id)
		}
		if err := b.validHalfWarm(id, e); err != nil {
			return err
		}
		if err := b.validManners(id, e); err != nil {
			return err
		}
		if err := b.validValues(id, e); err != nil {
			return err
		}
		if !b.validTrust(id, e) {
			return fmt.Errorf("invalid trust for %q", id)
		}
		if err := b.validKnownBefore(id, e); err != nil {
			return err
		}
		if err := b.validMood(id, e); err != nil {
			return err
		}
		if err := b.validStrength(id, e); err != nil {
			return err
		}
		if err := b.validIntellect(id, e); err != nil {
			return err
		}
		if err := b.validCharm(id, e); err != nil {
			return err
		}
		if err := b.validCoordination(id, e); err != nil {
			return err
		}
		if err := b.validPerception(id, e); err != nil {
			return err
		}
		if err := b.validWorkOutcomes(id, e); err != nil {
			return err
		}
		if err := b.validEmotionalEndurance(id, e); err != nil {
			return err
		}
		if err := b.validTraits(id, e); err != nil {
			return err
		}
		if err := b.validPlaces(id, e); err != nil {
			return err
		}
		if !b.validFade(e) {
			return fmt.Errorf("invalid fading relationship for %q", id)
		}
		if !b.validateGroupFeelings(id, e) {
			return fmt.Errorf("invalid embarrassment or pleasure for %q", id)
		}
		if e.ReliefTurns != 0 && (e.Kind != Actor || b.ContentVersion < emotionContentVersion || e.ReliefTurns < 0 || e.ReliefTurns > b.reliefLength()) {
			return fmt.Errorf("invalid relief for %q", id)
		}
		if err := b.validatePractice(id, e); err != nil {
			return err
		}
		if err := b.validateBaking(id, e); err != nil {
			return err
		}
		hasProfile := b.ContentVersion >= personalityContentVersion && b.staffRole(localID)
		if hasProfile {
			if e.Kind != Actor || e.RestInPlacePercent < 1 || e.RestInPlacePercent > 99 {
				return fmt.Errorf("invalid rest preference for %q", id)
			}
		} else if e.RestInPlacePercent != 0 || e.SeekingRestSpot {
			return fmt.Errorf("unexpected rest preference for %q", id)
		}
		if e.WorkroomToolUseTick != 0 && (e.Kind != Actor || b.ContentVersion < workroomToolUseVersion) {
			return fmt.Errorf("unexpected workroom tool use for %q", id)
		}
		if e.SeekingRestSpot && e.Fatigue != fatigueLimit {
			return fmt.Errorf("invalid break in progress for %q", id)
		}
		if (e.Fatigue != 0 || e.Seated) && (e.Kind != Actor || b.ContentVersion < restContentVersion) {
			return fmt.Errorf("unexpected rest state for %q", id)
		}
		if e.Fatigue < 0 || e.Fatigue > fatigueLimit || (e.Seated && (e.Fatigue != 0 || e.Strides != 0)) ||
			e.Strides < 0 || e.Strides >= b.stridesPerLevel() || (e.Strides != 0 && (e.Kind != Actor || e.Fatigue == fatigueLimit)) {
			return fmt.Errorf("invalid fatigue for %q", id)
		}
	}
	return nil
}
