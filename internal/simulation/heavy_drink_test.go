// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func drinkRules() ActivityRules {
	return ActivityRules{
		Activities: map[string]Activity{
			"powder": {Label: "the powder", Minutes: 5},
			"party":  {Label: "the party dose", Minutes: 5},
		},
		Needs: map[string]NeedRule{
			"heavy-drink":  {Relief: ActionRest, Stages: []NeedStage{{After: 1, Low: 2, High: 3}, {After: 20, Low: 4, High: 6}}},
			"hangover":     {Relief: ActionRest, Stages: []NeedStage{{After: 1, Low: 1, High: 2}, {After: 180, Low: 2, High: 4}}},
			"dose-powder":  {Relief: ActionRest, Stages: []NeedStage{{After: 1, Low: 2, High: 3}, {After: 15, Low: 4, High: 6}}},
			"dose-party":   {Relief: ActionRest, Stages: []NeedStage{{After: 1, Low: 2, High: 3}, {After: 15, Low: 4, High: 6}}},
			"habit-powder": {Relief: "activity-powder", Stages: []NeedStage{{After: 60, Low: 1, High: 2}, {After: 120, Low: 2, High: 4}}},
			"habit-party":  {Relief: "activity-party", Stages: []NeedStage{{After: 60, Low: 1, High: 2}, {After: 120, Low: 2, High: 4}}},
		},
	}
}

func drinkTown(t *testing.T, seed int64) *Town {
	t.Helper()
	b := townWith(t, seed, TownVillage, 0, -1, closePack(drinkRules())).town
	b.now = 12 * 60
	id := b.playerID()
	e := b.Entities[id]
	e.Asleep, e.WokeAt = false, 6*60
	b.Entities[id] = e
	return b
}

func drinkAles(b *Town, id string, n int) {
	e := b.Entities[id]
	for i := 0; i < n; i++ {
		b.tookAle(id, &e)
	}
	b.Entities[id] = e
}

func TestTheBaseTownNeverGetsHeavy(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	b.now = 12 * 60
	id := b.playerID()
	drinkAles(b, id, 8)
	if b.tooFarGone(id) || b.Entities[id].DrinkLoad != 0 {
		t.Fatal("the base town counted a heavy drink")
	}
}

func TestEnoughAleLeavesAGrownUpHeavy(t *testing.T) {
	for seed := int64(1); seed <= 16; seed++ {
		b := drinkTown(t, seed)
		id := b.playerID()
		limit := b.rangeFor("drink/limit/"+id, 3, 5)
		drinkAles(b, id, limit-1)
		if b.tooFarGone(id) {
			t.Fatal("too soon", seed, limit)
		}
		drinkAles(b, id, 1)
		if !b.tooFarGone(id) || b.canChoose(id) {
			t.Fatal("not heavy", seed, limit)
		}
		if b.BodyModifier(id, b.now) >= 0 {
			t.Fatal("the body felt nothing", seed)
		}
	}
}

func TestAChildIsLeftOutOfHeavyDrink(t *testing.T) {
	saw := false
	for seed := int64(1); seed <= 24; seed++ {
		b := drinkTown(t, seed)
		for id := range b.Entities {
			if !b.isChild(id) {
				continue
			}
			drinkAles(b, id, 8)
			if b.tooFarGone(id) || b.Entities[id].DrinkLoad != 0 {
				t.Fatal("a child was counted", seed, id)
			}
			saw = true
			break
		}
	}
	if !saw {
		t.Fatal("no child in the towns")
	}
}

func TestRestDoesNotStartAHeavyDrink(t *testing.T) {
	b := drinkTown(t, 4)
	id := b.playerID()
	e := b.Entities[id]
	b.relieve(&e, ActionRest, b.now)
	b.Entities[id] = e
	b.now += 40
	if b.tooFarGone(id) || b.needStage(b.Entities[id], "hangover", b.now).After != 0 {
		t.Fatal("a rest started a heavy drink")
	}
}

func TestAHangoverFollowsTheNextMorning(t *testing.T) {
	b := drinkTown(t, 7)
	id := b.playerID()
	drinkAles(b, id, 6)
	if !b.tooFarGone(id) {
		t.Fatal("not heavy")
	}
	e := b.Entities[id]
	b.now = 24*60 + 7*60
	b.drinkMorning(id, &e, b.now)
	e.WokeAt = b.now
	b.Entities[id] = e
	if b.tooFarGone(id) {
		t.Fatal("still heavy after waking")
	}
	b.now += 5
	if b.needStage(b.Entities[id], "hangover", b.now).After == 0 || b.BodyModifier(id, b.now) >= 0 {
		t.Fatal("no hangover")
	}
	b.now = b.Entities[id].HangoverUntil + 1
	b.drinkTurn(b.now)
	if b.needStage(b.Entities[id], "hangover", b.now).After != 0 {
		t.Fatal("the hangover started again")
	}
	if !b.canChoose(id) {
		t.Fatal("a hangover stopped a choice")
	}
}

func TestADoseStartsAndAHabitGrows(t *testing.T) {
	c := townWith(t, 5, TownVillage, 0, -1, closePack(drinkRules()))
	b := c.town
	id := b.playerID()
	e := b.Entities[id]
	e.Asleep = false
	b.Entities[id] = e
	r := c.Submit(id, spatialProposal(c, "dose", "activity-powder", ActionArgs{}))
	if r.Status != "accepted" {
		t.Fatal(r.Code, r.Message)
	}
	b = c.town
	began := b.Entities[id].ReliefAt["habit-powder"]
	if began == 0 {
		t.Fatal("the dose did not start", r.Message)
	}
	b.now = began
	if !b.tooFarGone(id) {
		t.Fatal("the dose left them able to choose")
	}
	if b.needStage(b.Entities[id], "habit-powder", b.now).After != 0 {
		t.Fatal("the habit was not put right")
	}
	b.now = began + 200
	b.drinkTurn(b.now)
	if b.tooFarGone(id) {
		t.Fatal("the dose lasted")
	}
	b.now = began + 400
	if b.needStage(b.Entities[id], "habit-powder", b.now).After == 0 || b.BodyModifier(id, b.now) >= 0 {
		t.Fatal("the habit did not grow")
	}
}

func TestTownsfolkDrinkAndTakeADoseByTheSameRules(t *testing.T) {
	heavy, dose := 0, 0
	for seed := int64(1); seed <= 20; seed++ {
		b := drinkTown(t, seed)
		for id, person := range b.Entities {
			if person.Kind != Actor || id == b.playerID() || b.isChild(id) {
				continue
			}
			e := b.Entities[id]
			e.Asleep, e.WokeAt = false, 6*60
			b.Entities[id] = e
			drinkAles(b, id, 6)
			if b.tooFarGone(id) {
				heavy++
			}
			if !b.wantsDose(id, "powder") {
				continue
			}
			e = b.Entities[id]
			b.setRelief(&e, "habit-powder", b.now-200)
			b.Entities[id] = e
			effect, ok := b.doseTurn(id, b.Entities[id], func(p Proposal) spatialEffect {
				p.Scope = Scope{"town", "main"}
				got, failure := b.resolveSpatial(id, p)
				if failure != nil {
					return spatialEffect{}
				}
				return got
			})
			if ok && effect.kind != "" {
				e = b.Entities[id]
				b.tookDose(id, &e, "activity-powder", b.now)
				b.Entities[id] = e
				if b.tooFarGone(id) {
					dose++
				}
			}
			break
		}
	}
	if heavy == 0 || dose == 0 {
		t.Fatal("townsfolk missed the rules", heavy, dose)
	}
}
