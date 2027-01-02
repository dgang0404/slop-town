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
	"time"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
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
	fighting                             string
	seed                                 int64
	town                                 string // As -town takes it.
	difficulty, food, background, reason string
	era, climate, region                 string        // A setting or an era, a climate and a region; "" for the seed's (era_climate.go).
	rowdy                                string        // How rough the town is, with the brawler's pack (rowdy_choice.go).
	speech                               string        // The way the player talks, of the ticked packs' (speech_choice.go).
	took                                 time.Duration // How long the town took to make (make_time.go).
	year, starts                         string        // How long a year is, and the season it starts in; "" for 365 days, from spring (year_choice.go).
	talk, grewUp                         string        // Who talks the town's way, and where the player grew up; "" for the usual (era_climate.go).
	figure                               string        // The player's figure on the map, from 1, or "" for the seed's (figure.go).
	businesses                           int           // -1 for the seed's.
	packs                                []string
	self                                 simulation.Self // Who the player asked to be (you_menu.go).
	skills                               map[string]bool // The skills they picked by hand; the rest even them out.
	setup                                *simulation.TownSetup
	step                                 int    // Where “Choose everything” has got to, or -1.
	asking                               string // The adult pack waiting for an answer.
	songKind, songMood                   string // What the list of songs shows (songs.go).
	songPage                             int
	songKey                              string
	songShown                            []string
	note                                 string // What the last pick came to, for the form.
}

type newGameOption struct{ label, value string }

// newGameChoice is one line of the menu. Its word begins the command that
// makes the pick, such as “size village”.
type newGameChoice struct {
	narrows     bool                                     // It only narrows another choice's list, and isn't a pick of its own.
	fits        func(p *newGamePicks, value string) bool // Whether an option goes with the other picks, or nil if they all do.
	word, title string
	usual       string // What it is when nobody picks, where that isn't the seed's choice.
	options     []newGameOption
	ask         string // What to type for a pick of the player's own, if it takes one.
	askLabel    string
	now         func(*newGamePicks) string // The present pick, or "" for the seed's.
	set         func(*newGamePicks, string) error
	// A number to slide to on the form, from least to most (start_form.go).
	least, most, middling int
	numberLabel, unit     string
	fold                  string // The heading it folds away under, if it does (you_menu.go).
	many                  bool   // Several can be picked, and picking one again takes it back.
	own                   bool   // The player's own words, kept as they typed them.
	explain               string // What it means in play, in a sentence or two (explain.go).
	// The option's line as the player has it now, with the words in it they
	// can flip, or nil if the present pick isn't a form of it (you_menu.go).
	flips func(p *newGamePicks, value string) *flipped
}

// flipped is an option's line with the player's words in it.
type flipped struct {
	label, value string
	slots        []view.StartSlot
}

const seedsPick = "seed" // The value that gives a choice back to the seed.

func newGameChoices(packs ...string) []newGameChoice {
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
	all, _ := lexicon.PlayerReasons()
	for _, r := range all {
		reasons = append(reasons, newGameOption{r.Label, r.ID})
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
	fighting := newGameChoice{word: "fighting", title: "Fighting", usual: "Fighting allowed", options: []newGameOption{{"No fighting", "off"}}, explain: "Applies to everyone in town. You can still choose any packs."}
	fighting.now, fighting.set = pick(func(p *newGamePicks) *string { return &p.fighting }, fighting.options)
	food := newGameChoice{word: "food", title: "Food", options: foods}
	food.now, food.set = pick(func(p *newGamePicks) *string { return &p.food }, foods)
	background := newGameChoice{word: "background", title: "Who you are", options: backgrounds}
	background.now, background.set = pick(func(p *newGamePicks) *string { return &p.background }, backgrounds)
	reason := newGameChoice{word: "reason", title: "Why you're in town", options: reasons}
	reason.now, reason.set = pick(func(p *newGamePicks) *string { return &p.reason }, reasons)
	reason = reasonWords(reason, all) // reason_flips.go
	// A local's reasons are a local's only (owner, 20 December 2026). A
	// reason that doesn't fit a picked background is refused; a background
	// that doesn't fit the picked reason lets go of the reason.
	localReason := func(id string) bool {
		at := slices.IndexFunc(all, func(r catalog.PlayerReason) bool { return r.ID == id })
		return at >= 0 && all[at].Local
	}
	// The form leaves out the ones that don't fit; the refusal is for typing.
	reason.fits = func(p *newGamePicks, id string) bool {
		return p.background == "" || localReason(id) == (p.background == simulation.LocalRole)
	}
	setReason := reason.set
	reason.set = func(p *newGamePicks, v string) error {
		id, _, _ := strings.Cut(v, reasonSep)
		if id != "" && !reason.fits(p, id) {
			if p.background == simulation.LocalRole {
				return errors.New("That's a reason to come to town, and a local lives here already. Choose another, or let the seed choose who you are.")
			}
			return errors.New("That's a local's reason. Choose Local under Who you are, or let the seed choose.")
		}
		return setReason(p, v)
	}
	setBackground := background.set
	background.set = func(p *newGamePicks, v string) error {
		if err := setBackground(p, v); err != nil {
			return err
		}
		if p.reason != "" && p.background != "" && localReason(p.reason) != (p.background == simulation.LocalRole) {
			p.reason, p.self.ReasonWords = "", nil // It doesn't fit any more: the seed picks one that does.
		}
		return nil
	}
	return append([]newGameChoice{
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
		eraChoice(), climateChoice(), regionChoice(), yearChoice(), startsChoice(), talkChoice(), grewUpChoice(), food, level, fighting, background, reason, figureChoice(),
	}, slices.Concat(rowdyChoices(packs), speechChoices(packs), selfChoices(packs))...)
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
	if now == "" && c.narrows {
		return c.title + ": any"
	}
	if now == "" && c.usual != "" {
		return c.title + ": " + c.usual
	}
	if now == "" {
		return c.title + ": the seed's choice"
	}
	if c.own || c.flips != nil && (c.fold == foldLooks || c.fold == foldBody) { // A look's pick is its line, or its lines.
		return c.title + ": " + strings.TrimSuffix(strings.Join(simulation.LookLines(now), " "), ".")
	}
	var labels []string
	for _, o := range c.options {
		if o.value == now || c.ticked(p, o.value) {
			label, _, _ := strings.Cut(o.label, ":")
			labels = append(labels, label)
		}
	}
	if len(labels) > 0 {
		return c.title + ": " + strings.Join(labels, ", ")
	}
	return c.title + ": " + strings.ReplaceAll(now, "-", " ")
}

// ticked reports whether a value is among several picked.
func (c newGameChoice) ticked(p *newGamePicks, value string) bool {
	if c.many && (c.fold == foldLooks || c.fold == foldBody) {
		return c.flips(p, value) != nil
	}
	return c.many && slices.Contains(strings.Split(c.now(p), ", "), value)
}

func (c newGameChoice) menu() []menuChoice {
	first := "Let the seed choose"
	if c.word == "seed" {
		first = "A new one"
	}
	if c.narrows {
		first = "Any"
	}
	if c.usual != "" {
		first = capitalized(c.usual)
	}
	out := []menuChoice{{label: first, value: c.word + " " + seedsPick}}
	options := c.options
	if c.word == songWord {
		options = options[:0:0] // Too many to list: they're typed by name, or picked on the form (songs.go).
		out = append(out, menuChoice{label: "One by its title…", value: songWord + " ", ask: "The title, or some of it"})
	}
	for _, o := range options {
		out = append(out, menuChoice{label: capitalized(o.label), value: c.word + " " + o.value})
	}
	if c.ask != "" {
		out = append(out, menuChoice{label: c.askLabel, value: c.word + " ", ask: c.ask})
	}
	if c.many {
		out = append(out, menuChoice{label: "Go on to the next choice", value: c.word + " " + nextWord})
	}
	return out
}

func capitalized(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// packMenu lists the packs to tick. An adult pack says that it's for adults
// and nothing else: what it holds is never described here, and none is ticked
// unless the player ticks it.
func (p *newGamePicks) packMenu() []menuChoice {
	var out []menuChoice
	offered := offeredPacks()
	for _, o := range p.bundleOptions() { // bundles.go
		state := " (not ticked)"
		if o.Ticked {
			state = " (ticked)"
		}
		out = append(out, menuChoice{label: o.Label + state, value: o.Value})
	}
	for _, m := range offered {
		state := "not ticked"
		if slices.Contains(p.packs, m.ID) {
			state = "ticked"
		}
		label := packLabel(m) + " (" + state + ")"
		if fits := packFits(m, offered, p.packs); fits != "" { // pack_fit.go
			label += ": " + fits
		}
		out = append(out, menuChoice{label: label, value: "pack " + m.ID})
	}
	return out
}

// notForPlay are packs that come with the game but aren't for a town: the smoke
// test's own, and the example for whoever's making a pack.
var notForPlay = []string{"smoke", "example-lists"}

func offeredPacks() []content.Manifest {
	var packs []content.Manifest
	for _, a := range content.List() {
		if a.Problem == "" && !slices.Contains(notForPlay, a.Manifest.ID) {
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
	if bundle, ok := strings.CutPrefix(id, bundleWord+" "); ok {
		return p.tickBundle(bundle) // bundles.go
	}
	name := strings.ReplaceAll(id, "-", " ")
	if i := slices.Index(p.packs, id); i >= 0 {
		p.packs = slices.Delete(slices.Clone(p.packs), i, i+1)
		return capitalized(name) + " isn't ticked" + p.dropWithout(id) + "." // pack_fit.go
	}
	if _, err := content.Find(id); err != nil {
		return "There's no pack called " + name + "."
	}
	added := packNeeds(id, p.packs) // pack_fit.go
	packs := append(slices.Clone(p.packs), append(added, id)...)
	lists, err := composePacks(packs)
	if err != nil {
		return "That pack can't be used with the ones you've ticked: " + err.Error() + "."
	}
	if contentNeedsAdult(lists) && !adultRemembered() {
		p.asking = id
		return adultQuestion
	}
	p.packs = packs
	return capitalized(name) + " is ticked" + withWhatItNeeds(added) + "." + packNews(id, offeredPacks(), p.packs) // pack_fit.go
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
	return content.ComposeWithWords(dirs, lexicon.Pattern)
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
	out := append(slices.Clone(surprises), menuChoice{label: "Choose everything", value: everythingWord}, menuChoice{label: "See the town", value: makeTownWord})
	for _, c := range choices {
		if c.fold == "" {
			out = append(out, menuChoice{label: c.says(p) + "…", items: c.menu()})
		}
	}
	for _, fold := range selfFolds {
		group := menuChoice{label: fold + ": " + foldSays(p, choices, fold) + "…"}
		for _, c := range choices {
			if c.fold == fold {
				group.items = append(group.items, menuChoice{label: c.says(p) + "…", items: c.menu()})
			}
		}
		out = append(out, group)
	}
	if packs := p.packMenu(); len(packs) > 0 {
		out = append(out, menuChoice{label: p.packsSay() + "…", items: packs})
	}
	return append(out, menuChoice{label: "Leave the game", value: "quit"})
}

const (
	allPacksWord = "surprise me 18+"
	peacefulWord = "wholesome surprise"
	standardWord = "surprise me standard"
)

var surprises = []menuChoice{
	{label: "18+ · All packs", value: allPacksWord},
	{label: "Standard · Non-adult packs", value: standardWord},
	{label: "Wholesome Surprise · Non-adult packs, no fighting", value: peacefulWord},
}

func (p *newGamePicks) surprise(word string) error {
	offered := offeredPacks()
	allowed := make(map[string]bool)
	for _, m := range offered {
		allowed[m.ID] = word == allPacksWord || !m.Adult
	}
	var packs []string
	for _, m := range offered {
		if allowed[m.ID] && !slices.ContainsFunc(packNeeds(m.ID, nil), func(id string) bool { return !allowed[id] }) {
			packs = append(packs, m.ID)
		}
	}
	lists, err := composePacks(packs)
	if err != nil {
		return err
	}
	if word != allPacksWord && contentNeedsAdult(lists) {
		return errors.New("These packs require adult content.")
	}
	*p = newGamePicks{seed: newSeed(), businesses: -1, setup: p.setup, packs: packs}
	if word == peacefulWord {
		p.fighting = "off"
	}
	return nil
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
		if c.explain != "" {
			title += ". " + strings.TrimSuffix(c.explain, ".")
		}
	}
	fmt.Fprintln(out, title+".")
	for _, i := range items {
		if i.ask != "" {
			kind := "a number"
			if p.step < len(choices) && choices[p.step].own {
				kind = "and the words"
			}
			fmt.Fprintf(out, "  %s %s: %s\n", strings.TrimSpace(i.value), kind, i.ask)
			continue
		}
		fmt.Fprintf(out, "  %s: %s\n", i.value, i.label)
	}
}

// choose runs the menu until the player wants to see the town. A line that
// isn't one of its own is left for the preview, so a script can go straight on.
func (p *newGamePicks) choose(in *lineInput, out io.Writer, echo bool) error {
	choices := newGameChoices(p.packs...)
	list := func() {
		fmt.Fprint(out, startTitle+"\n\n")
		fmt.Fprintln(out, "A new game")
		for _, option := range surprises {
			fmt.Fprintf(out, "  %s — %s\n", option.value, option.label)
		}
		for _, c := range choices {
			if c.fold == "" || c.now(p) != "" {
				fmt.Fprintln(out, "  "+c.says(p))
			}
		}
		for _, fold := range selfFolds {
			var words []string
			for _, c := range choices {
				if c.fold == fold && c.now(p) == "" {
					words = append(words, c.word)
				}
			}
			if len(words) > 0 {
				fmt.Fprintf(out, "  %s: the seed's choice (%s)\n", fold, strings.Join(words, ", "))
			}
		}
		fmt.Fprintln(out, "  "+p.packsSay())
		fmt.Fprintln(out, "Type surprise me, choose everything or see the town, or change one, such as size village or attraction women.")
	}
	if in.form == nil || in.typing {
		list()
	}
	p.step, p.asking = -1, ""
	if p.note != "" && !in.quiet() { // Why the player is back here.
		fmt.Fprintln(out, p.note)
	}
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
		preset := slices.ContainsFunc(surprises, func(c menuChoice) bool { return c.value == said })
		mine := preset || p.asking != "" || at >= 0 || (word == "pack" || word == bundleWord) && value != "" || slices.Contains([]string{surpriseWord, everythingWord, makeTownWord}, said)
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
			if id != allPacksWord {
				say(p.tick(id))
				choices = newGameChoices(p.packs...)
				continue
			}
			said = id
			fallthrough
		case preset:
			if said == allPacksWord && !adultRemembered() {
				p.asking = said
				say(adultQuestion)
				continue
			}
			if err := p.surprise(said); err != nil {
				say(err.Error())
				continue
			}
			return nil
		case said == surpriseWord:
			*p = newGamePicks{seed: newSeed(), businesses: -1, setup: p.setup, packs: p.packs, fighting: p.fighting}
			return nil
		case said == everythingWord:
			if p.step = 0; !in.quiet() { // The form shows every choice already.
				p.asks(choices, out)
			}
		case said == makeTownWord, said == "" && p.step < 0:
			if err := p.self.Fair(p.difficulty); err != nil {
				say(err.Error()) // Before the town's made (fair_start.go).
				continue
			}
			return nil
		case (word == "pack" || word == bundleWord) && value != "":
			had := len(p.packs)
			id := strings.ReplaceAll(value, " ", "-")
			if word == bundleWord {
				id = bundleWord + " " + id
			}
			say(p.tick(id))
			if len(p.packs) != had {
				if p.packNote(had) { // The form shows the tick itself; anything more is said (pack_fit.go).
					p.note = ""
				}
				p.settle()
				choices = newGameChoices(p.packs...)
			}
		case at >= 0:
			if value == seedsPick {
				value = ""
			} else if choices[at].own { // As they typed it, capitals and all.
				_, value, _ = strings.Cut(strings.Join(strings.Fields(line), " "), " ")
			}
			if choices[at].many && value == nextWord {
				if p.step == at {
					if p.step++; !in.quiet() {
						p.asks(choices, out)
					}
				}
				continue
			}
			if err := choices[at].set(p, value); err != nil {
				say(err.Error())
				continue
			}
			say(choices[at].says(p) + ".")
			p.note = "" // The form shows the pick itself.
			if choices[at].fold == foldSkills && value != "" {
				say(evenedOut)
			}
			if p.step == at && (!choices[at].many || value == "") {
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
	s.NoFights = p.fighting == "off"
	s.Town, s.Population, s.Content = size, population, lists
	s.Difficulty, s.Vegan = p.difficulty, p.food == "vegan"
	s.Era, s.Setting = splitEra(p.era) // era_climate.go
	s.Climate, s.Region = p.climate, p.region
	s.SeasonDays, s.Starts = seasonDays(p.year), p.starts
	s.TalkMix, s.GrewUp = p.talk, p.grewUp
	s.Speech = p.speechPick()
	s.Rowdiness = p.rowdy
	s.Background, s.Reason = p.background, p.reason
	s.Businesses, s.BusinessesChosen = max(p.businesses, 0), p.businesses >= 0
	s.StartingJob = 0
	self := p.self
	s.Self = &self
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
		seed, line, err := chooseTown(p.setup, scope, p.seed, in, out, echo, &p.took)
		p.seed, p.note = seed, ""
		if errors.Is(err, simulation.ErrNameTaken) {
			p.note = "Someone in this town is already called " + p.self.Name + ". Choose another name, or let the seed choose."
			p.self.Name = ""
			continue
		}
		if !errors.Is(err, errChange) {
			return seed, line, err
		}
	}
}

// errChange is the player going back from the preview to the choices.
var errChange = errors.New("change the choices")
