// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strings"
)

// PerceptionKind identifies a place or sensation the character can perceive.
type PerceptionKind string

// The same initial perception aptitude applies to hearing and sight.
func perceptionAptitude(seed int64, actor string) int {
	return int(seededSample(seed, "aptitude/perception/"+actor, 0) % 21)
}

const (
	InWorkroom         PerceptionKind = "in_workroom"
	InApartment        PerceptionKind = "in_apartment"
	InVan              PerceptionKind = "in_van"
	InBasement         PerceptionKind = "in_basement"
	InHostedBasement   PerceptionKind = "in_hosted_basement"
	InPortersBasement  PerceptionKind = "in_porters_basement"
	InHouse            PerceptionKind = "in_house"
	InLivingRoom       PerceptionKind = "in_living_room"
	InBedroom          PerceptionKind = "in_bedroom"
	OnStreet           PerceptionKind = "on_street"
	InWorkplaceDoorway PerceptionKind = "in_bakery_doorway"
	InWorkplace        PerceptionKind = "in_bakery"
	SittingDown        PerceptionKind = "sitting_down"
	TiredLegs          PerceptionKind = "tired_legs"
	FeelingRelieved    PerceptionKind = "feeling_relieved"
	LingeringRelief    PerceptionKind = "lingering_relief"
	Footsteps          PerceptionKind = "footsteps"
	DoorCreak          PerceptionKind = "door_creak"
	Clatter            PerceptionKind = "clatter"
	Knock              PerceptionKind = "knock"
	DimLight           PerceptionKind = "dim_light"
	HadEnoughOfPeople  PerceptionKind = "had_enough_of_people"
	GoodSpirits        PerceptionKind = "good_spirits"
	FeelingLow         PerceptionKind = "feeling_low"
	Crouching          PerceptionKind = "crouching"
)

const crouchingBehind = "You are crouching behind the "

// Version 1 receipts save these exact sentences. Live scenes use the kinds
// directly, and old journals recover them from the observer's own receipt.
var receiptDescriptions = map[PerceptionKind]string{
	InWorkroom:         "You are in the bakery workroom.",
	InApartment:        "You are in your apartment.",
	InVan:              "You are in your van.",
	InBasement:         "You are in the basement under the bakery.",
	InHostedBasement:   "You are in the basement.",
	InPortersBasement:  "You are in the porter's basement.",
	InHouse:            "You are in your house.",
	InLivingRoom:       "You are in your living room.",
	InBedroom:          "You are in your bedroom.",
	OnStreet:           "You are on the street.",
	InWorkplaceDoorway: "You are in the bakery doorway.",
	InWorkplace:        "You are in the bakery.",
	SittingDown:        "You are sitting down.",
	TiredLegs:          "Your legs feel tired.",
	FeelingRelieved:    "You feel relieved.",
	LingeringRelief:    "A little of that relief lingers.",
	Footsteps:          "You hear footsteps.",
	DoorCreak:          "You hear a door creak.",
	Clatter:            "You hear a clatter.",
	Knock:              "You hear a knock.",
	Thud:               "You hear a heavy thud.",
	DimLight:           "The light is dim here.",
	GoodSpirits:        "You're in good spirits.",
	FeelingLow:         "You feel low.",
	HadEnoughOfPeople:  "You've had enough of people for now.",
	WantCompany:        "You'd like some company.",
	WantSolitude:       "You'd like some time to yourself.",
	WantAir:            "You feel cooped up.",
	WantFamily:         "You miss your family.",
	WantEase:           "You could do with a sit-down.",
	WantWork:           "You feel at a loose end.",
}

// Daylight enters this bakery through its street door. There is enough
// ambient light to see ordinary objects even with the door shut.
func (b *Town) dimAt(cell CellPosition) bool {
	if h := b.homeAt(cell); h != nil {
		return homeStyles[h.Kind].dim // Daylight doesn't reach a basement.
	}
	if b.businessAt(cell) != nil {
		return false
	}
	if b.ContentVersion < daylightContentVersion || b.cellAt(cell).SpaceID == b.StreetID {
		return false
	}
	door := b.Entities[url.PathEscape(b.WorldID)+"/door"]
	if b.visiblePlace(cell, door.Placement.Cell) == InWorkroom && !b.Entities[url.PathEscape(b.WorldID)+"/workroom-door"].Open {
		return true
	}
	return !door.Open && cell != door.Placement.Cell
}

func (b *Town) visiblePlace(cell, doorway CellPosition) PerceptionKind {
	if cell == doorway {
		return InWorkplaceDoorway
	}
	if b.atHome(cell) {
		return b.homePlace(cell)
	}
	if b.businessAt(cell) != nil {
		return InBusiness
	}
	if b.cellAt(cell).SpaceID == b.StreetID {
		return OnStreet
	}
	if b.cellAt(cell).SpaceID != b.InteriorID {
		return InWorkroom
	}
	return InWorkplace
}

func (k PerceptionKind) landmark() string {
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

func (k PerceptionKind) Description() string { return receiptDescriptions[k] }

func (b *Town) perceptionDescription(k PerceptionKind) string {
	if k == "" {
		return ""
	}
	id := "scene-" + strings.ReplaceAll(string(k), "_", "-")
	return b.phrase(id, receiptDescriptions[k])
}

func (b *Town) crouchingBehindPrefix() string {
	return b.phrase("scene-crouching-behind", crouchingBehind)
}

func soundPhraseDefault(k PerceptionKind) string {
	switch k {
	case Footsteps:
		return "footsteps"
	case DoorCreak:
		return "a door creak"
	case Clatter:
		return "a clatter"
	case Knock:
		return "a knock"
	case Thud:
		return "a heavy thud"
	default:
		return ""
	}
}

// SoundPhrase describes what can be reported from the listener's position.
func (k PerceptionKind) SoundPhrase() string {
	return soundPhraseDefault(k)
}

func (b *Town) soundPhrase(k PerceptionKind) string {
	ids := map[PerceptionKind]string{
		Footsteps:  "sound-footsteps",
		DoorCreak:  "sound-door-creak",
		Clatter:    "sound-clatter",
		Knock:      "sound-knock",
		Thud:       "sound-thud",
	}
	if id := ids[k]; id != "" {
		return b.phrase(id, soundPhraseDefault(k))
	}
	return soundPhraseDefault(k)
}

// JournalObservation preserves the observer's location or personal sensations,
// including any wording with no recognized perception kind.
type JournalObservation struct {
	Kind PerceptionKind
	Text string
}

func (o JournalObservation) SameAs(other JournalObservation) bool {
	if o.Kind != "" {
		return o.Kind == other.Kind
	}
	return o == other
}

func personalObservation(text string) JournalObservation {
	if strings.HasPrefix(text, crouchingBehind) {
		return JournalObservation{Kind: Crouching, Text: text}
	}
	for kind, description := range receiptDescriptions {
		if text == description {
			return JournalObservation{Kind: kind, Text: text}
		}
	}
	return JournalObservation{Text: text}
}
