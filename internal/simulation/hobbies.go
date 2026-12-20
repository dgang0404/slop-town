// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

type Hobby struct {
	Kind         string
	Skill        int
	Sessions     int   `json:",omitempty"`
	LastPractice int64 `json:",omitempty"`
}

var hobbyKinds = [...]string{"yo-yo", "music", "dancing", "whittling", "painting"}
var hobbyPhraseIDs = []string{"hobby-yo-yo", "hobby-music", "hobby-dancing", "hobby-whittling", "hobby-painting"}

// StartingHobbies uses the supplied person's nature and stable identity.
// It takes no draws from the town's running timeline.
func StartingHobbies(seed int64, id string, person SpatialEntity) []Hobby {
	count := 1 + int(seededSample(seed, "hobby-count/"+id, 0)%3)
	return hobbyCandidates(seed, id, person)[:count:count]
}

// hobbyCandidates is every hobby as this person would take it up, the one
// that draws them most first.
func hobbyCandidates(seed int64, id string, person SpatialEntity) []Hobby {
	type candidate struct {
		hobby    Hobby
		interest int
	}
	var candidates []candidate
	for _, kind := range hobbyKinds {
		var affinity int
		switch kind {
		case "yo-yo":
			affinity = person.Nerves
		case "music":
			affinity = person.Warm
		case "dancing":
			affinity = person.Outgoing
		case "whittling":
			affinity = person.Careful
		case "painting":
			affinity = person.Curious
		}
		key := "hobby/" + kind + "/" + id
		interest := int(seededSample(seed, key, 0)%16) + affinity
		skill := 1 + int(seededSample(seed, key, 1)%5) + affinity/2
		candidates = append(candidates, candidate{Hobby{Kind: kind, Skill: skill}, interest})
	}
	slices.SortStableFunc(candidates, func(a, b candidate) int { return b.interest - a.interest })
	hobbies := make([]Hobby, len(candidates))
	for i := range hobbies {
		hobbies[i] = candidates[i].hobby
	}
	return hobbies
}

func (b *Town) seedHobbies() {
	for id, e := range b.Entities {
		if e.Kind == Actor && len(e.Hobbies) == 0 {
			e.Hobbies = StartingHobbies(b.Seed, id, e)
			if asked := b.asked().Hobbies; len(asked) > 0 && id == b.playerID() { // self.go
				e.Hobbies = nil
				for _, h := range hobbyCandidates(b.Seed, id, e) {
					if slices.Contains(asked, h.Kind) {
						e.Hobbies = append(e.Hobbies, h)
					}
				}
			}
			b.Entities[id] = e
		}
	}
}

func (b *Town) validHobbies(id string, e SpatialEntity) error {
	if e.Kind == Actor {
		if len(e.Hobbies) > 3 { // None is allowed: a save from before hobbies, or someone given from outside.
			return fmt.Errorf("invalid hobby count for %q", id)
		}
	} else if len(e.Hobbies) != 0 {
		return fmt.Errorf("unexpected hobbies for %q", id)
	}
	for i, h := range e.Hobbies {
		if !slices.Contains(hobbyKinds[:], h.Kind) || h.Skill < 1 || h.Skill > 10 || h.Sessions < 0 || h.Sessions >= b.sessionsFor(h.Skill) || h.LastPractice < 0 {
			return fmt.Errorf("invalid hobby for %q", id)
		}
		for _, other := range e.Hobbies[:i] {
			if other.Kind == h.Kind {
				return fmt.Errorf("duplicate hobby for %q", id)
			}
		}
	}
	return nil
}
