// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Fear differs (docs/plans/depth.md, feelings audit item 5). The seed and
// starting nature draw independent responses, stable through personality
// drift: when to dispose of the weapon, whether to confide, and whether to
// shut out a feared visitor or go quiet in ordinary conversation instead.
const fearWaysVersion = 113

const (
	fearAtOnce    = "at_once"
	fearTonight   = "tonight"
	fearNextNight = "next_night"
)

type fearWay struct {
	disposal string
	confides bool
	shutsOut bool
}

func (b *Bakery) fearWayOf(id string) fearWay {
	if b.ContentVersion < fearWaysVersion {
		return fearWay{fearTonight, true, true}
	}
	nerves := b.startingTrait(id, "nerves")
	warm := b.startingTrait(id, "warm")
	careful := b.startingTrait(id, "careful")
	lean := fearTonight
	shut, tell := uint64(50), uint64(60)
	switch {
	case nerves >= focusedLevel:
		lean, shut, tell = fearAtOnce, 75, 80
	case nerves <= calmLevel:
		lean, shut, tell = fearNextNight, 25, 40
	}
	if warm >= focusedLevel {
		tell += 15
	}
	if warm <= calmLevel {
		tell -= 20
	}
	if careful >= focusedLevel {
		tell -= 15
	}
	draw := func(name string) uint64 { return seededSample(b.Seed, "fear-way/"+name+"/"+id, 0) }
	when := []string{fearAtOnce, fearTonight, fearNextNight, lean}[draw("weapon")%4]
	return fearWay{when, draw("confide")%100 < tell, draw("door")%100 < shut}
}

// disposalReady uses the first feared encounter, not the latest question.
// Before dawn, the current night began on the previous calendar day.
func (b *Bakery) disposalReady(tick int64) bool {
	m := b.Mystery
	way := b.fearWayOf(m.Culprit)
	if way.disposal == fearAtOnce {
		return tick >= m.FearTick
	}
	firstNight := townDay(m.FearTick)
	if b.ClockMinute(m.FearTick) < foundMinute {
		firstNight--
	}
	if way.disposal == fearNextNight {
		firstNight++
	}
	night, minute := townDay(tick), b.ClockMinute(tick)
	if minute < foundMinute {
		night--
	} else if minute < disposeFrom {
		return false
	}
	return tick >= m.FearTick && night >= firstNight
}

func (b *Bakery) quietWith(speaker, listener string, line SpeechLine) bool {
	if b.ContentVersion < fearWaysVersion || !b.fears(listener, speaker) || b.fearWayOf(listener).shutsOut {
		return false
	}
	// A first alibi can still be checked, and a confrontation still has its
	// own response. Going quiet affects subsequent voluntary small talk.
	return line == LastNightLine || line.Intent == "greet" ||
		line.Intent == "ask" && (line.Topic == "news" || line.Topic == moreNewsTopic || line.Topic == "sounds" || line.Topic == "hearsay")
}

// FearWayOf describes a person's response for developer tools only.
func (b *Bakery) FearWayOf(id string) []string {
	if b.ContentVersion < fearWaysVersion || b.Entities[id].Kind != Actor {
		return nil
	}
	w := b.fearWayOf(id)
	when := map[string]string{fearAtOnce: "at once", fearTonight: "the first night", fearNextNight: "a night later"}[w.disposal]
	tell, door := "does not confide", "goes quiet with feared people"
	if w.confides {
		tell = "may confide in someone trusted"
	}
	if w.shutsOut {
		door = "shuts out feared visitors"
	}
	return []string{"weapon: " + when, tell, door}
}
