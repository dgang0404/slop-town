// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Version 1 receipts save these exact sentences. Live scenes use scene-* catalog
// phrases on new sized towns; the map remains the fallback for practice towns and gates.
var receiptDescriptions = map[PerceptionKind]string{
	InApartment:        "You are in your apartment.",
	InVan:              "You are in your van.",
	InBasement:         "You are in the basement under the {workplace}.",
	InHostedBasement:   "You are in the basement.",
	InHouse:            "You are in your house.",
	InLivingRoom:       "You are in your living room.",
	InBedroom:          "You are in your bedroom.",
	OnStreet:           "You are on the street.",
	InWorkplaceDoorway: "You are in the {workplace} doorway.",
	InWorkplace:        "You are in the {workplace}.",
	SittingDown:        "You are sitting down.",
	TiredLegs:          "Your legs feel tired.",
	FeelingRelieved:    "You feel relieved.",
	LingeringRelief:    "A little of that relief lingers.",
	Music:              "You hear music.",
	Footsteps:          "You hear footsteps.",
	DoorCreak:          "You hear a door creak.",
	Clatter:            "You hear a clatter.",
	Knock:              "You hear a knock.",
	Thud:               "You hear a heavy thud.",
	ShoutForHelp:       "You hear someone shout for help.",
	Scuffle:            "You hear a scuffle.",
	DimLight:           "The light is dim here.",
	GoodSpirits:        "You're in good spirits.",
	FeelingLow:         "You feel low.",
	HadEnoughOfPeople:  "You've had enough of people for now.",
	WantCompany:        "You'd like some company.",
	WantSolitude:       "You'd like some time to yourself.",
	Hungry:             "You're hungry.",
	Irritable:          "You're irritable.",
	Groggy:             "You're groggy.",
	Exhausted:          "You're exhausted.",
	WantAir:            "You feel cooped up.",
	WantFamily:         "You miss your family.",
	WantEase:           "You could do with a sit-down.",
	WantWork:           "You feel at a loose end.",
}

func scenePhraseID(k PerceptionKind) string {
	return "scene-" + strings.ReplaceAll(string(k), "_", "-")
}

// SelfLine is how the character feels a state of their own (hungry, low,
// tired legs), in the town's words with its word slots filled; with no town,
// the plain line.
func (b *Town) SelfLine(k PerceptionKind) string {
	if b == nil {
		return k.Description()
	}
	return b.perceptionDescription(k)
}

func (b *Town) perceptionDescription(k PerceptionKind) string {
	if k == "" {
		return ""
	}
	id := scenePhraseID(k)
	return b.phrase(id, receiptDescriptions[k])
}
