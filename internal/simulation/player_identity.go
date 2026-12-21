// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func (setup TownSetup) addPlayerIdentity(b *Town) error {
	if b.Town == "" || setup.PlayerProfile == nil {
		return nil
	}
	id := b.playerID()
	player := b.Entities[id]
	name, err := b.drawPlayerName()
	if err != nil {
		return err
	}
	profile, err := setup.PlayerProfile(func(role string) uint64 {
		return seededSample(b.Seed, "player/"+role, 0)
	})
	if err != nil {
		return err
	}
	if setup.Background != "" {
		i, roles := -1, []catalog.PlayerRole(nil)
		if setup.PlayerRoles != nil {
			if roles, err = setup.PlayerRoles(); err != nil {
				return err
			}
			i = slices.IndexFunc(roles, func(r catalog.PlayerRole) bool { return r.ID == setup.Background })
		}
		if i < 0 {
			return fmt.Errorf("there's no background %q", setup.Background)
		}
		profile.RoleID, profile.Role = roles[i].ID, roles[i].Label
	}
	if p, ok := givenPronouns[b.asked().Pronouns]; ok { // self.go
		profile.Subject, profile.Object, profile.Possessive = p[0], p[1], p[2]
	}
	if err := setup.addArrival(b); err != nil {
		return err
	}
	player.IdentityName = name
	player.PlayerRoleID = profile.RoleID
	player.PlayerRole = profile.Role
	player.PronounSubject = profile.Subject
	player.PronounObject = profile.Object
	player.PronounPossessive = profile.Possessive
	b.Entities[id] = player
	if body, err := setup.Phrases("player-intro"); err == nil {
		if b.Phrases == nil {
			b.Phrases = map[string]string{}
		}
		b.Phrases["player-intro"] = body
	}
	return nil
}

// Arrival is why the player is in town, chosen or drawn from the seed: what
// they know of it themselves, and what they say when they introduce
// themselves. It never decides who knows them, which the difficulty does.
type Arrival struct{ ID, Line, Told string }

func (setup TownSetup) addArrival(b *Town) error {
	if setup.PlayerReasons == nil {
		if setup.Reason != "" {
			return fmt.Errorf("there's no reason %q", setup.Reason)
		}
		return nil
	}
	reasons, err := setup.PlayerReasons()
	if err != nil {
		return err
	}
	if len(reasons) == 0 {
		return fmt.Errorf("no reasons to be in town")
	}
	i := int(seededSample(b.Seed, "player/reason", 0) % uint64(len(reasons)))
	if setup.Reason != "" {
		if i = slices.IndexFunc(reasons, func(r catalog.PlayerReason) bool { return r.ID == setup.Reason }); i < 0 {
			return fmt.Errorf("there's no reason %q", setup.Reason)
		}
	}
	slots, err := ReasonSlots(reasons[i], setup.Phrases, b.asked().ReasonWords, b.Seed) // reason_words.go
	if err != nil {
		return err
	}
	r := FillReason(reasons[i], slots)
	b.Arrival = &Arrival{ID: r.ID, Line: r.Line, Told: r.Told}
	return nil
}

func (b *Town) drawPlayerName() (string, error) {
	given, family := b.givenNameList(), b.familyNameList()
	used, usedFirst := map[string]bool{}, map[string]bool{}
	for _, e := range b.Entities {
		name := e.IdentityName
		if name == "" && e.Name != "player" {
			name = e.Name
		}
		if name == "" {
			continue
		}
		used[name] = true
		if first, _, ok := strings.Cut(name, " "); ok && e.Kind == Actor {
			usedFirst[first] = true
		}
	}
	if name := b.asked().Name; name != "" { // self.go
		if used[name] {
			return "", ErrNameTaken
		}
		return name, nil
	}
	for try := range uint64(firstNameTries + 16) {
		first := given[seededSample(b.Seed, "player/name/given", try)%uint64(len(given))]
		last := family[seededSample(b.Seed, "player/name/family", try)%uint64(len(family))]
		full := first.Name + " " + last.Name
		// A first name already in town is drawn again, as anyone's is,
		// unless the list runs short (town.go).
		if !used[full] && (!usedFirst[first.Name] || try >= firstNameTries) {
			return full, nil
		}
	}
	return "", fmt.Errorf("no unused name for the player in a town of %d", b.Population)
}

func (b *Town) playerIntroLine() string {
	player := b.Entities[b.playerID()]
	if player.IdentityName == "" || player.PlayerRole == "" {
		return ""
	}
	text := b.fillPhrase("player-intro", "You are {name}, a {role}.", map[string]string{
		"name": player.IdentityName,
		"role": player.PlayerRole,
	})
	if sentence := b.identitySentence(b.playerID()); sentence != "" {
		text = strings.TrimSpace(text) + " " + sentence
	}
	return strings.TrimSpace(text)
}

// PlayerIdentityOf returns the seeded person the player embodies, when saved.
func (b *Town) PlayerIdentityOf(actor string) (name, role, subject, object, possessive string, ok bool) {
	if actor != b.playerID() {
		return "", "", "", "", "", false
	}
	player := b.Entities[actor]
	if player.IdentityName == "" {
		return "", "", "", "", "", false
	}
	return player.IdentityName, player.PlayerRole, player.PronounSubject, player.PronounObject, player.PronounPossessive, true
}

func (b *Town) validatePlayerIdentity() error {
	if b.Town == "" {
		return nil
	}
	player := b.Entities[b.playerID()]
	if player.IdentityName == "" || player.PlayerRole == "" || player.PronounSubject == "" || player.PronounObject == "" || player.PronounPossessive == "" {
		return fmt.Errorf("missing seeded player identity")
	}
	if player.PlayerRoleID == "" {
		return fmt.Errorf("missing seeded player role id")
	}
	if b.Phrases["player-intro"] == "" {
		return fmt.Errorf("missing player intro phrase")
	}
	return nil
}
