// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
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

// startRelease is the download started with nothing typed after its name: it
// offers the player's games, or a new one, and plays it, saving as it goes.
func startRelease(home string, stdin io.Reader, stdout, stderr io.Writer) int {
	dir, err := savesDir(home)
	if err != nil {
		fmt.Fprintln(stderr, "There's nowhere to keep a save:", err)
		return 1
	}
	fmt.Fprintf(stdout, "Slop Town, %s.\n", version)
	path, ok := chooseGame(dir, stdin, stdout)
	if !ok {
		return 0
	}
	return runTown([]string{"-play", "-db", path}, stdin, stdout, stderr)
}

// chooseGame asks which game to play when there are any, and gives its path.
// It reports false when the player leaves instead.
func chooseGame(dir string, stdin io.Reader, stdout io.Writer) (string, bool) {
	games, next := savedGames(dir), 1
	for _, path := range games {
		next = max(next, gameNumber(path)+1)
	}
	fresh := filepath.Join(dir, fmt.Sprintf("town-%d.sqlite", next))
	if len(games) == 0 {
		return fresh, true
	}
	fmt.Fprintln(stdout, "Your games:")
	for i, path := range games {
		when := ""
		if info, err := os.Stat(path); err == nil {
			when = ", last played " + info.ModTime().Format("2 January, 15:04")
		}
		fmt.Fprintf(stdout, "  %d. Town %d%s\n", i+1, gameNumber(path), when)
	}
	for {
		fmt.Fprintln(stdout, "Press Enter to go on with the first, or type another's number, new for a new game, or quit.")
		line, err := readAnswer(stdin)
		line = strings.ToLower(strings.TrimSpace(line))
		switch n, bad := strconv.Atoi(line); {
		case line == "quit" || line == "" && err != nil:
			return "", false
		case line == "":
			return games[0], true
		case line == "new":
			return fresh, true
		case bad == nil && n >= 1 && n <= len(games):
			return games[n-1], true
		case err != nil:
			return "", false
		}
	}
}
