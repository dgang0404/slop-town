// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The fast line-of-sight check gives exactly the answer the full scene does,
// for every character and every entity, turn after turn, across towns where
// people walk, hide, open doors, sit at tables and go home.
func TestSightMatchesTheScene(t *testing.T) {
	t.Parallel()
	checks := 0
	for _, setup := range []TownSetup{
		townCatalog(TownSetup{SecondTable: true, MinuteClock: true, Town: TownVillage}),
		townCatalog(TownSetup{SecondTable: true, MinuteClock: true, Town: TownVillage, Difficulty: SuperHard}),
		townCatalog(TownSetup{SecondTable: true, MinuteClock: true, Town: TownTown}),
	} {
		for seed := int64(1); seed <= 4; seed++ {
			c, err := setup.NewCoordinator(Scope{"town", "main"}, seed)
			if err != nil {
				t.Fatal(err)
			}
			moves := []ActionKind{ActionGoInto, ActionGoHome, ActionWait, ActionGoOut, ActionGoInto}
			for turn := 0; turn < 60; turn++ {
				b := c.town
				for observer, o := range b.Entities {
					if o.Kind != Actor {
						continue
					}
					view, viewErr := b.Observe(c.scope, observer)
					fast, fastErr := b.sightOf(c.scope, observer)
					if (viewErr == nil) != (fastErr == nil) {
						t.Fatal(setup, seed, turn, observer, viewErr, fastErr)
					}
					if viewErr != nil {
						continue
					}
					for id := range b.Entities {
						if view.hasTarget(id) != fast.hasTarget(id) {
							t.Fatalf("%+v seed %d turn %d: %s sees %s: scene %v, fast %v", setup, seed, turn, observer, id, view.hasTarget(id), fast.hasTarget(id))
						}
						checks++
					}
				}
				action := moves[(turn/6)%len(moves)]
				args := ActionArgs{}
				if action == ActionGoInto {
					args.Target = b.InteriorID
					if turn%12 >= 6 {
						args.Target = b.StreetID
					}
				}
				c.Submit("town/player", spatialProposal(c, fmt.Sprint("t", turn), action, args))
			}
		}
	}
	if checks < 10000 {
		t.Fatal("too few checks", checks)
	}
}
