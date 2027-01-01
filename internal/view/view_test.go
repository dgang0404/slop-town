// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

const player = "town/player"

func newVillage(scope simulation.Scope, seed int64) (*simulation.Coordinator, error) {
	setup := simulation.TownSetup{
		Town: simulation.TownVillage, Difficulty: simulation.Easy,
		Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
		Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
	}
	return setup.NewCoordinator(scope, seed)
}

// Compare the HTTP surface with an independent coordinator, including replay
// of a turn whose response the client may have lost.
func TestVillageViewAndTurns(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	serverTown, err := newVillage(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := newVillage(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	handler := Handler(&Coordinator{C: serverTown, Player: player}, scope, &sync.Mutex{})
	check := func(method, path, body string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		var got page
		if w.Code != 200 {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
		d := json.NewDecoder(w.Body)
		d.DisallowUnknownFields()
		if err := d.Decode(&got); err != nil {
			t.Fatal(err)
		}
		squares, err := reference.Squares(player)
		if err != nil {
			t.Fatal(err)
		}
		scene, err := reference.Scene(player)
		if err != nil || got.Clock != scene.Clock || got.TimeOfDay != scene.TimeOfDay || got.AboutYou != scene.You || got.Weather != scene.Self.Weather {
			t.Fatalf("page clock %q %q, scene %q %q (%v)", got.Clock, got.TimeOfDay, scene.Clock, scene.TimeOfDay, err)
		}
		if !reflect.DeepEqual(got.SquareView, squares) || got.Text != ShortText(scene, true) {
			t.Fatalf("%s %s did not match the player's observation", method, path)
		}
	}
	check("GET", "/view", "")
	p := simulation.Proposal{Scope: scope, Version: 1, RequestID: "1", Action: simulation.ActionMove, Args: simulation.ActionArgs{Direction: simulation.South}}
	reference.Submit(player, p)
	check("POST", "/turn", `{"id":"1","key":"south"}`)
	check("POST", "/turn", `{"id":"1","key":"south"}`)
	p.RequestID, p.Action, p.Args = "2", simulation.ActionWait, simulation.ActionArgs{}
	reference.Submit(player, p)
	check("POST", "/turn", `{"id":"2","key":"wait"}`)
	check("POST", "/turn", `{"id":"1","key":"south"}`)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/turn", strings.NewReader(`{"id":"3","key":"profile"}`)))
	if w.Code != 400 {
		t.Fatalf("unknown control: %d", w.Code)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/turn", strings.NewReader(`{"id":"4","key":"go_home","after":1}`)))
	if w.Code != http.StatusConflict {
		t.Fatalf("walk resumed over another turn: %d", w.Code)
	}
	check("GET", "/view", "") // No extra step spent.
}

// The page carries the town's plan as the character knows it: the streets,
// their home, the sports field and the character, with no place they haven't
// been into.
func TestTheTownPlanOnThePage(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	setup := simulation.TownSetup{
		Town: simulation.TownLarge, Difficulty: simulation.Easy,
		Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
		Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
	}
	// A seed where, stepping out of the home, the player has like things in
	// sight, such as a coop's eggs, for a grouped walk choice.
	var c *simulation.Coordinator
	for seed := int64(1); c == nil; seed++ {
		if seed > 60 {
			t.Fatal("no start with like things in sight")
		}
		try, err := setup.NewCoordinator(scope, seed)
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range []string{"down", "out"} { // Down from the bedroom and out of the house the day starts in.
			try.Submit(player, simulation.Proposal{Version: 1, RequestID: step, Scope: scope, Action: simulation.ActionGoOut})
		}
		obs, err := try.Observe(player)
		if err != nil {
			t.Fatal(err)
		}
		// Seeing two of a kind does not ensure a walk is possible. Both
		// may already be in reach, or the way to them may be blocked.
		options, err := try.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range options {
			if o.Action == simulation.ActionApproach && len(obs.MatchingTargets(o.Args.Target)) > 1 {
				c = try
				break
			}
		}
	}
	w := httptest.NewRecorder()
	Handler(&Coordinator{C: c, Player: player}, scope, &sync.Mutex{}).ServeHTTP(w, httptest.NewRequest("GET", "/view", nil))
	var got page
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	want, err := c.TownPlan(player)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Plan, want) || len(got.Plan.Rows) == 0 || got.Plan.You.X < 0 {
		t.Fatal("the page's plan isn't the character's", got.Plan.You)
	}
	obs, err := c.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	grouped := false
	for _, option := range got.Options {
		if option.Key != simulation.ActionApproach {
			continue
		}
		targets := obs.MatchingTargets(option.Label)
		if seen[option.Label] || len(targets) == 0 || len(targets) != option.Count || option.Target != targets[0].Ref {
			t.Fatalf("walk choice %v does not represent the observed targets %v", option, targets)
		}
		grouped = grouped || option.Count > 1
		seen[option.Label] = true
	}
	if !grouped {
		t.Fatal("expected a grouped walk in the large town")
	}
	kinds, names := map[string]int{}, []string{}
	for _, p := range got.Plan.Places {
		kinds[p.Kind]++
		if p.Kind == "business" {
			names = append(names, p.Name)
		}
	}
	if kinds["your home"] != 1 || kinds["field"] != 1 || kinds["business"] != 0 || kinds["home"] != 0 {
		t.Fatal(kinds)
	}
	t.Log(got.Plan.Width, "by", got.Plan.Height, kinds, names)
}

// The page's terminal box asks for the choices Up and Down browse at the
// prompt, which the game's loop answers between keystrokes; once the game is
// over, it says so plainly instead (docs/plans/terminal.md, step 2).
func TestTheTerminalMenuForThePage(t *testing.T) {
	term := NewTerminal()
	handler := term.handler(http.NotFoundHandler())
	go func() {
		ask := <-term.Input
		ask.Menu <- []MenuItem{{Label: "look", Value: "look"}, {Label: "1. Hello.", Value: "1"}}
	}()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/menu", nil))
	var items []MenuItem
	if err := json.NewDecoder(w.Body).Decode(&items); err != nil || w.Code != 200 || len(items) != 2 || items[1].Value != "1" {
		t.Fatal(w.Code, items, err)
	}
	close(term.Done)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/menu", nil))
	if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), "ended") {
		t.Fatal("a finished game still answers:", w.Code, w.Body.String())
	}
}

// Hard changes the game, never the controls: every level's page has the action
// menu beside the map (owner, 27 December 2026).
func TestEveryLevelKeepsItsMenu(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	for _, level := range append(slices.Clone(simulation.Difficulties), "kinda-hard") {
		setup := simulation.TownSetup{
			Town: simulation.TownVillage, Difficulty: level,
			Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
			Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
			PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
		}
		c, err := setup.NewCoordinator(scope, 42)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		Handler(&Coordinator{C: c, Player: player}, scope, &sync.Mutex{}).ServeHTTP(w, httptest.NewRequest("GET", "/view", nil))
		if body := w.Body.String(); w.Code != 200 || strings.Contains(body, "no_menu") {
			t.Fatal(level, w.Code)
		}
	}
}

// An open page hears that the game is over before the server stops, and a
// game with no page open doesn't wait.
func TestAnOpenPageHearsTheEnd(t *testing.T) {
	t.Parallel()
	term := NewTerminal()
	start := time.Now()
	term.End()
	if time.Since(start) > time.Second {
		t.Fatal("waited for nobody")
	}
	term = NewTerminal()
	page := term.handler(http.NotFoundHandler())
	look := func() string {
		w := httptest.NewRecorder()
		page.ServeHTTP(w, httptest.NewRequest("GET", "/terminal?after=0", nil))
		return w.Body.String()
	}
	if strings.Contains(look(), "over") {
		t.Fatal("over already")
	}
	ended := make(chan struct{})
	go func() { term.End(); close(ended) }()
	<-term.Done
	if !strings.Contains(look(), `"over":true`) {
		t.Fatal("the page wasn't told")
	}
	<-ended
}

// No prompt reader or new narration during a quiet wait.
func TestClockBetweenPrompts(t *testing.T) {
	term := NewTerminal()
	handler := term.handler(http.NotFoundHandler())
	for i, clock := range []string{"11:59 am", "12:00 pm", "12:01 pm"} {
		shift := []string{"Lunch", "Block 3", ""}[i%3]
		term.SetClock(int64(i+1), clock, "around noon", "rain", shift)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/terminal?after=0", nil))
		var got struct {
			Progress terminalClock
			Text     string
			End      int64
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Text != "" || got.End != 0 || got.Progress != (terminalClock{shift, int64(i + 1), clock, "around noon", "rain"}) {
			t.Fatal(err, w.Body.String())
		}
	}
}
