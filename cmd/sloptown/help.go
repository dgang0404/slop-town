// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "strings"

// What “help” tells (owner's playtest, 26 December 2026: it was one paragraph
// of every command there is). A short list of subjects, each a link on the
// page, and under each its commands, one to a line. “help all” has them all.
type helpSubject struct {
	key, about string
	lines      []string // “command: what it does”.
}

var helpSubjects = []helpSubject{
	{"walking", "getting about, doors and the map", []string{
		"north, south, east, west, or n, s, e, w: take one step",
		"walk to NAME: go up to someone or something you can see",
		"enter NAME, or go into NAME: walk to a place and go in, opening the door on the way",
		"go out: step outside",
		"go home: walk back to where you live, from anywhere",
		"go to work: walk to your job",
		"go to the field: the sports field at the end of the street",
		"town map: the streets, with the places you've been into numbered",
		"places: list where you've been",
		"travel to PLACE: skip the walk to somewhere you've been, by name or number, on easy and medium",
		"walk with NAME: ask someone along, up to four people one at a time, or keep up when they lead",
		"walk alone: part from them",
		"run, or run with NAME: go twice as far in a minute, and tire sooner; stop running slows down",
		"hike, or hike with NAME: walk out along the path out of town",
		"key: what the marks on the map mean",
	}},
	{"looking", "what's around you, and what you can do", []string{
		"look, or l: where you are and who is here",
		"actions: what you can do where you stand",
		"act, or act 2: choose a person or thing, or one by its number on the map",
		"examine NAME: a closer look, which takes a turn",
		"listen: footsteps and voices nearby",
		"search: look round a room for a while",
		"look for bugs: out of doors, by a planter, on the field or along a wall",
		"hide behind NAME: beside cover; come out stands you up again",
		"it: the last thing you did something to, as in open it",
		"Short names work, and so do the numbers people carry on the map, as in talk to 1.",
	}},
	{"people", "talking, helping and asking", []string{
		"talk to NAME: choose something to say to someone close by",
		"talk to the group: speak to two or more people nearby",
		"introduce yourself to NAME: tell them who you are",
		"ask NAME about SOMEONE: what they know of a person",
		"tell NAME about SOMEONE: what you know",
		"give ITEM to NAME: hand over something you carry",
		"gift ITEM to NAME, or i have something for NAME: give it as a present; it means more on their birthday",
		"tasks: what people have asked you for",
		"walk out with NAME: after a date, ask to be a couple; ask for the date itself by talking",
		"people, or people NAME: who you've met",
		"mentor: who can show you how things are done",
	}},
	{"things", "taking, using and buying", []string{
		"open NAME, close NAME: a door, a box or a cupboard",
		"take NAME, drop NAME, put ITEM in CONTAINER: move things about",
		"discreetly take NAME: a careful pickup",
		"use NAME, read NAME, eat NAME: something you carry",
		"knock on NAME: at a door",
		"water NAME, harvest NAME: a planter, once it has new leaves",
		"buy NAME: in an open shop; look says what's for sale and the prices",
		"rent a stall, sell ITEM, sell ITEM cheap, sell ITEM dear: at the market hall, for the day; take ITEM to have it back",
		"donate ITEM: hand something in at the village hall's jumble sale; the notice by its door says when",
		"count money: what you have on you",
		"borrow from NAME, pay back NAME: a loan, face to face",
	}},
	{"yourself", "food, sleep, washing and who you are", []string{
		"eat NAME: food you carry or can reach",
		"go to the toilet: when you need to, at home, at work, or as a customer where you can sit down to eat or drink",
		"gather wood, bark, willow, stone, ore, copper, coal, clay, sand, flax or beeswax, out where it's found; then sell ITEM to a trade that uses it",
		"make ITEM: at the bench of somebody whose trade it is, or at home for cloth, paper and baskets, with every part in your hands; make alone is your own job's work",
		"mend ITEM, or have ITEM mended: things wear, and some break",
		"council plot, at the hall: ask for ground to build on; council plan: change what you'll build, with the building pack, and council plan taller or lower for its floors; council plan open, side, back or hall, or council plan 3 2: draw the rooms; build knock north, build partition north: change them once it stands",
		"build, at your plot: a go at your house, about an hour each; build with a log: put something you've got towards it",
		"build all day: go after go at your plot, with what the council sent and what you've got on you, until something stops you",
		"build day 1 (tomorrow), 2 or 3: ask everybody to come and help at your plot, and see who does",
		"build lunch: hand the food you have round to everybody helping",
		"build game: play a go as a short game of keeping it level (build up, down or hold; build auto to stop)",
		"council room, at the hall: ask to build on a bedroom, a workshop, a study or a storeroom; build room, once they say yes",
		"build shed, build porch, build wall, build cellar: outside your own front door, to add one to your home, an hour at a time; a cellar needs a house you built",
		"build stove, build water, build drain: what your new house needs once it stands, a job each",
		"build take over: carry on with a house somebody else has left half built",
		"move in, at a house you've built: live there, and give the old place back",
		"take down the house, take down the shop, or by name, take down the butcher: at the front door, an hour a go; it's somebody's, and they'll mind",
		"salvage, build again: save something from the rubble, or lend a hand putting the place back up",
		"break the door, break the window, break the wall, and mend them: with the building pack, at a building or in it; mend the roof, mend the chimney, after bad weather",
		"see the dentist; go to the dentist with NAME: when somebody's too scared to go alone",
		"wash my clothes, collect my clothes: at home, or at the laundry, where leave my clothes has it done for you",
		"wash, have a bath, look at myself: by a washstand, and the bath at home",
		"sleep, or sleep 10: eight hours at home, or from 5 to 14",
		"nap, or nap 2: a short sleep of 1 to 4 hours",
		"rest: sit down for a while",
		"read, or study: settle down with a book at home, at a library or a bookshop",
		"about me: who you are",
	}},
	{"time", "waiting and the calendar", []string{
		"plan effort 2 hard: set a work block to easy, normal or hard, then plan work to start the shift",
		"plan: what you could spend today on; plan work, or plan work, building, friends, sleep for a whole day; it plays by itself and stops when something needs you",
		"pace: how fast a planned day goes by; pace easy, pace steady, pace quick or pace flat out",
		"carry on: back to your plan after a stop; carry on with the day, if something else is under way too; stop: drop the plan",
		"wait: let a turn pass",
		"wait 30, wait an hour, wait until noon, wait until 7pm: longer; it stops if something happens",
		"keep waiting: go on with a wait that stopped early",
		"time, or calendar: the time and today's date",
	}},
	{"work", "your job, and trying others", []string{
		"go to work: walk there; go to my post: over to where you work, once you're in; go to my plot: to the house you're building",
		"shift: your hours today and what there is to do, numbered; shift 1 does the first",
		"pack the goods; put the goods out: your part of a delivery, when it's your turn",
		"work: do the job, beside where it's done",
		"job: what your work is, and how it plays",
		"apply for work: in a place that's hiring; you can have up to three jobs, each with its own days",
		"job arcade: play any job's game as practice; it takes no time and changes nothing",
		"ask NAME to take my shift DAY for OFFER, take NAME's shift DAY, call off the shift DAY: trade shifts for money, a thing, a favour or a shift in return",
		"time off, time off DAY, time off 3 days from DAY, cancel time off DAY: six weeks a year on your usual pay, five working days in a row at most",
	}},
	{"games", "cards, boards, music and sport", []string{
		"play piece NAME: on an instrument of yours, or one that's there; you get better at it by playing",
		"play song NAME: one of yours, on what you have at home; stop the music",
		"sing, sing PIECE, sing along with NAME, stop singing: anywhere, and you carry on with what you're doing",
		"music: your songs and pieces to play here, and what to type for each",
		"sound on, sound off: whether the page in the browser plays the music aloud",
		"euchre, bridge: at a table, with three people free nearby",
		"poker: at a table; each bet is a set amount, and you always keep some money back",
		"dominoes: at a table; bingo: on the weekly evening",
		"take a room, take a room with NAME: at the inn, for the night, with breakfast; then go up, and sleep",
		"tell a story, sing a song: at the inn of an evening, by the fire; once a night, and practice helps",
		"eye test, have glasses made: at the optician's, while it's open",
		"take off my glasses, put on my glasses: weak eyes notice less with them off",
		"stargaze, stargaze with NAME: at the observatory, on a clear evening; stars is what you've seen",
		"swim, dive, race NAME: at the swimming baths; it's free to go in",
		"join the class: the weekly evening class at the village hall, a different hobby each week, free",
		"dance with NAME: at the village hall, on the weekly dance night",
		"football, cricket: when people nearby are free; football no turns one down",
		"ask NAME to play PIECE: play a piece in parts with somebody who has something here to play it on",
		"meet NAME to play PIECE tonight at home: agree a time with somebody who plays; it can be here, this afternoon, or tomorrow afternoon or evening",
		"start a band with NAME called ANYTHING: once you've played together a few times",
		"give, lend or borrow the music for PIECE to or from NAME: they mostly bring it back; return what you borrow",
		"ask NAME to join the band, name the band ANYTHING, or leave the band",
		"ask NAME for a gig: an evening for your band, from somebody at work in a pub or a café",
		"take the bandstand: put your band down for a Sunday afternoon there",
		"play the dance, or turn down the dance: when the village hall asks your band",
		"let them in, or leave the door: when somebody knocks at yours",
		"join in with NAME: take a part nobody has in a piece they're playing",
		"lesson in music from NAME, coach NAME in music: pay for a lesson, or be paid for one",
		"tip NAME, tip 2 to NAME: give something to whoever's just performed",
		"perform: when there's a chance to play music, dance or show an interest",
		"autoplay on, autoplay off: whether your character plays every hand for you",
		"Choose a numbered line to play. The last, Let my character play, plays this hand for you.",
	}},
	{"post", "letters and the phone", []string{
		"write to NAME: post a letter to an address you've been given, asking them to write back",
		"read letter: open your oldest unread one",
		"call NAME, or call NUMBER: at a working phone, once someone has shared their number",
		"call 999: the police station",
	}},
	{"trouble", "danger, fighting and the law", []string{
		"shout for help, or raise the alarm: brings an officer who hears it",
		"attack NAME: start a fight",
		"grab something: with the brawler's pack, snatch up whatever's near, in a fight",
		"join up with NAME, leave the gang: with the brawler's pack, be one of a gang, or stop",
		"put my name down, give in: with the brawler's pack, box at the weekly fights, or stop",
		"play as NAME: be somebody else in the same town from here on; the one you were lives on",
		"carry on as NAME: once you've died, go on as somebody else in the same town",
		"tail NAME, confront NAME: with the brawler's pack, follow somebody, or face whoever's following you",
		"ready ITEM, put away ITEM: with the brawler's pack, a weapon or a shield you're carrying",
		"bet 2 on NAME: with the brawler's pack, back one of the two who are up next",
		"lean on NAME, smash the place up: with the brawler's pack, take a shop's money for your gang",
		"pay up, refuse: with the brawler's pack, answer a gang asking for the till's money",
		"break into DOOR, turn the place over: with the brawler's pack, burgle a home, or a shop that's shut",
		"pick the lock of DOOR: with the brawler's pack, the quiet way in, with a lockpick; examine DOOR says how good the lock is",
		"force the chest, pick the chest: with the brawler's pack, open a locked chest you've found; forcing one is loud",
		"buy lockpicks from NAME: with the brawler's pack, from whoever sells them on the quiet; a locksmith's has them too",
		"buy on the quiet from NAME: with the brawler's and grown-up packs, ask somebody for what the shops don't sell",
		"go in with NAME, get on with it: with both packs, join whoever's behind that, or do your part of it",
		"fetch the packets from NAME, hand the packets to NAME: with both packs, carry it for your gang",
		"inform on NAME: with both packs, tell the law beside you about somebody you know is in it",
		"sell ITEM to NAME: with the brawler's pack, find someone to buy what's stolen",
		"pickpocket NAME: with the brawler's pack, try somebody's pocket",
		"rob NAME: with the brawler's pack, go through the pockets of someone who's down",
		"heavy attack NAME, defend: with the brawler's pack, a harder blow, or your guard up",
		"cast at NAME, cast fire at NAME, switch to fire, power, teleport to NAME, land: with the magical mod as well, your magic",
		"train with NAME: ask for a lesson in fighting",
		"practise forms: on your own, in the street",
		"join the police: at the police station",
		"arrest NAME: on shift, whoever started a fight",
		"accuse NAME on the street with WEAPON, or at home with WEAPON: in a mystery, once the body is found, face to face",
	}},
	{"notes", "what you've seen and heard", []string{
		"noticed: everyone from your last walk or wait",
		"discoveries, last seen: first and latest sightings; add a name to look one up",
		"accounts: who told you about a sight or sound",
		"leads: which witnesses you could ask",
	}},
	{"settings", "saving, and how the game looks and reads", []string{
		"difficulty: your level, and how saving works",
		"how to play going back: undoing something, saved copies and loading a game, in full",
		"go back to this morning, go back to yesterday morning: the copies the game keeps itself, on easy and medium",
		"save as NAME: keep a copy of this moment to go back to, on easy and medium",
		"saves: what you can go back to",
		"load slot NAME: play on from a copy; load original goes back to the main game",
		"delete copy NAME: delete a saved copy, once it has asked if you're sure",
		"creep sheet, creep sheet here, creep sheet NAME: everything about everyone, on easy and medium",
		"narration brief, narration story: how turns read",
		"tips off, tips on: the few words beside each choice",
		"colours off, colours: plain text, or what each colour means",
		"emojis on, emojis faces, emojis both, emojis off: pictures, text faces, the two or none beside a line",
		"animations off, animations on: how the game window opens",
		"slots off, slots on: {} round the words the game filled in, for developers",
		"quit: leave the game; it saves itself as you play, so nothing is lost",
	}},
}

// helpTopics is the list “help” prints.
func helpTopics() string {
	out := []string{"What do you want to know about?"}
	for _, h := range helpSubjects {
		out = append(out, "  “help "+h.key+"”"+noteMark+h.about)
	}
	return strings.Join(append(out,
		"  “help all”"+noteMark+"every command at once",
		"New here? Type “how to play starting” for a first morning. Type “actions” for what you can do where you stand."), "\n")
}

// helpAnswer is what “help walking” and the like print. A subject it doesn't
// know gets the list.
func helpAnswer(line string) (string, bool) {
	key, ok := strings.CutPrefix(line, "help ")
	if !ok {
		return "", false
	}
	key = strings.TrimSpace(key)
	var out []string
	for _, h := range helpSubjects {
		if key != h.key && key != "all" {
			continue
		}
		out = append(out, strings.ToUpper(h.key[:1])+h.key[1:]+": "+h.about)
		for _, l := range h.lines {
			out = append(out, "  "+l)
		}
	}
	if out == nil {
		return helpTopics(), true
	}
	return strings.Join(out, "\n"), true
}
