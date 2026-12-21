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
}

// Finding out a rumor was made up irritates whoever asked, unless they're easygoing.
func TestALieFoundOutIrritates(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	withTraits(b, player, func(e *SpatialEntity) { e.Careful, e.Warm = traitMiddle, traitMiddle })
	rumor := NotebookEntry{Tick: 1, SourceSequence: 1 << 40, Subject: clerk, Action: ActionSpeak, Witness: guest, About: b.TownsfolkID(1)}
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
		c := mysteryTown(t, seed)
		awayFromIt(c)
		// How low each person fell once it was known, or from the moment
		// someone came across them: the one who finds them feels it then. By
		// nine they may have had something else to cheer them.
		lowest := map[string]int{}
		found := playUntil(t, c, nil, func() bool {
			if c.town.Mystery.FoundBy == "" {
				return false
			}
			for _, id := range c.town.Residents() {
				lowest[id] = min(lowest[id], c.town.Entities[id].Mood)
			}
			return c.town.Mystery.Found && c.town.ClockMinute(c.clock.Tick()) >= 9*60
		})
		b := c.town
		if !found || len(b.homeOf(b.Mystery.Victim).household()) < 2 {
			continue
		}
		m := b.Mystery
		for _, id := range b.homeOf(m.Victim).household() {
			if id != m.Victim && lowest[id] > -1 {
				t.Fatal(seed, "someone who lived with them hardly felt it", lowest[id])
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
			case b.likes(r.who, m.Victim) && want < 1:
				t.Fatal(seed, "no reaction to a liked person", r)
			case want < 0 || want > 2*maxMood:
				t.Fatal(seed, "outside the mood scale", r)
			}
			want = max(want-p.Loss.level(hardened), 0) // They've heard of this death already (hardened.go).
			if r.feeling != feelLow || r.steps != want || r.who == m.Victim || p.Loss.Strength == 0 {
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
