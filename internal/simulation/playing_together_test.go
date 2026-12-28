// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func duets() []Song {
	all := someSongs(40)
	for i := range 20 {
		all = append(all, Song{ID: fmt.Sprint("duet-", i), Title: fmt.Sprint("Duet ", i), Composer: "Nobody", Minutes: int64(2 + i%4), Parts: "violin flute|piano|violin cello", Hard: 1 + i%3})
	}
	return all
}

func townWithDuets(t *testing.T) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{Songs: duets(), Self: &Self{Instrument: "violin"}}).NewCoordinator(Scope{"town", "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPartsAreShared(t *testing.T) {
	s := Song{Parts: "violin flute|piano|violin cello"}
	for _, c := range []struct {
		on   string
		want []int
	}{{"violin flute", []int{2, 0}}, {"violin cello", []int{0, 2}}, {"violin violin", []int{0, 2}}, {"piano piano", nil}, {"trumpet violin", nil}, {"piano violin cello", []int{1, 0, 2}}} {
		if got := s.share(strings.Fields(c.on)); !slices.Equal(got, c.want) {
			t.Error(c.on, got, "want", c.want)
		}
	}
}

// Somebody asked says yes or no, is ready for a while, and plays their part when it
// begins: heard as one piece, a little thin for the part nobody has.
func TestPlayingTogether(t *testing.T) {
	t.Parallel()
	c := townWithDuets(t)
	b := c.town
	atHomeAwake(t, c)
	var duet Song
	for _, s := range b.Entities[player].Sheets {
		if s.Parts != "" {
			duet = s.Song
		}
	}
	if duet.ID == "" {
		t.Fatal("no piece in parts to start with", b.Entities[player].Sheets)
	}
	b.now = tickAt(1, 19*60)
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = b.Entities[instrumentID(player)].Placement })
	if _, failure := b.planPiece(player, b.Entities[player], duet.ID); failure == nil {
		t.Fatal("played a duet alone")
	}
	var friend string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && !b.onShift(id) && !b.workSoon(id, b.now) {
			friend = id
			break
		}
	}
	withTraits(b, friend, func(e *SpatialEntity) {
		e.Asleep, e.BusyWith, e.BusyUntil, e.Placement = false, "", 0, b.Entities[player].Placement
	})
	view := Observation{ObserverID: player, Targets: []ObservedTarget{{Ref: friend, Name: "them"}}}
	if _, failure := b.planAskPlay(view, b.Entities[player], friend, duet.ID); failure == nil {
		t.Fatal("asked somebody with nothing to play")
	}
	b.Entities["friend/instrument"] = SpatialEntity{Name: "cello", Kind: Item, Portable: true, Placement: Placement{HolderID: friend}}
	yes, no := 0, 0
	from := b.now
	for at := range int64(200) {
		b.now = from + at%60
		effect, failure := b.planAskPlay(view, b.Entities[player], friend, duet.Title)
		if failure != nil {
			t.Fatal(failure)
		}
		if strings.ContainsAny(effect.message, "{}") {
			t.Fatal(effect.message)
		}
		if effect.payload.Verdict == "yes" {
			yes++
		} else {
			no++
		}
	}
	t.Log("yes", yes, "no", no)
	b.now = from
	b.answeredToPlay(Event{Kind: askedToPlay, ActorID: player, Tick: b.now, Payload: EventPayload{Target: friend, Body: duet.ID, Verdict: "no"}})
	if b.canAskToPlay(player, friend, duet) {
		t.Fatal("asked again at once")
	}
	b.answeredToPlay(Event{Kind: askedToPlay, ActorID: player, Tick: b.now, Payload: EventPayload{Target: friend, Body: duet.ID, Verdict: "yes"}})
	if e := b.Entities[friend]; e.PausedUntil <= b.now+20 || e.PlayWith.Song != duet.ID {
		t.Fatal(e.PausedUntil, e.PlayWith)
	}
	effect, failure := b.planPiece(player, b.Entities[player], duet.ID)
	if failure != nil {
		t.Fatal(failure)
	}
	t.Log(effect.message)
	if !strings.Contains(effect.message, "on the cello") || strings.ContainsAny(effect.message, "{}") {
		t.Fatal(effect.message)
	}
	b.Entities[player] = effect.entity
	b.joinedIn(Event{Kind: piecePlayed, ActorID: player, Tick: b.now})
	theirs := b.Entities[friend].Playing
	if theirs == nil || theirs.Lead != player || theirs.Part != 2 || b.Entities[player].Playing.Part != 0 {
		t.Fatal(theirs, b.Entities[player].Playing)
	}
	heard := b.musicNear(player, b.now)
	i := slices.IndexFunc(heard, func(h HeardSong) bool { return h.ID == duet.ID })
	if i < 0 || !heard[i].Yours || strings.Count(heard[i].Hands, "~") != 1 || !strings.HasPrefix(heard[i].Hands, "0.violin.") || heard[i].Slips < thinPart ||
		slices.ContainsFunc(heard[i+1:], func(h HeardSong) bool { return h.ID == duet.ID }) {
		t.Fatalf("%+v", heard)
	}
	for id, e := range map[string]SpatialEntity{player: b.Entities[player], friend: b.Entities[friend]} {
		if err := b.validPlayWith(id, e); err != nil {
			t.Fatal(err)
		}
	}
	// Somebody by them with something for the part nobody has comes in by themselves.
	if err := joinsBySelf(t, b, duet, friend); err != nil {
		t.Fatal(err)
	}
	// Whoever leads leaves off, and it's over for them both.
	me := b.Entities[player]
	me.BusyWith, me.BusyUntil = "", 0
	b.Entities[player] = me
	b.playedOut(friend, b.now+1)
	if b.Entities[friend].BusyWith == ActionPlayPiece {
		t.Fatal("still playing by themselves")
	}
}

// Townsfolk ask each other, by the same rules, and what's in the case is shared out.
func TestTownsfolkPlayTogether(t *testing.T) {
	t.Parallel()
	c := townWithDuets(t)
	b := c.town
	b.now = tickAt(1, 18*60+30)
	var pair []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && b.homeOf(id) != nil && len(pair) < 2 {
			pair = append(pair, id)
		}
	}
	h := b.homeOf(pair[0])
	for i, id := range pair {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.BusyWith, e.BusyUntil, e.Placement = false, "", 0, Placement{Cell: h.Entry}
			e.Affection = map[string]int{pair[1-i]: maxAffection}
			e.Sheets = nil
		})
		b.Entities["duo/"+id] = SpatialEntity{Name: []string{"violin", "cello"}[i], Kind: Item, Portable: true, Placement: Placement{HolderID: id}}
	}
	withTraits(b, pair[0], func(e *SpatialEntity) { e.Sheets = []Sheet{{Song: duets()[40]}} })
	scope := Scope{"town", "main"}
	for try := range int64(60) {
		b.now++
		effect, ok := b.asksToPlay(scope, pair[0], b.now)
		if !ok || effect.payload.Target != pair[1] {
			continue
		}
		event := Event{Kind: effect.kind, ActorID: pair[0], Tick: b.now, Payload: effect.payload}
		b.answeredToPlay(event)
		if effect.payload.Verdict != "yes" {
			withTraits(b, pair[1], func(e *SpatialEntity) { e.PlayWith = nil })
			continue
		}
		b.now++
		effect = b.togetherTurn(scope, pair[0], b.now, spatialEffect{})
		if effect.kind != piecePlayed || len(effect.entity.Playing.With) != 1 {
			t.Fatal("didn't begin", try, effect.kind, effect.message)
		}
		p := *effect.entity.Playing
		p.Taken = 5
		e, was := effect.entity, b.Entities[pair[1]].Money
		if each := b.shareTakings(&p, &e); each != 2 || b.Entities[pair[1]].Money != was+2 || e.Money != effect.entity.Money-2 {
			t.Fatal(each)
		}
		return
	}
	t.Fatal("never played")
}

func joinsBySelf(t *testing.T, b *Town, duet Song, friend string) error {
	t.Helper()
	var third string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && id != friend && !b.onShift(id) && !b.workSoon(id, b.now+1) {
			third = id
			break
		}
	}
	if third == "" {
		return fmt.Errorf("nobody free")
	}
	withTraits(b, third, func(e *SpatialEntity) {
		e.Asleep, e.BusyWith, e.BusyUntil, e.Placement = false, "", 0, b.Entities[player].Placement
	})
	b.Entities["third/instrument"] = SpatialEntity{Name: "piano", Kind: Item, Portable: true, Placement: Placement{HolderID: third}}
	if !b.canJoinIn(third, player) || b.canJoinIn(third, friend) {
		return fmt.Errorf("can they join in? %v %v", b.canJoinIn(third, player), b.canJoinIn(third, friend))
	}
	effect, failure := b.planJoinIn(Observation{ObserverID: third}, b.Entities[third], player)
	if failure != nil {
		return fmt.Errorf("%v", failure)
	}
	t.Log(effect.message)
	saved, me, them := b.now, b.Entities[player], b.Entities[third]
	joined := 0
	for tick := saved + 1; tick < saved+300; tick++ {
		lead := *me.Playing
		lead.From, lead.Until = tick-1, tick+3
		e := me
		e.Playing, e.BusyUntil = &lead, tick+2
		b.Entities[player], b.Entities[third] = e, them
		b.joinsIn(player, tick)
		if p := b.Entities[player].Playing; len(p.With) > len(me.Playing.With) {
			joined++
			if mine := b.Entities[third].Playing; mine == nil || mine.Part != 1 || mine.Lead != player || p.Rough > 100 {
				return fmt.Errorf("%+v", mine)
			}
			if b.canJoinIn(third, player) {
				return fmt.Errorf("joined twice")
			}
		}
	}
	t.Log("joined in", joined, "of 299")
	b.Entities[player], b.Entities[third], b.now = me, them, saved
	if joined == 0 || joined > 200 {
		return fmt.Errorf("joined in %d times of 299", joined)
	}
	return nil
}
