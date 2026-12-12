// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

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

func (k PerceptionKind) Description() string { return receiptDescriptions[k] }

func (b *Town) crouchingBehindPrefix() string {
	return b.phrase("scene-crouching-behind", crouchingBehind)
}

func soundPhraseDefault(k PerceptionKind) string {
	switch k {
	case Music:
		return "music"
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
	case ShoutForHelp:
		return "someone shout for help"
	case Scuffle:
		return "a scuffle"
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
		Music:        "sound-music",
		Footsteps:    "sound-footsteps",
		DoorCreak:    "sound-door-creak",
		Clatter:      "sound-clatter",
		Knock:        "sound-knock",
		Thud:         "sound-thud",
		ShoutForHelp: "sound-shout-for-help",
		Scuffle:      "sound-scuffle",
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
