// SPDX-License-Identifier: GPL-3.0-or-later
// Package catalog describes content shared by offline storage and generation.
package catalog

// StaffPost is one job in the workplace's shift order.
type StaffPost struct {
	PersonID string `json:",omitempty"` // Local person ID assigned when the town is generated.
	Role     string
	Station  string
}

type Workplace struct {
	BusinessEntrance Duty
	Jobs             map[string]Job
	Kind             string
	Goods            string // What the bench turns out: “bread”, or “cake” at a confectionery.
	Entrance         string
	Staff            []StaffPost
	Hands            []HandRole // Roles a big town's workplace also hires hands for.
}

// HandRole is a role a big town's workplace hires hands for, besides its
// staff's own: how it's written, and where they work, "prep" by the bench or
// "front" by the door.
type HandRole struct {
	Job, Station string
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
}

// Ware is something a kind of street business sells (money step 2): its
// name, the range its price is drawn from, and whether it's to eat or drink.
type Ware struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Least, Most int64
	Food        bool `json:",omitempty"`
}
