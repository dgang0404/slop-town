// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// On easy, each command in the menu and the actions list carries a short note
// saying what it does (owner request, 30 November 2026), such as
// “look // get a description of what you see”. Harder levels show the bare command.
const noteMark = " // "

// commandNotes pairs the start of a command with its note. The longest match wins.
var commandNotes = map[string]string{
	"go north": "walk one square north", "go south": "walk one square south",
	"go east": "walk one square east", "go west": "walk one square west",
	"go home": "walk back to where you live", "go out": "step outside",
	"go into the": "walk there, opening doors on the way", "go out to the street": "walk out, opening doors on the way",
	"walk to the": "walk over there", "enter the bakery": "step inside through the open door",
	"travel to": "fast travel to its entrance",
	"wait":      "let a little time pass", "rest": "sit down and get your breath back", "listen": "spend a moment just listening",
	"knead the dough": "work dough at the prep bench",
	"sleep":           "sleep in your bed for eight hours",
	"open the":        "open it", "close the": "close it", "take the": "pick it up", "drop the": "put it down here",
	"put the": "put it inside", "discreetly take the": "pick it up without being noticed",
	"examine the": "take a closer look", "water the": "water the plant", "harvest the": "pick what has grown",
	"knock on the": "knock and see who answers", "hide behind the": "crouch out of sight", "come out": "stand up from your cover",
	"talk to the": "choose something to say", "talk to the table": "say something to everyone sitting there",
	"greet the": "say hello", "introduce yourself to the": "tell them who you are", "give my number to the": "let them phone you",
	"ask the": "ask for their phone number", "give the": "hand it over", "use the": "use something you carry", "read the": "read a few pages",
	"write to the": "post this letter", "read letter": "open your oldest unread letter", "call the": "phone them",
	"look": "get a description of what you see", "calendar": "see today's date and time",
	"journal": "read your memories", peopleCommand: "recall the people you've met",
	"journal accounts": "recall who told you what", leadsCommand: "see which witnesses you could ask",
	firstSightingsCommand: "the first time you saw each thing", lastSightingsCommand: "the last time you saw each thing",
	"export journal": "save a text copy of your journal", "export illustrated journal": "save a book to open in a browser",
	"narration story": "longer descriptions of each turn", "narration brief": "shorter descriptions of each turn",
	"places": "list where you've been", "tasks": "list what people have asked you for",
	"quit": "leave the game", "cancel": "back out of this choice",
}

// noted adds the note to a command on easy.
func noted(command, difficulty string) string {
	if difficulty != simulation.Easy {
		return command
	}
	best := ""
	for start := range commandNotes {
		if (command == start || strings.HasPrefix(command, start+" ") || strings.HasPrefix(command, start+":")) && len(start) > len(best) {
			best = start
		}
	}
	if best == "" {
		return command
	}
	return command + noteMark + commandNotes[best]
}
