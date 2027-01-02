// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func townInSave(t *testing.T, path string) *simulation.Town {
	t.Helper()
	b, err := storage.ReadTown(path, simulation.Scope{WorldID: "town", TimelineID: "main"})
	if err != nil || b == nil {
		t.Fatal(err)
	}
	return b
}

// The same picks make the same town from the menu as from the flags, and
// leaving every choice to the seed is the same as giving no flags.
func TestMenuPicksMatchTheFlags(t *testing.T) {
	for _, tc := range []struct {
		lines string
		flags []string
	}{
		{"see the town\n", nil},
		{"seed 7\nsize village\nbusinesses 3\nfood vegan\ndifficulty hard\nbackground drifter\nreason letter\nsee the town\n",
			[]string{"-seed", "7", "-town", "village", "-businesses", "3", "-food", "vegan", "-difficulty", "hard", "-background", "drifter", "-reason", "letter"}},
		{"choose everything\nseed 9\nsize 12\nbusinesses seed\nfood everything\ndifficulty easy\nbackground visitor\nreason work\nsee the town\n",
			[]string{"-seed", "9", "-town", "12", "-food", "everything", "-difficulty", "easy", "-background", "visitor", "-reason", "work"}},
		{"size 30\ndifficulty hard\nname ana kim\npronouns she\nidentity trans woman\nattraction people of any gender\ngenitals penis\nwarm high\nnerves low\nshadow flare\nshadow control\nshadow flare\ncharm high\nstrength low\nhobby painting\nhobby music\nhope learned\nhome house\nmoney middle\nknown work\nsee the town\n",
			[]string{"-town", "30", "-difficulty", "hard", "-you", "name Ana Kim", "-you", "pronouns she", "-you", "identity trans woman", "-you", "attraction people of any gender", "-you", "genitals penis", "-you", "warm high", "-you", "nerves low",
				"-you", "shadow control", "-you", "charm high", "-you", "strength low", "-you", "hobby music", "-you", "hobby painting", "-you", "hope learned", "-you", "home house", "-you", "money middle", "-you", "known work"}},
	} {
		dir := t.TempDir()
		playSave(t, filepath.Join(dir, "menu.sqlite"), tc.lines+"job seed\nquit\n")
		playSave(t, filepath.Join(dir, "flags.sqlite"), "job seed\nquit\n", tc.flags...)
		menu, flags := townInSave(t, filepath.Join(dir, "menu.sqlite")), townInSave(t, filepath.Join(dir, "flags.sqlite"))
		a, errA := json.Marshal(menu)
		b, errB := json.Marshal(flags)
		if errA != nil || errB != nil || !bytes.Equal(a, b) {
			t.Error("the menu and the flags made different towns:", tc.flags, errA, errB)
		}
	}
}

// Every pick in the menu is one it accepts, and each choice begins with the
// seed's. A wrong one says so and changes nothing.
func TestEveryNewGamePick(t *testing.T) {
	choices := newGameChoices()
	p := &newGamePicks{seed: 42, businesses: -1, step: -1}
	top := p.menu(choices)
	if top[0].value != allPacksWord || top[1].value != standardWord || top[2].value != peacefulWord || top[3].value != everythingWord {
		t.Fatal(top)
	}
	for _, c := range choices {
		items := c.menu()
		if items[0].value != c.word+" seed" || len(items) < 2 {
			t.Fatal(c.word, items)
		}
		for _, i := range items[1:] {
			if i.ask != "" || c.many && i.value == c.word+" "+nextWord {
				continue
			}
			value := strings.TrimPrefix(i.value, c.word+" ")
			if c.many {
				c.set(p, "") // One at a time here: some can only have so many.
			}
			if err := c.set(p, value); err != nil || c.now(p) != value || strings.Contains(c.says(p), "seed's choice") {
				t.Error(i.value, err, c.says(p))
			}
		}
		was := c.now(p)
		if err := c.set(p, "nonsense 12"); err == nil || c.now(p) != was {
			t.Error(c.word, "took nonsense")
		}
		if err := c.set(p, ""); err != nil || c.word != "seed" && c.now(p) != "" {
			t.Error(c.word, "wouldn't go back to the seed", err)
		}
	}
}

// A pack for adults is never ticked to begin with, asks once, stays off at
// no, and the menu says only that it's for adults.
func TestAdultPacksAsk(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Chdir(t.TempDir())
	for id, adult := range map[string]bool{"late-pack": true, "day-pack": false} {
		dir := filepath.Join("mods", id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		manifest := fmt.Sprintf(`{"manifest_version":1,"content_api":1,"id":%q,"version":1,"dependencies":[],"adult":%t}`, id, adult)
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "lists.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := &newGamePicks{businesses: -1}
	if got := p.packMenu(); len(got) != 2 || got[0].label != "Day pack (not ticked)" || got[1].label != "Late pack, for adults (not ticked)" {
		t.Fatal(got)
	}
	run := func(lines string) string {
		var out bytes.Buffer
		p.packs = nil
		in := newLineInput(strings.NewReader(lines), io.Discard, nil)
		if err := p.choose(in, &out, false); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if out := run("pack late-pack\nno\npack day-pack\nsee the town\n"); !strings.Contains(out, adultQuestion) || slices.Contains(p.packs, "late-pack") || !slices.Contains(p.packs, "day-pack") || adultRemembered() {
		t.Fatal(p.packs, out)
	}
	if run("pack late-pack\nyes\nsee the town\n"); !slices.Contains(p.packs, "late-pack") || !adultRemembered() {
		t.Fatal(p.packs)
	}
	if run("pack late-pack\npack day-pack\nsurprise me\n"); !slices.Contains(p.packs, "late-pack") || !slices.Contains(p.packs, "day-pack") {
		t.Fatal("Surprise me lost selected packs", p.packs)
	}
	if out := run("pack late-pack\npack late-pack\nsee the town\n"); strings.Contains(out, adultQuestion) || len(p.packs) != 0 {
		t.Fatal("asked again, or wouldn't untick", p.packs, out)
	}
}

// Era and Climate are in the new-game menu, and a pick reaches the town's setup.
func TestEraAndClimateInTheMenu(t *testing.T) {
	choices := newGameChoices()
	var era, climate *newGameChoice
	for i := range choices {
		switch choices[i].word {
		case "era":
			era = &choices[i]
		case "climate":
			climate = &choices[i]
		}
	}
	if era == nil || climate == nil || len(era.options) < 6 || len(climate.options) != 5 {
		t.Fatal("Era or Climate missing from the menu")
	}
	p := newGamePicks{businesses: -1, setup: &simulation.TownSetup{}}
	for _, tc := range []struct{ era, wantEra, wantSetting string }{{"twenties", "", "twenties"}, {"future", "future", ""}, {"", "", ""}} {
		if err := era.set(&p, tc.era); err != nil {
			t.Fatal(err)
		}
		if err := climate.set(&p, "dry"); err != nil {
			t.Fatal(err)
		}
		if err := p.apply(); err != nil {
			t.Fatal(err)
		}
		if p.setup.Era != tc.wantEra || p.setup.Setting != tc.wantSetting || p.setup.Climate != "dry" {
			t.Fatalf("%+v", tc)
		}
	}
	region := regionChoice()
	if len(region.options) != 2 || region.set(&p, "midwest") != nil || p.apply() != nil || p.setup.Region != "midwest" || region.set(&p, "lapland") == nil {
		t.Fatal("Region in the menu:", p.setup.Region)
	}
	talk, grew := talkChoice(), grewUpChoice()
	if talk.set(&p, "mixed") != nil || grew.set(&p, "english") != nil || p.apply() != nil || p.setup.TalkMix != "mixed" || p.setup.GrewUp != "english" || talk.set(&p, "babel") == nil || grew.set(&p, "mars") == nil {
		t.Fatal("How people talk, or Where you grew up, in the menu:", p.setup.TalkMix, p.setup.GrewUp)
	}
	if era.set(&p, "jurassic") == nil || climate.set(&p, "balmy") == nil {
		t.Fatal("a pick not on the list was taken")
	}
}

func TestSurpriseKeepsCombatPacks(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Chdir("../..")
	save := filepath.Join(t.TempDir(), "surprise.sqlite")
	out := playSave(t, save, "pack brawler\nyes\npack magic\nsurprise me\njob seed\nquit\n")
	town := townInSave(t, save)
	if !town.CombatSportAvailable() || town.Content == nil || !slices.Contains(town.Content.Themes, simulation.ThemeMagic) || !strings.Contains(out, packSummary(town)) {
		t.Fatal("missing combat packs in preview or save", packSummary(town))
	}
	again := playSave(t, save, "switch to water\nswitch to gas\ncombat sport 5\nleave\nquit\n")
	for _, want := range []string{"Gas, shield", "Round 1.", "Cast at "} {
		if !strings.Contains(again, want) {
			t.Fatalf("missing %q on reload: %s", want, again[max(0, len(again)-1200):])
		}
	}
}

func TestSurprisePresets(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Chdir("../..")
	for _, tc := range []struct {
		commands     string
		adult, peace bool
	}{
		{allPacksWord + "\nno\n" + standardWord, false, false},
		{allPacksWord + "\nyes", true, false},
		{standardWord, false, false},
		{peacefulWord, false, true},
		{peacefulWord + "\n" + changeWord + "\n" + makeTownWord, false, true},
		{peacefulWord + "\n" + changeWord + "\nfighting seed\n" + makeTownWord, false, false},
		{allPacksWord + "\n" + changeWord + "\nfighting off\n" + makeTownWord, true, true},
	} {
		save := filepath.Join(t.TempDir(), "test.sqlite")
		out := playSave(t, save, tc.commands+"\njob seed\nquit\n")
		town := townInSave(t, save)
		if town.NoFights != tc.peace || !strings.Contains(out, packSummary(town)) || town.Content == nil {
			t.Fatal(tc, packSummary(town))
		}
		if tc.adult && tc.peace {
			if town.CombatSportAvailable() || strings.Contains(townActivities(town), "Combat sports") {
				t.Fatal("peaceful town offered fights")
			}
			again := playSave(t, save, "switch to water\nswitch to gas\nquit\n")
			reloaded := townInSave(t, save)
			f := reloaded.Entities["town/player"].Fighter
			if f == nil || f.Kind != "gas" || !reloaded.NoFights {
				t.Fatal("movement magic lost after reload", again[max(0, len(again)-500):])
			}
		}
		for _, m := range offeredPacks() {
			found := false
			for _, p := range town.Content.Packs {
				if p.ID == m.ID {
					found = true
				}
			}
			if found != (tc.adult || !m.Adult) {
				t.Fatal(tc, m.ID, packSummary(town))
			}
		}
	}
}
