// SPDX-License-Identifier: GPL-3.0-or-later
// Package catalog describes content shared by offline storage and generation.
package catalog

// StaffPost is one job in the workplace's shift order.
type StaffPost struct {
	Role    string
	Station string
}

type Workplace struct {
	Kind     string
	Entrance string
	Staff    []StaffPost
}
