// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A play is recognised stage by stage, in order, from the beats; the one gone
// furthest wins, and on a tie the one the character's hope names; a stage that
// asks for the same person waits for them; tragedies need their theme.
func TestRecognisingAPlay(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, o := unrelated(t, b)
	beat := func(tick int64, kind, with, feeling string) Beat {
		return Beat{Tick: tick, Kind: kind, With: with, Feeling: feeling}
	}
	fond := []Beat{beat(1, BeatPlace, "", ""), beat(2, BeatMet, a, ""), beat(3, BeatFelt, a, feelPleased)}
	playFor := func(goal string, beats []Beat) PlayProgress {
		withTraits(b, player, func(e *SpatialEntity) { e.Goal = goal })
		p, ok := b.playOf(player, beats)
		if !ok {
			t.Fatal("no play for", beats)
		}
		return p
	}
	if p := playFor(goalLove, fond); p.Play.ID != "twelfth-night" || len(p.Reached) != 3 || p.Reached[2] != 3 {
		t.Fatal("hoping for love:", p.Play.ID, p.Reached)
	}
	if p := playFor(goalLiked, fond); p.Play.ID != "as-you-like-it" || len(p.Reached) != 3 {
		t.Fatal("hoping to be liked:", p.Play.ID, p.Reached)
	}
	// Fond of someone else than the one met: Twelfth Night waits for the same person.
	other := []Beat{beat(1, BeatPlace, "", ""), beat(2, BeatMet, a, ""), beat(3, BeatFelt, o, feelPleased)}
	if p := progressIn(plays[0], other); len(p.Reached) != 2 {
		t.Fatal("Twelfth Night moved on with someone else:", p.Reached)
	}
	if p := playFor(goalLove, other); p.Play.ID != "as-you-like-it" {
		t.Fatal("the play that went further didn't win:", p.Play.ID)
	}
	// In order: a lie found out before any rumor doesn't make Much Ado's second stage.
	if p := progressIn(plays[2], []Beat{beat(1, BeatLieFound, o, ""), beat(2, BeatRumor, o, "")}); len(p.Reached) != 1 {
		t.Fatal("out of order:", p.Reached)
	}
	// Hamlet needs death.
	hamlet := []Beat{beat(1, BeatDeath, a, ""), beat(2, BeatRumor, o, ""), beat(3, BeatSlip, o, ""), beat(4, BeatSolved, o, "")}
	if p := playFor(goalLove, hamlet); p.Play.ID == "hamlet" {
		t.Fatal("Hamlet in a town without death")
	}
	m := mysteryTown(t, 0).town
	if p, _ := m.playOf(player, hamlet); p.Play.ID != "hamlet" || len(p.Reached) != 4 {
		t.Fatal("no Hamlet in a town with a death:", p.Play.ID, p.Reached)
	}
	if p := (PlayProgress{Reached: []int64{0, minutesPerDay + 5}}); p.stageOn(1) != -1 || p.stageOn(2) != 0 || p.stageOn(3) != 1 {
		t.Fatal("a stage counted before its day was over")
	}
}

// Solving a mystery follows Hamlet to the end: a death, questions, the
// conscience caught, the truth named. The journal opens a chapter for each.
func TestTheMysteryIsHamlet(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		w := b.alibiWitness(player)
		if w == "" || !b.Entities[m.Culprit].aware() || !b.Entities[w].aware() {
			continue
		}
		ask(t, c, m.Culprit, "alibi", LastNightLine)
		moveTo(c.town, player, Placement{Cell: c.town.Entities[w].Placement.Cell})
		choices, _ := c.town.DialogueChoices(c.scope, player, w)
		i := slices.IndexFunc(choices, func(d DialogueChoice) bool { return strings.Contains(d.Words, alibiAct) })
		if i < 0 {
			t.Fatal(seed, "no way to check the alibi")
		}
		ask(t, c, w, "check", choices[i].Line)
		ask(t, c, m.Culprit, "back", LastNightLine)
		if r := c.Submit(player, spatialProposal(c, "accuse", ActionAccuse, ActionArgs{Target: m.Culprit, Place: m.Place, Weapon: c.town.Entities[m.Weapon].Name})); r.Status != "accepted" {
			t.Fatal(seed, r)
		}
		line, err := c.town.PlayLine(player, visitOf(c.History()))
		if err != nil || line != "Hamlet, 4 of 4 stages: A death; Questions; The conscience caught; The truth named" {
			t.Fatal(seed, line, err)
		}
		entries, _ := c.Journal(player)
		var stages []string
		for _, e := range entries {
			if e.Stage != "" {
				stages = append(stages, e.Stage)
			}
		}
		if fmt.Sprint(stages) != "[A death Questions The conscience caught The truth named]" {
			t.Fatal(seed, "the journal's chapters:", stages)
		}
		return
	}
	t.Fatal("no mystery to solve in 12 towns")
}

// After a stage is reached, the day's line comes from the play on some days,
// and never before that stage's day is over.
func TestThePlayOpensTheDays(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	for i := range 40 {
		if c.town.inPlace(c.town.Entities[player].Placement.Cell, c.town.InteriorID) {
			break
		}
		c.Submit(player, spatialProposal(c, fmt.Sprint("in-", i), ActionGoInto, ActionArgs{Target: c.town.InteriorID}))
	}
	waitMinutes(t, c, 8*minutesPerDay, "days")
	entries, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	beats, _ := c.StoryBeats(player)
	play, ok := c.town.playOf(player, beats)
	if !ok || len(play.Reached) == 0 || entries[0].Stage != "" && townDay(play.Reached[0]) != 1 {
		t.Fatal("no play after a first visit", play)
	}
	stageSeen, playDays, history := false, 0, c.History()
	ticks := map[string]int64{}
	for _, e := range history {
		ticks[fmt.Sprint(c.town.dateAt(e.Tick))] = e.Tick
	}
	for _, e := range entries {
		for i := range play.Reached { // Stages reached in the same minute share one chapter, the last.
			stageSeen = stageSeen || e.Stage == play.Play.Stages[i].Title
		}
		tick := ticks[fmt.Sprint(e.Date)]
		if e.Opening != c.town.DayOpening(tick) {
			playDays++
			if play.stageOn(townDay(tick)) < 0 || !strings.Contains(e.Opening, play.Play.Name) {
				t.Fatal("a play's line before its stage, or from elsewhere:", e.Date, e.Opening)
			}
		}
	}
	if !stageSeen || playDays != 0 { // No play's lines are quoted (narrator.go, quoteShakespeare).
		t.Fatal("stage chapter", stageSeen, "days opened by the play", playDays)
	}
}

// A pack can add a play; broken plays are rejected.
func TestPacksAndBrokenPlays(t *testing.T) {
	t.Parallel()
	romeo := Play{ID: "midsummer", Name: "A Midsummer Night's Dream", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "Crossed paths", Beats: []string{BeatMet}},
		{Title: "Feelings astray", Beats: []string{"felt:" + feelIrritated}, Same: true},
		{Title: "Set right", Beats: []string{BeatGoal}, Lines: []Epigraph{{"true-love", "The course of true love never did run smooth.", "A Midsummer Night's Dream, Act 1, Scene 1"}}},
	}}
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"athens", 1}, Plays: &ListEdit[Play]{Entries: []Play{romeo}}}})
	if err != nil || len(lists.Plays) != len(plays)+1 {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Play){
		"unknown theme":   func(p *Play) { p.Themes = []string{"magic"} },
		"unknown beat":    func(p *Play) { p.Stages[0].Beats = []string{"duel"} },
		"unknown feeling": func(p *Play) { p.Stages[1].Beats = []string{"felt:smug"} },
		"no stages":       func(p *Play) { p.Stages = nil },
		"no beats":        func(p *Play) { p.Stages[0].Beats = nil },
		"braces":          func(p *Play) { p.Stages[0].Title = "{two}" },
		"a broken line":   func(p *Play) { p.Stages[2].Lines[0].Source = "" },
	} {
		p := romeo
		p.Stages = slices.Clone(romeo.Stages)
		for i := range p.Stages {
			p.Stages[i].Lines = slices.Clone(romeo.Stages[i].Lines)
		}
		change(&p)
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Plays: &ListEdit[Play]{Entries: []Play{p}}}}); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Romeo and Juliet: in a town with death, meeting someone, growing fond of
// them and then their death follows the lovers' tragedy; a death of anyone
// else doesn't part them.
func TestRomeoAndJuliet(t *testing.T) {
	t.Parallel()
	b := mysteryTown(t, 0).town
	a, o := unrelated(t, b)
	romeo := plays[slices.IndexFunc(plays, func(p Play) bool { return p.ID == "romeo-and-juliet" })]
	lovers := []Beat{{Tick: 1, Kind: BeatMet, With: a}, {Tick: 2, Kind: BeatFelt, With: a, Feeling: feelPleased}, {Tick: 3, Kind: BeatDeath, With: o}}
	if p := progressIn(romeo, lovers); len(p.Reached) != 2 {
		t.Fatal("parted by someone else's death:", p.Reached)
	}
	lovers = append(lovers, Beat{Tick: 4, Kind: BeatDeath, With: a})
	if p := progressIn(romeo, lovers); len(p.Reached) != 3 || p.Reached[2] != 4 {
		t.Fatal("the tragedy wasn't followed:", p.Reached)
	}
	if p, _ := b.playOf(player, lovers); p.Play.ID != "romeo-and-juliet" {
		t.Fatal("chose", p.Play.ID)
	}
	if p, _ := townWith(t, 1, TownTown, 0, -1, nil).town.playOf(player, lovers); p.Play.ID == "romeo-and-juliet" {
		t.Fatal("Romeo and Juliet in a town without death")
	}
	if len(plays) != 18 { // Seven, and eleven more on 14 December 2026.
		t.Fatal(len(plays), "plays")
	}
}
