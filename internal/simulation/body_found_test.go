// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The body is found by whoever comes across it, at no fixed hour, and the
// town hears the next morning who that was.
func TestWhoeverComesAcrossTheBody(t *testing.T) {
	t.Parallel()
	hours, finders := map[int64]bool{}, 0
	for seed := range int64(8) {
		c := mysteryTown(t, seed)
		awayFromIt(c)
		news := ""
		for minute := 0; !c.town.Mystery.Found && (minute < 4*minutesPerDay || c.town.Mystery.Done && minute < 6*minutesPerDay); minute++ { // A late one is still found.
			r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(seed, minute, r)
			}
			news = r.Message
		}
		b := c.town
		m := b.Mystery
		if !m.Done {
			continue
		}
		if !m.Found || townDay(m.FoundTick) != townDay(m.CrimeTick)+1 || b.ClockMinute(m.FoundTick) < wordEarliest {
			t.Fatal(seed, "the town heard at the wrong time", m)
		}
		hours[b.ClockMinute(m.FoundTick)] = true
		if !strings.Contains(news, b.finderLine(player)) {
			t.Fatal(seed, news)
		}
		if id := m.FoundBy; id != "" {
			finders++
			if id == m.Culprit || b.isChild(id) || !slices.ContainsFunc(b.Notebooks[id], func(n NotebookEntry) bool { return n.Action == SightBody && n.Subject == m.Victim }) {
				t.Fatal(seed, "the finder", id)
			}
			beats, err := c.StoryBeats(id)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind == BeatFoundDead }) || slices.ContainsFunc(beats, func(x Beat) bool { return x.Kind == BeatDeath }) {
				t.Fatal(seed, "finding them wasn't a moment of the finder's story")
			}
		}
		if !restores(t, b, c) {
			t.Fatal(seed, b.Validate())
		}
	}
	if len(hours) < 3 || finders == 0 {
		t.Fatal("always the same way", hours, finders)
	}
}

// The player finds the body by coming close, and the culprit keeps quiet.
func TestThePlayerCanFindTheBody(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	for seed := int64(1); seed <= 6 && (c == nil || !c.town.Mystery.Done); seed++ { // The first town where it comes off.
		c = mysteryTown(t, seed)
		awayFromIt(c)
		for minute := 0; minute < 3*minutesPerDay && !c.town.Mystery.Done; minute++ {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
		}
	}
	b := c.town
	m := b.Mystery
	if !m.Done || m.Found {
		t.Fatal(m)
	}
	withMystery(b, func(m *Mystery) { m.FoundBy, m.SeenTick = "", 0 })
	for _, id := range b.sortedActors() { // Nobody else is about.
		if id != m.Victim && id != player {
			withTraits(b, id, func(e *SpatialEntity) { e.Asleep = true })
		}
	}
	withTraits(b, m.Culprit, func(e *SpatialEntity) { e.Asleep = false })
	moveTo(b, m.Culprit, Placement{Cell: b.Entities[m.Victim].Placement.Cell})
	if who := b.comesAcross(m.Victim); who != "" {
		t.Fatal("found by", who)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Asleep, e.HiddenBehind = false, "" })
	moveTo(b, player, Placement{Cell: b.Entities[m.Victim].Placement.Cell})
	if who := b.comesAcross(m.Victim); who != player {
		t.Fatal("the player walked past", who)
	}
	r := c.Submit(player, spatialProposal(c, "look", ActionWait, ActionArgs{}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "quite still") || c.town.Mystery.FoundBy != player || c.town.Mystery.Found {
		t.Fatal(r.Message, c.town.Mystery)
	}
}

func TestBrokenFindingsAreRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Mystery){
		"nobody, but when": func(m *Mystery) { m.SeenTick = 5 },
		"before the deed":  func(m *Mystery) { m.FoundBy, m.SeenTick = player, 5 },
	} {
		b := mysteryTown(t, 42).town
		withMystery(b, breakIt)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Mourners speak while they wait, and afterwards the grave is visited on an
// outing.
func TestGravesideAndVisits(t *testing.T) {
	t.Parallel()
	spoke, visited := false, false
	for seed := int64(0); seed < 6 && !(spoke && visited); seed++ {
		c := mysteryTown(t, seed)
		awayFromIt(c)
		for minute := 0; minute < 16*minutesPerDay && !(spoke && visited); minute++ {
			r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(seed, minute, r)
			}
			b, m := c.town, c.town.Mystery
			tick := c.clock.Tick()
			if m.Buried != 0 && tick > m.Buried+8*minutesPerDay {
				break
			}
			if g := b.graveyard(); g != nil && m.Buried != 0 && townDay(tick) > townDay(m.Buried) {
				for _, id := range b.sortedActors() {
					e := b.Entities[id]
					visited = visited || e.Outing == g.FloorID && inReach(e.Placement.Cell, b.Entities[b.graveID()].Placement.Cell)
				}
			}
			if m.Buried == tick {
				for _, e := range c.kept() {
					if x := e.Payload.Dialogue; e.Kind == "actors_conversed" && x.Statement.Intent == gravesideIntent {
						if e.Tick < m.FuneralTick || x.Words == "" || e.Payload.Target != player && x.Reply == "" {
							t.Fatal(seed, e)
						}
						spoke = true
					}
				}
			}
		}
		if !restores(t, c.town, c) {
			t.Fatal(seed, c.town.Validate())
		}
	}
	if !spoke || !visited {
		t.Fatal("spoken at the graveside:", spoke, "visited:", visited)
	}
}

// The player, at the funeral, can say something too, and only there.
func TestThePlayerSpeaksAtTheGraveside(t *testing.T) {
	t.Parallel()
	b := mysteryTown(t, 0).town
	g := b.graveyard()
	if g == nil {
		t.Fatal("no graveyard")
	}
	other := g.Worker // Always there.
	b.now = tickAt(3, 11*60)
	withMystery(b, func(m *Mystery) { m.Done, m.CrimeTick, m.FuneralTick = true, tickAt(1, 22*60), b.now })
	for _, id := range []string{player, other} {
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false })
	}
	moveTo(b, other, Placement{Cell: g.Entry})
	if _, words := b.gravesideLine(player, other); words != "" {
		t.Fatal("said from elsewhere:", words)
	}
	moveTo(b, player, Placement{Cell: g.Entry})
	if _, words := b.gravesideLine(player, other); words == "" || b.gravesideReply(other, player) == "" {
		t.Fatal("nothing to say at the graveside")
	}
	withMystery(b, func(m *Mystery) { m.Buried = b.now })
	if _, words := b.gravesideLine(player, other); words != "" {
		t.Fatal("still at the funeral:", words)
	}
}

func TestGravesideLinesFitTheMourner(t *testing.T) {
	t.Parallel()
	b := mysteryTown(t, 42).town
	for _, key := range gravesidePhraseIDs {
		s := b.lineAt(key, "", map[string]string{"name": "Robin"}, wordMoment{person: player, tick: b.now})
		if s == "" || strings.Contains(s, "{") {
			t.Error(key, s)
		}
		t.Log(key, s)
	}
}
