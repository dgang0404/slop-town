// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
)

// The talk printouts (docs/plans/talk-printouts.md, roadmap step 10):
// `sloptown talk` plays short scenes of talk alone, each set up the way the
// tests set one up, for the owner to read fast for coherence, flow, tone and
// whether people stay themselves. A scene is a seeded town, made as a new
// game is, played turn by turn to the hour the scene starts, then staged
// (simulation.StageTalk), then typed through the terminal's own loop, so it
// reads as play does. Nothing is recorded: they're made fresh to read.

// talkScene is one scene: when it starts, how it's staged, and what the
// player does, step by step (talkStep).
type talkScene struct {
	name, title string
	hour        int
	stage       simulation.TalkStage
	steps       []string
	packs       []string // Adult packs the town is made with, from the adult repository: the scene's name starts "xxx-".
	day         int      // The town day it starts on, 1 if 0: a row "yesterday" needs day 2.
}

// A talk step is what the player does next:
//   - "talk": open the talk with the townsperson;
//   - "say ACT" or "say ACT N": in the talk menu on screen, open that act
//     ("Greet", "Chat", "Ask") and say its first line, or its Nth;
//   - "say ACT =WORDS": the line under that act with those words in it, if
//     the menu has one (the words may come in either case);
//   - "say ~KIND": the first line on offer of that kind, its intent, topic
//     and tone as intent/topic/tone ("~flirt", "~/sorry"), wherever in the
//     menu it sits, so a scene says what it's for in any town's words;
//   - "say? ~KIND": the same, for a move in a talk that may have been turned
//     down: skipped, with no note, if no such line is on offer;
//   - "until A|B": wait ten minutes at a time until the
//     screen tells one of these ("as promised"), forty waits at most;
//     {them} and {second} stand for the scene's townsfolk; "until? A"
//     goes on without a note if it never comes; "until1" waits a minute
//     at a time;
//   - "climb": go up until the stair is climbed;
//   - "open A|B N": open the first of these talk loops on offer, then
//     "loop" it N moves;
//   - "loop KIND N": up to N moves of that talk loop as they're offered,
//     each time the kind least used, then its close if offered;
//   - "if-promised A;B": these steps, only if the player holds a promise
//     to meet them; "if-upstairs A;B", only if they said yes to coming up
//     to the player's room;
//   - "begin A|B N": open the first of these loops on offer and make N
//     moves, leaving it under way (for changing the subject);
//   - "with keeper" and "with them": talk to the night place's keeper from
//     here on, or back to the scene's townsperson;
//   - "end" says goodbye under End the talk…, unless a goodbye has been
//     said already;
//   - "bye" ends the talk, if it's still going;
//   - anything else is typed as it stands: "wait", "listen".
// The menu's numbers change from scene to scene, so a step reads the menu
// the terminal has just shown, as a player would.

var talkScenes = []talkScene{
	{"strangers", "Two strangers on the street", 10, simulation.TalkStage{Where: simulation.PlaceStreet, Strangers: true},
		[]string{"talk", "say ~greet/", "introduce yourself to {them}", "talk", "say ~personal/shake", "talk", "say? ~joke/dry", "talk", "say? ~ask/conversation", "talk", "say ~ask/news/curious", "talk", "say? ~thank/news", "talk", "say? ~ask/sounds", "talk", "say? ~joke/jest", "talk", "say? ~ask/condition/gentl", "talk", "say? ~ask_about/town", "talk", "open tale|catch|plan 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"old-friends", "Old friends meet", 11, simulation.TalkStage{Liking: 9, Trust: 8, Mood: 2, Pick: 1, Them: simulation.Nature{Warm: 8, Outgoing: 7}, Player: simulation.Nature{Outgoing: 7}, Past: []string{simulation.PastFond, simulation.PastComic}, Private: true},
		[]string{"talk", "say ~greet/", "talk", "open catch|tale|gossip 4", "talk", "say ~personal/loop/heart/open", "loop heart 4", "talk", "say? ~ask_about/town", "talk", "say? ~ask_like/", "talk", "say? ~agree_view/", "talk", "say? ~personal/thread/", "talk", "open gossip|catch|tale 3", "talk", "say? ~confide_secret", "talk", "say? ~old_days/", "talk", "open plan|tale|catch 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"cold-shoulder", "Someone who doesn't like you", 11, simulation.TalkStage{Where: "work", Liking: 2, Trust: -3, Mood: -1, Pick: 2, Them: simulation.Nature{Warm: 2}},
		[]string{"talk", "say ~greet/", "talk", "say? ~personal/thread/news", "talk", "say? ~ask/news/curious", "talk", "say? ~ask/conversation", "talk", "say? ~ask/condition/", "talk", "say? ~ask_about/town", "talk", "say? ~joke/dry", "talk", "say? ~ask_help/", "talk", "say? ~personal/walk-ask", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"at-work", "A coworker on shift", 10, simulation.TalkStage{Where: "work", Liking: 6},
		[]string{"talk", "say ~greet/", "talk", "say ~personal/ask/", "talk", "say? ~ask_work/", "talk", "say ~ask/condition/", "talk", "say ~ask/news/", "talk", "say? ~thank/news", "talk", "open gossip|catch|tale 3", "talk", "say? ~joke/", "talk", "open plan|tale|catch 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"after-a-row", "The day after a row", 12, simulation.TalkStage{Liking: 6, Row: true, Pick: 3},
		[]string{"talk", "say ~greet/", "talk", "say ~loop/sorry", "talk", "open row|heart 4", "talk", "say ~ask/condition/gently", "talk", "open catch|tale|heart 3", "talk", "say? ~ask/news/", "talk", "say? ~ask_about/town", "talk", "say? ~share/town", "talk", "say? ~ask/sounds", "talk", "open plan|tale|catch 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 2},
	{"a-spark", "Two people drawn to each other", 18, simulation.TalkStage{Fancy: true, Liking: 8, Drawn: 7, Mood: 2, Pick: 4, Player: simulation.Nature{Outgoing: 8, Charm: 7}, Them: simulation.Nature{Outgoing: 7}, OffWork: true},
		[]string{"talk", "say ~greet/", "talk", "say ~personal/loop/flirt/open", "loop flirt 6", "talk", "say? ~joke/", "talk", "open plan|tale|catch 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"a-low-day", "A friend on a low day", 14, simulation.TalkStage{Liking: 7, Trust: 6, Mood: -3, Pick: 5, Player: simulation.Nature{Warm: 8}},
		[]string{"talk", "say ~greet/", "talk", "say ~ask/condition/gentle", "talk", "say ~personal/loop/heart/open", "loop heart 5", "talk", "say? ~ask_help/help/warm", "talk", "open tale|catch|plan 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"among-themselves", "Two townsfolk talk; you stand by", 12, simulation.TalkStage{Pick: 2, Liking: 7, Pair: true, Them: simulation.Nature{Outgoing: 9, Warm: 7}},
		[]string{"listen", "until {them} says to {second}|{second} says to {them}", "listen", "until {them} says to {second}|{second} says to {them}", "listen", "until? {them} says to {second}|{second} says to {them}", "listen", "until? {them} says to {second}|{second} says to {them}", "listen"}, nil, 0},
	{"at-the-pub", "An evening at the pub", 20, simulation.TalkStage{Where: "pub", Liking: 6, Mood: 1, Player: simulation.Nature{Outgoing: 8}, Them: simulation.Nature{Outgoing: 7}, Past: []string{simulation.PastComic}},
		[]string{"talk", "say ~greet/", "talk", "say ~joke/", "talk", "say ~personal/loop/tale/open", "loop tale 5", "talk", "open tease|tale|gossip 3", "talk", "say? ~ask_about/town", "talk", "say? ~ask_like/", "talk", "say? ~agree_view/", "talk", "open gossip|catch|tale 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"on-the-field", "Looking for bugs on the field", 16, simulation.TalkStage{Where: "field", Liking: 6, Player: simulation.Nature{Outgoing: 8}},
		[]string{"look for bugs", "talk", "say ~greet/", "talk", "say ~ask/sounds", "look for bugs", "talk", "say? ~ask/news/", "talk", "say? ~thank/news", "talk", "open plan|catch|tale 3", "look for bugs", "talk", "say? ~ask_about/town", "talk", "say? ~joke/dry", "talk", "say? ~ask/condition/", "talk", "open tale|plan|catch 3", "look for bugs", "talk", "say? ~joke/", "talk", "say? ~ask/hearsay", "talk", "open gossip|tease|heart 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"a-lie", "A lie told", 11, simulation.TalkStage{Liking: 5, Trust: 6, Pick: 6, Player: simulation.Nature{Warm: 6, Charm: 6, Outgoing: 8}, Past: []string{simulation.PastSeen}},
		[]string{"talk", "say ~greet/", "talk", "say ~lie_saw/", "talk", "say? ~ask/hearsay", "talk", "say ~ask/condition/gently", "talk", "say? ~ask/news/", "talk", "open gossip|catch|tale 3", "talk", "say? ~ask_about/town", "talk", "say? ~joke/", "talk", "open tale|heart|plan 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"a-warning", "A warning", 13, simulation.TalkStage{Liking: 6, Trust: 5, Pick: 7, Player: simulation.Nature{Outgoing: 8}, Them: simulation.Nature{Warm: 7}, Past: []string{simulation.PastWary}},
		[]string{"talk", "say ~greet/", "talk", "say ~warn/", "talk", "say ~ask/hearsay", "talk", "open gossip|catch|tale 3", "talk", "say? ~ask_about/town", "talk", "say? ~ask_like/", "talk", "say? ~disagree_view/", "talk", "say? ~ask_about/town", "talk", "say? ~share/town", "talk", "say? ~ask/sounds", "talk", "open tale|plan 3", "talk", "say? ~ask/condition/", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"a-promise", "A promise asked", 14, simulation.TalkStage{Liking: 8, Trust: 8, Mood: 2, Pick: 8, Them: simulation.Nature{Careful: 10, Outgoing: 9}},
		[]string{"talk", "say ~greet/", "talk", "say ~promise/meet", "if-promised bye;until? as promised|didn't come|don't see|goes by without;talk;say ~greet/", "talk", "say ~ask/condition/gently", "talk", "open catch|tale|gossip 3", "talk", "open plan|heart|catch 3", "talk", "say? ~ask/news/", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"a-secret", "A secret shared", 16, simulation.TalkStage{Liking: 8, Trust: 9, Pick: 9, Private: true, Player: simulation.Nature{Outgoing: 6}, Them: simulation.Nature{Warm: 8}, Past: []string{simulation.PastFond}},
		[]string{"talk", "say ~greet/", "talk", "say ~confide_secret", "talk", "say ~personal/loop/heart/open", "loop heart 5", "talk", "open plan|tale|catch 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"teasing", "Teasing a good friend", 13, simulation.TalkStage{Liking: 8, Mood: 1, Pick: 10, OffWork: true, Player: simulation.Nature{Outgoing: 9, Charm: 7}, Them: simulation.Nature{Warm: 7, Outgoing: 7}, Past: []string{simulation.PastComic}},
		[]string{"talk", "say ~greet/", "talk", "say ~personal/loop/tease/open", "loop tease 6", "talk", "say? ~joke/", "talk", "open tale|catch|plan 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"disagreeing", "A disagreement", 12, simulation.TalkStage{Liking: 5, Pick: 11, Cross: true, Past: []string{simulation.PastLied}, Player: simulation.Nature{Outgoing: 8}, Them: simulation.Nature{Warm: 3, Nerves: 2}},
		[]string{"talk", "say ~greet/", "talk", "say ~confront/", "talk", "say? ~confront/", "talk", "open row|debate 4", "talk", "say? ~loop/sorry", "talk", "say? ~ask/conversation", "talk", "say ~ask/condition/bluntly", "talk", "open heart|debate|catch 3", "talk", "say? ~ask_about/town", "talk", "say? ~ask_like/", "talk", "say? ~disagree_view/", "talk", "say? ~ask/news/", "talk", "say? ~ask/hearsay", "talk", "say? ~ask_about/town", "talk", "open tale|gossip|catch 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},

	// The acts the menu lacked until round 5: saying how you feel, thanks
	// for a kindness, turning something down, changing the subject, and
	// agreeing or not about the town, the council and a rumour.
	{"how-you-feel", "Saying how you feel, unasked", 15, simulation.TalkStage{Liking: 8, Trust: 7, Pick: 12, Private: true, PlayerMood: -3, Them: simulation.Nature{Warm: 8}, Player: simulation.Nature{Outgoing: 6}},
		[]string{"talk", "say ~greet/", "talk", "say ~personal/feel-tell/low", "talk", "say? ~personal/feel-tell/worry", "talk", "say? ~personal/feel-tell/worn", "talk", "say? ~personal/thank-kind/comfort", "talk", "say? ~ask/condition/gentl", "talk", "open heart|catch|tale 4", "talk", "say? ~personal/thank-kind/", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"good-spirits", "In good spirits, to someone cool", 11, simulation.TalkStage{Liking: 4, Pick: 13, PlayerMood: 3, Player: simulation.Nature{Outgoing: 9}, Them: simulation.Nature{Warm: 2, Outgoing: 4}},
		[]string{"talk", "say ~greet/", "talk", "say ~personal/feel-tell/glad", "talk", "say? ~ask/condition/", "talk", "say? ~personal/opinion-ask/town", "talk", "say? ~disagree_view/", "talk", "say? ~joke/", "talk", "open catch|tale|plan 3", "end", "bye"}, nil, 0},
	{"thanks", "Thanks for a kindness", 12, simulation.TalkStage{Liking: 7, Trust: 6, Pick: 14, Kindness: "gift", PlayerMood: -2, Them: simulation.Nature{Warm: 8}},
		[]string{"talk", "say ~greet/", "talk", "say ~personal/thank-kind/gift", "talk", "say? ~ask/news/", "talk", "say? ~thank/news", "talk", "say? ~personal/feel-tell/low", "talk", "say? ~personal/thank-kind/comfort", "talk", "open catch|tale|plan 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, nil, 0},
	{"turning-down", "Turning something down", 17, simulation.TalkStage{Liking: 5, Pick: 15, Asked: "casual", OffWork: true, Them: simulation.Nature{Outgoing: 8, Warm: 6}},
		[]string{"talk", "say ~greet/", "talk", "say ~answer_bond/casual/no", "talk", "say? ~ask/condition/", "talk", "say? ~personal/opinion-ask/town", "talk", "say? ~agree_view/", "talk", "open catch|tale|plan 3", "end", "bye"}, nil, 0},
	{"changing-the-subject", "Changing the subject", 13, simulation.TalkStage{Liking: 6, Pick: 16, OffWork: true, Player: simulation.Nature{Outgoing: 8}, Them: simulation.Nature{Outgoing: 8, Careful: 3}},
		[]string{"talk", "say ~greet/", "talk", "begin tale|catch|gossip 1", "talk", "say? ~/change/", "talk", "say? ~personal/opinion-ask/", "talk", "say? ~agree_view/", "talk", "begin catch|plan|tease|gossip|tale 2", "talk", "say? ~/change/", "talk", "say? ~ask/news/", "talk", "open catch|plan|tale 2", "end", "bye"}, nil, 0},
	{"of-one-mind", "Agreeing, and not, about the town and the council", 12, simulation.TalkStage{Liking: 6, Trust: 6, Pick: 17, Them: simulation.Nature{Outgoing: 8, Warm: 6}, Player: simulation.Nature{Outgoing: 7}},
		[]string{"talk", "say ~greet/", "talk", "say? ~personal/opinion-ask/council", "talk", "say? ~agree_view/", "talk", "say? ~personal/opinion-ask/town", "talk", "say? ~disagree_view/", "talk", "say? ~ask/hearsay", "talk", "say? ~disagree_view/", "talk", "say? ~agree_view/", "talk", "say? ~ask_about/town", "talk", "say? ~ask_like/", "talk", "say? ~agree_view/", "talk", "open debate|gossip|catch 3", "end", "bye"}, nil, 0},

	// For adults: made only with -adult, from the adult repository's packs,
	// on a machine where the age question was answered yes in the game.
	{"xxx-a-private-evening", "A private evening asked for", 21,
		simulation.TalkStage{Where: "any", Fancy: true, Private: true, Liking: 9, Trust: 8, Drawn: 9, Mood: 2, Past: []string{simulation.PastDated}, Player: simulation.Nature{Outgoing: 8, Curious: 8, Toys: 9, Like: "hold", Pace: "hard"}, Them: simulation.Nature{Warm: 8, Curious: 8, Toys: 9, Like: "try", Pace: "hard"}},
		[]string{"scenes full", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "open flirt|tale|plan 3", "talk", "say ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/like-ask", "talk", "say? ~close/like-tell", "talk", "say? ~close/touch-self", "talk", "say? ~close/touch-watch", "talk", "say? ~close/stay", "talk", "say? ~close/check", "talk", "say? ~close/praise", "talk", "say? ~close/full", "talk", "say? ~close/touch-both", "talk", "say? ~close/touch-help", "talk", "say? ~close/laugh", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/again", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/pillow/open", "loop pillow 3", "talk", "open heart|catch|tale 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"grown-up", "toys"}, 0},
	{"xxx-agreed-play", "Agreeing what two people are up for", 21,
		simulation.TalkStage{Where: "any", FancyPlay: true, Private: true, Liking: 9, Trust: 9, Drawn: 9, Mood: 1, Past: []string{simulation.PastDated}, Player: simulation.Nature{Outgoing: 8, Curious: 8, Toys: 9, Like: "led", Pace: "even", Play: "led"}, Them: simulation.Nature{Warm: 7, Curious: 7, Toys: 8, Like: "lead", Pace: "even", Play: "led"}},
		[]string{"scenes full", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "open flirt|tale|plan 3", "talk", "say ~close/play-ask", "talk", "say ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/check", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/again", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"kink", "toys"}, 0},
	{"xxx-a-night-out", "A night out", 21,
		simulation.TalkStage{Where: "inn", Free: true, Fancy: true, FancyIfAny: true, Liking: 7, Trust: 6, Drawn: 8, Mood: 2, Player: simulation.Nature{Outgoing: 8}, Them: simulation.Nature{Outgoing: 8}, Past: []string{simulation.PastComic}},
		[]string{"scenes full", "listen", "with them", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "say? ~personal/thread/", "talk", "say? ~personal/night-music", "talk", "say? ~joke/", "talk", "open tale|catch|plan 3", "with keeper", "talk", "say? ~greet/", "talk", "say? ~personal/night-door/busy", "talk", "say? ~personal/night-door/who", "with them", "talk", "say? ~greet/", "talk", "say? ~personal/night-dance", "talk", "say? ~ask/news/", "talk", "open flirt|tease|plan 3", "activity room", "talk", "say? ~close/room-ask", "if-upstairs bye;climb;look;until1? You see {them}|{them} is;walk to {them}", "talk", "say? ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"clubs"}, 0},
	// From six, before the act: it goes on between half six and half seven.
	{"xxx-the-show", "A night at the show", 18,
		simulation.TalkStage{Where: "stage", Free: true, Liking: 6, Mood: 1, Them: simulation.Nature{Outgoing: 7}},
		[]string{"scenes full", "talk", "say Greet", "listen", "until? takes the stage", "walk to {them}", "talk", "say? ~personal/show-talk", "talk", "say? ~agree_view/", "talk", "say? ~personal/show-talk", "talk", "say? ~personal/show-talk", "talk", "say? ~ask/news/", "talk", "say? ~personal/thread/", "talk", "open gossip|catch|tale 3", "talk", "open tease|tale|gossip 3", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"burlesque"}, 0},
	{"xxx-an-open-evening", "An evening that need not be private", 21,
		simulation.TalkStage{Where: "any", Fancy: true, Liking: 9, Trust: 8, Drawn: 9, Mood: 2, Past: []string{simulation.PastDated}, Player: simulation.Nature{Outgoing: 8, Curious: 8, Like: "hold", Pace: "even"}, Them: simulation.Nature{Warm: 8, Curious: 7, Like: "try", Pace: "even"}},
		[]string{"scenes full", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "open flirt|tale|plan 3", "talk", "say ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/like-ask", "talk", "say? ~close/like-tell", "talk", "say? ~close/stay", "talk", "say? ~close/check", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"grown-up", "public"}, 0},
	{"xxx-the-sex-shop", "A grown-up at the sex shop", 11,
		simulation.TalkStage{Where: "sex-shop", Player: simulation.Nature{Curious: 8, Toys: 9}, Them: simulation.Nature{Curious: 8, Outgoing: 7, Toys: 8}},
		[]string{"look", "talk", "say ~greet/", "talk", "say? ~ask/news/", "talk", "open catch|tale|gossip 2", "end", "bye", "look"}, []string{"toys"}, 0},
	{"xxx-alone-at-home", "Alone at home, by oneself", 21,
		simulation.TalkStage{Alone: true, Player: simulation.Nature{Curious: 8, Toys: 9}},
		[]string{"scenes full", "look", "activity hand", "activity fingers", "activity thigh", "activity toy"}, []string{"grown-up", "toys"}, 0},
	{"xxx-evening-trans-woman", "A private evening with a trans woman", 21,
		simulation.TalkStage{Where: "any", Fancy: true, FancyIfAny: true, Trans: true, Identity: "trans woman", Private: true, Liking: 9, Trust: 8, Drawn: 9, Mood: 2, Past: []string{simulation.PastDated}, Player: simulation.Nature{Outgoing: 8, Curious: 8, Toys: 9, Like: "hold", Pace: "hard"}, Them: simulation.Nature{Warm: 8, Curious: 8, Toys: 9, Like: "try", Pace: "hard", Genitals: simulation.GenitalsPenis}},
		[]string{"scenes full", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "open flirt|tale|plan 3", "talk", "say ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/like-ask", "talk", "say? ~close/like-tell", "talk", "say? ~close/touch-self", "talk", "say? ~close/touch-watch", "talk", "say? ~close/stay", "talk", "say? ~close/check", "talk", "say? ~close/praise", "talk", "say? ~close/full", "talk", "say? ~close/touch-both", "talk", "say? ~close/touch-help", "talk", "say? ~close/laugh", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/again", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"grown-up", "toys"}, 0},
	{"xxx-evening-trans-man", "A private evening with a trans man", 21,
		simulation.TalkStage{Where: "any", Fancy: true, FancyIfAny: true, Trans: true, Identity: "trans man", Private: true, Liking: 9, Trust: 8, Drawn: 9, Mood: 2, Past: []string{simulation.PastDated}, Player: simulation.Nature{Outgoing: 8, Curious: 8, Toys: 9, Like: "hold", Pace: "hard"}, Them: simulation.Nature{Warm: 8, Curious: 8, Toys: 9, Like: "try", Pace: "hard", Genitals: simulation.GenitalsVulva}},
		[]string{"scenes full", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "open flirt|tale|plan 3", "talk", "say ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/like-ask", "talk", "say? ~close/like-tell", "talk", "say? ~close/touch-self", "talk", "say? ~close/touch-watch", "talk", "say? ~close/stay", "talk", "say? ~close/check", "talk", "say? ~close/praise", "talk", "say? ~close/full", "talk", "say? ~close/touch-both", "talk", "say? ~close/touch-help", "talk", "say? ~close/laugh", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/again", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"grown-up", "toys"}, 0},
	{"xxx-evening-both-bodies", "A private evening where someone has both", 21,
		simulation.TalkStage{Where: "any", Fancy: true, FancyIfAny: true, Private: true, Liking: 9, Trust: 8, Drawn: 9, Mood: 2, Past: []string{simulation.PastDated}, Player: simulation.Nature{Outgoing: 8, Curious: 8, Toys: 9, Like: "hold", Pace: "hard", Genitals: simulation.GenitalsBoth}, Them: simulation.Nature{Warm: 8, Curious: 8, Toys: 9, Like: "try", Pace: "hard", Genitals: simulation.GenitalsBoth}},
		[]string{"scenes full", "talk", "say ~greet/", "talk", "say? ~personal/tell-self-thanks", "talk", "open flirt|tale|plan 3", "talk", "say ~close/ask", "talk", "say? ~close/stay", "talk", "say? ~close/like-ask", "talk", "say? ~close/like-tell", "talk", "say? ~close/touch-self", "talk", "say? ~close/touch-watch", "talk", "say? ~close/stay", "talk", "say? ~close/check", "talk", "say? ~close/praise", "talk", "say? ~close/full", "talk", "say? ~close/touch-both", "talk", "say? ~close/touch-help", "talk", "say? ~close/laugh", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/stay", "talk", "say? ~close/full", "talk", "say? ~close/again", "talk", "say? ~close/stay", "talk", "say? ~close/stay", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"grown-up", "toys"}, 0},
	{"xxx-rough-talk", "Rough talk between two, alone", 19,
		simulation.TalkStage{Where: "any", Private: true, Liking: 7, Mood: -2, Player: simulation.Nature{Outgoing: 9, Rough: 10}, Them: simulation.Nature{Outgoing: 9, Warm: 4, Rough: 9}},
		[]string{"talk", "say ~greet/", "talk", "say ~ask/condition/gentle", "talk", "say? ~rough_talk/", "talk", "say ~personal/loop/heart/open", "loop heart 3", "talk", "say? ~rough_talk/", "talk", "open tale|catch|plan 3", "talk", "say? ~rough_talk/", "talk", "say? ~personal/loop/bye/open", "loop bye 2", "end", "bye"}, []string{"expletives"}, 0},
}

// stageHook, when set, stages the town a new in-memory game makes before
// its first look (town.go). Only the talk printouts set it.
var stageHook func(*simulation.Coordinator, string) error

func runTalkPrintouts(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown talk", flag.ContinueOnError)
	flags.SetOutput(stderr)
	seed := flags.Int64("seed", 42, "the town's seed")
	only := flags.String("scene", "", "one scene by name; every scene if empty")
	dir := flags.String("out", "", "a folder to write each scene to, as NAME.txt; the screen if empty")
	adult := flags.String("adult", "", "the adult repository's folder, to make the xxx- scenes with its packs as well; the age question must have been answered yes in the game on this machine")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	ran := 0
	for _, sc := range talkScenes {
		if *only != "" && sc.name != *only || len(sc.packs) > 0 && *adult == "" && *only == "" {
			continue // The xxx- scenes only when asked for.
		}
		ran++
		var text string
		err := errAdultScene
		if len(sc.packs) == 0 || *adult != "" && adultRemembered() {
			text, err = playTalkScene(sc, *seed, *adult)
		}
		if err != nil { // Noted, and the other scenes go on.
			text = fmt.Sprintf("# %s\n\nSeed %d: this scene couldn't be set up: %v.\n", sc.title, *seed, err)
			fmt.Fprintf(stderr, "%s: %v\n", sc.name, err)
		}
		if *dir == "" {
			fmt.Fprintln(stdout, text)
			continue
		}
		if err := os.MkdirAll(*dir, 0o755); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := os.WriteFile(filepath.Join(*dir, fmt.Sprintf("%d-%s.txt", *seed, sc.name)), []byte(text), 0o644); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if ran == 0 {
		fmt.Fprintln(stderr, "No scene by that name.")
		return 2
	}
	return 0
}

// scriptReader gives the first line at once, for the new game's preview,
// then the scene's steps once it's staged, each read against what the
// terminal has shown so far.
type scriptReader struct {
	first    *strings.Reader
	shown    *bytes.Buffer // Everything the terminal has written.
	steps    []string
	name     string
	second   string         // For a pair, the second townsperson.
	used     map[string]int // How often a loop step chose each kind and line.
	pending  []string       // Lines a step still has to type.
	line     *strings.Reader
	choices  func() []simulation.DialogueChoice // What the player could say to them now, from the simulation.
	promised func() bool                        // Whether the player holds a promise to meet them, as the player knows.
	upstairs func() bool                        // Whether they said yes to coming up to the player's room.
	onRooms  func() bool                        // Whether the player is on the inn's rooms floor.
	retry    *simulation.DialogueChoice         // The line being reached, to look for in the whole menu if it isn't shown.
	waited   int                                // Waits an "until" step has taken.
	walks    int                                // Times the player walked over to them, there and then out of reach.
	ended    bool                               // A goodbye has been said.
	lastSaid string                             // The topic of the player's last line.
	keeper   string                             // The night place's keeper, by name, if the scene has one.
	them     string                             // The scene's townsperson, by name, for going back to them.
	talkTo   func(keeper bool)                  // Who the player's lines are read for from here on.
}

// stageLater is how many hours after its own a scene may start, if
// nobody fits at first.
const stageLater = 2

// walksMost is how often a scene walks over to someone across the way
// before taking it that they've gone.
const walksMost = 3

// kindOf is how a step names a line by its kind: its intent and topic.
func kindOf(c simulation.DialogueChoice) string {
	return c.Line.Intent + "/" + c.Line.Topic + "/" + c.Line.Tone
}

// ofKind is the first line now on offer whose kind holds this, and not
// said already in the scene unless again is true and nothing else is.
func (r *scriptReader) ofKind(kind string, again bool) (simulation.DialogueChoice, bool) {
	if r.choices == nil {
		return simulation.DialogueChoice{}, false
	}
	var said *simulation.DialogueChoice
	for _, c := range r.choices() {
		if !strings.Contains(kindOf(c), kind) || c.Words == "" {
			continue
		}
		if r.used["said/"+c.Words] == 0 {
			return c, true
		}
		if said == nil {
			said = &c
		}
	}
	if again && said != nil {
		return *said, true
	}
	return simulation.DialogueChoice{}, false
}

// toldBest is whether a tale's best bit has been told in this scene.
func (r *scriptReader) toldBest() bool {
	for k, n := range r.used {
		if n > 0 && strings.Contains(k, "loop/tale/best") {
			return true
		}
	}
	return false
}

// loopMove is a move of this talk loop now on offer, neither its opener nor
// its close: the kind used least so far, so a long talk goes round its moves.
func (r *scriptReader) loopMove(kind string) (simulation.DialogueChoice, bool) {
	if r.choices == nil || kind == "tale" && r.toldBest() {
		return simulation.DialogueChoice{}, false // A tale told to its best bit is over: no going on after the end.
	}
	var best simulation.DialogueChoice
	found := false
	for _, c := range r.choices() {
		k := kindOf(c)
		if c.Words == "" || !strings.Contains(k, "loop/"+kind+"/") || strings.Contains(k, "/open") || strings.Contains(k, "/end") || strings.Contains(k, "/change/") {
			continue
		}
		if !found || r.used[k]*10+r.used[c.Words] < r.used[kindOf(best)]*10+r.used[best.Words] {
			best, found = c, true
		}
	}
	if found {
		if r.used == nil {
			r.used = map[string]int{}
		}
		r.used[kindOf(best)]++
		r.used[best.Words]++
	}
	return best, found
}

// reach types the way to a line: each menu group on its path, then the line;
// and if it isn't among the few lines shown after the last one, the whole
// menu again, once.
func (r *scriptReader) reach(c simulation.DialogueChoice) string {
	if r.used == nil {
		r.used = map[string]int{}
	}
	r.used["said/"+c.Words]++
	r.lastSaid = c.Line.Topic
	if simulation.EndsTalk(c.Line) {
		r.ended = true
	}
	r.pending = nil
	for _, part := range groupParts(c) {
		r.pending = append(r.pending, "\x00open "+part)
	}
	r.pending = append(r.pending, "\x00find "+c.Words)
	r.retry = &c
	return r.nextLine()
}

func groupParts(c simulation.DialogueChoice) []string {
	if c.Group == "" {
		return nil
	}
	return strings.Split(c.Group, simulation.GroupStep)
}

// plainCase is words for comparing: lower case, with one kind of apostrophe,
// since the screen curls them (emojis.go, curled).
func plainCase(words string) string {
	return strings.ReplaceAll(strings.ToLower(words), "’", "'")
}

var menuEntry = regexp.MustCompile(`(?m)^ +(\d+)\. (.+)$`)

func (r *scriptReader) Read(p []byte) (int, error) {
	if r.first.Len() > 0 {
		return r.first.Read(p)
	}
	if r.line != nil && r.line.Len() > 0 {
		return r.line.Read(p)
	}
	next := r.nextLine()
	r.line = strings.NewReader(next + "\n")
	return r.line.Read(p)
}

// nextLine is the next line to type.
func (r *scriptReader) nextLine() string {
	if len(r.pending) > 0 {
		line := r.pending[0]
		r.pending = r.pending[1:]
		if label, ok := strings.CutPrefix(line, "\x00open "); ok { // A group on the way to a line.
			for _, m := range menuEntry.FindAllStringSubmatch(lastPart(r.shown.String()), -1) {
				if plainCase(m[2]) == plainCase(label) || sameActName(m[2], label) {
					return m[1]
				}
			}
			return r.nextLine() // Already open, or shown flat after a line: look for the line itself.
		}
		if words, ok := strings.CutPrefix(line, "\x00find "); ok { // The line now shown with these words.
			entries := menuEntry.FindAllStringSubmatch(lastPart(r.shown.String()), -1)
			for _, m := range entries { // The very line first, so two lines that start alike aren't mixed up.
				if plainCase(m[2]) == plainCase(words) {
					r.retry = nil
					return m[1]
				}
			}
			for _, m := range entries { // Then by its start, in case the town spells the rest its own way.
				if strings.Contains(plainCase(m[2]), plainCase(firstWords(words))) {
					r.retry = nil
					return m[1]
				}
			}
			if r.retry != nil { // Not among the few shown after a line: the whole menu has it.
				c := *r.retry
				r.retry = nil
				r.pending = nil
				for _, part := range groupParts(c) {
					r.pending = append(r.pending, "\x00open "+part)
				}
				r.pending = append(r.pending, "\x00find "+c.Words)
				return "talk to " + r.name
			}
			if len(entries) > 0 && strings.HasSuffix(entries[0][2], "…") {
				r.pending = append([]string{line}, r.pending...) // A group: look in there.
				return entries[0][1]
			}
			r.retry = nil
			return r.missed("a line with “" + words + "”")
		}
		if strings.HasPrefix(line, "\x00pick ") { // The Nth line now shown.
			want := atoi(strings.TrimPrefix(line, "\x00pick "))
			entries := menuEntry.FindAllStringSubmatch(lastPart(r.shown.String()), -1)
			if len(entries) > 0 && strings.HasSuffix(entries[0][2], "…") {
				r.pending = append([]string{line}, r.pending...) // A group, such as "About someone…": open it, and pick in there.
				return entries[0][1]
			}
			if want >= 1 && want <= len(entries) {
				return entries[want-1][1]
			}
			return r.missed("line " + strconv.Itoa(want))
		}
		return line
	}
	if len(r.steps) == 0 {
		return "quit"
	}
	if last := lastPart(r.shown.String()); strings.Contains(last, "too far away to talk to") && r.walks < walksMost {
		r.walks++
		r.steps = append([]string{"talk"}, r.steps...) // In sight, but across the way: walk over, as a player would, and try again.
		return "walk to " + r.name
	}
	if last := lastPart(r.shown.String()); strings.Contains(last, "too far away to talk to") || strings.Contains(plainCase(last), "can't see that from here") { // They walked off: that's the scene.
		r.steps = nil
		fmt.Fprintf(r.shown, "\n[%s has gone, and the scene ends there.]\n", r.name)
		return "quit"
	}
	step := r.steps[0]
	r.steps = r.steps[1:]
	if step == "bye" && !strings.Contains(lastPart(r.shown.String()), "type bye to end the conversation") {
		return r.nextLine() // The talk has already ended.
	}
	switch {
	case step == "talk" && len(r.steps) > 0 && !r.offered(r.steps[0]):
		r.steps = r.steps[1:] // Nothing of the kind to say: no menu opened for nothing.
		return r.nextLine()
	case step == "with keeper" || step == "with them":
		if r.talkTo != nil && (r.keeper != "" || step == "with them") {
			r.talkTo(step == "with keeper")
			r.name = r.them
			if step == "with keeper" {
				r.name = r.keeper
			}
			return "walk to " + r.name // Over to them, wherever they are on the floor.
		} else if step == "with keeper" {
			fmt.Fprintf(r.shown, "\n[Nobody keeps this place tonight, so there's nobody at the door to ask.]\n")
			for len(r.steps) > 0 && r.steps[0] != "with them" {
				r.steps = r.steps[1:] // Their part of the scene is skipped.
			}
		}
		return r.nextLine()
	case step == "end":
		if !r.ended && r.lastSaid != "loop/bye/open" { // A first goodbye answered with theirs ends it too.
			r.steps = append([]string{"talk", "say? ~personal/end-talk"}, r.steps...)
		}
		return r.nextLine()
	case strings.HasPrefix(step, "begin "): // A loop opened and left under way.
		kinds, left, _ := strings.Cut(strings.TrimPrefix(step, "begin "), " ")
		for _, kind := range strings.Split(kinds, "|") {
			if r.used["open/"+kind] > 0 {
				continue
			}
			if c, ok := r.ofKind("loop/"+kind+"/open", true); ok {
				if r.used == nil {
					r.used = map[string]int{}
				}
				r.used["open/"+kind]++
				r.steps = append([]string{"keep " + kind + " " + left}, r.steps...)
				return r.reach(c)
			}
		}
		return r.nextLine()
	case strings.HasPrefix(step, "keep "): // Moves in a loop, with no close.
		kind, left, _ := strings.Cut(strings.TrimPrefix(step, "keep "), " ")
		if n := atoi(left); n > 0 {
			if c, ok := r.loopMove(kind); ok {
				r.steps = append([]string{fmt.Sprintf("keep %s %d", kind, n-1)}, r.steps...)
				return r.reach(c)
			}
		}
		return r.nextLine()
	case step == "talk":
		if os.Getenv("SLOPTOWN_TALK_KINDS") != "" && r.choices != nil {
			fmt.Fprintln(os.Stderr, "talk:")
			r.choices()
		}
		return "talk to " + r.name
	case strings.HasPrefix(step, "if-upstairs "): // These steps, ";" between them, only if they said yes to coming up.
		if r.upstairs != nil && r.upstairs() {
			r.steps = append(strings.Split(strings.TrimPrefix(step, "if-upstairs "), ";"), r.steps...)
		}
		return r.nextLine()
	case strings.HasPrefix(step, "if-promised "): // These steps, ";" between them, only if a meeting was promised.
		if r.promised != nil && r.promised() {
			r.steps = append(strings.Split(strings.TrimPrefix(step, "if-promised "), ";"), r.steps...)
		}
		return r.nextLine()
	case step == "climb":
		if r.onRooms != nil && r.onRooms() || strings.Contains(lastPart(r.shown.String()), "One step up") {
			r.waited = 0
			return r.nextLine()
		}
		if r.waited++; r.waited > 30 {
			r.waited = 0
			return r.missedBecause("to go up", "the stair never came")
		}
		r.steps = append([]string{step}, r.steps...)
		return "go up"
	case strings.HasPrefix(step, "until "), strings.HasPrefix(step, "until? "), strings.HasPrefix(step, "until1 "), strings.HasPrefix(step, "until1? "): // Wait until one of these is told.
		optional := strings.HasPrefix(step, "until? ") || strings.HasPrefix(step, "until1? ")
		minute := strings.HasPrefix(step, "until1")
		named := step
		for _, prefix := range []string{"until1? ", "until1 ", "until? ", "until "} {
			if trimmed, ok := strings.CutPrefix(named, prefix); ok {
				named = trimmed
				break
			}
		}
		named = strings.NewReplacer("{them}", r.name, "{second}", r.second).Replace(named)
		for _, want := range strings.Split(named, "|") {
			if strings.Contains(plainCase(lastPart(r.shown.String())), plainCase(want)) {
				r.waited = 0
				return r.nextLine()
			}
		}
		if r.waited++; r.waited > untilMost {
			r.waited = 0
			if optional {
				return r.nextLine()
			}
			return r.missedBecause("to see “"+named+"”", "it never came")
		}
		r.steps = append([]string{step}, r.steps...)
		if minute {
			return "wait 1"
		}
		return "wait 10"
	case strings.HasPrefix(step, "open "): // The first of these loops on offer, kept going.
		kinds, left, _ := strings.Cut(strings.TrimPrefix(step, "open "), " ")
		listed := strings.Split(kinds, "|")
		fresh := slices.DeleteFunc(slices.Clone(listed), func(kind string) bool { return r.used["open/"+kind] > 0 })
		for _, kind := range fresh { // Never one already tried in this scene: a loop asked for twice reads as a script.
			if c, ok := r.ofKind("loop/"+kind+"/open", true); ok {
				if r.used == nil {
					r.used = map[string]int{}
				}
				r.used["open/"+kind]++
				r.steps = append([]string{"loop " + kind + " " + left}, r.steps...)
				return r.reach(c)
			}
		}
		return r.nextLine()
	case strings.HasPrefix(step, "loop "): // Keep a talk loop going, then close it.
		kind, left, _ := strings.Cut(strings.TrimPrefix(step, "loop "), " ")
		if n := atoi(left); n > 0 {
			if c, ok := r.loopMove(kind); ok {
				r.steps = append([]string{fmt.Sprintf("loop %s %d", kind, n-1)}, r.steps...)
				return r.reach(c)
			}
		}
		if c, ok := r.ofKind("loop/"+kind+"/end", true); ok {
			return r.reach(c)
		}
		return r.nextLine()
	case strings.HasPrefix(step, "say? ~"): // A move in a talk that may not have started: skipped if it isn't on offer.
		if c, ok := r.ofKind(strings.TrimPrefix(step, "say? ~"), false); ok {
			return r.reach(c)
		}
		return r.nextLine()
	case strings.HasPrefix(step, "say ~"): // A line of a kind, wherever it sits.
		kind := strings.TrimPrefix(step, "say ~")
		c, ok := r.ofKind(kind, true)
		if !ok {
			return r.missed("a line of the kind " + kind)
		}
		return r.reach(c)
	case strings.HasPrefix(step, "say "):
		act, n, _ := strings.Cut(strings.TrimPrefix(step, "say "), " ") // n may be "=WORDS", spaces and all.
		for _, m := range menuEntry.FindAllStringSubmatch(lastPart(r.shown.String()), -1) {
			if sameActName(strings.TrimSuffix(m[2], "…"), act) {
				r.pending = []string{"\x00pick " + cmp.Or(n, "1")}
				if words, ok := strings.CutPrefix(n, "="); ok {
					r.pending = []string{"\x00find " + words}
				}
				return m[1]
			}
		}
		return r.missed(act) // The act isn't offered here.
	}
	return strings.ReplaceAll(step, "{them}", r.name) // A plain command, such as "introduce yourself to {them}".
}

// offered reports whether an optional step has something on offer now:
// "say? ~KIND" a line of that kind, "open"/"begin" one of its loops not yet
// tried. Any other step counts as offered.
func (r *scriptReader) offered(step string) bool {
	if r.choices == nil {
		return true
	}
	switch {
	case strings.HasPrefix(step, "say? ~"):
		_, ok := r.ofKind(strings.TrimPrefix(step, "say? ~"), false)
		return ok
	case strings.HasPrefix(step, "open "), strings.HasPrefix(step, "begin "):
		_, rest, _ := strings.Cut(step, " ")
		kinds, _, _ := strings.Cut(rest, " ")
		for _, kind := range strings.Split(kinds, "|") {
			if r.used["open/"+kind] > 0 {
				continue
			}
			if _, ok := r.ofKind("loop/"+kind+"/open", true); ok {
				return true
			}
		}
		return false
	}
	return true
}

// firstWords is the start of a line, enough to find it in the menu, which
// may show it in the town's own spelling further on.
func firstWords(words string) string {
	if f := strings.Fields(words); len(f) > 3 {
		return strings.Join(f[:3], " ")
	}
	return words
}

// missed notes in the printout that the scene wanted something the menu
// didn't offer, so a scene that misses its point says so, then ends the
// talk. A printout with such a note needs its staging or script put right.
func (r *scriptReader) missed(what string) string {
	return r.missedBecause(what, "the menu didn't offer it")
}

// missedBecause is a missed step's note, with why.
func (r *scriptReader) missedBecause(what, why string) string {
	fmt.Fprintf(r.shown, "\n%s %s, but %s.]\n", missedMark, what, why)
	return "bye"
}

// untilMost is how many waits an "until" step takes at most: a wait can end early.
const untilMost = 40

// missedMark starts the note a missed step leaves in a printout.
const missedMark = "[The scene wanted"

// lastPart is what the terminal showed after the last line typed.
func lastPart(shown string) string {
	if i := strings.LastIndex(shown, "\n> "); i >= 0 {
		if j := strings.Index(shown[i+3:], "\n"); j >= 0 {
			return shown[i+3+j:]
		}
	}
	return shown
}

// playTalkScene plays one scene and gives its printout: a heading saying
// who, where and what was set up, then the talk as the terminal shows it.
func playTalkScene(sc talkScene, seed int64, adultDir string) (string, error) {
	var out, errs bytes.Buffer
	in := &scriptReader{first: strings.NewReader("look\n"), shown: &out}
	var heading strings.Builder
	stageHook = func(c *simulation.Coordinator, player string) error {
		scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
		day, last, at := 1, -1, sc.hour
		var staged simulation.StagedTalk
	staging:
		for turn := 0; ; turn++ {
			scene, err := c.Scene(player)
			if err != nil {
				return err
			}
			hour, _, _ := strings.Cut(scene.Clock, ":")
			if h := atoi(hour); h < last {
				day++ // Past midnight.
			}
			last = atoi(hour)
			if day >= max(1, sc.day) && last >= at {
				var err error
				staged, err = c.StageTalk(sc.stage)
				switch {
				case err == nil:
					break staging
				case !errors.Is(err, simulation.ErrNobodyToStage) || at >= sc.hour+stageLater:
					return err
				}
				at++ // Nobody fits yet: an hour on, someone may.
			}
			if turn > 24*60*max(1, sc.day) {
				return errors.New("the hour never came")
			}
			p := simulation.Proposal{Scope: scope, Version: 1, RequestID: fmt.Sprintf("talk-wait-%d", turn), Action: simulation.ActionWait}
			c.SubmitTurn(player, p)
		}
		scene, err := c.Scene(player)
		if err != nil {
			return err
		}
		names := map[string]string{}
		for _, t := range scene.Targets {
			names[t.Ref] = t.Name
		}
		town := c.Town()
		title := sc.title
		if sc.name == "at-work" && !staged.Coworker {
			title = "Someone at their work" // The player has no job here, or none beside them.
		}
		fmt.Fprintf(&heading, "# %s\n\nSeed %d, day %d, %s, %s. ", title, seed, day, scene.Clock, staged.Where)
		if staged.With == "" {
			fmt.Fprintf(&heading, "Alone")
		} else {
			fmt.Fprintf(&heading, "With %s", describeStaged(town, staged.With, names[staged.With]))
		}
		if staged.Second != "" {
			fmt.Fprintf(&heading, " and %s", describeStaged(town, staged.Second, names[staged.Second]))
		}
		set := []string{}
		if sc.stage.Liking > 0 {
			set = append(set, fmt.Sprintf("liking %d both ways", sc.stage.Liking))
		}
		if sc.stage.Trust != 0 {
			set = append(set, fmt.Sprintf("trust %d", sc.stage.Trust))
		}
		if sc.stage.Mood != 0 {
			set = append(set, fmt.Sprintf("their mood %+d", sc.stage.Mood))
		}
		if sc.stage.Drawn > 0 {
			set = append(set, fmt.Sprintf("drawn to each other %d", sc.stage.Drawn))
		}
		if sc.stage.Row {
			set = append(set, "they fell out yesterday")
		}
		if sc.stage.Cross {
			set = append(set, "you're cross")
		}
		if sc.stage.PlayerMood != 0 {
			set = append(set, fmt.Sprintf("your mood %+d", sc.stage.PlayerMood))
		}
		if sc.stage.Asked != "" {
			set = append(set, askedSaid[sc.stage.Asked])
		}
		if sc.stage.Kindness != "" {
			set = append(set, kindnessSaid[sc.stage.Kindness])
		}
		if staged.Keeper != "" {
			set = append(set, describeStaged(town, staged.Keeper, names[staged.Keeper])+" keeps the place tonight")
		}
		set = append(set, natureSaid("your", sc.stage.Player)...)
		set = append(set, natureSaid("their", sc.stage.Them)...)
		for _, p := range sc.stage.Past {
			set = append(set, pastSaid[p])
		}
		if len(sc.packs) > 0 {
			set = append(set, "adult packs: "+strings.Join(sc.packs, ", "))
			if town.Entities[player].IdentityPhrase != "" {
				set = append(set, "you are "+town.Entities[player].IdentityPhrase)
			}
			if g := town.Entities[player].Genitals; g != "" {
				set = append(set, "your body "+g)
			}
			if staged.With != "" {
				if town.Entities[staged.With].IdentityPhrase != "" {
					set = append(set, "they are "+town.Entities[staged.With].IdentityPhrase)
				}
				if g := town.Entities[staged.With].Genitals; g != "" {
					set = append(set, "their body "+g)
				}
			}
		}
		if len(set) > 0 {
			fmt.Fprintf(&heading, ". Set up: %s", strings.Join(set, ", "))
		}
		heading.WriteString(".\n")
		in.steps, in.name, in.second, in.them = sc.steps, names[staged.With], names[staged.Second], names[staged.With]
		if staged.Keeper != "" {
			in.keeper = names[staged.Keeper]
			if in.keeper == "" {
				in.keeper = town.Entities[staged.Keeper].Name
			}
		}
		in.upstairs = func() bool { return c.Town().RoomWith(player) == staged.With }
		in.onRooms = func() bool {
			town := c.Town()
			at := town.Entities[player].Placement.Cell.FloorID
			for i := range town.Businesses {
				if bz := &town.Businesses[i]; bz.Upstairs != nil && at == bz.FloorID+"-rooms" {
					return true
				}
			}
			return false
		}
		target := staged.With
		in.talkTo = func(keeper bool) {
			target = staged.With
			if keeper && staged.Keeper != "" {
				target = staged.Keeper
			}
		}
		in.promised = func() bool {
			p := c.Town().Entities[player].Promise
			return p != nil && p.With == target
		}
		in.choices = func() []simulation.DialogueChoice {
			choices, _ := c.DialogueChoices(player, target)
			choices = c.Town().OpeningChoices(choices)  // Each under its act, as the menu shows it.
			if os.Getenv("SLOPTOWN_TALK_KINDS") != "" { // For whoever's fixing a scene: each line's kind.
				for _, ch := range choices {
					fmt.Fprintf(os.Stderr, "  %s: %s\n", kindOf(ch), ch.Words)
				}
			}
			return choices
		}
		return nil
	}
	defer func() { stageHook = nil }()
	args := []string{"-play", "-echo", "-seed", strconv.FormatInt(seed, 10)}
	if len(sc.packs) > 0 { // The adult packs, and those they need, are found in the adult repository too.
		saved := content.SearchDirs
		content.SearchDirs = append([]string{adultDir}, saved...)
		defer func() { content.SearchDirs = saved }()
	}
	for _, pack := range sc.packs {
		args = append(args, "-mod", pack)
	}
	if code := playTown(args, "", in, &out, &errs); code != 0 {
		return "", fmt.Errorf("the scene stopped: %s", strings.TrimSpace(errs.String()))
	}
	text := out.String()
	const start = "\n> look\n" // The talk begins after the preview's first look.
	if i := strings.Index(text, start); i >= 0 {
		text = text[i+len(start):]
	}
	return heading.String() + "\n" + text, nil
}

var errAdultScene = errors.New("this scene is for adults: give -adult with the adult repository's folder, on a machine where the age question was answered yes in the game")

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// describeStaged says who someone in a scene is, for the heading: their
// name, as the player knows it, and their job and nature, as a developer
// sees them.
func describeStaged(town *simulation.Town, id, known string) string {
	e := town.Entities[id]
	parts := []string{e.Name}
	if known != "" && known != e.Name {
		parts = append(parts, "known to you as "+known)
	}
	return strings.Join(parts, ", ")
}

// pastSaid is what each staged past reads as in a heading.
var pastSaid = map[string]string{
	simulation.PastFond:  "you're fond of someone else",
	simulation.PastWary:  "someone let you down",
	simulation.PastSeen:  "you saw two people about earlier",
	simulation.PastComic: "you both saw someone drop something earlier",
	simulation.PastDated: "you went out together earlier",
	simulation.PastLied:  "they told you something earlier that the witness denied",
}

// askedSaid is what each earlier ask reads as in a heading.
var askedSaid = map[string]string{
	"casual": "earlier today they asked you out, and you haven't answered",
	"friend": "earlier today they asked to be friends, and you haven't answered",
	"outing": "earlier today they asked you on an outing, and you haven't answered",
}

// kindnessSaid is what each earlier kindness reads as in a heading.
var kindnessSaid = map[string]string{
	"gift":    "earlier today they gave you a present",
	"hand":    "earlier today they gave you a hand at work",
	"comfort": "earlier today they comforted you",
}

// natureSaid is the traits a scene gave someone, for a heading.
func natureSaid(whose string, n simulation.Nature) []string {
	var out []string
	for _, t := range []struct {
		name string
		v    int
	}{{"outgoing", n.Outgoing}, {"warm", n.Warm}, {"curious", n.Curious}, {"careful", n.Careful}, {"nerves", n.Nerves}, {"charm", n.Charm}, {"swearing", n.Rough}, {"toys", n.Toys}} {
		if t.v != 0 {
			out = append(out, fmt.Sprintf("%s %s %d", whose, t.name, t.v))
		}
	}
	for _, t := range []struct{ name, v string }{{"like", n.Like}, {"pace", n.Pace}, {"play", n.Play}, {"body", n.Genitals}} {
		if t.v != "" {
			out = append(out, whose+" "+t.name+" "+t.v)
		}
	}
	return out
}

// sameActName matches an act's name in either spelling a town may use
// ("Apologise" or "Apologize").
func sameActName(shown, act string) bool {
	return strings.ReplaceAll(shown, "z", "s") == strings.ReplaceAll(act, "z", "s")
}
