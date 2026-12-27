// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Heavy drink, hangovers and other doses belong to a pack that switches on
// close company. The base game's ale only loosens. With the pack, enough ale
// leaves a grown-up heavy, then hung over the next morning. A pack activity
// starts a dose and puts a habit right. Work, games and talk feel the shared
// body modifier. The same for the player and the townsfolk. A child is left
// out. Someone too far gone cannot choose.

func (b *Town) drinkGrown(id string) bool {
	e := b.Entities[id]
	return b.closeCompany() && e.Kind == Actor && !e.Dead && !b.isChild(id)
}

func (b *Town) setRelief(e *SpatialEntity, key string, tick int64) {
	e.ReliefAt = maps.Clone(e.ReliefAt)
	if e.ReliefAt == nil {
		e.ReliefAt = map[string]int64{}
	}
	e.ReliefAt[key] = tick
}

// startNeed puts a need at its last stage at once.
func (b *Town) startNeed(e *SpatialEntity, key string, tick int64) {
	stages := b.Rules.Needs[key].Stages
	if len(stages) == 0 {
		return
	}
	b.setRelief(e, key, tick-int64(stages[len(stages)-1].After))
}

func (b *Town) clearNeed(e *SpatialEntity, key string, tick int64) {
	if e.ReliefAt[key] == 0 {
		return
	}
	// Zero means the need is not under way. Setting the clock to now would
	// start it again a few minutes later.
	b.setRelief(e, key, 0)
}

// tookAle counts a pub drink. Enough of them, by a seeded limit, leave a
// grown-up heavy. Now and then a drink goes the other way and they turn in.
func (b *Town) tookAle(id string, e *SpatialEntity) {
	if !b.drinkGrown(id) {
		return
	}
	day := townDay(b.now)
	if e.DrinkDay != day {
		e.DrinkDay, e.DrinkLoad = day, 0
	}
	e.DrinkLoad++
	if b.rangeFor("drink/turn/"+id+"/"+strconv.Itoa(e.DrinkLoad), 0, 19) == 0 {
		e.Mood = max(e.Mood-1, -maxMood)
		e.LooseUntil = 0
	}
	if e.DrinkLoad >= b.rangeFor("drink/limit/"+id, 3, 5) {
		b.startNeed(e, "heavy-drink", b.now)
		e.HeavyDay = day
	}
}

// drinkMorning ends the night's heaviness and starts a hangover when
// yesterday's drink was heavy.
func (b *Town) drinkMorning(id string, e *SpatialEntity, tick int64) {
	if !b.closeCompany() || e.Kind != Actor {
		return
	}
	b.clearNeed(e, "heavy-drink", tick)
	for key := range b.Rules.Needs {
		if strings.HasPrefix(key, "dose-") {
			b.clearNeed(e, key, tick)
		}
	}
	if e.HeavyDay != 0 && e.HeavyDay < townDay(tick) && !b.isChild(id) {
		if _, ok := b.Rules.Needs["hangover"]; ok {
			b.setRelief(e, "hangover", tick)
			e.HangoverUntil = tick - b.ClockMinute(tick) + 18*60
		}
		e.HeavyDay = 0
	}
	e.DrinkLoad, e.DrinkDay = 0, 0
}

// drinkTurn ends a dose after a seeded while, and a hangover by the evening.
func (b *Town) drinkTurn(tick int64) {
	if !b.closeCompany() {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor || e.Dead {
			continue
		}
		changed := false
		for key := range b.Rules.Needs {
			if !strings.HasPrefix(key, "dose-") {
				continue
			}
			if b.needStage(e, key, tick).After == 0 {
				continue
			}
			started := e.ReliefAt[key]
			last := b.Rules.Needs[key].Stages[len(b.Rules.Needs[key].Stages)-1].After
			began := started + int64(last)
			if tick-began >= int64(b.rangeFor("dose/last/"+key+"/"+id, 90, 180)) {
				b.clearNeed(&e, key, tick)
				changed = true
			}
		}
		if e.HangoverUntil != 0 && tick >= e.HangoverUntil {
			e.HangoverUntil = 0
			b.clearNeed(&e, "hangover", tick)
			changed = true
		}
		if changed {
			b.Entities[id] = e
		}
	}
}

// tookDose starts a pack dose and puts the matching habit right.
func (b *Town) tookDose(id string, e *SpatialEntity, action ActionKind, tick int64) {
	key, ok := strings.CutPrefix(string(action), "activity-")
	if !ok || !b.drinkGrown(id) {
		return
	}
	dose, habit := "dose-"+key, "habit-"+key
	if _, ok := b.Rules.Needs[dose]; ok {
		if b.trades() {
			e.Packets = max(0, e.Packets-1) // brawl_trade.go
		}
		b.startNeed(e, dose, tick)
	}
	if _, ok := b.Rules.Needs[habit]; ok {
		b.setRelief(e, habit, tick)
	}
}

func (b *Town) wantsDose(id, key string) bool {
	return b.drinkGrown(id) && b.rangeFor("dose/want/"+key+"/"+id, 0, 10) >= 6
}

// doseTurn lets a townsperson take a pack dose when the habit is pressing
// and their nature wants it.
func (b *Town) doseTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.drinkGrown(id) || !e.aware() || b.residentBusy(id, b.now) {
		return spatialEffect{}, false
	}
	for _, key := range slices.Sorted(maps.Keys(b.Rules.Activities)) {
		habit := "habit-" + key
		if _, ok := b.Rules.Needs[habit]; !ok || !b.wantsDose(id, key) {
			continue
		}
		first := b.trades() && e.Packets > 0 && e.ReliefAt[habit] == 0 // Bought to try (brawl_trade.go).
		if !first && b.needStage(e, habit, b.now).After == 0 {
			continue
		}
		if effect := act(Proposal{Action: ActionKind("activity-" + key)}); effect.kind != "" {
			return effect, true
		}
	}
	return spatialEffect{}, false
}

func (b *Town) heavyLine() string {
	return b.packLine("drink-heavy", "")
}

// heavyAfter is the pack's line when this drink will leave them heavy.
func (b *Town) heavyAfter(id string, item SpatialEntity) string {
	if !looseningDrink(item) || !b.drinkGrown(id) {
		return ""
	}
	e := b.Entities[id]
	load := e.DrinkLoad
	if e.DrinkDay != townDay(b.now) {
		load = 0
	}
	if load+1 < b.rangeFor("drink/limit/"+id, 3, 5) {
		return ""
	}
	if line := b.heavyLine(); line != "" {
		return " " + line
	}
	return ""
}
