package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// Colours pick out names, speech, headings, commands and what stops the
// player, and never change a word.
func TestPaintKeepsTheWords(t *testing.T) {
	var out bytes.Buffer
	on := &paints{on: true}
	w := withProperNames(withPaint(&out, on, []string{"Ana Kim", "Ben-Li Osei"}), []string{"Ana Kim", "Ben-Li Osei"})
	for line, want := range map[string]string{
		"Hello Ana Kim's friend, the Ben-Li Osei.":  "Hello " + paint(paintWho, "Ana Kim") + "'s friend, " + paint(paintWho, "Ben-Li Osei") + ".",
		"\x1b[1mAna Kim comes back.\x1b[0m":         "\x1b[1m" + paint(paintWho, "Ana Kim") + " comes back.\x1b[0m",
		"  • \x1b[2mTo the north:\x1b[22m Ana Kim.": "  • " + paint(paintWhere, "To the north:") + " " + paint(paintWho, "Ana Kim") + ".",
		"Ana Kim says, “Is Ana Kim here?”":          paint(paintWho, "Ana Kim") + " says, " + paint(paintSaid, "“Is Ana Kim here?”"),
		"Type “noticed” for everyone you noticed.":  "Type " + paint(paintType, "“noticed”") + " for everyone you noticed.",
		"  2. Hello.":                                 paint(paintType, "  2. ") + "Hello.",
		"> go home":                                   paint(paintType, "> go home"),
		"You stop waiting. It rains.":                 paint(paintStop, "You stop waiting.") + " It rains.",
		"Someone wants a word: “Hi!”":                 "\x1b[1m" + paint(paintStop, "Someone wants a word:") + "\x1b[22m " + paint(paintSaid, "“Hi!”"),
		"? 3 @ . # ?":                                 "? " + paint(paintWho, "3") + " " + paint(paintStop, "@") + " . # ?",
		"It is so. Is it 3 or 4?":                     "It is so. Is it 3 or 4?",
		"Ana went out, and Kim Ana isn't anyone.":     "Ana went out, and Kim Ana isn't anyone.",
		"\r\x1b[J> Ana Kim, drawn by the line editor": "\r\x1b[J> Ana Kim, drawn by the line editor",
	} {
		out.Reset()
		if n, err := w.Write([]byte(line)); n != len(line) || err != nil {
			t.Fatal(n, err)
		}
		if out.String() != want {
			t.Errorf("%q\n got %q\nwant %q", line, out.String(), want)
		}
		plain := strings.ReplaceAll(line, "the Ben", "Ben")
		if ansi.ReplaceAllString(out.String(), "") != ansi.ReplaceAllString(plain, "") {
			t.Errorf("the words changed: %q", out.String())
		}
	}
	on.on = false
	out.Reset()
	if w.Write([]byte("Ana Kim")); out.String() != "Ana Kim" {
		t.Fatal(out.String())
	}
}

// What stops the player comes last, labelled, on its own line, and is told
// once; a plain transcript keeps its flowing sentences.
func TestWhatStopsThePlayerStandsOut(t *testing.T) {
	var turn simulation.Turn
	turn.Message = "You wait.\nA bell rings.\nAna Kim comes up to you.\nYou stop waiting."
	turn.Scene.Interrupted = []simulation.Interruption{{By: simulation.StoppedByPerson, Line: "Ana Kim comes up to you."}}
	for _, pretty := range []bool{true, false} {
		var out bytes.Buffer
		n := &turnNarrator{style: "brief", pretty: pretty}
		if pretty {
			n.notices = &walkNotices{}
		}
		n.write(&out, townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait}}, turn)
		got := strings.TrimSpace(out.String())
		if strings.HasSuffix(got, "\nSomeone wants a word: Ana Kim comes up to you.") != pretty || strings.Count(got, "Ana Kim comes up") != 1 || !strings.Contains(got, "A bell rings.") {
			t.Fatal(pretty, got)
		}
	}
	for _, by := range []string{simulation.StoppedByPerson, simulation.StoppedByDanger, simulation.StoppedByDuty, simulation.StoppedByShow, simulation.StoppedByCall} {
		if walkPhrase(stopLabels[by], nil) == "" {
			t.Fatal("no label for", by)
		}
	}
}

// Turning colours off is kept for next time, beside the other settings.
func TestColoursAreKept(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if !coloursWanted() {
		t.Fatal("off from the start")
	}
	if err := saveStyle(view.Style{Font: "plex", Size: "large"}); err != nil {
		t.Fatal(err)
	}
	s := townSession{paints: &paints{on: true}}
	s.setColours("colours off")
	path, _ := settingsPath()
	if data, _ := os.ReadFile(path); s.paints.on || coloursWanted() || readStyle().Font != "plex" {
		t.Fatal(string(data))
	}
	if got := s.setColours("colors on"); !coloursWanted() || !strings.Contains(got, paint(paintWho, "people's names")) {
		t.Fatal(got)
	}
	if got := (townSession{}).setColours("colours"); !strings.Contains(got, "doesn't show") {
		t.Fatal(got)
	}
}

// The page gets the colours even when the terminal beside it takes none.
func TestAPlainTerminalBesideAColouredPage(t *testing.T) {
	var physical bytes.Buffer
	o := &mapOutput{Terminal: view.NewTerminal(), physical: &physical, plain: true}
	line := paint(paintWho, "Ana Kim") + " waves.\n"
	if n, err := o.Write([]byte(line)); n != len(line) || err != nil || physical.String() != "Ana Kim waves.\n" {
		t.Fatal(n, err, physical.String())
	}
}

func TestPaintChoices(t *testing.T) {
	choices := []menuChoice{{label: "People…"}, {label: "Go somewhere…"}, {label: "Combat and magic…"}, {label: "Free time…", quick: true}, {label: "1 · Ana Li…"}, {label: "Ask…", items: []menuChoice{{label: "How are you?", value: "1"}}}}
	paintChoices(choices, map[string]bool{"Ana Li": true}, true)
	for i, want := range []string{paintWho, paintWhere, paintStop, paintType, paintWho} {
		if choices[i].ink != want {
			t.Fatal(i, choices[i])
		}
	}
	line := asMenuItems(choices)[5].Items[0]
	if line.Ink != paintSaid || line.Value != "1" || line.Label != "How are you?" {
		t.Fatal(line)
	}
}
