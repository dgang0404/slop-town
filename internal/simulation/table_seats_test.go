// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"testing"
)

// People at the second table show as sitting at the table; someone sitting
// elsewhere is just sitting.
func TestPeopleAtTheTableShowIt(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	clerk, guest := b.Entities[prefix+"clerk"], b.Entities[prefix+"guest"]
	if !clerk.Seated || !b.atTheTable(clerk) || !b.atTheTable(guest) {
		t.Fatal("the table's people aren't at the table")
	}
	if label, _, state := b.catalogEntityAppearance(clerk, true); label != "clerk sitting at the table" || state != "sitting at the table" {
		t.Fatal(label, state)
	}
	elsewhere := clerk
	elsewhere.Placement.Cell.X++
	if b.atTheTable(elsewhere) {
		t.Fatal("sitting elsewhere counted as at the table")
	}
	if _, _, state := b.catalogEntityAppearance(elsewhere, true); state != "sitting" {
		t.Fatal(state)
	}
	standing := clerk
	standing.Seated = false
	if b.atTheTable(standing) {
		t.Fatal("standing at the table counted as sitting at it")
	}
	b.ContentVersion = favourMemoryVersion
	if _, _, state := b.catalogEntityAppearance(clerk, true); state != "sitting" {
		t.Fatal("older town changed", state)
	}
}
