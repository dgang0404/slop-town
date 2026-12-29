// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Talk of buildings (docs/plans/mods.md: a stalled build stays "in people's
// talk", and "townsfolk talk of the eyesore"; the owner, 24 December 2026). With
// the building pack, a thread (threads.go) is now and then about a house that's
// going up, or a building nobody looks after: a real one, by its real street and
// whoever's really building it.
const (
	threadGoingUp = "goingup"
	threadEyesore = "eyesore"

	buildingTalk = 10 // One thread in this many, while there's something to talk of.
)

// buildingThread is a thread about a building, and the words it keeps, or "".
func (b *Town) buildingThread(id, other, key string) (string, map[string]string) {
	if !b.builds() || b.Entities[other].NoBuildTalk || !b.chance("thread/building/"+key, 0, buildingTalk, 1) || !b.hasWordList("thread_"+threadGoingUp+"_open") {
		return "", nil
	}
	type subject struct {
		kind string
		keep map[string]string
	}
	var about []subject
	if b.Council != nil {
		for i := range b.Council.Builds {
			x := &b.Council.Builds[i]
			if x.Goes > 0 && !x.finished() && x.Asker != id && x.Asker != other && !b.Entities[x.Asker].Dead && b.knowsForTalk(id, x.Asker) {
				about = append(about, subject{threadGoingUp, map[string]string{"building_who": b.theName(x.Asker), "building_where": "on " + b.streetNameOn(x.Door)}})
			}
		}
	}
	for _, door := range b.frontDoors() {
		if b.unlookedAfter(door) && len(b.worstParts(door)) > 0 {
			if at, err := b.PositionOf(door); err == nil {
				about = append(about, subject{threadEyesore, map[string]string{"building_where": "on " + b.streetNameOn(at)}})
			}
		}
	}
	if len(about) == 0 {
		return "", nil
	}
	s := about[seededSample(b.Seed, "thread/building/which/"+key, 0)%uint64(len(about))]
	return s.kind, s.keep
}

// buildingNews is a sight of somebody building or pulling something down.
func buildingNews(a ActionKind) bool { return a == SightHouseUp || a == SightDown }

// Builds is whether there's building in this town, and so whether to offer hearing
// less of it.
func (b *Town) Builds() bool { return b.builds() }

// SetBuildTalk is a player's own choice (owner, 28 December 2026, by the question tool:
// "people don't bring it up with you"): off, nobody brings up what's going up or coming
// down. It shows on the map as ever, and they answer when they're asked.
func (b *Town) SetBuildTalk(id string, on bool) {
	e := b.Entities[id]
	e.NoBuildTalk = !on
	b.Entities[id] = e
}

// buildingThreadLists are its word lists.
func buildingThreadLists() []string {
	ids := []string{"words-building_who", "words-building_where"}
	for _, kind := range []string{threadGoingUp, threadEyesore} {
		for _, part := range threadParts {
			ids = append(ids, "words-thread_"+kind+"_"+part)
		}
	}
	return ids
}
