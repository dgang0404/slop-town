// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"github.com/dgang0404/slop-town/internal/view"
)

const player = "town/player"

func newVillage(scope simulation.Scope, seed int64, mods ...string) (*simulation.Coordinator, error) {
	setup := simulation.TownSetup{
		Town: simulation.TownVillage, Difficulty: simulation.Easy,
		Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
		Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, PlayerRoles: lexicon.PlayerRoles, PlayerReasons: lexicon.PlayerReasons, CastIdentity: lexicon.CastIdentity, Identities: lexicon.Identities,
	}
	if len(mods) > 0 {
		dirs, err := content.Resolve(mods)
		if err != nil {
			return nil, err
		}
		setup.Content, err = content.ComposeWithWords(dirs, lexicon.Pattern)
		if err != nil {
			return nil, err
		}
	}
	return setup.NewCoordinator(scope, seed)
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
	var turns sync.Mutex
	handler := view.Handler(&view.Coordinator{C: c, Player: player}, scope, &turns)
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: view.Local(host, handler)}
	fmt.Printf("Open http://%s to play. Press Ctrl+C to finish.\n", host)
	log.Fatal(server.Serve(ln))
}
