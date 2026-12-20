// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/dgang0404/slop-town/internal/view"
)

// A tidy terminal (an owner request, 2 December 2026: “this is hard for me to
// read … we need returns and indents and bullets”). The narration's
// sentences are the same; the tidy layout only arranges them:
//   - what you did stays first, on its own line;
//   - what you see and where people are now are grouped by place, as
//     “Outside on the street: the baker, the clerk, the porter.”, each
//     place a bullet, with the place dimmed on a terminal so the names
//     stand out;
//   - who you know from around town is one line, and what went out of
//     sight another;
//   - anything else is a bullet of its own.
//
// It is on in a real terminal, and -pretty turns it on anywhere, such as
// for a printout. Tests and plain transcripts keep the flowing sentences.

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

// theName is “the Tansy Mossgrove”, which names.go writes as a name later.
var theName = regexp.MustCompile(`\b[Tt]he ([A-Z][a-z]+ [A-Z][a-z]+)`)

// workplaceKinds are what a starting workplace can be called: any kind of
// place, by its kind or its name ("tea-room", "tea room").
var workplaceKinds = func() []string {
	kinds, _ := lexicon.WorkplaceKinds()
	kinds = append(kinds, "workplace")
	if places, err := lexicon.StreetBusinesses(); err == nil {
		for _, p := range places {
			kinds = append(kinds, p.Name, strings.ReplaceAll(p.ID, "-", " "))
		}
	}
	slices.Sort(kinds)
	return slices.Compact(kinds)
}()

// taskVerbs are every workplace task's verb and the things it works, from
// the catalog: "knead" and "the dough", "fetch" and "the flour" (work.go).
var taskVerbs = func() map[string][]string {
	verbs, err := lexicon.TaskVerbs()
	if err != nil {
		return map[string][]string{}
	}
	return verbs
}()

// sceneCommand says an action as a command, in this place's own words.
func sceneCommand(option simulation.ActionOption, scene simulation.Scene) string {
	if option.Action == simulation.ActionWork && scene.Work[option.Args.Task] != "" {
		return scene.Work[option.Args.Task]
	}
	return workplaceCommand(actionCommand(option), scene.Workplace)
}

// workplaceCommand says a command for the starting workplace by its name.
func workplaceCommand(command, workplace string) string {
	if workplace == "" || workplace == "workplace" {
		return command
	}
	return strings.Replace(command, "the workplace", "the "+workplace, 1)
}

// placePhrases are where things can be, longest first, as the narration says them.
// The starting workplace is inside and in the doorway of its own kind (workplace_name.go).
var placePhrases = func() []string {
	kinds := slices.Clone(workplaceKinds)
	slices.SortFunc(kinds, func(a, b string) int { return len(b) - len(a) })
	out := []string{" outside on the street"}
	for _, k := range kinds {
		out = append(out, " inside the "+k, " in the "+k+" doorway")
	}
	return append(out, " to the northwest", " to the northeast", " to the southwest", " to the southeast",
		" to the north", " to the south", " to the east", " to the west", " here")
}()

// cutPlace splits “the clerk sitting to the southwest” into the thing,
// “the clerk (sitting)”, and where it is. At the table, it is “the clerk (at
// the table)”.
func cutPlace(s string) (thing, place string) {
	for _, p := range placePhrases {
		if t, ok := strings.CutSuffix(s, p); ok && t != "" {
			if who, ok := strings.CutSuffix(t, " sitting at the table"); ok {
				t = who + " (at the table)" // Sitting with others at the second table.
			}
			for _, state := range []string{" sitting", " lying still", " crouching", ", laid out"} {
				if who, ok := strings.CutSuffix(t, state); ok {
					t = who + " (" + strings.TrimLeft(state, ", ") + ")"
				}
			}
			return t, strings.TrimPrefix(p, " ")
		}
	}
	return s, ""
}

// placeHeading names a place for its bullet: “Beside you” for here.
func placeHeading(place string) string {
	if place == "here" {
		return "Beside you"
	}
	return capitalizeFirst(place)
}

var (
	seePattern  = regexp.MustCompile(`^You see (.+)\.$`)
	lostPattern = regexp.MustCompile(`^You lose sight of (.+)\.$`)
	knowPattern = regexp.MustCompile(`^(.+?) is a familiar face(?:: (.+))?\.$`)
	metPattern  = regexp.MustCompile(`^You recognize (.+) from their introduction\.$`)
	nowPattern  = regexp.MustCompile(`^((?:The [a-z][a-z ]*)|(?:[A-Z][a-z]+ [A-Z][a-z]+)) is (now )?(.+)\.$`)
	// A thing in a box, seen or seen again: “You see the recipe book in the
	// crate.”, “The recipe book is in the crate inside the workplace.” They are
	// grouped as “In the crate: the recipe book, the sack of flour.”
	seeInPattern = regexp.MustCompile(`^You see ((?:the|a|an|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|[0-9]+) [a-z ]+?) (in the [a-z ]+?)(?: inside the [^.!?]+| outside on the street)?\.$`)
	isInPattern  = regexp.MustCompile(`^The ([a-z ]+?) is (in the [a-z ]+?)(?: inside the [^.!?]+| outside on the street)?\.$`)
)

// tidy arranges one step's sentences in the tidy layout. dim marks a place.
func tidy(sentences []string, dim func(string) string) string {
	return tidied(sentences, dim, false)
}

// tidied is tidy; with together, sentences that follow each other and have no
// place of their own (the sky, how you feel, people's faces) share a line.
func tidied(sentences []string, dim func(string) string, together bool) string {
	type group struct {
		place  string
		things []string
	}
	var head, bullets []string
	var groups []*group
	byPlace := map[string]*group{}
	var lost, known, met []string
	add := func(place, thing string) {
		g := byPlace[place]
		if g == nil {
			g = &group{place: place}
			byPlace[place] = g
			groups = append(groups, g)
			bullets = append(bullets, "\x00"+place) // Where the group's bullet goes.
		}
		g.things = append(g.things, thing)
	}
	for _, raw := range sentences {
		s := theName.ReplaceAllString(ansi.ReplaceAllString(raw, ""), "$1")
		if m := lostPattern.FindStringSubmatch(s); m != nil {
			lost = append(lost, m[1])
			continue
		}
		if m := knowPattern.FindStringSubmatch(s); m != nil {
			face := lowerThe(m[1])
			if m[2] != "" {
				face += " (" + m[2] + ")"
			}
			known = append(known, face)
			continue
		}
		if m := metPattern.FindStringSubmatch(s); m != nil {
			met = append(met, m[1])
			continue
		}
		if m := seeInPattern.FindStringSubmatch(s); m != nil {
			add(m[2], m[1])
			continue
		}
		if m := isInPattern.FindStringSubmatch(s); m != nil {
			add(m[2], "the "+m[1])
			continue
		}
		if m := seePattern.FindStringSubmatch(s); m != nil {
			if thing, place := cutPlace(m[1]); place != "" {
				add(place, thing)
				continue
			}
		}
		if m := nowPattern.FindStringSubmatch(s); m != nil {
			if slices.Contains(placePhrases, " "+m[3]) {
				place := m[3]
				who := m[1]
				if strings.HasPrefix(who, "The ") {
					who = "t" + who[1:]
				}
				add(place, who)
				continue
			}
		}
		if (strings.HasPrefix(s, "You notice ") || strings.Contains(s, " comes back into view, ") || strings.HasSuffix(s, " goes out of sight.")) && len(head) > 0 {
			bullets = append(bullets, s) // Someone coming or going: their own line, not tacked onto what you did.
			continue
		}
		if len(groups) == 0 && len(bullets) == 0 && len(lost) == 0 {
			head = append(head, s) // What you did comes first.
			continue
		}
		if last := len(bullets) - 1; together && last >= 0 && !strings.HasPrefix(bullets[last], "\x00") {
			bullets[last] += " " + s
			continue
		}
		bullets = append(bullets, s)
	}
	var out []string
	if len(head) > 0 {
		out = append(out, strings.Join(head, " "))
	}
	for _, b := range bullets {
		if place, ok := strings.CutPrefix(b, "\x00"); ok {
			g := byPlace[place]
			out = append(out, "  • "+dim(placeHeading(place)+":")+" "+proseList(fewPeople(g.things))+".")
			continue
		}
		out = append(out, "  • "+b)
	}
	if len(known) > 0 {
		out = append(out, "  • "+dim(plural(len(known), "Familiar face:", "Familiar faces:"))+" "+proseList(known)+".")
	}
	if len(met) > 0 {
		out = append(out, "  • "+dim(plural(len(met), "Someone you've met:", "People you've met:"))+" "+proseList(met)+".")
	}
	if len(lost) > 0 {
		out = append(out, "  • "+dim("Out of sight now:")+" "+proseList(lost)+".")
	}
	return strings.Join(out, "\n")
}

// crowded reports whether a look counted some people in place of naming them.
func crowded(scene simulation.Scene) bool {
	byPlace := map[string][]string{}
	for _, t := range scene.Targets {
		if d := scene.Details[t.Ref]; isPerson(d.State) {
			byPlace[d.Location] = append(byPlace[d.Location], t.Name)
		}
	}
	for _, names := range byPlace {
		if len(view.FewNamed(names)) < len(names) {
			return true
		}
	}
	return false
}

// fewPeople keeps the things in a place, and names only a few of a crowd there
// (view.FewNamed), after the things.
func fewPeople(things []string) []string {
	var others, people []string
	for _, t := range things {
		if r, _ := utf8.DecodeRuneInString(t); unicode.IsUpper(r) {
			people = append(people, t)
		} else {
			others = append(others, t)
		}
	}
	if few := view.FewNamed(people); len(few) < len(people) {
		return append(others, few...)
	}
	return things
}

// tidyScene arranges a scene's description (look) the same way, keeping the
// first line, where you are, as it is.
func tidyScene(text string, dim func(string) string) string {
	lines := strings.Split(text, "\n")
	if len(lines) < 2 {
		return text
	}
	return lines[0] + "\n" + tidied(lines[1:], dim, true)
}

// mapKey explains the map's symbols.
const mapKey = "Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there."

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// lowerThe is a sentence's subject for the middle of a list: “the baker”.
func lowerThe(s string) string {
	if rest, ok := strings.CutPrefix(s, "The "); ok {
		return "the " + rest
	}
	return s
}

// whosWho names the numbers on the map, as the character sees them (map_tags.go):
// "Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter".
func whosWho(people []simulation.MapTag) string {
	var parts []string
	for i := 0; i < len(people); {
		j, state := i, people[i].State
		var names []string
		for ; j < len(people) && people[j].Tag == people[i].Tag; j++ {
			name := people[j].Name
			if name != "" && unicode.IsLower(rune(name[0])) {
				name = "the " + name // "the clerk", but "Mira Osei".
			}
			names = append(names, name)
			if people[j].State != state {
				state = ""
			}
		}
		part := people[i].Tag + " " + proseList(view.FewNamed(names))
		if state != "" {
			part += ", " + state
		}
		parts = append(parts, part)
		i = j
	}
	if len(parts) == 0 {
		return ""
	}
	return "Who's who: " + strings.Join(parts, " · ")
}
