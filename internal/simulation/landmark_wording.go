// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const landmarkWordingVersion = 185

var landmarkPhraseIDs = []string{
	"scene-landmark-in-workroom", "scene-landmark-in-apartment", "scene-landmark-in-van",
	"scene-landmark-in-basement", "scene-landmark-in-house", "scene-landmark-in-living-room",
	"scene-landmark-in-bedroom", "scene-landmark-on-street", "scene-landmark-in-bakery",
	"scene-landmark-in-bakery-doorway",
}

func landmarkPhraseID(k PerceptionKind) string {
	switch k {
	case InWorkroom:
		return "scene-landmark-in-workroom"
	case InApartment:
		return "scene-landmark-in-apartment"
	case InVan:
		return "scene-landmark-in-van"
	case InBasement, InPortersBasement, InHostedBasement:
		return "scene-landmark-in-basement"
	case InHouse:
		return "scene-landmark-in-house"
	case InLivingRoom:
		return "scene-landmark-in-living-room"
	case InBedroom:
		return "scene-landmark-in-bedroom"
	case OnStreet:
		return "scene-landmark-on-street"
	case InWorkplace:
		return "scene-landmark-in-bakery"
	case InWorkplaceDoorway:
		return "scene-landmark-in-bakery-doorway"
	default:
		return ""
	}
}

func (k PerceptionKind) landmarkFallback() string {
	switch k {
	case InWorkroom:
		return "inside the bakery workroom"
	case InApartment:
		return "in your apartment"
	case InVan:
		return "in your van"
	case InBasement, InPortersBasement, InHostedBasement:
		return "in the basement"
	case InHouse:
		return "in your house"
	case InLivingRoom:
		return "in your living room"
	case InBedroom:
		return "in your bedroom"
	case OnStreet:
		return "outside on the street"
	case InWorkplace:
		return "inside the bakery"
	case InWorkplaceDoorway:
		return "in the bakery doorway"
	}
	return ""
}

func (b *Town) landmarkPhrase(k PerceptionKind) string {
	id := landmarkPhraseID(k)
	if id == "" {
		return k.landmarkFallback()
	}
	return b.phrase(id, k.landmarkFallback())
}
