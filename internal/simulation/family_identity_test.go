// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestASentenceAboutAPartnerNamesThem(t *testing.T) {
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	var spouse, partner string
	for id, e := range b.Entities {
		// A workplace is known by the job, so the marriage is what a familiar
		// face is called only for someone without one.
		if e.Married && e.Partner != "" && b.workplaceOf(id) == nil && b.Entities[e.Partner].IdentityPhrase != "" {
			spouse, partner = id, e.Partner
			break
		}
	}
	if spouse == "" {
		t.Fatal("seed 42 has no married resident")
	}
	phrase := b.Entities[partner].IdentityPhrase
	role := b.knownRole(spouse)
	if !strings.Contains(role, "married to ") || !strings.Contains(role, b.theName(partner)+", "+phrase) {
		t.Fatal(role)
	}
	if !strings.Contains(b.Ties(spouse), b.theName(partner)+", "+phrase) {
		t.Fatal(b.Ties(spouse))
	}
	var previewed bool
	for _, line := range b.preview() {
		if strings.Contains(line, b.theName(partner)+", "+phrase) {
			previewed = true
		}
	}
	if !previewed {
		// The preview names only a few people. The role line is the same wording.
		if !strings.Contains(role, phrase) {
			t.Fatal(role)
		}
	}
	reply := b.memoryReply(spouse, KeptMemory{Kind: memoryWed, About: partner})
	if reply != "I keep thinking of the day I married "+b.namedAs(partner)+"." {
		t.Fatal(reply)
	}
	b.ContentVersion = castIdentityVersion
	if strings.Contains(b.knownRole(spouse), phrase) || strings.Contains(b.Ties(spouse), phrase) {
		t.Fatal("an older town named an identity", b.knownRole(spouse), b.Ties(spouse))
	}
}
