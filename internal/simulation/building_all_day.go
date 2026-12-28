// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A day's building in one command (docs/plans/mods.md; the owner, 28 December
// 2026). Each go is an ordinary one, and takes as long. The player's side asks
// for the next when one's done (cmd/sloptown/all_day.go), and the rules here say
// whether there's another to have.
const siteAllDay = "all day"

var allDayIDs = []string{"build-day-loads", "build-day-dark", "build-day-worn"}

// allDayGo is what the next go is: at the house, or something of theirs put with
// the loads when those have run out.
func (b *Town) allDayGo(id string, x *Build) (what string, choice bool) {
	if item := b.siteThing(id, ""); x.Loads == 0 && item != "" {
		return "with " + b.Entities[item].Name, false
	}
	return siteAuto, true
}

func (b *Town) allDayOption(id string) []string {
	if id != b.playerID() {
		return nil // Townsfolk go on with it anyway (building_own.go).
	}
	return []string{siteAllDay}
}

// BuildsOn reports whether a day's building goes on after the go just finished,
// and if it's over for a reason that hasn't been told, says so. hurt is how hurt
// they were when it began.
func (b Town) BuildsOn(scene Scene, hurt int) (more bool, said string) {
	b.now = scene.tick // Between turns the town's own is unset.
	return b.buildsOn(scene.ObserverID, hurt)
}

func (b *Town) buildsOn(id string, hurt int) (more bool, said string) {
	e, x := b.Entities[id], b.siteAt(id)
	switch {
	case x == nil || x.finished() || e.Hurt > hurt || !e.aware():
		return false, ""
	case e.BusyWith == ActionBuild && e.BusyUntil > b.now:
		return false, "" // Something stopped them part way through one.
	case e.Fatigue >= fatigueLimit:
		return false, b.phrase("build-day-worn", "You've done enough for one day.")
	case b.siteDark(b.now):
		return false, b.phrase("build-day-dark", "The light's going, so you leave it there.")
	case x.Loads == 0 && b.siteThing(id, "") == "":
		return false, b.phrase("build-day-loads", "That's the last of what there was to build with.")
	}
	return true, ""
}
