// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Sleep quality comes from the day: a good day sleeps 4 or 5, a bad one 1
// or 2, an even one 2 to 4, and a 5 or a 1 only after a good or bad day.
func TestSleepQualityFromTheDay(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	id := b.TownsfolkID(1)
	base := b.Entities[id]
	base.WokeAt, base.Mood, base.Fatigue, base.Hurt, base.WrongAt = 100, 0, 0, 0, 0
	night := tickAt(1, 22*60)
	seen := map[string]map[int]bool{}
	try := func(name string, e SpatialEntity, tick int64) int {
		b.Entities[id] = e
		q := b.sleepQuality(id, e, tick)
		if seen[name] == nil {
			seen[name] = map[int]bool{}
		}
		seen[name][q] = true
		return q
	}
	for n := range int64(60) {
		good := base
		good.AteBy, good.StrengthTick, good.CharmTick, good.Mood = 200, 300, 400, maxMood
		if q := try("good", good, night+n); q < 4 {
			t.Fatal("a good day slept", q)
		}
		bad := base
		bad.Hungry, bad.Fatigue, bad.Hurt, bad.HurtTick = true, fatigueLimit, 1, 300
		if q := try("bad", bad, tickAt(2, 2*60)+n); q > 2 { // Hungry, tired out, hurt, and to bed at two.
			t.Fatal("a bad day slept", q)
		}
		even := base
		even.AteBy, even.Fatigue = 200, fatigueLimit // Fed, but tired out.
		if q := try("even", even, night+n); q < 2 || q > 4 {
			t.Fatal("an even day slept", q)
		}
	}
	if !seen["good"][5] || !seen["bad"][1] || !seen["even"][2] || !seen["even"][4] {
		t.Fatal("the seed never moves it", seen)
	}
	// Guilt varies by person.
	wrong := base
	wrong.WrongAt = 300
	careful := wrong
	careful.Careful, careful.Nerves, careful.Warm = 10, 5, 5
	b.Entities[id] = careful
	if b.guilt(id, careful, careful.WokeAt) != 2 {
		t.Fatal("a careful person sleeps fine after doing wrong")
	}
	callous := wrong
	callous.Careful, callous.Nerves, callous.Warm = 1, 5, 1
	b.Entities[id] = callous
	if b.guilt(id, callous, callous.WokeAt) != 0 || b.guilt(id, base, base.WokeAt) != 0 {
		t.Fatal("guilt without a wrong, or for a callous person")
	}
	// Waking: a 1 brings on the irritable ailment and a lower mood, a better night puts it right, and a 5 lifts the mood.
	e := base
	e.SleepQuality = 1
	b.sleptOff(id, &e)
	if !e.Irritable || e.Mood != -1 {
		t.Fatal("a sleepless night", e.Irritable, e.Mood)
	}
	e.SleepQuality = 3
	b.sleptOff(id, &e)
	if e.Irritable {
		t.Fatal("still irritable after a fair night")
	}
	e.Mood, e.SleepQuality = 0, 5
	b.sleptOff(id, &e)
	if e.Mood != 1 {
		t.Fatal("a 5 gives no boost", e.Mood)
	}
	e.SleepQuality = 1 // Back to even: the mood's fade stops with it.
	b.sleptOff(id, &e)
	if b.Entities[id] = e; e.Mood != 0 || b.validMood(id, e) != nil {
		t.Fatal("mood after a sleepless night", e.Mood, e.MoodFade)
	}
	b.Entities[id] = base
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// The player and the townsfolk sleep by the same rules, and the player feels it.
func TestEveryoneSleepsWellOrBadly(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	for minute := range minutesPerDay { // A day and a night, without eating.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("s-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	b := c.town
	slept := map[int]int{}
	for n := 1; n <= b.townsfolkCount(); n++ {
		slept[b.Entities[b.TownsfolkID(n)].SleepQuality]++
	}
	if slept[0] > b.townsfolkCount()/4 || len(slept) < 2 {
		t.Fatal("townsfolk nights", slept)
	}
	moveTo(b, player, Placement{Cell: b.Entities[b.Home.Owner].Placement.Cell})
	me := b.Entities[player]
	b.lieDown(player, &me, c.clock.Tick())
	if me.SleepQuality < 1 || me.SleepQuality > 3 {
		t.Fatal("a day awake without food slept", me.SleepQuality) // Hungry, so never a good day.
	}
	words := b.wakeWords(me)
	if !strings.HasPrefix(words, "You wake up") {
		t.Fatal(words)
	}
	me.Irritable = true
	b.Entities[player] = me
	view, err := b.Observe(c.scope, player)
	if err != nil || !strings.Contains(view.Text, "You're irritable.") {
		t.Fatal("irritable isn't felt:", view.Text, err)
	}
}
