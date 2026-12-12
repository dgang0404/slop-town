// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

//go:embed web assets
var bundled embed.FS

const player = "town/player"

func newVillage(scope simulation.Scope, seed int64, mods ...string) (*simulation.Coordinator, error) {
	setup := simulation.TownSetup{
		SecondTable: true, MinuteClock: true, Town: simulation.TownVillage, Difficulty: simulation.Easy,
		Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
		Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
	}
	if len(mods) > 0 {
		dirs, err := content.Resolve(mods)
		if err != nil {
			return nil, err
		}
		setup.Content, err = content.Compose(dirs)
		if err != nil {
			return nil, err
		}
	}
	return setup.NewCoordinator(scope, seed)
}

type view struct {
	simulation.SquareView
	Text     string    `json:"text"`
	Options  []control `json:"options"`
	Message  string    `json:"message,omitempty"`
	Continue bool      `json:"continue,omitempty"`
	Listener string    `json:"listener,omitempty"`
}

func writeView(w http.ResponseWriter, c *simulation.Coordinator, result simulation.Result, listener string) {
	obs, err := c.Observe(player)
	if err != nil {
		http.Error(w, "Could not read your view.", 500)
		return
	}
	squares, err := c.Squares(player)
	if err != nil {
		http.Error(w, "Could not read your map.", 500)
		return
	}
	options, err := offeredControls(c, obs)
	if err != nil {
		http.Error(w, "Could not read your choices.", 500)
		return
	}
	if result.TalkWith != "" {
		listener = result.TalkWith
	}
	for i := range options {
		o := &options[i]
		if o.Key == simulation.ActionSpeak && o.Target == listener {
			for j, line := range o.Lines {
				if line.Line == result.TalkAbout {
					copy(o.Lines[1:j+1], o.Lines[:j])
					o.Lines[0] = line
					break
				}
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(view{SquareView: squares, Text: obs.Text, Options: options, Message: result.Message, Continue: result.ContinueWalk, Listener: listener})
}

func viewer(c *simulation.Coordinator, scope simulation.Scope) http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(bundled, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.FileServerFS(web))
	mux.Handle("GET /assets/", http.FileServerFS(bundled))
	// Keep the look and square projection on the same turn across browser tabs.
	var turns sync.Mutex
	mux.HandleFunc("GET /view", func(w http.ResponseWriter, r *http.Request) {
		turns.Lock()
		defer turns.Unlock()
		writeView(w, c, simulation.Result{}, "")
	})
	mux.HandleFunc("POST /turn", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			ID, Key, Target string
			Line            simulation.SpeechLine
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		if err := decoder.Decode(&input); err != nil || input.ID == "" {
			http.Error(w, "Invalid turn.", 400)
			return
		}
		p := simulation.Proposal{Scope: scope, Version: 1, RequestID: input.ID, Action: simulation.ActionWait}
		switch input.Key {
		case "north", "south", "west", "east":
			p.Action = simulation.ActionMove
			p.Args.Direction = simulation.Direction(input.Key)
		case "approach", "go_home", "go_into", "speak":
			p.Action = simulation.ActionKind(input.Key)
			p.Args.Target = input.Target
			if p.Action == simulation.ActionSpeak {
				p.Args.Speech = input.Line
			}
		case "wait":
		default:
			http.Error(w, "Choose an available action.", 400)
			return
		}
		turns.Lock()
		defer turns.Unlock()
		result := c.Submit(player, p)
		if result.Status != "accepted" {
			http.Error(w, result.Message, 422)
			return
		}
		listener := ""
		if p.Action == simulation.ActionSpeak {
			listener = input.Target
		}
		writeView(w, c, result, listener)
	})
	return http.NewCrossOriginProtection().Handler(mux)
}

func main() {
	seed := flag.Int64("seed", 42, "village seed")
	port := flag.Int("port", 8042, "local port (0 chooses a free port)")
	var mods []string
	flag.Func("mod", "content pack to load (repeatable)", func(s string) error { mods = append(mods, s); return nil })
	flag.Parse()
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := newVillage(scope, *seed, mods...)
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	host := ln.Addr().String()
	handler := viewer(c, scope)
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(r.Host, host) {
			http.Error(w, "Use the printed local address.", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		handler.ServeHTTP(w, r)
	})}
	fmt.Printf("Open http://%s to play. Press Ctrl+C to finish.\n", host)
	log.Fatal(server.Serve(ln))
}
