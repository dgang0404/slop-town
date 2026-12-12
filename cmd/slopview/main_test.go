// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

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
	handler := viewer(serverTown, scope)
	check := func(method, path, body string, want simulation.Observation) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		var got view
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
