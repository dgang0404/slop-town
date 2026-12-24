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
	"strconv"
	"strings"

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
}

// A talk step is what the player does next:
//   - "talk": open the talk with the townsperson;
//   - "say ACT" or "say ACT N": in the talk menu on screen, open that act
//     ("Greet", "Chat", "Ask") and say its first line, or its Nth;
//   - "bye" ends the talk, if it's still going;
//   - anything else is typed as it stands: "wait", "listen".
// The menu's numbers change from scene to scene, so a step reads the menu
// the terminal has just shown, as a player would.

var talkScenes = []talkScene{
	{"strangers", "Two strangers on the street", 10, simulation.TalkStage{Where: simulation.PlaceStreet, Strangers: true},
		[]string{"talk", "say Greet", "talk", "say Chat", "talk", "say Ask", "wait", "bye"}},
	{"old-friends", "Old friends meet", 11, simulation.TalkStage{Liking: 9, Trust: 8, Mood: 2, Pick: 1},
		[]string{"talk", "say Greet 3", "talk", "say Chat", "talk", "say Joke", "talk", "say Confide", "wait", "bye"}},
	{"cold-shoulder", "Someone who doesn't like you", 11, simulation.TalkStage{Liking: 2, Trust: -3, Mood: -1, Pick: 2},
		[]string{"talk", "say Greet", "talk", "say Chat", "talk", "say Ask 2", "wait", "bye"}},
	{"at-work", "A coworker on shift", 10, simulation.TalkStage{Where: "work", Liking: 6},
		[]string{"talk", "say Greet", "talk", "say Chat", "wait", "talk", "say Ask", "wait", "bye"}},
	{"after-a-row", "The day after a row", 12, simulation.TalkStage{Liking: 6, Row: true, Pick: 3},
		[]string{"talk", "say Greet", "talk", "say Apologize", "wait", "talk", "say Chat", "wait", "bye"}},
	{"a-spark", "Two people drawn to each other", 18, simulation.TalkStage{Liking: 8, Drawn: 7, Mood: 2, Pick: 4},
		[]string{"talk", "say Greet", "talk", "say Chat", "talk", "say Tease", "talk", "say Invite", "wait", "bye"}},
	{"a-low-day", "A friend on a low day", 14, simulation.TalkStage{Liking: 7, Trust: 6, Mood: -3, Pick: 5},
		[]string{"talk", "say Greet", "talk", "say Ask", "wait", "talk", "say Offer", "wait", "bye"}},
	{"among-themselves", "Two townsfolk talk; you stand by", 12, simulation.TalkStage{Liking: 7, Pair: true},
		[]string{"listen", "wait", "wait", "wait", "wait", "wait"}},
	{"at-the-pub", "An evening at the pub", 20, simulation.TalkStage{Where: "pub", Liking: 6, Mood: 1},
		[]string{"talk", "say Greet", "talk", "say Joke", "talk", "say Chat 2", "wait", "talk", "say Tease", "wait", "bye"}},
	{"on-the-field", "Looking for bugs on the field", 16, simulation.TalkStage{Where: "field", Liking: 5},
		[]string{"look for bugs", "talk", "say Greet", "talk", "say Ask", "look for bugs", "talk", "say Chat", "wait", "bye"}},
	{"a-lie", "A lie told", 11, simulation.TalkStage{Liking: 5, Trust: 6, Pick: 6},
		[]string{"talk", "say Greet", "talk", "say Lie", "wait", "talk", "say Lie 2", "wait", "bye"}},
	{"a-warning", "A warning", 13, simulation.TalkStage{Liking: 6, Trust: 5, Pick: 7},
		[]string{"talk", "say Greet", "talk", "say Warn", "wait", "talk", "say Warn 2", "wait", "bye"}},
	{"a-promise", "A promise made", 15, simulation.TalkStage{Liking: 7, Trust: 7, Pick: 8},
		[]string{"talk", "say Greet", "talk", "say Promise", "wait", "talk", "say Ask", "wait", "bye"}},
	{"a-secret", "A secret shared", 16, simulation.TalkStage{Liking: 8, Trust: 9, Pick: 9},
		[]string{"talk", "say Greet", "talk", "say Confide", "wait", "talk", "say Confide 2", "wait", "bye"}},
	{"teasing", "Teasing a good friend", 13, simulation.TalkStage{Liking: 8, Mood: 1, Pick: 10},
		[]string{"talk", "say Tease", "talk", "say Tease 2", "talk", "say Joke", "talk", "say Joke 2", "wait", "bye"}},
	{"disagreeing", "A disagreement", 12, simulation.TalkStage{Liking: 5, Pick: 11},
		[]string{"talk", "say Greet", "talk", "say Disagree", "wait", "talk", "say Disagree 2", "wait", "bye"}},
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
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	ran := 0
	for _, sc := range talkScenes {
		if *only != "" && sc.name != *only {
			continue
		}
		ran++
		text, err := playTalkScene(sc, *seed)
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
	first   *strings.Reader
	shown   *bytes.Buffer // Everything the terminal has written.
	steps   []string
	name    string
	pending []string // Lines a step still has to type.
	line    *strings.Reader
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
		if strings.HasPrefix(line, "\x00pick ") { // The Nth line now shown.
			want := atoi(strings.TrimPrefix(line, "\x00pick "))
			entries := menuEntry.FindAllStringSubmatch(lastPart(r.shown.String()), -1)
			if want >= 1 && want <= len(entries) {
				return entries[want-1][1]
			}
			return "bye"
		}
		return line
	}
	if len(r.steps) == 0 {
		return "quit"
	}
	step := r.steps[0]
	r.steps = r.steps[1:]
	if step == "bye" && !strings.Contains(lastPart(r.shown.String()), "type bye to end the conversation") {
		return r.nextLine() // The talk has already ended.
	}
	switch {
	case step == "talk":
		return "talk to " + r.name
	case strings.HasPrefix(step, "say "):
		act, n, _ := strings.Cut(strings.TrimPrefix(step, "say "), " ")
		for _, m := range menuEntry.FindAllStringSubmatch(lastPart(r.shown.String()), -1) {
			if sameActName(strings.TrimSuffix(m[2], "…"), act) {
				r.pending = []string{"\x00pick " + cmp.Or(n, "1")}
				return m[1]
			}
		}
		return "bye" // The act isn't offered here: the printout shows the menu without it.
	}
	return step
}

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
func playTalkScene(sc talkScene, seed int64) (string, error) {
	var out, errs bytes.Buffer
	in := &scriptReader{first: strings.NewReader("look\n"), shown: &out}
	var heading strings.Builder
	stageHook = func(c *simulation.Coordinator, player string) error {
		scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
		for turn := 0; ; turn++ {
			scene, err := c.Scene(player)
			if err != nil {
				return err
			}
			if hour, _, _ := strings.Cut(scene.Clock, ":"); atoi(hour) >= sc.hour {
				break
			}
			if turn > 24*60 {
				return errors.New("the hour never came")
			}
			p := simulation.Proposal{Scope: scope, Version: 1, RequestID: fmt.Sprintf("talk-wait-%d", turn), Action: simulation.ActionWait}
			c.SubmitTurn(player, p)
		}
		staged, err := c.StageTalk(sc.stage)
		if err != nil {
			return err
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
		fmt.Fprintf(&heading, "# %s\n\nSeed %d, %s, %s. ", sc.title, seed, scene.Clock, staged.Where)
		fmt.Fprintf(&heading, "With %s", describeStaged(town, staged.With, names[staged.With]))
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
		if len(set) > 0 {
			fmt.Fprintf(&heading, ". Set up: %s", strings.Join(set, ", "))
		}
		heading.WriteString(".\n")
		in.steps, in.name = sc.steps, names[staged.With]
		return nil
	}
	defer func() { stageHook = nil }()
	if code := playTown([]string{"-play", "-echo", "-seed", strconv.FormatInt(seed, 10)}, "", in, &out, &errs); code != 0 {
		return "", fmt.Errorf("the scene stopped: %s", strings.TrimSpace(errs.String()))
	}
	text := out.String()
	const start = "\n> look\n" // The talk begins after the preview's first look.
	if i := strings.Index(text, start); i >= 0 {
		text = text[i+len(start):]
	}
	return heading.String() + "\n" + text, nil
}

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

// sameActName matches an act's name in either spelling a town may use
// ("Apologise" or "Apologize").
func sameActName(shown, act string) bool {
	return strings.ReplaceAll(shown, "z", "s") == strings.ReplaceAll(act, "z", "s")
}
