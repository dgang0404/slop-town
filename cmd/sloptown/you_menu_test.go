// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
)

// A name someone in town has is asked for again, and the rest of the picks stay.
func TestATakenNameIsAskedAgain(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	setup := measureSetup(30)
	c, err := setup.NewCoordinator(scope, 5)
	if err != nil {
		t.Fatal(err)
	}
	taken := c.Town().PersonName(c.Town().TownsfolkID(1))
	var out bytes.Buffer
	p := &newGamePicks{seed: 5, town: "30", businesses: -1, setup: &setup}
	in := newLineInput(strings.NewReader("name "+taken+"\nattraction women\nsee the town\nsee the town\nbegin\n"), io.Discard, nil)
	if _, _, err := p.newGame(scope, in, &out, false); err != nil || p.self.Name != "" || p.self.Attraction != "women" || !strings.Contains(out.String(), "already called "+taken) || !strings.Contains(out.String(), "You're drawn to women.") {
		t.Fatal(err, p.self, out.String())
	}
}

// Several boxes in one choice: none clears the rest, three hobbies are the
// most, and “choose everything” waits for the player to go on.
func TestSeveralBoxes(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	var out bytes.Buffer
	if err := p.choose(newLineInput(strings.NewReader("shadow flare\nshadow none\nhobby music\nhobby dancing\nhobby painting\nhobby yo-yo\nsee the town\n"), io.Discard, nil), &out, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.self.Shadow, []string{simulation.NoShadow}) || len(p.self.Hobbies) != 3 || slices.Contains(p.self.Hobbies, "yo-yo") || !strings.Contains(out.String(), "as many as you can have") {
		t.Fatal(p.self, out.String())
	}
	choices := newGameChoices()
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "shadow" })
	lines := "choose everything\n"
	for _, c := range choices[:at] {
		lines += c.word + " seed\n"
	}
	out.Reset()
	p = &newGamePicks{businesses: -1}
	if err := p.choose(newLineInput(strings.NewReader(lines+"shadow flare\nshadow denial\nshadow done\nstrength high\nwalking low\nsee the town\n"), io.Discard, nil), &out, false); err != nil {
		t.Fatal(err)
	}
	if len(p.self.Shadow) != 2 || p.self.Nature["strength"] != simulation.SelfHigh || p.step != at+3 {
		t.Fatal(p.self, p.step, at, out.String())
	}
}

func TestTheYouFlagSaysWhatsWrong(t *testing.T) {
	for _, bad := range []string{"", "name", "name 123", "height tall", "attraction dragons", "hope nothing"} {
		if err := (&newGamePicks{}).askYou([]string{bad}); err == nil {
			t.Error("took", bad)
		}
	}
}

// Part of a look can be picked, or all of it drawn and drawn again.
func TestPickingALook(t *testing.T) {
	p := &newGamePicks{}
	if err := p.askYou([]string{"hair the hair is red, and catches the light", "eyes the eyes are green."}); err != nil || len(p.self.Look) != 2 || p.self.Look["eyes"] != "The eyes are green." {
		t.Fatal(err, p.self.Look)
	}
	choices := selfChoices(nil)
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "look" })
	looks := map[string]bool{}
	book, _ := simulation.LookBookFrom(lexicon.Pattern)
	offered := 0
	for _, part := range simulation.LookParts() {
		if book.Offered(part) {
			offered++
		}
	}
	for range 20 {
		if err := choices[at].set(p, "surprise"); err != nil || len(p.self.Look) != offered || choices[at].now(p) != "surprise" {
			t.Fatal(err, p.self.Look)
		}
		looks[p.self.Look["hair"]+p.self.Look["build"]] = true
	}
	if len(looks) < 2 {
		t.Fatal("the same look every time")
	}
	if err := choices[at].set(p, ""); err != nil || p.self.Look != nil {
		t.Fatal(err, p.self.Look)
	}
	if err := p.askYou([]string{"hair made of string"}); err == nil {
		t.Fatal("took hair that isn't there")
	}
}

// A ticked line's words flip on the form, at the keys and as typed, and what
// the player ends with is the line with their words.
func TestFlippingALooksWords(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	if err := p.askYou([]string{"hair the hair is auburn, and cut short"}); err != nil || p.self.Look["hair"] != "The hair is auburn, and cut short." {
		t.Fatal(err, p.self.Look)
	}
	choices := newGameChoices()
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "hair" })
	field := choices[at].field(p)
	var ticked *view.StartOption
	for i, o := range field.Options {
		if o.Ticked {
			if ticked != nil {
				t.Fatal("two ticked", field.Options)
			}
			ticked = &field.Options[i]
		}
	}
	if ticked == nil || ticked.Label != "The hair is auburn, and cut short" || len(ticked.Slots) != 2 || ticked.Slots[0].Word != "auburn" || ticked.Slots[1].Word != "short" || field.Says != "The hair is auburn, and cut short" {
		t.Fatal(field)
	}
	// The command a flip sends is a pick like any other.
	word, value, _ := strings.Cut(strings.ToLower(ticked.Slots[0].On), " ")
	if word != "hair" || choices[at].set(p, value) != nil || p.self.Look["hair"] == "The hair is auburn, and cut short." || !strings.HasSuffix(p.self.Look["hair"], ", and cut short.") {
		t.Fatal(p.self.Look)
	}
	// At the keys: Right flips the word under the cursor, and Enter on it too.
	s := &formScreen{open: field.Title}
	rows := boxRows(&field)
	s.box = slices.IndexFunc(rows, func(r formRow) bool { return r.slot == 0 })
	if s.box < 0 {
		t.Fatal(rows)
	}
	form := &view.StartForm{Fields: []view.StartField{field}}
	for _, key := range []keyboard.Key{keyboard.KeyArrowRight, keyboard.KeyEnter} {
		if line, _ := s.press(form, &field, keyboard.KeyEvent{Key: key}); line != ticked.Slots[0].On {
			t.Fatal(key, line)
		}
	}
	if line, _ := s.press(form, &field, keyboard.KeyEvent{Key: keyboard.KeyArrowLeft}); line != ticked.Slots[0].Back {
		t.Fatal(line)
	}
	if err := choices[at].set(p, "the hair is purple, and cut short"); err == nil {
		t.Fatal("a word not in the list", p.self.Look)
	}
}

// Nature, shadow sides and abilities say what they mean in play, on the form
// and at the terminal (owner, 20 December 2026).
func TestNatureIsExplained(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	choices := newGameChoices()
	f := p.form(choices)
	explainedFolds := 0
	for _, fold := range f.Fields {
		if fold.Title == foldNature || fold.Title == foldSkills {
			if fold.Note == "" {
				t.Error(fold.Title, "has no explanation")
			}
			explainedFolds++
		}
		if fold.Title != foldNature {
			continue
		}
		for _, inner := range fold.Fields {
			if inner.Note == "" || strings.ContainsAny(inner.Note, "0123456789") {
				t.Error(inner.Title, "explained as", inner.Note)
			}
		}
		s := &formScreen{open: fold.Fields[len(fold.Fields)-1].Title}
		shown := strings.Join(s.lines(f, &fold.Fields[len(fold.Fields)-1], 80, 40), "\n")
		if !strings.Contains(shown, "seven shadow sides") {
			t.Error(shown)
		}
	}
	if explainedFolds != 2 {
		t.Fatal(explainedFolds)
	}
}

// Why you're in town flips its words like a look, and the town tells it
// with the words picked.
func TestFlippingWhyYoureInTown(t *testing.T) {
	p := &newGamePicks{businesses: -1, seed: 5}
	choices := newGameChoices()
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "reason" })
	if err := choices[at].set(p, "family"); err != nil {
		t.Fatal(err)
	}
	field := choices[at].field(p)
	var ticked *view.StartOption
	for i, o := range field.Options {
		if o.Ticked {
			ticked = &field.Options[i]
		}
	}
	if ticked == nil || len(ticked.Slots) != 2 || !strings.Contains(ticked.Label, "grew up here") || !strings.Contains(choices[at].says(p), "family roots") {
		t.Fatal(field, choices[at].says(p))
	}
	word, value, _ := strings.Cut(ticked.Slots[0].On, " ")
	if word != "reason" || choices[at].set(p, value) != nil || p.self.ReasonWords["reason_kin"] == ticked.Slots[0].Word {
		t.Fatal(value, p.self.ReasonWords)
	}
	for _, bad := range []string{"family/aunt-in-law/house", "nowhere/street"} {
		if choices[at].set(p, bad) == nil {
			t.Error("took", bad)
		}
	}
	if err := choices[at].set(p, "family/great-aunt/square"); err != nil || p.self.ReasonWords["reason_kin"] != "great-aunt" || p.self.ReasonWords["reason_place"] != "square" {
		t.Fatal(err, p.self.ReasonWords)
	}
	if choices[at].set(p, "work") != nil || p.self.ReasonWords != nil { // Another reason goes back to the seed's words.
		t.Fatal(p.self.ReasonWords)
	}
}

// A face takes up to three lines, ticked and unticked; a line about the same
// thing as one already ticked takes its place, and a flipped word changes
// only its own line (owner, 20 December 2026).
func TestPickingSeveralLooks(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	choices := newGameChoices()
	at := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "face" })
	if at < 0 || !choices[at].many || slices.ContainsFunc(choices, func(c newGameChoice) bool { return c.word == "mark2" }) {
		t.Fatal("the face doesn't take several, or a second mark is still asked")
	}
	if slices.ContainsFunc(choices, func(c newGameChoice) bool { return c.word == "height" && c.many }) {
		t.Fatal("height takes several")
	}
	face := choices[at]
	pick := func(v string) error { return face.set(p, v) }
	for _, v := range []string{"The chin is square.", "The ears stick out a little.", "The face is long and narrow."} {
		if err := pick(v); err != nil {
			t.Fatal(err)
		}
	}
	if lines := simulation.LookLines(p.self.Look["face"]); len(lines) != 3 {
		t.Fatal(lines)
	}
	if pick("The mouth turns up at one corner.") == nil {
		t.Fatal("took a fourth")
	}
	// Another shape of face takes the long face's place.
	if err := pick("The face is broad and open."); err != nil || strings.Contains(p.self.Look["face"], "long and narrow") || !strings.Contains(p.self.Look["face"], "broad and open") {
		t.Fatal(err, p.self.Look["face"])
	}
	// Every ticked line is ticked on the form, with its own words to flip.
	field := face.field(p)
	var ticked []view.StartOption
	for _, o := range field.Options {
		if o.Ticked && o.Label != "Let the seed choose" {
			ticked = append(ticked, o)
		}
	}
	if len(ticked) != 3 || !strings.Contains(field.Says, "The chin is square") {
		t.Fatal(ticked, field.Says)
	}
	chin := ticked[slices.IndexFunc(ticked, func(o view.StartOption) bool { return strings.HasPrefix(o.Label, "The chin") })]
	_, flip, _ := strings.Cut(chin.Slots[0].On, " ")
	if err := pick(flip); err != nil || strings.Contains(p.self.Look["face"], "chin is square") || len(simulation.LookLines(p.self.Look["face"])) != 3 {
		t.Fatal(err, p.self.Look["face"])
	}
	// Ticked again, it's taken back.
	if err := pick(flip); err != nil || len(simulation.LookLines(p.self.Look["face"])) != 2 {
		t.Fatal(err, p.self.Look["face"])
	}
	if err := pick(""); err != nil || p.self.Look != nil {
		t.Fatal(err, p.self.Look)
	}
}

// Picking a skill fills in the rest, so nothing's left to work out and no points
// go begging (owner, 28 December 2026).
func TestSkillsFillThemselvesIn(t *testing.T) {
	p := &newGamePicks{businesses: -1}
	choices := selfChoices(nil)
	pick := func(word, value string) error {
		return choices[slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == word })].set(p, value)
	}
	for i, word := range []string{"strength", "walking", "intellect"} {
		if err := pick(word, "high"); err != nil {
			t.Fatal(err)
		}
		if strong, weak := p.self.SkillsPicked(); strong != i+1 || weak != i+1 || p.self.Fair("") != nil || !strings.Contains(foldSays(p, choices, foldSkills), "all evened out") {
			t.Fatal(p.self.Nature, foldSays(p, choices, foldSkills))
		}
	}
	if err := pick("charm", "high"); err == nil || p.self.Nature["charm"] == "high" {
		t.Fatal("a fourth strong point", p.self.Nature)
	}
	if err := pick("walking", "low"); err != nil || p.self.Nature["walking"] != "low" {
		t.Fatal(err, p.self.Nature)
	} else if strong, weak := p.self.SkillsPicked(); strong != weak {
		t.Fatal(p.self.Nature)
	}
	for _, word := range []string{"strength", "walking", "intellect"} {
		if err := pick(word, ""); err != nil {
			t.Fatal(err)
		}
	}
	if len(p.self.Nature) != 0 || p.skills["strength"] {
		t.Fatal("not the seed's again", p.self.Nature)
	}
}

// Picks that aren't fair don't start a game: it says why, and waits for a
// change (simulation/fair_start.go).
func TestAFairStartIsAsked(t *testing.T) {
	for _, tc := range []struct{ before, after, says string }{
		{"difficulty hard\nmoney high\nhome house\n", "money middle\n", "On hard and up"},
	} {
		p, q := &newGamePicks{businesses: -1}, &newGamePicks{businesses: -1}
		var unfair, fair bytes.Buffer
		for _, err := range []error{p.choose(newLineInput(strings.NewReader(tc.before+"see the town\n"+tc.after+"see the town\n"), io.Discard, nil), &unfair, false),
			q.choose(newLineInput(strings.NewReader(tc.before+tc.after+"see the town\n"), io.Discard, nil), &fair, false)} {
			if err != nil {
				t.Fatal(err)
			}
		}
		if !strings.Contains(unfair.String(), tc.says) || strings.Contains(fair.String(), tc.says) || p.self.Fair(p.difficulty) != nil {
			t.Error(tc.says, unfair.String())
		}
	}
}
