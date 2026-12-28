// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func speechPack(id, name, line string) Pack {
	return Pack{Ref: PackRef{id, 1}, Speech: name, Voice: map[string]string{"reply-no-news": line}}
}

// Everybody talks in one of the town's speech mods, a few in two, and says the
// town's own line where theirs has none.
func TestEachPersonTalksTheirOwnWay(t *testing.T) {
	t.Parallel()
	dockside := speechPack("dockside", "Dockside", "Slack water, mate.")
	dockside.Voice["reply-greet"] = "Ahoy there."
	hill := speechPack("hill", "Hill country", "Nowt but weather.")
	everybody := Pack{Ref: PackRef{"tense", 1}, Voice: map[string]string{"reply-greet": "What do you want?"}}
	lists, err := ComposeContent([]Pack{everybody, dockside, hill})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, 42, TownLarge, 0, -1, lists)
	b := c.town
	news := func(id string) string {
		return talking(b, id, func() string { return b.phrase("reply-no-news", "") })
	}
	greet := func(id string) string {
		return b.lineAt("reply-greet", "", nil, wordMoment{person: id, tick: b.now})
	}
	plain := b.phrase("reply-no-news", "")
	if got := plain; got == "" || got == "Slack water, mate." || got == "Nowt but weather." {
		t.Fatal("with nobody talking", got)
	}
	said := map[string]int{}
	for _, id := range b.townsfolkIDs() {
		line := news(id)
		if line != news(id) {
			t.Fatal(id, "changed their mind")
		}
		said[line]++
		mods := b.speechOf(id)
		docks := false
		for _, m := range mods {
			docks = docks || m.Pack == "dockside"
		}
		if got := greet(id); docks != (got == "Ahoy there.") || !docks && got != "What do you want?" {
			t.Fatal(id, mods, got)
		}
	}
	t.Log(said)
	if len(said) != 2 || said["Slack water, mate."] == 0 || said["Nowt but weather."] == 0 {
		t.Fatal("no mix", said)
	}
	two, tries := 0, 5000
	for i := range tries {
		if len(b.speechOf("stranger/"+string(rune('a'+i%26))+strings.Repeat("x", i/26))) == 2 {
			two++
		}
	}
	t.Log("talk two ways:", two, "of", tries)
	if two < 60 || two > 150 {
		t.Fatal("not about 2 in 100")
	}
	for pick, want := range map[string]string{"hill": "Nowt but weather.", "dockside": "Slack water, mate.", PlainSpeech: plain} {
		if err := b.pickSpeech(pick); err != nil || news(b.playerID()) != want {
			t.Fatal(pick, err, news(b.playerID()))
		}
	}
	if b.pickSpeech("nobody") == nil {
		t.Fatal("took a way of talking the town hasn't got")
	}
	// Asking somebody for news gets their answer in their way, and a save keeps it.
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	again, err := RestoreTown(data, "town", c.clock)
	if err != nil {
		t.Fatal(err)
	}
	told := 0
	for _, id := range b.townsfolkIDs()[:20] {
		view, err := b.Observe(Scope{"town", "main"}, id)
		if err != nil {
			t.Fatal(err)
		}
		x := b.answer(b.playerID(), view, DialogueChoice{Line: NewsLine})
		if strings.Contains(x.Reply, news(id)) {
			told++ // Some keep it to themselves, or have something to tell.
		} else if strings.Contains(x.Reply, "Slack water") || strings.Contains(x.Reply, "Nowt but") {
			t.Fatalf("%s says %q, somebody else's way", id, x.Reply)
		}
		if got := talking(again, id, func() string { return again.phrase("reply-no-news", "") }); got != news(id) {
			t.Fatal("the save lost it", got)
		}
	}
	if t.Log("answered in their own way:", told); told < 5 {
		t.Fatal("hardly anybody answered in their own way")
	}
	if b.talker != "" {
		t.Fatal("still talking", b.talker)
	}
}

func TestSpeechModsAreChecked(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]Pack{
		"no lines":   {Ref: PackRef{"a", 1}, Speech: "Nothing"},
		"empty line": {Ref: PackRef{"a", 1}, Speech: "Quiet", Voice: map[string]string{"reply-no-news~chatty": ""}},
		"bad name":   speechPack("a", " Dockside", "Hm."),
	} {
		if _, err := ComposeContent([]Pack{p}); err == nil || !strings.Contains(err.Error(), "speech") {
			t.Error(name, err)
		}
	}
}
