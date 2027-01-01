// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestEverydayMenu(t *testing.T) {
	var scene simulation.Scene
	scene.Clock = "9:00"
	scene.Targets = []simulation.ObservedTarget{{Ref: "f", Name: "flute"}, {Ref: "a", Name: "Ana"}}
	options := []simulation.ActionOption{
		{Action: simulation.ActionPitchIn},
		{Action: simulation.ActionCall, Args: simulation.ActionArgs{Target: "Ana"}},
		{Action: simulation.ActionPost, Args: simulation.ActionArgs{Target: "Ana", Body: simulation.LetterWords}},
		{Action: simulation.ActionReadLetter},
		{Action: simulation.ActionSleep}, {Action: simulation.ActionNap},
		{Action: simulation.ActionGarden, Args: simulation.ActionArgs{Body: "sow peas"}},
		{Action: simulation.ActionSpeak, Args: simulation.ActionArgs{Target: "Ana"}},
		{Action: simulation.ActionListen}, {Action: simulation.ActionWait}, {Action: simulation.ActionRest},
		{Action: simulation.ActionGive, Args: simulation.ActionArgs{Target: "flute", Container: "Ana"}},
		{Action: simulation.ActionGift, Args: simulation.ActionArgs{Target: "flute", Container: "Ana"}},
	}
	s := townSession{waits: &waitLeft{task: "work"}}
	menu := s.mainMenu(scene, options, []menuChoice{{label: "help", value: "help"}, {label: "calendar", value: "calendar"}})
	if menu[0].value != "carry on" || s.waits.task != "work" {
		t.Fatal("missing or consumed interruption")
	}
	if menu[1].value != "pitch in" || !menu[1].quick {
		t.Fatal("missing reply beside Carry on")
	}
	var groups []string
	paths := map[string]string{}
	var visit func([]menuChoice, string)
	visit = func(items []menuChoice, path string) {
		for _, item := range items {
			if item.act {
				continue
			}
			name := strings.TrimSuffix(withoutTip(item.label), "…")
			if path == "" && item.quick && item.items != nil {
				groups = append(groups, name)
			}
			if item.sure != "" && strings.Contains(item.sure, "flute") {
				if len(item.items) != 2 || item.items[0].value != menuBack || !strings.Contains(item.items[1].label, "Ana") {
					t.Fatal(item)
				}
			}
			if len(item.items) > 0 {
				visit(item.items, path+name+"/")
			} else {
				paths[item.value] = path
			}
		}
	}
	visit(menu, "")
	if paths["pitch in"] != "" {
		t.Fatal("reply also buried under", paths["pitch in"])
	}
	if !slices.Equal(groups, []string{"People", "Go somewhere", "Look around", "Free time", "Look after yourself", "My things"}) {
		t.Fatal(groups)
	}
	for cmd, want := range map[string]string{
		"call the Ana": "People/Make a call/", "write to the Ana: " + simulation.LetterWords: "People/Write a letter/",
		"read letter": "People/", "garden sow peas": "Free time/Gardening/",
		"calendar": "My things/", "mentor": "My things/About me/",
		"sleep 14":        "Look after yourself/Choose how long to sleep/",
		"nap 1":           "Look after yourself/Choose how long to sleep/",
		"talk to the Ana": "People/", "give the flute to the Ana": "People/Give something/", "gift the flute to the Ana": "People/Give something/", "shift": "Go somewhere/Work/", "listen": "Look around/", "wait 10": "Free time/Wait or plan/", "rest": "Look after yourself/", "help": "My things/Help, saves and notes/", "key": "Settings/"} {
		if !strings.HasPrefix(paths[cmd], want) {
			t.Errorf("%q under %q, want %q", cmd, paths[cmd], want)
		}
	}
}

func TestGroupToFullConversation(t *testing.T) {
	s := townSession{available: func() ([]simulation.ActionOption, error) {
		return []simulation.ActionOption{{Action: simulation.ActionAskTable}, {Action: simulation.ActionSpeak, Args: simulation.ActionArgs{Target: "Ana"}}}, nil
	}}
	cmd := townCommand{}
	cmd.Action = simulation.ActionAskTable
	cmd.speech.options = []promptOption{{label: "news"}, {label: "sounds"}}
	items, _, err := s.menuNow(cmd)
	if err != nil || len(items) != 4 || len(items[2].items) != 1 || items[2].items[0].value != "talk to the Ana" {
		t.Fatal(items, err)
	}
}
