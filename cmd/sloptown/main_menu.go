// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The main menu, for someone who has never played (owner's playtest,
// 19 December 2026: working a shift, talking to a table and playing cards were
// all possible and none could be found). Each entry is one plain thing to want,
// with a few words on what it is, on every level. Work and games are always
// there: when there is nothing to do here, they say how to get to it.

func explained(label, value, note string) menuChoice {
	return menuChoice{label: label + noteMark + note, value: value}
}

func opens(label, note string, items []menuChoice) menuChoice {
	return menuChoice{label: label + "…" + noteMark + note, items: items}
}

func offers(options []simulation.ActionOption, action simulation.ActionKind) bool {
	return slices.ContainsFunc(options, func(o simulation.ActionOption) bool { return o.Action == action })
}

func (s townSession) mainMenu(scene simulation.Scene, options []simulation.ActionOption, more []menuChoice) []menuChoice {
	town := sessionTown(s)
	kinds := actionKinds(options, scene)
	quick := func(c menuChoice) menuChoice { c.quick = true; return c }
	var out []menuChoice
	if fight := fightMenu(scene, town, options); len(fight) > 0 {
		out = append(out, quick(opens("Fight", "your blows and your guard: one a turn", fight))) // First, while one's on.
	}
	if items := actMenu(scene, town, options, ""); len(items) > 0 {
		near := opens("What's near me", "everything you can do with the people and things around you", items)
		near.act = true
		out = append(out, near)
	}
	out = append(out, talkMenu(options)...)
	out = append(out, quick(opens("Go somewhere", "places you know, home, outside, or one step at a time", goMenu(scene, town, options, kinds["going"]))),
		quick(opens("Work", "get to your job, do it, or see your hours", workMenu(scene, town, options, kinds["work"]))),
		quick(opens("Games and sport", "cards, board games and ball games", gamesMenu(options, kinds["games"]))),
		quick(opens("How to play", "new here? start with this", howToMenu())))
	look := []menuChoice{explained("look", "look", "describe where you are and who is here")}
	if s.narrator != nil && s.narrator.notices != nil {
		if len(s.narrator.notices.lists) > 0 {
			look = append(look, explained("Who you noticed last", "noticed", "everyone from your last walk or wait, by name"))
		}
	}
	out = append(out, opens("Look around", "where you are, and the town map", append(look, withoutNear(observationMenu(scene, options), out)...)))
	out = append(out, quick(selfMenu(scene, town, options)))
	out = append(out, songMenu(scene, town, s.stillSounding())...) // songs.go
	if plot, rest := plotMenu(kinds["your time"]); len(plot) > 0 {
		kinds["your time"] = rest
		out = append(out, quick(opens("Your plot", "sow, water, weed and pick what you grow here", plot)))
	}
	if len(kinds["your time"]) > 0 {
		out = append(out, opens("Spend some time", "practise a hobby, read, search, wait a moment", kinds["your time"]))
	}
	if len(kinds["other"]) > 0 {
		out = append(out, opens("Phone, post and hand over", "ring or write to someone, or move something you're holding", kinds["other"]))
	}
	out = append(out, s.personalMenu(scene, options)...)
	if saves := s.slotMenu(scene); len(saves) > 0 {
		out = append(out, opens("Saved games", "keep a copy of this game, or see the ones you have", saves))
	}
	if town != nil {
		if who := switchMenu(town.SwitchNames()); len(who) > 0 {
			out = append(out, opens("Play as somebody else", "be another person in this town; the one you were lives on", who))
		}
	}
	return append(out, opens("Notes and more", "what you've noted, the calendar, help, and leaving the game", more))
}

// fightMenu is everything that can be done in a fight, in one place, while the
// player is in one: blows at whoever they're fighting first, then the rest.
func fightMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) []menuChoice {
	if town == nil || !scene.InABrawl(town) {
		return nil
	}
	var theirs, others, rest []menuChoice
	for _, o := range options {
		line := sceneCommand(o, scene)
		c := menuChoice{label: noted(line, scene.WorkBench), value: line}
		switch o.Action {
		case simulation.ActionAttack, simulation.ActionCast:
			targets := scene.MatchingTargets(o.Args.Target)
			if len(targets) == 0 {
				continue
			}
			if town.Fighting(scene.ObserverID, targets[0].Ref) {
				theirs = append(theirs, c)
			} else {
				others = append(others, sureToAttack(c, targets[0].Name))
			}
		case simulation.ActionDefend, simulation.ActionReady, simulation.ActionGrab, simulation.ActionPower, simulation.ActionLand, simulation.ActionSwitch:
			theirs = append(theirs, c)
		case simulation.ActionShout, simulation.ActionGoOut, simulation.ActionGoHome:
			rest = append(rest, c)
		}
	}
	return slices.Concat(theirs, others, rest)
}

// plotMenu parts what can be done on a plot or a greenhouse bench from the other
// things to spend time on.
func plotMenu(items []menuChoice) (plot, rest []menuChoice) {
	for _, c := range items {
		if strings.HasPrefix(c.value, "plot ") {
			plot = append(plot, c)
		} else {
			rest = append(rest, c)
		}
	}
	return plot, rest
}

// selfMenu is looking after yourself: only what can be done here and now, as
// everywhere in the menu (owner, 24 December 2026: "the menu is for doing
// things"). Someone who needs a toilet or their bed and is somewhere else
// still sees what to do about it (owner's playtest, 19 December 2026): Go
// home, which says why.
func selfMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) menuChoice {
	about := "washing, food, rest and sleep"
	home := "for your own bed, a wash and the toilet"
	var items []menuChoice
	if town != nil {
		word, need, here := town.ToiletNow(scene)
		home = "for your own bed, a wash and the " + word
		switch {
		case need && here:
			about = "you need the " + word + ", and there's one here"
			toilet := explained("Go to the "+word, "go to the toilet", "you need to, and there's one here")
			toilet.of = word // Clicked on the map, it opens this.
			items = append(items, toilet)
		case need:
			about = "you need the " + word
			home = "you need the " + word + ", and there's one there; a pub, a café or work has one too"
		}
	}
	items = append(items, washMenu(scene, town)...)
	for _, o := range options {
		if o.Action == simulation.ActionEat {
			c := sceneCommand(o, scene)
			items = append(items, menuChoice{label: noted(c, scene.WorkBench), value: c})
		}
	}
	if offers(options, simulation.ActionRest) {
		items = append(items, explained("Rest", "rest", "sit down for a while"))
	}
	if offers(options, simulation.ActionSleep) {
		items = append(items, explained("Sleep", "sleep", sleepNote(options)), hoursOf("sleep", 5, 14))
	} else if offers(options, simulation.ActionGoHome) {
		items = append(items, explained("Go home", "go home", home))
	}
	if offers(options, simulation.ActionNap) {
		items = append(items, explained("Nap", "nap", "a short sleep"), hoursOf("nap", 1, 4))
	}
	for _, o := range options {
		if kind, ok := strings.CutPrefix(string(o.Action), "activity-"); ok && (kind == "hand" || kind == "fingers" || kind == "thigh" || kind == "toy") {
			c := sceneCommand(o, scene)
			items = append(items, menuChoice{label: noted(c, scene.WorkBench), value: c})
		}
	}
	self := opens("Look after yourself", about, items)
	self.of = "you"
	return self
}

// sleepNote says whose bed it is: at home there's no "go home" to offer.
func sleepNote(options []simulation.ActionOption) string {
	if offers(options, simulation.ActionGoHome) {
		return "eight hours, in a bed here"
	}
	return "eight hours, in your own bed"
}

// goMenu is where to go: work, home and places first, single steps folded away.
func goMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption, going []menuChoice) []menuChoice {
	var places, steps []menuChoice
	for _, c := range going {
		if slices.Contains([]string{"north", "south", "east", "west", "up", "down"}, strings.TrimPrefix(c.value, "go ")) {
			steps = append(steps, c)
		} else {
			places = append(places, c)
		}
	}
	if slices.ContainsFunc(places, func(c menuChoice) bool { return c.value == "go out" }) {
		// One way out (owner, 22 December 2026): from a shop or home, out to the street is going out.
		places = slices.DeleteFunc(places, func(c menuChoice) bool { return c.value == "go out to the street" })
	}
	places = slices.DeleteFunc(places, func(c menuChoice) bool { // Entering a place and going into it are one walk.
		into, enters := strings.CutPrefix(c.value, "enter ")
		return enters && slices.ContainsFunc(places, func(o menuChoice) bool { return o.value == "go into "+into })
	})
	if c, ok := toWork(scene, town, options); ok && c.value != "go out" {
		places = append([]menuChoice{c}, places...)
	}
	places = append(places, knownPlaces(scene, places)...)
	if m := scene.TownMap; m != nil && scene.FastTravel {
		for _, st := range m.Streets {
			for _, p := range st.Places {
				places = append(places, explained("Travel to "+p.Tag+" · "+p.Name+" · "+st.Name, "travel to "+p.Tag, "skip the walk, to a place you've been"))
			}
		}
	}
	if len(steps) > 0 {
		places = append(places, opens("One step", "north, south, east, west, or the stairs", steps))
	}
	return places // The how-to questions are under How to play, once (owner, 22 December 2026).
}

// withoutNear leaves Look closer out when What's near me is there, since it
// offers every person and thing up close already, so each is in the menu once
// (owner, 22 December 2026: "we are over loded with the same comands").
func withoutNear(items, before []menuChoice) []menuChoice {
	if !slices.ContainsFunc(before, func(c menuChoice) bool { return c.act }) {
		return items
	}
	return slices.DeleteFunc(slices.Clone(items), func(c menuChoice) bool { return strings.HasPrefix(c.label, "Look closer") })
}

// knownPlaces are the places the character has been, each a walk there in
// one command, so every place is a choice from the map (owner, 22 December
// 2026). Home and the place they're in are left out, home being its own choice.
func knownPlaces(scene simulation.Scene, have []menuChoice) []menuChoice {
	if scene.TownMap == nil {
		return nil
	}
	var out []menuChoice
	for _, st := range scene.TownMap.Streets {
		for _, p := range st.Places {
			if p.Here || strings.HasPrefix(p.Name, "home:") {
				continue
			}
			value := "go into " + p.Name
			if slices.ContainsFunc(have, func(c menuChoice) bool { return c.value == value }) {
				continue
			}
			out = append(out, explained("Go to "+p.Name, value, "walk there, on "+st.Name))
		}
	}
	return out
}

// toWork is how to get to the player's job from here, if they have one and
// aren't there.
func toWork(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) (menuChoice, bool) {
	if town == nil {
		return menuChoice{}, false
	}
	place, there := town.WorkPlace(scene)
	if place == "" || there {
		return menuChoice{}, false
	}
	if offers(options, simulation.ActionGoOut) && !offers(options, simulation.ActionGoHome) {
		return explained("Go outside", "go out", "the way to work, at "+place+", starts at your front door"), true
	}
	return explained("Go to work", "go to work", "walk to "+place+", where you work"), true
}

var workNotes = map[string]string{
	"easy":    "put in less effort: gentler on you, and more likely to go wrong",
	"hard":    "put in more effort: more likely to go well, and more tiring",
	"choices": "do it yourself: things come up in the work, and you say what to do",
	"sort":    "do it yourself as a small sorting game",
}

func workMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption, tasks []menuChoice) []menuChoice {
	items := slices.Clone(tasks)
	if town != nil && offers(options, simulation.ActionWork) {
		for _, way := range town.WorkWays(scene) {
			items = append(items, explained("work "+way, "work "+way, workNotes[way]))
		}
	}
	if c, ok := toWork(scene, town, options); ok {
		items = append(items, c)
	}
	return append(items, explained("My hours today", "shift", "when your shift starts and ends, and what there is to do on it"),
		explained("How my work plays", "job", "what your job's work is, and its game"))
}

func gamesMenu(options []simulation.ActionOption, games []menuChoice) []menuChoice {
	if len(games) == 0 {
		return []menuChoice{howTo("games")} // Never an empty list.
	}
	return slices.Clone(games) // The sports field is under Go somewhere, a place like any other.
}

// How to play, a subject at a time. Every answer says which button or command
// does it, and what has to be true first. It uses up no time.
var howToSubjects = []struct{ key, ask, note, answer string }{
	{"starting", "What should I do first?", "a first morning, step by step", `There is no right way to play, and nobody is waiting for you to finish anything. A good first morning:
  1. Choose Go somewhere, then Go outside.
  2. Choose Work, then My hours today, to see when you're due. Go to work walks you there.
  3. Until then, talk to people you pass, or go into a shop or a café and look around.
  4. If you get lost, Go home always walks you back.
Time passes when you do something. Reading this, the map or your hours uses none.`},
	{"getting around", "How do I get around?", "walking, doors and the map", `Choose Go somewhere for the places you can see or have been to. You walk there and open doors on the way.
You can't go into a place you haven't found yet. Walk along a street and its shops join the list as you see them.
The arrow keys, or north, south, east and west, take one step. On the map, so do W, A, S and D: hold one down to keep walking. Click anyone or anything there for what you can do with it.
From inside a building, go outside first.`},
	{"talking", "How do I talk to people, or a group?", "one person, a table, or just listening", `To talk to one person, stand beside them, choose Talk to, then their name. Further off, walk up to them first: What's near me, Further off.
To talk to a group, find two or more people sitting together. Try the table out on the street, where people sit for much of the day, and stand beside it. Inside a café, a tea room or a pub, being in the room is enough. "Everyone at the table" then comes first under Talk to.
Choose End the conversation, or type bye, to stop. Walking away stops it too.
Listen tells you what's in earshot.`},
	{"working", "How does work go?", "getting there, the tasks, and finding a job", `Choose Work, then My hours today, to see when and where you're due.
Go to work walks you there. Once you're inside, walk up to where the work is done, such as a counter or a bench: the task then comes first under Work.
Each go at it takes a little time. Keep going until your shift ends.
No job? Go into a place of work and choose Apply for work.`},
	{"looking after yourself", "Where do I eat, sleep and find a toilet?", "food, rest, sleep and the toilet", `Choose Look after yourself. It's always there, and says when you need the toilet.
The toilet: there's one at home and one at work, and one for customers in places where you can sit down to eat or drink, such as a pub, a café or a tea room. Big towns have public conveniences on the main street too. Go inside first, then choose it.
Washing: there's a washstand with a mirror wherever there's a toilet for you. Wash your hands before a meal if you like, have a bath or a shower at home, or look at yourself in the mirror.
Food: buy some in an open shop, or look in the pantry at home. Food you carry or can reach is then listed here. Eat once a day.
Sleep: go home, then choose Sleep. You walk to your bed yourself.
Rest: sit down where you are, when your legs are tired.`},
	{"games", "How do I find a game?", "what you need for cards, boards and ball games", `A game appears under Games and sport when you're in the right place with the right people.
Cards: stand beside a free table. Many shops have one, not only cafés and pubs. Euchre and bridge need three other people beside it who aren't working. Poker needs one, and money to stake.
Chess, draughts and dominoes: a free table, with someone sitting there for dominoes. Darts and skittles: the pub.
Bingo: one evening a week, at the pub if the town has one, otherwise at the street table.
Football, cricket and other ball games: the sports field, with people there who are free.
Try in the daytime for cards and boards: most people have gone home by evening. Three people free at one table is a lucky find, so poker is the easiest to start. Bingo is in the evening.`},
	{"going back", "How do I save, load, or undo something?", "saved copies, mornings to go back to, and opening your game again", `Your game saves itself as you play. You can leave at any time and lose nothing.
To open it again: start the game and pick it under Your games. "Go on with" carries on where you left off.
To undo something, on easy and medium, choose Saved games:
  1. The game keeps a copy each morning once you're up, and holds on to the last three. Choose "Go back to this morning", or type "go back to this morning" or "go back to yesterday morning".
  2. To choose the moment yourself, save a copy before you try something: "Save a new copy", or type "save as before-the-fight". Later choose "Continue before-the-fight", or type "load slot before-the-fight".
Going back to a morning never loses what you were playing: it's kept as a saved copy first, called before-going-back-1 and so on, and the last three of those stay.
A copy you load moves on as you play it. To keep that moment too, save another copy first. "load original" returns to your main game.
To see everything you can go back to, type "saves".
To delete a saved copy, choose "Delete a saved copy". It asks if you're sure, and then the copy is gone for good.
To delete a whole game, leave it and start again. Under Your games choose "Delete a game". It asks first, and you can bring back the last game you deleted until you delete another.
From hard up there are no take-backs: one save, and no going back.`},
}

func howTo(key string) menuChoice {
	for _, h := range howToSubjects {
		if h.key == key {
			return explained(h.ask, "how to play "+key, h.note)
		}
	}
	panic("no such subject: " + key)
}

func howToMenu() []menuChoice {
	var items []menuChoice
	for _, h := range howToSubjects {
		items = append(items, howTo(h.key))
	}
	return items
}

// gameNames are the games people ask how to play by name.
var gameNames = map[string]bool{"game": true, "a game": true, "cards": true, "euchre": true, "bridge": true, "poker": true, "chess": true, "draughts": true, "checkers": true,
	"dominoes": true, "darts": true, "skittles": true, "bingo": true, "football": true, "soccer": true, "cricket": true, "ball": true, "sport": true, "sports": true, "baseball": true}

// howToAnswer is what to print for “how to play games” and the like.
func howToAnswer(line string) (string, bool) {
	switch line {
	case "play", "play cards", "play a game", "play games", "play a game of cards", "play sport", "play sports":
		line = "how to play games" // Which one? A game named, such as “play chess”, starts (play.go).
	}
	switch line {
	case "undo", "load", "load game", "load a game", "load save", "save", "save game", "how do i save", "how do i load":
		line = "how to play going back"
	}
	rest, ok := strings.CutPrefix(line, "how to play")
	if !ok {
		return "", false
	}
	rest = strings.TrimSpace(rest)
	if gameNames[strings.TrimPrefix(rest, "a game of ")] {
		rest = "games" // “how to play cards”
	}
	var subjects []string
	for _, h := range howToSubjects {
		if h.key == rest {
			return h.ask + "\n" + h.answer, true
		}
		subjects = append(subjects, "  “how to play "+h.key+"”"+noteMark+h.note)
	}
	return "Choose one:\n" + strings.Join(subjects, "\n"), true
}

// switchMenu is the people the player could be instead, each asked about
// first (carry_on.go).
func switchMenu(names []string) []menuChoice {
	var out []menuChoice
	for _, name := range names {
		out = append(out, menuChoice{label: name + "…", sure: "Are you sure you want to be " + name + " from now on?", items: []menuChoice{
			explained("Yes, be "+name, "play as "+name, "their home, job, friends and memories; the one you were lives on"),
			explained("No, stay who I am", "about me", "nothing changes"),
		}})
	}
	if len(out) > 0 {
		out = append(out, menuChoice{label: "Somebody else…" + noteMark + "you type their name", value: "play as ", ask: "Their name"})
	}
	return out
}
