package simulation

import "testing"

// Someone watching is told the game in a sentence, with its score; someone
// playing or asked to play has it ball by ball; one only heard stays a noise.
func TestWatchedGame(t *testing.T) {
	t.Parallel()
	b := townOf(t, 4, TownVillage, 0, nil).town
	ana, ben, me := b.TownsfolkID(1), b.TownsfolkID(2), player
	g := &CricketMatch{Phase: "play", Sides: [2][]string{{ana}, {ben}}, Runs: [2]int{4, 5}}
	e := Event{Kind: "cricket_played", Payload: EventPayload{Cricket: g, Body: "A ball is bowled."}}
	names := capitalized(b.cardNames([]string{ana, ben}))
	if w, ok := b.watchedGame(me, e, e.Payload.Body); !ok || !w.Seen || w.Over || w.Brief != names+" are playing cricket." || w.Line != e.Payload.Body {
		t.Fatalf("%+v %v", w, ok)
	}
	if _, ok := b.watchedGame(ana, e, e.Payload.Body); ok {
		t.Fatal("a player's own game was shortened")
	}
	g.Phase = "over"
	if w, _ := b.watchedGame(me, e, e.Payload.Body); !w.Over || w.Brief != "A game of cricket ends with "+b.cardNames([]string{ben})+" ahead, five to four." {
		t.Fatalf("%+v", w)
	}
	if w, _ := b.watchedGame(me, e, "You hear a bat and a ball."); w.Seen || w.Over || w.Brief != w.Line {
		t.Fatalf("%+v", w)
	}
	g.Runs[0] = 0
	if w, _ := b.watchedGame(me, e, e.Payload.Body); w.Brief != "A game of cricket ends with "+b.cardNames([]string{ben})+" ahead, five to nought." {
		t.Fatalf("%+v", w)
	}
	g.Runs[0] = 5
	if w, _ := b.watchedGame(me, e, e.Payload.Body); w.Brief != "A game of cricket ends level, five each." {
		t.Fatalf("%+v", w)
	}
	g.Asked = me
	if _, ok := b.watchedGame(me, e, e.Payload.Body); ok {
		t.Fatal("an invitation was shortened")
	}
}
