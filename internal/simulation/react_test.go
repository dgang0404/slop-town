// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Someone given what they asked for is pleased; a plain gift isn't a reaction.
func TestBeingHelpedPleases(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	if rs := b.reactionsTo(Event{Kind: "item_given", ActorID: player, Payload: EventPayload{HolderID: guest}}); len(rs) != 0 {
		t.Fatal("a gift nobody asked for pleased someone", rs)
	}
	rs := b.reactionsTo(Event{Kind: "item_given", ActorID: player, Payload: EventPayload{HolderID: guest, Errand: "an-errand"}})
	if len(rs) != 1 || rs[0] != (reaction{who: guest, feeling: feelPleased, steps: 1, about: player, kind: memoryHelp}) {
		t.Fatal(rs)
	}
	if felt := b.react(rs[0]); felt != FeltPleased || b.Entities[guest].Pleased != 1 {
		t.Fatal(felt, b.Entities[guest].Pleased)
	}
	if old := feelingsTown(t, 42).town; len(old.reactionsTo(Event{Kind: "item_given", Payload: EventPayload{HolderID: guest, Errand: "x"}})) != 0 {
		t.Fatal("an older town reacted")
	}
}

// Finding out a rumor was made up irritates whoever asked, unless they're easygoing.
func TestALieFoundOutIrritates(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	withTraits(b, player, func(e *SpatialEntity) { e.Careful, e.Warm = traitMiddle, traitMiddle })
	rumor := NotebookEntry{Tick: 1, SourceSequence: 1 << 40, Subject: clerk, Action: ActionSpeak, Witness: guest, About: "town/porter"}
	b.Notebooks = map[string][]NotebookEntry{player: {rumor}}
	asked := Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: guest,
		Dialogue: Exchange{Statement: SpeechLine{Intent: "ask_witness", Source: rumor.SourceSequence}}}}
	rs := b.reactionsTo(asked)
	if len(rs) != 1 || rs[0].feeling != feelIrritated || rs[0].who != player {
		t.Fatal(rs)
	}
	b.react(rs[0])
	if rs[0].steps < 1 || b.Entities[player].Irritated != rs[0].steps {
		t.Fatal("not irritated", rs[0].steps)
	}
	confirmed := asked
	confirmed.Payload.Dialogue.ReplySource = 7
	if len(b.reactionsTo(confirmed)) != 0 {
		t.Fatal("a rumor that checked out irritated them")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Careful = 2 })
	if len(b.reactionsTo(asked)) != 0 {
		t.Fatal("an easygoing person minded")
	}
}

// When a death is found, the town feels it, each person by their own fall
// (death_hits.go): whoever lived with them most, someone who liked them
// less, someone calm and indifferent not at all.
func TestBadNews(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		b := c.town
		if !found || len(b.homeOf(b.Mystery.Victim).household()) < 2 {
			continue
		}
		m := b.Mystery
		for _, id := range b.homeOf(m.Victim).household() {
			if id != m.Victim && b.Entities[id].Mood > -1 {
				t.Fatal(seed, "someone who lived with them hardly felt it", b.Entities[id].Mood)
			}
		}
		event := Event{Kind: "body_found", ActorID: m.Victim}
		for _, r := range b.reactionsTo(event) {
			p := b.Entities[r.who]
			atHome := b.homeOf(m.Victim).livesIn(r.who)
			want := b.deathSteps(r.who, m.Victim, atHome)
			switch {
			case atHome && want < 1:
				t.Fatal(seed, "someone at home with the dead isn't moved", r)
			case !atHome && b.likes(r.who, m.Victim) && (want < 1 || want > 3):
				t.Fatal(seed, "someone who liked them", r)
			case !atHome && !b.likes(r.who, m.Victim) && p.Nerves > 0 && p.Nerves <= calmLevel && want != 0:
				t.Fatal(seed, "someone calm and indifferent was moved", r)
			}
			want = max(want-p.Hardened, 0) // They've heard of this death already (hardened.go).
			if r.feeling != feelLow || r.steps != want || r.who == m.Victim || p.Hardened != 1 {
				t.Fatal(seed, r)
			}
		}
		if !restores(t, b, c) {
			t.Fatal(b.Validate())
		}
		return
	}
	t.Fatal("no victim lived with anyone in 12 towns")
}
