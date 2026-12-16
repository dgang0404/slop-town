// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func hobbySight(who string) NotebookEntry {
	return NotebookEntry{Tick: 1, SourceSequence: 1, Subject: who, Action: hobbyAction("painting")}
}

func remember(b *Town, id string, entry NotebookEntry) {
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[id] = append(b.Notebooks[id], entry)
}

func TestAskOrInviteAfterPractice(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	neighbour := freeTownsperson(b)
	me := b.Entities[player]
	me.Hobbies = []Hobby{{Kind: "painting", Skill: 1}}
	b.Entities[player] = me
	them := b.Entities[neighbour]
	them.Hobbies = []Hobby{{Kind: "painting", Skill: 2}}
	b.Entities[neighbour] = them
	moveTo(b, neighbour, Placement{Cell: b.Entities[player].Placement.Cell})

	choices, err := c.DialogueChoices(player, neighbour)
	if err != nil || containsHobbyLine(choices) {
		t.Fatal("a hobby line before any sighting", choices, err)
	}
	remember(b, player, NotebookEntry{Tick: 1, SourceSequence: 1, Action: ActionListen, Sound: Music})
	choices, err = c.DialogueChoices(player, neighbour)
	if err != nil || containsHobbyLine(choices) {
		t.Fatal("heard music is not a person seen practising", choices, err)
	}
	remember(b, player, hobbySight(neighbour))
	choices, err = c.DialogueChoices(player, neighbour)
	if err != nil || !hasHobbyIntent(choices, hobbyAskIntent) || !hasHobbyIntent(choices, hobbyInviteIntent) {
		t.Fatal(choices, err)
	}
	ask := hobbyChoice(choices, hobbyAskIntent)
	r := c.Submit(player, spatialProposal(c, "ask-hobby", ActionSpeak, ActionArgs{Target: neighbour, Speech: ask.Line}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "I like it") {
		t.Fatal(r)
	}
	choices, err = c.DialogueChoices(player, neighbour)
	if err != nil || containsHobbyLine(choices) {
		t.Fatal("asked again the same day", choices, err)
	}

	c = townOf(t, 42, TownVillage, 0, nil)
	b = c.town
	neighbour = freeTownsperson(b)
	me = b.Entities[player]
	me.Hobbies = []Hobby{{Kind: "painting", Skill: 1}}
	b.Entities[player] = me
	them = b.Entities[neighbour]
	them.Hobbies = []Hobby{{Kind: "painting", Skill: 4, Sessions: 0}}
	them.Warm, them.Outgoing = 10, 10
	b.Entities[neighbour] = them
	moveTo(b, neighbour, Placement{Cell: b.Entities[player].Placement.Cell})
	remember(b, player, hobbySight(neighbour))
	if !b.acceptsHobby(neighbour, player, "painting") {
		t.Fatal("a warm neighbour should agree on this day")
	}
	choices, _ = c.DialogueChoices(player, neighbour)
	invite := hobbyChoice(choices, hobbyInviteIntent)
	r = c.Submit(player, spatialProposal(c, "invite-hobby", ActionSpeak, ActionArgs{Target: neighbour, Speech: invite.Line}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "I'll be here around") {
		t.Fatal(r)
	}
	if c.town.Entities[player].Share.Meet <= c.clock.Tick() || c.town.Entities[neighbour].Share.Kind != "painting" {
		t.Fatal(c.town.Entities[player].Share, c.town.Entities[neighbour].Share)
	}
}

func TestAHobbyMeetingCanBeMissed(t *testing.T) {
	t.Parallel()
	meet := func(playerComes, neighbourComes bool) (Result, *Town, string) {
		t.Helper()
		c := townOf(t, 42, TownVillage, 0, nil)
		b := c.town
		neighbour := freeTownsperson(b)
		home := b.homeOf(neighbour)
		if home == nil {
			t.Fatal("no home")
		}
		moveTo(b, neighbour, Placement{Cell: home.Entry})
		moveTo(b, player, Placement{Cell: home.Entry})
		for _, id := range []string{player, neighbour} {
			e := b.Entities[id]
			e.Hobbies = []Hobby{{Kind: "painting", Skill: 1}}
			b.Entities[id] = e
		}
		place := b.hobbyPlace(neighbour)
		at := c.clock.Tick() + 4
		b.setShare(player, HobbyShare{Who: neighbour, Kind: "painting", Place: place, Meet: at, Day: townDay(at), Coming: playerComes})
		b.setShare(neighbour, HobbyShare{Who: player, Kind: "painting", Place: place, Meet: at, Day: townDay(at), Coming: neighbourComes})
		if neighbourComes {
			e := b.Entities[neighbour]
			e.PausedUntil = at // Stay until the meeting, as an accepted invitation does.
			b.Entities[neighbour] = e
		}
		if !playerComes {
			moveTo(b, player, Placement{Cell: b.Entities[freeTownspeople(b)[1]].Placement.Cell})
		}
		var r Result
		for i := range 4 {
			r = c.Submit(player, spatialProposal(c, fmt.Sprint("meet-", i), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		return r, c.town, neighbour
	}
	r, b, neighbour := meet(true, true)
	if !strings.Contains(r.Message, "You practise painting with") || !strings.Contains(r.Message, b.Entities[neighbour].Name) {
		t.Fatal(r.Message)
	}
	if b.Entities[player].Hobbies[0].LastPractice == 0 || b.Entities[neighbour].Hobbies[0].LastPractice == 0 {
		t.Fatal("the session did not count", b.Entities[player].Hobbies, b.Entities[neighbour].Hobbies)
	}
	if b.Entities[player].Share.Meet != 0 {
		t.Fatal("meeting still open", b.Entities[player].Share)
	}

	r, b, neighbour = meet(true, false)
	if !strings.Contains(r.Message, "didn't come") || strings.Contains(r.Message, "You practise painting") {
		t.Fatal(r.Message)
	}
	if b.Entities[player].Hobbies[0].LastPractice != 0 {
		t.Fatal("a missed meeting counted as practice")
	}

	r, b, _ = meet(false, true)
	if strings.Contains(r.Message, "practise painting") || strings.Contains(r.Message, "didn't come") {
		t.Fatal("the player was told about a meeting they were not at", r.Message)
	}
}

func TestHobbyInvitationsFollowNature(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	id := freeTownsperson(b)
	countJoins := func(warm, outgoing int) int {
		n := 0
		for day := int64(1); day <= 40; day++ {
			b.now = tickAt(day, 15*60)
			e := b.Entities[id]
			e.Warm, e.Outgoing = warm, outgoing
			e.Hobbies = []Hobby{{Kind: "painting", Skill: 1}}
			b.Entities[id] = e
			if b.acceptsHobby(id, player, "painting") {
				n++
			}
		}
		return n
	}
	quiet, warm := countJoins(1, 1), countJoins(10, 10)
	if quiet == 0 || quiet == 40 || warm <= quiet {
		t.Fatal("joining", quiet, warm)
	}
	misses := func(careful int) int {
		n := 0
		e := b.Entities[id]
		e.Careful = careful
		b.Entities[id] = e
		for i := int64(1); i <= 40; i++ {
			if !b.hobbyComing(id, player, i*1000) {
				n++
			}
		}
		return n
	}
	careless, careful := misses(1), misses(10)
	if careless == 0 || careful >= careless || b.hobbyComing(player, id, 50) != true {
		t.Fatal("showing up", careless, careful, b.hobbyComing(player, id, 50))
	}

	delete(b.WorkJobs, b.role(id))
	moveTo(b, player, Placement{Cell: b.Entities[id].Placement.Cell})
	remember(b, id, hobbySight(player))
	spoken := func(curious int) int {
		e := b.Entities[id]
		e.Curious = curious
		e.Share = HobbyShare{}
		e.Hobbies = []Hobby{{Kind: "painting", Skill: 1}}
		b.Entities[id] = e
		n := 0
		for day := int64(1); day <= 40; day++ {
			key := "hobby-share/" + id
			minute := int64(14*60 + seededSample(b.Seed, key+"/when", uint64(day))%360)
			b.now = tickAt(day, minute)
			e = b.Entities[id]
			e.Share = HobbyShare{}
			b.Entities[id] = e
			if effect := b.hobbyShareTurn(id, b.now); effect.kind == "actors_conversed" {
				n++
			}
		}
		return n
	}
	shy, curious := spoken(1), spoken(10)
	if shy == 0 || curious <= shy || curious >= 40 {
		t.Fatal("speaking about a hobby", shy, curious)
	}
	effect := b.hobbyRemark(id, player, "painting", true)
	if effect.payload.Dialogue.Statement.Tone != "open" || !strings.Contains(effect.payload.Dialogue.Words, "practise painting") {
		t.Fatal(effect.payload.Dialogue)
	}
	heard := b.hobbyHeardLine(Event{ActorID: id, Payload: effect.payload})
	if !strings.Contains(heard, b.Entities[id].Name) || !strings.Contains(heard, "says") {
		t.Fatal(heard)
	}
}

func TestHobbyShareRestores(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	neighbour := freeTownsperson(b)
	b.setShare(player, HobbyShare{Who: neighbour, Kind: "painting", Place: b.hobbyPlace(neighbour), Meet: 40, Day: 1, Coming: true})
	saved, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(saved, "town", c.clock)
	if err != nil || restored.Entities[player].Share != b.Entities[player].Share {
		t.Fatal(err, restored)
	}
	// A town with no share still loads, and a bad kind does not.
	plain := c.town
	plain.setShare(player, HobbyShare{})
	if plain.Entities[player].Share != (HobbyShare{}) {
		t.Fatal(plain.Entities[player].Share)
	}
	saved, err = plain.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	bad := b.Entities[player]
	bad.Share = HobbyShare{Who: neighbour, Kind: "chess"}
	b.Entities[player] = bad
	saved, err = b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(saved, "town", c.clock); err == nil {
		t.Fatal("invalid hobby share loaded")
	}
}

func containsHobbyLine(choices []DialogueChoice) bool {
	return hasHobbyIntent(choices, hobbyAskIntent) || hasHobbyIntent(choices, hobbyInviteIntent)
}

func hasHobbyIntent(choices []DialogueChoice, intent string) bool {
	for _, c := range choices {
		if c.Line.Intent == intent {
			return true
		}
	}
	return false
}

func hobbyChoice(choices []DialogueChoice, intent string) DialogueChoice {
	for _, c := range choices {
		if c.Line.Intent == intent {
			return c
		}
	}
	return DialogueChoice{}
}
