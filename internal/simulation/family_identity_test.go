// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestASentenceAboutAPartnerNamesThem(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	var spouse, partner string
	for id, e := range b.Entities {
		// A workplace is known by the job, so the marriage is what a familiar
		// face is called only for someone without one.
		if e.Married && e.Partner != "" && b.workplaceOf(id) == nil && b.handOf(id) == nil && b.Entities[e.Partner].IdentityPhrase != "" {
			spouse, partner = id, e.Partner
			break
		}
	}
	if spouse == "" {
		t.Fatal("seed 42 has no married resident")
	}
	phrase := b.Entities[partner].IdentityPhrase
	role := b.tieRole(spouse)
	if role != "married to "+b.theName(partner) || b.workRole(spouse) != "" {
		t.Fatal(role)
	}
	if !strings.Contains(b.Ties(spouse), b.theName(partner)+", "+phrase) {
		t.Fatal(b.Ties(spouse)) // The Creep Sheet and the developers' listing say it.
	}
	for _, line := range b.preview() {
		if strings.Contains(line, b.theName(partner)+", "+phrase) {
			t.Fatal("the preview tells how someone identifies:", line)
		}
	}
	if reply := b.memoryReply(spouse, KeptMemory{Kind: memoryWed, About: partner}); reply != "I keep thinking of the day I married "+b.theName(partner)+"." {
		t.Fatal(reply)
	}

	// A glance says they're a familiar face; a closer look, who they're with.
	withTraits(b, spouse, func(e *SpatialEntity) { e.Placement, e.Asleep = b.Entities[player].Placement, false })
	withTraits(b, player, func(e *SpatialEntity) { e.Asleep = false })
	if !b.knewBefore(player, spouse) {
		withTraits(b, player, func(e *SpatialEntity) { e.KnownBefore = append(e.KnownBefore, spouse) })
	}
	scene, err := c.Scene(player)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(scene.Text, "married to ") || !strings.Contains(scene.Details[spouse].Recognition, "familiar face") {
		t.Fatal(scene.Text)
	}
	finding, _ := b.examination(scene.Observation, spouse)
	if !strings.Contains(finding, role) || strings.Contains(finding, phrase) {
		t.Fatal(finding)
	}
}
