// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

const playerIdentityVersion = 131

func (setup TownSetup) addPlayerIdentity(b *Town) error {
	if b.ContentVersion < playerIdentityVersion || b.Town == "" || setup.PlayerProfile == nil {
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

func (b *Town) drawPlayerName() (string, error) {
	given, family := b.givenNameList(), b.familyNameList()
	used := map[string]bool{}
	for _, e := range b.Entities {
		if e.IdentityName != "" {
			used[e.IdentityName] = true
		} else if e.Name != "" && e.Name != "player" {
			used[e.Name] = true
		}
	}
	for try := range uint64(firstNameTries + 16) {
		first := given[seededSample(b.Seed, "player/name/given", try)%uint64(len(given))]
		last := family[seededSample(b.Seed, "player/name/family", try)%uint64(len(family))]
		full := first.Name + " " + last.Name
		if !used[full] {
			return full, nil
		}
	}
	return "", fmt.Errorf("no unused name for the player in a town of %d", b.Population)
}

func (b *Town) playerIntroLine() string {
	if b.ContentVersion < playerIdentityVersion {
		return ""
	}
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
	if b.ContentVersion < playerIdentityVersion || actor != b.playerID() {
		return "", "", "", "", "", false
	}
	player := b.Entities[actor]
	if player.IdentityName == "" {
		return "", "", "", "", "", false
	}
	return player.IdentityName, player.PlayerRole, player.PronounSubject, player.PronounObject, player.PronounPossessive, true
}

func (b *Town) validatePlayerIdentity() error {
	if b.ContentVersion < playerIdentityVersion || b.Town == "" {
		return nil
	}
	player := b.Entities[b.playerID()]
	if player.IdentityName == "" || player.PlayerRole == "" || player.PronounSubject == "" || player.PronounObject == "" || player.PronounPossessive == "" {
		return fmt.Errorf("missing seeded player identity")
	}
	if b.ContentVersion >= roleLinkedVersion && player.PlayerRoleID == "" {
		return fmt.Errorf("missing seeded player role id")
	}
	if b.Phrases["player-intro"] == "" {
		return fmt.Errorf("missing player intro phrase")
	}
	return nil
}
