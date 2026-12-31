// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/mattn/go-isatty"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
	"github.com/dgang0404/slop-town/internal/view"
)

// runTown shows the actor view after each committed action.
// The command is `sloptown town`. `sloptown town` is the older name and does the same thing.
// newGameTown is the size of a new game played without -town. The tests use
// a village, which is quicker to make (new_game_test.go).
var newGameTown = simulation.TownLarge

func runTown(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return playTown(args, "", stdin, stdout, stderr)
}

// playTown is the town command. With a folder of saves, the player first
// chooses which of them to play, or a new one (release.go).
func playTown(args []string, saves string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown town", flag.ContinueOnError)
	flags.SetOutput(stderr)
	seed := flags.Int64("seed", 42, "town layout seed")
	path := flags.String("db", "", "optional SQLite save file")
	timeline := flags.String("timeline", "main", "saved timeline")
	batch := flags.String("batch", "", "repeat the same batch ID to retry its ordered requests")
	play := flags.Bool("play", false, "read one player command per line")
	markedPath := flags.String("marked", "", "with -play, also write a marked copy of the session to this file for developers: where each sentence came from, the filled slots, and each turn's time (docs/printouts)")
	echo := flags.Bool("echo", false, "with -play, print each command as it's read, so the output reads as a transcript of the session")
	mapView := flags.Bool("view", false, "with -play, also show the game as a map on a local web page that follows it, where you can play too (map_view.go)")
	pretty := flags.Bool("pretty", false, "lay turns out tidily, grouped by place with bullets, even when not in a terminal (it's on in one)")
	full := flags.Bool("full", false, "show a full scene and grid after each positional action")
	var style string
	flags.Func("narration", "choose brief or story narration in play", func(value string) error {
		if !validNarration(value) {
			return errors.New("choose brief or story")
		}
		style = value
		return nil
	})
	difficulty := flags.String("difficulty", simulation.Medium, "easy, medium, hard, super-hard, super-duper-hard, super-duper-duper-hard or super-duper-duper-duper-hard, when creating a new timeline; from hard there are no take-backs, and from super-hard each prompt has a real-time limit")
	background := flags.String("background", "", "who you are when making a new timeline: drifter, local, newcomer, traveler or visitor; the seed picks if not given")
	reason := flags.String("reason", "", "why you're in town when making a new timeline: family, fresh-start, letter, passing-through, quiet or work, or for a local born-here or back-home; the seed picks if not given")
	var mods, you []string
	flags.Func("you", "who you are when making a new timeline, as the new-game menu takes it, such as -you \"name Ana Kim\" or -you \"attraction women\"; repeat it for more; the seed picks the rest", func(asked string) error {
		you = append(you, asked)
		return nil
	})
	flags.Func("mod", "a content pack to make a new timeline with: its ID, found in mods/ or content/, or its directory; repeat to stack packs, and the packs they depend on are loaded too", func(dir string) error {
		mods = append(mods, dir)
		return nil
	})
	var town, townChoice, foodChoice string
	var population int
	flags.Func("town", fmt.Sprintf("the size of town to make a new timeline with: village, town, large, city, or a number of residents from %d to %d; a large town if not given", simulation.MinPopulation, simulation.MaxPopulation), func(choice string) error {
		var err error
		town, population, err = simulation.ParseTown(choice)
		townChoice = choice
		return err
	})
	vegan := false
	flags.Func("food", "the food in a new timeline: everything, or vegan for a town where all of it is; everything if not given", func(choice string) error {
		if choice != "everything" && choice != "vegan" {
			return errors.New("choose everything or vegan")
		}
		vegan, foodChoice = choice == "vegan", choice
		return nil
	})
	var eraPick, climatePick string
	flags.Func("era", "when a new town is set: historical, present or future, or one of its settings, such as twenties or colony; the seed picks if not given", func(choice string) error {
		if !knownEra(choice) { // era_climate.go
			return errors.New("choose " + strings.Join(eraValues(), ", "))
		}
		eraPick = choice
		return nil
	})
	flags.Func("climate", "a new town's climate: "+strings.Join(simulation.Climates(), ", ")+"; the seed picks if not given", func(choice string) error {
		if !slices.Contains(simulation.Climates(), choice) {
			return errors.New("choose " + strings.Join(simulation.Climates(), ", "))
		}
		climatePick = choice
		return nil
	})
	rowdy := flags.String("rowdiness", "", "how rough a new town is, with the brawler's pack: calm, rowdy or wild; rowdy if not given")
	var regionPick string
	flags.Func("region", "a new town's region: "+strings.Join(simulation.Regions(), " or ")+"; the seed picks if not given", func(choice string) error {
		if !slices.Contains(simulation.Regions(), choice) {
			return errors.New("choose " + strings.Join(simulation.Regions(), " or "))
		}
		regionPick = choice
		return nil
	})
	var yearPick, startsPick string
	flags.Func("year", "how long a new town's year is: "+strings.Join(yearWords(), ", ")+", for that long to each season; 365 days if not given", func(choice string) error {
		if !slices.Contains(yearWords(), choice) { // year_choice.go
			return errors.New("choose " + strings.Join(yearWords(), ", "))
		}
		yearPick = choice
		return nil
	})
	flags.Func("starts", "the season a new town starts in: "+strings.Join(startWords(), ", ")+"; spring if not given", func(choice string) error {
		if !slices.Contains(startWords(), choice) {
			return errors.New("choose " + strings.Join(startWords(), ", "))
		}
		startsPick = choice
		return nil
	})
	businesses := -1
	flags.Func("businesses", "how many businesses besides the starting workplace a new town made with -town has; the seed picks if not given", func(value string) error {
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 {
			return errors.New("a number of businesses, 0 or more")
		}
		businesses = n
		return nil
	})
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: sloptown town [-seed N] [-town village|town|large|city|N [-businesses N]] [-difficulty LEVEL] [-era WHEN] [-climate cold|temperate|hot|dry|wet] [-region english|midwest] [-year month|fortnight|week] [-starts SEASON] [-food everything|vegan] [-background WHO] [-reason WHY] [-you \"WORD CHOICE\"] [-mod PACK] [-db PATH] [-timeline NAME] [-batch ID] [-play [-narration brief|story] | [-full] ACTION ...]")
		fmt.Fprintln(stderr, "sloptown town is the older name for this command.")
		fmt.Fprintln(stderr, "Actions: wait | rest | listen | work | move DIRECTION | open NAME | close NAME | knock NAME | examine NAME | water NAME | harvest NAME | take NAME | discreet_take NAME | drop NAME | put ITEM CONTAINER | introduce PERSON | approach NAME | hide NAME | emerge | post PERSON MESSAGE | read_letter | call NAME_OR_NUMBER")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	chosen := map[string]string{} // The flags given, for the new-game menu to start from.
	flags.Visit(func(f *flag.Flag) { chosen[f.Name] = f.Value.String() })
	chosen["town"], chosen["food"] = townChoice, map[bool]string{true: "vegan", false: foodChoice}[vegan]
	if *play && (flags.NArg() != 0 || *full) {
		flags.Usage()
		return 2
	}
	if style != "" && !*play {
		fmt.Fprintln(stderr, "-narration requires -play")
		return 2
	}
	if style == "" {
		style = "brief"
	}
	var marked *markedCopy
	if *markedPath != "" {
		if !*play {
			fmt.Fprintln(stderr, "-marked requires -play")
			return 2
		}
		file, err := os.Create(*markedPath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer file.Close()
		marked = newMarkedCopy(stdout, file)
		stdout = marked
		simulation.SetTrace(marked.record)
		simulation.Note = marked.note
		defer func() { simulation.SetTrace(nil); simulation.Note = nil; marked.close() }()
	}
	if town == "" {
		town = newGameTown // The owner's decision of 13 December 2026: real games are big towns.
	}
	scope := simulation.Scope{WorldID: "town", TimelineID: *timeline}
	setup := simulation.TownSetup{Workplace: workplaceCatalog, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, PlayerRoles: lexicon.PlayerRoles, PlayerReasons: lexicon.PlayerReasons, CastIdentity: lexicon.CastIdentity, Identities: lexicon.Identities, Difficulty: *difficulty, Town: town, Population: population, Vegan: vegan, Climate: climatePick, Background: *background, Reason: *reason,
		Businesses: max(businesses, 0), BusinessesChosen: businesses >= 0}
	setup.Era, setup.Setting = splitEra(eraPick) // era_climate.go
	setup.Region, setup.RegionPlaces = regionPick, lexicon.RegionPlaces
	setup.SeasonDays, setup.Starts = seasonDays(yearPick), startsPick // year_choice.go
	setup.Rowdiness, setup.Songs = *rowdy, townSongs                  // songs.go
	if len(mods) > 0 {
		dirs, err := content.Resolve(mods)
		if err != nil {
			fmt.Fprintln(stderr, "content pack:", err)
			return 1
		}
		lists, err := content.ComposeWithWords(dirs, lexicon.Pattern)
		if err != nil {
			fmt.Fprintln(stderr, "content pack:", err)
			return 1
		}
		setup.Content = lists
	}
	self := newGamePicks{packs: mods} // you_menu.go
	if err := self.askYou(you); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	setup.Self = &self.self
	const player = "town/player"
	var session townSession
	session.turn, session.scope = &turnLeft{}, scope
	if *play {
		session.mouse = &mouseSetting{page: *mapView}
		if f, ok := terminalFile(stdout); ok && isatty.IsTerminal(f.Fd()) && supportsBold(f) && !*echo {
			session.screen = &screenRows{Writer: stdout, cols: func() int { return columns(f) }}
			stdout = session.screen
		}
	}
	session.waits = &waitLeft{}
	session.savePath, session.player = *path, player
	session.echo = *echo
	session.marked = marked
	if !*full {
		file, isFile := terminalFile(stdout)
		inTerminal := isFile && isatty.IsTerminal(file.Fd()) // A real terminal, not a pipe or a file.
		session.narrator = &turnNarrator{bold: terminalBold(stdout), style: style, pretty: *pretty || inTerminal, animate: inTerminal && os.Getenv("SLOPTOWN_ANIMATIONS") != "off"}
		if *play && session.narrator.pretty {
			input, ok := stdin.(*os.File)
			session.narrator.notices = &walkNotices{interactive: inTerminal && ok && isatty.IsTerminal(input.Fd()) && !*echo}
		}
	}
	var submit func(simulation.Proposal, *simulation.CommandInput) (simulation.Turn, error)
	request := 1
	requestID := func() string { return *batch + "/" + strconv.Itoa(request) }
	if contentNeedsAdult(setup.Content) {
		if err := ensureAdult(true, *play, stdin, stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	} else if *path != "" && !newGame(*path) {
		if saved, err := storage.ReadTown(*path, scope); err == nil && contentNeedsAdult(saved.Content) {
			if err := ensureAdult(true, *play, stdin, stdout); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			fmt.Fprintf(stdout, "This save was made with: %s.\n", strings.Join(saved.Content.AdultPacks, ", "))
		}
	}
	physicalOutput := stdout
	var page *mapServer
	if *play && *mapView {
		// The page is up before the town is made, so its buttons can start the
		// game too (docs/plans/terminal.md, C8).
		session.web = &mapOutput{Terminal: view.NewTerminal(), physical: stdout, plain: !terminalBold(stdout)}
		session.web.SetStyle(readStyle()) // font.go
		var err error
		if page, err = startMap(session.web.Terminal); err != nil {
			fmt.Fprintln(stderr, "The page couldn't start:", err)
			if saves == "" {
				return 1
			}
			session.web = nil // The terminal is enough to play in.
			session.mouse.page = false
		}
	}
	if page != nil {
		defer page.stop()
		file, isFile := terminalFile(stdout)
		if isFile && isatty.IsTerminal(file.Fd()) && !*echo && openBrowser(page.address) == nil {
			fmt.Fprintf(physicalOutput, "The game is opening in your web browser. It follows what you do here, and you can play in either. If it doesn't appear, open %s.\n", page.address)
		} else {
			fmt.Fprintf(physicalOutput, "The map of your game is at %s. Open it in a web browser: it follows what you do here, and you can play there too.\n", page.address)
		}
		stdout = session.web
	}
	if *play {
		session.input = newLineInput(stdin, stdout, session.web)
		defer session.input.close()
		if *echo {
			session.input.plain()
		}
	}
	if saves != "" {
		session.input.launched = true
		chosen, ok, err := chooseGame(saves, session.input, stdout)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !ok {
			return 0
		}
		*path, session.savePath = chosen, chosen
		if !newGame(chosen) {
			if saved, err := storage.ReadTown(chosen, scope); err == nil && contentNeedsAdult(saved.Content) && !adultRemembered() {
				if yes, err := confirmAdult(session.input, stdout); err != nil || !yes {
					fmt.Fprintln(stdout, "This game stays closed until you confirm you are 18 or over.")
					return 0
				}
			}
		}
	}
	var took time.Duration // To make a new town; none for one that's loaded.
	loaded := !newGame(*path)
	if *play && setup.Town != "" && newGame(*path) {
		var err error
		picks := newGamePicks{seed: *seed, era: eraPick, climate: climatePick, region: regionPick, year: yearPick, starts: startsPick, rowdy: *rowdy, difficulty: chosen["difficulty"], food: chosen["food"], background: *background, reason: *reason, town: chosen["town"], businesses: businesses, packs: mods, self: self.self, setup: &setup}
		*seed, session.firstLine, err = picks.newGame(scope, session.input, stdout, *echo) // The new-game menu (new_game.go), then the preview.
		took = picks.took
		session.figurePick = picks.figure // Kept in the save once it's there (figure.go).
		if errors.Is(err, errLeft) {
			return 0 // Closed at the preview: nothing was begun, so nothing is saved.
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if *play {
		session.input.hint()
	}
	if *path == "" {
		c, err := setup.NewCoordinator(scope, *seed)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if stageHook != nil { // The talk printouts' scene (talk_printouts.go).
			if err := stageHook(c, player); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
		}
		session.observe = func() (simulation.Scene, error) { return c.Scene(player) }
		session.dialogue = func(listener string) ([]simulation.DialogueChoice, error) { return c.DialogueChoices(player, listener) }
		session.table = func() ([]simulation.DialogueChoice, error) { return c.TableChoices(player) }
		session.journal = func() ([]simulation.JournalEntry, error) { return c.Journal(player) }
		session.liveTown = c.Town
		if session.narrator != nil {
			session.narrator.town = c.Town()
		}
		session.accounts = func() ([]simulation.HeardAccount, error) { return c.Accounts(player) }
		session.available = func() ([]simulation.ActionOption, error) { return c.AvailableActions(player) }
		submit = func(p simulation.Proposal, _ *simulation.CommandInput) (simulation.Turn, error) {
			return c.SubmitTurn(player, p), nil
		}
	} else {
		session.liveTown = func() *simulation.Town {
			b, err := storage.ReadTown(*path, scope)
			if err != nil {
				return nil
			}
			return b
		}
		if session.narrator != nil {
			session.narrator.town = session.liveTown()
		}
		session.observe = func() (simulation.Scene, error) {
			return storage.OpenTownSceneWithSetup(*path, scope, *seed, player, setup)
		}
		session.dialogue = func(listener string) ([]simulation.DialogueChoice, error) {
			return storage.TownDialogueChoices(*path, scope, player, listener)
		}
		session.table = func() ([]simulation.DialogueChoice, error) { return storage.TownTableChoices(*path, scope, player) }
		session.journal = func() ([]simulation.JournalEntry, error) { return storage.TownJournal(*path, scope, player) }
		session.accounts = func() ([]simulation.HeardAccount, error) { return storage.TownAccounts(*path, scope, player) }
		session.available = func() ([]simulation.ActionOption, error) { return storage.TownActions(*path, scope, player) }
		submit = func(p simulation.Proposal, input *simulation.CommandInput) (simulation.Turn, error) {
			return storage.SubmitTownTurn(*path, scope, player, p, input)
		}
		if *batch != "" && *play {
			session.recall = func() (*simulation.Receipt, error) { return storage.TownReceipt(*path, scope, player, requestID()) }
		}
	}
	if *batch == "" {
		*batch = rand.Text()
	}
	if *play && marked == nil && !*echo {
		session.braces = &slotBraces{} // Before the first look, so its words are known too (slots.go).
		useSaveSettings(*path)         // Its own settings, or the last used (save_settings.go).
		if session.web != nil {
			session.web.SetStyle(readStyle())
		}
		if slotsWanted() {
			session.braces.set(true)
		}
		defer func() {
			if session.braces.showing() {
				session.braces.set(false)
			}
		}()
	}
	if *play && marked == nil && !*echo {
		session.tips = &tipSwitch{off: readStyle().Tips == "off"}
		session.clock = &clockSetting{twelve: clockWanted()} // clock.go
	}
	scene, err := session.observe()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *play && marked == nil && !*echo {
		useSaveSettings(*path) // A new game is saved now: it keeps the settings it began with.
		if loaded {
			tellMadeIn(stdout, *path) // make_time.go
		} else {
			keepMadeIn(*path, took)
		}
	}
	if *play {
		// Everything from the first look on writes here, so the townsfolk's
		// names read as names everywhere.
		if session.web != nil || terminalBold(stdout) {
			session.paints = &paints{on: coloursWanted()} // paint.go
		}
		session.emojis = emojisWanted() // emojis.go
		if session.narrator != nil {
			session.narrator.emojis = session.emojis // Faces in the emojis' place, where wanted.
		}
		stdout = withProperNames(withSlots(withPaint(withClock(withEmojis(withReleased(stdout), session.emojis), session.clock), session.paints, scene.Townsfolk), session.braces), scene.Townsfolk)
	} else {
		stdout = withReleased(stdout)
	}
	if *path != "" {
		session.activeSave, session.mornings = path, &morningSeen{}
		session.openSlot = func(dest string) (simulation.Scene, error) {
			// Check the saved timeline before opening. A missing slot must never
			// create a new timeline, even if a similarly named file exists.
			saved, err := storage.ReadTown(dest, scope)
			if err != nil {
				return simulation.Scene{}, err
			}
			here := session.liveTown()
			if !sameGame(saved, here) {
				return simulation.Scene{}, errors.New("that copy belongs to another game")
			}
			next, err := storage.OpenTownSceneWithSetup(dest, scope, *seed, player, setup)
			if err != nil {
				return simulation.Scene{}, err
			}
			*path, scene = dest, next
			return next, nil
		}
	}
	session.showScene(stdout, scene)
	session.words = wordsFor(scene.WordDraw)
	session.words.QuickGreetings = scene.QuickGreetings
	session.responseLimit = responseLimit(scene.Difficulty)
	session.oneFree = simulation.NoTakeBacks(scene.Difficulty)
	if session.responseLimit > 0 {
		session.clear = clearScreen(stdout)
	}
	session.tell = func(line string) {
		session.flushNotices()
		fmt.Fprintln(stdout, line)
	}
	session.act = func(cmd townCommand) (simulation.Result, error) {
		var turn simulation.Turn
		if cmd.receipt != nil {
			turn = simulation.Turn{Result: cmd.receipt.Result, Repeated: true}
		} else {
			p := cmd.proposal()
			p.Scope, p.Version, p.RequestID = scope, 1, requestID()
			var err error
			started := time.Now()
			turn, err = submit(p, cmd.input())
			if marked != nil && err == nil {
				marked.acted(p.RequestID, turn.Scene.Clock, turn.Scene.TimeOfDay, time.Since(started))
			}
			if err != nil || turn.Status != "accepted" {
				return turn.Result, err
			}
			*session.turn = turnLeft{}
			if session.narrator != nil && session.liveTown != nil {
				session.narrator.town = session.liveTown()
			}
		}
		// A rejected action has no receipt. Its correction takes the same slot
		// so retrying the transcript cannot insert an extra action before it.
		request++
		if session.web != nil && !turn.Repeated {
			scene.Clock, scene.TimeOfDay = turn.Scene.Clock, turn.Scene.TimeOfDay
			scene.Self.Weather = turn.Scene.Self.Weather
			scene.Text, scene.Details = turn.Scene.Text, turn.Scene.Details // The page describes the same moment (map_view.go).
			scene.Game = turn.Scene.Game
		}
		if session.narrator != nil {
			session.narrator.write(stdout, cmd, turn)
		} else if turn.Repeated {
			fmt.Fprintln(stdout, "This action was already completed.")
		} else {
			fmt.Fprintf(stdout, "\n%s\n%s\n%s\n", turn.Message, turn.Observation.Text, turn.Observation.Grid)
		}
		for _, memory := range turn.Remembered {
			if text := rememberText(memory, sessionTown(session)); text != "" {
				session.flushNotices()
				fmt.Fprintln(stdout, text) // Memory in the telling (recap.go).
			}
		}
		if turn.StoryPull != "" {
			session.flushNotices()
			fmt.Fprintln(stdout, turn.StoryPull) // The town's story pulling the player (pull.go).
		}
		if !turn.Repeated && !turn.ContinueWalk {
			session.keepMorning(stdout, turn.Scene, cmd.Action == simulation.ActionSleep) // mornings.go
		}
		return turn.Result, nil
	}
	if page != nil {
		page.play(&session, scope, stdout, &scene)
	}
	if *play {
		if err := session.play(stdin, stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	words := flags.Args()
	for len(words) > 0 {
		action := simulation.ActionKind(words[0])
		if words[0] == "make" {
			action = simulation.ActionWork // The making, by its older name (work.go).
		}
		count := 2
		switch action {
		case simulation.ActionWait, simulation.ActionRest, simulation.ActionListen, simulation.ActionSearch, simulation.ActionBugs, simulation.ActionToilet, simulation.ActionWork, simulation.ActionEmerge, simulation.ActionShout, simulation.ActionJoinLaw, simulation.ActionTurnBack, simulation.ActionRefuse, simulation.ActionReadLetter, simulation.ActionEnter, simulation.ActionGoHome, simulation.ActionGoOut, simulation.ActionSleep, simulation.ActionNap:
			count = 1
		case simulation.ActionPut, simulation.ActionPost, simulation.ActionGive, simulation.ActionGift, simulation.ActionSell:
			count = 3
		case simulation.ActionCall, simulation.ActionMove, simulation.ActionOpen, simulation.ActionClose, simulation.ActionKnock, simulation.ActionExamine, simulation.ActionWater, simulation.ActionHarvest, simulation.ActionTake, simulation.ActionDiscreetTake, simulation.ActionDrop, simulation.ActionIntroduce, simulation.ActionGreet, simulation.ActionApproach, simulation.ActionHide, simulation.ActionGoInto, simulation.ActionTravel, simulation.ActionUse, simulation.ActionRead, simulation.ActionEat, simulation.ActionAttack, simulation.ActionArrest, simulation.ActionTrain, simulation.ActionBuy, simulation.ActionBorrow, simulation.ActionRepay:
		default:
			flags.Usage()
			return 2
		}
		if len(words) < count {
			flags.Usage()
			return 2
		}
		var args simulation.ActionArgs
		if action == simulation.ActionMove {
			args.Direction = simulation.Direction(words[1])
		} else if count > 1 {
			args.Target = words[1]
			if action == simulation.ActionPut || action == simulation.ActionGive || action == simulation.ActionGift {
				args.Container = words[2]
			} else if action == simulation.ActionPost {
				args.Body = words[2]
				if !typedWords && ownTyped(action, args) {
					fmt.Fprintln(stderr, errTypedWords)
					return 2
				}
			}
		}
		result, err := session.execute(townCommand{Proposal: simulation.Proposal{Action: action, Args: args, ByName: args.Target != ""}})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if result.Status != "accepted" {
			fmt.Fprintln(stderr, result.Message)
			return 1
		}
		words = words[count:]
	}
	return 0
}

// workplaceCatalog builds the player's workplace for the kind the seed picks
// (full-town-cleanup.md, step 3, part 4, piece 6).
var workplaceCatalog = lexicon.Workplace
