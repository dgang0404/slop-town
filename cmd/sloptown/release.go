// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
	"github.com/dgang0404/slop-town/internal/view"
	"github.com/mattn/go-isatty"
)

// version is set when a download is made (scripts/playtest-build.sh). It's
// empty in a copy run from the source, where the command line is as before.
var version string

// releaseDirs has a download find its packs beside itself, wherever it's
// started from: the player's own in mods, then the ones it came with.
func releaseDirs(home string) {
	content.SearchDirs = []string{filepath.Join(home, "mods"), filepath.Join(home, "content")}
}

// programDir is the folder the download was unpacked into.
func programDir() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	return filepath.Dir(path), nil
}

// savesDir is the saves folder beside the game, or one of the player's own
// where that can't be written, such as a shared or read-only folder.
func savesDir(home string) (string, error) {
	dir := filepath.Join(home, "saves")
	if err := os.MkdirAll(dir, 0o755); err == nil {
		if probe, err := os.CreateTemp(dir, ".try-*"); err == nil {
			probe.Close()
			os.Remove(probe.Name())
			return dir, nil
		}
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(config, "sloptown", "saves")
	return dir, os.MkdirAll(dir, 0o755)
}

// savedGames are the games in a folder, the last one played first. Copies
// kept with save as NAME are left to the game they belong to.
func savedGames(dir string) []string {
	found, _ := filepath.Glob(filepath.Join(dir, "town-*.sqlite"))
	games := slices.DeleteFunc(found, func(path string) bool { return gameNumber(path) == 0 })
	played := func(path string) int64 {
		if info, err := os.Stat(path); err == nil {
			return info.ModTime().UnixNano()
		}
		return 0
	}
	slices.SortStableFunc(games, func(a, b string) int {
		if x, y := played(a), played(b); x != y {
			if x > y {
				return -1
			}
			return 1
		}
		return gameNumber(b) - gameNumber(a)
	})
	return games
}

// gameNumber is N in town-N.sqlite, or 0 for any other name.
func gameNumber(path string) int {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "town-"), ".sqlite"))
	if err != nil || n < 1 {
		return 0
	}
	return n
}

// launch starts the game with nothing to type first: it offers the player's
// games, or a new one, in the browser's page and in the terminal at once, and
// saves as it goes. It's what a download does when it's opened, and
// “sloptown play” anywhere.
func launch(home string, page bool, stdin io.Reader, stdout, stderr io.Writer) int {
	dir, err := savesDir(home)
	if err != nil {
		fmt.Fprintln(stderr, "There's nowhere to keep a save:", err)
		return 1
	}
	fmt.Fprintln(stdout, strings.TrimSuffix("Slop Town, "+version, ", ")+".")
	args := []string{"-play"}
	if atTerminal(stdin, stdout) {
		if page && opensIn() == opensBrowser {
			args = append(args, "-view")
		}
		args = append(args, "-seed", strconv.FormatInt(newSeed(), 10)) // A town of one's own, not everyone's first.
	}
	return playTown(args, dir, stdin, stdout, stderr)
}

// runPlay is “sloptown play”: the same start as a download's.
func runPlay(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown play", flag.ContinueOnError)
	flags.SetOutput(stderr)
	only := flags.Bool("terminal", false, "play in the terminal alone, without opening the page")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		flags.Usage()
		return 2
	}
	home := "."
	if version != "" {
		var err error
		if home, err = programDir(); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return launch(home, !*only, stdin, stdout, stderr)
}

func atTerminal(in io.Reader, out io.Writer) bool {
	input, ok := in.(*os.File)
	output, okOut := terminalFile(out)
	return ok && okOut && isatty.IsTerminal(input.Fd()) && isatty.IsTerminal(output.Fd())
}

// gameLabel is a game as the list has it: its number, whose it is and when it
// was last played.
func gameLabel(path string) string {
	label := fmt.Sprintf("Town %d", gameNumber(path))
	if name := storage.PlayerName(path); name != "" {
		label += ": " + name // Whose game it is (owner, 26 December 2026).
	}
	if info, err := os.Stat(path); err == nil {
		label += ", last played " + info.ModTime().Format("2 January, 15:04")
	}
	return label
}

// chooseGame asks which game to play when there are any, and gives its path.
// Games are deleted here too (delete_saves.go). It reports false when the
// player leaves instead.
func chooseGame(dir string, in *lineInput, stdout io.Writer) (string, bool, error) {
	var games, labels []string
	var fresh, deleted, deletedLabel, note string
	read := func() {
		games, labels = savedGames(dir), nil
		deleted, deletedLabel = lastDeleted(dir), ""
		next := 1
		for _, path := range games {
			next = max(next, gameNumber(path)+1)
			labels = append(labels, gameLabel(path))
		}
		if deleted != "" {
			next = max(next, gameNumber(deleted)+1) // Its number stays its own, in case it comes back.
			deletedLabel = gameLabel(deleted)
		}
		fresh = filepath.Join(dir, fmt.Sprintf("town-%d.sqlite", next))
	}
	read()
	if len(games) == 0 && deleted == "" {
		return fresh, true, nil
	}
	const listing, deleting = -1, -2
	at := listing // Or the place in the list of the game being asked about.
	form := func() *view.StartForm {
		f := &view.StartForm{Page: "games", Title: "Your games", Note: note}
		switch at {
		case listing:
			for i, label := range labels {
				f.Buttons = append(f.Buttons, view.StartOption{Label: "Go on with " + label, Value: strconv.Itoa(i + 1), Main: i == 0})
			}
			f.Buttons = append(f.Buttons, view.StartOption{Label: "A new town", Value: "new", Main: len(games) == 0})
			if len(games) > 0 {
				f.Buttons = append(f.Buttons, view.StartOption{Label: "Delete a game…", Value: "delete"})
			}
			if deleted != "" {
				f.Buttons = append(f.Buttons, view.StartOption{Label: "Bring back " + deletedLabel, Value: "bring back"})
			}
			f.Buttons = append(f.Buttons, view.StartOption{Label: "Leave the game", Value: "quit"})
		case deleting:
			f.Page, f.Title = "delete", "Which game do you want to delete?"
			for i, label := range labels {
				f.Buttons = append(f.Buttons, view.StartOption{Label: "Delete " + label + "…", Value: "delete " + strconv.Itoa(i+1)})
			}
			f.Buttons = append(f.Buttons, view.StartOption{Label: "Back to your games", Value: "back", Main: true})
		default:
			f.Page, f.Title = "sure", "Delete this game?"
			f.Lines = []string{deleteWarning(labels[at], copiesOf(games[at]))}
			f.Buttons = []view.StartOption{{Label: "No, keep it", Value: "no", Main: true}, {Label: "Yes, delete it", Value: "yes"}}
		}
		return f
	}
	menu := func() ([]menuChoice, *simulation.Scene, error) {
		var out []menuChoice
		for _, b := range form().Buttons {
			out = append(out, menuChoice{label: b.Label, value: b.Value})
		}
		return out, nil, nil
	}
	list := func() {
		if len(labels) == 0 {
			fmt.Fprintln(stdout, "You have no games just now.")
			return
		}
		fmt.Fprintln(stdout, "Your games:")
		for i, label := range labels {
			fmt.Fprintf(stdout, "  %d. %s\n", i+1, label)
		}
	}
	if in.form == nil {
		list()
	}
	for {
		if in.form == nil || in.typing {
			switch {
			case at == deleting:
				fmt.Fprintln(stdout, "Type the number of the game to delete, or back.")
			case at >= 0:
				fmt.Fprintln(stdout, deleteWarning(labels[at], copiesOf(games[at]))+" Type yes or no.")
			case len(games) == 0:
				fmt.Fprintln(stdout, "Press Enter for a new game, or type quit.")
			default:
				fmt.Fprintln(stdout, "Press Enter to go on with the first, or type another's number, new for a new game, delete to delete one, or quit.")
			}
			if at == listing && deleted != "" {
				fmt.Fprintln(stdout, "Type bring back for the last one you deleted, "+deletedLabel+".")
			}
		}
		line, err := in.ask(form, menu, "")
		if errors.Is(err, errTyping) {
			list()
			continue
		}
		if errors.Is(err, io.EOF) || errors.Is(err, errLeft) {
			return "", false, nil
		}
		if err != nil {
			return "", false, err
		}
		say := func(words string) {
			note = words
			if in.form == nil || in.typing {
				fmt.Fprintln(stdout, words)
			}
		}
		line = strings.ToLower(strings.TrimSpace(line))
		note = ""
		if line == "quit" {
			return "", false, nil
		}
		if at >= 0 { // Asked if they're sure: only a yes deletes it.
			if line != "yes" {
				at = listing
				say("Nothing was deleted.")
				continue
			}
			label, err := labels[at], deleteGame(games[at])
			at = listing
			read()
			if err != nil {
				say("That game couldn't be deleted. " + err.Error())
			} else {
				say("Deleted " + label + ".")
			}
			continue
		}
		which, asked := strings.CutPrefix(line, "delete ")
		n, bad := strconv.Atoi(strings.TrimSpace(which))
		found := bad == nil && n >= 1 && n <= len(games)
		switch {
		case found && (asked || at == deleting):
			at = n - 1
		case at == deleting && line == "back":
			at = listing
		case at == deleting:
		case line == "delete" && len(games) > 0:
			at = deleting
		case line == "bring back" && deleted != "":
			label, err := deletedLabel, bringBack(dir)
			read()
			if err != nil {
				say("That game couldn't be brought back: " + err.Error() + ".")
			} else {
				say(label + " is back.")
			}
		case line == "" && len(games) > 0:
			return games[0], true, nil
		case line == "new" || line == "":
			return fresh, true, nil
		case found:
			return games[n-1], true, nil
		}
	}
}

// confirmAdult asks once, before a saved game with a pack for adults opens.
func confirmAdult(in *lineInput, out io.Writer) (bool, error) {
	p := &newGamePicks{asking: "saved"}
	if in.form == nil || in.typing {
		fmt.Fprintln(out, adultQuestion+" Type yes or no.")
	}
	menu := func() ([]menuChoice, *simulation.Scene, error) { return p.menu(nil), nil, nil }
	for {
		line, err := in.ask(func() *view.StartForm { return p.form(nil) }, menu, "")
		if errors.Is(err, errTyping) {
			fmt.Fprintln(out, adultQuestion+" Type yes or no.")
			continue
		}
		if errors.Is(err, io.EOF) || errors.Is(err, errLeft) {
			return false, nil
		}
		if err != nil || strings.ToLower(strings.TrimSpace(line)) != "yes" {
			return false, err
		}
		return true, rememberAdult()
	}
}
