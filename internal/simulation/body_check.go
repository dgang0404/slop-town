// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// BodyModifier is for checks on the original, unadjusted abilities. Food and
// sleep each contribute only their strongest current stage.
func (b *Town) BodyModifier(id string, tick int64) int {
	e := b.Entities[id]
	if e.Kind != Actor || e.Dead {
		return 0
	}
	cost := func(need string, low, high int) int { return b.rangeFor("condition/"+need+"/"+id, low, high) }
	loss := 0
	switch {
	case b.famished(id):
		loss = cost("unfed", 5, 7)
	case e.Hungry:
		loss = cost("hungry", 3, 4)
	case b.peckish(id, tick):
		loss = cost("peckish", 1, 2)
	}
	if e.holdingOn(tick) {
		loss += cost("waiting", 1, 3)
	}
	switch {
	case b.exhausted(e):
		loss += cost("exhausted", 3, 5)
	case b.longDay(id, e, tick) == 2:
		loss += cost("worn", 2, 4) // long_day.go
	case b.groggy(e) || e.Fatigue >= fatigueLimit || b.longDay(id, e, tick) == 1:
		loss += cost("weary", 1, 2)
	}
	for key := range b.Rules.Needs {
		if s := b.needStage(e, key, tick); s.After > 0 {
			loss += cost(key, s.Low, s.High)
		}
	}
	return -loss
}
func (b *Town) peckish(id string, tick int64) bool {
	e := b.Entities[id]
	if !b.hungerOn() || e.Hungry || !e.aware() {
		return false
	}
	return tick-max(e.WokeAt, e.AteBy-1) >= int64(b.rangeFor("appetite/"+id, 5*60, 8*60))
}
func (b *Town) jobLine(id, key string, vars map[string]string) string {
	place := "street"
	if bz := b.businessAt(b.Entities[id].Placement.Cell); bz != nil {
		place = bz.Kind
	}
	return b.lineAt("job-"+key, "", vars, wordMoment{person: id, place: place, key: key, tick: b.now})
}
