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
	Hobbies              []Hobby    `json:",omitempty"` // Their interests, with private skill (hobbies.go).
	Share                HobbyShare `json:",omitzero"`  // An open hobby question, or a meeting (hobby_share.go).
	CardsSkill           int        `json:",omitempty"` // Private skill at cards, from games finished (cards.go).
	CardsSessions        int        `json:",omitempty"`
	CardsTick            int64      `json:",omitempty"`
	FootballSkill        int        `json:",omitempty"` // Private skill at a kickabout, from games finished (football.go).
	FootballSessions     int        `json:",omitempty"`
	FootballTick         int64      `json:",omitempty"`
	CricketSkill         int        `json:",omitempty"` // Private skill at cricket, from games finished (cricket.go).
	BugSkill             int        `json:",omitempty"` // Private skill at finding bugs, from looking (bugs.go).
	BugSearches          int        `json:",omitempty"`
	BugsFound            []string   `json:",omitempty"` // The town's bugs this person has found, by ID, first find first.
	CricketSessions      int        `json:",omitempty"`
	CricketTick          int64      `json:",omitempty"`
	Spare                int        `json:",omitempty"` // What this person can spend. A reserve stays (holdem.go). Hidden.
	Money                int64      `json:",omitempty"` // What this person has, in the town's currency (money.go).
	ForSale              string     `json:",omitempty"` // The shop whose counter it's on, for sale (shops.go).
	RequestedItem        string     `json:",omitempty"` // Tool named on a workroom supply order.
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
	Study                int              `json:",omitempty"` // Minutes of reading counted toward the next step of intellect. Hidden.
	ReadingFrom          int64            `json:",omitempty"` // The tick this sitting down to read began, while it lasts.
	ReadingLevel         int              `json:",omitempty"` // The intellect it takes to read this item, if it has writing.
	Charm                int              `json:",omitempty"` // This actor's way with people, 1 to 10. Hidden.
	CharmPractice        int              `json:",omitempty"` // Sessions of friendly conversation toward the next level.
	CharmTick            int64            `json:",omitempty"` // Last session of charm practice, on town time.
	Coordination         int              `json:",omitempty"` // How deft this actor's hands are, 1 to 10. Hidden.
	CoordinationPractice int              `json:",omitempty"` // Sessions of fine work toward the next level.
	Fighting             int              `json:",omitempty"` // Hidden stat, 1 to 10, in a sized town (master.go).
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
	SleepQuality         int              `json:",omitempty"` // How well they slept, or are sleeping, 1 to 5. Hidden (sleep_quality.go).
	Irritable            bool             `json:",omitempty"` // After a night of 1: a lower mood until a better night. Hidden but felt (sleep_quality.go).
	WrongAt              int64            `json:",omitempty"` // When they last struck a blow or made up a rumour (sleep_quality.go).
	SleptAt              int64            `json:",omitempty"` // When they last lay down to sleep or nap (sleep_length.go).
	RestedAt             int64            `json:",omitempty"` // From when their time awake counts, after a night or a nap (sleep_length.go).
	Groggy               bool             `json:",omitempty"` // After more than 10 hours asleep: dull senses for the morning. Hidden but felt (sleep_length.go).
	Exhausted            bool             `json:",omitempty"` // A whole day awake: tires sooner, slower, misses what's said. Hidden but felt (sleep_length.go).
	SoughtDay            int64            `json:",omitempty"` // The day they last gave up looking for someone (seek.go).
	SeekHomeDay          int64            `json:",omitempty"` // The day they last went on to look for someone at home (seek.go).
	PullFeltDay          int64            `json:",omitempty"` // The day the player last felt the town's story pull (pull.go).
	VisitWarmed          map[string]int64 `json:",omitempty"` // The tick each visitor last warmed this person, or tried to (visit_warmth.go).
	ChatWarmed           map[string]int64 `json:",omitempty"` // The day each speaker's friendly talk last reached this person (chat_warmth.go).
	SmallTalked          map[string]int64 `json:",omitempty"` // The tick of this townsperson's last small talk with each other (small_talk.go).
	SeenDays             map[string]int   `json:",omitempty"` // Days they've shared a place with each townsperson (regulars.go).
	SeenLast             map[string]int64 `json:",omitempty"` // The last such day.
	Together             map[string]int   `json:",omitempty"` // Minutes near each person today, or -1 once today's trust is taken (trust_earned.go).
	TogetherOn           int64            `json:",omitempty"` // The day those minutes are for.
	SecondOutDay         int64            `json:",omitempty"` // The free day they last went out a second time (days_off.go).
	TripDay              int64            `json:",omitempty"` // The evening they last decided on a hobby trip (hobby_trip.go).
	TripKind             string           `json:",omitempty"` // The hobby they're out for this evening, if any.
	TripUntil            int64            `json:",omitempty"` // When they leave the spot; zero on the way there.
	SmallTalkWith        string           `json:",omitempty"` // Whom they're going over to chat with (small_talk.go).
	SmallTalkSince       int64            `json:",omitempty"` // When they set off to chat with SmallTalkWith.
	DayStart             dayMark          `json:",omitzero"`  // Every stat as it was on waking, for the night to settle (practice_counts.go).
	Partner              string           `json:",omitempty"` // Who this townsperson is dating or married to.
	Married              bool             `json:",omitempty"`
	DrawnTo              map[string]int   `json:",omitempty"` // Hidden closeness toward someone, 1 to 10 (courtship.go).
	DrawnDay             map[string]int64 `json:",omitempty"` // The last day that feeling grew.
	DrawnMet             map[string]int64 `json:",omitempty"` // The last day they met this person.
	DrawnFade            map[string]int64 `json:",omitempty"` // The last day that feeling cooled.
	WalkedDay            int64            `json:",omitempty"` // The day they started walking out in play. Zero for a couple the seed made.
	Parents              []string         `json:",omitempty"` // A child's parents, sorted.
	Gone                 bool             `json:",omitempty"` // Used up or worn away: on record, but nowhere in the world.
	Food                 bool             `json:",omitempty"` // Something to eat (eating.go).
	Egg                  string           `json:",omitempty"` // The animal that laid this food egg (food_eggs.go).
	AteBy                int64            `json:",omitempty"` // The tick by which this person last finished eating: the meal's tick plus one, so never zero (eating.go).
	PickedTick           int64            `json:",omitempty"` // When a sprig was picked; it wilts a day later.
	Measures             int              `json:",omitempty"` // Measures of flour left in a sack that has been used.
	Weapon               string           `json:",omitempty"` // A mystery weapon's ID on the pack's list (mystery.go).
	Carrying             string           `json:",omitempty"` // A delivery this townsperson is carrying to another business (supply_chains.go).
}

// Town is the authoritative world. Cells are in row-major order and entity
// IDs are independent of position, inventory and timeline. The save snapshot
// key and the SQLite column are both town. A workplace called a bakery is
// catalog data, not this type.
type Town struct {
	SupplyHolder         string `json:",omitempty"`
	WorldID              string
	FloorID              string
	StreetID             string
	BusinessDuty         *catalog.Duty                  `json:",omitempty"`
	WorkJobs             map[string]catalog.Job         `json:",omitempty"`
	Staff                []catalog.StaffPost            `json:",omitempty"`
	CatalogBusinesses    []BusinessKind                 `json:",omitempty"` // Street places and jobs from the catalog.
	CatalogWares         []catalog.Ware                 `json:",omitempty"` // What the street's businesses sell, from the catalog (shops.go).
	Bugs                 []TownBug                      `json:",omitempty"` // The town's own creatures (bugs.go).
	Setting              string                         `json:",omitempty"` // The era the seed picked, from the catalog (setting_era.go).
	SettingYears         [2]int                         `json:",omitzero"`  // How long its oldest place has stood: least and most years (setting_era.go).
	Flavour              string                         `json:",omitempty"` // What kind of town it is in its setting, such as a harbour (setting_era.go).
	FlavourPlaces        []string                       `json:",omitempty"` // The flavour's places, sure to be among the town's.
	PlaceRoles           map[string][]catalog.PlaceRole `json:",omitempty"` // Who works at each kind of place besides its keeper (roles.go).
	InteriorID           string
	InteriorKind         string `json:",omitempty"`
	WorkplaceGoods       string `json:",omitempty"` // What the workplace bakes, in a sized town (workplace_goods.go).
	Seed                 int64
	GeneratorVersion     int
	ContentVersion       int
	Cells                [][]TownCell            // Rows north to south; bakeryHeight rows, and more for a town's street.
	Home                 *Home                   `json:",omitempty"` // The player's place to live, on a floor of its own.
	Quests               []Quest                 `json:",omitempty"` // Residents' requests and what they give back.
	Content              *TownContent            `json:",omitempty"` // Lists changed by content packs, and the packs. Nil is the base game's.
	Town                 string                  `json:",omitempty"` // The size of town the player chose: village, town or custom. Empty is today's bakery.
	Population           int                     `json:",omitempty"` // How many residents live in town, the four included.
	Homes                []Home                  `json:",omitempty"` // The townsfolk's homes, in order: the nth belongs to townsfolk-n.
	Street               string                  `json:",omitempty"` // The ID of the street's name, from the street names list.
	Businesses           []Business              `json:",omitempty"` // The town's businesses besides the bakery.
	WorkplaceMoney       int64                   `json:",omitempty"` // The bakery's own money (money.go).
	WaresMade            int64                   `json:",omitempty"` // Wares put out so far, for their IDs (shops.go).
	ShoppedDay           map[string]int64        `json:",omitempty"` // The day after the last someone decided whether to buy (shops.go).
	FedDay               map[string]int64        `json:",omitempty"` // The day after someone's last free meal (shops.go).
	Debts                []Debt                  `json:",omitempty"` // Money lent and not yet paid back (loans.go).
	WorkplaceWentWithout int64                   `json:",omitempty"` // The last day the workplace's own delivery didn't come (supply_chains.go).
	kindCache            map[EntityKind][]string // Doors' and containers' IDs (observation.go); not saved.
	kindCacheKey         kindCacheKey
	doorCache            map[string][]string // The doors on each floor (observation.go); not saved.
	doorCacheKey         kindCacheKey
	homeIndex            map[string]int              // Where each townsperson's home is in Homes, by floor (home.go); not saved.
	phraseUse            map[phraseKey]bool          // Whether each phrase applies at this version (action_wording.go); not saved.
	lawOfficers          []int                       // The townsfolk the law takes on, while a town is made (law.go).
	handRoles            []catalog.HandRole          // The workplace's extra roles for hands, from the catalog, while a town is made (staff.go).
	Law                  *catalog.LawOffice          `json:",omitempty"` // The town's law, in a sized town (law.go).
	Callouts             []Callout                   `json:",omitempty"` // Officers on their way to a shout for help (alarm.go).
	Fights               []Fight                     `json:",omitempty"` // Blows of the last hour (fight.go).
	Reactions            []Reaction                  `json:",omitempty"` // What people are doing about a fight (fight.go).
	Record               []Offence                   `json:",omitempty"` // Everyone taken away, and for what (arrest.go).
	Deed                 *Deed                       `json:",omitempty"` // The town before the player's blow, while it can still be undone (rewind.go).
	Keepsake             string                      `json:",omitempty"` // The keepsake offering to turn time back.
	Master               string                      `json:",omitempty"` // The martial-arts master, in a sized town (master.go).
	Sworn                []string                    `json:",omitempty"` // Who has joined the law since the town was made (join_law.go).
	Note                 *RewindNote                 `json:",omitempty"` // The note kept through every turning back.
	Hands                []Hand                      `json:",omitempty"` // Townsfolk working at the workplace, in a big town (staff.go).
	Given                map[string]string           `json:",omitempty"` // People given from outside, by the asker's key (given.go).
	Euchre               *EuchreTable                `json:",omitempty"` // A card game at a table, if one is being played (cards.go).
	Bridge               *BridgeTable                `json:",omitempty"` // A game of bridge at a table, if one is being played (bridge.go).
	Occasion             *HobbyOccasion              `json:",omitempty"` // A performance being prepared, if one is (hobby_show.go).
	ShowDay              int64                       `json:",omitempty"` // The town day a performance was last started.
	ShowOffer            string                      `json:",omitempty"` // A hobby the player can perform just now.
	ShowUntil            int64                       `json:",omitempty"` // The last tick that offer lasts.
	Football             *Kickabout                  `json:",omitempty"` // A kickabout, if one is being played (football.go).
	Cricket              *CricketMatch               `json:",omitempty"` // A game of cricket on the sports field (cricket.go).
	Poker                *HoldemTable                `json:",omitempty"` // A hand of poker at a table (holdem.go).
	SideStreets          []SideStreet                `json:",omitempty"` // Streets branching off the main street, in a big town (side_streets.go).
	ErrandsDay           int64                       `json:",omitempty"` // The last town day requests came and went (changes.go).
	LaidDay              int64                       `json:",omitempty"` // The last town day the laying coop's animals laid (food_eggs.go).
	Deliveries           []Delivery                  `json:",omitempty"` // Deliveries under way between businesses (supply_chains.go).
	Shortages            []Shortage                  `json:",omitempty"` // Today's deliveries that didn't come, and suppliers that ran short (supply_chains.go).
	FirstSeen            map[string]map[string]int64 `json:",omitempty"` // When each observer first saw each thing, tick+1 (first_sight.go).
	Mystery              *Mystery                    `json:",omitempty"` // What the seed decided for a mystery pack's town (mystery.go).
	TownStory            *TownStory                  `json:",omitempty"` // How far the town's days have gone into each play (town_story.go).
	PrepCell             CellPosition                `json:",omitempty"`
	Phrases              map[string]string           `json:",omitempty"` // Saved player-facing lines from the catalog (action_wording.go).
	Entities             map[string]SpatialEntity
	Contacts             []sharedContact            `json:"Addresses,omitempty"` // Original save field for contact disclosures.
	Letters              []letter                   `json:",omitempty"`
	Notebooks            map[string][]NotebookEntry `json:",omitempty"`
	History              []PastEvent                `json:",omitempty"` // What happened before the story, oldest first (history.go).
	MinuteClock          bool                       `json:",omitempty"` // One turn is one minute, from 7:00 on day one. Otherwise a day is 24 turns.
	ClockRules           int                        `json:",omitempty"` // On the minute clock, how many turn-counted rules run on town time instead.
	Difficulty           string                     `json:",omitempty"` // Easy, hard or super-hard. Medium is saved as empty, as in older saves.
	Contests             map[string]Contest         `json:",omitempty"`
	SportSkills          map[string]map[string]int  `json:",omitempty"`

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
	Wares               func() ([]catalog.Ware, error)                                    `json:"-"`
	Bugs                func() ([]catalog.Bug, []string, error)                           `json:"-"`
	Settings            func() ([]catalog.Setting, error)                                 `json:"-"`
	PlaceRoles          func() (map[string][]catalog.PlaceRole, error)                    `json:"-"`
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
	// LegacyRoom keeps the historical v1 bakery room for tests that pin crate/spoon IDs.
	LegacyRoom bool
	// PreviousPracticeStaff reconstructs unsized practice scenarios from before saved rosters.
	PreviousPracticeStaff bool

	// Given are people asked for from outside: a test's, or a game's that
	// carries Slop Town inside it (given.go).
	Given []GivenPerson `json:"-"`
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
	// From townVersion (73), a sized town has every later rule. Each rule had its own version, up to joining the law (269), until the old-save clean-up made them one (docs/plans/law-and-combat.md). sized() in town.go is the check.
	// latestTableVersion is the version new second-table towns use.
	latestTableVersion = tuningVersion
	// latestContentVersion is the newest version any town can have: a town the player sized.
	latestContentVersion = 269
	// oldestSaveVersion is the oldest save that loads: a full town from the
	// old-save clean-up on. The practice games' saves (versions 1 to 72) and
	// the towns before the clean-up (73 to 268) no longer do.
	oldestSaveVersion = 269
	fatigueLimit      = 5 // Steps since the last rest, capped during a break.
)

func (setup TownSetup) Generate(worldID string, clock *Timeline) (*Town, error) {
	if setup.Town == "" || setup.Resident || setup.Generated || setup.Workroom || setup.LegacyRoom || setup.PreviousPracticeStaff {
		return nil, fmt.Errorf("a new game is a full town: choose its size (the practice games are gone)")
	}
	if ApplyBundledLexicon != nil && !setup.LegacyRoom {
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
		if err := b.addFamilies(); err != nil {
			return nil, err
		}
		chosen := -1
		if setup.BusinessesChosen {
			chosen = setup.Businesses
		}
		b.lawOfficers = b.pickOfficers() // Before the shops, which take whoever's left (law.go).
		if err := b.addBusinesses(chosen); err != nil {
			return nil, err
		}
		office, err := setup.lawOffice(b.Seed)
		if err != nil {
			return nil, err
		}
		b.addLaw(office) // Its station after the shops, last on the list.
		b.addStreet()
		b.ContentVersion = latestContentVersion
		b.addHands() // staff.go
		b.addHelpers()
		b.assignRoles() // roles.go
		if err := b.addBusinessRoomFixtures(setup, clock); err != nil {
			return nil, err
		}
		b.nameDoors()                                        // For their households (readable.go).
		if err := b.addPrepBench(setup, clock); err != nil { // everyday.go
			return nil, err
		}
		if err := setup.addActionPhrases(b); err != nil {
			return nil, err
		}
		if err := b.applyPackVoice(); err != nil { // How the packs tell it (pack_voice.go).
			return nil, err
		}
		b.nameWorkplacePhone() // workplace_name.go
		if !b.sized() {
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
		b.addValues()                          // After the families, whose households pass values on.
		b.addHistory()                         // After the values, which the past's lies weigh; before the goals, which the past may have met.
		if err := b.addMystery(); err != nil { // Drawing on the town's past (reread.go).
			return nil, err
		}
		if b.sized() {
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
		b.giveSpare()    // holdem.go
		b.giveMoney()    // money.go
		b.giveFighting() // master.go
		if err := setup.applyPlayerRoleAbilities(b); err != nil {
			return nil, err
		}
		if practice {
			b.addHome()      // Before the history: a basement's host knows the player.
			b.addCastHomes() // After the player's home, whose host is one of the townsfolk (cast_homes.go).
			b.addGraveyard() // At the far end of the street, after everyone's homes (graveyard.go).
			if b.sized() && len(b.SideStreets) > 0 {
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
		b.seedHobbies()
		if len(setup.Given) > 0 {
			if !b.sized() {
				return nil, fmt.Errorf("people can be given only in a town")
			}
			err = b.addGiven(setup.Given) // given.go
		}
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
	// Holders are followed at most once per thing in town; more steps than
	// that means a cycle. Most things are on the floor, so no map is needed.
	for steps := 0; ; steps++ {
		entity, ok := b.Entities[id]
		if !ok {
			return CellPosition{}, fmt.Errorf("unknown entity %q", id)
		}
		if steps > len(b.Entities) {
			return CellPosition{}, fmt.Errorf("placement cycle at %q", id)
		}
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
	if b.sized() && expectedInterior == prefix+"bakery" {
		return fmt.Errorf("invalid bakery space identities")
	}
	if err := b.validHistory(); err != nil {
		return err
	}
	if err := b.validBugs(); err != nil { // bugs.go
		return err
	}
	if err := b.validDebts(); err != nil { // loans.go
		return err
	}
	if err := b.validShops(); err != nil { // shops.go
		return err
	}
	if err := b.validMoney(); err != nil { // money.go
		return err
	}
	if err := b.validDeliveries(); err != nil { // supply_chains.go
		return err
	}
	if err := b.validTownStory(); err != nil {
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
		if e.SubtleDetail != "" && (!b.sized() || e.Kind != Bench) {
			return fmt.Errorf("invalid smaller detail on %q", id)
		}
		if e.QuietSound != "" && (!b.sized() || e.Kind != Bench) {
			return fmt.Errorf("invalid quiet sound on %q", id)
		}
		if err := b.validDayVoices(id, e); err != nil {
			return err
		}
		if e.PausedUntil != 0 && (!b.sized() || e.PausedUntil < 0 || !b.isTownsfolk(id)) {
			return fmt.Errorf("invalid pause for %q", id)
		}
		if err := b.validOuting(id, e); err != nil {
			return err
		}
		if err := b.validNight(id, e); err != nil { // night.go
			return err
		}
		if err := b.validSleepQuality(id, e); err != nil { // sleep_quality.go
			return err
		}
		if err := b.validSleepLength(id, e); err != nil { // sleep_length.go
			return err
		}
		if err := b.validSeeking(id, e); err != nil { // seek.go
			return err
		}
		if err := b.validPullFelt(id, e); err != nil { // pull.go
			return err
		}
		if err := b.validHobbies(id, e); err != nil { // hobbies.go
			return err
		}
		if err := b.validHobbyShare(id, e); err != nil { // hobby_share.go
			return err
		}
		if err := b.validCardsSkill(id, e); err != nil { // cards.go
			return err
		}
		if err := b.validFootballSkill(id, e); err != nil { // football.go
			return err
		}
		if err := b.validCricketSkill(id, e); err != nil { // cricket.go
			return err
		}
		if err := b.validSpare(id, e); err != nil { // holdem.go
			return err
		}
		if err := b.validVisitWarmth(id, e); err != nil { // visit_warmth.go
			return err
		}
		if err := b.validChatWarmth(id, e); err != nil { // chat_warmth.go
			return err
		}
		if err := b.validSmallTalk(id, e); err != nil { // small_talk.go
			return err
		}
		if err := b.validHobbyTrip(id, e); err != nil { // hobby_trip.go
			return err
		}
		if err := b.validDaysOff(id, e); err != nil { // days_off.go
			return err
		}
		if err := b.validRegulars(id, e); err != nil { // regulars.go
			return err
		}
		if err := b.validTogether(id, e); err != nil { // trust_earned.go
			return err
		}
		if err := b.validDayMark(id, e); err != nil { // practice_counts.go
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
		if e.Kind == Bench && (!b.sized() || e.Portable || e.Placement.HolderID != "" || !b.validBenchPlacement(id, e)) {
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
		if err := b.validDrawn(id, e); err != nil {
			return err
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
		if err := b.validStudy(id, e); err != nil {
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
		if !b.validFade(id, e) {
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
	if err := b.validEuchre(); err != nil { // cards.go
		return err
	}
	if err := b.validBridge(); err != nil { // bridge_play.go
		return err
	}
	if err := b.validOccasion(); err != nil { // hobby_show.go
		return err
	}
	if err := b.validFootball(); err != nil { // football.go
		return err
	}
	if err := b.validCricket(); err != nil { // cricket.go
		return err
	}
	if err := b.validContests(); err != nil {
		return err
	}
	if err := b.validPoker(); err != nil { // holdem.go
		return err
	}
	return nil
}
