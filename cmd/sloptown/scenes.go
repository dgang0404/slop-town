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
