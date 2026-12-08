// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestQuietTalkIsVersioned(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	if !b.HoldsSceneDuringTalk() {
		t.Fatal("a new town tells scene notes during talk")
	}
	b.ContentVersion = everydayVoiceVersion
	if b.HoldsSceneDuringTalk() {
		t.Fatal("an older town holds scene notes")
	}
}
