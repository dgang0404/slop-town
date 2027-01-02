// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// The start screen as a form, with boxes to tick and numbers to slide (owner,
// 19 December 2026). It's made from the same choices the typed menu offers, so
// the terminal (form_keys.go), the page (internal/view/web/start.js) and a
// typed line all come to the same picks.

const startTitle = "How's one like it's slop?" // The owner's words, 20 December 2026 (before, “How does one like one's slop?”).

// readStartForm draws a form at the terminal and gives the command chosen on
// it. It gives errTyping when the player would rather type.
type readStartForm func(form func() *view.StartForm, menu menuSource) (string, error)

var errTyping = errors.New("type instead")

// ask reads one line from whatever is offered: the form where it can be
// drawn, and the page's copy of it, or else the prompt with its menu.
func (l *lineInput) ask(form func() *view.StartForm, menu menuSource, difficulty string) (string, error) {
	if !l.launched {
		return l.askOnce(form, menu, difficulty)
	}
	note := ""
	for {
		line, err := l.askOnce(func() *view.StartForm {
			f := form()
			if f.Page == "games" {
				f.Fields = append(f.Fields, opensField())
			}
			if f.Page == "choices" {
				f.Fields = append([]view.StartField{l.settingsField()}, f.Fields...) // start_settings.go
				f.Note = cmp.Or(note, f.Note)
			}
			return f
		}, menu, difficulty)
		if level, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(line)), resolutionWord+" "); err == nil && ok {
			said, saveErr := saveResolution(level)
			if note = said; saveErr != nil {
				note = saveErr.Error()
			}
			if !l.quiet() {
				fmt.Fprintln(l.out, note)
			}
			continue
		}
		if said, ok := l.startSetting(line); err == nil && ok {
			if note = said; !l.quiet() {
				fmt.Fprintln(l.out, note)
			}
			continue
		}
		where, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(line)), opensWord)
		if err != nil || !ok || where != opensBrowser && where != opensTerminal {
			return line, err
		}
		note = "Next time it opens that way."
		if err := saveSettings(map[string]any{"opens_in": where}); err != nil {
			note = fmt.Sprintf("That couldn't be saved for next time: %v.", err)
		}
		if !l.quiet() {
			fmt.Fprintln(l.out, note)
		}
	}
}

// Where the game opens, the browser's page unless the player would rather
// have the terminal alone (owner, 19 December 2026). It's kept with their
// settings, and only the launcher asks.
const (
	opensWord     = "opens in "
	opensBrowser  = "browser"
	opensTerminal = "terminal"
)

func opensIn() string {
	var s struct {
		In string `json:"opens_in"`
	}
	if path, err := settingsPath(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			json.Unmarshal(data, &s)
		}
	}
	if s.In == opensTerminal {
		return opensTerminal
	}
	return opensBrowser
}

func opensField() view.StartField {
	now := opensIn()
	f := view.StartField{Group: "Next time", Title: "Opens in", Options: []view.StartOption{
		{Label: "The browser, with the terminal beside it", Value: opensWord + opensBrowser, Ticked: now == opensBrowser},
		{Label: "The terminal only", Value: opensWord + opensTerminal, Ticked: now == opensTerminal}}}
	for _, o := range f.Options {
		if o.Ticked {
			f.Says = strings.ToLower(o.Label[:1]) + o.Label[1:]
		}
	}
	return f
}

func (l *lineInput) askOnce(form func() *view.StartForm, menu menuSource, difficulty string) (string, error) {
	if l.web != nil {
		l.web.Form = form
		defer func() { l.web.Form = nil }()
	}
	if len(l.back) == 0 && l.form != nil && !l.typing {
		line, err := l.form(form, menu)
		if !errors.Is(err, errTyping) {
			return line, err
		}
		l.typing = true
		l.hint()
		return "", err
	}
	limit := responseLimit(difficulty)
	if l.form != nil || l.web != nil {
		limit = 0 // A form is read at leisure: the timed prompts begin with the game.
	}
	line, _, err := l.read(menu, false, limit)
	return line, err
}

// quiet reports whether the form shows what a choice came to, so the
// scrollback needn't.
func (l *lineInput) quiet() bool { return l.web != nil || l.form != nil && !l.typing }

func startGroup(word string) string {
	switch word {
	case "background", "reason":
		return "You"
	case "difficulty", "fighting":
		return "How it plays"
	}
	return "The town"
}

// field is one choice as boxes, and a number where it takes one.
func (c newGameChoice) field(p *newGamePicks) view.StartField {
	now := c.now(p)
	_, says, _ := strings.Cut(c.says(p), ": ")
	f := view.StartField{Group: startGroup(c.word), Title: c.title, Says: says, Note: c.explain}
	if c.word == "seed" {
		f.Options = []view.StartOption{{Label: "Draw a new seed", Value: "seed " + seedsPick, Action: true}}
		f.Number = &view.StartNumber{Command: "seed", Label: "The same seed and choices make the same town again:", Now: p.seed, On: true}
		return f
	}
	f.Many = c.many
	if c.word == "look" { // A button, so it can be pressed again for another.
		f.Options = []view.StartOption{{Label: "Let the seed choose", Value: "look " + seedsPick, Ticked: now == ""}, {Label: "Pick a look for me, or another", Value: "look surprise", Action: true}}
		return f
	}
	f.Options = []view.StartOption{{Label: "Let the seed choose", Value: c.word + " " + seedsPick, Ticked: now == ""}}
	if c.narrows {
		f.Options[0].Label = "Any"
	}
	if c.usual != "" {
		f.Options[0].Label = capitalized(c.usual)
	}
	for _, o := range c.options {
		if c.fits != nil && !c.fits(p, o.value) {
			if c.word != songWord {
				f.Note = "These are the ones that fit who you are."
			}
			continue
		}
		option := view.StartOption{Label: capitalized(o.label), Value: c.word + " " + o.value, Ticked: o.value == now || c.ticked(p, o.value)}
		if c.flips != nil {
			if f := c.flips(p, o.value); f != nil {
				option = view.StartOption{Label: capitalized(f.label), Value: c.word + " " + f.value, Ticked: true, Slots: f.slots}
			}
		}
		if c.word == songWord {
			option.Hear = "/music/" + o.value
		}
		if c.word == figureWord { // The page shows each figure as it looks on the map.
			n, _ := strconv.Atoi(o.value)
			option.Image = view.FigureImage(n)
		}
		f.Options = append(f.Options, option)
	}
	if c.word == songWord {
		f.Options = append(f.Options, view.StartOption{Label: "Show me others", Value: songWord + " " + otherSongs, Action: true})
		f.Text = &view.StartText{Command: songWord, Label: "Or one by its title:"}
	}
	if c.own {
		f.Text = &view.StartText{Command: c.word, Label: c.ask + ":", Now: now}
	}
	if c.most > 0 {
		n, err := strconv.Atoi(now)
		if f.Number = (&view.StartNumber{Command: c.word, Label: c.numberLabel, Unit: c.unit, Min: int64(c.least), Max: int64(c.most), Now: int64(n), On: err == nil}); err != nil {
			f.Number.Now = int64(c.middling)
		} else {
			f.Says = now + " " + c.unit
		}
	}
	return f
}

func (p *newGamePicks) form(choices []newGameChoice) *view.StartForm {
	if p.asking != "" {
		return &view.StartForm{Page: "adult", Title: adultQuestion, Buttons: []view.StartOption{{Label: "Yes, I am 18 or over", Value: "yes"}, {Label: "No", Value: "no"}}}
	}
	f := &view.StartForm{Page: "choices", Title: startTitle, Note: p.note}
	quick := view.StartField{Title: "Surprise me", Says: "Everything else comes from the seed", Many: true}
	for _, c := range surprises {
		quick.Options = append(quick.Options, view.StartOption{Label: c.label, Value: c.value, Action: true})
	}
	f.Fields = append(f.Fields, quick)
	for _, c := range choices {
		if c.word == "background" { // Who they are comes before what they do.
			f.Fields = append(f.Fields, foldField(p, choices, foldIdentity))
		}
		if c.fold == "" {
			f.Fields = append(f.Fields, c.field(p))
		}
	}
	for _, fold := range selfFolds[1:] {
		f.Fields = append(f.Fields, foldField(p, choices, fold))
	}
	order := []string{"The town", "You", "How it plays"}
	slices.SortStableFunc(f.Fields, func(a, b view.StartField) int {
		return slices.Index(order, a.Group) - slices.Index(order, b.Group)
	})
	packs := view.StartField{Group: "How it plays", Title: "Packs", Many: true}
	_, packs.Says, _ = strings.Cut(p.packsSay(), ": ")
	offered := offeredPacks()
	for _, a := range offered {
		label := packLabel(a)
		if fits := packFits(a, offered, p.packs); fits != "" { // pack_fit.go
			label += ": " + fits
		}
		packs.Options = append(packs.Options, view.StartOption{Label: label, Value: "pack " + a.ID, Ticked: slices.Contains(p.packs, a.ID)})
	}
	if sets := p.bundleOptions(); len(sets) > 0 { // bundles.go
		field := view.StartField{Group: "How it plays", Title: "Packs that go together", Many: true, Options: sets, Says: "none"}
		var on []string
		for _, o := range sets {
			if o.Ticked {
				name, _, _ := strings.Cut(o.Label, ": ")
				on = append(on, name)
			}
		}
		if len(on) > 0 {
			field.Says = strings.Join(on, ", ")
		}
		f.Fields = append(f.Fields, field)
	}
	if len(packs.Options) > 0 {
		f.Fields = append(f.Fields, packs)
	}
	f.Buttons = []view.StartOption{{Label: "See the town", Value: makeTownWord, Main: true}, {Label: "Leave the game", Value: "quit"}}
	return f
}

// pickJob is a job ticked on the form, before beginning with it.
const pickJob = "pick job "

func previewForm(seed int64, lines, jobs, notes []string, chosen int, regenerate bool, note string) *view.StartForm {
	f := &view.StartForm{Page: "town " + strconv.FormatInt(seed, 10), Title: "A look at your town", Lines: lines, Note: note}
	if len(jobs) > 0 {
		work := view.StartField{Title: "Your job", Options: []view.StartOption{
			{Label: "The job the town picks", Value: pickJob + seedsPick, Ticked: chosen == 0},
			{Label: "No job yet: apply later", Value: pickJob + "none", Ticked: chosen == -1}}}
		for i, label := range jobs {
			work.Options = append(work.Options, view.StartOption{Label: capitalized(label), Value: pickJob + strconv.Itoa(i+1), Ticked: chosen == i+1})
		}
		for _, o := range work.Options {
			if o.Ticked {
				work.Says = o.Label
			}
		}
		work.Note = "Tick a job to see what its work is and how a shift of it plays."
		if chosen > 0 && chosen <= len(notes) && notes[chosen-1] != "" {
			work.Note = notes[chosen-1] // The ticked job's work, and its game.
		}
		if slices.ContainsFunc(jobs, func(j string) bool { return strings.Contains(j, " at number ") }) {
			work.Note += " Where a town has two shops alike, the number is the shop's own, on its street."
		}
		f.Fields = []view.StartField{work}
	}
	f.Buttons = []view.StartOption{{Label: "Begin in this town", Value: beginWord, Main: true}}
	if regenerate {
		f.Buttons = append(f.Buttons, view.StartOption{Label: "Draw another town", Value: regenerateWord})
	}
	f.Buttons = append(f.Buttons, view.StartOption{Label: "Change the choices", Value: changeWord}, view.StartOption{Label: "Leave the game", Value: "quit"})
	return f
}

// startingJob reads the job in “job 3” or “pick job 3”: 0 is the town's pick
// and -1 none yet.
func startingJob(arg string, jobs []string) (int, bool) {
	switch arg {
	case "none":
		return -1, true
	case seedsPick:
		return 0, true
	}
	n, err := strconv.Atoi(arg)
	return n, err == nil && n >= 1 && n <= len(jobs)
}

// sizeInTheMiddle is where the size slider starts: a number the seed's own
// large town could have.
const sizeInTheMiddle = 150

// mostPlaces is as far as the slider for places of business goes. More can be
// typed, and a small town opens only as many as it has people for.
const mostPlaces = 50

var sizeRange = [2]int{simulation.MinPopulation, simulation.MaxPopulation}
