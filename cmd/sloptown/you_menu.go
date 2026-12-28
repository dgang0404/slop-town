// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/dgang0404/slop-town/internal/view"
)

// Who the player is, for the new-game menu (owner, 19 December 2026: "let the
// user have the choice to pick" everything that could be seeded). There are a
// lot of these, so they fold away under six headings. A nature is picked in
// words, never as a number.
const (
	foldIdentity = "Name and identity"
	foldLooks    = "How you look"
	foldBody     = "Tattoos, piercings and other changes" // Owner, 28 December 2026.
	foldNature   = "Your nature"
	foldSkills   = "What you're good at"
	foldLife     = "Your life"
	foldSongs    = "Your music"
)

var selfFolds = []string{foldIdentity, foldLooks, foldBody, foldNature, foldSkills, foldLife, foldSongs}

const nextWord = "done" // Goes on from a choice with several boxes, in “choose everything”.

// selfChoices are the choices about the player. The packs may bring hopes of
// their own.
func selfChoices(packs []string) []newGameChoice {
	var out []newGameChoice
	one := func(fold, word, title string, field func(*simulation.Self) *string, options []newGameOption) {
		out = append(out, newGameChoice{word: word, title: title, fold: fold, options: options,
			now: func(p *newGamePicks) string { return *field(&p.self) },
			set: func(p *newGamePicks, v string) error {
				if v != "" && !slices.ContainsFunc(options, func(o newGameOption) bool { return o.value == v }) {
					return errors.New("Choose one from the list.")
				}
				*field(&p.self) = v
				return nil
			}})
	}
	several := func(fold, word, title string, most int, field func(*simulation.Self) *[]string, options []newGameOption) {
		out = append(out, newGameChoice{word: word, title: title, fold: fold, many: true, options: options,
			now: func(p *newGamePicks) string { return strings.Join(*field(&p.self), ", ") },
			set: func(p *newGamePicks, v string) error {
				now := field(&p.self)
				switch {
				case v == "":
					*now = nil
					return nil
				case !slices.ContainsFunc(options, func(o newGameOption) bool { return o.value == v }):
					return errors.New("Choose one from the list.")
				case slices.Contains(*now, v):
					*now = slices.DeleteFunc(slices.Clone(*now), func(s string) bool { return s == v })
				case v == simulation.NoShadow:
					*now = []string{v}
				case len(*now) >= most:
					return fmt.Errorf("That's as many as you can have: %d.", most)
				default:
					had := *now
					*now = nil
					for _, o := range options { // In the list's order, so the same picks make the same town.
						if o.value != simulation.NoShadow && (o.value == v || slices.Contains(had, o.value)) {
							*now = append(*now, o.value)
						}
					}
				}
				if len(*now) == 0 {
					*now = nil
				}
				return nil
			}})
	}
	level := func(fold, name, title string, low, middle, high string) {
		one(fold, name, title, nil, []newGameOption{{low, simulation.SelfLow}, {middle, simulation.SelfMiddle}, {high, simulation.SelfHigh}})
		c := &out[len(out)-1]
		c.now = func(p *newGamePicks) string { return p.self.Nature[name] }
		c.set = func(p *newGamePicks, v string) error {
			if v != "" && !slices.ContainsFunc(c.options, func(o newGameOption) bool { return o.value == v }) {
				return errors.New("Choose one from the list.")
			}
			if v == "" {
				delete(p.self.Nature, name)
				return nil
			}
			if p.self.Nature == nil {
				p.self.Nature = map[string]string{}
			}
			p.self.Nature[name] = v
			return nil
		}
	}

	out = append(out, newGameChoice{word: "name", title: "Name", fold: foldIdentity, ask: "Your name", askLabel: "A name of your own…", own: true,
		now: func(p *newGamePicks) string { return p.self.Name },
		set: func(p *newGamePicks, v string) (err error) {
			if v != "" {
				if v, err = simulation.SelfName(v); err != nil {
					return err
				}
			}
			p.self.Name = v
			return nil
		}})
	one(foldIdentity, "pronouns", "Pronouns", func(s *simulation.Self) *string { return &s.Pronouns }, []newGameOption{{"she and her", "she"}, {"he and him", "he"}, {"they and them", "they"}})
	var identities, attractions []newGameOption
	if who, drawn, err := lexicon.Identities(); err == nil {
		for _, w := range who {
			identities = append(identities, newGameOption{w.Label, w.Label})
		}
		for _, d := range drawn {
			attractions = append(attractions, newGameOption{d, d})
		}
	}
	one(foldIdentity, "identity", "Identity", func(s *simulation.Self) *string { return &s.Identity }, identities)
	idChoice := &out[len(out)-1]
	idSet := idChoice.set
	idChoice.set = func(p *newGamePicks, v string) error {
		if err := idSet(p, v); err != nil {
			return err
		}
		if p.self.Genitals != "" && p.self.Identity != "" && !slices.Contains(simulation.GenitalsAllowed(p.self.Identity), p.self.Genitals) {
			p.self.Genitals = ""
		}
		return nil
	}
	one(foldIdentity, "attraction", "Drawn to", func(s *simulation.Self) *string { return &s.Attraction }, attractions)
	out = append(out, newGameChoice{word: "age", title: "Age", fold: foldIdentity, ask: fmt.Sprintf("Your age, from %d to %d", simulation.YoungestAge, simulation.OldestAge), askLabel: "An age of your own…", own: true,
		now: func(p *newGamePicks) string {
			if p.self.Age == 0 {
				return ""
			}
			return strconv.Itoa(p.self.Age)
		},
		set: func(p *newGamePicks, v string) error {
			if v == "" {
				p.self.Age = 0
				return nil
			}
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < simulation.YoungestAge || n > simulation.OldestAge {
				return fmt.Errorf("Type a number from %d to %d.", simulation.YoungestAge, simulation.OldestAge)
			}
			p.self.Age = n
			return nil
		}})
	var bornIn, bornOn []newGameOption
	for _, s := range simulation.Seasons() {
		bornIn = append(bornIn, newGameOption{s, s})
	}
	for _, d := range simulation.BirthDays() {
		bornOn = append(bornOn, newGameOption{"day " + d, d})
	}
	one(foldIdentity, "season", "Birthday: the season", func(s *simulation.Self) *string { return &s.BornSeason }, bornIn)
	one(foldIdentity, "birthday", "Birthday: the day of it", func(s *simulation.Self) *string { return &s.BornDay }, bornOn)

	out = append(out, lookChoices()...)
	bodyOpts := []newGameOption{{"a penis", simulation.GenitalsPenis}, {"a vulva", simulation.GenitalsVulva}, {"both", simulation.GenitalsBoth}}
	out = append(out, newGameChoice{word: "genitals", title: "Body", fold: foldLooks, options: bodyOpts,
		now: func(p *newGamePicks) string { return p.self.Genitals },
		set: func(p *newGamePicks, v string) error {
			if v != "" && !slices.ContainsFunc(bodyOpts, func(o newGameOption) bool { return o.value == v }) {
				return errors.New("Choose one from the list.")
			}
			if v != "" && p.self.Identity != "" && !slices.Contains(simulation.GenitalsAllowed(p.self.Identity), v) {
				return errors.New("That body does not fit how you identify.")
			}
			p.self.Genitals = v
			return nil
		}})
	if closePackOn(packs) {
		likes := []newGameOption{{"it slow", "slow"}, {"kissing", "kiss"}, {"leading", "lead"}, {"being led", "led"}, {"being talked to", "words"}, {"the lamp on", "look"}, {"holding off", "hold"}, {"trying to hold", "try"}}
		one(foldLooks, "bed", "What you like in bed", func(s *simulation.Self) *string { return &s.CloseLike }, likes)
		one(foldLooks, "pace", "How hard you like it", func(s *simulation.Self) *string { return &s.ClosePace }, []newGameOption{{"gentle", "gentle"}, {"as it comes", "even"}, {"hard", "hard"}})
	}
	if playPackOn(packs) {
		one(foldLooks, "play", "Agreed play", func(s *simulation.Self) *string { return &s.ClosePlay }, []newGameOption{{"being held", "held"}, {"being led", "led"}, {"watching", "watched"}})
	}
	one(foldLooks, "eyesight", "Glasses or not", func(s *simulation.Self) *string { return &s.Eyesight }, []newGameOption{
		{"good eyes: no glasses needed", simulation.EyesightGood},
		{"weak eyes: you notice less till you buy glasses, and a bit brighter with them on", simulation.EyesightWeak}})

	level(foldNature, "outgoing", "With people", "introverted", "in between", "outgoing")
	level(foldNature, "curious", "With new things", "set in your ways", "in between", "curious")
	level(foldNature, "careful", "With plans", "easygoing", "in between", "careful")
	level(foldNature, "warm", "With feelings", "prickly", "in between", "warm")
	level(foldNature, "nerves", "Under pressure", "calm", "in between", "focused")
	shadows := []newGameOption{{"none of them strongly", simulation.NoShadow}}
	for _, s := range simulation.ShadowSides() {
		shadows = append(shadows, newGameOption{s.Said, s.Key})
	}
	several(foldNature, "shadow", "Shadow sides", len(shadows), func(s *simulation.Self) *[]string { return &s.Shadow }, shadows)

	for _, a := range [][2]string{{"strength", "Strength"}, {"walking", "Walking"}, {"intellect", "Learning"}, {"charm", "Charm"}, {"coordination", "Deft hands"}, {"perception", "Noticing things"}, {"endurance", "Time with people"}} {
		level(foldSkills, a[0], a[1], "not a strong point", "about average", "a strong point")
		c := &out[len(out)-1]
		c.set = pickSkill(a[0], c.set)
	}

	var hobbies, hopes []newGameOption
	for _, kind := range simulation.HobbyKinds() {
		label := kind
		if said, err := lexicon.Pattern("hobby-" + kind); err == nil && said != "" {
			// “Playing music”: the sentence without its start, whose word a town picks.
			if _, doing, ok := strings.Cut(said, "} "); ok {
				said = capitalized(strings.TrimSuffix(doing, "."))
			}
			label = said
		}
		hobbies = append(hobbies, newGameOption{label, kind})
	}
	var instruments []newGameOption
	for _, name := range simulation.Instruments {
		instruments = append(instruments, newGameOption{name, name})
	}
	one(foldSongs, "instrument", "An instrument you play", func(s *simulation.Self) *string { return &s.Instrument }, instruments)
	several(foldLife, "hobby", "Hobbies, up to three", 3, func(s *simulation.Self) *[]string { return &s.Hobbies }, hobbies)
	for _, g := range hopesWith(packs) {
		hopes = append(hopes, newGameOption{g.Name, g.ID})
	}
	one(foldLife, "hope", "You hope for", func(s *simulation.Self) *string { return &s.Hope }, hopes)
	homes := map[string]string{"house": "a house", "apartment": "an apartment", "van": "a van, parked by the kerb", "basement": "someone's basement"}
	var places []newGameOption
	for _, kind := range simulation.HomeKinds() {
		places = append(places, newGameOption{homes[kind], kind})
	}
	one(foldLife, "home", "Home", func(s *simulation.Self) *string { return &s.Home }, places)
	one(foldLife, "money", "Money to start with", func(s *simulation.Self) *string { return &s.Purse }, []newGameOption{{"not much", simulation.SelfLow}, {"enough", simulation.SelfMiddle}, {"plenty", simulation.SelfHigh}})
	one(foldLife, "known", "Who knows you", func(s *simulation.Self) *string { return &s.Known }, []newGameOption{{"everyone in town", simulation.KnownByAll}, {"the people at the main workplace", simulation.KnownAtWork}, {"nobody yet", simulation.KnownByNone}})
	for i := range out {
		out[i].explain = selfExplained[out[i].word]
	}
	return append(out, songChoices()...) // songs.go
}

// lookChoices are the parts of how the player looks, and a whole look at once.
// What isn't picked is the seed's, as everyone else's is (looks.go). A line
// with words that flip (look_flips.sql) is ticked with the player's words in
// it, and each such word has a row of its own to flip it with.
func lookChoices() []newGameChoice {
	book, err := simulation.LookBookFrom(lexicon.Pattern)
	if err != nil {
		return nil
	}
	const another = "surprise"
	out := []newGameChoice{{word: "look", title: "The whole look", fold: foldLooks, options: []newGameOption{{"every part picked: choose this again for another look", another}},
		now: func(p *newGamePicks) string {
			for _, part := range simulation.LookParts() {
				if book.Offered(part) && p.self.Look[part] == "" {
					return ""
				}
			}
			return another
		},
		set: func(p *newGamePicks, v string) error {
			switch v {
			case "":
				p.self.Look = nil
			case another:
				look := map[string]string{}
				for _, part := range simulation.LookParts() {
					if book.Offered(part) {
						look[part] = book.Some(part, rand.IntN)
					}
				}
				p.self.Look = look
			default:
				return errors.New("Choose one from the list.")
			}
			return nil
		}}}
	titles := map[string]string{"height": "Height", "build": "Build", "hair": "Hair", "face": "Face", "eyes": "Eyes", "skin": "Skin", "voice": "Voice",
		"hands": "Hands", "limbs": "Arms and legs", "mark": "What people notice", "mark2": "Something else people notice", "tattoo": "Tattoos", "piercing": "Piercings", "bodymod": "Other changes", "carriage": "How you carry yourself"}
	for _, part := range simulation.LookParts() {
		if !book.Offered(part) {
			continue
		}
		if book.Many(part) {
			out = append(out, manyLookChoice(book, part, titles[part]))
			continue
		}
		var options []newGameOption
		for _, w := range book.Lines[part] {
			options = append(options, newGameOption{strings.TrimSuffix(w, "."), w})
		}
		out = append(out, newGameChoice{word: part, title: titles[part], fold: foldLooks, options: options,
			now: func(p *newGamePicks) string { return p.self.Look[part] },
			flips: func(p *newGamePicks, line string) *flipped {
				now := p.self.Look[part]
				if now == "" || book.Line(part, now) != book.Line(part, line) {
					return nil
				}
				f := &flipped{label: strings.TrimSuffix(now, "."), value: now}
				for _, s := range book.Slots(part, now) {
					f.slots = append(f.slots, view.StartSlot{Word: s.Word, Back: part + " " + s.Back, On: part + " " + s.On, Of: s.Of})
				}
				return f
			},
			set: func(p *newGamePicks, v string) error {
				look := maps.Clone(p.self.Look)
				if v == "" {
					if delete(look, part); len(look) == 0 {
						look = nil
					}
					p.self.Look = look
					return nil
				}
				typed := strings.TrimSpace(strings.ReplaceAll(v, "'", "’"))
				if !strings.HasSuffix(typed, ".") {
					typed += "."
				}
				said := book.Said(part, typed)
				if said == "" {
					return errors.New("Choose one from the list.")
				}
				if look == nil {
					look = map[string]string{}
				}
				look[part] = said
				p.self.Look = look
				return nil
			}})
	}
	return out
}

// manyLookChoice is a part that takes up to three lines (owner, 20 December
// 2026), kept one to a line. Ticking a line adds it, ticking it again takes
// it back, and a line about the same thing as one already ticked takes its
// place: a face can have a broken nose and a dimple, not two noses.
func manyLookChoice(book simulation.LookBook, part, title string) newGameChoice {
	var options []newGameOption
	for _, w := range book.Lines[part] {
		options = append(options, newGameOption{strings.TrimSuffix(w, "."), w})
	}
	// mine is which of the ticked lines is a form of the option line, or -1.
	mine := func(p *newGamePicks, line string) (int, []string) {
		lines := simulation.LookLines(p.self.Look[part])
		want := book.Line(part, line)
		return slices.IndexFunc(lines, func(l string) bool { return want >= 0 && book.Line(part, l) == want }), lines
	}
	fold, none := foldLooks, simulation.NoBodyArt(part)
	if none != "" {
		fold = foldBody
	}
	return newGameChoice{word: part, title: title + fmt.Sprintf(" (up to %d)", simulation.LookMost(part)), fold: fold, many: true, options: options,
		now: func(p *newGamePicks) string { return p.self.Look[part] },
		flips: func(p *newGamePicks, line string) *flipped {
			at, lines := mine(p, line)
			if at < 0 {
				return nil
			}
			now := lines[at]
			f := &flipped{label: strings.TrimSuffix(now, "."), value: now}
			for _, s := range book.Slots(part, now) {
				f.slots = append(f.slots, view.StartSlot{Word: s.Word, Back: part + " " + s.Back, On: part + " " + s.On, Of: s.Of})
			}
			return f
		},
		set: func(p *newGamePicks, v string) error {
			look := maps.Clone(p.self.Look)
			if look == nil {
				look = map[string]string{}
			}
			if v == "" {
				delete(look, part)
			} else {
				typed := strings.TrimSpace(strings.ReplaceAll(v, "'", "’"))
				if !strings.HasSuffix(typed, ".") {
					typed += "."
				}
				said := book.Said(part, typed)
				if said == "" {
					return errors.New("Choose one from the list.")
				}
				at, lines := mine(p, said)
				if none != "" && at < 0 { // None goes when one's ticked, and all of them go for none.
					if said == none {
						lines = nil
					}
					lines = slices.DeleteFunc(lines, func(l string) bool { return l == none })
				}
				switch {
				case at >= 0 && strings.EqualFold(lines[at], said): // Ticked again: taken back.
					lines = slices.Delete(lines, at, at+1)
				case at >= 0: // A word flipped.
					lines[at] = said
				default:
					feature := book.Feature(part, said)
					if same := slices.IndexFunc(lines, func(l string) bool { return book.Feature(part, l) == feature }); same >= 0 {
						lines[same] = said // About the same thing: it takes that one's place.
					} else if len(lines) >= simulation.LookMost(part) {
						return fmt.Errorf("That's %d already. Untick one first.", simulation.LookMost(part))
					} else {
						lines = append(lines, said)
					}
				}
				if len(lines) == 0 {
					delete(look, part)
				} else {
					look[part] = strings.Join(lines, "\n")
				}
			}
			if len(look) == 0 {
				look = nil
			}
			p.self.Look = look
			return nil
		}}
}

func closePackOn(packs []string) bool {
	lists, err := composePacks(packs)
	return err == nil && lists != nil && slices.Contains(lists.Themes, simulation.ThemeCloseCompany)
}

func playPackOn(packs []string) bool {
	lists, err := composePacks(packs)
	return err == nil && lists != nil && slices.Contains(lists.Themes, simulation.ThemeAgreedPlay)
}

func hopesWith(packs []string) []simulation.Goal {
	lists, err := composePacks(packs)
	if err != nil {
		lists = nil
	}
	return simulation.GoalsWith(lists)
}

// settle lets go of a hope that came from a pack that isn't ticked any more.
func (p *newGamePicks) settle() {
	if hope := p.self.Hope; hope != "" && !slices.ContainsFunc(hopesWith(p.packs), func(g simulation.Goal) bool { return g.ID == hope }) {
		p.self.Hope = ""
	}
}

// askYou makes the picks of the -you flags, each written as the menu takes it.
func (p *newGamePicks) askYou(asked []string) error {
	choices := selfChoices(p.packs)
	for _, line := range asked {
		word, value, _ := strings.Cut(strings.Join(strings.Fields(line), " "), " ")
		at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == strings.ToLower(word) })
		if at < 0 || value == "" {
			var words []string
			for _, c := range choices {
				words = append(words, c.word)
			}
			return fmt.Errorf("-you %q: begin with one of %s, then your choice", line, strings.Join(words, ", "))
		}
		if !choices[at].own {
			value = strings.ToLower(value)
		}
		if err := choices[at].set(p, value); err != nil {
			return fmt.Errorf("-you %q: %w", line, err)
		}
	}
	return nil
}

const evenedOut = "The others are filled in to even it out, so you have all your points. Change any you like."

// pickSkill sets one skill as the player picked it, and fills in the ones they
// haven't picked (owner, 28 December 2026), so nobody has to work out what's left
// to tick or starts weaker than they need to. Giving the last of them back to the
// seed gives them all back.
func pickSkill(name string, set func(*newGamePicks, string) error) func(*newGamePicks, string) error {
	return func(p *newGamePicks, v string) error {
		was, hand := maps.Clone(p.self.Nature), maps.Clone(p.skills)
		if err := set(p, v); err != nil {
			return err
		}
		if p.skills == nil {
			p.skills = map[string]bool{}
		}
		if p.skills[name] = true; v == "" {
			delete(p.skills, name)
		}
		if len(p.skills) == 0 {
			for _, one := range simulation.SelfAbilities() {
				delete(p.self.Nature, one)
			}
			return nil
		}
		if p.self.EvenSkills(p.skills, name) {
			return nil
		}
		p.self.Nature, p.skills = was, hand
		if v == simulation.SelfHigh {
			return errors.New("That's as many strong points as you can have: each needs one that isn't. Change one of them first.")
		}
		return errors.New("That's as many as you can have that aren't strong points. Change one of them first.")
	}
}

// foldSays is how much under a heading the player has picked.
func foldSays(p *newGamePicks, choices []newGameChoice, fold string) string {
	n := 0
	for _, c := range choices {
		if c.fold == fold && c.word != "look" && !c.narrows && c.now(p) != "" { // The whole look is counted by its parts.
			n++
		}
	}
	if n == 0 {
		return "the seed's choice"
	}
	says := fmt.Sprintf("%d chosen, the rest by the seed", n)
	if fold == foldSongs {
		n = len(p.self.Songs)
		says = fmt.Sprintf("%d of three songs chosen", n)
		if p.self.Instrument != "" {
			return "the " + p.self.Instrument + ", and " + says
		}
		if n == simulation.SongsOfYourOwn {
			return "all three chosen"
		}
		return says
	}
	if strong, weak := p.self.SkillsPicked(); fold == foldSkills && strong > 0 {
		says = fmt.Sprintf("strong points %d, not strong %d", strong, weak)
		if strong > weak {
			says += fmt.Sprintf(": pick %d more that you're not strong at", strong-weak) // simulation/fair_start.go
		} else if strong == weak {
			says += ": all evened out"
		}
	}
	return says
}

func foldField(p *newGamePicks, choices []newGameChoice, fold string) view.StartField {
	f := view.StartField{Group: "You", Title: fold, Says: foldSays(p, choices, fold), Note: foldExplained[fold]}
	for _, c := range choices {
		if c.fold == fold {
			inner := c.field(p)
			inner.Group = ""
			f.Fields = append(f.Fields, inner)
		}
	}
	return f
}
