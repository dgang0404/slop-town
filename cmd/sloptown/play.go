// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// toiletWords are the names for it the player can type, whatever the town's is.
var toiletWords = map[string]bool{"toilet": true, "loo": true, "lavatory": true, "wc": true, "privy": true, "washroom": true, "conveniences": true, "public conveniences": true}

const peopleCommand = "people"
const leadsCommand = "leads"
const firstSightingsCommand = "discoveries"
const lastSightingsCommand = "last seen"

func sightingQuery(line string) (command, name string) {
	if line == "contacts" {
		return peopleCommand, ""
	}
	for _, cmd := range []string{firstSightingsCommand, lastSightingsCommand, peopleCommand} {
		if line == cmd {
			return cmd, ""
		}
		if query, ok := strings.CutPrefix(line, cmd+" "); ok {
			if words := strings.Fields(query); len(words) > 1 {
				query = noun(words)
			}
			return cmd, query
		}
	}
	return "", ""
}

func sessionTown(s townSession) *simulation.Town {
	if s.liveTown == nil {
		return nil
	}
	return s.liveTown()
}

type townSession struct {
	web        *mapOutput
	input      *lineInput // Shared with the new-game screen, or nil to make one (input.go).
	firstLine  string     // The opening command already read by the town preview.
	narrator   *turnNarrator
	liveTown   func() *simulation.Town // In-memory coordinator town, for catalogued journal and narration.
	dialogue   func(string) ([]simulation.DialogueChoice, error)
	table      func() ([]simulation.DialogueChoice, error)
	journal    func() ([]simulation.JournalEntry, error)
	words      gameWords   // This game's everyday words (words.go).
	echo       bool        // Print each command as it's read, for a transcript.
	marked     *markedCopy // A marked copy for developers, or nil (marked.go).
	accounts   func() ([]simulation.HeardAccount, error)
	observe    func() (simulation.Scene, error)
	available  func() ([]simulation.ActionOption, error)
	recall     func() (*simulation.Receipt, error)
	savePath   string       // The original save, or empty for an in-memory visit.
	figurePick string       // The new game's figure, until the save is there to keep it (figure.go).
	mornings   *morningSeen // The last morning copied (mornings.go).
	activeSave *string      // The slot being played. The storage callbacks use this same path.
	openSlot   func(string) (simulation.Scene, error)
	refreshMap func()
	player     string // The player's character.
	// responseLimit is the real time allowed for each prompt on super hard and
	// above, or 0. clear wipes an interactive terminal when time runs out.
	responseLimit time.Duration
	// oneFree is set from hard up: one free action a turn (free_action.go).
	turn    *turnLeft     // What's left of this turn, which one taken on the page ends too.
	mouse   *mouseSetting // mouse.go
	tips    *tipSwitch    // Whether the few words beside choices are hidden, or nil in a transcript (tips.go).
	clock   *clockSetting // The 12- or 24-hour clock, or nil in a transcript (clock.go).
	emojis  *emojiSetting // Emojis shown or left out, or nil in a transcript (emojis.go).
	braces  *slotBraces   // Braces round slotted words, or nil in a transcript (slots.go).
	paints  *paints       // Colours, or nil where there are none (paint.go).
	screen  *screenRows   // What's on the terminal, or nil when nobody's at one.
	scope   simulation.Scope
	oneFree bool
	clear   func()
	act     func(townCommand) (simulation.Result, error)
	tell    func(string) // A line of its own after a turn, or nil (town.go).
	day     *dayPlan     // What the day's been planned for (day_blocks.go).
	piped   bool         // Nobody is at a keyboard or the page.
	songs   *songsHeard  // The music last told of, or nil in a transcript (songs.go).
	waits   *waitLeft    // The rest of a wait that stopped early, to keep waiting (keep_waiting.go).
}

func (s townSession) play(in io.Reader, out io.Writer) error {
	if scene, err := s.observe(); err == nil && scene.HomeStory != "" {
		fmt.Fprintln(out, scene.HomeStory) // Where the story finds you, on the hardest levels.
	}
	fmt.Fprintln(out, "Enter one command per line. Ask “What can I do here?” for choices, type “help” for commands or type “quit” to leave. Your game saves itself as you go.")
	var cmd townCommand
	var savedActivityJSON string
	var last string
	var picker actPicker
	var sport *simulation.CombatSport
	var arcade *jobArcade // The job arcade, while it's open (job_arcade.go).
	menu := menuSource(func() ([]menuChoice, *simulation.Scene, error) {
		if sport != nil {
			scene, err := s.observe()
			return practiceChoices(sport, true), &scene, err
		}
		if arcade != nil {
			scene, err := s.observe()
			return arcade.menu(), &scene, err
		}
		if picker.scene != nil {
			return picker.menu(), picker.scene, nil
		}
		return s.menu(cmd)
	})
	turn := s.turn // free_action.go
	if turn == nil {
		turn = &turnLeft{}
	}
	if s.web != nil {
		// A turn on the page is the same player moving on: it ends whatever was
		// being asked here, and someone who comes to talk opens it here too.
		s.web.turning = func() {
			sport = nil
			if question := cmd.question(); question == &cmd.speech {
				fmt.Fprintln(out, "\nThe conversation ends.")
			}
			cmd, picker = townCommand{}, actPicker{}
			if s.day.playing() {
				s.day.on = false
			}
		}
		s.web.turned = func(result simulation.Result) {
			if result.Status == "accepted" && result.TalkWith != "" {
				cmd = s.cameToTalk(out, result, last)
			}
			if result.Status == "accepted" && !result.ContinueWalk {
				if err := s.keepActivity(&savedActivityJSON, cmd); err != nil {
					fmt.Fprintln(out, "Could not save the paused activity.", err)
				}
			}
		}
	}
	input := s.input
	if input == nil {
		input = newLineInput(in, out, s.web)
		defer input.close()
	}
	if s.day == nil {
		s.day = &dayPlan{speed: paceWanted()}
	}
	restore := func() error {
		var err error
		savedActivityJSON, err = s.restoreActivity(out, &cmd)
		if err == nil {
			if b := sessionTown(s); b != nil && b.Entities[s.player].Choice.Game != nil {
				s.showGameWindow(out, false)
			}
		}
		return err
	}
	if err := restore(); err != nil {
		return err
	}
	s.piped = input.keys == nil && s.web == nil
	s.day.asked = func() bool { return input.look(menu) || !s.day.on }
	if s.songs == nil && !s.piped {
		s.songs = newSongsHeard()
	}
	if s.web != nil {
		s.web.music, s.web.sounds = s.musicNow, (&ears{}).listen(s)
	}
	for {
		if s.day.playing() {
			if s.day.handedBack() {
				s.day.pause(out)
				continue
			}
			var err error
			if cmd, err = s.playDay(out, last); err != nil {
				return err
			}
			*turn = turnLeft{}
			continue
		}
		if err := s.keepActivity(&savedActivityJSON, cmd); err != nil {
			return err
		}
		if s.web != nil {
			s.web.shiftTitle = ""
			if arcade != nil || s.web.arcade != nil || sport != nil || s.web.sport != nil {
				s.web.drawn++ // The page draws the arcade's game after every move.
			}
			s.web.arcade, s.web.sport = arcade, sport
		}
		if s.marked != nil {
			s.marked.flush() // What the last command printed, marked (marked.go).
		}
		var typed string
		var selectedScene *simulation.Scene
		timedOut := false
		s.tellMusic(out, s.musicNow())
		if s.firstLine != "" {
			typed, s.firstLine = strings.TrimRight(s.firstLine, "\r\n"), ""
		} else {
			question := cmd.question()
			var err error
			s.braces.next()
			typed, selectedScene, err = input.read(menu, question != nil && question.repeatNumber > 0, turn.left(s.responseLimit))
			if errors.Is(err, io.EOF) || errors.Is(err, errLeft) {
				return nil
			}
			if timedOut = errors.Is(err, errTimedOut); err != nil && !timedOut {
				return err
			}
		}
		if (s.echo || s.web != nil) && !timedOut {
			fmt.Fprintln(out, "\n> "+typed) // As the player typed it, for a transcript.
		}
		if timedOut && turn.deadline.IsZero() {
			continue // A turn on the page began a new countdown.
		}
		if timedOut {
			// Out of time: whatever was half-typed or half-chosen is dropped and the character waits.
			s.timeUp(out)
			*turn = turnLeft{}
			picker = actPicker{}
			sport = nil
			cmd, typed, selectedScene = townCommand{}, "wait", nil
		}
		line := strings.TrimSuffix(strings.Join(strings.Fields(strings.ToLower(typed)), " "), ".")
		// Input has already paused the planner. A late click must not
		// take the place of an answer to a question that just arrived.
		if line == "pause shift" {
			continue
		}
		if quits(line, arcade != nil || sport != nil) {
			s.farewell(out)
			return nil
		}
		if arcade != nil {
			closed := arcade.handle(line, out)
			if moves, ok := arcade.cabinetMoves(); ok { // The cabinet's game is over: hand in its moves for the score.
				score, _, err := s.command(simulation.ActionCabinet, simulation.ActionArgs{Body: "score " + moves}, last)
				if err != nil {
					return err
				}
				if _, err := s.execute(score); err != nil { // Its message is shown as any turn's is.
					return err
				}
			}
			if closed {
				arcade = nil
			}
			continue
		}
		if sport != nil {
			if practiceTurn(sport, line, out) {
				sport = nil
			}
			continue
		}
		if cmd.question() == nil && strings.HasPrefix(line, "combat sport ") {
			if town := sessionTown(s); town != nil {
				scene, err := s.observe()
				if err != nil {
					return err
				}
				size, _ := strconv.Atoi(strings.TrimPrefix(line, "combat sport "))
				sport, err = town.StartCombatSport(size, scene.Tick())
				if err != nil {
					fmt.Fprintln(out, err)
				} else {
					practiceTurn(sport, "", out)
				}
				continue
			}
		}
		if cmd.question() == nil && (line == "job arcade" || line == "arcade") {
			// Practice takes no game time and changes nothing (job_arcade.go).
			if town := sessionTown(s); town != nil {
				scene, _ := s.observe()
				arcade = openJobArcade(town, scene.Difficulty)
				arcade.list(out)
			} else {
				fmt.Fprintln(out, "There's no town to play in yet.")
			}
			continue
		}
		if picker.scene != nil {
			chosen, scene := picker.choose(line, out)
			if chosen == "" {
				continue
			}
			if scene != nil {
				typed, line, selectedScene = chosen, strings.ToLower(chosen), scene
			}
		}
		if cmd.question() == nil && (line == "act" || strings.HasPrefix(line, "act ")) {
			var err error
			picker, err = s.openAct(line, out)
			if err != nil {
				return err
			}
			continue
		}
		if question := cmd.question(); question == &cmd.speech && question.repeatNumber == 0 && endsTalk(line) {
			cmd = townCommand{}
			fmt.Fprintln(out, "The conversation ends.")
			continue
		}
		if s.narrator != nil && cmd.question() == nil && s.narrator.notices.open(out, line) {
			continue
		}
		// Everyday words for some commands, such as “chill” or “hi NAME” (words.go).
		said := ""
		if command, hint := s.words.inOtherWords(line); hint != "" {
			fmt.Fprintln(out, hint)
			continue
		} else if command != line {
			said = s.words.saidIn(line) // The player's own words, said as typed (words.go).
			typed, line = command, command
		}
		if s.oneFree && freeAction(line) && (cmd.question() == nil || line != "help" && line != "?") {
			if turn.usedFree {
				fmt.Fprintln(out, "You've already had your one free action this turn. Do something first, if only wait.")
				continue
			}
			turn.usedFree = true
		}
		if verb, style, _ := strings.Cut(line, " "); verb == "narration" {
			switch {
			case style == "":
				fmt.Fprintf(out, "Narration is %s. Choose narration brief or narration story.\n", s.narrator.style)
			case validNarration(style):
				s.narrator.style = style
				fmt.Fprintf(out, "Narration is %s.\n", style)
			default:
				fmt.Fprintln(out, "Choose narration brief or narration story.")
			}
			continue
		}
		if strings.HasPrefix(line, "font ") || strings.HasPrefix(line, "text ") {
			fmt.Fprintln(out, s.setFont(line)) // font.go
			continue
		}
		if line == "palette" || strings.HasPrefix(line, "palette ") {
			fmt.Fprintln(out, s.setPalette(line)) // font.go
			continue
		}
		if aboutMe(line) {
			// No game time, and nothing the character wouldn't say of themselves.
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if town := sessionTown(s); town != nil && scene.ObserverID != "" {
				fmt.Fprintln(out, strings.Join(town.AboutSelf(scene.ObserverID), "\n"))
				continue
			}
		}
		if value, ok := clockCommand(line); ok {
			fmt.Fprintln(out, s.setClock(value)) // clock.go
			continue
		}
		if ask := s.clock.whichHalf(line); ask != "" {
			fmt.Fprintln(out, ask)
			continue
		}
		if line == "hobbies" {
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if len(scene.Hobbies) > 0 {
				fmt.Fprintln(out, strings.Join(scene.Hobbies, "\n"))
				continue
			}
		}
		if line == "tasks" || line == "quests" {
			// Tasks take no game time: the requests the player remembers hearing.
			scene, err := s.observe()
			if err != nil {
				return err
			}
			writeTasks(out, scene.Tasks, scene.DoneTasks)
			continue
		}
		if line == "count money" || line == "money" {
			// Counting takes no game time: the character knows what they have.
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if scene.Purse == "" {
				fmt.Fprintln(out, "There's no money here.")
			} else {
				fmt.Fprintln(out, scene.Purse)
			}
			continue
		}
		if line == "places" {
			// Places take no game time: the player's own memory of where they've been.
			scene, err := s.observe()
			if err != nil {
				return err
			}
			writePlaces(out, scene)
			continue
		}
		if command, name := sightingQuery(line); command != "" {
			entries, err := s.journal()
			if err != nil {
				return err
			}
			if command == peopleCommand {
				var scene simulation.Scene
				if scene, err = s.observe(); err == nil {
					err = writePeople(out, entries, scene.KnownBefore, scene.HomeHost, name, sessionTown(s))
				}
			} else {
				err = writeSightingIndex(out, entries, name, command == lastSightingsCommand, sessionTown(s))
			}
			if err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, "go back to ") {
			if s.goBack(out, line) {
				cmd, last = townCommand{}, ""
				if err := restore(); err != nil {
					return err
				}
			}
			continue
		}
		if line == "load original" || strings.HasPrefix(line, "load slot ") {
			if s.loadSlot(out, line) {
				cmd, last = townCommand{}, ""
				if err := restore(); err != nil {
					return err
				}
			}
			continue
		}
		if line == "creep sheet" || strings.HasPrefix(line, "creep sheet ") {
			if err := s.creepSheet(out, line); err != nil {
				return err
			}
			continue
		}
		if answer, ok := helpAnswer(line); ok && cmd.question() == nil {
			fmt.Fprintln(out, answer)
			continue
		}
		if answer, ok := howToAnswer(line); ok {
			if line == "how to play free time" {
				answer = townActivities(sessionTown(s)) + "\n" + answer
			}
			fmt.Fprintln(out, answer)
			continue
		}
		if line == "delete copy" || strings.HasPrefix(line, "delete copy ") {
			if err := s.deleteCopy(out, line); err != nil {
				return err
			}
			continue
		}
		if handled, err := s.saveCommand(out, line); handled || err != nil {
			if err != nil {
				return err
			}
			continue
		}
		if keepWaiting(line) {
			resumed, ok := s.waits.resume()
			if !ok {
				fmt.Fprintln(out, "You aren't in the middle of a wait.")
				continue
			}
			typed, line = resumed, resumed // Back to the wait that stopped (keep_waiting.go).
		}
		if strings.HasPrefix(line, "shift ") {
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if town := sessionTown(s); town != nil {
				command, say := shiftPick(town, scene, line)
				if command == "" {
					fmt.Fprintln(out, say)
					continue
				}
				typed, line = command, command
			}
		}
		if cmd.question() == nil {
			if planned, err := s.planCommand(out, line); planned || err != nil {
				if err != nil {
					return err
				}
				continue
			}
		}
		if line == "carry on" {
			command, say := s.waits.carryOn()
			if command == "" {
				fmt.Fprintln(out, say)
				continue
			}
			// A break can leave us away from the counter. Take the same
			// route back as typing work, including the walk to the post.
			if command == "work" || command == "work until something happens" {
				if planned, err := s.planCommand(out, command); planned || err != nil {
					if err != nil {
						return err
					}
					continue
				}
			}
			typed, line = command, command
		}
		if n := strings.TrimPrefix(line, figureWord+" "); n != line && n != "seed" {
			fmt.Fprintln(out, s.setFigure(line)) // “figure 7” (figure.go).
			continue
		}
		switch line {
		case "":
			continue
		case "cancel":
			// A retried batch may already have reached the end of this prompt.
			cmd = townCommand{}
			fmt.Fprintln(out, "Cancelled.")
			continue
		case "building talk", "building talk on", "building talk off":
			fmt.Fprintln(out, s.setBuildTalk(line)) // scenes.go
			continue
		case "scenes", "scenes cut", "scenes full":
			fmt.Fprintln(out, s.setScenes(line))
			continue
		case "job", "my job":
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if town := sessionTown(s); town != nil {
				fmt.Fprintln(out, myJobExplanation(town, scene)) // job_work.go
			}
			continue
		case "time off", "days off", "my time off":
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if town := sessionTown(s); town != nil {
				fmt.Fprintln(out, timeOffSays(town, scene)) // time_off.go
			}
			continue
		case "shift":
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if town := sessionTown(s); town != nil {
				fmt.Fprintln(out, shiftList(town, scene)) // shift_list.go
			}
			continue
		case "mentor":
			if s.liveTown != nil {
				if b := s.liveTown(); b != nil {
					said, _, _ := strings.Cut(b.MentorReminder(), " Type “mentor”") // They've just typed it.
					fmt.Fprintln(out, said)
				}
			}
			continue
		case "help", "?":
			if n := cmd.question(); n != nil {
				cmd.fullPrompt(out, n) // How to answer the open question, which stays open.
				continue
			}
			fmt.Fprintln(out, helpTopics())
			if s.words != (gameWords{}) {
				fmt.Fprintln(out, s.words.help()) // This game's everyday words (words.go).
			}
			continue
		case "actions all", "actions going", "actions people", "actions things", "actions your time", "actions other", "actions eggs":
			options, err := s.available()
			if err != nil {
				return err
			}
			scene, err := s.observe()
			if err != nil {
				return err
			}
			groups, every := groupActions(options, scene)
			if !showActions(out, groups, every, strings.TrimPrefix(line, "actions ")) {
				fmt.Fprintln(out, "There's nothing of that kind to do here.")
			}
			continue
		case "actions", "what can i do here", "what can i do here?":
			options, err := s.available()
			if err != nil {
				return err
			}
			if len(options) == 0 {
				fmt.Fprintln(out, "There are no actions available here.")
				continue
			}
			scene, err := s.observe()
			if err != nil {
				return err
			}
			groups, every := groupActions(options, scene)
			if s.tips.hidden() {
				every = barely(every)
				for i := range groups {
					groups[i].commands = barely(groups[i].commands)
				}
			}
			showActions(out, groups, every, "") // Grouped (action_groups.go).
			continue
		case "accounts", leadsCommand:
			accounts, err := s.accounts()
			if err != nil {
				return err
			}
			if line == leadsCommand {
				err = writeLeads(out, accounts, sessionTown(s))
			} else {
				err = writeAccounts(out, accounts, sessionTown(s))
			}
			if err != nil {
				return err
			}
			continue
		case "font", "text":
			fmt.Fprintln(out, s.setFont("font"))
			continue
		case paceWord, "pace easy", "pace steady", "pace quick", "pace flat out":
			fmt.Fprintln(out, s.setPace(line)) // day_pace.go
			continue
		case "sound", "sound on", "sound off":
			fmt.Fprintln(out, s.setSound(line)) // songs.go
			continue
		case "music", "songs":
			fmt.Fprintln(out, s.musicSays()) // songs.go
			continue
		case "tips", "tips on", "tips off":
			fmt.Fprintln(out, s.setTips(line))
			continue
		case "colours", "colours on", "colours off", "colors", "colors on", "colors off":
			fmt.Fprintln(out, s.setColours(line))
			continue
		case "emojis", "emojis on", "emojis faces", "emojis both", "emojis off":
			fmt.Fprintln(out, s.setEmojis(line)) // emojis.go
			continue
		case resolutionWord, resolutionWord + " high", resolutionWord + " medium", resolutionWord + " low":
			fmt.Fprintln(out, s.setResolution(line)) // resolution.go
			continue
		case figureWord, figureWord + " seed":
			fmt.Fprintln(out, s.setFigure(line)) // figure.go
			continue
		case "slots", "slots on", "slots off":
			fmt.Fprintln(out, s.setSlots(line))
			continue
		case "mouse", "mouse on", "mouse off":
			fmt.Fprintln(out, s.setMouse(line, input)) // mouse.go
			continue
		case "autoplay on", "autoplay off":
			if s.narrator != nil {
				s.narrator.autoplay = line == "autoplay on"
			}
			if line == "autoplay on" {
				fmt.Fprintln(out, "Autoplay is on: your character plays games for you, by their own skill.")
			} else {
				fmt.Fprintln(out, "Autoplay is off: you play games yourself.")
			}
			continue
		case "animations off", "animations on":
			if s.narrator != nil {
				s.narrator.animate = line == "animations on"
			}
			fmt.Fprintln(out, "Animations are "+strings.TrimPrefix(line, "animations ")+".")
			continue
		case "town map", "map of the town", "map", "the map", "see the map", "see the town map", "show the map", mapInWords:
			scene, err := s.observe()
			if err != nil {
				return err
			}
			s.showTownMap(out, scene, line == mapInWords) // town_drawing.go
			continue
		case "key", "map key", "legend":
			fmt.Fprintln(out, mapKey) // What the map's symbols mean (pretty.go).
			continue
		case "look", "l", "calendar", "time":
			scene, err := s.observe()
			if err != nil {
				return err
			}
			if line == "calendar" || line == "time" {
				when := formatTownDate(scene.Date)
				switch {
				case scene.Clock != "" && scene.TimeOfDay != "":
					when += ", " + scene.Clock + " (" + scene.TimeOfDay + ")" // The clock, so “night” isn't a puzzle.
				case scene.TimeOfDay != "":
					when += ", " + scene.TimeOfDay
				}
				fmt.Fprintln(out, when+".")
			} else {
				s.showScene(out, scene)
			}
			continue
		}
		if n := cmd.question(); n == &cmd.speech && n.repeatNumber == 0 && cmd.speech.number == 0 {
			if _, err := strconv.Atoi(strings.TrimSuffix(line, flipBack)); err != nil {
				// Typing something else ends the conversation and does it instead.
				cmd = townCommand{}
			}
		}
		if n := cmd.question(); n != nil {
			back := false
			if n == &cmd.speech { // “3-”: the word before, on a word to flip (careful_talk.go).
				line, back = strings.CutSuffix(line, flipBack)
			}
			i, err := strconv.Atoi(line)
			if n.repeatNumber > 0 {
				if err != nil || i < 1 {
					cmd.prompt(out, n)
					continue
				}
				if i != n.repeatNumber {
					fmt.Fprintln(out, "That request ID was already used for a different action.")
					cmd = townCommand{}
					continue
				}
			} else if option, group, ok := n.pick(i); err != nil || !ok {
				fmt.Fprintf(out, "Enter a number from 1 to %d or type cancel.\n", n.last())
				continue
			} else if group != "" {
				n.opened = group // Open the submenu and show its lines (talk_groups.go).
				n.printOptions(out)
				continue
			} else {
				selected := n.options[option]
				if n == &cmd.speech && s.shape(out, &cmd, selected, back) {
					continue
				}
				n.ref = selected.ref
				if n == &cmd.speech {
					cmd.Args.Speech = selected.line
				}
			}
			n.number = i
		} else if examined, ok := s.examineNumber(line, selectedScene); ok {
			cmd = examined
		} else {
			// Match the printed number, even when a completed stop is missing.
			if _, err := strconv.Atoi(line); err == nil {
				if b := sessionTown(s); b != nil && b.Entities[s.player].Choice.Game != nil {
					for _, move := range b.TaskOptions(s.player) {
						if move.Say == "work "+line {
							typed, line = move.Say, move.Say
							break
						}
					}
				}
			}
			// The numbers printed with a hand follow the available poker moves.
			if n, err := strconv.Atoi(line); err == nil && n > 0 {
				choices, err := s.available()
				if err != nil {
					return err
				}
				for _, option := range choices {
					if option.Action == simulation.ActionPoker && option.Args.Body != "" || option.Action == simulation.ActionDominoes && option.Args.Body != "" || option.Action == simulation.ActionBingo && option.Args.Body != "" || option.Action == simulation.ActionSport && strings.Contains(option.Args.Body, " ") && !strings.HasSuffix(option.Args.Body, " watch") {
						n--
						if n == 0 {
							typed, line = actionCommand(option), actionCommand(option)
							break
						}
					}
				}
			}
			if tagged, ok := s.byMapTag(line); ok { // "examine 2" (map_tags.go)
				typed, line = tagged, tagged
			}
			if line == "board" || line == "hand" || line == "card" || line == "house" || line == "two" || line == "line" {
				if choices, err := s.available(); err == nil {
					for _, option := range choices {
						if option.Args.Body == line || line == "board" && option.Action == simulation.ActionSport && strings.HasSuffix(option.Args.Body, " position") {
							typed, line = actionCommand(option), actionCommand(option)
							break
						}
					}
				}
			}
			action, args, err := parsePlayAction(typed, line)
			if !typedWords && (errors.Is(err, errFreeLine) || err == nil && ownTyped(action, args)) { // typed_off.go
				fmt.Fprintln(out, errTypedWords)
				continue
			}
			if ref, ok := s.travelOnMap(line); ok { // "travel to 3", "travel to the post office" (town_map.go)
				action, args, err = simulation.ActionTravel, simulation.ActionArgs{Target: ref}, nil
			}
			if action == simulation.ActionGreet || action == simulation.ActionSpeak && args.Speech == simulation.NewsLine {
				args.Said = said
			}
			if errors.Is(err, errUnknownCommand) && s.responseLimit > 0 {
				// On a timed level, a command that isn't real costs the turn as a wait.
				fmt.Fprintln(out, "That isn't something you can do, so you wait.")
				action, args, err = simulation.ActionWait, simulation.ActionArgs{}, nil
			}
			if err != nil {
				fmt.Fprintln(out, err)
				continue
			}
			var rejection string
			if selectedScene != nil {
				cmd, rejection = prepareCommand(action, args, *selectedScene, s.liveTown(), last)
			} else {
				cmd, rejection, err = s.command(action, args, last)
			}
			if err != nil {
				return err
			}
			if rejection != "" {
				fmt.Fprintln(out, rejection)
				continue
			}
		}
		if cmd.Action == simulation.ActionAskTable && cmd.question() == nil && cmd.Args.Speech == (simulation.SpeechLine{}) {
			if err := s.loadTableLines(&cmd); err != nil {
				return err
			}
			if len(cmd.speech.options) == 0 {
				fmt.Fprintln(out, "There aren't two other people close enough to talk.")
				cmd = townCommand{}
				continue
			}
		}
		if cmd.Action == simulation.ActionSpeak && cmd.question() == nil && cmd.Args.Speech == (simulation.SpeechLine{}) {
			if err := s.openTalk(&cmd); err != nil {
				return err
			}
			if len(cmd.speech.options) == 0 && cmd.target.ref != "" {
				// They're in sight, just not close enough.
				fmt.Fprintln(out, "They're too far away to talk to. Walk over to them first.")
				cmd = townCommand{}
				continue
			}
			if len(cmd.speech.options) == 0 {
				fmt.Fprintln(out, "There is nobody you can talk to by that name here.")
				cmd = townCommand{}
				continue
			}
		}
		if n := cmd.question(); n != nil {
			turn.asked()
			cmd.prompt(out, n)
			continue
		}
		s.autoplayCommand(&cmd) // game_window.go
		result, err := s.execute(cmd)
		if err != nil {
			return err
		}
		if result.Status == "accepted" {
			*turn = turnLeft{} // Something happened, so a new turn and a new countdown.
		}
		if result.Status == "accepted" && s.autoplayStarted(cmd) { // A game just begun, played by the character.
			s.autoplayCommand(&cmd)
			if result, err = s.execute(cmd); err != nil {
				return err
			}
		}
		if cmd.Action == simulation.ActionApproach && result.ContinueWalk {
			fmt.Fprintln(out, "You stop following.") // Someone keeping ahead could lead you on all day (maxFollowSteps).
		}
		if result.Status != "accepted" {
			fmt.Fprintln(out, result.Message)
			if result.Code == "within_reach" {
				last = cmd.target.ref
			}
		} else if cmd.Args.Target != "" {
			last = cmd.target.ref
			if result.SelectedTarget != "" {
				last = result.SelectedTarget
			} else if cmd.ByName {
				// Older receipts identify their subject through the recorded view.
				if matches := result.Observation.MatchingTargets(cmd.Args.Target); len(matches) == 1 {
					last = matches[0].Ref
				}
			}
		}
		if result.Status == "accepted" {
			s.showGameWindow(out, cmd.Args.Body == "auto") // game_window.go
			if s.day.playingGame {
				town := sessionTown(s)
				if cmd.Action != simulation.ActionWork || town == nil || result.TalkWith != "" || s.day.stopped(s) {
					s.day.playingGame = false
				} else if town.Entities[s.player].Choice.Game == nil {
					s.day.playingGame = false
					s.day.on = true
				}
			}
		}
		if result.Status == "accepted" && cmd.Action == simulation.ActionCabinet && !strings.HasPrefix(cmd.Args.Body, "score") { // A go on the job cabinet (job_arcade.go).
			if town := sessionTown(s); town != nil {
				arcade = openCabinet(town, out)
			}
		}
		if result.Status == "accepted" && cmd.Action == simulation.ActionAskTable && result.TalkWith == "" {
			// Recheck the listeners after every turn, including people walking away.
			cmd.said = append(cmd.said, cmd.Args.Speech)
			cmd.Args.Speech = simulation.SpeechLine{}
			if err := s.loadTableLines(&cmd); err != nil {
				return err
			}
			if n := cmd.question(); n != nil {
				cmd.prompt(out, n)
			} else {
				fmt.Fprintln(out, "The conversation ends.")
				cmd = townCommand{}
			}
		} else if result.Status == "accepted" && cmd.Action == simulation.ActionSpeak {
			next, err := s.nextExchange(cmd)
			if err != nil {
				return err
			}
			cmd = next
			if n := cmd.question(); n != nil {
				cmd.prompt(out, n)
			} else {
				fmt.Fprintln(out, "The conversation ends.")
			}
		} else {
			cmd = townCommand{}
		}
		if result.Status == "accepted" && result.TalkWith != "" && cmd.question() == nil {
			cmd = s.cameToTalk(out, result, last) // Someone came to see you: what to say back (seek.go).
		}
	}
}

// cameToTalk opens the talk menu with someone who came up to the player to
// talk, as if the player had typed talk to NAME. Typing anything else goes on
// with that instead.
func (s townSession) cameToTalk(out io.Writer, result simulation.Result, last string) townCommand {
	var name string
	for _, t := range result.Observation.Targets {
		if t.Ref == result.TalkWith {
			name = t.Name
		}
	}
	if name == "" {
		return townCommand{}
	}
	cmd, rejection, err := s.command(simulation.ActionSpeak, simulation.ActionArgs{Target: name}, last)
	if err != nil || rejection != "" {
		return townCommand{}
	}
	if err := s.openTalk(&cmd); err != nil || len(cmd.speech.options) == 0 {
		return townCommand{}
	}
	options := cmd.speech.options // What answers why they came goes first.
	if i := slices.IndexFunc(options, func(o promptOption) bool { return o.line == result.TalkAbout }); i >= 0 {
		options[i].group = ""
		cmd.speech.options = append([]promptOption{options[i]}, slices.Delete(slices.Clone(options), i, i+1)...)
		if no := slices.IndexFunc(cmd.speech.options, func(o promptOption) bool { return o.line == simulation.WalkNoLine }); no > 1 && result.TalkAbout == simulation.WalkYesLine {
			refuse := cmd.speech.options[no] // A no is as easy to find as a yes.
			cmd.speech.options = slices.Insert(slices.Delete(cmd.speech.options, no, no+1), 1, refuse)
		}
	}
	if n := cmd.question(); n != nil {
		cmd.prompt(out, n)
		return cmd
	}
	return townCommand{}
}

func (s townSession) showScene(out io.Writer, scene simulation.Scene) {
	if s.narrator != nil {
		s.narrator.rememberFaces(scene) // Named here, not again as they come and go.
	}
	var town *simulation.Town
	if s.narrator != nil {
		if s.narrator.town == nil && s.liveTown != nil {
			s.narrator.town = s.liveTown() // The first scene makes a stored town.
		}
		town = s.narrator.town
	}
	pretty := s.narrator != nil && s.narrator.pretty                  // The tidy layout groups people by place itself.
	scene.Text = countAlikeText(view.ShortText(scene, !pretty), town) // scene_text.go, counted.go
	if pretty {
		fmt.Fprintln(out, tidyScene(scene.Text, s.narrator.dim)+"\n\n"+scene.Grid)
		if who := whosWho(scene.People); who != "" {
			fmt.Fprintln(out, who)
		}
		if !s.narrator.crowdShown && crowded(scene) {
			fmt.Fprintln(out, "Type “actions people” to see everyone by name.")
			s.narrator.crowdShown = true
		}
		if !s.narrator.keyShown {
			fmt.Fprintln(out, mapKey)
			s.narrator.keyShown = true
		}
	} else {
		fmt.Fprintln(out, scene.Text+"\n"+scene.Grid)
		if who := whosWho(scene.People); who != "" {
			fmt.Fprintln(out, who)
		}
	}
	if scene.UnreadLetters == 1 {
		fmt.Fprintln(out, "You have an unread letter.")
	} else if scene.UnreadLetters > 1 {
		fmt.Fprintf(out, "You have %d unread letters.\n", scene.UnreadLetters)
	}
	if s.narrator != nil {
		s.narrator.previous = scene
	}
}

func actionCommand(option simulation.ActionOption) string {
	if kind := option.Action.Hobby(); kind != "" {
		return "practise " + kind
	}
	if kind, ok := strings.CutPrefix(string(option.Action), "activity-"); ok {
		return "activity " + kind // A pack's (activity.go).
	}
	switch option.Action {
	case simulation.ActionPost:
		return "write to the " + option.Args.Target + ": " + option.Args.Body
	case simulation.ActionReadLetter:
		return "read letter"
	case simulation.ActionKnock:
		return "knock on the " + option.Args.Target
	case simulation.ActionHide:
		return "hide behind the " + option.Args.Target
	case simulation.ActionEmerge:
		return "come out"
	case simulation.ActionShout:
		return "shout for help"
	case simulation.ActionTurnBack:
		return "turn back time"
	case simulation.ActionCarryOn:
		return "carry on as " + option.Args.Target
	case simulation.ActionRefuse:
		return "refuse"
	case simulation.ActionAttack:
		if option.Args.Body != "" {
			return option.Args.Body + " attack " + option.Args.Target
		}
		return "attack " + option.Args.Target
	case simulation.ActionDefend:
		return "defend"
	case simulation.ActionGrab:
		return "grab something"
	case simulation.ActionJoinGang:
		return "join up with " + option.Args.Target
	case simulation.ActionLeaveGang:
		return "leave the gang"
	case simulation.ActionTail:
		return "tail " + option.Args.Target
	case simulation.ActionFaceOne:
		return "confront " + option.Args.Target
	case simulation.ActionReady:
		return "ready " + option.Args.Target
	case simulation.ActionPutAway:
		return "put away " + option.Args.Target
	case simulation.ActionEnterRing:
		return "put my name down"
	case simulation.ActionGiveIn:
		return "give in"
	case simulation.ActionBet:
		return "bet " + option.Args.Body + " on " + option.Args.Target
	case simulation.ActionGoIn:
		return "go in with " + option.Args.Target
	case simulation.ActionGetOn:
		return "get on with it"
	case simulation.ActionFetch:
		return "fetch the packets from " + option.Args.Target
	case simulation.ActionHandOver:
		return "hand the packets to " + option.Args.Target
	case simulation.ActionInform:
		return "inform on " + option.Args.Target
	case simulation.ActionBuyQuiet:
		return "buy on the quiet from " + option.Args.Target
	case simulation.ActionDonate:
		return "donate the " + option.Args.Target
	case simulation.ActionRace:
		return "race " + option.Args.Target
	case simulation.ActionClass:
		return "join the class"
	case simulation.ActionStall:
		return "rent a stall"
	case simulation.ActionMoveIn:
		return "move in"
	case simulation.ActionTakeDown:
		switch body := option.Args.Body; body {
		case "salvage":
			return body
		case "again":
			return "build again"
		case "":
			return "take down the house"
		default:
			return "take down the " + body
		}
	case simulation.ActionBuild:
		return strings.TrimSpace("build " + option.Args.Body)
	case simulation.ActionMake:
		return "make " + option.Args.Body
	case simulation.ActionChainPart:
		if option.Args.Body == "pack" {
			return "pack the goods"
		}
		return "put the goods out"
	case simulation.ActionBreakPart:
		return "break the " + option.Args.Body
	case simulation.ActionMendPart:
		return "mend the " + option.Args.Body
	case simulation.ActionGather:
		return "gather " + option.Args.Body
	case simulation.ActionMend:
		if option.Args.Body != "" {
			return "have the " + option.Args.Target + " mended"
		}
		return "mend the " + option.Args.Target
	case simulation.ActionStallPut:
		return strings.TrimSpace("sell the " + option.Args.Target + " " + option.Args.Body)
	case simulation.ActionStory:
		return "tell a story"
	case simulation.ActionSong:
		return "sing a song"
	case simulation.ActionStargaze:
		if option.Args.Target != "" {
			return "stargaze with " + option.Args.Target
		}
		return "stargaze"
	case simulation.ActionSwim:
		if option.Args.Body != "" {
			return option.Args.Body
		}
		return "swim"
	case simulation.ActionDance:
		return "dance with " + option.Args.Target
	case simulation.ActionLesson:
		return "lesson in " + option.Args.Body + " from " + option.Args.Target
	case simulation.ActionCoach:
		return "coach " + option.Args.Target + " in " + option.Args.Body
	case simulation.ActionTip:
		if option.Args.Body != "" {
			return "tip " + option.Args.Body + " to " + option.Args.Target
		}
		return "tip " + option.Args.Target
	case simulation.ActionLean:
		return "lean on " + option.Args.Target
	case simulation.ActionPayUp:
		return "pay up"
	case simulation.ActionSmash:
		return "smash the place up"
	case simulation.ActionBreakIn:
		return "break into the " + option.Args.Target
	case simulation.ActionPickLock:
		return "pick the lock of the " + option.Args.Target
	case simulation.ActionAskPicks:
		return "buy lockpicks from " + option.Args.Target
	case simulation.ActionRansack:
		return "turn the place over"
	case simulation.ActionOpenChest:
		return option.Args.Body + " the chest"
	case simulation.ActionSell:
		return "sell the " + option.Args.Target + " to " + option.Args.Container
	case simulation.ActionPickPocket:
		return "pickpocket " + option.Args.Target
	case simulation.ActionRob:
		return "rob " + option.Args.Target
	case simulation.ActionCast:
		if option.Args.Body != "" {
			return "cast " + option.Args.Body + " at " + option.Args.Target
		}
		return "cast at " + option.Args.Target
	case simulation.ActionSwitch:
		return "switch to " + option.Args.Body
	case simulation.ActionPower:
		if option.Args.Target != "" {
			return "teleport to " + option.Args.Target
		}
		return "power"
	case simulation.ActionLand:
		return "land"
	case simulation.ActionArrest:
		return "arrest " + option.Args.Target
	case simulation.ActionJoinLaw:
		return "join the law"
	case simulation.ActionTrain:
		if option.Args.Target == "" {
			return "practise forms"
		}
		return "train with " + option.Args.Target
	case simulation.ActionCards:
		return "euchre"
	case simulation.ActionBridge:
		return "bridge"
	case simulation.ActionPerform:
		return "perform"
	case simulation.ActionFootball:
		if option.Args.Body != "" {
			return "football " + option.Args.Body
		}
		return "football"
	case simulation.ActionAccuse:
		place := "on the street"
		if option.Args.Place == simulation.PlaceHome {
			place = "at home"
		}
		return "accuse " + option.Args.Target + " " + place + " with " + option.Args.Weapon
	case simulation.ActionSport:
		return option.Args.Body
	case simulation.ActionCricket:
		if option.Args.Body != "" {
			return "cricket " + option.Args.Body
		}
		return "cricket"
	case simulation.ActionGoField:
		return "go to the field"
	case simulation.ActionGoSpot:
		if option.Args.Body == "boxing" {
			return "go to fight night"
		}
		return "go to my " + option.Args.Body // day_blocks.go
	case simulation.ActionHike:
		return "hike"
	case simulation.ActionPoker:
		if option.Args.Body != "" {
			return "poker " + option.Args.Body
		}
		return "poker"
	case simulation.ActionDominoes:
		if option.Args.Body != "" {
			return "dominoes " + option.Args.Body
		}
		return "dominoes"
	case simulation.ActionBingo:
		if option.Args.Body != "" {
			return "bingo " + option.Args.Body
		}
		return "bingo"
	case simulation.ActionInnRoom:
		if option.Args.Target != "" {
			return "take a room with " + option.Args.Target
		}
		return "take a room"
	case simulation.ActionEyeTest:
		if option.Args.Body != "" {
			return "have glasses made"
		}
		return "eye test"
	case simulation.ActionDentist:
		return "see the dentist"
	case simulation.ActionGoAlong:
		return "go to the dentist with " + option.Args.Target
	case simulation.ActionLaunder:
		if option.Args.Body != "" {
			return "leave my clothes"
		}
		return "wash my clothes"
	case simulation.ActionCollect:
		return "collect my clothes"
	case simulation.ActionBand:
		return bandCommand(option.Args) // songs.go
	case simulation.ActionMusic:
		return musicCommand(option.Args) // songs.go
	case simulation.ActionShiftTrade:
		return tradeCommand(option.Args) // shift_trade.go
	case simulation.ActionTimeOff:
		if option.Args.Stream != "" {
			return "cancel time off " + option.Args.Body
		}
		return "time off " + option.Args.Body
	case simulation.ActionSing:
		switch a := option.Args; {
		case a.Stream != "":
			return "stop singing"
		case a.Target != "":
			return "sing along with " + a.Target
		case a.Body != "":
			return "sing " + a.Body
		}
		return "sing"
	case simulation.ActionLetIn:
		return "let them in"
	case simulation.ActionLeaveDoor:
		return "leave the door"
	case simulation.ActionWearGlasses:
		if option.Args.Body == "off" {
			return "take off my glasses"
		}
		return "put on my glasses"
	case simulation.ActionBank:
		return "bank " + option.Args.Body
	case simulation.ActionCabinet:
		return "cabinet " + option.Args.Body
	case simulation.ActionKitchen:
		return "kitchen"
	case simulation.ActionAskHand:
		return "ask the " + option.Args.Target + " for a hand"
	case simulation.ActionPitchIn:
		return "pitch in"
	case simulation.ActionCouncil:
		if option.Args.Body != "" {
			return "council " + option.Args.Body
		}
		return "council"
	case simulation.ActionStudy:
		return "read"
	case simulation.ActionWalkWith:
		if option.Args.Body == "part" {
			return "walk alone"
		}
		if option.Args.Body == "run" {
			return "run with " + option.Args.Target
		}
		if option.Args.Body == "hike" {
			return "hike with " + option.Args.Target
		}
		return "walk with " + option.Args.Target
	case simulation.ActionRun:
		if option.Args.Body == "stop" {
			return "stop running"
		}
		return "run"
	case simulation.ActionWalkOut:
		return "walk out with " + option.Args.Target
	case simulation.ActionWait, simulation.ActionRest, simulation.ActionListen, simulation.ActionSearch:
		return string(option.Action)
	case simulation.ActionWildlife:
		return "look for wildlife"
	case simulation.ActionYard:
		return "yard " + option.Args.Body
	case simulation.ActionCare:
		return "care " + option.Args.Body
	case simulation.ActionJobs:
		return "jobs " + option.Args.Body
	case simulation.ActionFuneral:
		return "funeral " + option.Args.Body
	case simulation.ActionDrill:
		return "drill " + option.Args.Body
	case simulation.ActionHerbs:
		return "herbs " + option.Args.Body
	case simulation.ActionFlowers:
		return "flowers " + option.Args.Body
	case simulation.ActionGarden:
		return "garden " + option.Args.Body
	case simulation.ActionPlot:
		return "plot " + option.Args.Body
	case simulation.ActionRename:
		return strings.TrimSpace("change my name to " + option.Args.Body)
	case simulation.ActionPet:
		return "pet " + option.Args.Body
	case simulation.ActionBugs:
		if option.Args.Body != "" {
			return "bugs " + option.Args.Body
		}
		return "look for bugs"
	case simulation.ActionToilet:
		return "go to the toilet"
	case simulation.ActionWash:
		return "wash"
	case simulation.ActionBathe:
		return "have a bath"
	case simulation.ActionPlayPiece:
		if option.Args.Target != "" {
			return "join in with " + option.Args.Target
		}
		return "play piece " + option.Args.Body
	case simulation.ActionMeetPlay:
		where := " here"
		if option.Args.Place == "home" {
			where = " at home"
		}
		return "meet " + option.Args.Target + " to play " + option.Args.Body + " " + option.Args.Until + where
	case simulation.ActionAskPlay:
		return "ask " + option.Args.Target + " to play " + option.Args.Body
	case simulation.ActionPlaySong:
		return "play song " + option.Args.Body
	case simulation.ActionStopSong:
		return "stop the music"
	case simulation.ActionMirror:
		if option.Args.Body == "tidy" {
			return "tidy my hair"
		}
		return "look at myself"
	case simulation.ActionApply:
		return "apply for work"
	case simulation.ActionWork:
		if option.Args.Until == "shift" {
			return "work until something happens"
		}
		return "work" // In the task's own words where the scene has them (sceneCommand).
	case simulation.ActionMove:
		return "go " + string(option.Args.Direction)
	case simulation.ActionApproach:
		return "walk to the " + option.Args.Target
	case simulation.ActionEnter:
		return "enter the workplace"
	case simulation.ActionGoHome:
		return "go home"
	case simulation.ActionGoOut:
		return "go out"
	case simulation.ActionGoInto:
		if option.Args.Target == "street" {
			return "go out to the street"
		}
		return "go into the " + option.Args.Target
	case simulation.ActionSleep:
		return "sleep"
	case simulation.ActionNap:
		return "nap"
	case simulation.ActionTravel:
		return "travel to the " + option.Args.Target
	case simulation.ActionAskTable:
		return "talk to the group"
	case simulation.ActionDiscreetTake:
		return "discreetly take the " + option.Args.Target
	case simulation.ActionSpeak:
		switch option.Args.Speech {
		case simulation.OfferPhoneNumber:
			return "give my number to the " + option.Args.Target
		case simulation.AskPhoneNumber:
			return "ask the " + option.Args.Target + " for their number"
		}
		return "talk to the " + option.Args.Target
	case simulation.ActionGreet:
		return "greet the " + option.Args.Target
	case simulation.ActionIntroduce:
		return "introduce yourself to the " + option.Args.Target
	case simulation.ActionPut:
		return "put the " + option.Args.Target + " in the " + option.Args.Container
	case simulation.ActionGift:
		return "gift the " + option.Args.Target + " to the " + option.Args.Container
	case simulation.ActionGive:
		return "give the " + option.Args.Target + " to the " + option.Args.Container
	default:
		return string(option.Action) + " the " + option.Args.Target
	}
}

func direction(word string) simulation.Direction {
	switch word {
	case "north", "n":
		return simulation.North
	case "south", "s":
		return simulation.South
	case "east", "e":
		return simulation.East
	case "west", "w":
		return simulation.West
	case "up", "u":
		return simulation.Up
	case "down", "d":
		return simulation.Down
	}
	return ""
}

// about splits “Ana about Kai Tanaka” into who to talk to and who it's about
// (rich talk part 2, talk_topics.go).
func about(words []string) (string, string, bool) {
	i := slices.Index(words, "about")
	if i < 1 || i == len(words)-1 || noun(words[:i]) == "" {
		return "", "", false
	}
	return noun(words[:i]), noun(words[i+1:]), true
}

func noun(words []string) string {
	if len(words) > 0 && (words[0] == "the" || words[0] == "a" || words[0] == "an") {
		words = words[1:]
	}
	return strings.Join(words, " ")
}

// Preserve a letter's original spelling and punctuation while normalizing the command.
func parsePlayAction(input, line string) (simulation.ActionKind, simulation.ActionArgs, error) {
	if line == "read letter" {
		return simulation.ActionReadLetter, simulation.ActionArgs{}, nil
	}
	if line == "write" || strings.HasPrefix(line, "write ") {
		head, body, ok := strings.Cut(input, ":")
		words := strings.Fields(strings.ToLower(head))
		body = strings.TrimSpace(body)
		if !ok { // Just “write to NAME”: the letter the town offers.
			body, ok = simulation.LetterWords, true
		}
		if !ok || len(words) < 3 || words[1] != "to" || noun(words[2:]) == "" || body == "" {
			return "", simulation.ActionArgs{}, errors.New("Use write to NAME.")
		}
		return simulation.ActionPost, simulation.ActionArgs{Target: noun(words[2:]), Body: body}, nil
	}
	if strings.HasPrefix(line, "say ") && strings.Contains(input, ":") {
		return parseFreeLine(input) // free_lines.go
	}
	if rest, ok := strings.CutPrefix(line, "change my name to "); ok && rest != "" {
		// The new name as typed, capitals and all (rename.go).
		words := strings.Fields(input)
		return simulation.ActionRename, simulation.ActionArgs{Body: strings.Join(words[min(4, len(words)):], " ")}, nil
	}
	return parseTownAction(strings.Fields(line))
}

// parseAccusation reads “accuse NAME in PLACE with WEAPON”, where PLACE is
// the street or someone's home, as “on the street” or “at home” too.
func parseAccusation(rest []string) (simulation.ActionKind, simulation.ActionArgs, error) {
	usage := errors.New("Use accuse NAME on the street or at home with WEAPON.")
	in := slices.IndexFunc(rest, func(w string) bool { return w == "in" || w == "on" || w == "at" })
	with := slices.Index(rest, "with")
	if in < 1 || with < in+2 || with == len(rest)-1 {
		return "", simulation.ActionArgs{}, usage
	}
	place := ""
	for _, w := range rest[in+1 : with] {
		switch w {
		case "street", "road":
			place = simulation.PlaceStreet
		case "home", "house", "apartment":
			place = simulation.PlaceHome
		}
	}
	if place == "" {
		return "", simulation.ActionArgs{}, usage
	}
	return simulation.ActionAccuse, simulation.ActionArgs{Target: noun(rest[:in]), Place: place, Weapon: noun(rest[with+1:])}, nil
}

// Parse syntax before resolving noun phrases against the actor's view.
func parseTownAction(words []string) (simulation.ActionKind, simulation.ActionArgs, error) {
	var args simulation.ActionArgs
	if len(words) == 0 {
		return "", args, errors.New("Enter a command or type help.")
	}
	if len(words) > 2 && (words[0] == "play" || words[0] == "live") && words[1] == "as" { // play as NAME: somebody else in town, from here on (carry_on.go).
		return simulation.ActionCarryOn, simulation.ActionArgs{Target: strings.Join(words[2:], " ")}, nil
	}
	if trade, ok := simulation.ShiftTradeWords(strings.Join(words, " ")); ok {
		if trade.Target != "" {
			trade.Target = noun(strings.Fields(trade.Target))
		}
		return simulation.ActionShiftTrade, trade, nil // simulation/shift_trade.go
	}
	if off, ok := simulation.TimeOffWords(strings.Join(words, " ")); ok {
		return simulation.ActionTimeOff, off, nil // simulation/time_off.go
	}
	if sing, ok := simulation.SingWords(strings.Join(words, " ")); ok {
		if sing.Target != "" {
			sing.Target = noun(strings.Fields(sing.Target))
		}
		return simulation.ActionSing, sing, nil // simulation/singing.go
	}
	if music, ok := simulation.MusicPassedWords(strings.Join(words, " ")); ok {
		if music.Target != "" {
			music.Target = noun(strings.Fields(music.Target))
		}
		return simulation.ActionMusic, music, nil // simulation/music_passed.go
	}
	if do, who, name, ok := simulation.BandWords(strings.Join(words, " ")); ok {
		if who != "" {
			who = noun(strings.Fields(who))
		}
		return simulation.ActionBand, simulation.ActionArgs{Stream: do, Target: who, Body: name}, nil // simulation/bands.go
	}
	if action, ok := simulation.DoorWords(strings.Join(words, " ")); ok {
		return action, args, nil // door_knock.go
	}
	if action, song, ok := songCommand(strings.Join(words, " ")); ok { // songs.go
		return action, simulation.ActionArgs{Body: song}, nil
	}
	if words[0] == "play" { // “play chess”, “play a game of darts”: the game's own command.
		game := strings.Fields(strings.TrimPrefix(strings.Join(words[1:], " "), "a game of "))
		if len(game) > 0 && gameNames[game[0]] {
			return parseTownAction(game)
		}
	}
	if action, body, ok := washCommand(words); ok {
		return action, simulation.ActionArgs{Body: body}, nil // washing.go. Before work: a bare “wash” is hands, and “work” does a job that has washing in it.
	}
	// A task verb can span several words, as in "copy out". Keep
	// the complete command for the simulation to check at the station.
	for n := 1; n <= len(words); n++ {
		if things, ok := taskVerbs[strings.Join(words[:n], " ")]; ok {
			rest := strings.Join(words[n:], " ")
			if rest == "" || slices.Contains(things, rest) || slices.Contains(things, "the "+rest) {
				return simulation.ActionWork, simulation.ActionArgs{Body: strings.Join(words, " ")}, nil
			}
		}
	}
	verb, rest := words[0], words[1:]
	if verb == "excuse" && len(rest) == 2 && rest[0] == "me" && direction(rest[1]) != "" {
		return simulation.ActionMove, simulation.ActionArgs{Direction: direction(rest[1])}, nil
	}
	if simulation.SportName(verb) {
		return simulation.ActionSport, simulation.ActionArgs{Body: strings.Join(words, " ")}, nil
	}
	if len(rest) == 0 {
		if d := direction(verb); d != "" {
			return simulation.ActionMove, simulation.ActionArgs{Direction: d}, nil
		}
	}
	switch verb {
	case "accuse":
		return parseAccusation(rest)
	case "knock":
		if len(rest) < 2 || rest[0] != "on" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use knock on NAME.")
		}
		return simulation.ActionKnock, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "hide":
		if len(rest) < 2 || rest[0] != "behind" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use hide behind NAME.")
		}
		return simulation.ActionHide, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "come":
		if len(rest) != 1 || rest[0] != "out" {
			return "", args, errors.New("Use come out to leave cover.")
		}
		return simulation.ActionEmerge, args, nil
	case "euchre", "cards":
		return simulation.ActionCards, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "poker", "holdem", "hold'em":
		return simulation.ActionPoker, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "dominoes":
		return simulation.ActionDominoes, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "bingo":
		return simulation.ActionBingo, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "eye", "eyes": // spectacles.go
		if strings.Join(rest, " ") != "test" && strings.Join(rest, " ") != "tested" {
			return "", args, errors.New("Use eye test, at the optician's.")
		}
		return simulation.ActionEyeTest, args, nil
	case "have":
		switch strings.Join(rest, " ") {
		case "my eyes tested", "an eye test":
			return simulation.ActionEyeTest, args, nil
		case "glasses made", "some glasses made", "a pair made":
			return simulation.ActionEyeTest, simulation.ActionArgs{Body: "glasses"}, nil
		}
		if n := len(rest) - 1; n > 0 && rest[n] == "mended" && noun(rest[:n]) != "" { // condition.go
			return simulation.ActionMend, simulation.ActionArgs{Target: noun(rest[:n]), Body: "trade"}, nil
		}
		return "", args, errUnknownCommand
	case "bank":
		return simulation.ActionBank, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "cabinet":
		return simulation.ActionCabinet, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "kitchen":
		return simulation.ActionKitchen, simulation.ActionArgs{}, nil
	case "investigate":
		if len(rest) > 0 {
			return "", args, errors.New("Just type investigate, to go after something you heard.")
		}
		return simulation.ActionWildlife, simulation.ActionArgs{}, nil // After a sound heard, or looking for wildlife (wildlife_watch.go).
	case "pitch":
		if len(rest) != 1 || rest[0] != "in" {
			return "", args, errors.New("Use pitch in.")
		}
		return simulation.ActionPitchIn, simulation.ActionArgs{}, nil
	case "council", "meeting":
		return simulation.ActionCouncil, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "cricket":
		return simulation.ActionCricket, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "run":
		switch {
		case len(rest) == 0:
			return simulation.ActionRun, args, nil
		case len(rest) == 1 && rest[0] == "alone":
			return simulation.ActionWalkWith, simulation.ActionArgs{Body: "part"}, nil
		case rest[0] != "with":
			return "", args, errors.New("Type run, then go where you like. To ask someone along, type run with NAME.")
		case slices.Contains(rest, "and"):
			return "", args, errors.New("Ask them one at a time, as in run with NAME. Each answers for themselves.")
		case noun(rest[1:]) == "":
			return "", args, errors.New("Run with whom?")
		}
		return simulation.ActionWalkWith, simulation.ActionArgs{Target: noun(rest[1:]), Body: "run"}, nil
	case "stop":
		if len(rest) != 1 || rest[0] != "running" {
			return "", args, errors.New("Type stop running to slow to a walk.")
		}
		return simulation.ActionRun, simulation.ActionArgs{Body: "stop"}, nil
	case "slow":
		return simulation.ActionRun, simulation.ActionArgs{Body: "stop"}, nil
	case "field":
		return simulation.ActionGoField, args, nil
	case "hike":
		switch {
		case len(rest) == 0:
			return simulation.ActionHike, args, nil
		case rest[0] != "with":
			return "", args, errors.New("Type hike to walk out along the path out of town, or hike with NAME to ask someone along.")
		case slices.Contains(rest, "and"):
			return "", args, errors.New("Ask them one at a time, as in hike with NAME. Each answers for themselves.")
		case noun(rest[1:]) == "":
			return "", args, errors.New("Hike with whom?")
		}
		return simulation.ActionWalkWith, simulation.ActionArgs{Target: noun(rest[1:]), Body: "hike"}, nil
	case "bridge":
		return simulation.ActionBridge, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "perform":
		return simulation.ActionPerform, args, nil
	case "football":
		return simulation.ActionFootball, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "wait":
		if len(rest) == 0 {
			return simulation.ActionWait, args, nil
		}
		return parseLongWait(rest)
	case "train", "practise", "practice":
		if verb != "train" && len(rest) == 1 && rest[0] != "forms" {
			return simulation.ActionKind("practise_" + rest[0]), args, nil
		}
		// train with NAME; train, practise forms alone (master.go).
		if verb == "train" && len(rest) == 0 || verb != "train" && strings.Join(rest, " ") == "forms" {
			return simulation.ActionTrain, args, nil
		}
		if verb != "train" || len(rest) < 2 || rest[0] != "with" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use train with NAME, or practise forms.")
		}
		return simulation.ActionTrain, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "leave":
		// leave the gang (brawl_join.go).
		if phrase := strings.Join(rest, " "); phrase != "gang" && phrase != "the gang" && phrase != "my gang" {
			return "", args, errors.New("Type leave the gang, go out or quit.")
		}
		return simulation.ActionLeaveGang, args, nil
	case "join":
		if what := strings.Join(rest, " "); what == "the class" || what == "class" || what == "the evening class" {
			return simulation.ActionClass, args, nil // hall_class.go
		}
		// join the law, join the police, or the law's own name (join_law.go).
		if len(rest) == 0 {
			return "", args, errors.New("Type join the law.")
		}
		if len(rest) > 2 && rest[0] == "in" && rest[1] == "with" && noun(rest[2:]) != "" { // simulation/playing_together.go
			return simulation.ActionPlayPiece, simulation.ActionArgs{Target: noun(rest[2:])}, nil
		}
		if with := slices.Index(rest, "with"); with == 0 || with == 1 && rest[0] == "up" { // join up with NAME (brawl_join.go).
			if noun(rest[with+1:]) == "" {
				return "", args, errors.New("Use join up with NAME.")
			}
			return simulation.ActionJoinGang, simulation.ActionArgs{Target: noun(rest[with+1:])}, nil
		}
		return simulation.ActionJoinLaw, args, nil
	case "arrest":
		// arrest NAME (join_law.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use arrest NAME.")
		}
		return simulation.ActionArrest, simulation.ActionArgs{Target: noun(rest)}, nil
	case "break", "force":
		if phrase := strings.Join(rest, " "); phrase == "the chest" || phrase == "chest" || phrase == "open the chest" { // brawl_chests.go
			return simulation.ActionOpenChest, simulation.ActionArgs{Body: "force"}, nil
		}
		if part := buildingPart(rest); part != "" && verb == "break" { // building_parts.go
			return simulation.ActionBreakPart, simulation.ActionArgs{Body: part}, nil
		}
		// break into DOOR (brawl_burglars.go).
		if len(rest) > 0 && (rest[0] == "into" || rest[0] == "in" || rest[0] == "open") {
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Use break into DOOR, beside it.")
		}
		return simulation.ActionBreakIn, simulation.ActionArgs{Target: noun(rest)}, nil
	case "rent": // market_stall.go
		if words := strings.Join(rest, " "); words != "a stall" && words != "stall" {
			return "", args, errors.New("Use rent a stall, at the market hall.")
		}
		return simulation.ActionStall, args, nil
	case "donate":
		// donate ITEM, at the jumble sale (hall_jumble.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use donate ITEM, at the village hall's jumble sale.")
		}
		return simulation.ActionDonate, simulation.ActionArgs{Target: noun(rest)}, nil
	case "i": // “I have something for you” (presents.go).
		if len(rest) < 4 || strings.Join(rest[:3], " ") != "have something for" || noun(rest[3:]) == "" {
			return "", args, errUnknownCommand
		}
		return simulation.ActionGift, simulation.ActionArgs{Container: noun(rest[3:])}, nil
	case "gift": // presents.go
		i := slices.Index(rest, "to")
		if i < 1 || noun(rest[:i]) == "" || noun(rest[i+1:]) == "" {
			return "", args, errors.New("Use gift ITEM to NAME, or i have something for NAME.")
		}
		return simulation.ActionGift, simulation.ActionArgs{Target: noun(rest[:i]), Container: noun(rest[i+1:])}, nil
	case "stars": // night_sky.go
		if len(rest) > 0 {
			return "", args, errUnknownCommand
		}
		return simulation.ActionStargaze, simulation.ActionArgs{Body: "seen"}, nil
	case "stargaze": // At the observatory (night_sky.go).
		if len(rest) > 0 && rest[0] == "with" {
			args.Target = noun(rest[1:])
		}
		if len(rest) > 0 && args.Target == "" {
			return "", args, errors.New("Use stargaze, or stargaze with NAME, at the observatory.")
		}
		return simulation.ActionStargaze, args, nil
	case "swim", "dive": // At the baths (swimming.go).
		if len(rest) > 0 && strings.Join(rest, " ") != "lengths" && strings.Join(rest, " ") != "in" {
			return "", args, errors.New("Use swim, or dive, at the swimming baths.")
		}
		if verb == "dive" {
			return simulation.ActionSwim, simulation.ActionArgs{Body: "dive"}, nil
		}
		return simulation.ActionSwim, args, nil
	case "race":
		if noun(rest) == "" {
			return "", args, errors.New("Use race NAME, at the swimming baths.")
		}
		return simulation.ActionRace, simulation.ActionArgs{Target: noun(rest)}, nil
	case "dance":
		// dance with NAME (hall_dance.go).
		if len(rest) < 2 || rest[0] != "with" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use dance with NAME, at the village hall's dance night.")
		}
		return simulation.ActionDance, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "lesson":
		// lesson in SUBJECT from NAME (coaching.go).
		if len(rest) < 4 || rest[0] != "in" || rest[2] != "from" {
			return "", args, errors.New("Use lesson in SUBJECT from NAME, such as lesson in music from NAME.")
		}
		return simulation.ActionLesson, simulation.ActionArgs{Target: noun(rest[3:]), Body: rest[1]}, nil
	case "coach":
		// coach NAME in SUBJECT.
		if len(rest) < 3 || rest[len(rest)-2] != "in" {
			return "", args, errors.New("Use coach NAME in SUBJECT, such as coach NAME in music.")
		}
		return simulation.ActionCoach, simulation.ActionArgs{Target: noun(rest[:len(rest)-2]), Body: rest[len(rest)-1]}, nil
	case "tip":
		// tip NAME, tip 2 to NAME (hobby_earnings.go).
		if len(rest) > 2 && rest[1] == "to" {
			return simulation.ActionTip, simulation.ActionArgs{Target: noun(rest[2:]), Body: rest[0]}, nil
		}
		if noun(rest) == "" {
			return "", args, errors.New("Use tip NAME, or tip 2 to NAME.")
		}
		return simulation.ActionTip, simulation.ActionArgs{Target: noun(rest)}, nil
	case "lean":
		// lean on NAME (brawl_rackets.go).
		if len(rest) > 0 && rest[0] == "on" {
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Use lean on NAME.")
		}
		return simulation.ActionLean, simulation.ActionArgs{Target: noun(rest)}, nil
	case "fetch":
		// fetch the packets from NAME (brawl_trade.go).
		i := slices.Index(rest, "from")
		if i < 1 || noun(rest[:i]) != "packets" || noun(rest[i+1:]) == "" {
			return "", args, errors.New("Use fetch the packets from NAME.")
		}
		return simulation.ActionFetch, simulation.ActionArgs{Target: noun(rest[i+1:])}, nil
	case "inform":
		// inform on NAME (brawl_trade.go).
		if len(rest) < 2 || rest[0] != "on" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use inform on NAME, beside one of the law.")
		}
		return simulation.ActionInform, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "smash":
		return simulation.ActionSmash, args, nil
	case "tail", "confront":
		// tail NAME, confront NAME (brawl_tails.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use " + verb + " NAME.")
		}
		if verb == "confront" {
			return simulation.ActionFaceOne, simulation.ActionArgs{Target: noun(rest)}, nil
		}
		return simulation.ActionTail, simulation.ActionArgs{Target: noun(rest)}, nil
	case "ready":
		// ready ITEM (brawl_arms.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use ready ITEM.")
		}
		return simulation.ActionReady, simulation.ActionArgs{Target: noun(rest)}, nil
	case "bet":
		// bet SUM on NAME (brawl_ring.go).
		if len(rest) < 3 || rest[1] != "on" || noun(rest[2:]) == "" {
			return "", args, errors.New("Use bet 2 on NAME.")
		}
		return simulation.ActionBet, simulation.ActionArgs{Target: noun(rest[2:]), Body: rest[0]}, nil
	case "ransack":
		return simulation.ActionRansack, args, nil
	case "sell":
		// sell ITEM, cheap or dear, on your own stall (market_stall.go), or
		// sell ITEM to NAME (brawl_burglars.go).
		if len(rest) > 0 && !slices.Contains(rest, "to") {
			if last := rest[len(rest)-1]; last == "cheap" || last == "dear" {
				args.Body, rest = last, rest[:len(rest)-1]
			}
			if args.Target = noun(rest); args.Target != "" {
				return simulation.ActionStallPut, args, nil
			}
		}
		if i := slices.Index(rest, "to"); i > 0 {
			args.Target, args.Container = noun(rest[:i]), noun(rest[i+1:])
		}
		if args.Target == "" || args.Container == "" {
			return "", simulation.ActionArgs{}, errors.New("Use sell ITEM to NAME. At the market, sell ITEM puts it on your stall.")
		}
		return simulation.ActionSell, args, nil
	case "pickpocket":
		// pickpocket NAME (brawl_pockets.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use pickpocket NAME.")
		}
		return simulation.ActionPickPocket, simulation.ActionArgs{Target: noun(rest)}, nil
	case "rob":
		// rob NAME (brawl_town.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use rob NAME, for someone who's down.")
		}
		return simulation.ActionRob, simulation.ActionArgs{Target: noun(rest)}, nil
	case "cast":
		// cast NAME, cast at NAME, cast fire at NAME (brawl_magic.go).
		kind := ""
		if len(rest) > 1 && magicKind(rest[0]) {
			kind, rest = rest[0], rest[1:]
		}
		if len(rest) > 0 && rest[0] == "at" {
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Use cast at NAME, or cast fire at NAME.")
		}
		return simulation.ActionCast, simulation.ActionArgs{Target: noun(rest), Body: kind}, nil
	case "switch":
		// switch fire, switch to fire (brawl_magic.go).
		if len(rest) > 0 && rest[0] == "to" {
			rest = rest[1:]
		}
		if len(rest) != 1 || !magicKind(rest[0]) {
			return "", args, errors.New("Type switch to fire, water, ice, electric, gas or slop.")
		}
		return simulation.ActionSwitch, simulation.ActionArgs{Body: rest[0]}, nil
	case "power", "fly":
		// power (brawl_magic.go).
		if len(rest) > 0 {
			return "", args, errors.New("Type power. To be somewhere else at once, type teleport to and where.")
		}
		return simulation.ActionPower, args, nil
	case "teleport":
		// teleport to NAME (brawl_magic.go).
		if len(rest) > 0 && rest[0] == "to" {
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Use teleport to, and someone or something you can see.")
		}
		return simulation.ActionPower, simulation.ActionArgs{Target: noun(rest)}, nil
	case "land":
		if len(rest) > 0 {
			return "", args, errors.New("Type land.")
		}
		return simulation.ActionLand, args, nil
	case "grab", "snatch":
		// grab something (brawl_hand.go).
		return simulation.ActionGrab, args, nil
	case "defend", "block", "guard":
		// defend (brawl.go).
		if len(rest) > 0 {
			return "", args, errors.New("Type defend.")
		}
		return simulation.ActionDefend, args, nil
	case "heavy":
		// heavy attack NAME, heavy NAME (brawl.go).
		if len(rest) > 0 && slices.Contains([]string{"attack", "hit", "blow"}, rest[0]) {
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Use heavy attack NAME.")
		}
		return simulation.ActionAttack, simulation.ActionArgs{Target: noun(rest), Body: "heavy"}, nil
	case "attack", "hit", "fight":
		// attack NAME, hit NAME, fight NAME (fight.go).
		if noun(rest) == "" {
			return "", args, errors.New("Use attack NAME.")
		}
		return simulation.ActionAttack, simulation.ActionArgs{Target: noun(rest)}, nil
	case "carry":
		// carry on as NAME, once you've died (carry_on.go).
		if len(rest) < 3 || rest[0] != "on" || rest[1] != "as" {
			return "", args, errors.New("Use carry on as NAME.")
		}
		return simulation.ActionCarryOn, simulation.ActionArgs{Target: strings.Join(rest[2:], " ")}, nil
	case "turn", "accept":
		if phrase := strings.Join(rest, " "); verb == "turn" && (phrase == "the place over" || phrase == "place over" || phrase == "it over") {
			return simulation.ActionRansack, args, nil // brawl_burglars.go
		}
		// turn back time, turn time back, accept (rewind.go).
		if phrase := strings.Join(rest, " "); verb == "turn" && phrase != "back time" && phrase != "time back" || verb == "accept" && phrase != "" && phrase != "the offer" {
			if verb == "turn" {
				return "", args, errors.New("Type turn back time.")
			}
			return "", args, errors.New("Type accept, or turn back time.")
		}
		return simulation.ActionTurnBack, args, nil
	case "refuse":
		if len(rest) != 0 && strings.Join(rest, " ") != "the offer" {
			return "", args, errors.New("Type refuse.")
		}
		return simulation.ActionRefuse, args, nil
	case "shout", "raise":
		// shout, shout for help, raise the alarm (alarm.go).
		if phrase := strings.Join(rest, " "); verb == "shout" && phrase != "" && phrase != "for help" || verb == "raise" && phrase != "the alarm" && phrase != "alarm" {
			return "", args, errors.New("Type shout for help, or raise the alarm.")
		}
		return simulation.ActionShout, args, nil
	case "sleep", "nap":
		// sleep, sleep 10, nap, nap 2 hours (sleep_length.go).
		action := simulation.ActionKind(verb)
		if len(rest) == 2 && (rest[1] == "hours" || rest[1] == "hour") {
			rest = rest[:1]
		}
		switch {
		case len(rest) == 0:
			return action, args, nil
		case len(rest) == 1:
			if minutes, ok := simulation.HoursAsked(rest[0]); ok {
				return action, simulation.ActionArgs{Minutes: minutes}, nil
			}
		}
		if verb == "nap" {
			return "", args, errors.New("Type nap, or nap and a number of hours, beside your bed at home.")
		}
		return "", args, errors.New("Type sleep beside your bed at home, or sleep and a number of hours.")
	case "activity":
		if len(rest) == 1 {
			return simulation.ActionKind("activity-" + rest[0]), args, nil
		}
		return "", args, errors.New("Type activity and its name.")
	case "apply":
		if len(rest) == 0 || strings.Join(rest, " ") == "for work" {
			return simulation.ActionApply, args, nil
		}
		return "", args, errors.New("Type apply for work.")
	case "make":
		if r := strings.Join(rest, " "); r == "" || r == "at bench" || r == "at the bench" {
			return simulation.ActionWork, simulation.ActionArgs{Task: "make"}, nil
		}
		what := strings.Join(rest, " ") // crafting.go
		for _, article := range []string{"a ", "an ", "the "} {
			what = strings.TrimPrefix(what, article)
		}
		return simulation.ActionMake, simulation.ActionArgs{Body: what}, nil
	case "let":
		if strings.Join(rest, " ") == "my character do it" {
			return simulation.ActionWork, simulation.ActionArgs{Stream: "auto"}, nil
		}
		return "", args, errors.New("Type let my character do it.")
	case "work":
		if len(rest) == 1 && slices.Contains([]string{"easy", "hard", "choices", "sort", "check", "press", "left", "right", "game", "more", "stop", "up", "down", "hold", "undo", "1", "2", "3", "4", "5"}, rest[0]) {
			return simulation.ActionWork, simulation.ActionArgs{Stream: rest[0]}, nil
		}
		if strings.Join(rest, " ") == "until something happens" {
			return simulation.ActionWork, simulation.ActionArgs{Until: "shift"}, nil
		}
		if len(rest) == 0 {
			return simulation.ActionWork, args, nil
		}
		return "", args, errors.New("Type work by your station at the workplace, or the work's own words, such as fetch the flour.")
	case "rest", "listen", "search":
		if len(rest) != 0 {
			return "", args, fmt.Errorf("Type %s to spend one turn here.", verb)
		}
		return simulation.ActionKind(verb), args, nil
	case "enter":
		return enterPlace(noun(rest))
	case "travel", "fast":
		// travel to the workplace, fast travel to the bookshop, travel home.
		words := rest
		if verb == "fast" {
			if len(words) == 0 || words[0] != "travel" {
				return "", args, errors.New("Use travel to PLACE. Type places to see where you can go.")
			}
			words = words[1:]
		}
		if len(words) > 0 && words[0] == "to" {
			words = words[1:]
		}
		place := noun(words)
		switch place {
		case "home", "my home", "my house", "house", "my apartment", "apartment", "my van", "van", "basement", "the basement":
			return simulation.ActionTravel, simulation.ActionArgs{Target: "home"}, nil
		case "workplace", "shop":
			if place == "shop" {
				place = "workplace"
			}
			return simulation.ActionTravel, simulation.ActionArgs{Target: "town/" + place}, nil
		}
		if slices.Contains(workplaceKinds, place) { // The starting workplace by its own kind (workplace_name.go).
			return simulation.ActionTravel, simulation.ActionArgs{Target: "town/" + place}, nil
		}
		return "", args, errors.New("Use travel to PLACE. Type places to see where you can go.")
	case "build": // building_site.go
		what := strings.Join(rest, " ")
		if thing, ok := strings.CutPrefix(what, "with "); ok {
			for _, article := range []string{"a ", "an ", "the "} {
				thing = strings.TrimPrefix(thing, article)
			}
			what = "with " + thing
		}
		if what == "again" {
			return simulation.ActionTakeDown, simulation.ActionArgs{Body: what}, nil // building_ruin.go
		}
		return simulation.ActionBuild, simulation.ActionArgs{Body: what}, nil
	case "salvage":
		return simulation.ActionTakeDown, simulation.ActionArgs{Body: "salvage"}, nil
	case "gather": // gathering.go
		if len(rest) == 0 {
			return "", args, errors.New("Gather what? Wood, bark, willow, stone, ore, copper, coal, clay, sand, flax or beeswax, where there is some.")
		}
		return simulation.ActionGather, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "mend": // condition.go
		if part := buildingPart(rest); part != "" { // building_parts.go
			return simulation.ActionMendPart, simulation.ActionArgs{Body: part}, nil
		}
		if noun(rest) == "" {
			return "", args, errors.New("What do you want to mend?")
		}
		return simulation.ActionMend, simulation.ActionArgs{Target: noun(rest)}, nil
	case "see": // teeth.go
		if words := strings.Join(rest, " "); words != "the dentist" && words != "dentist" {
			return "", args, errors.New("Use see the dentist, at the dentist's.")
		}
		return simulation.ActionDentist, args, nil
	case "go", "walk", "move":
		if verb == "move" && len(rest) == 1 && rest[0] == "in" { // building_home.go
			return simulation.ActionMoveIn, args, nil
		}
		if verb == "go" { // go to the dentist with NAME (teeth.go).
			words := strings.Fields(strings.Replace(strings.Join(rest, " "), "to the dentist's with", "to the dentist with", 1))
			if len(words) > 4 && strings.Join(words[:4], " ") == "to the dentist with" && noun(words[4:]) != "" {
				return simulation.ActionGoAlong, simulation.ActionArgs{Target: noun(words[4:])}, nil
			}
		}
		if verb == "go" && len(rest) >= 2 && rest[0] == "in" && rest[1] == "with" { // brawl_trade.go
			if noun(rest[2:]) == "" {
				return "", args, errors.New("Use go in with NAME.")
			}
			return simulation.ActionGoIn, simulation.ActionArgs{Target: noun(rest[2:])}, nil
		}
		if verb == "walk" && len(rest) >= 3 && rest[0] == "out" && rest[1] == "with" {
			if noun(rest[2:]) == "" {
				return "", args, errors.New("Walk out with whom?")
			}
			return simulation.ActionWalkOut, simulation.ActionArgs{Target: noun(rest[2:])}, nil
		}
		if verb == "walk" && len(rest) == 1 && rest[0] == "alone" {
			return simulation.ActionWalkWith, simulation.ActionArgs{Body: "part"}, nil
		}
		if verb != "move" && len(rest) > 0 && rest[0] == "with" {
			if slices.Contains(rest, "to") {
				return "", args, errors.New("Ask them first, as in walk with NAME. Then go where you like, and they'll come along.")
			}
			if slices.Contains(rest, "and") {
				return "", args, errors.New("Ask them one at a time, as in walk with NAME. Each answers for themselves.")
			}
			if noun(rest[1:]) == "" {
				return "", args, errors.New("Walk with whom?")
			}
			return simulation.ActionWalkWith, simulation.ActionArgs{Target: noun(rest[1:])}, nil
		}
		if verb != "move" && len(rest) == 1 && rest[0] == "home" {
			return simulation.ActionGoHome, args, nil
		}
		if verb != "move" && len(rest) > 1 && rest[0] == "to" {
			if toiletWords[noun(rest[1:])] {
				return simulation.ActionToilet, args, nil
			}
			switch noun(rest[1:]) {
			case "work", "my work", "my job":
				return simulation.ActionGoInto, simulation.ActionArgs{Target: "town/work"}, nil
			case "fight night":
				return simulation.ActionGoSpot, simulation.ActionArgs{Body: "boxing"}, nil
			case "my plot", "my post", "my larder":
				return simulation.ActionGoSpot, simulation.ActionArgs{Body: strings.TrimPrefix(strings.Join(rest[1:], " "), "my ")}, nil
			case "field", "sports field", "the sports field":
				return simulation.ActionGoField, args, nil
			}
			if place := noun(rest[1:]); verb == "go" && place != "" && place != "bed" && place != "sleep" {
				return enterPlace(place) // “go to the toy store”: in by its door.
			}
		}
		if verb != "move" && len(rest) > 1 && (rest[0] == "into" || (rest[0] == "out" && rest[1] == "to")) {
			// go into the workplace, go out to the street: a walk through the way in, in one command.
			words := rest[1:]
			if rest[0] == "out" {
				words = rest[2:]
			}
			place := noun(words)
			switch place {
			case "home", "my home", "house", "my house", "apartment", "my apartment", "van", "my van", "basement":
				return simulation.ActionGoHome, args, nil
			case "workplace", "shop", "street":
				if place == "shop" {
					place = "workplace"
				}
				return simulation.ActionGoInto, simulation.ActionArgs{Target: "town/" + place}, nil
			}
			if id := strings.NewReplacer(" ", "-", "'", "", "’", "").Replace(place); place != "" && !strings.Contains(id, "/") {
				// A business on the street, such as the bookshop or the tea room.
				return simulation.ActionGoInto, simulation.ActionArgs{Target: "town/" + id}, nil
			}
			return "", args, errors.New("You can go into a shop, out to the street, or home.")
		}
		if verb != "move" && len(rest) > 0 && (rest[0] == "out" || rest[0] == "outside") && noun(rest[1:]) == "" {
			return simulation.ActionGoOut, args, nil
		}
		if len(rest) > 0 && (rest[0] == "in" || rest[0] == "inside" || rest[0] == "into") {
			return enterPlace(noun(rest[1:]))
		}
		if verb == "walk" && len(rest) > 0 && rest[0] == "to" {
			target := noun(rest[1:])
			if target == "" {
				return "", args, errors.New("Walk to whom or what?")
			}
			return simulation.ActionApproach, simulation.ActionArgs{Target: target}, nil
		}
		if len(rest) != 1 || direction(rest[0]) == "" {
			return "", args, errors.New("Choose north, south, east, west, up or down.")
		}
		return simulation.ActionMove, simulation.ActionArgs{Direction: direction(rest[0])}, nil
	case "give", "hand":
		if len(rest) == 1 && (rest[0] == "in" || rest[0] == "up") {
			return simulation.ActionGiveIn, args, nil // brawl_ring.go
		}
		if i := slices.Index(rest, "to"); verb == "hand" && (noun(rest) == "packets" || i > 0 && noun(rest[:i]) == "packets") { // brawl_trade.go
			if i < 1 || noun(rest[i+1:]) == "" {
				return "", args, errors.New("Use hand the packets to NAME.")
			}
			return simulation.ActionHandOver, simulation.ActionArgs{Target: noun(rest[i+1:])}, nil
		}
		if len(rest) >= 3 && strings.Join(rest[:3], " ") == "my number to" {
			if noun(rest[3:]) == "" {
				return "", args, errors.New("Use give my number to NAME.")
			}
			return simulation.ActionSpeak, simulation.ActionArgs{Target: noun(rest[3:]), Speech: simulation.OfferPhoneNumber}, nil
		}
		if i := slices.Index(rest, "to"); i > 0 {
			args.Target, args.Container = noun(rest[:i]), noun(rest[i+1:])
		}
		if args.Target == "" || args.Container == "" {
			return "", simulation.ActionArgs{}, errors.New("Use give ITEM to NAME, or give my number to NAME.")
		}
		return simulation.ActionGive, args, nil
	case "read":
		if noun(rest) == "" {
			return simulation.ActionStudy, args, nil
		}
		return simulation.ActionRead, simulation.ActionArgs{Target: noun(rest)}, nil
	case "study":
		if noun(rest) != "" {
			return "", args, errors.New("Just type study.")
		}
		return simulation.ActionStudy, args, nil
	case "yard":
		return simulation.ActionYard, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "care":
		return simulation.ActionCare, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "jobs":
		return simulation.ActionJobs, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "funeral":
		return simulation.ActionFuneral, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "drill":
		return simulation.ActionDrill, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "herbs":
		return simulation.ActionHerbs, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "flowers":
		return simulation.ActionFlowers, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "plot":
		return simulation.ActionPlot, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "garden":
		return simulation.ActionGarden, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "pet":
		return simulation.ActionPet, simulation.ActionArgs{Body: strings.Join(rest, " ")}, nil
	case "bugs":
		args.Body = strings.Join(rest, " ")
		return simulation.ActionBugs, args, nil
	case "toilet", "loo", "lavatory":
		if len(rest) != 0 {
			return "", args, errUnknownCommand
		}
		return simulation.ActionToilet, args, nil
	case "borrow":
		if len(rest) > 0 && rest[0] == "from" {
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Who do you want to ask for a loan?")
		}
		return simulation.ActionBorrow, simulation.ActionArgs{Target: noun(rest)}, nil
	case "repay", "pay":
		if phrase := strings.Join(rest, " "); verb == "pay" && (phrase == "" || phrase == "up") {
			return simulation.ActionPayUp, args, nil // brawl_rackets.go
		}
		if verb == "pay" {
			if len(rest) == 0 || rest[0] != "back" {
				return "", args, errUnknownCommand
			}
			rest = rest[1:]
		}
		if noun(rest) == "" {
			return "", args, errors.New("Who do you want to pay back?")
		}
		return simulation.ActionRepay, simulation.ActionArgs{Target: noun(rest)}, nil
	case "buy":
		if len(rest) >= 3 && rest[0] == "on" && rest[1] == "the" && rest[2] == "quiet" { // brawl_trade.go
			if len(rest) < 5 || rest[3] != "from" || noun(rest[4:]) == "" {
				return "", args, errors.New("Use buy on the quiet from NAME.")
			}
			return simulation.ActionBuyQuiet, simulation.ActionArgs{Target: noun(rest[4:])}, nil
		}
		if len(rest) > 0 && (rest[0] == "lockpick" || rest[0] == "lockpicks") && slices.Contains(rest, "from") { // brawl_locks.go
			if rest[1] != "from" || noun(rest[2:]) == "" {
				return "", args, errors.New("Use buy lockpicks from NAME.")
			}
			return simulation.ActionAskPicks, simulation.ActionArgs{Target: noun(rest[2:])}, nil
		}
		if noun(rest) == "" {
			return "", args, errors.New("What do you want to buy?")
		}
		return simulation.ActionBuy, simulation.ActionArgs{Target: noun(rest)}, nil
	case "eat", "drink":
		if noun(rest) == "" {
			return "", args, fmt.Errorf("What do you want to %s?", verb)
		}
		return simulation.ActionEat, simulation.ActionArgs{Target: noun(rest)}, nil
	case "use":
		if noun(rest) == "" {
			return "", args, errors.New("What do you want to use?")
		}
		if toiletWords[noun(rest)] {
			return simulation.ActionToilet, args, nil
		}
		return simulation.ActionUse, simulation.ActionArgs{Target: noun(rest)}, nil
	case "look":
		if strings.Join(rest, " ") == "for wildlife" {
			return simulation.ActionWildlife, args, nil
		}
		if strings.Join(rest, " ") == "for bugs" {
			return simulation.ActionBugs, args, nil // bugs.go
		}
		if len(rest) < 2 || rest[0] != "in" || noun(rest[1:]) == "" {
			return "", args, errUnknownCommand
		}
		return simulation.ActionUse, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "sing": // By the inn's fire (fireside.go). Anything else is read above, as singing.
		return simulation.ActionSong, args, nil
	case "tell":
		if words := strings.Join(rest, " "); words == "a story" || words == "story" {
			return simulation.ActionStory, args, nil
		}
		if who, topic, ok := about(rest); ok {
			return simulation.ActionSpeak, simulation.ActionArgs{Target: who, Speech: simulation.SpeechLine{Intent: simulation.TellAboutIntent, Topic: simulation.ByName + topic}}, nil
		}
		return "", args, errors.New("Use tell NAME about SOMEONE.")
	case "meet":
		if at := slices.Index(rest, "play"); at > 1 && rest[at-1] == "to" && noun(rest[:at-1]) != "" { // simulation/meet_to_play.go
			if piece, when, place, ok := simulation.MeetWords(strings.Join(rest[at+1:], " ")); ok {
				return simulation.ActionMeetPlay, simulation.ActionArgs{Target: noun(rest[:at-1]), Body: piece, Until: when, Place: place}, nil
			}
		}
		return "", args, errors.New("Use meet NAME to play PIECE tonight at home. It can be this afternoon, tonight, tomorrow afternoon or tomorrow evening, at home or here.")
	case "ask":
		if at := slices.Index(rest, "play"); at > 1 && rest[at-1] == "to" && at+1 < len(rest) && noun(rest[:at-1]) != "" { // simulation/playing_together.go
			return simulation.ActionAskPlay, simulation.ActionArgs{Target: noun(rest[:at-1]), Body: strings.Join(rest[at+1:], " ")}, nil
		}
		if who, topic, ok := about(rest); ok && strings.Join(rest[len(rest)-3:], " ") != askNews {
			return simulation.ActionSpeak, simulation.ActionArgs{Target: who, Speech: simulation.SpeechLine{Intent: simulation.AskAboutIntent, Topic: simulation.ByName + topic}}, nil
		}
		if len(rest) >= 4 && strings.Join(rest[len(rest)-3:], " ") == askNews && noun(rest[:len(rest)-3]) != "" {
			// Asking someone what they've seen, as “what's good, NAME?” says too (words.go).
			return simulation.ActionSpeak, simulation.ActionArgs{Target: noun(rest[:len(rest)-3]), Speech: simulation.NewsLine}, nil
		}
		if len(rest) >= 4 && strings.Join(rest[len(rest)-3:], " ") == "for a hand" && noun(rest[:len(rest)-3]) != "" {
			return simulation.ActionAskHand, simulation.ActionArgs{Target: noun(rest[:len(rest)-3])}, nil // A coworker on shift (shift_moments.go).
		}
		if len(rest) < 4 || strings.Join(rest[len(rest)-3:], " ") != "for their number" || noun(rest[:len(rest)-3]) == "" {
			return "", args, errors.New("Use ask NAME for their number.")
		}
		return simulation.ActionSpeak, simulation.ActionArgs{Target: noun(rest[:len(rest)-3]), Speech: simulation.AskPhoneNumber}, nil
	case "talk":
		if len(rest) < 2 || rest[0] != "to" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use talk to NAME.")
		}
		if noun(rest[1:]) == "table" || noun(rest[1:]) == "group" {
			return simulation.ActionAskTable, simulation.ActionArgs{Target: "group"}, nil
		}
		return simulation.ActionSpeak, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "greet":
		if noun(rest) == "" {
			return "", args, errors.New("Use greet NAME.")
		}
		return simulation.ActionGreet, simulation.ActionArgs{Target: noun(rest)}, nil
	case "introduce":
		if len(rest) < 3 || rest[0] != "yourself" || rest[1] != "to" || noun(rest[2:]) == "" {
			return "", args, errors.New("Use introduce yourself to NAME.")
		}
		return simulation.ActionIntroduce, simulation.ActionArgs{Target: noun(rest[2:])}, nil
	case "pack": // chain_parts.go
		if name := noun(rest); name != "goods" && name != "the goods" {
			return "", args, errors.New("Use pack the goods, at work, when it's yours to do.")
		}
		return simulation.ActionChainPart, simulation.ActionArgs{Body: "pack"}, nil
	case "put":
		if phrase := strings.TrimPrefix(strings.Join(rest, " "), "the "); phrase == "goods out" {
			return simulation.ActionChainPart, simulation.ActionArgs{Body: "put out"}, nil
		}
		if phrase := strings.Join(rest, " "); phrase == "on my glasses" || phrase == "my glasses on" || phrase == "on glasses" { // glasses.go
			return simulation.ActionWearGlasses, simulation.ActionArgs{Body: "on"}, nil
		}
		if name := strings.Join(rest, " "); name == "my name down" || name == "your name down" {
			return simulation.ActionEnterRing, args, nil // brawl_ring.go
		}
		if len(rest) > 1 && rest[0] == "away" {
			return simulation.ActionPutAway, simulation.ActionArgs{Target: noun(rest[1:])}, nil // brawl_arms.go
		}
		i := slices.IndexFunc(rest, func(w string) bool { return w == "in" || w == "into" })
		if i >= 0 {
			args.Target, args.Container = noun(rest[:i]), noun(rest[i+1:])
		}
		if args.Target == "" || args.Container == "" {
			return "", simulation.ActionArgs{}, errors.New("Use put ITEM in CONTAINER.")
		}
		return simulation.ActionPut, args, nil
	case "pick":
		if phrase := strings.Join(rest, " "); phrase == "the chest" || phrase == "chest" || phrase == "the lock of the chest" || phrase == "the chest's lock" { // brawl_chests.go
			return simulation.ActionOpenChest, simulation.ActionArgs{Body: "pick"}, nil
		}
		if len(rest) > 1 && (rest[0] == "the" || rest[0] == "a") && rest[1] == "lock" { // brawl_locks.go
			if len(rest) < 4 || rest[2] != "of" && rest[2] != "on" || noun(rest[3:]) == "" {
				return "", args, errors.New("Use pick the lock of DOOR, beside it.")
			}
			return simulation.ActionPickLock, simulation.ActionArgs{Target: noun(rest[3:])}, nil
		}
		if len(rest) == 0 || rest[0] != "up" {
			return "", args, errors.New("Use pick up NAME.")
		}
		verb, rest = "take", rest[1:]
	case "get":
		verb = "take"
	case "discreetly", "quietly":
		if len(rest) == 0 || rest[0] != "take" || noun(rest[1:]) == "" {
			return "", args, errors.New("Use discreetly take NAME.")
		}
		return simulation.ActionDiscreetTake, simulation.ActionArgs{Target: noun(rest[1:])}, nil
	case "open", "close", "take", "drop", "examine", "water", "harvest", "call":
		if verb == "take" && len(rest) > 0 && (rest[0] == "down" || len(rest) < 4 && rest[len(rest)-1] == "down") {
			what := strings.Join(slices.DeleteFunc(slices.Clone(rest), func(w string) bool {
				return slices.Contains([]string{"down", "the", "a", "an", "this", "that", "it", "my", "building"}, w)
			}), " ")
			switch what { // building_ruin.go
			case "":
			case "house", "home", "cottage", "flat", "place":
				what = "house"
			case "shop", "store", "business": // Any other word is the place's own name, or a house's number.
				what = "shop"
			}
			return simulation.ActionTakeDown, simulation.ActionArgs{Body: what}, nil
		}
		if verb == "take" && len(rest) > 1 && (rest[0] == "a" || rest[0] == "the") && rest[1] == "room" { // inn.go
			if len(rest) == 2 {
				return simulation.ActionInnRoom, args, nil
			}
			if rest[2] == "with" && len(rest) > 3 {
				return simulation.ActionInnRoom, simulation.ActionArgs{Target: noun(rest[3:])}, nil
			}
		}
		if phrase := strings.Join(rest, " "); verb == "take" && (phrase == "off my glasses" || phrase == "my glasses off" || phrase == "off glasses") {
			return simulation.ActionWearGlasses, simulation.ActionArgs{Body: "off"}, nil // glasses.go
		}
	default:
		return "", args, errUnknownCommand
	}
	args.Target = noun(rest)
	if args.Target == "" {
		return "", args, fmt.Errorf("What do you want to %s?", verb)
	}
	return simulation.ActionKind(verb), args, nil
}

// waitTimes names the times of day a player can wait for on the minute clock.
var waitTimes = map[string]string{
	"early morning": "early morning", "dawn": "early morning", "morning": "morning",
	"noon": "around noon", "midday": "around noon", "afternoon": "afternoon",
	"evening": "evening", "late evening": "late evening", "night": "night", "nightfall": "night",
}

const longWaitUsage = "Use wait, wait 30, wait an hour, wait until noon or wait until 7pm."

// parseLongWait reads wait 30, wait for 30 minutes, wait an hour, wait 2 hours
// and wait until noon. Minutes count turns.
func parseLongWait(rest []string) (simulation.ActionKind, simulation.ActionArgs, error) {
	if rest[0] == "until" || rest[0] == "till" {
		when := strings.Join(rest[1:], " ")
		when = strings.TrimPrefix(strings.TrimPrefix(when, "the "), "it is ")
		until, ok := waitTimes[when]
		if !ok {
			until, _, ok = clockTime(strings.TrimPrefix(when, "at ")) // clock.go
		}
		if !ok {
			return "", simulation.ActionArgs{}, errors.New("Wait until a time, such as 7pm or 19:00, or until early morning, morning, noon, afternoon, evening, late evening or night.")
		}
		return simulation.ActionWait, simulation.ActionArgs{Until: until}, nil
	}
	if rest[0] == "for" {
		rest = rest[1:]
	}
	if len(rest) == 0 || len(rest) > 2 {
		return "", simulation.ActionArgs{}, errors.New(longWaitUsage)
	}
	count := 0
	switch rest[0] {
	case "a", "an", "one":
		count = 1
	default:
		n, err := strconv.Atoi(rest[0])
		if err != nil || n < 1 {
			return "", simulation.ActionArgs{}, errors.New(longWaitUsage)
		}
		count = n
	}
	unit := "minutes"
	if len(rest) == 2 {
		unit = rest[1]
	} else if count == 1 && (rest[0] == "a" || rest[0] == "an") {
		return "", simulation.ActionArgs{}, errors.New(longWaitUsage)
	}
	switch unit {
	case "minute", "minutes", "min", "mins", "turn", "turns":
	case "hour", "hours":
		count *= 60
	default:
		return "", simulation.ActionArgs{}, errors.New(longWaitUsage)
	}
	return simulation.ActionWait, simulation.ActionArgs{Minutes: count}, nil
}

// writePlaces lists the entrances the player has been through, which are the
// places they can fast travel to.
func writePlaces(out io.Writer, scene simulation.Scene) {
	if len(scene.Places) == 0 {
		fmt.Fprintln(out, "You haven't been into anywhere yet.")
	} else {
		fmt.Fprintln(out, "Places you've been")
		for _, place := range scene.Places {
			fmt.Fprintln(out, "  "+place)
		}
	}
	if scene.FastTravel {
		fmt.Fprintln(out, "Type travel to NAME to fast travel to a place's entrance from anywhere.")
	} else {
		fmt.Fprintf(out, "There is no fast travel on %s.\n", strings.ReplaceAll(scene.Difficulty, "-", " "))
	}
}

// writeTasks lists the requests the player has heard and not yet done.
func writeTasks(out io.Writer, tasks, done []string) {
	switch {
	case len(tasks) > 0:
		fmt.Fprintln(out, "What people have asked you for")
		for _, task := range tasks {
			fmt.Fprintln(out, "  "+task)
		}
	case len(done) > 0:
		fmt.Fprintln(out, "Nobody is waiting on you for anything now.")
	default:
		fmt.Fprintln(out, "Nobody has asked you for anything.")
	}
	if len(done) > 0 {
		fmt.Fprintln(out, "What you've done for people")
		for _, d := range done {
			fmt.Fprintln(out, "  "+d)
		}
	}
}

// byMapTag reads a number from the map's name tags as the person it stands
// for: "examine 2", "talk to 1", "walk to 3" (the owner, 14 December 2026).
// Only after a word that takes a person, so "wait 2", "nap 2" and "call 999"
// keep their numbers. Where several people share the number, the first is
// meant; the game's usual "which one?" handles the rest.
func (s townSession) byMapTag(line string) (string, bool) {
	words := strings.Fields(line)
	if len(words) < 2 || s.observe == nil || words[0] == "travel" || words[0] == "fast" {
		return "", false // Travel's numbers are the town map's places (town_map.go).
	}
	tag := words[len(words)-1]
	if len(tag) != 1 || tag[0] < '1' || tag[0] > '9' {
		return "", false
	}
	switch words[len(words)-2] {
	case "examine", "to", "at", "with", "attack", "arrest", "accuse", "from", "befriend", "follow", "hug", "tail", "confront":
	default:
		return "", false
	}
	scene, err := s.observe() // Free: what's already in view.
	if err != nil {
		return "", false
	}
	for _, p := range scene.People {
		if p.Tag == tag {
			return strings.Join(append(words[:len(words)-1], strings.ToLower(p.Name)), " "), true
		}
	}
	return "", false
}

// townMapText lays out the town map (town_map.go): each street on its own
// line, the main one first and the side streets under it, with the numbered
// places the character has been into. Plain words, so a screen reader reads
// it as it stands.
func townMapText(scene simulation.Scene) string {
	m := scene.TownMap
	if m == nil {
		return "There's no map of this place."
	}
	lines := []string{"The town"}
	for _, st := range m.Streets {
		line := "  " + st.Name
		if !st.Main {
			line = "    off it, " + st.Name
		}
		if st.Here {
			line += " (you're here)"
		}
		var places []string
		for _, p := range st.Places {
			name := p.Tag + " " + p.Name
			if p.Here {
				name += " (you're in it)"
			}
			places = append(places, name)
		}
		if len(places) > 0 {
			line += ": " + strings.Join(places, " · ")
		}
		lines = append(lines, line)
	}
	lines = append(lines, "  The sports field is at the far end of "+m.Streets[0].Name+".")
	if scene.FastTravel {
		lines = append(lines, "Type travel to a number, or a place's name, to go there.")
	}
	return strings.Join(lines, "\n")
}

// travelOnMap reads "travel to 3" or "travel to the post office" as a place
// on the town map, which fast travel takes by its reference.
func (s townSession) travelOnMap(line string) (string, bool) {
	rest, ok := strings.CutPrefix(line, "travel ")
	if !ok {
		rest, ok = strings.CutPrefix(line, "fast travel ")
	}
	if !ok || s.observe == nil {
		return "", false
	}
	rest = strings.TrimPrefix(strings.TrimPrefix(rest, "to "), "the ")
	scene, err := s.observe()
	if err != nil || scene.TownMap == nil {
		return "", false
	}
	for _, st := range scene.TownMap.Streets {
		for _, p := range st.Places {
			if rest == p.Tag || rest == strings.TrimPrefix(strings.ToLower(p.Name), "the ") {
				return p.Ref, true
			}
		}
	}
	return "", false
}

// enterPlace is entering somewhere by name: the same walk there as go into.
// With no name, it's the doorway the player stands at.
func enterPlace(place string) (simulation.ActionKind, simulation.ActionArgs, error) {
	switch place {
	case "", "workplace", "shop":
		return simulation.ActionEnter, simulation.ActionArgs{}, nil
	}
	return parseTownAction(append([]string{"go", "into"}, strings.Fields(place)...))
}

// magicKind reports a kind of magic by its name (brawl_magic.go).
func magicKind(word string) bool {
	return slices.Contains([]string{"fire", "water", "ice", "electric", "gas", "slop"}, word)
}

// buildingPart is the part of a building these words name, or "".
func buildingPart(words []string) string {
	part := strings.TrimPrefix(strings.Join(words, " "), "the ")
	if part == "door" || part == "window" || part == "wall" || part == "roof" || part == "chimney" {
		return part
	}
	return ""
}
