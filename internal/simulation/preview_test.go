// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The preview tells the world first, then the town and its own story, some
// of its people and the player's own pull, with why nobody leaves after
// the town's beginnings (closed_in.go), in the narrator's words and with
// no numbers but the town's size and addresses. Small personal events stay
// in the town's past (owner request, 2 December 2026). Regenerating draws a
// fixed next seed.
func TestThePreview(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	lines := c.Preview()
	if !strings.HasPrefix(lines[0], "Present day. ") || !strings.Contains(lines[0], "village") || strings.Contains(lines[0], "{") {
		t.Fatal("the world doesn't come first:", lines[0])
	}
	if !strings.HasPrefix(lines[1], "A village of 10 people on ") || !strings.Contains(lines[1], "a police station") || !strings.Contains(lines[1], b.serviceName("hospital")) || !strings.Contains(lines[1], b.serviceName("job-centre")) || !strings.Contains(lines[1], b.Council.Hall) {
		t.Fatal(lines[1])
	}
	if !strings.HasPrefix(lines[2], b.StreetName()+" ") || lines[3] != b.closedInLine() || !strings.HasPrefix(lines[4], "The "+b.Workplace()+" has stood here for ") {
		t.Fatal("the town's own story, and why nobody leaves:", lines[2:5])
	}
	all := strings.Join(lines, "\n")
	for _, trivia := range []string{"isn't true", " helps ", "before the story"} {
		if strings.Contains(all, trivia) {
			t.Fatal("small personal events in the opening:", trivia)
		}
	}
	if len(lines) < 5+previewPeople+2 || len(lines) > 6+previewPeople+2 {
		t.Fatal(len(lines), lines)
	}
	if !strings.HasPrefix(lines[len(lines)-2], "You are ") {
		t.Fatal("missing player intro:", lines[len(lines)-2])
	}
	g, _ := b.hoping(player)
	arrived := "You've just arrived in town"
	if b.playerLocal() { // A local hasn't just arrived, and is known at work (local_test.go).
		arrived = "You've lived here a while"
	}
	if !strings.HasPrefix(lines[len(lines)-1], arrived) || !strings.HasSuffix(lines[len(lines)-1], g.Pull) {
		t.Fatal(lines[len(lines)-1])
	}
	for _, hidden := range []string{"trust", "affection", "goal", "value", "out of", "seed"} {
		if strings.Contains(strings.ToLower(all), hidden) {
			t.Fatal("the preview gives away", hidden)
		}
	}
	if NextSeed(42) == 42 || NextSeed(42) != NextSeed(42) || NextSeed(42) < 0 {
		t.Fatal(NextSeed(42))
	}
	if again := townWith(t, 42, TownVillage, 0, -1, nil); strings.Join(again.Preview(), "\n") != all {
		t.Fatal("the same seed previewed another town")
	}
}

// A pack's setting replaces the base game's, and a lasting tie told in the
// opening still holds: a quarrel still felt, or a marriage.
func TestASettingFromAPack(t *testing.T) {
	t.Parallel()
	content, err := ComposeContent([]Pack{{Ref: PackRef{ID: "folk", Version: 1}, Settings: &ListEdit[SettingLine]{Mode: "replace", Entries: []SettingLine{
		{"charms", settingWorld, "Present day, with a little folk magic. A {place} of charms.", nil, nil},
		{"well", settingOrigin, "{street} grew up around a wishing well.", nil, nil},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 42, TownVillage, 0, -1, content).town
	lines := b.preview()
	if lines[0] != "Present day, with a little folk magic. A village of charms." || lines[2] != b.StreetName()+" grew up around a wishing well." {
		t.Fatal(lines)
	}
	if _, err := ComposeContent([]Pack{{Ref: PackRef{ID: "bad", Version: 1}, Settings: &ListEdit[SettingLine]{Entries: []SettingLine{{"odd", "weather", "Rain.", nil, nil}}}}}); err == nil {
		t.Fatal("a setting line of no known kind was accepted")
	}
	ties := 0
	for seed := range int64(30) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		tie := b.lastingTie()
		if tie == "" {
			continue
		}
		ties++
		if !strings.Contains(tie, " married ") && !strings.Contains(tie, "haven't got on") {
			t.Fatal(seed, tie)
		}
	}
	if ties == 0 {
		t.Fatal("no town's opening tells anything lasting from its past")
	}
}
