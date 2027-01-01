// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

var careIDs = []string{"hospital-names", "hospital-bed", "hospital-porter", "hospital-nurse", "hospital-goods", "ward-unavailable", "ward-seen", "ward-treat", "ward-visit", "ward-recovered", "ward-stay", "ward-hours", "ward-carry", "ward-ask", "round-thing", "round-game-start", "round-neat", "round-muddled"}

const ActionCare ActionKind = "care"

func (b *Town) needsWard(e SpatialEntity) bool {
	return !e.Dead && (e.Hurt > 0 || b.exhausted(e) || e.Hungry)
}
func (b *Town) wardVisiting() bool {
	m := b.ClockMinute(b.now)
	return m >= b.minutes(seededNumber{"visiting starts", 12 * 60, 13 * 60}) && m < b.minutes(seededNumber{"visiting ends", 16 * 60, 18 * 60})
}
func (b *Town) wardContact(a, z string) bool {
	return b.isFamily(a, z) || b.likes(a, z) || b.recognizes(a, z)
}
func (b *Town) careOptions(id string) []string {
	var commands []string
	for _, option := range b.careChoices(id) {
		commands = append(commands, option.command)
		if strings.HasPrefix(option.command, "treat ") && b.Entities[id].Choice.Task != "treat:"+option.patient {
			commands = append(commands, option.command+" game") // Treating played as a game (treatGame).
		}
	}
	commands = append(commands, b.roundOptions(id)...) // ward_round.go
	return commands
}

type wardChoice struct{ command, patient string }

func (b *Town) careChoices(id string) []wardChoice {
	z := b.publicPlace("hospital")
	e := b.Entities[id]
	if z == nil || !e.aware() || e.HeldUntil != 0 || e.WardUntil != 0 {
		return nil
	}
	here := e.Placement.Cell.FloorID == z.FloorID
	var out []wardChoice
	if here && b.needsWard(e) {
		out = append(out, wardChoice{"be seen", id})
	}
	if !b.freeForService(id) && (here || !b.freeToHelp(id)) {
		return out
	}
	for i, p := range b.Ward {
		x := b.Entities[p]
		if x.Dead || x.Placement.Cell.FloorID != z.FloorID {
			continue
		}
		name := strconv.Itoa(i + 1)
		if b.recognizes(id, p) {
			name = b.theName(p)
		}
		if here && (b.serviceShift(id) == z || b.wardCover(z) == id) && !x.WardTended {
			out = append(out, wardChoice{"treat " + name, p})
		}
		if !b.wardContact(id, p) || e.WardVisitor == p {
			continue
		}
		if here && b.wardVisiting() && x.aware() && b.serviceShift(id) == nil {
			out = append(out, wardChoice{"visit " + name, p})
		}
		if !here && e.WardAsked != p && b.missingAtPost(id, p, z) {
			out = append(out, wardChoice{"ask about " + b.theName(p), p})
		}
	}
	if !here && e.HelpingToWard != "" {
		if _, ok := b.toService(id, z); ok {
			out = append(out, wardChoice{"continue to hospital", e.HelpingToWard})
		}
	}
	if !here && e.HelpingToWard == "" {
		for _, p := range b.idsOfKind(Actor) {
			x := b.Entities[p]
			if x.down() && !x.Dead && !x.Asleep && x.HeldUntil == 0 && x.WardUntil == 0 && inReach(e.Placement.Cell, x.Placement.Cell) && b.escort(p) == "" {
				view, err := b.sightOf(Scope{WorldID: b.WorldID, TimelineID: "main"}, id)
				if err == nil && view.hasTarget(p) {
					out = append(out, wardChoice{"help " + b.nameSeenBy(id, p) + " to hospital", p})
				}
			}
		}
	}
	return out
}

// Only a colleague who knows the patient can answer at their usual post.
func (b *Town) missingAtPost(id, p string, ward *Business) bool {
	z := b.businessAt(b.Entities[id].Placement.Cell)
	if z == nil || z == ward || !b.employedAt(z, p) {
		return false
	}
	for _, other := range staffOf(z) {
		if other != id && b.Entities[other].aware() && b.Entities[other].Placement.Cell.FloorID == z.FloorID && b.wardContact(other, p) {
			return true
		}
	}
	return false
}
func (b *Town) careAction(id, cmd string) (spatialEffect, *actionFailure) {
	if r, ok := b.treatGame(id, cmd); ok {
		return r, nil
	}
	if r, ok := b.roundAction(id, cmd); ok { // ward_round.go
		return r, nil
	}
	for _, c := range b.careChoices(id) {
		if !strings.EqualFold(c.command, cmd) && !(cmd == "help to hospital" && strings.HasPrefix(c.command, "help ")) {
			continue
		}
		verb, _, _ := strings.Cut(c.command, " ")
		if verb == "be" {
			verb = "seen"
		}
		if verb == "continue" {
			if r, ok := b.toService(id, b.publicPlace("hospital")); ok {
				return r, nil
			}
			break
		}
		if verb == "help" {
			verb = "carry"
		}
		return spatialEffect{entityID: id, entity: b.Entities[id], kind: "ward_" + verb, payload: EventPayload{Target: c.patient}, message: b.phrase("ward-"+verb, "You stop by the ward.")}, nil
	}
	return spatialEffect{}, b.actionUnavailable("ward-unavailable", "That is unavailable.")
}
func (b *Town) admit(id string, tick int64) {
	e := b.Entities[id]
	if e.WardUntil != 0 {
		return
	}
	e.WardUntil, e.Sinking = tick+b.minutesOf(id, seededNumber{"ward rest", 55, 85}), nil // In time (brawl_dying.go).
	b.Entities[id] = e
	b.Ward = append(slices.Clip(b.Ward), id)
}
func (b *Town) finishCare(ev Event) SpatialEntity {
	id, p, tick := ev.ActorID, ev.Payload.Target, ev.Tick
	e, x := b.Entities[id], b.Entities[p]
	switch ev.Kind {
	case "ward_seen":
		b.admit(id, tick)
		return b.Entities[id]
	case "ward_treat":
		x.WardTended = true
		saved := b.minutesOf(p, seededNumber{"ward comfort", 6, 12})
		target, mods := b.rangeFor("ward/skill/"+p, 8, 14), modifier(e.Perception)+modifier(e.Careful)+b.BodyModifier(id, tick)
		skilled := false
		if d := ev.Payload.Die; d > 0 { // A treatment played as a game stands in for the die (treatGame).
			skilled = d == 20 || d != 1 && d+mods >= target
		} else {
			skilled = b.check("ward/treatment/"+id+"/"+p, uint64(tick), target, mods)
		}
		if skilled {
			saved += b.minutesOf(p, seededNumber{"skilled care", 14, 22})
		}
		if slices.ContainsFunc(b.Shortages, func(s Shortage) bool {
			return s.Floor == x.Placement.Cell.FloorID && !s.Short && s.Day == townDay(tick)
		}) {
			saved -= b.minutesOf(p, seededNumber{"ward shortage", 3, 5})
		}
		x.WardUntil = max(tick+1, x.WardUntil-saved)
		b.Entities[p] = x
	case "ward_visit":
		b.warmTo(p, id)
		e.WardVisitor = p
		e.WardVisitUntil = tick + b.minutesOf(id, seededNumber{"ward visit", 12, 35})
	case "ward_ask":
		e.WardAsked = p
	case "ward_round":
		b.finishRound(ev) // ward_round.go
	case "ward_carry":
		e.HelpingToWard = p
	}
	return e
}
func (b *Town) escort(p string) string {
	for _, id := range b.idsOfKind(Actor) {
		if b.Entities[id].HelpingToWard == p {
			return id
		}
	}
	return ""
}
func (b *Town) wardRound(tick int64) {
	if len(b.Ward) == 0 {
		return
	}
	z := b.publicPlace("hospital")
	keep := make([]string, 0, len(b.Ward))
	for _, p := range b.Ward {
		e := b.Entities[p]
		if z != nil && !e.Dead && e.Placement.Cell.FloorID == z.FloorID {
			if tick < e.WardUntil {
				keep = append(keep, p)
				continue
			}
			if e.Hurt > 0 {
				e.Hurt--
				e.HurtTick = tick
			}
			if e.Hungry {
				e.AteBy = tick + 1
				e.Hungry = false
				e.DaysUnfed = 0
				b.toiletAfterMeal(p, &e, false, tick)
			}
			if e.Exhausted {
				e.Exhausted = false
				e.RestedAt = tick
			}
			if b.needsWard(e) {
				e.WardUntil = tick + b.minutesOf(p, seededNumber{"ward rest", 55, 85})
				e.WardTended = false
				keep = append(keep, p)
				b.Entities[p] = e
				continue
			}
			b.note(p, "ward_recovered", EventPayload{})
		}
		e.WardUntil = 0
		e.WardTended = false
		b.Entities[p] = e
		for _, id := range b.idsOfKind(Actor) {
			v := b.Entities[id]
			if v.WardVisitor == p || v.WardAsked == p {
				v.WardVisitor = ""
				v.WardAsked = ""
				v.WardVisitUntil = 0
				b.Entities[id] = v
			}
		}
	}
	b.Ward = keep
}

func (b *Town) toService(id string, z *Business) (spatialEffect, bool) {
	e := b.Entities[id]
	var r spatialEffect
	var fail *actionFailure
	if b.atHome(e.Placement.Cell) {
		r, fail = b.goOut(id, e)
	} else {
		r, fail = b.goInto(id, e, z.FloorID)
	}
	return r, fail == nil
}

func (b *Town) careTurn(id string) (spatialEffect, bool) {
	e := b.Entities[id]
	if !e.aware() {
		return spatialEffect{}, false
	}
	if e.WardUntil != 0 {
		return spatialEffect{}, true
	}
	if len(b.Ward) == 0 && !b.needsWard(e) && e.HelpingToWard == "" {
		return spatialEffect{}, false
	}
	z := b.publicPlace("hospital")
	if z == nil || e.HeldUntil != 0 || e.WalkWith != nil || b.gameOf(id) != "" || e.Carrying != "" {
		return spatialEffect{}, false
	}
	if e.HelpingToWard != "" {
		return b.toService(id, z)
	}
	here := e.Placement.Cell.FloorID == z.FloorID
	if b.needsWard(e) && (e.Hurt > 0 || b.exhausted(e) || b.famished(id)) && b.check("ward/seek/"+id, uint64(townDay(b.now)), b.rangeFor("ward/reluctance/"+id, 9, 16), e.Hurt, modifier(e.Careful), b.checkedOn(id)) { // Told to by a friend (care_chain.go).
		if !here {
			return b.toService(id, z)
		}
		r, f := b.careAction(id, "be seen")
		return r, f == nil
	}
	if len(b.Ward) == 0 || !b.freeForService(id) {
		return spatialEffect{}, false
	}
	if !here && z.Worker == "" && b.wardCover(z) == id {
		return b.toService(id, z)
	}
	if here && e.WardVisitor != "" && b.wardVisiting() && b.now < e.WardVisitUntil {
		if key := b.heldFlower(id); key != "" && b.Entities[e.WardVisitor].Bonds[id].FlowerDay != townDay(b.now) {
			r, f := b.flowerOffer(id, e.WardVisitor, key, b.flowerKind(b.Entities[key].Name))
			if f == nil {
				return r, true
			}
		}
		return spatialEffect{}, true
	}
	for _, c := range b.careChoices(id) {
		if strings.HasPrefix(c.command, "treat ") || strings.HasPrefix(c.command, "ask ") {
			r, f := b.careAction(id, c.command)
			return r, f == nil
		}
	}
	if b.roundDue(id) { // Every patient seen to, now and then (ward_round.go).
		return b.roundAction(id, "round")
	}
	if !b.wardVisiting() || b.serviceShift(id) != nil {
		return spatialEffect{}, false
	}
	for _, p := range b.Ward {
		if p == e.WardVisitor || !(b.likes(id, p) || b.isFamily(id, p) || e.WardAsked == p) || !b.check("ward/visit/"+id+"/"+p, uint64(townDay(b.now)), b.rangeFor("ward/visit/"+id, 7, 14), modifier(e.Warm), modifier(e.Careful)) {
			continue
		}
		if !here {
			return b.toService(id, z)
		}
		for _, c := range b.careChoices(id) {
			if c.patient == p && strings.HasPrefix(c.command, "visit ") {
				r, f := b.careAction(id, c.command)
				return r, f == nil
			}
		}
	}
	return spatialEffect{}, false
}

// Somebody must actually come past. Follow the helper one ordinary step at
// a time and stop if either person can no longer make the journey.
func (b *Town) wardHelp(id string, e SpatialEntity, tick int64) {
	if e.Dead {
		e.HelpingToWard = ""
		b.Entities[id] = e
		return
	}
	z := b.publicPlace("hospital")
	if z == nil {
		return
	}
	if e.down() && e.WardUntil == 0 && !e.Asleep {
		if e.Placement.Cell.FloorID == z.FloorID {
			b.admit(id, tick)
			return
		}
		if b.escort(id) != "" {
			return
		}
		hurry := 0
		if e.Sinking != nil {
			hurry = urgent
		}
		for _, who := range b.idsOfKind(Actor) {
			w := b.Entities[who]
			if who == b.playerID() || !inReach(w.Placement.Cell, e.Placement.Cell) || !w.aware() || w.HelpingToWard != "" || !b.freeToHelp(who) || w.WardUntil != 0 {
				continue
			}
			if !b.isOfficer(who) && (b.strengthNow(w) < focusedLevel || b.serviceShift(who) != nil || !b.check("ward/help/"+who+"/"+id, uint64(e.HurtTick), b.rangeFor("ward/help/"+who, 7, 13), modifier(w.Warm), modifier(w.Strength), hurry)) {
				continue
			}
			w.HelpingToWard = id
			b.Entities[who] = w
			return
		}
	}
	if p := e.HelpingToWard; p != "" {
		x := b.Entities[p]
		if e.aware() && x.down() && !x.Dead && !x.Asleep && e.HeldUntil == 0 && x.HeldUntil == 0 && x.WardUntil == 0 {
			x.Placement.Cell = e.Placement.Cell
			b.Entities[p] = x
			if x.Placement.Cell.FloorID != z.FloorID {
				return
			}
			b.admit(p, tick)
		}
		e.HelpingToWard = ""
		b.Entities[id] = e
	}
}

// Where there was nobody left to hire, a willing neighbour can cover a
// round. Always check their own hours first, including a second job.
func (b *Town) wardCover(z *Business) string {
	if z.Worker != "" || len(b.Ward) == 0 {
		return ""
	}
	var candidates []string
	for _, who := range b.idsOfKind(Actor) {
		e := b.Entities[who]
		if b.serviceShift(who) == z && e.aware() {
			return ""
		}
		if b.isChild(who) || e.WardUntil != 0 || b.serviceShift(who) != nil || !b.freeForService(who) || b.needsWard(e) {
			continue
		}
		if b.check("ward/cover/"+who, uint64(townDay(b.now)), b.rangeFor("ward/willing/"+who, 6, 12), modifier(e.Careful), modifier(e.Warm)) {
			candidates = append(candidates, who)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	return candidates[b.rangeFor("ward/cover", 0, len(candidates)-1)]
}

// treatGame plays treating a patient as tending's game, "keeping it
// steady": "care treat NAME game" starts it, "care up", "care down" and
// "care hold" are the moves, and "care treat NAME" again leaves it to the
// roll. When it ends, the treatment is given with the game's die
// (job_games.go), so a well-kept patient is skilled care.
func (b *Town) treatGame(id, cmd string) (spatialEffect, bool) {
	e := b.Entities[id]
	q := e.Choice
	live := q.Game != nil && strings.HasPrefix(q.Task, "treat:")
	choice, mode, found := wardChoice{}, "", false
	for _, c := range b.careChoices(id) {
		verb, _, _ := strings.Cut(c.command, " ")
		if verb != "treat" {
			continue
		}
		if strings.EqualFold(cmd, c.command+" game") {
			choice, mode, found = c, "game", true
		}
		if live && q.Task == "treat:"+c.patient {
			if slices.Contains([]string{"up", "down", "hold", "undo"}, strings.ToLower(cmd)) {
				choice, mode, found = c, strings.ToLower(cmd), true
			}
			if strings.EqualFold(cmd, c.command) {
				e.Choice = TaskChoice{} // Back to the roll.
				b.Entities[id] = e
				return spatialEffect{}, false
			}
		}
	}
	if !found {
		return spatialEffect{}, false
	}
	if mode == "game" && live {
		e.Choice = TaskChoice{}
	}
	duty := catalog.Duty{Action: "treat:" + choice.patient, Kind: "tending"}
	who := b.theName(choice.patient)
	if !b.recognizes(id, choice.patient) { // Known only by the bed, as in the command.
		who = b.lineAt("treat-game-bed", "the patient in bed {bed}", map[string]string{"bed": strings.TrimPrefix(choice.command, "treat ")}, wordMoment{person: id, key: "bed", tick: b.now})
	}
	words := catalog.TaskWords{Verb: "look after", Thing: who}
	die, prompt, said, _ := b.jobGameTurn(id, &e, duty, words, mode)
	if mode == "game" && e.Choice.Game != nil { // Its own opening: what's kept steady is the patient's comfort.
		vars := b.jobGameVars(id, e.Choice, words)
		vars["command"] = "care " + choice.command
		prompt = b.lineAt("treat-game-start", "You look after {thing}: their comfort has to stay between {low} and {high}.", vars, wordMoment{person: id, key: "start", tick: b.now}) +
			" " + b.jobGameAsk(id, e.Choice, words) + " " +
			b.lineAt("treat-game-auto", "To leave it to your own judgement, type “{command}” again.", vars, wordMoment{person: id, key: "auto", tick: b.now})
	}
	if prompt != "" {
		return spatialEffect{kind: "actor_waited", message: prompt, entityID: id, entity: e}, true
	}
	msg := strings.TrimSpace(said + " " + b.phrase("ward-treat", "You stop by the ward."))
	return spatialEffect{entityID: id, entity: e, kind: "ward_treat", payload: EventPayload{Target: choice.patient, Die: die}, message: msg}, true
}

// treatGameOptions are the moves of a treatment game going on.
func (b *Town) treatGameOptions(id string) []string {
	q := b.Entities[id].Choice
	if q.Game == nil || !strings.HasPrefix(q.Task, "treat:") {
		return nil
	}
	out := []string{"up", "down", "hold"}
	if q.Game.Prev != nil {
		out = append(out, "undo")
	}
	return out
}

// notWorkGame says a game in someone's choice belongs to another act than
// work: treating a patient, or the funeral papers (undertaker.go).
func notWorkGame(task string) bool {
	return strings.HasPrefix(task, "treat:") || task == papersTask || task == roundTask || task == siteGameTask
}
