// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/dgang0404/slop-town/internal/view"
)

// The new-game menu (docs/plans/release-and-tools.md, G1): what the player can
// choose before a town is made, one choice to a line, for Up and Down and
// Enter or the page's buttons. Every choice starts with the seed's pick, and
// each pick is the same setting its flag makes, so the same picks and the same
// seed always make the same town. What isn't built isn't offered.

// newGamePicks is what has been chosen so far. Empty is the seed's choice.
type newGamePicks struct {
	seed                                 int64
	town                                 string // As -town takes it.
	difficulty, food, background, reason string
	businesses                           int // -1 for the seed's.
	packs                                []string
	setup                                *simulation.TownSetup
	step                                 int    // Where “Choose everything” has got to, or -1.
	asking                               string // The adult pack waiting for an answer.
	note                                 string // What the last pick came to, for the form.
}

type newGameOption struct{ label, value string }

// newGameChoice is one line of the menu. Its word begins the command that
// makes the pick, such as “size village”.
type newGameChoice struct {
	word, title string
	options     []newGameOption
	ask         string // What to type for a pick of the player's own, if it takes one.
	askLabel    string
	now         func(*newGamePicks) string // The present pick, or "" for the seed's.
	set         func(*newGamePicks, string) error
	// A number to slide to on the form, from least to most (start_form.go).
	least, most, middling int
	numberLabel, unit     string
}

const seedsPick = "seed" // The value that gives a choice back to the seed.

func newGameChoices() []newGameChoice {
	pick := func(field func(*newGamePicks) *string, options []newGameOption) (func(*newGamePicks) string, func(*newGamePicks, string) error) {
		return func(p *newGamePicks) string { return *field(p) }, func(p *newGamePicks, v string) error {
			if v != "" && !slices.ContainsFunc(options, func(o newGameOption) bool { return o.value == v }) {
				return errors.New("Choose one from the list.")
			}
			*field(p) = v
			return nil
		}
	}
	levels := []newGameOption{{"easy", simulation.Easy}, {"medium", simulation.Medium}, {"hard: no take-backs, and one free action a turn", simulation.Hard}}
	for _, level := range simulation.Difficulties[3:] {
		levels = append(levels, newGameOption{fmt.Sprintf("%s: as hard, with %d seconds to answer", strings.ReplaceAll(level, "-", " "), simulation.ResponseSeconds(level)), level})
	}
	foods := []newGameOption{{"everything", "everything"}, {"vegan food only", "vegan"}}
	var backgrounds, reasons []newGameOption
	if roles, err := lexicon.PlayerRoles(); err == nil {
		for _, r := range roles {
			backgrounds = append(backgrounds, newGameOption{r.Label, r.ID})
		}
	}
	if all, err := lexicon.PlayerReasons(); err == nil {
		for _, r := range all {
			reasons = append(reasons, newGameOption{r.Label, r.ID})
		}
	}
	level := newGameChoice{word: "difficulty", title: "Difficulty", options: levels}
	level.now, level.set = pick(func(p *newGamePicks) *string { return &p.difficulty }, levels)
	set := level.set
	level.set = func(p *newGamePicks, v string) error {
		if simulation.Kinda(v) { // Typed only, as with the flag.
			if !slices.Contains(simulation.Difficulties[2:], simulation.LevelName(v)) {
				return errors.New("Choose one from the list.")
			}
			p.difficulty = v
			return nil
		}
		return set(p, v)
	}
	food := newGameChoice{word: "food", title: "Food", options: foods}
	food.now, food.set = pick(func(p *newGamePicks) *string { return &p.food }, foods)
	background := newGameChoice{word: "background", title: "Who you are", options: backgrounds}
	background.now, background.set = pick(func(p *newGamePicks) *string { return &p.background }, backgrounds)
	reason := newGameChoice{word: "reason", title: "Why you're in town", options: reasons}
	reason.now, reason.set = pick(func(p *newGamePicks) *string { return &p.reason }, reasons)
	return []newGameChoice{
		{word: "seed", title: "The seed", ask: "A seed, to make the same town again", askLabel: "A seed of your own…",
			now: func(p *newGamePicks) string { return strconv.FormatInt(p.seed, 10) },
			set: func(p *newGamePicks, v string) error {
				if v == "" {
					p.seed = newSeed()
					return nil
				}
				n, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					return errors.New("A seed is a whole number.")
				}
				p.seed = n
				return nil
			}},
		{word: "size", title: "Size", options: []newGameOption{{"a village", simulation.TownVillage}, {"a town", simulation.TownTown}, {"a large town", simulation.TownLarge}, {"a city", simulation.TownCity}},
			ask: fmt.Sprintf("How many people, from %d to %d", simulation.MinPopulation, simulation.MaxPopulation), askLabel: "A number of people…",
			least: sizeRange[0], most: sizeRange[1], middling: sizeInTheMiddle, numberLabel: "This many people:", unit: "people",
			now: func(p *newGamePicks) string { return p.town },
			set: func(p *newGamePicks, v string) error {
				if _, _, err := simulation.ParseTown(v); err != nil {
					return err
				}
				p.town = v
				return nil
			}},
		{word: "businesses", title: "Places of business", ask: "How many besides the main workplace", askLabel: "A number of them…",
			most: mostPlaces, middling: mostPlaces / 5, numberLabel: "This many, besides the main workplace:", unit: "places",
			now: func(p *newGamePicks) string {
				if p.businesses < 0 {
					return ""
				}
				return strconv.Itoa(p.businesses)
			},
			set: func(p *newGamePicks, v string) error {
				if v == "" {
					p.businesses = -1
					return nil
				}
				n, err := strconv.Atoi(v)
				if err != nil || n < 0 {
					return errors.New("A number of businesses, 0 or more.")
				}
				p.businesses = n
				return nil
			}},
		food, level, background, reason,
	}
}

// newSeed is a fresh seed, short enough to read out to a friend.
func newSeed() int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000_000))
	if err != nil {
		return simulation.NextSeed(0)
	}
	return n.Int64()
}

// says is a choice with its present pick: “Size: a village”.
func (c newGameChoice) says(p *newGamePicks) string {
	now := c.now(p)
	if c.word == "seed" {
		return c.title + ": " + now
	}
	if now == "" {
		return c.title + ": the seed's choice"
	}
	for _, o := range c.options {
		if o.value == now {
			label, _, _ := strings.Cut(o.label, ":")
			return c.title + ": " + label
		}
	}
	return c.title + ": " + strings.ReplaceAll(now, "-", " ")
}

func (c newGameChoice) menu() []menuChoice {
	first := "Let the seed choose"
	if c.word == "seed" {
		first = "A new one"
	}
	out := []menuChoice{{label: first, value: c.word + " " + seedsPick}}
	for _, o := range c.options {
		out = append(out, menuChoice{label: capitalized(o.label), value: c.word + " " + o.value})
	}
	if c.ask != "" {
		out = append(out, menuChoice{label: c.askLabel, value: c.word + " ", ask: c.ask})
	}
	return out
}

func capitalized(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// packMenu lists the packs to tick. An adult pack says that it's for adults
// and nothing else: what it holds is never described here, and none is ticked
// unless the player ticks it.
func (p *newGamePicks) packMenu() []menuChoice {
	var out []menuChoice
	for _, m := range offeredPacks() {
		state := "not ticked"
		if slices.Contains(p.packs, m.ID) {
			state = "ticked"
		}
		out = append(out, menuChoice{label: packLabel(m) + " (" + state + ")", value: "pack " + m.ID})
	}
	return out
}

func offeredPacks() []content.Manifest {
	var packs []content.Manifest
	for _, a := range content.List() {
		if a.Problem == "" && a.Manifest.ID != "smoke" { // The smoke test's own.
			packs = append(packs, a.Manifest)
		}
	}
	return packs
}

func packLabel(m content.Manifest) string {
	label := strings.ReplaceAll(m.ID, "-", " ")
	if m.Adult {
		label += ", for adults"
	}
	return capitalized(label)
}

func (p *newGamePicks) packsSay() string {
	if len(p.packs) == 0 {
		return "Packs: none"
	}
	return "Packs: " + strings.ReplaceAll(strings.Join(p.packs, ", "), "-", " ")
}

// tick turns a pack on or off and says so.
func (p *newGamePicks) tick(id string) string {
	name := strings.ReplaceAll(id, "-", " ")
	if i := slices.Index(p.packs, id); i >= 0 {
		p.packs = slices.Delete(slices.Clone(p.packs), i, i+1)
		return capitalized(name) + " isn't ticked."
	}
	if _, err := content.Find(id); err != nil {
		return "There's no pack called " + name + "."
	}
	packs := append(slices.Clone(p.packs), id)
	lists, err := composePacks(packs)
	if err != nil {
		return "That pack can't be used with the ones you've ticked: " + err.Error() + "."
	}
	if contentNeedsAdult(lists) && !adultRemembered() {
		p.asking = id
		return adultQuestion
	}
	p.packs = packs
	return capitalized(name) + " is ticked."
}

const adultQuestion = "This is for adults. Are you 18 or over?"

func composePacks(packs []string) (*simulation.TownContent, error) {
	if len(packs) == 0 {
		return nil, nil
	}
	dirs, err := content.Resolve(packs)
	if err != nil {
		return nil, err
	}
	return content.Compose(dirs)
}

func (p *newGamePicks) menu(choices []newGameChoice) []menuChoice {
	if p.asking != "" {
		return []menuChoice{{label: "Yes, I am 18 or over", value: "yes"}, {label: "No", value: "no"}}
	}
	stop := menuChoice{label: "That's enough: see the town", value: makeTownWord}
	if p.step >= 0 && p.step < len(choices) {
		return append(choices[p.step].menu(), stop)
	}
	if p.step == len(choices) {
		return append(p.packMenu(), stop)
	}
	out := []menuChoice{{label: "Surprise me", value: surpriseWord}, {label: "Choose everything", value: everythingWord}, {label: "See the town", value: makeTownWord}}
	for _, c := range choices {
		out = append(out, menuChoice{label: c.says(p) + "…", items: c.menu()})
	}
	if packs := p.packMenu(); len(packs) > 0 {
		out = append(out, menuChoice{label: p.packsSay() + "…", items: packs})
	}
	return append(out, menuChoice{label: "Leave the game", value: "quit"})
}

const (
	surpriseWord   = "surprise me"
	everythingWord = "choose everything"
	makeTownWord   = "see the town"
	changeWord     = "change the choices"
)

// asks prints the question “Choose everything” has come to.
func (p *newGamePicks) asks(choices []newGameChoice, out io.Writer) {
	items, title := p.packMenu(), "Packs: choose any, then see the town"
	if p.step < len(choices) {
		c := choices[p.step]
		items, title = c.menu(), c.title
	}
	fmt.Fprintln(out, title+".")
	for _, i := range items {
		if i.ask != "" {
			fmt.Fprintf(out, "  %s a number: %s\n", strings.TrimSpace(i.value), i.ask)
			continue
		}
		fmt.Fprintf(out, "  %s: %s\n", i.value, i.label)
	}
}

// choose runs the menu until the player wants to see the town. A line that
// isn't one of its own is left for the preview, so a script can go straight on.
func (p *newGamePicks) choose(in *lineInput, out io.Writer, echo bool) error {
	choices := newGameChoices()
	list := func() {
		fmt.Fprint(out, startTitle+"\n\n")
		fmt.Fprintln(out, "A new game")
		for _, c := range choices {
			fmt.Fprintln(out, "  "+c.says(p))
		}
		fmt.Fprintln(out, "  "+p.packsSay())
		fmt.Fprintln(out, "Type surprise me, choose everything or see the town, or change one, such as size village.")
	}
	if in.form == nil || in.typing {
		list()
	}
	p.step, p.asking, p.note = -1, "", ""
	say := func(text string) {
		p.note = text
		if !in.quiet() {
			fmt.Fprintln(out, text)
		}
	}
	for {
		menu := func() ([]menuChoice, *simulation.Scene, error) { return p.menu(choices), nil, nil }
		line, err := in.ask(func() *view.StartForm { return p.form(choices) }, menu, p.difficulty)
		if errors.Is(err, errTyping) {
			list()
			continue
		}
		if errors.Is(err, errTimedOut) || errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		p.note = ""
		said := strings.Join(strings.Fields(strings.ToLower(line)), " ")
		word, value, _ := strings.Cut(said, " ")
		at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == word && value != "" })
		mine := p.asking != "" || at >= 0 || word == "pack" && value != "" || slices.Contains([]string{surpriseWord, everythingWord, makeTownWord}, said)
		if mine && echo {
			fmt.Fprintln(out, "> "+strings.TrimSpace(line)) // As the player typed it.
		}
		switch {
		case p.asking != "":
			id := p.asking
			p.asking = ""
			if said != "yes" {
				say("That pack stays off.")
				continue
			}
			if err := rememberAdult(); err != nil {
				return err
			}
			say(p.tick(id))
		case said == surpriseWord:
			*p = newGamePicks{seed: newSeed(), businesses: -1, setup: p.setup}
			return nil
		case said == everythingWord:
			if p.step = 0; !in.quiet() { // The form shows every choice already.
				p.asks(choices, out)
			}
		case said == makeTownWord, said == "" && p.step < 0:
			return nil
		case word == "pack" && value != "":
			had := len(p.packs)
			say(p.tick(strings.ReplaceAll(value, " ", "-")))
			if len(p.packs) != had {
				p.note = ""
			}
		case at >= 0:
			if value == seedsPick {
				value = ""
			}
			if err := choices[at].set(p, value); err != nil {
				say(err.Error())
				continue
			}
			say(choices[at].says(p) + ".")
			p.note = "" // The form shows the pick itself.
			if p.step == at {
				if p.step++; !in.quiet() {
					p.asks(choices, out)
				}
			}
		default:
			in.putBack(line)
			return nil
		}
	}
}

// apply puts the picks into the setup, as the flags would.
func (p *newGamePicks) apply() error {
	size, population, err := simulation.ParseTown(p.town)
	if err != nil {
		return err
	}
	if size == "" {
		size = newGameTown
	}
	lists, err := composePacks(p.packs)
	if err != nil {
		return err
	}
	s := p.setup
	s.Town, s.Population, s.Content = size, population, lists
	s.Difficulty, s.Vegan = p.difficulty, p.food == "vegan"
	s.Background, s.Reason = p.background, p.reason
	s.Businesses, s.BusinessesChosen = max(p.businesses, 0), p.businesses >= 0
	s.StartingJob = 0
	return nil
}

// newGame runs the menu and the preview until the player begins. It returns
// the seed to make the town with, and the first command if one was typed.
func (p *newGamePicks) newGame(scope simulation.Scope, in *lineInput, out io.Writer, echo bool) (int64, string, error) {
	for {
		if err := p.choose(in, out, echo); err != nil {
			return p.seed, "", err
		}
		if err := p.apply(); err != nil {
			return p.seed, "", err
		}
		seed, line, err := chooseTown(p.setup, scope, p.seed, in, out, echo)
		p.seed = seed
		if !errors.Is(err, errChange) {
			return seed, line, err
		}
	}
}

// errChange is the player going back from the preview to the choices.
var errChange = errors.New("change the choices")
