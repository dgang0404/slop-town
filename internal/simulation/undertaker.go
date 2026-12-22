// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const ActionFuneral ActionKind = "funeral"

var undertakerIDs = []string{"undertaker-names", "undertaker-role", "undertaker-bench", "undertaker-thing", "undertaker-rough", "undertaker-good", "undertaker-wait", "undertaker-pending", "undertaker-today", "undertaker-prepare", "undertaker-certify", "undertaker-sign", "undertaker-quiet", "undertaker-notice", "undertaker-led"}

// The public notice follows the existing funeral schedule. Discovery and
// burial are still owned by findBody and buriedApply.
func (b *Town) addUndertaker(row catalog.StreetBusiness, reserved int) {
	if !b.allows(ThemeDeath) {
		return
	}
	for _, t := range row.Work {
		if t.Duty.Action != "plane" {
			continue
		}
		role := b.phrase("undertaker-role", "undertaker")
		t.Roles = []string{""}
		t.Words.Moments = nil
		t.Words.Thing = b.phrase("undertaker-thing", "the coffin lid")
		t.Words.Rough = b.phrase("undertaker-rough", "One edge still catches.")
		t.Words.Good = b.phrase("undertaker-good", "The lid fits neatly.")
		b.addService(BusinessKind{"undertaker", b.serviceName("undertaker"), role, b.rangeFor("undertaker/open", 7, 9), b.rangeFor("undertaker/close", 17, 19), t.Duty.Equipment}, []catalog.PlaceTask{t}, nil, b.phrase("undertaker-bench", "workbench"), reserved)
	}
}

func (b *Town) funeralOptions(id string) []string {
	m := b.Mystery
	e := b.Entities[id]
	if m == nil || !m.Found || !e.aware() || e.HeldUntil != 0 || e.WardUntil != 0 {
		return nil
	}
	z := b.businessAt(e.Placement.Cell)
	if m.PreparedBy == id && m.Buried == 0 && m.FuneralTick > 0 && b.graveyard() != nil && b.atGraveyard() && z == b.graveyard() && b.now >= m.FuneralTick+b.minutes(funeralLength) {
		return []string{"lead"}
	}
	if z == nil || z.Service == nil {
		return nil
	}
	if z.Kind == "hospital" && m.Certifier == "" && m.Buried == 0 && b.serviceShift(id) == z && b.freeForService(id) {
		if t, ok := b.roleTask(z, id); ok && t.Duty.Action == "tend" {
			return []string{"certify"}
		}
	}
	if z.Kind != "undertaker" {
		return nil
	}
	opts := []string{"details"}
	if m.Certifier != "" && m.PreparedBy == "" && m.Buried == 0 && b.serviceShift(id) == z && b.freeForService(id) {
		opts = append(opts, "prepare")
	}
	if !e.SignedCondolences {
		opts = append(opts, "sign")
	}
	return opts
}

func (b *Town) funeralDetails() string {
	m := b.Mystery
	name := b.Entities[m.Victim].Name
	if m.Buried != 0 {
		return b.fillPhrase("funeral-news-buried", "The burial has taken place.", map[string]string{"name": name})
	}
	if m.FuneralTick == 0 {
		return b.phrase("undertaker-pending", "The time has yet to be settled.")
	}
	if b.funeralOn(b.now) {
		return b.phrase("undertaker-notice", "The mourners are gathering.")
	}
	day := townDay(m.FuneralTick)
	when := b.phrase("undertaker-today", "today")
	if day > townDay(b.now) {
		when = b.daysOff(townDay(b.now), day)
	}
	where := "at home"
	if g := b.graveyard(); g != nil {
		where = "at the " + b.shopName(g)
	}
	return b.fillPhrase("funeral-news-when", "The funeral has been arranged.", map[string]string{"name": name, "when": when, "where": where, "hour": hourWords(b.ClockMinute(m.FuneralTick) / 60)})
}
func (b *Town) funeralAction(id, cmd string) (spatialEffect, *actionFailure) {
	cmd = strings.ToLower(cmd)
	if !slices.Contains(b.funeralOptions(id), cmd) {
		return spatialEffect{}, b.actionUnavailable("undertaker-wait", "There is nothing to arrange here.")
	}
	if cmd == "lead" {
		r := b.bury(id, b.Entities[id], b.funeralPlace())
		r.message = b.phrase("undertaker-led", "You say a few words.")
		return r, nil
	}
	line := b.funeralDetails()
	if cmd != "details" {
		line = b.phrase("undertaker-"+cmd, "You see to the arrangements.")
	}
	return spatialEffect{entityID: id, entity: b.Entities[id], kind: "funeral_" + cmd, payload: EventPayload{Target: b.Mystery.Victim}, message: line}, nil
}
func (b *Town) finishFuneralRequest(ev Event) SpatialEntity {
	e := b.Entities[ev.ActorID]
	m := *b.Mystery
	switch ev.Kind {
	case "funeral_certify":
		m.Certifier = ev.ActorID
	case "funeral_prepare":
		m.PreparedBy = ev.ActorID
	case "funeral_sign":
		e.SignedCondolences = true
	}
	b.Mystery = &m
	return e
}
func (b *Town) undertakingTurn(id string) (spatialEffect, bool) {
	if b.Mystery == nil || !b.Mystery.Found {
		return spatialEffect{}, false
	}
	for _, cmd := range b.funeralOptions(id) {
		if cmd == "lead" || cmd == "details" || cmd == "sign" && (!b.closeToDead(id) || !b.check("condolences/"+id, uint64(b.Mystery.FoundTick), b.rangeFor("condolences/"+id, 6, 13), modifier(b.Entities[id].Warm))) {
			continue
		}
		r, f := b.funeralAction(id, cmd)
		return r, f == nil
	}
	return spatialEffect{}, false
}

func (b *Town) respectsTrip(id string, tick int64) string {
	m := b.Mystery
	if m == nil || !m.Found || b.funeralOn(tick) || b.Entities[id].SignedCondolences || !b.closeToDead(id) {
		return ""
	}
	z := b.publicPlace("undertaker")
	if z != nil && b.openAt(z, tick) && b.check("condolences/"+id, uint64(m.FoundTick), b.rangeFor("condolences/"+id, 6, 13), modifier(b.Entities[id].Warm)) {
		return z.FloorID
	}
	return ""
}
