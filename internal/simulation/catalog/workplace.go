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
	Kind     string
	Entrance string
	Staff    []StaffPost
}

// LocalID also accepts the job-keyed posts kept in earlier saves.
func (p StaffPost) LocalID() string {
	if p.PersonID != "" {
		return p.PersonID
	}
	return p.Role
}
