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

func pitchInChoice() menuChoice {
	return explained("Pitch in", "pitch in", "help the coworker who just asked")
}

func (s townSession) mainMenu(scene simulation.Scene, options []simulation.ActionOption, more []menuChoice) []menuChoice {
	town := sessionTown(s)
	kinds := actionKinds(options, scene)
	quick := func(c menuChoice) menuChoice { c.quick = true; return c }
	var out []menuChoice
	for _, o := range options {
		if o.Action == simulation.ActionCare && strings.HasSuffix(o.Args.Body, " to hospital") {
			out = append(out, quick(explained(o.Args.Body, sceneCommand(o, scene), "help them along, one step at a time")))
		}
	}
	if fight := fightMenu(scene, town, options); len(fight) > 0 {
		title, hint := "Fight", "respond, get help or get away"
		if scene.Down(town) {
			title, hint = "While you're down", "what you can do until you can get up"
		}
		out = append([]menuChoice{quick(opens(title, hint, fight))}, out...)
	}
	if offers(options, simulation.ActionLetIn) && town != nil {
		who := town.AtTheDoor(scene.ObserverID)
		out = append(out, quick(opens("Answer the door", who+" is waiting on the step", []menuChoice{
			explained("Let them in", "let them in", "they've come to see you"),
			explained("Leave it", "leave the door", "they'll go away, and might mind"),
		})))
	}
	joining := offers(options, simulation.ActionAskTable) && scene.HeardGroup(town)
	if items := actMenu(scene, town, options, ""); len(items) > 0 {
		near := opens("What's near me", "everything you can do with the people and things around you", items)
		near.act = true
		out = append(out, near)
	}
	if joining {
		out = append(out, quick(joinGroupChoice()))
	}
	if combat := combatMenu(scene, town, options); len(combat.items) > 0 {
		out = append(out, quick(combat))
	}
	pass := slices.DeleteFunc(kinds["your time"], func(c menuChoice) bool { return c.value == "let them in" || c.value == "leave the door" }) // First of all, above.
	take := func(wanted func(menuChoice) bool) (some []menuChoice) {
		some, pass = parted(pass, wanted)
		return some
	}
	is := func(words ...string) func(menuChoice) bool {
		return func(c menuChoice) bool { return slices.Contains(words, c.value) }
	}
	talk := talkMenu(options)
	if joining {
		talk[0].items[0] = joinGroupChoice()
	}
	// Keep conversations first. The emergency command is last.
	calls, other := parted(kinds["other"], func(c menuChoice) bool { return strings.HasPrefix(c.value, "call ") })
	letters, other := parted(other, func(c menuChoice) bool { return strings.HasPrefix(c.value, "write to ") })
	if len(calls) > 0 {
		talk[0].items = append(talk[0].items, opens("Make a call", "choose who to phone", calls))
	}
	mail := take(is("read letter"))
	if len(mail) > 0 {
		mail[0].label = "Read a letter" + noteMark + "open your next unread letter"
	}
	talk[0].items = append(talk[0].items, mail...)
	if len(letters) > 0 {
		talk[0].items = append(talk[0].items, opens("Write a letter", "choose who to write to", letters))
	}
	gifts, other := parted(other, func(c menuChoice) bool {
		return strings.HasPrefix(c.value, "give ") || strings.HasPrefix(c.value, "gift ")
	})
	if len(gifts) > 0 {
		talk[0].label = "People…" + noteMark + "talk or give someone something"
		talk[0].items = append(talk[0].items, opens("Give something", "choose what to give and to whom", gifts))
	}
	if len(calls)+len(letters)+len(mail) > 0 {
		talk[0].label = "People…" + noteMark + "nearby conversations, calls and letters"
	}
	talk[0].items = append(talk[0].items, take(is("shout for help"))...)
	senses := s.sensesMenu(scene, options, talk[1:], take)
	if joining { // Listen leaves Look around open.
		senses = append([]menuChoice{joinGroupChoice()}, senses...)
	}
	look := opens("Look around", "listen, examine something or look for signs of life", senses)
	hikes, going := parted(kinds["going"], is("hike"))
	boxing, going := parted(going, is("go to fight night"))
	larder, going := parted(going, is("go to my larder"))
	if s.web != nil {
		// The map toolbar already has a dedicated Go home button.
		going = slices.DeleteFunc(going, is("go home"))
	}
	places := goMenu(scene, town, options, going)
	if town != nil && !scene.InAFight(town) && !scene.Down(town) {
		if m := magicMenu(scene, town, options); len(m.items) > 0 {
			out = append([]menuChoice{quick(opens("Movement powers", "Fire for speed, Gas to fly, Electric to teleport", m.items))}, out...)
		}
	}
	if scene.TownMap != nil {
		places = append([]menuChoice{townMapMenu()}, places...)
	}
	work := workMenu(scene, town, options, kinds["work"])
	if town != nil && s.day != nil {
		if parts := town.WorkParts(scene); len(parts) > 0 {
			work = append([]menuChoice{s.shiftMenu(town, scene, parts)}, work...)
		}
	}
	job := opens("Work", "your shift, tasks and hours", work)
	atWork := offers(options, simulation.ActionWork)
	if town != nil {
		_, there := town.WorkPlace(scene)
		atWork = atWork || there
	}
	job.reminder = work[0].reminder
	if atWork {
		out = append(out, quick(job))
	} else {
		if job.reminder != "" {
			for i, c := range places {
				if strings.HasPrefix(c.label, "Go to work"+noteMark) || c.value == "go out" {
					c.reminder = job.reminder
					if c.value == "go out" {
						c.label = "Go outside for work" + noteMark + "step out to the street first"
					}
					out = append(out, quick(c))
					places = slices.Delete(places, i, i+1)
					break
				}
			}
		}
		places = append([]menuChoice{job}, places...)
	}
	out = append(out, talk[0], quick(opens("Go somewhere", "work, home and places you know", places)), quick(look))
	self := selfMenu(scene, town, options)
	for i := range larder {
		larder[i].label = "Go to the food cupboard" + noteMark + "walk over to your larder"
		larder[i].stay = true
	}
	self.items = append(larder, self.items...)
	self.items = append(self.items, take(is("wash my clothes"))...)
	take(func(c menuChoice) bool {
		return slices.ContainsFunc(self.items, func(o menuChoice) bool { return o.value == c.value })
	}) // There once is enough.
	wash, rest := parted(self.items, is("wash", "have a bath", "look at myself", "tidy my hair", "wash my clothes"))
	if len(wash) > 1 {
		urgent, other := parted(rest, is("go to the toilet"))
		self.items = append(append(urgent, opens("Wash and get ready", "washing, clothes and grooming", wash)), other...)
	}
	waits := take(is("wait"))
	free := []menuChoice{howTo("free time")}
	if town != nil && town.MagicInHand(scene) != "" {
		take(func(c menuChoice) bool {
			return strings.HasPrefix(c.value, "switch to ") || c.value == "land" || c.value == "power"
		})
	}
	if len(boxing) > 0 && town != nil {
		free = append(free, explained("Go to fight night", boxing[0].value, town.FightNight(scene)))
	}
	if ring := take(is("put my name down")); len(ring) > 0 {
		free = append(free, explained("Put my name down to box", ring[0].value, "ask for a bout tonight"))
	}
	build := take(func(c menuChoice) bool {
		verb, _, _ := strings.Cut(c.value, " ")
		return verb == "build" || strings.HasPrefix(c.value, "council plot ") ||
			c.value == "council plan" || strings.HasPrefix(c.value, "council plan ") || strings.HasPrefix(c.value, "council room")
	})
	if items := buildingMenu(scene, town, options, build); len(items) > 0 {
		free = append(free, opens("Building", "plots, plans and work on site", items))
	}
	sports := kinds["games"]
	if town.CombatSportAvailable() {
		sports = append([]menuChoice{combatSportMenu()}, sports...)
	}
	if len(sports) > 0 {
		free = append(free, opens("Games and sport", "games you can play or watch now", sports))
	}
	for _, hike := range hikes {
		hike.label = "Hike to the edge of town" + noteMark + "follow the trail on foot"
		free = append(free, hike)
	}
	sounding := town != nil && s.songs != nil && s.aloud() && s.songs.stillSounding(town.SongSource(scene))
	songs := songMenu(scene, town, options, sounding) // songs.go
	if len(songs) > 0 && s.web != nil && !s.aloud() {
		on := explained("Turn the sound on", "sound on", "it's off, so you'd only read about the music; the page plays it")
		on.of = songs[0].items[0].of // Clicked on the map, what plays it offers it too.
		songs[0].items = append(songs[0].items, on)
	}
	free = append(free, songs...)
	if plot := take(func(c menuChoice) bool { return strings.HasPrefix(c.value, "plot ") }); len(plot) > 0 {
		free = append(free, opens("Your plot", "sow, water, weed and pick what you grow here", plot))
	}
	if garden := take(func(c menuChoice) bool { return strings.HasPrefix(c.value, "garden ") }); len(garden) > 0 {
		free = append(free, opens("Gardening", "sow or tend your plants", garden))
	}
	if practice := take(func(c menuChoice) bool { return strings.HasPrefix(c.value, "practise ") }); len(practice) > 1 {
		free = append(free, opens("Practise a hobby", "choose what to work on", practice))
	} else {
		free = append(free, practice...)
	}
	// Keep a way back to an interruption in front of the everyday groups.
	var resume []menuChoice
	for _, c := range s.waitMenu(scene, options) {
		switch c.value {
		case "carry on", "keep waiting":
			resume = append(resume, quick(c))
		default:
			waits = append(waits, c)
		}
	}
	if s.day.paused() {
		resume = append(resume, quick(explained("Carry on with the day", "carry on with the day", "back to "+simulation.BlockWords(s.day.blocks[0]))))
	}
	if len(take(is("pitch in"))) > 0 {
		resume = append(resume, quick(pitchInChoice()))
	}
	out = append(resume, out...)
	if len(waits) > 0 {
		free = append([]menuChoice{opens("Wait or plan", "wait a while or plan the day", waits)}, free...)
	}
	out = append(out, quick(opens("Free time", "waiting, planning, hobbies, music and games", append(free, pass...))), quick(self))
	mine := s.personalMenu(scene, options)
	if len(other) > 0 {
		mine[0].items = append(mine[0].items, opens("Other actions", "more things you can do here", other))
	}
	dates, more := parted(more, is("calendar"))
	if len(dates) > 0 {
		dates[0].label = "Calendar" + noteMark + "check the date and coming events"
	}
	mine[0].items = append(mine[0].items, dates...)
	kept := []menuChoice{opens("How to play", "new here? start with this", howToMenu())}
	if saves := s.slotMenu(scene); len(saves) > 0 {
		kept = append(kept, opens("Saved games", "keep a copy of this game, or see the ones you have", saves))
	}
	if town != nil {
		if who := switchMenu(town.SwitchNames()); len(who) > 0 {
			kept = append(kept, opens("Play as somebody else", "be another person in this town; the one you were lives on", who))
		}
	}
	mine[0].items = append(mine[0].items, opens("Help, saves and notes", "how to play, saved games, notes and leaving", append(kept, more...)))
	out = append(out, quick(mine[0]))
	out = append(out, mine[1:]...)
	confirmTransfers(out)
	return out
}

// parted takes the wanted choices out of a list, and gives the rest too.
func parted(items []menuChoice, wanted func(menuChoice) bool) (some, rest []menuChoice) {
	for _, c := range items {
		if wanted(c) {
			some = append(some, c)
		} else {
			rest = append(rest, c)
		}
	}
	return some, rest
}

// sensesMenu is every way of finding out what's about, in one place (owner, 28
// December 2026: "all looking, listing, finding all needs to be together, like using
// your senses is the category and you pick from there"). Any other sense goes here.
func (s townSession) sensesMenu(scene simulation.Scene, options []simulation.ActionOption, listen []menuChoice, take func(func(menuChoice) bool) []menuChoice) []menuChoice {
	items := append([]menuChoice{explained("Look here", "look", "describe where you are and who is here")}, listen...)
	for _, value := range []string{"search", "look for bugs", "look for wildlife"} {
		items = append(items, take(func(c menuChoice) bool { return c.value == value })...)
	}
	// Keep looking without starting again at the top. The page has
	// specific searches, while the terminal also keeps the broad command.
	for i := range items {
		items[i].terminalOnly = items[i].value == "search"
		items[i].stay = true
	}
	items = append(items, lookCloser(scene, options)...)
	if s.narrator != nil && s.narrator.notices != nil && len(s.narrator.notices.lists) > 0 {
		items = append(items, explained("Who you noticed last", "noticed", "everyone from your last walk or wait, by name"))
	}
	return items
}

// Keep bystanders in their own menus, where starting a fight asks first.
func fightMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) []menuChoice {
	if town == nil || (!scene.Down(town) && !scene.InAFight(town)) {
		return nil
	}
	var blows, defence, help []menuChoice
	choice := func(o simulation.ActionOption) menuChoice {
		line := sceneCommand(o, scene)
		if o.Action == simulation.ActionAttack && o.Args.Body == "" {
			return explained(line, line, "try to land a blow")
		}
		if o.Action == simulation.ActionRest {
			return explained(line, line, "catch your breath where you are")
		}
		return menuChoice{label: noted(line, scene.WorkBench), value: line}
	}
	for _, o := range options {
		switch o.Action {
		case simulation.ActionCare:
			if strings.HasSuffix(o.Args.Body, " to hospital") {
				help = append(help, explained(o.Args.Body, sceneCommand(o, scene), "help them along, one step at a time"))
			}
		case simulation.ActionAttack, simulation.ActionCast:
			targets := scene.MatchingTargets(o.Args.Target)
			if len(targets) == 1 && scene.Fighting(town, targets[0].Ref) {
				hit := choice(o)
				if where := fightPosition(scene.Self.Cell, scene.Details[targets[0].Ref].Cell); where != "" {
					hit.label = strings.SplitN(hit.label, noteMark, 2)[0] + noteMark + where
				}
				blows = append(blows, hit)
			}
		case simulation.ActionMove, simulation.ActionHide:
			defence = append(defence, choice(o))
		case simulation.ActionDefend, simulation.ActionReady, simulation.ActionGrab:
			defence = append(defence, choice(o))
		case simulation.ActionShout, simulation.ActionGoOut, simulation.ActionGoHome, simulation.ActionGiveIn:
			help = append(help, choice(o))
		case simulation.ActionWait, simulation.ActionListen, simulation.ActionRest:
			if scene.Down(town) {
				help = append(help, choice(o))
			}
		}
	}
	if !scene.Down(town) {
		if magic := magicMenu(scene, town, options); len(magic.items) > 0 {
			defence = append(defence, magic)
		}
	}
	return slices.Concat(blows, defence, help)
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
	if town != nil && offers(options, simulation.ActionOpen) {
		if name := town.VisibleLarder(scene.Observation); name != "" {
			for _, o := range options {
				if o.Action == simulation.ActionOpen && o.Args.Target == name {
					line := sceneCommand(o, scene)
					items = append(items, menuChoice{label: noted(line, scene.WorkBench), value: line, stay: true})
					break
				}
			}
		}
	}
	for _, o := range options {
		if o.Action == simulation.ActionEat {
			c := sceneCommand(o, scene)
			items = append(items, menuChoice{label: noted(c, scene.WorkBench), value: c})
		}
	}
	if offers(options, simulation.ActionRest) {
		items = append(items, explained("Rest", "rest", "sit down for a while"))
	}
	// Keep bedtime and a short nap one press away.
	var lengths []menuChoice
	if offers(options, simulation.ActionSleep) {
		items = append(items, explained("Sleep", "sleep", sleepNote(options)))
		lengths = append(lengths, hoursOf("sleep", 5, 14).items...)
	} else if offers(options, simulation.ActionGoHome) {
		items = append(items, explained("Go home", "go home", home))
	}
	if offers(options, simulation.ActionNap) {
		items = append(items, explained("Nap", "nap", "a short sleep"))
		lengths = append(hoursOf("nap", 1, 4).items, lengths...)
	}
	if len(lengths) > 0 {
		items = append(items, opens("Choose how long to sleep", "pick a nap or a longer sleep by the hour", lengths))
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
			if town != nil && town.NeedsExcuse(scene.ObserverID, simulation.Direction(strings.TrimPrefix(c.value, "go "))) {
				c.label = "Excuse me — " + c.label
				places = append(places, c)
				continue
			}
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
		name, _ := town.WorkPlace(scene)
		// Keep the door's actual command under the work label. The map
		// can then follow the walk and stop it at the same places.
		if i := slices.IndexFunc(places, func(item menuChoice) bool {
			return item.value == "enter "+name || item.value == "go into "+name
		}); i >= 0 {
			c.value = places[i].value
			places = slices.Delete(places, i, i+1)
		}
		places = append([]menuChoice{c}, places...)
	}
	known := knownPlaces(scene, places)
	if town != nil && len(places) > 0 && places[0].value == "go to work" {
		name, _ := town.WorkPlace(scene)
		known = slices.DeleteFunc(known, func(item menuChoice) bool { return item.value == "go into "+name })
	}
	if len(known) > foldAfter {
		known = []menuChoice{opens("Walk to a familiar place", "places you have visited, by street", known)}
	}
	places = append(places, known...)
	if m := scene.TownMap; m != nil && scene.FastTravel {
		var travel []menuChoice
		for _, st := range m.Streets {
			for _, p := range st.Places {
				if p.Here || p.Ref == "home" || strings.HasPrefix(p.Name, "home:") {
					continue
				}
				travel = append(travel, explained("Travel to "+p.Tag+" · "+p.Name+" · "+st.Name, "travel to "+p.Tag, "skip the walk, to a place you've been"))
			}
		}
		if len(travel) > 1 {
			travel = []menuChoice{opens("Fast travel", "skip the walk to a place you know", travel)}
		}
		places = append(places, travel...)
	}
	if len(steps) > 0 {
		places = append(places, opens("One step", "north, south, east, west, or the stairs", steps))
	}
	return places // The how-to questions are under How to play, once (owner, 22 December 2026).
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
			if p.Here || p.Ref == "home" || strings.HasPrefix(p.Name, "home:") {
				continue
			}
			value := "go into " + p.Name
			if slices.ContainsFunc(have, func(c menuChoice) bool { return c.value == value || c.value == "enter "+p.Name }) {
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

	if town != nil {
		if off := timeOffMenu(town, scene); len(off) > 0 {
			items = append(items, opens("Time off", "paid days off: how many you have left, and when", off))
		}
	}
	if trade := tradesMenu(scene, town, options); len(trade) > 0 {
		items = append(items, opens("Trade shifts", "have somebody work yours, or work theirs", trade)) // shift_trade.go
	}
	return append(items, explained("My hours today", "shift", "when your shift starts and ends, and what there is to do on it"),
		explained("How my work plays", "job", "what your job's work is, and its game"))
}

// How to play, a subject at a time. Every answer says which button or command
// does it, and what has to be true first. It uses up no time.
var howToSubjects = []struct{ key, ask, note, answer string }{
	{"starting", "What should I do first?", "a first morning, step by step", `There is no right way to play, and nobody is waiting for you to finish anything. A good first morning:
  1. Choose Go somewhere, then Go outside.
  2. Choose Work (under Go somewhere when away), then My hours today, to see when you're due. Go to work walks you there.
  3. Until then, talk to people you pass, or go into a shop or a café and look around.
  4. If you get lost, Go home always walks you back.
Time passes when you do something. Reading this, the map or your hours uses none.`},
	{"getting around", "How do I get around?", "walking, doors and the map", `Choose Go somewhere for the places you can see or have been to. You walk there and open doors on the way.
You can't go into a place you haven't found yet. Walk along a street and its shops join the list as you see them.
The arrow keys, or north, south, east and west, take one step. On the map, so do W, A, S and D: hold one down to keep walking. Click anyone or anything there for what you can do with it.
From inside a building, go outside first.`},
	{"talking", "How do I talk to people, or a group?", "one person, a group, or just listening", `To talk to one person, stand beside them, choose People, then their name. Further off, walk up to them first: What's near me, Further off.
When two or more people are on your square or a neighbouring square, choose People or What's near me, then Talk to the group. You can also click the group on the map.
Listen for voices as people speak. When you hear a group question, choose Join the group before taking another turn, or type “talk to the group”. Depending on how you feel, you may wait for a gap or interrupt someone you just heard. You can still choose one person by name.
Choose End the conversation, or type bye, to stop. Walking away stops it too.
Listen tells you what's in earshot.`},
	{"free time", "Things to try", "dates, activities and packs in this town", `For a date, choose People and talk to someone you like when you're both free after work or on a day off. Look for an invitation in the conversation. Either of you can ask or say no.
For a game, choose Free time, then Games and sport. For something nearby, select a person or place on the map.
Choose packs when starting a new town. Loading a save keeps its original selection.`},
	{"working", "How does work go?", "getting there, the tasks, and finding a job", `Choose Work (under Go somewhere when away), then My hours today, to see when and where you're due.
Choose Plan my shift to set the pace of each block. Auto shows the pace your character will use if you leave a block alone. Start my shift takes you there and works through the blocks. Type “plan effort 2 hard” to work harder in the second block, then “plan work” to start.
Take it easy saves energy. Work hard improves your chances of good work and tires you sooner. Press a key to step in, then use “carry on” to resume.
No job? Go into a place of work and choose Apply for work.`},
	{"looking after yourself", "Where do I eat, sleep and find a toilet?", "food, rest, sleep and the toilet", `Choose Look after yourself. It's always there, and says when you need the toilet.
The toilet: there's one at home and one at work, and one for customers in places where you can sit down to eat or drink, such as a pub, a café or a tea room. Big towns have public conveniences on the main street too. Go inside first, then choose it.
Washing: there's a washstand with a mirror wherever there's a toilet for you. Wash your hands before a meal if you like, have a bath or a shower at home, or look at yourself in the mirror.
Food: buy some in an open shop, or look in the pantry at home. Food you carry or can reach is then listed here. Eat once a day.
Sleep: go home, then choose Sleep. You walk to your bed yourself.
Rest: sit down where you are, when your legs are tired.`},
	{"games", "How do I find a game?", "what you need for cards, boards and ball games", `A game appears under Free time, Games and sport, when you're in the right place with the right people.
Cards: stand beside a free table. Many shops have one, not only cafés and pubs. Euchre and bridge need three other people beside it who aren't working. Poker needs one, and money to stake.
Chess, draughts and dominoes: a free table, with someone sitting there for dominoes. Darts and skittles: the pub.
Bingo: one evening a week, at the pub if the town has one, otherwise at the street table.
Football, cricket and other ball games: the sports field, with people there who are free.
Try in the daytime for cards and boards: most people have gone home by evening. Three people free at one table is a lucky find, so poker is the easiest to start. Bingo is in the evening.`},
	{"going back", "How do I save, load, or undo something?", "saved copies, mornings to go back to, and opening your game again", `Your game saves itself as you play. You can leave at any time and lose nothing.
To open it again: start the game and pick it under Your games. "Go on with" carries on where you left off.
To undo something, on easy and medium, choose My things, then Help, saves and notes, then Saved games:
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

// Use the save's selection. An installed pack need not be active here.
func packSummary(town *simulation.Town) string {
	suffix := ""
	if town != nil && town.NoFights {
		suffix = " Fighting is off in this town."
	}
	if town == nil || town.Content == nil || len(town.Content.Packs) == 0 {
		return "This town uses the base game alone." + suffix
	}
	var ids []string
	for _, p := range town.Content.Packs {
		ids = append(ids, p.ID)
	}
	return "Packs in this town: " + packList(ids) + "." + suffix
}

func townActivities(town *simulation.Town) string {
	lines := []string{packSummary(town)}
	if town == nil || town.Content == nil {
		return lines[0]
	}
	var ids []string
	for _, p := range town.Content.Packs {
		ids = append(ids, p.ID)
	}
	if town.Builds() && town.Council != nil {
		lines = append(lines, "Building — Choose Free time, then Building for the "+town.Council.Hall+" and its hours. Visit while it’s open to ask for a plot. Check Building again for the meeting date or your plans. Once approved, go to your plot in daylight and build with the supplies delivered there.")
	}
	if !town.NoFights && slices.Contains(town.Content.Themes, simulation.ThemeBrawl) {
		lines = append(lines, "Combat sports — Choose Free time → Games and sport → Combat sports to practise anywhere.", "Boxing — Listen for word of fight night. Choose Free time → Go to fight night after the announcement. At the ring choose Put my name down to box. An opponent must be free. Boxing is fists only. During a bout, choose Fight.")
	}
	if slices.Contains(ids, "bug-collector") {
		lines = append(lines, "Bug collecting — Outdoors, choose Look around, then Look for bugs. Bring a net and a jar if you want to catch one.")
	}
	if slices.Contains(ids, "murder-mystery") {
		lines = append(lines, "Mystery — Use People to ask neighbours what they saw and heard. Compare their stories before you accuse anyone.")
	}
	if slices.Contains(town.Content.Themes, simulation.ThemeMagic) {
		if slices.Contains(town.Content.Themes, simulation.ThemeBrawl) {
			hint := "Magic — Movement powers → Change magic lets you switch. Choose Fire for speed, Gas to fly outdoors or Electric to teleport."
			if !town.NoFights {
				hint += " Pick a person to cast. In a fight, choose Fight for spells, powers and defence."
			}
			lines = append(lines, hint)
		} else {
			lines = append(lines, "Magic — This changes the town and its stories. Combat spells need the brawler pack as well.")
		}
	}
	return strings.Join(lines, "\n")
}

// Keep switching and powers in reach without filling the fight menu with
// every possible landing. Starting a fight still needs confirmation.
func combatMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) menuChoice {
	if town == nil || scene.Down(town) || scene.InAFight(town) {
		return menuChoice{}
	}
	title, hint := "Combat", "attacks need confirmation. Brawler and Magic are off in this town"
	if town.Content != nil {
		if slices.Contains(town.Content.Themes, simulation.ThemeBrawl) {
			hint = "attacks need confirmation. Magic is off in this town"
		} else if slices.Contains(town.Content.Themes, simulation.ThemeMagic) {
			hint = "attacks need confirmation. Brawler is off in this town"
		}
	}
	var items []menuChoice
	if town.MagicInHand(scene) != "" {
		hint = "nearby targets, with confirmation before attacking"
	}
	for _, target := range scene.LocalActions(town, options) {
		var actions []menuChoice
		for _, o := range target.Options {
			if o.Action != simulation.ActionAttack && o.Action != simulation.ActionCast {
				continue
			}
			line := sceneCommand(o, scene)
			actions = append(actions, sureToAttack(menuChoice{label: line, value: line}, target.Name))
		}
		if len(actions) > 0 {
			note := "choose an action, then confirm"
			if where := fightPosition(scene.Self.Cell, scene.Details[target.Ref].Cell); where != "" {
				note = where + " · " + note
			}
			items = append(items, opens(target.Name, note, actions))
		}
	}
	return opens(title, hint, items)
}

func magicMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) menuChoice {
	kind := town.MagicInHand(scene)
	if kind == "" {
		return menuChoice{}
	}
	hint := func(k string) string {
		if town.NoFights {
			switch k {
			case "fire", "electric":
			case "gas":
				return "fly outdoors"
			default:
				return "choose Fire, Gas or Electric to travel"
			}
		}
		return magicHint(k)
	}
	var powers, places, changes []menuChoice
	for _, o := range options {
		switch o.Action {
		case simulation.ActionLand:
			land := explained("Land", "land", "end the flight")
			land.stay = true
			powers = append(powers, land)
		case simulation.ActionSwitch:
			if town.NoFights && o.Args.Body != "fire" && o.Args.Body != "gas" && o.Args.Body != "electric" {
				continue
			}
			change := explained("Switch to "+o.Args.Body, actionCommand(o), hint(o.Args.Body))
			change.stay = true
			changes = append(changes, change)
		case simulation.ActionPower:
			if o.Args.Target != "" {
				if len(scene.MatchingTargets(o.Args.Target)) == 1 {
					line := sceneCommand(o, scene)
					places = append(places, menuChoice{label: line, value: line})
				}
			} else {
				label := "Fly"
				if kind == "fire" {
					label = "Use fire speed"
					if f := town.Entities[scene.ObserverID].Fighter; f != nil && f.PowerUntil > scene.Tick()+1 {
						label = "Race at triple speed"
						if f.FastSince != 0 {
							label = "Ease back to double speed"
						}
					}
				}
				power := explained(label, "power", hint(kind))
				power.stay = true
				powers = append(powers, power)
			}
		}
	}
	if len(places) > 0 {
		powers = append(powers, opens("Teleport", "choose a landing near someone", places))
	}
	if kind == "gas" && len(powers) == 0 && offers(options, simulation.ActionGoOut) {
		powers = append(powers, explained("Go outside to fly", "go out", "then choose Fly"))
	}
	if len(changes) > 0 {
		powers = append(powers, opens("Change magic — using "+kind, hint(kind), changes))
	}
	return opens("Magic", hint(kind), powers)
}

func magicHint(kind string) string {
	switch kind {
	case "fire":
		return "pick a destination on the map after speeding up"
	case "gas":
		return "fly outside to avoid blows"
	case "electric":
		return "pick a clear square on the map, then choose Teleport here"
	case "water":
		return "extra shield, soak your target"
	case "ice":
		return "extra shield, slow your target"
	case "slop":
		return "set mana aside, heal other Slop users, defend to burst"
	}
	return ""
}
