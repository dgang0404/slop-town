// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// A town's setting (docs/plans/depth.md, “Names and the town's opening”).
// The owner: “people will want culture, what genre, like sci-fi, fantasy”.
// The base game and each content pack have a setting: what kind of world it
// is, and how the town's street came to be. The opening tells it first.
//   - A world line says the era, the genre and the feel: “Present day. An
//     ordinary village, where everyone knows the baker's hours.” {place} is
//     the town's size, village or town.
//   - An origin line says how the street began: “{street} grew up around an
//     old mill, long since turned into flats.”
//
// The seed picks one of each. A pack replaces the list to change the world,
// as hedge magic does; the murder mystery leaves it, and tells nothing of
// what's coming.
type SettingLine struct {
	ID   string `json:"id"`
	Kind string `json:"kind"` // settingWorld or settingOrigin.
	Text string `json:"text"`
}

const (
	settingWorld  = "world"
	settingOrigin = "origin"
)

var settingLines = []SettingLine{
	{"everyday-hours", settingWorld, "Present day. An ordinary {place}, where everyone knows the baker's hours."},
	{"everyday-doorsteps", settingWorld, "Present day. A quiet {place} of small shops, where news travels from doorstep to doorstep."},
	{"everyday-off-the-road", settingWorld, "Present day. A {place} a little off the main road, where most faces are known by sight."},
	{"old-mill", settingOrigin, "{street} grew up around an old mill, long since turned into flats."},
	{"drovers-road", settingOrigin, "{street} follows an old drovers' road, and still bends where the cattle once did."},
	{"railway", settingOrigin, "{street} grew when the railway came, and stayed when it went."},
	{"market-lane", settingOrigin, "{street} was a market lane once, and the bakery's ovens are the oldest thing on it."},
	{"canal", settingOrigin, "{street} runs beside a canal nobody uses any more, and the old towpath is everyone's shortcut."},
	{"chapel", settingOrigin, "{street} grew up around a chapel that became a library, then a chapel again."},
	{"quarry", settingOrigin, "{street} was built for the quarry workers, and the stone in its walls came from up the hill."},
	{"orchard", settingOrigin, "{street} was laid over an old orchard, and a few of the apple trees still stand in back gardens."},
	{"everyday-new-faces", settingWorld, "Present day. A {place} where families stay for generations, and newcomers are a talking point."},
	{"everyday-weekdays", settingWorld, "Present day. A working {place}, busy on weekdays and slow on Sundays."},
}

func (b *Bakery) settingList() []SettingLine {
	if b.Content != nil && len(b.Content.Settings) > 0 {
		return b.Content.Settings
	}
	return settingLines
}

// settingLine is the seed's pick of one kind of setting line, filled in, or "".
func (b *Bakery) settingLine(kind string) string {
	var lines []SettingLine
	for _, l := range b.settingList() {
		if l.Kind == kind {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	place := "town"
	if b.Town == TownVillage {
		place = "village"
	}
	text := lines[seededSample(b.Seed, "setting/"+kind, 0)%uint64(len(lines))].Text
	return strings.NewReplacer("{place}", place, "{street}", b.StreetName()).Replace(text)
}

// townAges tells how long the bakery and the town's shops have stood.
func (b *Bakery) townAges() string {
	bakery := 40 + 10*int(seededSample(b.Seed, "setting/bakery-age", 0)%9)
	line := fmt.Sprintf("The bakery has stood here for %s years", numberWords(bakery))
	var shops []string
	for i := range b.Businesses {
		years := 2 + int(seededSample(b.Seed, "setting/shop-age/"+b.Businesses[i].FloorID, 0)%uint64(bakery-2))
		if len(shops) == 0 {
			shops = append(shops, fmt.Sprintf("the %s opened %s years ago", b.kindOf(&b.Businesses[i]).Name, numberWords(years)))
		} else {
			shops = append(shops, fmt.Sprintf("the %s %s", b.kindOf(&b.Businesses[i]).Name, numberWords(years)))
		}
	}
	if len(shops) == 0 {
		return line + "."
	}
	return line + "; " + joinAnd(shops) + "."
}

// numberWords writes a number of years in words, up to a hundred and ninety-nine.
func numberWords(n int) string {
	if n <= 10 {
		return numberWord(n)
	}
	teens := []string{"eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens := []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	switch {
	case n < 20:
		return teens[n-11]
	case n < 100 && n%10 == 0:
		return tens[n/10]
	case n < 100:
		return tens[n/10] + "-" + numberWord(n%10)
	case n == 100:
		return "a hundred"
	case n < 200:
		return "a hundred and " + numberWords(n-100)
	}
	return fmt.Sprint(n)
}

func joinAnd(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// lastingTie is one thing from the town's past that still holds: a quarrel
// still felt on either side, or else a marriage. “” if there's neither.
func (b *Bakery) lastingTie() string {
	ago := func(season int) string {
		years := (season-1)/seasonsPerYear + 1
		if years == 1 {
			return "last year"
		}
		return numberWords(years) + " years ago"
	}
	for i := len(b.History) - 1; i >= 0; i-- {
		e := b.History[i]
		if e.Kind == pastQuarrel && (b.Entities[e.Actor].Affection[e.Other] < 0 || b.Entities[e.Other].Affection[e.Actor] < 0) {
			return capitalize(b.called(e.Actor)) + " and " + b.called(e.Other) + " haven't got on since they quarrelled, " + ago(e.Season) + "."
		}
	}
	for i := len(b.History) - 1; i >= 0; i-- {
		if e := b.History[i]; e.Kind == pastMarried {
			return b.couple(e.Actor, e.Other) + " married " + ago(e.Season) + "."
		}
	}
	return ""
}

func validSettingLine(l SettingLine) bool {
	return slices.Contains([]string{settingWorld, settingOrigin}, l.Kind) && strings.TrimSpace(l.Text) != "" && len(l.Text) <= 300
}

// couple names two people together: “Oskar and Marcus Santos” when they
// share a family name.
func (b *Bakery) couple(a, c string) string {
	x, y := capitalize(b.called(a)), b.called(c)
	xFirst, xFamily, okX := strings.Cut(x, " ")
	_, yFamily, okY := strings.Cut(y, " ")
	if okX && okY && xFamily == yFamily {
		first, _, _ := strings.Cut(y, " ")
		return xFirst + " and " + first + " " + xFamily
	}
	return x + " and " + y
}
