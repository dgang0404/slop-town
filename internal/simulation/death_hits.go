// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

func (b *Town) hasDeathHits() bool { return true }

func (b *Town) deathSteps(id, victim string, atHome bool) int {
	return b.lossWeight(id, victim, "death", false, atHome)
}

// All losses use the same scale. A recent acquaintance can leave almost no
// mark. Long shared lives, close kin and a betrayal can exhaust the scale.
func (b *Town) lossWeight(a, z, ending string, left, atHome bool) int {
	e := b.Entities[a]
	r := e.Bonds[z]
	day := townDay(b.now)
	since := r.Since
	if e.Partner == z {
		since = e.WalkedDay
	}
	age := int(max(int64(0), day-since))
	known := e.SeenDays[z]
	kin := slices.Contains(e.Parents, z) || slices.Contains(b.Entities[z].Parents, a)
	partner := e.Partner == z
	switch {
	case kin || partner && e.WalkedDay == 0:
		age += b.rangeFor("past/years/"+min(a, z)+"/"+max(a, z), b.coolWait(a), mostYears*int(b.daysPerYear()))
		for _, p := range b.History {
			if p.Kind == pastCourted && ((p.Actor == a && p.Other == z) || (p.Other == a && p.Actor == z)) {
				age = int(day) + p.Season*int(b.daysPerYear())/seasonsPerYear
			}
		}
	case r.Since == 0 && !partner:
		age = known
	}
	draw := func(key string, lo, hi int) int { return b.rangeFor("loss/"+key+"/"+a+"/"+z, lo, hi) }
	bond := r.Rank
	switch {
	case kin:
		bond += draw("kin", outgoingLevel, maxOutgoing)
	case partner && e.Married:
		bond += draw("spouse", traitMiddle, maxOutgoing)
	case partner:
		bond += draw("love", 1, traitMiddle)
	case atHome:
		bond += draw("house", 1, traitMiddle)
	case b.workplaceOf(a) != nil && b.workplaceOf(a) == b.workplaceOf(z):
		bond += draw("work", 1, introvertedLevel)
	}
	near := e.Affection[z] + max(0, e.Trust[z]) + min(r.Support+r.Outings, maxAffection)
	years := age * maxAffection / (age + b.coolWait(a))
	shock := bond + years + near + e.Nerves - traitMiddle
	switch ending {
	case "betrayal":
		shock += draw("betrayal", traitMiddle, maxOutgoing)
	case "drift":
		shock /= draw("drift", 2, maxFeeling)
	case "death":
		shock += draw("death", 1, traitMiddle)
	}
	if left {
		shock -= draw("relief", 1, maxOutgoing)
	}
	switch b.griefWay(a) {
	case griefRaw:
		shock += bond
	case griefBrisk:
		shock = shock * draw("brisk", introvertedLevel, outgoingLevel) / maxOutgoing
	}
	weight := (shock + draw("rounding", 0, traitMiddle)) / draw("resilience", traitMiddle, maxOutgoing+maxMood)
	if ending == "death" && (atHome || b.likes(a, z)) {
		weight = max(1, weight)
	}
	return min(max(0, weight), 2*maxMood)
}
func (b *Town) weightedLoss(id string, e SpatialEntity, steps int) lossResponse {
	l := b.afterLoss(id, e)
	if steps <= 0 {
		return l
	}
	l.Strength = min(maxFeeling, max(l.Strength, steps/2))
	l.Step = min(maxLossStep*3/2, max(minLossStep/2, l.Step*steps/maxMood))
	l.Left = l.Step
	return l
}

// griefFaces are how each way of grieving shows.
var griefFaces = map[string]string{
	griefOpen:  "'s eyes are red.",
	griefQuiet: " has a far-off look.",
	griefBrisk: " looks tired, and keeps busy.",
	griefRaw:   "'s face is set hard.",
}

// griefFace is how someone's grief shows to others now, or "".
func (b *Town) griefFace(id string) string {
	e := b.Entities[id]
	if !b.hasDeathHits() || e.Kind != Actor || e.Dead || !b.feelsLow(e) || (b.mourns(id) == "" && e.Loss.Strength == 0) {
		return ""
	}
	if b.hidesGrief(id) {
		return ""
	}
	name := e.Name
	way := b.griefWay(id)
	key := "social-loss-" + way
	if b.Phrases[key] != "" {
		return b.lineAt(key, "", map[string]string{"name": b.theWhoCap(name)}, wordMoment{person: id, tick: b.now, key: way})
	}
	grief := griefFaces[way]
	fallback := "The " + name + grief
	return b.fillPhrase("scene-grief-face", fallback, map[string]string{"name": name, "grief": grief})
}

// A careful person conceals grief more often. Some always keep it private.
func (b *Town) hidesGrief(id string) bool {
	hides := b.rangeFor("grief/privacy/"+id, traitMiddle, noticeOutOf)
	if b.careful(id) {
		hides += b.rangeFor("grief/guard/"+id, traitMiddle, noticeOutOf)
	}
	return b.chance("death-hits/hides/"+id, 0, uint64(100), int64(hides))
}

// GriefWayOf is how someone grieves, and whether it shows on their face,
// for developer tools: "" in a practice town.
func (b *Town) GriefWayOf(id string) (way string, shows bool) {
	if !b.hasGrief() || b.Entities[id].Kind != Actor {
		return "", false
	}
	return b.griefWay(id), !b.hasDeathHits() || !b.hidesGrief(id)
}
