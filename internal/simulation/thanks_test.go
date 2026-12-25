// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Told something today, you can thank the one who told you, once for each
// thing told, and being thanked pleases them.
func TestThankingSomeoneForNews(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	baker := workerID(t, b, 0)
	b.now = tickAt(1, 600)
	if got := b.thankLines(player, baker); len(got) != 0 {
		t.Fatalf("told nothing, Thank… offered %q", got[0].Words)
	}
	told := NotebookEntry{Tick: b.now - 5, SourceSequence: 900, Subject: baker, Action: ActionSpeak, Reported: 40}
	b.Notebooks = map[string][]NotebookEntry{player: {told}}
	got := b.thankLines(player, baker)
	if len(got) != 1 || got[0].Line.Source != told.SourceSequence || got[0].Words == "" {
		t.Fatalf("told news, Thank… offered %+v", got)
	}
	if act := b.actOf(got[0].Line); act.key != "thank" {
		t.Fatalf("the thanks sits under %q, not Thank…", act.label)
	}
	before := b.Entities[baker].Pleased
	view := Observation{ObserverID: baker, Scope: Scope{"town", "main"}}
	x := b.answer(player, view, got[0])
	if x.Reply == "" || x.Statement.Intent != thankIntent {
		t.Fatalf("thanked, they answered %q", x.Reply)
	}
	b.noteThanks(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: baker, Dialogue: x}})
	if b.Entities[baker].Pleased <= before {
		t.Fatal("being thanked didn't please them")
	}
	if again := b.thankLines(player, baker); len(again) != 0 {
		t.Fatalf("thanked once, Thank… still offered %q", again[0].Words)
	}
	b.now = tickAt(2, 600)
	if later := b.thankLines(player, baker); len(later) != 0 {
		t.Fatal("yesterday's news still offered a thanks")
	}
}
