// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const ActionFuneral ActionKind = "funeral"

var undertakerIDs = []string{"papers-thing", "papers-late", "undertaker-names", "undertaker-role", "undertaker-bench", "undertaker-thing", "undertaker-rough", "undertaker-good", "undertaker-wait", "undertaker-pending", "undertaker-today", "undertaker-prepare", "undertaker-certify", "undertaker-sign", "undertaker-quiet", "undertaker-notice", "undertaker-led"}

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
		if q := e.Choice; q.Game != nil && q.Task == papersTask {
			for i := 1; i <= q.Game.Spots; i++ {
				opts = append(opts, strconv.Itoa(i))
			}
			if q.Game.Prev != nil {
				opts = append(opts, "undo")
			}
		} else {
			opts = append(opts, "prepare game") // The papers played as keeping's game (papersGame).
		}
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
	return b.fillPhrase("funeral-news-when", "The funeral has been arranged.", map[string]string{"name": name, "when": when, "where": where, "hour": hourWords(b.ClockMinute(m.FuneralTick) / 60)}) + b.funeralPaidWords() // public_pay.go
}
func (b *Town) funeralAction(id, cmd string) (spatialEffect, *actionFailure) {
	cmd = strings.ToLower(cmd)
	if !slices.Contains(b.funeralOptions(id), cmd) {
		return spatialEffect{}, b.actionUnavailable("undertaker-wait", "There is nothing to arrange here.")
	}
	if cmd == "prepare game" || cmd == "undo" || len(cmd) == 1 && cmd >= "1" && cmd <= "5" {
		return b.papersGame(id, cmd), nil
	}
	if cmd == "prepare" {
		e := b.Entities[id]
		e.Choice = TaskChoice{} // Back to the roll, if a game was going.
		b.Entities[id] = e
		return b.papersDone(id, e, 0, ""), nil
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
		if ev.Payload.Verdict == "late" { // Sloppy papers put the funeral back.
			late := b.minutesOf(ev.ActorID, seededNumber{"papers done again", 60, 120})
			if m.FuneralTick != 0 {
				m.FuneralTick += late
			} else {
				m.PutBack += late
			}
		}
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

// papersTask is the funeral papers' game, kept in the undertaker's choice.
const papersTask = "papers"

// papersGame plays the funeral papers as keeping's game: "funeral prepare
// game" starts it, "funeral 1" to "funeral 5" file each paper, and "funeral
// prepare" leaves the rest to the roll. Its die stands in for the roll.
func (b *Town) papersGame(id, cmd string) spatialEffect {
	e := b.Entities[id]
	mode := cmd
	if cmd == "prepare game" {
		mode = "game"
		e.Choice = TaskChoice{}
	}
	duty := catalog.Duty{Action: papersTask, Kind: "keeping"}
	words := catalog.TaskWords{Verb: "file", Thing: b.phrase("papers-thing", "the funeral papers")}
	die, prompt, said, _ := b.jobGameTurn(id, &e, duty, words, mode)
	if mode == "game" && e.Choice.Game != nil {
		vars := b.jobGameVars(id, e.Choice, words)
		vars["command"] = "funeral prepare"
		prompt = b.lineAt("job-game-start-keeping", "You sort {thing} into pigeonholes by number.", vars, wordMoment{person: id, key: "start", tick: b.now}) +
			" " + b.jobGameAsk(id, e.Choice, words) + " " +
			b.lineAt("treat-game-auto", "To leave it to your own judgement, type “{command}” again.", vars, wordMoment{person: id, key: "auto", tick: b.now})
	}
	if prompt != "" {
		return spatialEffect{kind: "actor_waited", message: prompt, entityID: id, entity: e}
	}
	return b.papersDone(id, e, die, said)
}

// papersDone prepares the funeral. Without a game the papers are a roll,
// for townsfolk and player alike; sloppy ones put the funeral back.
func (b *Town) papersDone(id string, e SpatialEntity, die int, said string) spatialEffect {
	target, mods := b.rangeFor("funeral/papers/"+b.Mystery.Victim, 6, 12), modifier(e.Careful)+modifier(e.Intellect)
	neat := die == 20 || die != 1 && die+mods >= target
	if die == 0 {
		neat = b.check("funeral/papers/"+id, uint64(b.now), target, mods)
	}
	line := b.phrase("undertaker-prepare", "You see to the arrangements.")
	verdict := ""
	if !neat {
		verdict = "late"
		line += " " + b.phrase("papers-late", "But the papers are a muddle and have to be done again, so the funeral is put back.")
	}
	return spatialEffect{entityID: id, entity: e, kind: "funeral_prepare", payload: EventPayload{Target: b.Mystery.Victim, Die: die, Verdict: verdict}, message: strings.TrimSpace(said + " " + line)}
}
