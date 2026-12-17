// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

const player = "town/player"

func newVillage(scope simulation.Scope, seed int64) (*simulation.Coordinator, error) {
	setup := simulation.TownSetup{
		Town: simulation.TownVillage, Difficulty: simulation.Easy,
		Workplace: foodWorkplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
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
	check := func(method, path, body string, want simulation.Observation) {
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
		if err != nil || got.Clock != scene.Clock || got.TimeOfDay != scene.TimeOfDay {
			t.Fatalf("page clock %q %q, scene %q %q (%v)", got.Clock, got.TimeOfDay, scene.Clock, scene.TimeOfDay, err)
		}
		if !reflect.DeepEqual(got.SquareView, squares) || got.Text != want.Text {
			t.Fatalf("%s %s did not match the player's observation", method, path)
		}
	}
	initial, err := reference.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	check("GET", "/view", "", initial)
	p := simulation.Proposal{Scope: scope, Version: 1, RequestID: "1", Action: simulation.ActionMove, Args: simulation.ActionArgs{Direction: simulation.South}}
	reference.Submit(player, p)
	moved, err := reference.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	check("POST", "/turn", `{"id":"1","key":"south"}`, moved)
	check("POST", "/turn", `{"id":"1","key":"south"}`, moved)
	p.RequestID, p.Action, p.Args = "2", simulation.ActionWait, simulation.ActionArgs{}
	reference.Submit(player, p)
	waited, err := reference.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	check("POST", "/turn", `{"id":"2","key":"wait"}`, waited)
	check("POST", "/turn", `{"id":"1","key":"south"}`, waited)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/turn", strings.NewReader(`{"id":"3","key":"profile"}`)))
	if w.Code != 400 {
		t.Fatalf("unknown control: %d", w.Code)
	}
	current, err := reference.Observe(player)
	if err != nil {
		t.Fatal(err)
	}
	check("GET", "/view", "", current)
}

// A seeker opens the same offered dialogue as a player-initiated exchange,
// with the coordinator's suggested answer first.
func TestSeekerPreferredReply(t *testing.T) {
	c, err := newVillage(simulation.Scope{WorldID: "town", TimelineID: "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := "porter" // The workplace's porter, by the name the seed gave them.
	for _, post := range c.Town().WorkplacePosts() {
		if post.Role == "porter" {
			porter = c.Town().Entities["town/"+post.PersonID].Name
		}
	}
	for i := 0; i < 40; i++ { // In at the workplace, where the porter works (workplace_floor.go).
		in := simulation.Proposal{Scope: simulation.Scope{WorldID: "town", TimelineID: "main"}, Version: 1, RequestID: fmt.Sprint("in-", i), Action: simulation.ActionGoInto, Args: simulation.ActionArgs{Target: c.Town().InteriorID}}
		if r := c.Submit(player, in); r.Status != "accepted" || !r.ContinueWalk {
			break
		}
	}
	p := simulation.Proposal{Scope: simulation.Scope{WorldID: "town", TimelineID: "main"}, Version: 1, RequestID: "approach", Action: simulation.ActionApproach, ByName: true, Args: simulation.ActionArgs{Target: porter}}
	if result := c.Submit(player, p); result.Status != "accepted" && !strings.HasPrefix(result.Message, "You are already within reach") {
		t.Fatal(result.Message)
	}
	look := func(result simulation.Result) page {
		t.Helper()
		w := httptest.NewRecorder()
		writeView(w, &Coordinator{C: c, Player: player}, result, "")
		var v page
		if err := json.NewDecoder(w.Body).Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, o := range look(simulation.Result{}).Options {
		if o.Key != simulation.ActionSpeak || len(o.Lines) < 2 {
			continue
		}
		preferred := o.Lines[len(o.Lines)-1]
		got := look(simulation.Result{TalkWith: o.Target, TalkAbout: preferred.Line})
		for _, menu := range got.Options {
			if menu.Key == simulation.ActionSpeak && menu.Target == got.Listener && got.Listener == o.Target && menu.Lines[0] == preferred && len(menu.Lines) == len(o.Lines) {
				return
			}
		}
		t.Fatal("seeker dialogue did not prioritize the suggested response")
	}
	t.Fatal("expected a listener with multiple choices")
}

// The page carries the town's plan as the character knows it: the streets,
// the shops by name, the houses with only the character's own named, and the
// character, but nobody else.
func TestTheTownPlanOnThePage(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	setup := simulation.TownSetup{
		Town: simulation.TownLarge, Difficulty: simulation.Easy,
		Workplace: foodWorkplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
		Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
	}
	// A seed whose start, on the workplace's doorstep, has like things in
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
		obs, err := try.Observe(player)
		if err != nil {
			t.Fatal(err)
		}
		names := map[string]int{}
		for _, target := range obs.Targets {
			if names[target.Name]++; names[target.Name] > 1 {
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
		if p.Kind == "home" && p.Name != "" {
			t.Fatal("a neighbour's house is named", p)
		}
	}
	if kinds["your home"] != 1 || kinds["business"] < 2 {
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

// foodWorkplace is the workplace these tests were written for: one of the
// five food places, by the seed's old draw, so each seed's town is the one
// the test expects. The game picks among every kind of place
// (full-town-cleanup.md, step 3, part 4, piece 6); step 7 moves the tests to
// full towns of every kind, and this goes.
func foodWorkplace(_ string, draw func(string) uint64) (catalog.Workplace, error) {
	kinds := []string{"bakery", "bakeshop", "confectionery", "cookhouse", "restaurant"}
	return lexicon.Workplace(kinds[draw("baking-workplace")%uint64(len(kinds))], draw)
}
