// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestMentorSixSkillCap(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		for _, key := range []string{"carrying", "euchre", "football", "chess", "new-trade"} {
			cap := b.skillOf(id, key) + 1
			for range 3 {
				b.practiseSkill(id, key, 5, cap, true)
			}
			if b.skillOf(id, key) != cap {
				t.Fatal(id, key)
			}
		}
	}
	if len(b.Rules.Skills) == 0 || !restores(t, b, c) {
		t.Fatal("skills")
	}
}

func TestMentorSixExplanations(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	teacher, pupil := b.TownsfolkID(1), b.playerID()
	b.Guide = teacher
	e := b.Entities[teacher]
	e.Asleep = false
	e.WakeAt = 0
	e.CardsSkill = 1
	e.BusyWith = ""
	e.BusyUntil = 0
	b.Entities[teacher] = e
	for k, s := range b.Rules.Skills {
		for _, step := range s.Steps {
			if b.Phrases[step.Line] == "" {
				t.Fatal(k, step)
			}
		}
	}
	choice := b.lessonChoice(pupil, "euchre", "ask")
	x := b.explain(pupil, teacher, choice)
	if x.payload.Delta != 2 || x.payload.Dialogue.Reply == "" {
		t.Fatal(x.payload.Dialogue)
	}
	b.rememberExplanation(Event{ActorID: pupil, Payload: x.payload, Tick: 1})
	if b.explain(pupil, teacher, choice).payload.Delta != 0 {
		t.Fatal("repeated the basics")
	}
	e.CardsSkill = 5
	b.Entities[teacher] = e
	if b.explain(pupil, teacher, choice).payload.Delta <= 2 || !restores(t, b, c) {
		t.Fatal("next steps")
	}
}

func TestMentorSixShowing(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id := b.playerID()
	teacher := b.TownsfolkID(1)
	e := b.Entities[teacher]
	e.Warm = maxStat
	e.CardsSkill = 2
	e.Intellect = traitMiddle
	e.Charm = traitMiddle
	b.Entities[teacher] = e
	u := b.Entities[id]
	u.CardsSkill = 0
	b.Entities[id] = u
	for i := range 3 {
		b.session(Event{Tick: int64(i + 1)}, id, teacher, "euchre", true, 0)
	}
	e = b.Entities[teacher]
	if b.skillOf(id, "euchre") != 2 || e.CharmTick == 0 || e.IntellectTick == 0 {
		t.Fatal("practice or cap")
	}
}

func TestMentorSixGuide(t *testing.T) {
	for _, level := range []string{Easy, Medium, Hard} {
		for seed := int64(1); seed <= 6; seed++ {
			c := villageAt(t, level, seed)
			b := c.town
			if (b.Guide == "") != (level == Hard) || b.MentorReminder() == "" {
				t.Fatal(level, seed)
			}
			if level != Hard {
				if b.skillOf(b.Guide, "making") == 0 || !b.willingTeacher(b.playerID(), b.Guide) || (b.skillOf(b.Guide, "controls") > 0) != (level == Easy) {
					t.Fatal(level, seed)
				}
			} else {
				id := b.TownsfolkID(1)
				p := b.playerID()
				if b.willingTeacher(p, id) {
					t.Fatal("stranger")
				}
				e := b.Entities[id]
				e.Affection = map[string]int{p: maxAffection}
				b.Entities[id] = e
				for i := range 4 {
					b.noteTuition(p, id, "making", int64(i+1))
				}
				if !b.mentors(p, id, "making", 5) || b.mentors(p, id, "making", 5+b.mentorGap(id)) {
					t.Fatal("earned and faded")
				}
			}
		}
	}
}
