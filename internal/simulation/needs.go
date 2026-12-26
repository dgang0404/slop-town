// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Needs and focus (docs/plans/inner-life.md, step 5). Everyone needs some
// things from a day, each weighted for them by their nature and values:
//   - company, from being with someone from beyond their own family: in the
//     same room, or close by on the street. Outgoing people need it most,
//     introverts least.
//   - time to themselves, alone at home. Introverts need it most.
//   - fresh air, out on the street. The curious need it more.
//   - family, with their partner or someone they live with, if they have family.
//     Valuing family raises it.
//   - taking it easy, sitting down. Valuing leisure raises it.
//   - work, at their workplace, if they have a job. Valuing hard work raises it.
//
// A need is met when they're doing what meets it, and it grows again from
// then. Nothing is shown as a number:
//   - Focus is how well someone's needs are met, weighted. The baker's focus
//     tips the day's batch a grade either way.
//   - A strong need (weight 5 or more) left unmet for a day lowers mood a step,
//     at most once an evening.
//   - Townsfolk without a job choose each day's outing by what they need
//     most: the workplace or a shop for company, a walk down the street for fresh
//     air, their partner's home for family, or staying in, for time to
//     themselves or with family at home (outings.go). Ties go to the
//     workplace, where the town gathers.
//   - The player notices their own strongest need after eight hours, as a
//     feeling (“You'd like some company.”), never as a number.
const (
	needCompany  = "company"
	needSolitude = "solitude"
	needAir      = "fresh-air"
	needFamily   = "family"
	needEasy     = "taking-it-easy"
	needWork     = "work"

	metGrain    = 30          // Minutes: a met need is renewed at most this often.
	needCheck   = 21 * 60     // The evening minute when that happens.
	strongNeed  = 5           // A weight from here counts as strong.
	outingHome  = "stay-home" // The outing that isn't one.
	outingWalk  = "walk"      // A walk to the far end of the street.
	outingHike  = "hike"      // A hike out along the trail to its end (hiking.go).
	outingTable = "table"     // A sit at the street's table, for company.
)

// Seeded: each draws its own (seeded_number.go).
var (
	needLowAfter = seededNumber{"need low after", 18 * 60, 30 * 60} // A strong need unmet this long lowers mood.
	needFelt     = seededNumber{"need felt", 6 * 60, 10 * 60}       // The player notices a strong need unmet this long.
)

// needOrder lists the needs.
var needOrder = []string{needCompany, needSolitude, needAir, needFamily, needEasy, needWork}

// The feelings the player notices.
const (
	WantCompany  PerceptionKind = "want_company"
	WantSolitude PerceptionKind = "want_solitude"
	WantAir      PerceptionKind = "want_air"
	WantFamily   PerceptionKind = "want_family"
	WantEase     PerceptionKind = "want_ease"
	WantWork     PerceptionKind = "want_work"
)

var needFeelings = map[string]PerceptionKind{
	needCompany: WantCompany, needSolitude: WantSolitude, needAir: WantAir,
	needFamily: WantFamily, needEasy: WantEase, needWork: WantWork,
}

func (b *Town) hasNeeds() bool { return true }

// hasFamily reports whether someone has a partner or lives with anyone.
func (b *Town) hasFamily(id string) bool {
	h := b.homeOf(id)
	return b.Entities[id].Partner != "" || h != nil && len(h.household()) > 1
}

// hasJob reports whether someone works: at a business, or as one of the workplace's workers.
func (b *Town) hasJob(id string) bool {
	return b.worksShifts(id)
}

// role is a resident's role, such as "baker", or "".
func (b *Town) role(id string) string {
	local, ok := strings.CutPrefix(id, url.PathEscape(b.WorldID)+"/")
	if !ok {
		return ""
	}
	for _, post := range b.staffPosts() {
		if post.LocalID() == local {
			return post.Role
		}
	}
	if slices.Contains(tableRoles, local) {
		return local
	}
	return ""
}

// needWeights is how much someone needs each thing: 0, 1, 2, 5 or 10.
func (b *Town) needWeights(id string) map[string]int {
	e := b.Entities[id]
	w := map[string]int{}
	switch o := e.Outgoing; {
	case o >= outgoingLevel:
		w[needCompany] = 10
	case o > 0 && o <= introvertedLevel:
		w[needCompany], w[needSolitude] = 1, 10
	default:
		w[needCompany], w[needSolitude] = 5, 2
	}
	w[needAir] = 2
	if b.curious(id) {
		w[needAir] = 5
	}
	if b.hasFamily(id) {
		switch {
		case b.holds(id, valueFamily):
			w[needFamily] = 10
		case e.Values[valueFamily] <= -heldValue:
			w[needFamily] = 1
		default:
			w[needFamily] = 5
		}
	}
	w[needEasy] = 2
	if b.holds(id, "leisure") {
		w[needEasy] = 10
	}
	if b.hasJob(id) {
		w[needWork] = 5
		if b.holds(id, "hard-work") {
			w[needWork] = 10
		}
	}
	b.goalWeight(id, w) // A goal leans on a need (goals.go).
	return w
}

// unmet is how long a need has gone unmet, in minutes.
func (b *Town) unmet(id, need string, now int64) int64 {
	return now - b.Entities[id].Met[need]
}

// pressing is how much a need presses now: its weight times how long it's gone unmet.
func (b *Town) pressing(id, need string, now int64) int64 {
	return int64(b.needWeights(id)[need]) * b.unmet(id, need, now)
}

// occupants groups everyone who can be company by floor.
func (b *Town) occupants() map[string][]string {
	occ := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if e := b.Entities[id]; e.aware() {
			occ[e.Placement.Cell.FloorID] = append(occ[e.Placement.Cell.FloorID], id)
		}
	}
	return occ
}

// needsMet lists what someone's doing meets now.
func (b *Town) needsMet(id string, occ map[string][]string) []string {
	e := b.Entities[id]
	at := e.Placement.Cell
	var met []string
	company, family := false, false
	for _, other := range occ[at.FloorID] {
		if other == id || (b.outdoors(at) && manhattanDistance(at, b.Entities[other].Placement.Cell) > closeWatch) {
			continue
		}
		if b.isFamily(id, other) {
			family = true // Family is family; company is someone from beyond your own home.
		} else {
			company = true
		}
	}
	home := b.homeAt(at)
	if company {
		met = append(met, needCompany)
	}
	if home != nil && home == b.homeOf(id) && !slices.ContainsFunc(occ[at.FloorID], func(other string) bool { return other != id }) {
		met = append(met, needSolitude)
	}
	if b.outdoors(at) && !b.inPlace(at, b.InteriorID) {
		met = append(met, needAir)
	}
	if family {
		met = append(met, needFamily)
	}
	if e.Seated {
		met = append(met, needEasy)
	}
	if bz := b.workplaceOf(id); bz != nil && at.FloorID == bz.FloorID || b.isStaffMember(id) && home == nil {
		met = append(met, needWork)
	}
	return met
}

// advanceNeeds meets what each person's doing meets, lowers the mood of
// anyone with a strong need unmet for a day in the evening, and keeps the
// strongest need each person would notice.
func (b *Town) advanceNeeds(tick int64) {
	if !b.hasNeeds() {
		return
	}
	occ := b.occupants()
	evening := b.ClockMinute(tick) == needCheck
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if !e.aware() && !e.Asleep { // Asleep, their needs still count (night.go).
			continue
		}
		for _, need := range b.needsMet(id, occ) {
			if last, ok := e.Met[need]; !ok || tick-last >= metGrain {
				e.Met = maps.Clone(e.Met)
				if e.Met == nil {
					e.Met = map[string]int64{}
				}
				e.Met[need] = tick
			}
		}
		weights := b.needWeights(id)
		felt, strongest, starved := PerceptionKind(""), int64(0), false
		for _, need := range needOrder {
			w := weights[need]
			if w < strongNeed {
				continue
			}
			unmet := tick - e.Met[need]
			if p := int64(w) * unmet; unmet >= b.minutesOf(id, needFelt) && p > strongest {
				felt, strongest = needFeelings[need], p
			}
			starved = starved || unmet >= b.minutesOf(id, needLowAfter)
		}
		e.NeedFelt = felt
		b.Entities[id] = e
		if evening && starved {
			b.react(reaction{who: id, feeling: feelLow, steps: 1})
		}
	}
}

// focus is how well someone's needs are met: +1 focused, −1 distracted, or 0.
// A need met within half a day counts fully, within a day by half.
func (b *Town) focus(id string, now int64) int {
	if !b.hasNeeds() {
		return 0
	}
	total, met := 0, 0
	for need, w := range b.needWeights(id) {
		total += 2 * w
		switch h := b.unmet(id, need, now); {
		case h < 12*60:
			met += 2 * w
		case h < 24*60:
			met += w
		}
	}
	switch {
	case total == 0:
		return 0
	case met*10 >= total*8:
		return 1
	case met*10 <= total*4:
		return -1
	}
	return 0
}

// FocusOf is someone's focus, for developer tools.
func (b *Town) FocusOf(id string, now int64) int { return b.focus(id, now) }

func (b *Town) validNeeds(id string, e SpatialEntity) error {
	if e.Met == nil && e.NeedFelt == "" && e.Outing == "" && e.OutingDay == 0 {
		return nil
	}
	if !b.hasNeeds() || e.Kind != Actor {
		return fmt.Errorf("invalid needs for %q", id)
	}
	for need, tick := range e.Met {
		if !slices.Contains(needOrder, need) || tick < 0 {
			return fmt.Errorf("invalid need %q for %q", need, id)
		}
	}
	if e.NeedFelt != "" && !slices.Contains(slices.Collect(maps.Values(needFeelings)), e.NeedFelt) {
		return fmt.Errorf("invalid felt need for %q", id)
	}
	if (e.Outing == "") != (e.OutingDay == 0) || e.Outing != "" && !b.isTownsfolk(id) && !b.goesOutAfter(id) {
		return fmt.Errorf("invalid outing choice for %q", id)
	}
	return nil
}
