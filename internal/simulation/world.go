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
	Water   bool `json:",omitempty"` // A river's: nobody walks on it, but it is seen and heard across (street_plan.go).
	Level   int  `json:",omitempty"` // How high it stands, up a hill (street_plan.go).
	Steps   bool `json:",omitempty"` // Steps up the hill, not a steep lane.
}

func (b *Town) isFloorCell(cell CellPosition) bool {
	g := b.grid(cell.FloorID)
	return cell.Y >= 0 && cell.Y < len(g) && cell.X >= 0 && cell.X < len(g[cell.Y]) && !g[cell.Y][cell.X].Wall
}

// newCells makes an empty floor plan, roomWidth squares wide.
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
	Plant     EntityKind = "plant"   // A tree, a bush or flowers growing out of doors (scenery.go).
)

type SpatialEntity struct {
	RepairOrder         int64             `json:",omitempty"`
	YardLesson          int64             `json:",omitempty"`
	Joinery             int               `json:",omitempty"`
	SignedCondolences   bool              `json:",omitempty"`
	Sinking             *Sinking          `json:",omitempty"` // Badly hurt, and dying unless they're got to the hospital (brawl_dying.go).
	Leaving             *JobNotice        `json:",omitempty"`
	WardUntil           int64             `json:",omitempty"`
	WardTended          bool              `json:",omitempty"`
	WardVisitor         string            `json:",omitempty"`
	WardVisitUntil      int64             `json:",omitempty"`
	WardAsked           string            `json:",omitempty"`
	HelpingToWard       string            `json:",omitempty"`
	DrilledDay          int64             `json:",omitempty"`
	Bookmarks           map[string]uint64 `json:",omitempty"`
	Hobbies             []Hobby           `json:",omitempty"` // Their interests, with private skill (hobbies.go).
	Share               HobbyShare        `json:",omitzero"`  // An open hobby question, or a meeting (hobby_share.go).
	CardsSkill          int               `json:",omitempty"` // Private skill at cards, from games finished (cards.go).
	CardsSessions       int               `json:",omitempty"`
	CardsTick           int64             `json:",omitempty"`
	FootballSkill       int               `json:",omitempty"` // Private skill at a kickabout, from games finished (football.go).
	FootballSessions    int               `json:",omitempty"`
	FootballTick        int64             `json:",omitempty"`
	CricketSkill        int               `json:",omitempty"` // Private skill at cricket, from games finished (cricket.go).
	BugSkill            int               `json:",omitempty"` // Private skill at finding bugs, from looking (bugs.go).
	BugSearches         int               `json:",omitempty"`
	Garden              *HomeGarden       `json:",omitempty"`
	Plot                *AllotmentPlot    `json:",omitempty"` // Their plot at the allotments (plots.go).
	Bench               *AllotmentPlot    `json:",omitempty"` // And their bench in the greenhouse.
	ShowUntil           int64             `json:",omitempty"` // At the allotment show until this tick (allotment_show.go).
	PlotUntil           int64             `json:",omitempty"` // Out at the allotments or the greenhouse until this tick.
	Collecting          *BugCatch         `json:",omitempty"`
	Cabinet             *CabinetGo        `json:",omitempty"` // A go on the arcade's job cabinet, until its score is in (job_cabinet.go).
	BugsFound           []string          `json:",omitempty"` // The town's bugs this person has found, by ID, first find first.
	CricketSessions     int               `json:",omitempty"`
	CricketTick         int64             `json:",omitempty"`
	Spare               int               `json:",omitempty"` // What this person can spend. A reserve stays (holdem.go). Hidden.
	Money               int64             `json:",omitempty"` // What this person has, in the town's currency (money.go).
	Savings             int64             `json:",omitempty"` // What they have saved at the bank (bank.go).
	GiftFor             string            `json:",omitempty"` // A thing bought as a gift: who it's for (shop_needs.go).
	Shopping            bool              `json:",omitempty"` // Carrying a gift, or food for home, bought by need (shop_needs.go).
	CheckedOnDay        int64             `json:",omitempty"` // The day after the one a friend told them, unwell, to get seen to (care_chain.go).
	CheckedOnBy         string            `json:",omitempty"`
	ReadUp              string            `json:",omitempty"` // A subject nobody could teach them, to read up on (learning_chain.go).
	GamesGotUp          int               `json:",omitempty"` // Kickabouts this person got up and saw through (game_chain.go).
	Brewing             int               `json:",omitempty"`
	LoreDay             int64             `json:",omitempty"`
	HerbLesson          int64             `json:",omitempty"`
	BrewDay             int64             `json:",omitempty"`
	Draught             int               `json:",omitempty"`
	TonicAt             int64             `json:",omitempty"`
	FadeAt              int64             `json:",omitempty"`
	InWater             bool              `json:",omitempty"`
	AskedFlower         int64             `json:",omitempty"`
	FlowerSales         map[string]string `json:",omitempty"`
	Arrangement         string            `json:",omitempty"`
	ForSale             string            `json:",omitempty"` // The shop whose counter it's on, for sale (shops.go).
	RequestedItem       string            `json:",omitempty"` // Tool named on a workroom supply order.
	Name                string
	Ware                string `json:",omitempty"` // The ware a drawn name stands for: "bug jar" (ware_names.go).
	IdentityName        string `json:",omitempty"` // The player's person name, when seeded separately from the role id.
	PlayerRole          string `json:",omitempty"` // How the opening describes their situation, from the catalog.
	PlayerRoleID        string `json:",omitempty"` // Catalog id for the role, for saved ability nudges.
	PronounSubject      string `json:",omitempty"`
	PronounObject       string `json:",omitempty"`
	PronounPossessive   string `json:",omitempty"`
	Identity            string `json:",omitempty"` // Grown person's saved identity, such as "trans woman". Not derived from name, personality or pronouns.
	IdentityPhrase      string `json:",omitempty"` // How a sentence says it: "a trans woman".
	Attraction          string `json:",omitempty"` // Who they are drawn to, drawn separately from identity.
	Genitals            string `json:",omitempty"` // Grown-up's body: penis, vulva or both. Follows identity (body.go). Children have none.
	LowAt               int    `json:",omitempty"` // Mood at or below -LowAt is low spirits. Empty keeps the shared line of 2.
	GoodAt              int    `json:",omitempty"` // Mood at or above GoodAt is good spirits. Empty keeps the shared line of 2.
	OutgoingStart       int    `json:",omitempty"` // Outgoing at creation, for growth checks when the role set it.
	Kind                EntityKind
	Placement           Placement
	Open                bool
	Portable            bool
	Fatigue             int         `json:",omitempty"`
	Strides             int         `json:",omitempty"` // On town time, steps taken toward the next fatigue level.
	Seated              bool        `json:",omitempty"`
	RestInPlacePercent  int         `json:",omitempty"`
	Outgoing            int         `json:"Confidence,omitempty"` // Hidden trait, 1 to 10: introverted to outgoing. Saved under its first name, outgoing level.
	GoingOut            bool        `json:",omitempty"`           // On the way down to the street door, going out (upstairs.go).
	Curious             int         `json:",omitempty"`           // Hidden personality trait, 1 to 10: set in their ways to curious.
	Careful             int         `json:"Steady,omitempty"`     // Hidden personality trait, 1 to 10: easygoing to careful. Saved under its first name.
	Warm                int         `json:",omitempty"`           // Hidden personality trait, 1 to 10: prickly to warm.
	Nerves              int         `json:",omitempty"`           // Hidden personality trait, 1 to 10: calm to focused.
	RoughHabit          int         `json:",omitempty"`           // How readily they swear, 1 to 10, where a pack allows it; 0 leaves it to the seed (rough_talk.go).
	ToyHabit            int         `json:",omitempty"`           // How readily they want and use a grown-up's toy, 1 to 10; 0 leaves it to nature and the seed (sex_toys.go).
	CloseLike           string      `json:",omitempty"`           // What they like best in bed, where a pack allows it; empty leaves it to the seed (close_bed.go).
	ClosePace           string      `json:",omitempty"`           // How hard they like it: gentle, even or hard; empty leaves it to the seed.
	ClosePlay           string      `json:",omitempty"`           // The agreed play they want: held, led or watched; empty leaves it to the seed.
	EmotionalEndurance  int         `json:",omitempty"`           // How much listening, conflict and crowds this actor can take, 1 to 10. Hidden.
	SocialWear          int         `json:",omitempty"`           // Strain from people so far, up to EmotionalEndurance.
	SocialWearFade      int         `json:",omitempty"`           // Minutes on town time, or turns, until a point of strain eases.
	SocialWornOut       bool        `json:",omitempty"`           // Worn out since last fully recovered; recovering trains the level.
	Impression          *impression `json:",omitempty"`
	ShadowDrift         *shadowMix  `json:",omitempty"`
	Mood                int         `json:",omitempty"` // Running balance of recent feelings, -3 to +3. Hidden.
	MoodFade            int         `json:",omitempty"` // Minutes on town time, or turns, until the mood drifts a step toward even.
	AppliedDay          int64       `json:",omitempty"`
	SecondJob           *Contract   `json:",omitempty"`
	ThirdJob            *Contract   `json:",omitempty"` // The most there can be (week.go).
	Contract            *Contract   `json:",omitempty"`
	Teaching            Teaching
	Choice              TaskChoice
	Record              WorkRecord
	Attendance          Attendance
	Pause               Pause            `json:",omitempty"`
	ActiveMinutes       int              `json:",omitempty"`
	RefuseUntil         map[string]int64 `json:",omitempty"`
	ReliefAt            map[string]int64 `json:",omitempty"`
	BusyWith            ActionKind       `json:",omitempty"` // A long action on town time that is still going on.
	BusyUntil           int64            `json:",omitempty"` // The last tick of that action.
	SeekingRestSpot     bool             `json:",omitempty"`
	WalkedCells         uint32           `json:",omitempty"`
	EnduranceBouts      int              `json:",omitempty"` // In a save from before the walking level.
	Walking             int              `json:",omitempty"` // How far they walk before tiring, 1 to 10 (walking_level.go). Hidden.
	WalkingPractice     int              `json:",omitempty"`
	WalkingTick         int64            `json:",omitempty"`
	MakingBouts         int              `json:",omitempty"`
	MakingSessions      int              `json:",omitempty"`
	WorkTask            string           `json:",omitempty"` // The task last worked at the workplace, by action (work.go).
	MakeTick            int64            `json:",omitempty"` // On town time, when the last session at the bench that counted as practice began.
	ReliefTurns         int              `json:",omitempty"` // Turns of relief left, or minutes on town time.
	Occupied            bool             `json:",omitempty"` // A heavy answer is still on this actor's mind.
	WeightTurns         int              `json:",omitempty"` // Turns left before that heavy answer fades, or minutes on town time.
	Comic               *ComicMoment     `json:",omitempty"`
	Bonds               map[string]Bond  `json:",omitempty"`
	OutTogether         *SharedTrip      `json:",omitempty"`
	Running             bool             `json:",omitempty"` // Going at a run till they slow down (running.go).
	Hikes               int              `json:",omitempty"` // Hikes walked to the trail's end, to know the way by, up to hikesKnown (hiking.go).
	LostUntil           int64            `json:",omitempty"` // Off the trail's path till this tick, looking for it (hiking.go).
	WalkWith            *SharedWalk      `json:",omitempty"` // Who they're walking with (walk_together.go).
	WalkAsked           *WalkAsk         `json:",omitempty"` // Someone waiting to hear whether they'll walk along.
	WalkDays            map[string]int64 `json:",omitempty"` // The last day each person's company on a walk warmed them.
	WalkAskDays         map[string]int64 `json:",omitempty"` // The last day they asked each person along.
	WitnessedWedding    *WeddingNotice   `json:",omitempty"`
	DateEvidence        *DateEvidence    `json:",omitempty"`
	StrollUntil         int64            `json:",omitempty"`
	EveningAt           string           `json:",omitempty"` // The favourite place this evening out is at, or "" for the street (favourite_places.go).
	ListeningThrough    int64            `json:",omitempty"`
	Attention           string           `json:",omitempty"` // The actor this listener is following.
	Embarrassed         int              `json:",omitempty"` // Intensity 1 to 3.
	EmbarrassedFade     int              `json:",omitempty"` // Turns, or minutes on town time, until it drops a step.
	Pleased             int              `json:",omitempty"` // Intensity 1 to 3.
	PleasedFade         int              `json:",omitempty"` // Turns, or minutes on town time, until it drops a step.
	Irritated           int              `json:",omitempty"` // Intensity 1 to 3, from being talked over.
	IrritatedFade       int              `json:",omitempty"` // Turns, or minutes on town time, until it drops a step.
	LooseUntil          int64            `json:",omitempty"` // Until when a drink has loosened them a little (mild_drink.go).
	DrinkLoad           int              `json:",omitempty"` // Pub drinks counted today, with a close-company pack (heavy_drink.go).
	DrinkDay            int64            `json:",omitempty"` // The day that count belongs to.
	HeavyDay            int64            `json:",omitempty"` // The day a heavy drink last left them unable to choose.
	HangoverUntil       int64            `json:",omitempty"` // Until when a hangover lasts, that evening (heavy_drink.go).
	Leaning             int              `json:",omitempty"` // Experience toward outgoing (positive) or introverted (negative).
	Grown               int              `json:",omitempty"` // Levels moved along the scale since the start.
	Affection           map[string]int   `json:",omitempty"` // How much this actor likes each other actor, 1 to 10. One-way and hidden.
	Trust               map[string]int   `json:",omitempty"` // How far this actor trusts each other actor's word, 1 to 10, or -10 to -1 for distrust. One-way and hidden.
	KnownBefore         []string         `json:",omitempty"` // People this actor knew before the story began, sorted.
	Places              []string         `json:",omitempty"` // Entrances the player has been through, for fast travel: place IDs, sorted.
	AffectionFade       map[string]int   `json:",omitempty"` // Minutes on town time, or turns, until each level of affection fades a step.
	HalfWarm            map[string]bool  `json:",omitempty"` // Half a step of warming toward someone this actor is at odds with (kinship.go).
	Values              map[string]int   `json:",omitempty"` // What this person cares about, by value ID, from -3 to +3 (values.go).
	QuietWord           map[string]int   `json:",omitempty"` // The town day of this introvert's last quiet word with each person (manners.go).
	Condoled            []string         `json:",omitempty"` // Who has offered this grieving person sympathy (manners.go).
	TrustFade           map[string]int   `json:",omitempty"` // Minutes on town time, or turns, until each level of trust or distrust fades a step toward zero.
	HeardComplaints     int              `json:",omitempty"` // Complaining heard lately, 1 to 3. It wears on the listener.
	HeardComplaintsFade int              `json:",omitempty"` // Minutes on town time, or turns, until it drops a step.
	DropSound           PerceptionKind   `json:",omitempty"` // Sound made when this item hits the floor.
	StealthPractice     stealthPractice  `json:",omitzero"`
	ProvidesCover       bool             `json:",omitempty"`
	HiddenBehind        string           `json:",omitempty"` // Reference to the cover beside a crouching actor.
	CloseDetail         string           `json:",omitempty"` // A visible distinguishing mark within arm's reach.
	SubtleDetail        string           `json:",omitempty"` // A smaller detail found only by looking closer (closer_look.go).
	Noticed             []string         `json:",omitempty"` // Things whose smaller detail this person has found.
	QuietSound          string           `json:",omitempty"` // A sound only a careful listener catches (quiet_sounds.go).
	HelpingFor          string           `json:",omitempty"` // The worker this person said they'd help (lend_a_hand.go).
	HelpingDay          int64            `json:",omitempty"` // The town day they said so.
	HelpedDay           int64            `json:",omitempty"` // The town day they finished it.
	Owes                []string         `json:",omitempty"` // Coworkers who gave them a hand they haven't returned (shift_moments.go).
	Jokes               map[string]int   `json:",omitempty"` // A running joke with each coworker: how many times it's come up.
	HandAsk             string           `json:",omitempty"` // The coworker waiting on their answer for a hand.
	HandSoughtDay       int64            `json:",omitempty"` // Last day they asked for help at work.
	HandAskAt           int64            `json:",omitempty"` // The minute they asked.
	LunchDay            int64            `json:",omitempty"` // The town day they went out for lunch (lunch_out.go).
	LunchAt             string           `json:",omitempty"` // Where they're having it, until they head back.
	LunchBack           int64            `json:",omitempty"` // The minute they head back to work.
	ErrandDay           int64            `json:",omitempty"` // The town day they last thought of buying something on an outing.
	Watch               *WildWatch       `json:",omitempty"` // An animal they're watching, to follow on (wildlife_watch.go).
	Haunts              []string         `json:",omitempty"` // Where animals live on a street, as they've seen them go: "floor|kind".
	Heard               *WildWatch       `json:",omitempty"` // An animal heard but not yet seen, to go after (wildlife_watch.go).
	WildNews            string           `json:",omitempty"` // The last animal they saw go home, to tell: "floor|kind".
	Thread              *TalkThread      `json:",omitempty"` // A conversation thread the player opened, to lead on from (threads.go).
	ThreadBack          *ThreadBack      `json:",omitempty"` // A thread they asked more about, to come back to on a later day.
	FollowUps           []FollowUp       `json:",omitempty"` // Questions they asked and weren't answered, kept in mind for a few days (follow_ups.go).
	Promise             *Promise         `json:",omitempty"` // A meeting they promised (promises.go).
	LiesHeard           []LieHeard       `json:",omitempty"` // Made-up sightings they were told and believed (lies_told.go).
	Secrets             []Secret         `json:",omitempty"` // Secrets confided in them (secrets.go).
	Warnings            []Warning        `json:",omitempty"` // Warnings they took about someone, kept in mind (warnings.go).
	FreeDay             int64            `json:",omitempty"` // The town day of their free lines counted (free_lines.go).
	FreeUsed            int              `json:",omitempty"` // Free lines said that day.
	ActedOn             map[string]int64 `json:",omitempty"` // A townsperson's acts taken today, by act and person (townsfolk_acts.go).
	AskedAfter          map[string]int64 `json:",omitempty"` // The tick of what each person told them they asked after, last (feel_back.go).
	Loop                *TalkLoop        `json:",omitempty"` // A conversation loop the player is in (loops.go).
	Rows                map[string]int64 `json:",omitempty"` // Who they've fallen out with, and the town day of the row (loops.go).
	SorryAgain          map[string]int64 `json:",omitempty"` // Whom they said sorry to and were asked to give it a few days, and the town day they may ask again (loops.go).
	Owing               []Owed           `json:",omitempty"` // What they said they'd come back to with someone: a story's end, a visit (owed.go).
	HeldAnswer          *HeldAnswer      `json:",omitempty"` // An answer they held back, to give in a moment (held_answer.go).
	ToldName            *ToldName        `json:",omitempty"` // Who last introduced themselves to them, and when (intro_back.go).

	Swayed               map[string]int      `json:",omitempty"` // Leans moved by being talked round on today's council matters, "wages/12" (debate.go).
	DishAsked            map[string]int64    `json:",omitempty"` // Whose meal they last asked about, and the tick it was eaten and one more (dish_back.go).
	SeenChange           map[string]int64    `json:",omitempty"` // A change seen in someone ("tired|id"), and the tick it was remarked on and one more; the same below nought once asked about (look_back.go).
	Haggled              *Haggled            `json:",omitempty"` // What they haggled off a ware today (loops.go).
	WildNewsDay          int64               `json:",omitempty"` // The town day they saw it.
	HeardOf              string              `json:",omitempty"` // Who someone just told them a memory about (follow_up.go).
	HeardFrom            string              `json:",omitempty"` // Who told it.
	HeardDay             int64               `json:",omitempty"` // The town day they told it.
	HeardSeq             uint64              `json:",omitempty"` // The memory told: its event (follow_up_thing.go).
	HeardAt              int64               `json:",omitempty"` // And its tick.
	HeardAsked           bool                `json:",omitempty"` // They asked what happened.
	TalkedTo             string              `json:",omitempty"` // Who they last said something to (connected_beats.go).
	TalkedAt             int64               `json:",omitempty"` // When.
	Disconnected         bool                `json:",omitempty"` // A fixed telephone whose line is out of service.
	Growth               plantGrowth         `json:",omitzero"`
	ShowsSelf            bool                `json:",omitempty"` // A keepsake: using it shows the user their own hidden numbers.
	Keepsake             string              `json:",omitempty"` // Which kind of keepsake, from the keepsakes list. Empty is the pocket mirror.
	Weight               int                 `json:",omitempty"` // How heavy an item is, 1 to 10; 1 when unset. Hidden.
	Material             string              `json:",omitempty"` // What it's made of, when somebody made it themselves; otherwise by the seed (materials.go).
	Condition            int                 `json:",omitempty"` // Whole, worn, damaged or broken; the day it was last used and mended (condition.go).
	UsedDay, MendDay     int64               `json:",omitempty"`
	Breakages            map[string]Breakage `json:",omitempty"` // Things of theirs that somebody broke, not put right yet (broke_sorry.go).
	Gathered             bool                `json:",omitempty"` // Dug or felled by somebody, and still raw (gathering.go).
	GatherDay            int64               `json:",omitempty"` // The day they last gathered, and how many times that day.
	GatherTimes          int                 `json:",omitempty"`
	MadeBy               string              `json:",omitempty"` // Who made this thing, and how well: plain, rough or fine (crafting.go).
	Finish               int                 `json:",omitempty"`
	Making               *Making             `json:",omitempty"` // What they're part way through making.
	Strength             int                 `json:",omitempty"` // What this actor can lift and carry, 1 to 10. Hidden.
	StrengthPractice     int                 `json:",omitempty"` // Sessions of practice toward the next level.
	StrengthTick         int64               `json:",omitempty"` // Last session of strength practice, on town time.
	Intellect            int                 `json:",omitempty"` // How well this actor reads and works things out, 1 to 10. Hidden.
	IntellectPractice    int                 `json:",omitempty"` // Sessions of study toward the next level.
	IntellectTick        int64               `json:",omitempty"` // Last session of study, on town time.
	Study                int                 `json:",omitempty"` // Minutes of reading counted toward the next step of intellect. Hidden.
	ReadingFrom          int64               `json:",omitempty"` // The tick this sitting down to read began, while it lasts.
	ReadingLevel         int                 `json:",omitempty"` // The intellect it takes to read this item, if it has writing.
	Charm                int                 `json:",omitempty"` // This actor's way with people, 1 to 10. Hidden.
	CharmPractice        int                 `json:",omitempty"` // Sessions of friendly conversation toward the next level.
	CharmTick            int64               `json:",omitempty"` // Last session of charm practice, on town time.
	Coordination         int                 `json:",omitempty"` // How deft this actor's hands are, 1 to 10. Hidden.
	CoordinationPractice int                 `json:",omitempty"` // Sessions of fine work toward the next level.
	Crook                string              `json:",omitempty"` // What a crook does, never shown (brawl_pockets.go).
	Fingers              int                 `json:",omitempty"` // Hidden: how practised their hands are at it, 1 to 10.
	FingersPractice      int                 `json:",omitempty"`
	FingersTick          int64               `json:",omitempty"`
	PickedDay            int64               `json:",omitempty"` // The town day of their last try at a pocket.
	Missed               int64               `json:",omitempty"` // Money gone from their pocket that they haven't found out about,
	MissedAt             int64               `json:",omitempty"` // and when they will.
	FoundMissing         int64               `json:",omitempty"` // What they last found gone,
	FoundAt              int64               `json:",omitempty"` // and when.
	Demand               *Demand             `json:",omitempty"` // Money they've been asked for, serving in a shop (brawl_rackets.go).
	BrokeIn              string              `json:",omitempty"` // The floor they broke into and are still on (brawl_burglars.go),
	Finds                int                 `json:",omitempty"` // what they've found there,
	GangsHeard           map[string][]string `json:",omitempty"` // The gangs' places they've been told of, and who of each (gang_talk.go).
	Tailing              *Tail               `json:",omitempty"` // Who they're following (brawl_tails.go).
	TailDay              int64               `json:",omitempty"` // The last day they took to it.
	TailTold             *TailWord           `json:",omitempty"`
	RingWins             int                 `json:",omitempty"` // Bouts won (brawl_ring.go).
	LawTold              uint64              `json:",omitempty"` // The last crime of theirs the law was told of (crime_talk.go).
	FoundOut             bool                `json:",omitempty"` // and whether they've been found at it.
	BrokeDay             int64               `json:",omitempty"` // The town day they last forced a door.
	Casing               string              `json:",omitempty"` // The front door a burglar has their eye on,
	CasedDay             int64               `json:",omitempty"` // and the day they last looked for one.
	Packets              int                 `json:",omitempty"` // Of the quiet trade's, on them (brawl_trade.go),
	MadeDay              int64               `json:",omitempty"` // the last day they were busy at it,
	AskedQuiet           string              `json:",omitempty"` // and who they last asked for some.
	KnowsInTrade         []string            `json:",omitempty"` // Who they know for certain is in the quiet trade.
	OfferedTo            string              `json:",omitempty"` // Who they last offered something stolen.
	Hot                  string              `json:",omitempty"` // Where a stolen thing came from,
	Worth                int64               `json:",omitempty"` // and what it's worth.
	LashedDay            int64               `json:",omitempty"` // The town day of their last bad-day punch (brawl_town.go).
	Fighter              *Fighter            `json:",omitempty"` // How they stand in the brawler's fights (brawl.go).
	Magic                int                 `json:",omitempty"` // Hidden stat, 1 to 10, with the brawler's pack and the magical mod (brawl_magic.go).
	MagicPractice        int                 `json:",omitempty"`
	MagicTick            int64               `json:",omitempty"`
	Fighting             int                 `json:",omitempty"` // Hidden stat, 1 to 10, in a sized town (master.go).
	FightingPractice     int                 `json:",omitempty"` // Lessons toward the next level.
	FightingTick         int64               `json:",omitempty"`
	LessonDay            int64               `json:",omitempty"` // The town day of their last lesson.
	DanceDay             int64               `json:",omitempty"` // The town day of the last dance they were at (hall_dance.go).
	DancedWith           []string            `json:",omitempty"` // Who they've danced with, or asked, that evening.
	ClassDay             int64               `json:",omitempty"` // The town day of the last evening class they took (hall_class.go).
	Skies                []string            `json:",omitempty"` // What they've seen through the telescope (night_sky.go).
	Glow                 int                 `json:",omitempty"` // More charm, from giving a birthday present,
	GlowUntil            int64               `json:",omitempty"` // and when that ends (presents.go).
	IceDay               int64               `json:",omitempty"` // The town day somebody last gave them the ice they like best (ice_cream.go).
	SkyDay               int64               `json:",omitempty"` // The town day they last looked, and
	SkySharedDay         int64               `json:",omitempty"` // last looked with somebody.
	Disturbed            int64               `json:",omitempty"` // When hammering last woke them (building_noise.go).
	ToothSince           int64               `json:",omitempty"` // When a tooth started to ache, the day it last spoiled a meal, the day somebody last offered to go along, and the day of their last visit (teeth.go).
	ToothFelt            int64               `json:",omitempty"`
	ToothAsked           int64               `json:",omitempty"`
	TeethDay             int64               `json:",omitempty"`
	Soil                 int                 `json:",omitempty"` // How dirty their clothes are, what's dirtied them today, and until when they're just washed (laundry.go).
	SoiledBy             uint8               `json:",omitempty"`
	SoilDay              int64               `json:",omitempty"`
	FreshUntil           int64               `json:",omitempty"`
	Washing              *ClothesWash        `json:",omitempty"` // Their washing, while it's on.
	StallDay             int64               `json:",omitempty"` // The town day they last looked over people's stalls at the market (market_stall.go).
	StallUntil           int64               `json:",omitempty"` // Until when a townsperson minds a stall of their own there.
	OnStall              string              `json:",omitempty"` // Whose stall it's out on, and for how much.
	Asking               int64               `json:",omitempty"`
	FiresideDay          int64               `json:",omitempty"` // The town day they last told or sang something at the inn (fireside.go).
	RaceDay              int64               `json:",omitempty"` // The town day of their last swimming race (swimming.go).
	RacedWith            []string            `json:",omitempty"` // Who they raced, or asked to, that day.
	FormsDay             int64               `json:",omitempty"` // The town day they last practised forms.
	DrillDay             int64               `json:",omitempty"` // The town day of a recruit's last drill (join_law.go).
	CoordinationTick     int64               `json:",omitempty"` // Last session of fine work, on town time.
	Perception           int                 `json:",omitempty"` // How sharp this actor's eyes and ears are, 1 to 10. Hidden.
	Hurt                 int                 `json:",omitempty"` // Wounds, 0 to 8: bruised from 1, hurt from 3, down from 6 (fight.go). Hidden.
	HurtTick             int64               `json:",omitempty"` // The last blow or healing step, on town time.
	HeldUntil            int64               `json:",omitempty"` // In the cell at the station until this tick (arrest.go).
	PublicOffences       int                 `json:",omitempty"` // Times the law fined them for open company (public_company.go).
	ServiceUntil         int64               `json:",omitempty"` // Community service until this tick (public_company.go).
	PublicHeard          []string            `json:",omitempty"` // Open evenings they were told of, "a+z" (public_company.go).
	PerceptionPractice   int                 `json:",omitempty"` // Sessions of looking and listening closely toward the next level.
	PerceptionTick       int64               `json:",omitempty"` // Last session of looking and listening closely, on town time.
	WeakEyes             int                 `json:",omitempty"` // How much less they notice with no glasses on (spectacles.go).
	EyesTested           bool                `json:",omitempty"`
	Glasses              bool                `json:",omitempty"` // They have a pair,
	GlassesOff           bool                `json:",omitempty"` // and it's off for now (glasses.go).
	GlassesHit           uint64              `json:",omitempty"` // The event that last knocked it off.
	BakedDay             int64               `json:",omitempty"` // The town day this baker last baked a batch.
	Batch                int                 `json:",omitempty"` // How that batch turned out, from dense (1) to excellent (4).
	RestockedDay         int64               `json:",omitempty"` // The town day this porter last fetched in the workplace's stock.
	Dead                 bool                `json:",omitempty"` // Mod towns only: this character has died.
	VisitedDay           int64               `json:",omitempty"` // The town day this townsperson last came into the workplace.
	VisitUntil           int64               `json:",omitempty"` // The last minute of that visit.
	Met                  map[string]int64    `json:",omitempty"` // When each need was last met (needs.go).
	NeedFelt             PerceptionKind      `json:",omitempty"` // The strong need this person feels now, if any.
	Outing               string              `json:",omitempty"` // Where this townsperson chose to go on OutingDay (outings.go).
	OutingDay            int64               `json:",omitempty"`
	Kept                 []KeptMemory        `json:",omitempty"` // The few strongest memories this person keeps (memories.go).
	Goal                 string              `json:",omitempty"` // What this person hopes for in life (goals.go).
	GoalMet              int64               `json:",omitempty"` // When it came true.
	Loss                 lossResponse        `json:",omitzero"`  // A passing change after hearing of a death (hardened.go).
	RecalledDay          map[string]int64    `json:",omitempty"` // The town day the player last recalled a memory of each person (remember.go).
	DayVoices            map[int64]string    `json:",omitempty"` // The voice each of the player\'s days ended in, when not plain (voice.go).
	PausedUntil          int64               `json:",omitempty"` // A townsperson spoken to stays put until this minute (talk_pause.go).
	Asleep               bool                `json:",omitempty"` // Asleep: sees and hears nothing, and can't be talked to (night.go).
	WakeAt               int64               `json:",omitempty"` // When a sleeping townsperson wakes (night.go).
	SleptNight           int64               `json:",omitempty"` // The day whose night they last went to bed (night.go).
	WokeAt               int64               `json:",omitempty"` // When they last woke (hunger.go).
	ToiletBy             int64               `json:",omitempty"` // When they next need to go, and when putting it off starts to tell (toilet.go).
	ToiletWorse          int64               `json:",omitempty"`
	ToiletWent           int64               `json:",omitempty"` // The tick they last went, and one more.
	HandsDirty           int64               `json:",omitempty"` // The tick their hands last wanted washing, and one more, and when they last washed them (washing.go).
	HandsWashed          int64               `json:",omitempty"`
	Sheets               []Sheet             `json:",omitempty"` // The sheet music they have (playing_music.go).
	PlayWith             *PlayWith           `json:",omitempty"` // Who they've said they'll play a piece with, or won't (playing_together.go).
	PlayDate             *PlayDate           `json:",omitempty"` // A time they've agreed to play with somebody (meet_to_play.go).
	NoBuildTalk          bool                `json:",omitempty"` // The player's setting: nobody brings building up with them (building_talk.go).
	TimeOff              *TimeOff            `json:",omitempty"` // The days off they've asked for (time_off.go).
	TippedDay            int64               `json:",omitempty"` // The day they last thought of a tip for somebody's work (job_tips.go),
	Tips                 *TipsTaken          `json:",omitempty"` // and what they've had at their own.
	Covered              map[string]int      `json:",omitempty"` // How they've done covering other people's shifts, by place (shift_trade.go),
	CoverTried           int64               `json:",omitempty"` // and the day they last thought of having one covered.
	Singing              *Singing            `json:",omitempty"` // What they're singing, or last sang (singing.go).
	Playing              *Performance        `json:",omitempty"` // What they're playing on an instrument, or last did.
	Songs                *SongPlayer         `json:",omitempty"` // What's by a gramophone or the like, and what's on it (songs.go).
	BathedDay            int64               `json:",omitempty"` // The days they last bathed, and last thought anything of the mirror.
	MirrorDay            int64               `json:",omitempty"`
	Drink                bool                `json:",omitempty"` // Food that's drunk, not eaten.
	Hungry               bool                `json:",omitempty"` // Not eaten for a waking day: tires sooner, weaker. Hidden but felt (hunger.go).
	DaysUnfed            int                 `json:",omitempty"` // Wakings in a row with no meal since the last (famished.go).
	FamishedLine         string              `json:",omitempty"` // The last hunger line told, so the next is another (famished.go).
	SleepQuality         int                 `json:",omitempty"` // How well they slept, or are sleeping, 1 to 5. Hidden (sleep_quality.go).
	Irritable            bool                `json:",omitempty"` // After a night of 1: a lower mood until a better night. Hidden but felt (sleep_quality.go).
	WrongAt              int64               `json:",omitempty"` // When they last struck a blow or made up a rumour (sleep_quality.go).
	SleptAt              int64               `json:",omitempty"` // When they last lay down to sleep or nap (sleep_length.go).
	RestedAt             int64               `json:",omitempty"` // From when their time awake counts, after a night or a nap (sleep_length.go).
	Groggy               bool                `json:",omitempty"` // After more than 10 hours asleep: dull senses for the morning. Hidden but felt (sleep_length.go).
	Exhausted            bool                `json:",omitempty"` // A whole day awake: tires sooner, slower, misses what's said. Hidden but felt (sleep_length.go).
	HeardWorry           worries             `json:",omitempty"` // Real worries others shared with them: "ward|id" or "work|", by who worried (worry.go).
	SoughtDay            int64               `json:",omitempty"` // The day they last gave up looking for someone (seek.go).
	HeartDay             int64               `json:",omitempty"` // The evening they last thought of going to see someone they're drawn to (heart_call.go).
	HeartFor             string              `json:",omitempty"` // Whom they're looking for now.
	HeartUntil           int64               `json:",omitempty"` // When they give up.
	SeekHomeDay          int64               `json:",omitempty"` // The day they last went on to look for someone at home (seek.go).
	PullFeltDay          int64               `json:",omitempty"` // The day the player last felt the town's story pull (pull.go).
	VisitWarmed          map[string]int64    `json:",omitempty"` // The tick each visitor last warmed this person, or tried to (visit_warmth.go).
	ChatWarmed           map[string]int64    `json:",omitempty"` // The day each speaker's friendly talk last reached this person (chat_warmth.go).
	GroupTalked          map[string]int64    `json:",omitempty"` // Nearby listeners to this person’s last public questions.
	SmallTalked          map[string]int64    `json:",omitempty"` // The tick of this townsperson's last small talk with each other (small_talk.go).
	SeenDays             map[string]int      `json:",omitempty"` // Days they've shared a place with each townsperson (regulars.go).
	SeenLast             map[string]int64    `json:",omitempty"` // The last such day.
	Seen                 []SeenNote          `json:",omitempty"` // Whom they saw at which place, the last few days (seen_where.go).
	Together             map[string]int      `json:",omitempty"` // Minutes near each person today, or -1 once today's trust is taken (trust_earned.go).
	TogetherOn           int64               `json:",omitempty"` // The day those minutes are for.
	SecondOutDay         int64               `json:",omitempty"` // The day they last went out a second time (days_off.go).
	TripDay              int64               `json:",omitempty"` // The evening they last decided on a hobby trip (hobby_trip.go).
	TripKind             string              `json:",omitempty"` // The hobby they're out for this evening, if any.
	TripUntil            int64               `json:",omitempty"` // When they leave the spot; zero on the way there.
	SmallTalkWith        string              `json:",omitempty"` // Whom they're going over to chat with (small_talk.go).
	SmallTalkSince       int64               `json:",omitempty"` // When they set off to chat with SmallTalkWith.
	DayStart             dayMark             `json:",omitzero"`  // Every stat as it was on waking, for the night to settle (practice_counts.go).
	Partner              string              `json:",omitempty"` // Who this townsperson is dating or married to.
	Married              bool                `json:",omitempty"`
	DrawnTo              map[string]int      `json:",omitempty"` // Hidden closeness toward someone, 1 to 10 (courtship.go).
	DrawnDay             map[string]int64    `json:",omitempty"` // The last day that feeling grew.
	DrawnMet             map[string]int64    `json:",omitempty"` // The last day they met this person.
	DrawnFade            map[string]int64    `json:",omitempty"` // The last day that feeling cooled.
	WalkedDay            int64               `json:",omitempty"` // The day they started walking out in play. Zero for a couple the seed made.
	Parents              []string            `json:",omitempty"` // A child's parents, sorted.
	Gone                 bool                `json:",omitempty"` // Used up or worn away: on record, but nowhere in the world.
	Food                 bool                `json:",omitempty"` // Something to eat (eating.go).
	Egg                  string              `json:",omitempty"` // The animal that laid this food egg (food_eggs.go).
	AteBy                int64               `json:",omitempty"` // The tick by which this person last finished eating: the meal's tick plus one, so never zero (eating.go).
	PickedTick           int64               `json:",omitempty"` // When a sprig was picked; it wilts a day later.
	Measures             int                 `json:",omitempty"` // Days of work left in the workplace's stock once it has been used.
	Weapon               string              `json:",omitempty"` // A mystery weapon's ID on the pack's list (mystery.go).
	Carrying             string              `json:",omitempty"` // A delivery this townsperson is carrying to another business (supply_chains.go).
	RoughPicked          map[string][]string `json:",omitempty"` // Swear words picked up from others, by slot (rough_habits.go).
}

// Town is the authoritative world. Cells are in row-major order and entity
// IDs are independent of position, inventory and timeline. The save snapshot
// key and the SQLite column are both town.
type Town struct {
	practiceSide         map[string]int // Only in the detached combat sports match.
	Repair               *YardRepair    `json:",omitempty"`
	Ward                 []string       `json:",omitempty"`
	WardRound            int64          `json:",omitempty"` // When the last ward round was done (ward_round.go).
	Drill                *BucketDrill   `json:",omitempty"`
	SupplyHolder         string         `json:",omitempty"`
	WorldID              string
	FloorID              string
	StreetID             string
	BusinessDuty         *catalog.Duty                  `json:",omitempty"`
	WorkJobs             map[string]catalog.Job         `json:",omitempty"`
	staff                []catalog.StaffPost            // The workplace's posts, keeper first; kept in its entry, read from it on loading (workplace_staff.go).
	CatalogBusinesses    []BusinessKind                 `json:",omitempty"` // Street places and jobs from the catalog.
	CatalogWares         []catalog.Ware                 `json:",omitempty"` // What the street's businesses sell, from the catalog (shops.go).
	PlaceWork            map[string][]catalog.PlaceTask `json:",omitempty"` // The work at each kind of place in town, from the catalog (place_work.go).
	Pets                 []Pet                          `json:",omitempty"`
	PetKinds             map[string]PetKind             `json:",omitempty"`
	Bugs                 []TownBug                      `json:",omitempty"` // The town's own creatures (bugs.go).
	Crops                []TownCrop                     `json:",omitempty"` // The town's own crops (crops.go).
	Setting              string                         `json:",omitempty"` // The era the seed picked, from the catalog (setting_era.go).
	SettingYears         [2]int                         `json:",omitzero"`  // How long its oldest place has stood: least and most years (setting_era.go).
	Flavour              string                         `json:",omitempty"` // What kind of town it is in its setting, such as a harbour (setting_era.go).
	FlavourPlaces        []string                       `json:",omitempty"` // The flavour's places, sure to be among the town's.
	ClosedIn             *catalog.ClosedIn              `json:",omitempty"` // Why nobody leaves: an island, a walled city (closed_in.go).
	Arrival              *Arrival                       `json:",omitempty"` // Why the player is in town (player_identity.go).
	PackPlaces           []string                       `json:",omitempty"` // The places packs add, put early on the street (street_business.go).
	DiningHost           string                         `json:",omitempty"` // The workplace with the town's dining room in it, by its floor (dining.go).
	PlaceRoles           map[string][]catalog.PlaceRole `json:",omitempty"` // Who works at each kind of place besides its keeper (roles.go).
	RoleNames            map[string]map[string]string   `json:",omitempty"` // What those roles are called in the town's setting, where it differs (roles.go).
	InteriorID           string
	InteriorKind         string                       `json:",omitempty"`
	InteriorName         string                       `json:",omitempty"` // What the workplace is called in its setting, if not its kind (piece 6).
	WorkplaceGoods       string                       `json:",omitempty"` // What the workplace bakes, in a sized town (workplace_goods.go).
	WorkplaceInputs      []catalog.SupplyInput        `json:",omitempty"` // What the workplace takes in, from which kind of place (supply_chains.go).
	WorkplaceCustomers   []string                     `json:",omitempty"` // Who takes what its bench makes (supply_chains.go).
	Stock                catalog.Stock                // The workplace's stock: a sack of flour at a workplace (work_outcomes.go).
	Voices               map[string]string            `json:",omitempty"`
	Guide                string                       `json:",omitempty"`
	Postings             []Contract                   `json:",omitempty"`
	PlayerJob            string                       `json:",omitempty"` // The player's role at the workplace, such as "apprentice" (player_job.go).
	PlayerWork           *catalog.Duty                `json:",omitempty"` // Their role's task there (player_job.go).
	Tasks                map[string]catalog.TaskWords // Each of the workplace's tasks' words, by action (making.go).
	Seed                 int64
	GeneratorVersion     int
	ContentVersion       int
	Cells                [][]TownCell              // Rows north to south; roomHeight rows, and more for a town's street.
	Home                 *Home                     `json:",omitempty"` // The player's place to live, on a floor of its own.
	Quests               []Quest                   `json:",omitempty"` // Residents' requests and what they give back.
	Content              *TownContent              `json:",omitempty"` // Lists changed by content packs, and the packs. Nil is the base game's.
	Names                *NameLists                `json:",omitempty"` // The word store's townsfolk names, when no pack set them (town.go).
	Town                 string                    `json:",omitempty"` // The size of town the player chose: village, town or custom.
	Population           int                       `json:",omitempty"` // How many residents live in town, the four included.
	Homes                []Home                    `json:",omitempty"` // The townsfolk's homes, in order: the nth belongs to townsfolk-n.
	Street               string                    `json:",omitempty"` // The ID of the street's name, from the street names list.
	Businesses           []Business                `json:",omitempty"` // The town's businesses besides the workplace.
	WorkplaceMoney       int64                     `json:",omitempty"` // The workplace's own money (money.go).
	Pence                bool                      `json:",omitempty"` // Sums are kept in pence or cents (money.go, cents and pence).
	WaresMade            int64                     `json:",omitempty"` // Wares put out so far, for their IDs (shops.go).
	RawMade              uint64                    `json:",omitempty"` // How many raw things have been gathered, for their ids (gathering.go).
	ThingsMade           uint64                    `json:",omitempty"` // How many things people have made, for their ids (crafting.go).
	ShoppedDay           map[string]int64          `json:",omitempty"` // The day after the last someone decided whether to buy (shops.go).
	ToyUsedDay           map[string]int64          `json:",omitempty"` // The day after the last a grown-up used a toy alone (sex_toys.go).
	SelfUsedDay          map[string]int64          `json:",omitempty"` // The day after the last a grown-up touched themselves alone (self_touch.go).
	FedDay               map[string]int64          `json:",omitempty"` // The day after someone's last free meal (shops.go).
	Debts                []Debt                    `json:",omitempty"` // Money lent and not yet paid back (loans.go).
	CabinetScores        map[string][]CabinetScore `json:",omitempty"` // Each arcade's board of best scores, by floor and game (job_cabinet.go).
	Purposes             []Purpose                 `json:",omitempty"` // What the town is secretly about (purposes.go).
	WorkplaceWentWithout int64                     `json:",omitempty"` // The last day the workplace's own delivery didn't come (supply_chains.go).
	kindCache            map[EntityKind][]string   // Doors' and containers' IDs (observation.go); not saved.
	kindCacheKey         kindCacheKey
	floorCache           map[EntityKind]map[string][]string // Doors and containers on each floor (observation.go); not saved.
	floorCacheKey        kindCacheKey
	tableCache           []string          // Things named as a table (cards.go); not saved.
	practiceTier         int               // The job arcade's chosen difficulty plus one, on its copy of the town (job_arcade.go); not saved.
	nextCalled           map[string]string // Who looks in on the bereaved each day after the first (funeral_chain.go); not saved.
	prefix, prefixFor    string            // The town's ID made safe for a path (fast_travel.go); not saved.
	tableCacheKey        kindCacheKey
	homeIndex            map[string]int              // Where each townsperson's home is in Homes, by floor (home.go); not saved.
	homesIndexed         int                         // How many homes the index was made from.
	residentIndex        map[string]int              // Where each person's home is in Homes, by who lives there (home.go); not saved.
	residentsIndexed     int                         // How many homes that index was made from.
	planCache            map[int]streetPlan          // The main street laid out, by its stations (street_plan.go); not saved.
	talker               string                      // Who is speaking, while their words are worked out (speech_mods.go); not saved.
	spellings            *speller                    // A Midwest speaker's spelling, read once (region.go); not saved.
	lawOfficers          []int                       // The townsfolk the law takes on, while a town is made (law.go).
	homeKind             string                      // The player's home to come, while a town is made, so the street keeps it a plot (street.go).
	homePlot             *plot                       // That plot, until the home is built on it (home.go).
	handRoles            []catalog.HandRole          // The workplace's extra roles for hands, from the catalog, while a town is made (staff.go).
	Law                  *catalog.LawOffice          `json:",omitempty"` // The town's law, in a sized town (law.go).
	Callouts             []Callout                   `json:",omitempty"` // Officers on their way to a shout for help (alarm.go).
	Fights               []Fight                     `json:",omitempty"` // Blows of the last hour (fight.go).
	Reactions            []Reaction                  `json:",omitempty"` // What people are doing about a fight (fight.go).
	ChainTurns           map[string]ChainTurn        `json:",omitempty"` // Today's packing and putting out, by the place it's for (chain_parts.go).
	Ruins                map[string]Ruin             `json:",omitempty"` // Homes being taken down, or down, by their front door (building_ruin.go).
	Extras               map[string]HomeExtras       `json:",omitempty"` // Sheds, porches and garden walls, by front door (building_extras.go).
	Parts                map[string]BrokenPart       `json:",omitempty"` // Buildings' doors, windows and walls that are less than whole (building_parts.go).
	Record               []Offence                   `json:",omitempty"` // Everyone taken away, and for what (arrest.go).
	Deed                 *Deed                       `json:",omitempty"` // The town before the player's blow, while it can still be undone (rewind.go).
	Keepsake             string                      `json:",omitempty"` // The keepsake offering to turn time back.
	Master               string                      `json:",omitempty"` // The martial-arts master, in a sized town (master.go).
	Sworn                []string                    `json:",omitempty"` // Who has joined the law since the town was made (join_law.go).
	Note                 *RewindNote                 `json:",omitempty"` // The note kept through every turning back.
	hands                []Hand                      // Townsfolk working at the workplace besides its posts, in a big town; kept in its entry (staff.go).
	Given                map[string]string           `json:",omitempty"` // People given from outside, by the asker's key (given.go).
	Euchre               *EuchreTable                `json:",omitempty"` // A card game at a table, if one is being played (cards.go).
	Bridge               *BridgeTable                `json:",omitempty"` // A game of bridge at a table, if one is being played (bridge.go).
	Occasion             *HobbyOccasion              `json:",omitempty"` // A performance being prepared, if one is (hobby_show.go).
	ShowDay              int64                       `json:",omitempty"` // The town day a performance was last started.
	ShowOffer            string                      `json:",omitempty"` // A hobby the player can perform just now.
	ShowUntil            int64                       `json:",omitempty"` // The last tick that offer lasts.
	OtherFootball        []*Kickabout                `json:",omitempty"`
	Football             *Kickabout                  `json:",omitempty"` // A kickabout, if one is being played (football.go).
	OtherCricket         []*CricketMatch             `json:",omitempty"`
	Cricket              *CricketMatch               `json:",omitempty"` // A game of cricket on the sports field (cricket.go).
	Poker                *HoldemTable                `json:",omitempty"` // A hand of poker at a table (holdem.go).
	SideStreets          []SideStreet                `json:",omitempty"` // Streets branching off the main street, in a big town (side_streets.go).
	Trail                *Trail                      `json:",omitempty"` // The path out of town, off the street's far end (trail.go).
	StreetShape          StreetShape                 `json:",omitzero"`  // How the main street runs (street_plan.go).
	Stairs               []Stair                     `json:",omitempty"` // Ways between floors (stairs.go).
	ErrandsDay           int64                       `json:",omitempty"` // The last town day requests came and went (changes.go).
	LaidDay              int64                       `json:",omitempty"` // The last town day the laying coop's animals laid (food_eggs.go).
	Dispatch             *DispatchPlan               `json:",omitempty"`
	Deliveries           []Delivery                  `json:",omitempty"` // Deliveries under way between businesses (supply_chains.go).
	Shortages            []Shortage                  `json:",omitempty"` // Today's deliveries that didn't come, and suppliers that ran short (supply_chains.go).
	FirstSeen            map[string]map[string]int64 `json:",omitempty"` // When each observer first saw each thing, tick+1 (first_sight.go).
	Lives                []string                    `json:",omitempty"` // The names that those the player used to be have now, oldest first (carry_on.go).
	Deaths               []Passing                   `json:",omitempty"` // Everyone who has died, but for a mystery's victim (passing.go).
	Mystery              *Mystery                    `json:",omitempty"` // What the seed decided for a mystery pack's town (mystery.go).
	Closes               []CloseScene                `json:",omitempty"` // The private evenings under way, a pair each (close_company.go).
	ScenesFull           bool                        `json:",omitempty"` // How a private evening is told; off means it cuts away.
	StageDay             int64                       `json:",omitempty"` // The day a stage show was judged (stage_show.go).
	StageBy              string                      `json:",omitempty"` // Who performed that night.
	StageWell            bool                        `json:",omitempty"` // Whether that night went well.
	TownStory            *TownStory                  `json:",omitempty"` // How far the town's days have gone into each play (town_story.go).
	PrepCell             CellPosition                `json:",omitempty"`
	Rules                ActivityRules               `json:",omitempty"`
	Shadow               *ShadowRates                `json:",omitempty"`
	Words                map[string][]TaggedWord     `json:",omitempty"`
	Era                  string                      `json:",omitempty"`
	Region               string                      `json:",omitempty"` // english or midwest; none is english (region.go).
	Ring                 *Ring                       `json:",omitempty"` // This week's fight night (brawl_ring.go).
	Gangs                []Gang                      `json:",omitempty"` // With the brawler's pack (brawl_gangs.go).
	Shown                *Shown                      `json:",omitempty"` // The last performance, for tips (hobby_earnings.go).
	RationsDay           int64                       `json:",omitempty"` // The last day rations were handed out (council_kitchen.go),
	RationsGiven         int                         `json:",omitempty"` // and how many were.
	Trade                *Trade                      `json:",omitempty"` // With the brawler's and the grown-up pack (brawl_trade.go).
	Burglaries           []Burglary                  `json:",omitempty"` // With the brawler's pack (brawl_burglars.go).
	Rowdiness            string                      `json:",omitempty"` // How rough the town is, with the brawler's pack; none is rowdy (brawl_town.go).
	TalkMix              string                      `json:",omitempty"` // Who talks the town's way: local or mixed; none is everyone (region.go).
	PlayerSpeech         string                      `json:",omitempty"` // The way the player picked to talk: a speech mod, "plain", or none for the seed's (speech_mods.go).
	PlayerGrewUp         string                      `json:",omitempty"` // The region the player grew up in; none is the town's (region.go).
	MusicNoticed         map[string]int64            `json:",omitempty"` // The day each last remarked on it (music_noticed.go).
	AtDoor               *DoorKnock                  `json:",omitempty"` // Whoever's knocked at the player's door (door_knock.go).
	Shifts               ShiftTrades                 `json:",omitzero"`  // Shifts people have traded (shift_trade.go).
	Music                MusicTown                   `json:",omitzero"`  // What music is lent, and to whom (music_passed.go).
	Bands                BandsTown                   `json:",omitzero"`  // Who plays with whom, and under what name (bands.go).
	Scores               []Song                      `json:",omitempty"` // The music the shop sells to play (music_shop.go),
	Records              []Song                      `json:",omitempty"` // and to listen to.
	Airs                 []Song                      `json:",omitempty"` // The music people in town have at home (neighbours_music.go).
	SeasonDays           int                         `json:",omitempty"` // How long a season is: 7 to 30 days, or RealSeason; 0 is 7 (calendar.go).
	FirstSeason          int                         `json:",omitempty"` // Which of the seasons the town started in, from spring, 0.
	Climate              string                      `json:",omitempty"` // cold, temperate, hot, dry or wet; none yet is temperate (scenery.go). Chosen in the new-game menu from roadmap step 12.
	Phrases              map[string]string           `json:",omitempty"` // Saved player-facing lines from the catalog (action_wording.go).
	Entities             map[string]SpatialEntity
	Contacts             []sharedContact            `json:"Addresses,omitempty"` // Original save field for contact disclosures.
	Letters              []letter                   `json:",omitempty"`
	TakenRounds          []TakenRound               `json:",omitempty"` // Missed rounds taken out late (missed_round.go).
	Notebooks            map[string][]NotebookEntry `json:",omitempty"`
	History              []PastEvent                `json:",omitempty"` // What happened before the story, oldest first (history.go).
	MinuteClock          bool                       `json:",omitempty"` // One turn is one minute, from 7:00 on day one. Otherwise a day is 24 turns.
	ClockRules           int                        `json:",omitempty"` // On the minute clock, how many turn-counted rules run on town time instead.
	Difficulty           string                     `json:",omitempty"` // Easy, hard or super-hard. Medium is saved as empty, as in older saves.
	NoFights             bool                       `json:",omitempty"` // Optional town rule, independent of age and packs.
	Vegan                bool                       `json:",omitempty"` // All its food is vegan (vegan.go).
	Self                 *Self                      `json:",omitempty"` // Who the player asked to be, or nil (self.go).
	Contests             map[string]Contest         `json:",omitempty"`
	SportSkills          map[string]map[string]int  `json:",omitempty"`
	TableSkills          map[string]map[string]int  `json:",omitempty"` // Dominoes and bingo (dominoes.go).
	Dominoes             *DominoGame                `json:",omitempty"` // A game of dominoes (dominoes.go).
	Bingo                *BingoNight                `json:",omitempty"` // The weekly bingo evening (bingo.go).
	Council              *Council                   `json:",omitempty"` // The town council and its hall (council.go).
	Stalls               map[string]MarketStall     `json:",omitempty"` // Who last rented each stall at the market, by person (market_stall.go).
	PlotShow             *AllotmentShow             `json:",omitempty"` // The last allotment show, or the one on today (allotment_show.go).
	Meeting              *CouncilMeeting            `json:",omitempty"` // The council's meeting this evening (council_meeting.go).
	BingoHeld            int                        `json:",omitempty"` // Evenings finished.

	// now is the tick of the action being resolved. It is not saved; the
	// coordinator sets it before each turn so chance rules replay the same.
	now   int64
	notes []townNote // This turn's changes to the town, to record as events (narrator.go).
}

// TownSetup selects the content of a new timeline. The save supplies the
// content version when resuming an existing timeline.
type TownSetup struct {
	StartingJob         int
	Workplace           func(string, func(string) uint64) (catalog.Workplace, error)     `json:"-"` // The workplace of a kind, or of the catalog's choosing for "".
	FoodCatalog         func(func(string) uint64) (string, string, string, error)        `json:"-"`
	RoomFixtures        func(string, func(string) uint64) ([]catalog.RoomFixture, error) `json:"-"`
	Phrases             func(string) (string, error)                                     `json:"-"`
	Pronouns            func(func(string) uint64) (string, string, string, error)        `json:"-"`
	PlayerProfile       func(func(string) uint64) (catalog.PlayerProfile, error)         `json:"-"`
	PlayerRoleAbilities func(string) ([]catalog.RoleAbilityDelta, error)                 `json:"-"`
	PlayerRoles         func() ([]catalog.PlayerRole, error)                             `json:"-"` // The backgrounds to choose from.
	PlayerReasons       func() ([]catalog.PlayerReason, error)                           `json:"-"` // Why the player can be in town.
	CastIdentity        func(func(string) uint64) (catalog.CastIdentity, error)          `json:"-"`
	StreetBusinesses    func() ([]catalog.StreetBusiness, error)                         `json:"-"`
	Wares               func() ([]catalog.Ware, error)                                   `json:"-"`
	Bugs                func() ([]catalog.Bug, []string, error)                          `json:"-"`
	Crops               func() ([]catalog.Crop, error)                                   `json:"-"`
	Settings            func() ([]catalog.Setting, error)                                `json:"-"`
	PlaceRoles          func() (map[string][]catalog.PlaceRole, error)                   `json:"-"`
	LawOffices          func() ([]catalog.LawOffice, error)                              `json:"-"`
	VeganFood           func() (catalog.VeganFood, error)                                `json:"-"`
	// Songs are the pieces of music there are to have (songs.go).
	Songs []Song `json:"-"`
	// Difficulty is easy, medium, hard or super-hard. Empty means medium.
	Difficulty string
	// Background and Reason are who the player is and why they're in town, by
	// ID; the seed picks either that is empty (player_identity.go).
	Background, Reason string
	// Self is who the player asked to be; the seed picks the rest (self.go).
	Self       *Self
	Identities func() ([]catalog.CastIdentity, []string, error) `json:"-"` // The identities and attractions to choose from.
	// Vegan is a town whose food is all vegan, for everyone in it (vegan.go).
	Vegan    bool
	NoFights bool
	// Era is historical, present or future, or Setting one of the catalog's
	// settings, and Climate cold, temperate, hot, dry or wet; the seed picks
	// whichever is empty (setting_era.go, scenery.go).
	Era, Setting, Climate string
	// SeasonDays is how long a season is, 0 for the shortest, and Starts the
	// season the town starts in, "" for spring (calendar.go).
	SeasonDays int
	Starts     string
	// Region is english or midwest, or empty for the seed's (region.go), and
	// RegionPlaces the places' names in each region but England's.
	Region       string
	RegionPlaces func() (map[string][]catalog.SettingPlace, error)
	// TalkMix is talkLocal or talkMixed, and GrewUp the region the player
	// grew up in, or empty for the town's (region.go).
	TalkMix, GrewUp string
	Speech          string // The way the player talks: a speech mod's pack, PlainSpeech, or none for the seed's.
	// Rowdiness is calm, rowdy or wild with the brawler's pack, or empty for
	// rowdy (brawl_town.go).
	Rowdiness string
	noPlaces  []string // The kinds of place it doesn't have.
	// Content is the lists from content packs, made by ComposeContent. Nil
	// keeps the base game's.
	Content *TownContent
	// Town is the size of town to make: village, town or custom, with
	// Population for custom (ParseTown).
	Town       string
	Population int
	// Businesses is how many businesses besides the workplace the player chose,
	// when BusinessesChosen; otherwise the seed picks.
	Businesses       int
	BusinessesChosen bool

	// Given are people asked for from outside: a test's, or a game's that
	// carries Slop Town inside it (given.go).
	Given []GivenPerson `json:"-"`
}

const (
	notebookContentVersion     = 4
	personalityContentVersion  = 5
	practiceContentVersion     = 6
	relationshipContentVersion = 8
	groupConversationVersion   = 32 // A bystander can remember a check-in they can see.
	affectionVersion           = 49 // Someone who pleases you is liked a little more, and liked company makes you readier to speak.
	trustVersion               = 51 // Someone whose word checks out is trusted a little more, and trusted company makes you readier to speak.
	fadeVersion                = 57 // Affection and trust fade a step toward nothing when nothing renews them.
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
	latestContentVersion = crowdVersion // 283 to 285: evenings with others about, and bodies that go with who someone is (body.go). 282: the walking level. 281: what may not be typed. 280: dominoes and the weekly bingo evening.
	// typedWordsVersion is from when typed words are checked: a save keeps the
	// lines it has, since loading one goes through them again (typed_words.go).
	typedWordsVersion = 281
	// oldestSaveVersion is the oldest save that loads: a full town from the
	// old-save clean-up on. The practice games' saves (versions 1 to 72) and
	// the towns before the clean-up (73 to 268) no longer do.
	oldestSaveVersion = 279
	fatigueLimit      = 5 // Steps since the last rest, capped during a break.
)

func (setup TownSetup) Generate(worldID string, clock *Timeline) (*Town, error) {
	if setup.Town == "" {
		return nil, fmt.Errorf("a new game is a full town: choose its size")
	}
	if ApplyBundledLexicon != nil {
		ApplyBundledLexicon(&setup)
	}
	difficulty, ok := savedDifficulty(setup.Difficulty)
	if !ok {
		return nil, fmt.Errorf("unknown difficulty %q", setup.Difficulty)
	}
	if setup.Vegan {
		if err := setup.useVeganFood(); err != nil {
			return nil, err
		}
	}
	b, err := setup.generate(worldID, clock)
	if err == nil && b != nil {
		b.Vegan = setup.Vegan
		b.NoFights = setup.NoFights
	}
	if err == nil && b != nil {
		b.MinuteClock, b.ClockRules = true, latestClockRules
		if err := b.setYear(setup.SeasonDays, setup.Starts); err != nil {
			return nil, err // Before anything grows or is stocked.
		}
	}
	if err == nil && b != nil && setup.Content != nil {
		if b.ContentVersion < relationshipContentVersion {
			return nil, fmt.Errorf("content packs need a practice town")
		}
		if err := setup.Content.validate(); err != nil {
			return nil, err
		}
		held := *setup.Content // A copy: making the town writes its street list, and the same lists may make another town.
		b.Content = &held      // Before the home and the quest, which draw from its lists.
	}
	if err == nil && b != nil && !setup.Self.empty() {
		if err := setup.Self.validate(b.goalList()); err != nil {
			return nil, err
		}
		if err := setup.Self.Fair(setup.Difficulty); err != nil { // fair_start.go
			return nil, err
		}
		b.Self = setup.Self // Before the families, the goals and the home, which draw from it (self.go).
	}
	if err == nil && b != nil {
		err = b.applyStreetBusinesses(setup)
	}
	if err == nil && b != nil && setup.Town != "" {
		if setup.Content == nil {
			if given, family := NamesFromWords(setup.Phrases); given != nil {
				b.Names = &NameLists{Given: given, Family: family}
			}
		}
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
		b.lawOfficers = b.pickOfficers()      // Before the shops, which take whoever's left (law.go).
		if err := b.hireStaff(); err != nil { // The workplace's posts, then the shops (staff.go).
			return nil, err
		}
		if err := b.addBusinesses(chosen); err != nil {
			return nil, err
		}
		office, err := setup.lawOffice(b.Seed)
		if err != nil {
			return nil, err
		}
		b.addLaw(office)                          // Its station after the shops.
		b.addWorkplaceEntry()                     // Last on the list, with a plot like theirs (workplace_floor.go).
		if err := b.addTrailSites(); err != nil { // After them, on the trail (trail_sites.go).
			return nil, err
		}
		if err := b.addFarms(); err != nil { // After the sites, by the town's crops (farms.go).
			return nil, err
		}
		if b.homeKind = homeFor(difficulty); b.asked().Home != "" {
			b.homeKind = b.Self.Home
		}
		b.addStreet()
		if err := b.furnishWorkplace(setup, clock); err != nil {
			return nil, err
		}
		b.ContentVersion = latestContentVersion
		b.addHands() // staff.go
		b.addHelpers()
		if chosen < 0 && b.diningChoice(b.businessList()) == hostedDining {
			b.hostDining() // dining.go
		}
		b.assignRoles()   // roles.go
		b.hirePerformer() // stage_show.go
		if err := b.addBusinessRoomFixtures(setup, clock); err != nil {
			return nil, err
		}
		if err := b.addNightRooms(); err != nil { // night_rooms.go
			return nil, err
		}
		if err := b.addStage(); err != nil { // stage_show.go
			return nil, err
		}
		b.nameDoors() // For their households (readable.go).
		if err := setup.addActionPhrases(b); err != nil {
			return nil, err
		}
		if err := b.applyPackLines(); err != nil { // Lines the packs bring (pack_lines.go).
			return nil, err
		}
		if err := b.applyPackVoice(); err != nil { // How the packs tell it (pack_voice.go).
			return nil, err
		}
		if err := b.pickSpeech(setup.Speech); err != nil { // speech_mods.go
			return nil, err
		}
		b.nameWorkplacePhone() // workplace_name.go

		// Older towns save no such thing (workplace_goods.go).

		if err := setup.addPlayerIdentity(b); err != nil {
			return nil, err
		}
		if err := setup.seedCastIdentity(b); err != nil {
			return nil, err
		}
		if err := setup.seedCastPronouns(b); err != nil {
			return nil, err
		}
		b.addValues()                          // After the families, whose households pass values on.
		b.addHistory()                         // After the values, which the past's lies weigh; before the goals, which the past may have met.
		if err := b.addMystery(); err != nil { // Drawing on the town's past (reread.go).
			return nil, err
		}

		if setup.FoodCatalog == nil {
			return nil, fmt.Errorf("missing town content catalog")
		}
		if err := b.addStreetFood(setup); err != nil {
			return nil, err
		}
		b.markFood() // eating.go

		b.addGoals() // After the families: someone with a partner doesn't hope to find one.
	}
	if err == nil && b != nil {
		b.Difficulty = difficulty
		b.giveEmotionalEndurance() // The player's level depends on the difficulty.
		b.giveStrength()
		b.giveWalking() // walking_level.go
		b.giveIntellect()
		b.giveCharm()
		b.giveCoordination()
		b.givePerception()
		b.giveSpare() // holdem.go
		b.giveMoney() // money.go
		if err := validRowdiness(setup.Rowdiness); err != nil {
			return nil, err
		}
		if b.brawls() {
			b.Rowdiness = setup.Rowdiness // brawl_town.go
		}
		b.giveFighting() // master.go
		if err := setup.applyPlayerRoleAbilities(b); err != nil {
			return nil, err
		}
		b.evenStarts()      // even_starts.go
		b.giveWeakEyes()    // spectacles.go
		b.startingTeeth()   // teeth.go
		b.startingClothes() // laundry.go
		b.addHome()         // Before the history: a basement's host knows the player.
		b.addCastHomes()    // After the player's home, whose host is one of the townsfolk (cast_homes.go).
		b.addGraveyard()    // At the far end of the street, after everyone's homes (graveyard.go).
		if err := b.addServices(setup); err != nil {
			return nil, err
		}
		setup.formCouncil(b)
		b.addHall(len(setup.Given)) // On the far row beside the graveyard, past the public places, or on a far row of its own (council.go).
		b.layTrail()                // Off the street's far end, once the street has its full length (trail.go).
		b.seatCouncil()             // Once everyone is known to their families.
		b.nameDoors()               // Once every home is there: a family name the street shares changes its doors' names (readable.go).
		if err := b.addHomeFurnishings(setup, clock); err != nil {
			return nil, err
		}
		if err := b.addTownsfolkFurnishings(setup, clock); err != nil {
			return nil, err
		}
		b.addFood() // food_eggs.go
		if err := b.addStreetFurniture(); err != nil {
			return nil, err
		}
		b.addConveniences()                             // toilet.go
		b.addScenery()                                  // scenery.go
		b.addComforts()                                 // Last, on the squares left over (room_comforts.go).
		if err := b.addSongs(setup.Songs); err != nil { // songs.go
			return nil, err
		}
		b.listJobs()
		if err := b.startJob(setup.StartingJob); err != nil {
			return nil, err
		}
		b.startAtHome() // town_ground.go
		b.startKnown()
		b.addQuests()
		b.addPurposes() // Once the past, the homes and every door are there (purposes.go).
	}
	if err == nil && b != nil {
		b.seedMoodThresholds()
		b.seedHobbies()
		b.addInstruments(setup.Songs) // playing_music.go
		b.addBands(setup.Songs)
		b.addBandstand() // bandstand.go
		b.seedTeachers() // teaching_places.go
		b.seedTrades()
		b.seedCrafts() // condition.go
		b.chooseGuide()
		b.stockSundries()         // shops.go
		b.stockMusic(setup.Songs) // music_shop.go
		if err := b.seedPets(); err != nil {
			return nil, err
		}
		if len(setup.Given) > 0 {
			err = b.addGiven(setup.Given) // given.go
		}
		if err == nil {
			b.seedGenitals() // After families and given people, so children are known (body.go).
		}
		b.formGangs() // brawl_gangs.go
		b.stockArms() // brawl_arms.go
		b.armGangs()
		b.seedCrooks() // brawl_pockets.go
		b.seedTrade()  // brawl_trade.go
	}
	if err == nil && !b.spreadCrowd() {
		return nil, fmt.Errorf("not enough room for the people here")
	}
	return b, err
}

func (setup TownSetup) generate(worldID string, clock *Timeline) (*Town, error) {
	if clock == nil {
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
	// One version number for a new town. Phone, mail, harvest, and the
	// other practice rules stay active because each check is >= its own version.
	b.ContentVersion = groupConversationVersion
	prefix := url.PathEscape(worldID) + "/"
	for _, post := range b.staffPosts() {
		if b.startsWithBaking(post.Role) {
			id := prefix + post.LocalID()
			baker := b.Entities[id]
			baker.MakingBouts = 1
			b.Entities[id] = baker
		}
	}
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
	*clock = staged
	return b, nil
}

// PositionOf follows the placement chain to its floor cell, checking each
// reference. The holder's position determines the position of its contents.
func (b *Town) PositionOf(id string) (CellPosition, error) {
	// Holders are followed at most once per thing in town; more steps than
	// that means a cycle. Most things are on the floor, so no map is needed.
	// Only the fields needed are read: copying a whole entity out of the map
	// for each step was a tenth of a big town's turn (test-speed.md).
	for steps := 0; ; steps++ {
		if _, ok := b.Entities[id]; !ok {
			return CellPosition{}, fmt.Errorf("unknown entity %q", id)
		}
		if steps > len(b.Entities) {
			return CellPosition{}, fmt.Errorf("placement cycle at %q", id)
		}
		p := b.Entities[id].Placement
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
		if kind := b.Entities[p.HolderID].Kind; kind != Container && kind != Actor {
			return CellPosition{}, fmt.Errorf("invalid holder %q for %q", p.HolderID, id)
		}
		id = p.HolderID
	}
}

// Validate checks space references and every entity's chain of parents.
func (b *Town) Validate() error {
	if err := b.validateLessons(); err != nil {
		return err
	}
	if err := b.Rules.validate(); err != nil {
		return err
	}
	if !b.validChainTurns() {
		return fmt.Errorf("invalid turn at a supply chain")
	}
	if !b.validRooms() {
		return fmt.Errorf("invalid extra room")
	}
	if !b.validExtras() {
		return fmt.Errorf("invalid shed, porch or wall")
	}
	if !b.validRuins() {
		return fmt.Errorf("invalid ruin")
	}
	if !b.validParts() {
		return fmt.Errorf("invalid damage to a building")
	}
	if b.Shadow != nil {
		if err := b.Shadow.validate(); err != nil {
			return err
		}
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	if err := b.validateGround(); err != nil {
		return err
	}
	if err := b.validFirstSeen(); err != nil { // first_sight.go
		return err
	}
	if b.InteriorID != prefix+"workplace-1" || b.InteriorKind == "" {
		return fmt.Errorf("invalid workplace identity")
	}
	if err := b.validYear(); err != nil {
		return err
	}
	if err := b.validHistory(); err != nil {
		return err
	}
	if err := b.validPets(); err != nil {
		return err
	}
	if err := b.validBugs(); err != nil { // bugs.go
		return err
	}
	if err := b.validStalls(); err != nil { // market_stall.go
		return err
	}
	if err := b.validShow(); err != nil { // allotment_show.go
		return err
	}
	if err := b.validCrops(); err != nil { // crops.go
		return err
	}
	if !b.validTrouble() { // trouble.go
		return fmt.Errorf("invalid trouble")
	}
	if !b.validSavings() { // bank.go
		return fmt.Errorf("invalid savings")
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
			if cell.SpaceID != b.StreetID {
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
	if err := b.validateTasks(); err != nil { // making.go
		return err
	}
	if err := b.validPlaceWork(); err != nil { // place_work.go
		return err
	}
	if err := b.validPlayerJob(); err != nil { // player_job.go
		return err
	}
	if err := b.validWorkplaceSupply(); err != nil { // supply_chains.go
		return err
	}
	if err := validStock(b.Stock); err != nil { // work_outcomes.go
		return err
	}
	if err := b.validTown(); err != nil {
		return err
	}
	if err := b.validStairs(); err != nil { // stairs.go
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
	if !b.validPassings() { // passing.go
		return fmt.Errorf("invalid death or funeral")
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
	if err := b.validPurposes(); err != nil { // purposes.go
		return err
	}
	if err := b.validQuests(); err != nil {
		return err
	}
	if err := b.validatePhrases(); err != nil {
		return err
	}
	if err := b.Self.validate(b.goalList()); err != nil {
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
	if err := b.validateGenitals(); err != nil {
		return err
	}
	if err := b.validateMoodLines(); err != nil {
		return err
	}
	if err := b.validatePlayerRoleAbilities(); err != nil {
		return err
	}

	if !b.isFloorCell(b.PrepCell) || b.PrepCell.FloorID != b.InteriorID { // On the workplace's own floor (workplace_floor.go).
		return fmt.Errorf("invalid prep bench cell")
	}

	if err := b.validRing(); err != nil {
		return err
	}
	if err := b.validGangs(); err != nil {
		return err
	}
	for id, e := range b.Entities {
		if e.RequestedItem != "" {
			return fmt.Errorf("unexpected supply order on %q", id)
		}
		localID, inWorld := strings.CutPrefix(id, prefix)
		if !inWorld || !validID(localID) {
			return fmt.Errorf("invalid entity ID %q for world %q", id, b.WorldID)
		}
		if id == b.FloorID || id == b.StreetID || id == b.InteriorID {
			return fmt.Errorf("entity ID %q is already used by a space", id)
		}
		if err := b.validBurglary(id, e); err != nil {
			return err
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
		if err := b.validLoss(id, e); err != nil {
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
		if err := b.validShiftTies(id, e); err != nil {
			return err
		}
		if err := b.validLunchOut(id, e); err != nil {
			return err
		}
		if err := validHaggled(b, id, e.Haggled); err != nil {
			return err
		}
		if err := validRows(b, id, e.Rows); err != nil {
			return err
		}
		if err := validSorryAgain(b, id, e.SorryAgain); err != nil {
			return err
		}
		if err := validOwing(b, id, e.Owing); err != nil {
			return err
		}
		if err := validHeldAnswer(b, id, e.HeldAnswer); err != nil {
			return err
		}
		if err := validToldName(b, id, e.ToldName); err != nil {
			return err
		}
		if err := validSeenChange(b, id, e.SeenChange); err != nil {
			return err
		}
		if err := validDishAsked(b, id, e.DishAsked); err != nil {
			return err
		}
		if err := validHeardWorry(b, id, e.HeardWorry); err != nil {
			return err
		}
		if err := validSwayed(id, e.Swayed); err != nil {
			return err
		}
		if err := validTalkLoop(b, id, e.Loop); err != nil {
			return err
		}
		if err := validThreadBack(b, id, e.ThreadBack); err != nil {
			return err
		}
		if err := validFollowUps(b, id, e.FollowUps); err != nil {
			return err
		}
		if err := validPromise(b, id, e.Promise); err != nil {
			return err
		}
		if err := validLiesHeard(b, id, e.LiesHeard); err != nil {
			return err
		}
		if err := validSecrets(b, id, e.Secrets); err != nil {
			return err
		}
		if err := validWarnings(b, id, e.Warnings); err != nil {
			return err
		}
		if err := validFreeLines(id, e); err != nil {
			return err
		}
		if !b.validDance(e) {
			return fmt.Errorf("invalid dances for %q", id)
		}
		if e.ClassDay < 0 || e.ClassDay > 0 && e.Kind != Actor {
			return fmt.Errorf("invalid class day for %q", id)
		}
		if e.IceDay < 0 || e.IceDay > 0 && e.Kind != Actor {
			return fmt.Errorf("invalid ice day for %q", id)
		}
		if err := b.validGlow(id, e); err != nil {
			return err
		}
		if e.FiresideDay < 0 || e.FiresideDay > 0 && e.Kind != Actor {
			return fmt.Errorf("invalid fireside day for %q", id)
		}
		if !b.validSkies(e) {
			return fmt.Errorf("invalid star-gazing for %q", id)
		}
		if !b.validRaces(e) {
			return fmt.Errorf("invalid races for %q", id)
		}
		if err := validActedOn(b, id, e); err != nil {
			return err
		}
		if err := validTalkThread(b, id, e.Thread); err != nil {
			return err
		}
		if err := b.validWildWatch(id, e); err != nil {
			return err
		}
		if err := b.validTalk(id, e); err != nil {
			return err
		}
		if err := b.validHeard(id, e); err != nil {
			return err
		}
		if e.SubtleDetail != "" && (e.Kind != Bench) {
			return fmt.Errorf("invalid smaller detail on %q", id)
		}
		if e.QuietSound != "" && (e.Kind != Bench) {
			return fmt.Errorf("invalid quiet sound on %q", id)
		}
		if err := b.validDayVoices(id, e); err != nil {
			return err
		}
		if e.PausedUntil != 0 && (e.PausedUntil < 0 || !b.isTownsfolk(id)) {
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
		if err := b.validHeartCall(id, e); err != nil { // heart_call.go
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
		if err := b.validSeen(id, e); err != nil { // seen_where.go
			return err
		}
		if err := b.validTogether(id, e); err != nil { // trust_earned.go
			return err
		}
		if err := b.validDayMark(id, e); err != nil { // practice_counts.go
			return err
		}
		if err := b.validFamished(id, e); err != nil { // famished.go
			return err
		}
		if err := b.validToilet(id, e); err != nil {
			return err
		}
		if err := b.validPlayDate(id, e); err != nil {
			return err
		}
		if err := b.validPlayWith(id, e); err != nil {
			return err
		}
		if err := b.validMusician(id, e); err != nil {
			return err
		}
		if err := b.validSongs(id, e); err != nil {
			return err
		}
		if err := b.validWashing(id, e); err != nil {
			return err
		}
		if err := b.validHunger(id, e); err != nil { // hunger.go
			return err
		}
		if err := b.validGarden(id, e); err != nil {
			return err
		}
		if err := b.validPlot(id, e); err != nil {
			return err
		}
		if err := b.validFood(id, e); err != nil { // eating.go
			return err
		}
		if err := b.validEgg(id, e); err != nil { // food_eggs.go
			return err
		}
		if err := b.validScenery(id, e); err != nil {
			return err
		}
		if err := b.validChanges(id, e); err != nil {
			return err
		}
		if _, err := b.PositionOf(id); err != nil && !e.Gone {
			return err
		}
		if e.Kind == Bench && (e.Portable || e.Placement.HolderID != "" || !b.validBenchPlacement(id, e)) {
			return fmt.Errorf("invalid bench %q", id)
		}
		if e.Kind == Telephone && (e.Portable || e.Placement.HolderID != "") {
			return fmt.Errorf("invalid telephone %q", id)
		}
		if e.Outgoing != 0 && (e.Kind != Actor || e.Outgoing < 1 || e.Outgoing > maxOutgoing) {
			return fmt.Errorf("invalid outgoing level for %q", id)
		}
		if (e.BusyWith != "" || e.BusyUntil != 0) && (e.Kind != Actor || !b.MinuteClock || b.ClockRules < longActionsOnTownTime ||
			b.longMinutes(e.BusyWith) == 0 || e.BusyUntil <= 0) {
			return fmt.Errorf("invalid long action for %q", id)
		}
		if e.Disconnected && e.Kind != Telephone {
			return fmt.Errorf("unexpected telephone state for %q", id)
		}
		if e.Kind == Planter {
			if e.Portable || e.Placement.HolderID != "" ||
				!b.inPlace(e.Placement.Cell, b.StreetID) {
				return fmt.Errorf("invalid outdoor planter %q", id)
			}

			for harvest := 1; harvest <= e.Growth.HarvestCount; harvest++ {
				item, exists := b.Entities[sprigID(id, harvest)]
				if !exists || item.Kind != Item || !item.Portable || item.Name != "mint sprig" {
					return fmt.Errorf("invalid harvested sprig %d for %q", harvest, id)
				}
			}

			if e.Growth.Harvested && e.Growth.HarvestCount == 0 {
				return fmt.Errorf("missing harvest count for %q", id)
			}
		} else if e.Growth != (plantGrowth{}) {
			return fmt.Errorf("unexpected plant growth for %q", id)
		}
		if e.ProvidesCover && (e.Kind != Container || e.Portable || e.Placement.HolderID != "") {
			return fmt.Errorf("invalid cover for %q", id)
		}
		if e.HiddenBehind != "" && (e.Kind != Actor || e.Seated || !b.canHideBehind(e, e.HiddenBehind)) {
			return fmt.Errorf("invalid hiding place for %q", id)
		}
		if e.DropSound != "" && (e.Kind != Item || !e.Portable || e.DropSound != Clatter) {
			return fmt.Errorf("invalid drop sound for %q", id)
		}
		if e.StealthPractice != (stealthPractice{}) && (e.Kind != Actor) {
			return fmt.Errorf("unexpected stealth practice for %q", id)
		}
		if e.Attention != "" && (e.Kind != Actor || e.Attention == id || b.Entities[e.Attention].Kind != Actor) {
			return fmt.Errorf("invalid attention for %q", id)
		}
		if e.Occupied && (e.Kind != Actor) {
			return fmt.Errorf("unexpected weight for %q", id)
		}
		if e.WeightTurns != 0 && (e.Kind != Actor || e.WeightTurns < 0 || e.WeightTurns > b.weightLength()) {
			return fmt.Errorf("invalid weight for %q", id)
		}
		if !b.validHeardComplaints(e) {
			return fmt.Errorf("invalid complaints heard for %q", id)
		}
		if !b.validAffection(id, e) {
			return fmt.Errorf("invalid affection for %q", id)
		}
		if !b.validWalk(id, e) {
			return fmt.Errorf("invalid walk for %q", id)
		}
		if err := b.validSocial(id, e); err != nil {
			return err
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
		if err := b.validEyes(id, e); err != nil {
			return err // spectacles.go
		}
		if err := b.validClothes(id, e); err != nil {
			return err // laundry.go
		}
		if err := b.validTeeth(id, e); err != nil {
			return err // teeth.go
		}
		if err := b.validCondition(id, e); err != nil {
			return err // condition.go
		}
		if err := b.validBreakages(id, e); err != nil {
			return err // broke_sorry.go
		}
		if err := b.validGathered(id, e); err != nil {
			return err // gathering.go
		}
		if err := b.validMade(id, e); err != nil {
			return err // crafting.go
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
		if err := b.validWalking(id, e); err != nil {
			return err
		}
		if err := b.validTraits(id, e); err != nil {
			return err
		}
		if err := b.validCloseBed(id, e); err != nil {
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
		if e.ReliefTurns != 0 && (e.Kind != Actor || e.ReliefTurns < 0 || e.ReliefTurns > b.reliefLength()) {
			return fmt.Errorf("invalid relief for %q", id)
		}
		if e.DrinkLoad < 0 || e.DrinkDay < 0 || e.HeavyDay < 0 || e.HangoverUntil < 0 || (e.DrinkLoad > 0 || e.DrinkDay > 0 || e.HeavyDay > 0 || e.HangoverUntil > 0) && e.Kind != Actor {
			return fmt.Errorf("invalid drink for %q", id)
		}
		if err := b.validatePractice(id, e); err != nil {
			return err
		}
		if err := b.validWorkTask(id, e); err != nil { // work.go
			return err
		}
		if err := b.validateMaking(id, e); err != nil {
			return err
		}
		hasProfile := b.staffRole(localID)
		if hasProfile {
			if e.Kind != Actor || e.RestInPlacePercent < 1 || e.RestInPlacePercent > 99 {
				return fmt.Errorf("invalid rest preference for %q", id)
			}
		} else if e.RestInPlacePercent != 0 || e.SeekingRestSpot {
			return fmt.Errorf("unexpected rest preference for %q", id)
		}
		if e.SeekingRestSpot && e.Fatigue != fatigueLimit {
			return fmt.Errorf("invalid break in progress for %q", id)
		}
		if (e.Fatigue != 0 || e.Seated) && (e.Kind != Actor) {
			return fmt.Errorf("unexpected rest state for %q", id)
		}
		if e.Fatigue < 0 || e.Fatigue > fatigueLimit || (e.Seated && (e.Fatigue != 0 || e.Strides != 0)) ||
			e.Strides < 0 || e.Strides >= b.stridesOf(e) || (e.Strides != 0 && (e.Kind != Actor || e.Fatigue == fatigueLimit)) {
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
	if err := b.validDominoes(); err != nil { // dominoes.go
		return err
	}
	if err := b.validBingo(); err != nil { // bingo.go
		return err
	}
	return nil
}
