// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Everyday play (docs/printouts/README.md, 2 December 2026): the four things
// left open after playing the base game alone. From everydayVersion:
//   - Following. A walk to someone on the move goes on while the walker keeps
//     pace with them, not only while gaining (coordinator.go). The terminal
//     caps one walk, so someone keeping ahead can't lead you on all day.
//   - The prep bench is a thing in the bakery, seen and walked to, and
//     kneading works within reach of it, not only on its square.
//   - Greeting again. Someone you've introduced yourself to already knows
//     you: “Ruth Ali already knows you.” instead of a second introduction.
//   - Done errands. `tasks` remembers what you brought people, so a finished
//     errand isn't “Nobody has asked you for anything.” (DoneTasks).
const everydayVersion = 104

// Bench is a fixed work surface, such as the bakery's prep bench.
const Bench EntityKind = "bench"

// addPrepBench puts the prep bench where the baker works.
func (b *Bakery) addPrepBench(setup BakerySetup, clock *Timeline) error {
	if b.ContentVersion < everydayVersion {
		return nil
	}
	b.ensurePrepCell()
	id := url.PathEscape(b.WorldID) + "/prep-bench"
	if b.ContentVersion >= roomContentVersion && setup.RoomFixtures != nil && clock != nil {
		fixtures, err := setup.RoomFixtures("*workplace", func(role string) uint64 {
			return seededSample(clock.seed, role, 0)
		})
		if err != nil {
			return err
		}
		for _, fixture := range fixtures {
			if fixture.Placement != "prep" {
				return fmt.Errorf("unknown workplace fixture placement %q", fixture.Placement)
			}
			if err := b.placeRoomFixture(id, fixture, b.PrepCell); err != nil {
				return err
			}
		}
		return nil
	}
	b.Entities[id] = SpatialEntity{Name: "prep bench", Kind: Bench,
		Placement: Placement{Cell: b.PrepCell}, CloseDetail: "floury boards, worn smooth where the dough is kneaded"}
	return nil
}

// DoneTasks are the requests this character brought what was asked for, in
// their own words.
func (b *Bakery) DoneTasks(actor string) []string {
	if b.ContentVersion < everydayVersion {
		return nil
	}
	var done []string
	for _, q := range b.Quests {
		if q.DoneBy != actor {
			continue
		}
		want, _ := b.wantFor(q.Want)
		if q.isErrand() {
			done = append(done, "Brought "+b.theName(q.Giver)+" a "+want.Item+".")
			continue
		}
		done = append(done, "Brought "+b.theName(q.Giver)+" a "+want.Item+" for their "+b.Entities[q.Reward].Name+".")
	}
	return done
}
