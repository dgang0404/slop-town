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
				if !b.willingTeacher(p, id) {
					t.Fatal("a friend still refuses")
				}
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

func TestMentorSixTownLessons(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	z := b.workplaceEntry()
	j := b.Postings[0]
	id := b.TownsfolkID(1)
	teacher := b.TownsfolkID(2)
	for _, other := range []string{teacher, b.playerID()} {
		for _, person := range []string{id, other} {
			e := b.Entities[person]
			e.Asleep = false
			e.WakeAt = 0
			e.Placement.Cell = z.Entry
			e.Teaching = Teaching{}
			e.Contract = &j
			e.Record.Skills = nil
			e.BusyUntil = 0
			e.BusyWith = ""
			if person == other {
				e.Record.Skills = map[string]Proficiency{j.Duty.Kind: {Skill: 5}}
			}
			b.Entities[person] = e
		}
		b.Guide = ""
		e := b.Entities[teacher]
		e.Affection = map[string]int{id: maxAffection}
		b.Entities[teacher] = e
		b.now = int64(b.rangeFor("ask-interval/"+id, 7, 23))
		if other == b.playerID() {
			e.Asleep = true
			b.Entities[teacher] = e
		}
		x := b.pupilTurn(id, b.now, spatialEffect{})
		if x.kind != "actors_conversed" {
			t.Fatal("no question", other)
		}
		if other == b.playerID() {
			if x.payload.Target != other {
				t.Fatal("no player request", x.payload.Target)
			}
			x = b.answerPupil(other, id, b.lessonChoice(other, j.Duty.Kind, "teach"))
		} else if x.payload.Verdict != "taught" {
			t.Fatal("no explanation")
		}
		if x.payload.Delta == 0 {
			t.Fatal("no steps")
		}
	}
}

func TestMentorSixAskAtHome(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	guide := b.Guide
	e := b.Entities[guide]
	e.Asleep = false
	e.WakeAt = 0
	e.Placement = b.Entities[player].Placement
	e.Placement.Cell.X++
	if !b.isFloorCell(e.Placement.Cell) {
		e.Placement.Cell.X -= 2
	}
	b.Entities[guide] = e
	choices, err := c.DialogueChoices(player, guide)
	if err != nil {
		t.Fatal(err)
	}
	for _, choice := range choices {
		if choice.Line.Topic != "ask/making" {
			continue
		}
		r := c.Submit(player, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: guide, Speech: choice.Line}))
		if r.Status != "accepted" || c.town.Entities[player].Teaching.Heard["making"] == 0 {
			t.Fatal(r.Status, r.Message)
		}
		if !restores(t, c.town, c) {
			t.Fatal("lesson lost")
		}
		return
	}
	t.Fatal("job missing from conversation")
}
