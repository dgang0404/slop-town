// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A stage show belongs to a pack that switches on the theme. A grown-up can
// perform, and others can watch. The night goes well or badly by a check.
// Being on the stage is not consent to anything else. A child is left out.
// The same for the player and the townsfolk. The telling follows the evening
// setting: it cuts away unless the player asked for the full scene.

const ThemeStageShow = "stage-show"

func (b *Town) stageShow() bool { return b.allows(ThemeStageShow) && b.closeCompany() }

func (b *Town) wantsShow(id string) bool {
	return b.stageShow() && b.drinkGrown(id) && b.rangeFor("show/want/"+id, 0, 10) >= 6
}

func (b *Town) showActivity() bool {
	_, ok := b.Rules.Activities["show"]
	return ok
}

// tookShow records a performance and judges the night once.
func (b *Town) tookShow(id string, action ActionKind) {
	if action != "activity-show" || !b.stageShow() || !b.drinkGrown(id) || !b.showActivity() {
		return
	}
	day := townDay(b.now)
	if b.StageDay == day {
		return
	}
	b.StageDay = day
	e := b.Entities[id]
	ok := b.check("show/night/"+id, uint64(max(b.now, 1)), b.rangeFor("show/target/"+id, 11, 15),
		e.Mood, modifier(e.Warm), b.outgoingNow(id), b.BodyModifier(id, b.now))
	b.StageWell = ok
	if ok {
		e.Pleased = max(e.Pleased, 1)
		e.PleasedFade = max(e.PleasedFade, b.pleasedStepFor(id))
	} else {
		e.Mood = max(e.Mood-1, -maxMood)
	}
	b.Entities[id] = e
}

func (b *Town) showLine() string {
	if b.StageDay != townDay(b.now) {
		return ""
	}
	if b.ScenesFull {
		if line := b.packLine("show-full", ""); line != "" {
			return line
		}
	}
	if b.StageWell {
		return b.packLine("show-well", "The show goes well.")
	}
	return b.packLine("show-badly", "The show goes badly.")
}

// showTurn lets a townsperson perform when their nature wants it and the
// evening has come.
func (b *Town) showTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.wantsShow(id) || !b.showActivity() || !e.aware() || e.BusyWith != "" {
		return spatialEffect{}, false
	}
	if b.ClockMinute(b.now) < 18*60 || b.StageDay == townDay(b.now) {
		return spatialEffect{}, false
	}
	if effect := act(Proposal{Action: "activity-show"}); effect.kind != "" {
		return effect, true
	}
	return spatialEffect{}, false
}
