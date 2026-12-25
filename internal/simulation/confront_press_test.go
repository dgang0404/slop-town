// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A lie confronted and insisted on can be pressed once more that day, in
// words that stand up for whoever it was about, and the teller comes round
// or holds to it (owner, 25 December 2026: round 3's disagreement went off
// the subject after one exchange).
func TestAnInsistedLieIsPressedOnce(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	b := fullFeelingsTown(t, 42).town
	baker := workerID(t, b, 0)
	b.now = 100
	b.Notebooks = map[string][]NotebookEntry{player: {
		{Tick: 5, SourceSequence: 50, Subject: guest, Action: ActionSpeak, Witness: baker, About: clerk},
		{Tick: 6, SourceSequence: 60, Subject: baker, Action: ActionSpeak, Denied: true, Checked: 50},
		{Tick: 90, SourceSequence: 70, Subject: guest, Action: ActionSpeak, Confronted: 50, Response: insisted},
	}}
	var press DialogueChoice
	for _, ch := range b.confrontLines(player, guest) {
		if ch.Line.Tone == pressTone {
			press = ch
		}
	}
	if press.Words == "" || !strings.Contains(press.Words, b.theName(clerk)) {
		t.Fatalf("the lie about the clerk can't be pressed: %q", press.Words)
	}
	x, ok := b.confrontExchange(player, guest, 50, true)
	if !ok || x.Response != pressedGave && x.Response != pressedHeld || x.Reply == "" {
		t.Fatalf("pressing got %+v", x)
	}
	b.recordConfront(Event{Kind: "actors_conversed", Tick: 100, Sequence: 80, ActorID: player, Payload: EventPayload{Target: guest, Dialogue: x}})
	if len(b.pressable(player, guest)) != 0 {
		t.Fatal("the same lie could be pressed twice")
	}
	if err := b.validateNotebooks(100); err != nil {
		t.Fatal(err)
	}
	b.Notebooks[player] = b.Notebooks[player][:3]
	b.now = 100 + minutesPerDay
	if len(b.pressable(player, guest)) != 0 {
		t.Fatal("a lie insisted on yesterday could still be pressed")
	}
}
