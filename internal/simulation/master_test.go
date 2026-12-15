// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A town has one master, found only by seeing their morning forms. They
// teach whoever they know and like enough, out of work, once a day, and
// never past what they know; fighting grows by nothing else.
func TestMaster(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	master := b.Master
	officers := staffOf(b.station())
	if master == "" || slices.Contains(officers, master) || b.Entities[master].Fighting < 9 {
		t.Fatal("no master", master)
	}
	for id, e := range b.Entities {
		switch {
		case e.Kind != Actor:
		case id == master:
		case slices.Contains(officers, id):
			if e.Fighting < 5 || e.Fighting > 6 {
				t.Fatal("officer", id, e.Fighting)
			}
		case e.Fighting < 1 || e.Fighting > 2:
			t.Fatal("fighting", id, e.Fighting)
		}
	}
	turn := 0
	submit := func(action ActionKind, args ActionArgs) Result {
		turn++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("master-", turn), action, args))
	}
	// The morning forms, seen from beside the master in the street.
	seen := ""
	for range 4 * 60 {
		b = c.town
		m := b.Entities[master]
		if m.FormsDay > 0 && seen != "" {
			break
		}
		if !b.atHome(m.Placement.Cell) && b.businessAt(m.Placement.Cell) == nil {
			moveTo(b, player, Placement{Cell: m.Placement.Cell})
		}
		if r := submit(ActionWait, ActionArgs{}); strings.Contains(r.Message, "practised forms") {
			seen = r.Message
			if m := c.town.Entities[master]; m.BusyWith != ActionTrain || m.BusyUntil < c.clock.Tick()+lessonMinutes-3 {
				t.Fatal("the master doesn't keep at the forms", m.BusyWith, m.BusyUntil, c.clock.Tick())
			}
		}
	}
	b = c.town
	if b.Entities[master].FormsDay == 0 || seen == "" || !slices.ContainsFunc(b.Notebooks[player], func(n NotebookEntry) bool { return n.Action == SightForms && n.Subject == master }) {
		t.Fatal("no forms seen", b.Entities[master].FormsDay, seen)
	}
	// Told as words, not the action's name.
	forms := b.Notebooks[player][slices.IndexFunc(b.Notebooks[player], func(n NotebookEntry) bool { return n.Action == SightForms })]
	their := b.pronounPossessive(master)
	if told, want := b.sightingWordsBy(forms, player, "", false), "I saw "+b.theName(master)+" practise "+their+" forms."; told != want {
		t.Fatalf("forms told as %q, want %q", told, want)
	}
	if asked, want := b.sightingWords(forms, "", true), "You saw "+b.theName(master)+" practise "+their+" forms?"; asked != want {
		t.Fatalf("forms asked about as %q, want %q", asked, want)
	}
	// Practising alone teaches nothing.
	if r := submit(ActionTrain, ActionArgs{}); r.Status != "accepted" || c.town.Entities[player].Fighting != 1 || c.town.Entities[player].FightingPractice != 0 {
		t.Fatal("forms alone", r)
	}
	for range lessonMinutes {
		submit(ActionWait, ActionArgs{})
	}
	// Someone who isn't a teacher.
	other := ""
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != master && b.Entities[id].aware() {
			other = id
			break
		}
	}
	free := func() {
		for range 24 * 60 {
			b := c.town
			b.now = c.clock.Tick() // As a turn would see it.
			m := b.Entities[master]
			if m.aware() && !b.onShift(master) && b.businessAt(m.Placement.Cell) == nil && !(m.BusyWith != "" && m.BusyUntil >= b.now) &&
				c.town.Entities[player].BusyWith == "" {
				moveTo(b, player, Placement{Cell: m.Placement.Cell})
				return
			}
			submit(ActionWait, ActionArgs{})
		}
		m, me := c.town.Entities[master], c.town.Entities[player]
		t.Fatalf("the master is never free: aware %v shift %v at %+v busy %q until %d now %d; player busy %q until %d held %d", m.aware(), c.town.onShift(master), m.Placement.Cell, m.BusyWith, m.BusyUntil, c.town.now, me.BusyWith, me.BusyUntil, me.HeldUntil)
	}
	ask := func(want string) Result {
		t.Helper()
		free()
		r := submit(ActionTrain, ActionArgs{Target: master})
		if !strings.Contains(r.Message, want) {
			t.Fatal(want, "|", r.Status, r.Message)
		}
		return r
	}
	moveTo(c.town, player, Placement{Cell: c.town.Entities[other].Placement.Cell})
	c.town.Entities[other] = func(e SpatialEntity) SpatialEntity { e.Fighting = 1; return e }(c.town.Entities[other])
	if r := submit(ActionTrain, ActionArgs{Target: other}); !strings.Contains(r.Message, "wouldn't know where to start") {
		t.Fatal("not a teacher", r)
	}
	setFeeling := func(affection, trust int) {
		m := c.town.Entities[master]
		m.Affection, m.AffectionFade, m.Trust, m.TrustFade = nil, nil, nil, nil
		if affection != 0 {
			m.Affection, m.AffectionFade = map[string]int{player: affection}, map[string]int{player: c.town.affectionStep()}
		}
		if trust != 0 {
			m.Trust, m.TrustFade = map[string]int{player: trust}, map[string]int{player: c.town.trustStep()}
		}
		m.Warm = 5
		c.town.Entities[master] = m
	}
	setFeeling(0, 0) // A middling master wants a step of liking or trust.
	ask("don't know you well enough")
	if !c.town.recognizes(master, player) {
		free()
		if r := submit(ActionIntroduce, ActionArgs{Target: master}); r.Status != "accepted" {
			t.Fatal("introducing", r)
		}
	}
	setFeeling(2, -1)
	ask("Not you")
	setFeeling(2, 1)
	ask("shows you how to stand")
	if p := c.town.Entities[player]; p.FightingPractice != 1 || p.LessonDay == 0 {
		t.Fatal("no lesson counted", p.FightingPractice)
	}
	if m := c.town.Entities[master]; m.BusyWith != ActionTrain {
		t.Fatal("the master isn't busy with the lesson")
	}
	if p := c.town.Entities[player]; p.BusyWith != ActionTrain {
		t.Fatal("the pupil isn't busy with the lesson", p.BusyWith)
	}
	where := c.town.Entities[master].Placement
	for range 5 {
		submit(ActionWait, ActionArgs{})
		if m := c.town.Entities[master]; m.Placement != where {
			t.Fatal("the master walks off mid-lesson", m.Placement, where, m.BusyWith, m.BusyUntil, c.clock.Tick())
		}
	}
	for range lessonMinutes + 40 {
		submit(ActionWait, ActionArgs{})
	}
	setFeeling(2, 1)
	ask("Come back tomorrow")
	p := c.town.Entities[player]
	p.LessonDay = 0 // As if the next day.
	c.town.Entities[player] = p
	setFeeling(2, 1)
	ask("shows you how to stand")
	if p := c.town.Entities[player]; p.Fighting != 2 {
		t.Fatal("two lessons didn't raise fighting", p.Fighting, p.FightingPractice)
	}
	for range lessonMinutes + 40 {
		submit(ActionWait, ActionArgs{})
	}
	p = c.town.Entities[player]
	p.LessonDay, p.Fighting = 0, c.town.Entities[master].Fighting
	c.town.Entities[player] = p
	setFeeling(2, 1)
	ask("nothing more I can show you")
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
	}
}

// Fighting adds to blows only once it's above 2.
func TestFightingEdge(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	for level, want := range map[int][2]int{1: {0, 0}, 2: {0, 0}, 3: {1, 0}, 6: {2, 1}, 9: {3, 2}, 10: {3, 2}} {
		e := SpatialEntity{Fighting: level}
		if b.fightingEdge(e) != want[0] || b.fightingWeight(e) != want[1] {
			t.Fatal(level, b.fightingEdge(e), b.fightingWeight(e))
		}
	}
}

// How well a master must like or trust a pupil follows their nature.
func TestTeacherNature(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	for warm, want := range map[int]int{1: 2, 3: 2, 4: 1, 6: 1, 7: 0, 10: 0} {
		if got := b.likedEnoughFor(SpatialEntity{Warm: warm}); got != want {
			t.Fatal(warm, got)
		}
	}
}

// The journal tells a lesson in the player's own voice.
func TestLessonJournal(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	got := JournalRemembered(b, "Julia Murphy shows you how to stand, and how to put your weight behind a blow. You go over the same few moves together, again and again.")
	if got != "Julia Murphy showed me how to stand, and how to put my weight behind a blow. We went over the same few moves together, again and again." {
		t.Fatal(got)
	}
}
