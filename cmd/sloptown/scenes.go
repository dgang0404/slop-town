// SPDX-License-Identifier: GPL-3.0-or-later
package main

// setScenes changes how a private evening is told. The default cuts away.
// The words stay plain, and the command does nothing unless a pack has
// switched the theme on.
func (s townSession) setScenes(line string) string {
	town := sessionTown(s)
	if town == nil || !town.CloseCompanyOn() {
		return "There's nothing to change."
	}
	switch line {
	case "scenes full":
		town.ScenesFull = true
		return "Evenings are told in full."
	case "scenes cut":
		town.ScenesFull = false
		return "Evenings cut away."
	}
	if town.ScenesFull {
		return "Evenings are told in full. Type scenes cut to have them cut away."
	}
	return "Evenings cut away. Type scenes full to have them told in full."
}

// setBuildTalk is whether people bring building up with the player
// (simulation/building_talk.go).
func (s townSession) setBuildTalk(line string) string {
	town := sessionTown(s)
	if town == nil || !town.Builds() {
		return "Nobody builds in this town."
	}
	switch line {
	case "building talk off":
		town.SetBuildTalk(s.player, false)
	case "building talk on":
		town.SetBuildTalk(s.player, true)
	}
	if town.Entities[s.player].NoBuildTalk {
		return "People don't bring building up with you. They'll still answer if you ask. Type building talk on to hear about it."
	}
	return "People tell you what's going up and what's coming down. Type building talk off to hear less of it."
}
