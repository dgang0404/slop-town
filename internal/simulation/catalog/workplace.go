// SPDX-License-Identifier: GPL-3.0-or-later
// Package catalog describes content shared by offline storage and generation.
package catalog

// StaffPost is one job in the workplace's shift order.
type StaffPost struct {
	PersonID string `json:",omitempty"` // Local person ID assigned when the town is generated.
	Role     string
	Station  string // "prep" by the bench or "front" by the door, as the hands.
}

type Workplace struct {
	BusinessEntrance Duty
	Jobs             map[string]Job
	Kind             string
	Goods            string               // What the bench turns out: “bread”, or “cake” at a confectionery.
	Tasks            map[string]TaskWords // Each task's words here, by its action: “make” is kneading at a workplace.
	Inputs           []SupplyInput        // What it takes in, and from which kind of place.
	Customers        []string             // The kinds of place that take what its bench makes.
	Stock            Stock                // What its supplies start with and are fetched in again.
	Entrance         string
	Staff            []StaffPost
	Hands            []HandRole // Roles a big town's workplace also hires hands for.
}

// TaskWords are one task's words at a workplace kind (full-town-cleanup.md,
// step 3, part 4, piece 3): its verb and the verb's forms, the thing worked,
// the two ways it turns out, and two ranges in minutes, the seed picking
// within each: how long a session takes, and how long before another one
// teaches anything.
type TaskWords struct {
	Verb, Doing, Done, Thing  string
	Rough, Good               string
	MinutesLeast, MinutesMost int64
	RestLeast, RestMost       int64
	Moments                   []Moment `json:",omitempty"` // Small choices in the work (work_choices.go).
	Sorting                   bool     `json:",omitempty"` // Whether the work is putting things in order.
}

// Moment is something that comes up in a task, two things to do about it, and
// how each turns out. What's said points to the better one.
type Moment struct {
	Said, Better, Worse   string
	BetterTold, WorseTold string
}

// SupplyInput is something a workplace takes in, and the kind of place on
// the street it comes from: a sack of flour from the chandler.
type SupplyInput struct {
	Supplier, Goods string
}

// Stock is a workplace kind's stock: its name, and ranges for how heavy it
// is and how many days of the bench's work it lasts, the seed picking
// within each for a town.
type Stock struct {
	Name                    string
	WeightLeast, WeightMost int
	DaysLeast, DaysMost     int
}

// HandRole is a role a big town's workplace hires hands for, besides its
// staff's own: how it's written, and where they work, "prep" by the bench or
// "front" by the door.
type HandRole struct {
	Job, Station string
	Duty         *Duty `json:",omitempty"` // Their task (full-town-cleanup.md, step 3, part 4, piece 6).
}

// LocalID also accepts the job-keyed posts kept in earlier saves.
func (p StaffPost) LocalID() string {
	if p.PersonID != "" {
		return p.PersonID
	}
	return p.Role
}

// Job describes a shift in minutes after midnight and the duties at its stations.
type Job struct {
	Experience  []string
	Start, End  int64
	Skill       string
	Prep, Front Duty
}

type Duty struct {
	Action, Equipment string
	Kind              string `json:",omitempty"` // One of the six kinds of work: making, carrying, serving, keeping, tending, watching.
	Practice          []string
}

// StreetBusiness is one catalog place a town can put on its street, and the
// job of whoever works there.
// LawOffice is a town's law: where its officers work, what they're called,
// and the number that rings there (version 262).
type LawOffice struct {
	ID, Name, Job, Number string
	Opens, Closes         int
}

type StreetBusiness struct {
	ID, Name, Job string
	Opens, Closes int
	Station       string      // What its station is for: "bench", "desk" or "chair" (job_duty.go), or "" for none.
	Work          []PlaceTask // The work done there, by action.
}

// PlaceTask is one task a kind of place has: its duty (where it's done, what
// kind of work, the stats it trains) and its words.
type PlaceTask struct {
	Duty  Duty      `json:"duty"`
	Words TaskWords `json:"words"`
	Roles []string  `json:"roles,omitempty"` // Who does it: "" for the keeper, else a role of the place.
}

// Ware is something a kind of street business sells (money step 2): its
// name, the range its price is drawn from, and whether it's to eat or drink.
type Ware struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Least, Most int64
	Food        bool `json:",omitempty"`
	Drink       bool `json:",omitempty"` // Food that's drunk.
	// What it's for, so townsfolk shop by need: staple, treat, gift, useful or
	// hobby (shop_needs.go); a hobby's ware names the hobby.
	Use   string `json:"use,omitempty"`
	Hobby string `json:"hobby,omitempty"`
}

// Setting is an era a town can be set in (docs/plans/workplaces-and-economy.md):
// present, historical or future, the kinds of place it has, in order, and what
// they're called there. An empty Name or Job keeps the street business's words.
type Setting struct {
	ID, Era, Name string
	// How long the town's oldest place has stood, in years: a seeded pick.
	OldestLeast, OldestMost int
	Places                  []SettingPlace
	Flavours                []Flavour  // What kind of town it can be within the setting.
	ClosedIn                []ClosedIn // Why nobody leaves: the reasons that fit the setting.
	// What a place's roles are called in the setting, by kind of place and
	// role, where it differs: a colony's nurses are med techs.
	Roles map[string]map[string]string
}

// Flavour is what kind of town it is within its setting, such as a harbour
// town: the places sure to be among the town's, in order.
type Flavour struct {
	ID, Name string
	Places   []string
}

// ClosedIn is why nobody leaves a town (docs/plans/procedural-towns.md):
// an island, a walled city. Edge is where its land stops: the shore, the
// wall. Large is for a reason that fits only a big town.
type ClosedIn struct {
	ID, Name, Edge string
	Large          bool
	Sites          []string `json:",omitempty"` // The kinds of place at its edge it allows: a wood, a quarry (trail_sites.go).
}

type SettingPlace struct {
	Kind, Name, Job string
}

// PlaceRole is one of the roles at a kind of place besides its keeper: a
// nurse at the surgery, say, and how many of them a large town's place has,
// least to most, as the seed picks.
type PlaceRole struct {
	Role        string `json:"role"`
	Least, Most int
}

// VeganFood is what food is called in a vegan-only town: vegan names by the
// usual name, the words of the tasks that change by place and action, and the
// kinds of place it doesn't have.
type VeganFood struct {
	Names    map[string]string
	Tasks    map[string]map[string]TaskWords
	NoPlaces []string
}
