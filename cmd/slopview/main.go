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
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

//go:embed web assets
var bundled embed.FS

const player = "town/player"

func newVillage(scope simulation.Scope, seed int64) (*simulation.Coordinator, error) {
	setup := simulation.TownSetup{
		SecondTable: true, MinuteClock: true, Town: simulation.TownVillage, Difficulty: simulation.Easy,
		Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
		Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity,
	}
	return setup.NewCoordinator(scope, seed)
}

// Give the page only the two parts of the current character's observation it draws.
type view struct {
	Grid string `json:"grid"`
	Text string `json:"text"`
}

func writeView(w http.ResponseWriter, obs simulation.Observation) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(view{Grid: obs.Grid, Text: obs.Text})
}

func viewer(c *simulation.Coordinator, scope simulation.Scope) http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(bundled, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.FileServerFS(web))
	mux.Handle("GET /assets/", http.FileServerFS(bundled))
	mux.HandleFunc("GET /view", func(w http.ResponseWriter, r *http.Request) {
		obs, err := c.Observe(player)
		if err != nil {
			http.Error(w, "Could not read your view.", 500)
			return
		}
		writeView(w, obs)
	})
	mux.HandleFunc("POST /turn", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ ID, Key string }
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
		case "wait":
		default:
			http.Error(w, "Choose a direction or wait.", 400)
			return
		}
		result := c.Submit(player, p)
		if result.Status != "accepted" {
			http.Error(w, result.Message, 422)
			return
		}
		writeView(w, result.Observation)
	})
	return http.NewCrossOriginProtection().Handler(mux)
}

func main() {
	seed := flag.Int64("seed", 42, "village seed")
	port := flag.Int("port", 8042, "local port (0 chooses a free port)")
	flag.Parse()
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := newVillage(scope, *seed)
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
