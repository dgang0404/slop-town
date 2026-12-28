// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A mood moved by a ration, a drink too many or a flop on the stage keeps its
// fade in step, all the way through neutral: a save with the two apart
// doesn't load.
func TestAMovedMoodStillLoads(t *testing.T) {
	t.Parallel()
	b := townWith(t, 5, TownTown, 0, -1, nil).town
	id := b.TownsfolkID(1)
	e := b.Entities[id]
	for _, by := range []int{1, -1, -1, 2, 2, 2, 2, -1, -1, -1, -1, -1, -1, -1, -1} {
		b.moveMood(id, &e, by)
		if err := b.validMood(id, e); err != nil {
			t.Fatal(by, e.Mood, e.MoodFade, err)
		}
	}
	if e.Mood != -maxMood {
		t.Error("mood", e.Mood)
	}
	e.Mood = 1
	e.MoodFade = b.moodStepFor(id, 1)
	b.ateAtKitchen(Event{ActorID: id, Tick: b.now + 1, Payload: EventPayload{Body: "ration"}}, &e)
	if err := b.validMood(id, e); err != nil || e.Mood != 0 {
		t.Error("after a ration:", e.Mood, e.MoodFade, err)
	}
}
