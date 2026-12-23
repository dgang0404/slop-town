// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A warning about someone the speaker distrusts sits under Warn; taken, the
// listener trusts that person less and keeps it in mind; on a later day,
// beside the one who warned them, a townsperson whose trust has fallen since
// says they were right, and trusts them more; risen, says they were wrong.
func TestWarningsComeBack(t *testing.T) {
	t.Parallel()
	for _, right := range []bool{true, false} {
		c := villageAt(t, Easy, 42)
		b := c.town
		var others []string
		for _, id := range b.Residents() {
			if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
				others = append(others, id)
			}
		}
		if len(others) < 2 {
			t.Skip("too few townsfolk the player knows")
		}
		listener, kai := others[0], others[1]
		street := b.Entities[player].Placement
		street.Cell = b.workplaceDoorstep()
		p := b.Entities[player]
		p.Placement, p.Trust = street, map[string]int{kai: -3}
		b.Entities[player] = p
		l := b.Entities[listener]
		l.Placement, l.Asleep, l.HeldUntil, l.PausedUntil, l.BusyUntil, l.Trust = street, false, 0, 0, 0, map[string]int{player: 4, kai: 5}
		b.Entities[listener] = l
		lines := b.warnLines(player, listener)
		if len(lines) == 0 || b.actOf(lines[0].Line).key != "warn" || lines[0].About != kai || !strings.Contains(lines[0].Words, b.Entities[kai].Name) {
			t.Fatalf("%+v", lines)
		}
		b.now = 20 * 60
		b.noteWarning(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: listener,
			Dialogue: Exchange{Statement: lines[0].Line, Delivery: "taken"}}})
		w := b.Entities[listener].Warnings
		if len(w) != 1 || w[0].By != player || b.Entities[listener].Trust[kai] != 4 {
			t.Fatalf("%+v trust %d", w, b.Entities[listener].Trust[kai])
		}
		l = b.Entities[listener]
		if right {
			l.Trust[kai] = 1
		} else {
			l.Trust[kai] = 7
		}
		b.Entities[listener] = l
		trustBefore := b.Entities[listener].Trust[player]
		if back := b.warnBackTurn(listener, b.now+60, spatialEffect{}); back.kind != "" {
			t.Fatal("came back the same day")
		}
		b.now += 24 * 60
		back := b.warnBackTurn(listener, b.now, spatialEffect{})
		if back.payload.Target != player || !strings.Contains(back.payload.Dialogue.Words, b.Entities[kai].Name) {
			t.Fatalf("%+v", back.payload)
		}
		after := b.Entities[listener].Trust[player]
		if right && after <= trustBefore || !right && after >= trustBefore {
			t.Fatalf("right %v: trust in the one who warned %d → %d", right, trustBefore, after)
		}
		b.noteWarning(Event{Kind: "actors_conversed", ActorID: listener, Payload: back.payload})
		if len(b.Entities[listener].Warnings) != 0 {
			t.Fatal("said, still kept")
		}
	}
}
