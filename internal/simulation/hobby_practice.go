// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

const Music PerceptionKind = "music"

var hobbyPracticePhraseIDs = []string{"hobby-begin", "fail-hobby", "long-keep-practising", "long-finish-practising", "long-stop-practising", "observed-hobby", "journal-saw-hobby", "hobby-seen", "scene-music", "sound-music", "journal-perception-music", "journal-hobby"}

func hobbyAction(kind string) ActionKind { return ActionKind("practise_" + kind) }

// Hobby identifies which interest this practice action uses.
func (a ActionKind) Hobby() string {
	kind, ok := strings.CutPrefix(string(a), "practise_")
	if ok && slices.Contains(hobbyKinds[:], kind) {
		return kind
	}
	return ""
}

const shortestPractice = 8

func init() {
	for _, kind := range hobbyKinds {
		a := hobbyAction(kind)
		longActionMinutes[a] = shortestPractice
		longActionVerb[a] = "practising"
	}
}

func (b *Town) hobbyBegin(kind string) string {
	return b.fillPhrase("hobby-begin", "You spend a while practising "+kind+".", map[string]string{"hobby": kind})
}

func (b *Town) planHobby(id string, actor SpatialEntity, p Proposal, kind string) (spatialEffect, *actionFailure) {
	i := slices.IndexFunc(actor.Hobbies, func(h Hobby) bool { return h.Kind == kind })
	if i < 0 || p.Args != (ActionArgs{}) || p.ByName || !actor.aware() {
		return spatialEffect{}, b.actionUnavailable("fail-hobby", "Choose one of your own hobbies to practise.")
	}
	if effect, ok := b.busyMinute(id, p.Action); ok {
		return effect, nil
	}
	key := "practise/" + id + "/" + kind
	minutes := int64(shortestPractice) + int64(seededSample(b.Seed, key+"/length", uint64(b.now))%18)
	actor.Hobbies = slices.Clone(actor.Hobbies) // Planning an offer must not change its owner.
	h := &actor.Hobbies[i]
	// A session may or may not stick. Even an unproductive session uses this hour.
	if !slices.ContainsFunc(actor.Hobbies, func(other Hobby) bool {
		return other.LastPractice > 0 && b.now-other.LastPractice < strengthPracticeGap
	}) {
		if b.check(key+"/learning", uint64(b.now), b.rangeFor("learning/"+id, 5, 8), modifier(actor.Curious), b.BodyModifier(id, b.now)) {
			b.practice(&h.Skill, &h.Sessions, &h.LastPractice, maxStat, b.now)
		}
		h.LastPractice = max(1, b.now)
	}
	if b.longMinutes(p.Action) > 0 {
		actor.BusyWith, actor.BusyUntil = p.Action, b.now+minutes-1
	}
	return spatialEffect{kind: "hobby_practised", message: b.hobbyBegin(kind), entityID: id, entity: actor, payload: EventPayload{Body: kind}}, nil
}

// After the ordinary turn, someone with a free evening may practise at home.
func (b *Town) eveningPractice(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" {
		return planned
	}
	minute := b.ClockMinute(tick)
	if minute < 18*60 || minute >= 20*60 {
		return spatialEffect{}
	}
	e := b.Entities[id]
	if !e.aware() || b.residentBusy(id, tick) || e.HeldUntil > 0 || b.onShift(id) {
		return spatialEffect{}
	}
	if home := b.homeAt(e.Placement.Cell); home == nil || !home.livesIn(id) {
		return spatialEffect{}
	}
	if effect := b.homeMaking(id, e); effect.kind != "" {
		return effect // crafting_home.go
	}
	if len(e.Hobbies) == 0 {
		return spatialEffect{}
	}
	day := uint64(townDay(tick))
	key := "hobby-evening/" + id
	if minute != 18*60+int64(seededSample(b.Seed, key+"/start", day)%120) || !b.chance(key+"/chance", day, uint64(100), int64(25+3*e.Curious)) {
		return spatialEffect{}
	}
	h := e.Hobbies[seededSample(b.Seed, key+"/choice", day)%uint64(len(e.Hobbies))]
	if h.Kind == "music" {
		if effect, ok := b.eveningPiece(scope, id, day); ok {
			return effect // playing_music.go
		}
	}
	effect, _ := b.resolveSpatial(id, Proposal{Scope: scope, Action: hobbyAction(h.Kind)})
	return effect
}
