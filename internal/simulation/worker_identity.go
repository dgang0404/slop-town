// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strconv"
	"strings"
)

const workerIdentityVersion = 122

func workerNumber(local string) int {
	suffix, ok := strings.CutPrefix(local, "person-")
	n, err := strconv.Atoi(suffix)
	if !ok || err != nil || n < 1 || strconv.Itoa(n) != suffix {
		return 0
	}
	return n
}

// Some fixture activities still designate the first worker in a particular job.
func (b *Bakery) firstWorker(role string) string {
	for _, post := range b.staffPosts() {
		if post.Role == role {
			return url.PathEscape(b.WorldID) + "/" + post.LocalID()
		}
	}
	return ""
}

func (b *Bakery) firstBakingWorker() string {
	for _, post := range b.staffPosts() {
		id := url.PathEscape(b.WorldID) + "/" + post.LocalID()
		if b.isBaker(id) {
			return id
		}
	}
	return ""
}

func (b *Bakery) firstStreetWorker() string {
	for _, post := range b.staffPosts() {
		if post.Station == "street" {
			return url.PathEscape(b.WorldID) + "/" + post.LocalID()
		}
	}
	return ""
}

func (b *Bakery) isStaffMember(id string) bool {
	local, ok := strings.CutPrefix(id, url.PathEscape(b.WorldID)+"/")
	return ok && b.staffRole(local)
}
