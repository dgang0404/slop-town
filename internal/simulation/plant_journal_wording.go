// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const plantJournalWordingVersion = 184

var plantJournalPhraseIDs = []string{
	"journal-plant-new-leaves", "journal-plant-clipped-stems",
	"scene-location-at-landmark", "examine-landmark-suffix",
}

func (b *Town) journalPlantNewLeaves(name string) string {
	return b.fillPhrase("journal-plant-new-leaves", "You see new leaves on the "+name+".", map[string]string{"name": name})
}

func (b *Town) journalPlantClippedStems(name string) string {
	return b.fillPhrase("journal-plant-clipped-stems", "You see clipped stems on the "+name+".", map[string]string{"name": name})
}

func (b *Town) sceneLocationAtLandmark(location, landmark string) string {
	return b.fillPhrase("scene-location-at-landmark", location+" "+landmark, map[string]string{"location": location, "landmark": landmark})
}

func (b *Town) examineLandmarkSuffix(landmark string) string {
	return b.fillPhrase("examine-landmark-suffix", " "+landmark, map[string]string{"landmark": landmark})
}
