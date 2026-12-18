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
//     ordinary village, where everyone knows when the {workplace} opens.” {place} is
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
	// The settings it suits, by ID (setting_era.go). None means the present day,
	// or, on a flavour's line, any setting the flavour is in.
	Settings []string `json:"settings,omitempty"`
	// The flavours it suits, such as harbour. A town told one of its flavour's
	// lines hears no other.
	Flavours []string `json:"flavours,omitempty"`
}

const (
	settingWorld  = "world"
	settingOrigin = "origin"
)

var settingLines = []SettingLine{
	{"everyday-hours", settingWorld, "Present day. An ordinary {place}, where everyone knows when the {workplace} opens.", nil, nil},
	{"everyday-doorsteps", settingWorld, "Present day. A quiet {place} of small shops, where news travels from doorstep to doorstep.", nil, nil},
	{"everyday-off-the-road", settingWorld, "Present day. A {place} a little off the main road, where most faces are known by sight.", nil, nil},
	{"old-mill", settingOrigin, "{street} grew up around an old mill, long since turned into flats.", nil, nil},
	{"drovers-road", settingOrigin, "{street} follows an old drovers' road, and still bends where the cattle once did.", []string{"present-day", "twenties", "fifties"}, nil},
	{"railway", settingOrigin, "{street} grew when the railway came, and stayed when it went.", nil, nil},
	{"market-lane", settingOrigin, "{street} was a market lane once, and the {workplace}'s steps are the oldest things on it.", []string{"present-day", "twenties", "fifties"}, nil},
	{"canal", settingOrigin, "{street} runs beside a canal nobody uses any more, and the old towpath is everyone's shortcut.", []string{"present-day", "fifties"}, nil},
	{"chapel", settingOrigin, "{street} grew up around a chapel that became a library, then a chapel again.", nil, nil},
	{"quarry", settingOrigin, "{street} was built for the quarry workers, and the stone in its walls came from up the hill.", []string{"present-day", "twenties", "fifties"}, nil},
	{"orchard", settingOrigin, "{street} was laid over an old orchard, and a few of the apple trees still stand in back gardens.", []string{"present-day", "twenties", "fifties"}, nil},
	{"everyday-new-faces", settingWorld, "Present day. A {place} where families stay for generations, and newcomers are a talking point.", nil, nil},
	{"everyday-weekdays", settingWorld, "Present day. A working {place}, busy on weekdays and slow on Sundays.", nil, nil},
	// The other eras (owner, 14 December 2026).
	{"twenties-hemlines", settingWorld, "The nineteen-twenties. A {place} where the hemlines are rising and the old folk are tutting about it.", []string{"twenties"}, nil},
	{"twenties-gramophone", settingWorld, "The nineteen-twenties. A busy {place}, with a gramophone playing somewhere on most summer evenings.", []string{"twenties"}, nil},
	{"fifties-television", settingWorld, "The nineteen-fifties. A {place} where the first television on the street drew a crowd to a front window.", []string{"fifties"}, nil},
	{"fifties-coronation-bunting", settingWorld, "The nineteen-fifties. A {place} that still brings out the old bunting whenever there's an excuse.", []string{"fifties"}, nil},
	{"colony-two-moons", settingWorld, "Years from now. A colony {place} under two small moons, where most faces are known by sight.", []string{"colony"}, nil},
	{"colony-seed-store", settingWorld, "Years from now. A colony {place} that lives by its seed store and its water ration, and shares both.", []string{"colony"}, nil},
	{"floods-tide-marks", settingWorld, "Years from now. A {place} where the old tide marks are painted over, but everybody knows where they were.", []string{"after-the-floods"}, nil},
	{"floods-boats-by-doors", settingWorld, "Years from now. A mended {place} where people still keep a boat by the door, just in case.", []string{"after-the-floods"}, nil},
	{"garden-swaps", settingWorld, "Years from now. A {place} of shared ovens and seed swaps, where newcomers are a talking point.", []string{"garden-town"}, nil},
	{"garden-birdsong", settingWorld, "Years from now. A {place} so quiet that birdsong carries from one end of the high street to the other.", []string{"garden-town"}, nil},
	{"twenties-wireless", settingWorld, "The nineteen-twenties. A {place} of gas lamps and new wireless sets, where everyone knows when the {workplace} opens.", []string{"twenties"}, nil},
	{"twenties-motorcar", settingWorld, "The nineteen-twenties. A {place} where a motorcar still turns heads, and the carts haven't given up the road.", []string{"twenties"}, nil},
	{"fifties-ration-books", settingWorld, "The nineteen-fifties. A {place} only just done with ration books, where everyone knows when the {workplace} opens.", []string{"fifties"}, nil},
	{"fifties-front-gardens", settingWorld, "The nineteen-fifties. A tidy {place} of front gardens and Sunday wireless, where news travels from doorstep to doorstep.", []string{"fifties"}, nil},
	{"colony-pale-sky", settingWorld, "Years from now. A colony {place} under a pale new sky, where everyone knows when the {workplace} opens.", []string{"colony"}, nil},
	{"colony-since-landing", settingWorld, "Years from now. A young {place} on a far world, still counting the days since landing.", []string{"colony"}, nil},
	{"floods-higher-ground", settingWorld, "Years from now. A {place} rebuilt on higher ground after the floods, where everyone helps everyone.", []string{"after-the-floods"}, nil},
	{"floods-what-was-left", settingWorld, "Years from now. A {place} built again from what the water left, patched and proud of it.", []string{"after-the-floods"}, nil},
	{"garden-solar-roofs", settingWorld, "Years from now. A green {place} of rooftop gardens and solar tiles, where news travels from doorstep to doorstep.", []string{"garden-town"}, nil},
	{"garden-bicycles", settingWorld, "Years from now. A quiet {place} where the roads have gone to gardens and bicycles.", []string{"garden-town"}, nil},
	{"tram-lines", settingOrigin, "{street} was laid out for the trams, and the rails still show through in wet weather.", []string{"twenties", "fifties"}, nil},
	{"colony-first-camp", settingOrigin, "{street} was the first camp's main track, and the old landing pads are allotments now.", []string{"colony"}, nil},
	{"colony-water-pipe", settingOrigin, "{street} follows the first water pipe down from the condensers.", []string{"colony"}, nil},
	{"floods-under-the-silt", settingOrigin, "{street} was raised a storey above the old street, which lies under the silt.", []string{"after-the-floods"}, nil},
	{"floods-moored-boats", settingOrigin, "{street} began as a row of moored boats, and the houses still lean like hulls.", []string{"after-the-floods"}, nil},
	{"garden-motorway", settingOrigin, "{street} was a motorway once, and the old crash barriers hold up the bean rows.", []string{"garden-town"}, nil},
	{"garden-car-park", settingOrigin, "{street} grew out of an old car park, and its painted lines still show between the beds.", []string{"garden-town"}, nil},
	// The flavours' own (owner, 14 December 2026).
	{ID: "flavour-harbour-quay", Kind: settingOrigin, Text: "{street} runs down to the quay, and every door smells a little of salt and tar.", Settings: nil, Flavours: []string{"harbour"}},
	{ID: "flavour-harbour-nets", Kind: settingOrigin, Text: "{street} was where the nets were mended, and the iron rings for drying them are still in the walls.", Settings: nil, Flavours: []string{"harbour"}},
	{ID: "flavour-mill-town-chimney", Kind: settingOrigin, Text: "{street} grew up in the shadow of the mill chimney, and the shift bell still sets the town's hours.", Settings: []string{"twenties", "fifties"}, Flavours: []string{"mill-town"}},
	{ID: "flavour-mill-town-flats", Kind: settingOrigin, Text: "{street} grew up around the old mill, which is flats and a café now.", Settings: []string{"present-day"}, Flavours: []string{"mill-town"}},
	{ID: "flavour-market-town-square", Kind: settingOrigin, Text: "{street} opens onto the market square, and on market days the stalls spill halfway up it.", Settings: nil, Flavours: []string{"market-town"}},
	{ID: "flavour-spa-town-springs", Kind: settingOrigin, Text: "{street} was laid out for visitors taking the waters, and the pump room still stands at the end of it.", Settings: nil, Flavours: []string{"spa-town"}},
	{ID: "flavour-college-town-gates", Kind: settingOrigin, Text: "{street} runs past the college gates, and in term time the pavements are thick with gowns and bicycles.", Settings: []string{"twenties", "fifties"}, Flavours: []string{"college-town"}},
	{ID: "flavour-college-town-term", Kind: settingOrigin, Text: "{street} runs past the college, and the town is twice as busy in term as out of it.", Settings: []string{"present-day"}, Flavours: []string{"college-town"}},
	{ID: "flavour-mining-town-pithead", Kind: settingOrigin, Text: "{street} was built for the miners, and the winding gear still stands over the pit at the top of the hill.", Settings: []string{"twenties", "fifties"}, Flavours: []string{"mining-town"}},
	{ID: "flavour-mining-town-drill", Kind: settingOrigin, Text: "{street} was built for the first drilling crews, and the ore carts still rattle past at shift change.", Settings: []string{"colony"}, Flavours: []string{"mining-town"}},
	{ID: "flavour-junction-town-platform", Kind: settingOrigin, Text: "{street} leads up to the station, and the town sets its clocks by the trains.", Settings: nil, Flavours: []string{"junction-town"}},
	{ID: "flavour-craft-town-workshops", Kind: settingOrigin, Text: "{street} is a row of workshops with homes above them, and something is always being made.", Settings: nil, Flavours: []string{"craft-town"}},
	{ID: "flavour-frontier-camp-stakes", Kind: settingOrigin, Text: "{street} was marked out with stakes and string, and the first prefab huts still stand along it.", Settings: nil, Flavours: []string{"frontier-camp"}},
	{ID: "flavour-research-station-domes", Kind: settingOrigin, Text: "{street} links the old research domes, and half the town still works on the survey.", Settings: nil, Flavours: []string{"research-station"}},
	{ID: "flavour-farming-town-fields", Kind: settingOrigin, Text: "{street} runs out to the fields, and at harvest everyone goes out to help.", Settings: nil, Flavours: []string{"farming-town"}},
	{ID: "flavour-salvage-town-heaps", Kind: settingOrigin, Text: "{street} was built from what the salvage crews brought back, and no two doors match.", Settings: nil, Flavours: []string{"salvage-town"}},
	{ID: "flavour-riverside-bridge", Kind: settingOrigin, Text: "{street} runs down to the old bridge, and the river sets the town's moods.", Settings: nil, Flavours: []string{"riverside"}},
}

func (b *Town) settingList() []SettingLine {
	if b.Content != nil && len(b.Content.Settings) > 0 {
		return b.Content.Settings
	}
	return settingLines
}

// settingLine is the seed's pick of one kind of setting line, filled in, or "".
func (b *Town) settingLine(kind string) string {
	var lines []SettingLine
	for _, l := range b.settingList() {
		if l.Kind == kind && l.suits(b.Setting, b.Flavour) && len(l.Flavours) > 0 {
			lines = append(lines, l) // The town's flavour first.
		}
	}
	if len(lines) == 0 {
		for _, l := range b.settingList() {
			if l.Kind == kind && l.suits(b.Setting, b.Flavour) {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) == 0 { // A pack's lines name no setting: they suit any.
		for _, l := range b.settingList() {
			if l.Kind == kind && len(l.Settings) == 0 {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) == 0 {
		return ""
	}
	line := lines[seededSample(b.Seed, "setting/"+kind, 0)%uint64(len(lines))]
	return b.settingText(line)
}

// townAges tells how long the workplace and the town's shops have stood.
func (b *Town) townAges() string {
	town := b.oldestYears() // setting_era.go
	line := b.workplaceAgeLine(numberWords(town))
	var shops []string
	for i := range b.Businesses {
		if b.isWorkplace(&b.Businesses[i]) {
			continue // Its age is told first (workplaceAgeLine).
		}
		if b.bigTown() && len(b.Businesses)-1 > mostShopsNamed && len(shops) == 3 {
			break // A big town's opening tells only the shops it names (preview.go).
		}
		years := 2 + int(seededSample(b.Seed, "setting/shop-age/"+b.Businesses[i].FloorID, 0)%uint64(town-2))
		shops = append(shops, b.shopAgeLine(b.shopName(&b.Businesses[i]), numberWords(years), len(shops) == 0))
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
func (b *Town) lastingTie() string {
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
			return b.lastingQuarrelLine(capitalize(b.called(e.Actor)), b.called(e.Other), ago(e.Season))
		}
	}
	for i := len(b.History) - 1; i >= 0; i-- {
		if e := b.History[i]; e.Kind == pastMarried {
			return b.lastingMarriageLine(b.couple(e.Actor, e.Other), ago(e.Season))
		}
	}
	return ""
}

func validSettingLine(l SettingLine) bool {
	return slices.Contains([]string{settingWorld, settingOrigin}, l.Kind) && strings.TrimSpace(l.Text) != "" && len(l.Text) <= 300
}

// couple names two people together: “Oskar and Marcus Santos” when they
// share a family name.
func (b *Town) couple(a, c string) string {
	x, y := capitalize(b.called(a)), b.called(c)
	xFirst, xFamily, okX := strings.Cut(x, " ")
	_, yFamily, okY := strings.Cut(y, " ")
	if okX && okY && xFamily == yFamily {
		first, _, _ := strings.Cut(y, " ")
		return xFirst + " and " + first + " " + xFamily
	}
	return x + " and " + y
}

// suits reports whether a line belongs to a setting. A town with no setting
// saved, and a line with none named, are the present day.
func (l SettingLine) suits(setting, flavour string) bool {
	if setting == "" {
		setting = "present-day"
	}
	if len(l.Flavours) > 0 {
		return slices.Contains(l.Flavours, flavour) && (len(l.Settings) == 0 || slices.Contains(l.Settings, setting))
	}
	if len(l.Settings) == 0 {
		return setting == "present-day"
	}
	return slices.Contains(l.Settings, setting)
}
