// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/view"
)

// The page is up before the town is made, and its buttons alone draw a town,
// begin it, take a turn and leave. Nothing is typed at the terminal.
func TestThePageStartsTheGame(t *testing.T) {
	in, typing := io.Pipe()
	defer typing.Close()
	out := &lockedBuffer{}
	done := make(chan int, 1)
	save := filepath.Join(t.TempDir(), "page.sqlite")
	go func() {
		done <- runTown([]string{"-play", "-view", "-echo", "-seed", "42", "-town", "village", "-db", save}, in, out, io.Discard)
	}()
	var address string
	for deadline := time.Now().Add(30 * time.Second); address == ""; time.Sleep(10 * time.Millisecond) {
		if address = regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(out.String()); time.Now().After(deadline) {
			t.Fatal("no page", out.String())
		}
	}
	get := func(path string, into any) {
		t.Helper()
		r, err := http.Get(address + path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(into); err != nil {
			t.Fatal(path, err)
		}
	}
	send := func(line string) {
		t.Helper()
		body, _ := json.Marshal(line)
		r, err := http.Post(address+"/command", "application/json", strings.NewReader(string(body)))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusAccepted {
			t.Fatal(line, r.Status)
		}
	}
	var page struct {
		Starting, Terminal bool
		Squares            [][]any
	}
	var menu []view.MenuItem
	values := func() (all []string) {
		var visit func([]view.MenuItem)
		visit = func(items []view.MenuItem) {
			for _, i := range items {
				all = append(all, i.Value)
				visit(i.Items)
			}
		}
		visit(menu)
		return all
	}
	get("/view", &page)
	get("/menu", &menu)
	if !page.Starting || !slices.Contains(values(), standardWord) || !slices.Contains(values(), "size town") {
		t.Fatal("not the new-game menu", page, values())
	}
	var form view.StartForm
	send("size 12")
	if get("/start", &form); form.Page != "choices" || form.Title != startTitle || form.Fields[0].Title != "Surprise me" || form.Fields[2].Says != "12 people" || !form.Fields[2].Number.On {
		t.Fatal("not the start screen", form)
	}
	send("see the town")
	get("/menu", &menu)
	if get("/start", &form); len(form.Lines) == 0 || form.Buttons[0].Value != beginWord || !form.Fields[0].Options[0].Ticked {
		t.Fatal("not a look at the town", form)
	}
	send("pick job none")
	form = view.StartForm{}
	if get("/start", &form); !form.Fields[0].Options[1].Ticked {
		t.Fatal("the job wasn't ticked", form.Fields[0])
	}
	if !page.Starting || !page.Terminal || !slices.Contains(values(), "regenerate") || !slices.Contains(values(), "job none") || !slices.Contains(values(), "begin") {
		t.Fatal("not the new-game screen", page, values())
	}
	send("regenerate")
	get("/menu", &menu)
	if n := strings.Count(out.String(), "A look at your town"); n != 2 {
		t.Fatal(n, "towns shown")
	}
	send("begin")
	page.Starting = false
	get("/view", &page)
	for range 100 { // A look asked for as the town was being made can still say so once.
		if !page.Starting {
			break
		}
		page.Starting = false
		get("/view", &page)
	}
	get("/menu", &menu)
	if page.Starting || len(page.Squares) == 0 || !menu[0].Act || !slices.Contains(values(), "wait an hour") {
		t.Fatal("the game didn't begin", page.Starting, values())
	}
	send("wait")
	get("/menu", &menu)
	send("quit")
	select {
	case code := <-done:
		if code != 0 {
			t.Fatal(code, out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the game didn't end")
	}
	if timedTick(t, save) != 1 {
		t.Fatal("the page's turn wasn't saved")
	}
}

// A choice that needs the player's own words says what to type, on the page
// and at the terminal, and every other choice is a whole command.
func TestOnlyOwnWordsAreTyped(t *testing.T) {
	items := asMenuItems([]menuChoice{ownLetter("Hazel"), hoursOf("sleep", 5, 14), {label: "wait", value: "wait"}})
	if items[0].Ask == "" || items[0].Value != "write to the Hazel: " || len(items[1].Items) != 10 || items[1].Items[9].Value != "sleep 14" || items[2].Ask != "" {
		t.Fatal(items)
	}
	action, args, err := parsePlayAction(items[0].Value+"Come for tea, Saturday?", strings.ToLower(items[0].Value+"Come for tea, Saturday?"))
	if err != nil || args.Body != "Come for tea, Saturday?" || args.Target != "hazel" {
		t.Fatal(action, args, err)
	}
}
