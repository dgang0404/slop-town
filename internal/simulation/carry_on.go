// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Carrying on as someone else (docs/plans/mods.md, "A brawler's pack";
// owner, 27 December 2026). When the player dies the town goes on without
// them, with the grief and the funeral anyone has (passing.go), and the
// player picks someone else who lives there and is them from then on: their
// home, their work, their friends, their quarrels and what they remember.
// Nothing the dead one knew or had comes along.
//
// The person played is always the one called "player". So the two change
// names in the save: whoever is picked becomes "player" wherever the town
// speaks of them, and the dead one takes over the name they had.
const ActionCarryOn ActionKind = "carry_on"

// carryOnShown is how many people the menu offers, those closest to the
// dead one first. Anyone grown can be asked for by name.
const carryOnShown = 9

// carriesOn reports whether someone could be played from here on: anyone
// grown who lives here, but for the workplace's own staff and the law, whose
// days the town runs.
func (b *Town) carriesOn(id string) bool {
	e := b.Entities[id]
	return id != b.playerID() && b.isTownsfolk(id) && e.Kind == Actor && !e.Dead && !e.Gone && !b.isChild(id) && !b.isStaffMember(id) && !b.staffPerson(id) && !b.isOfficer(id) && e.Placement.HolderID == "" && b.homeOf(id) != nil &&
		(b.Mystery == nil || b.Mystery.over() || id != b.Mystery.Culprit)
}

// CarryOnChoices are the people the dead player can carry on as, those they
// were closest to first. Nil while they live.
func (b *Town) CarryOnChoices() []string {
	me := b.playerID()
	if !b.Entities[me].Dead {
		return nil
	}
	var out []string
	for _, id := range b.sortedActors() {
		if b.carriesOn(id) {
			out = append(out, id)
		}
	}
	near := func(id string) int {
		n := b.Entities[me].Affection[id] + b.Entities[id].Affection[me]
		if b.isFamily(id, me) || b.homeOf(id) == b.homeOf(me) {
			n += 2 * maxAffection
		}
		return n
	}
	slices.SortStableFunc(out, func(a, z string) int { return near(z) - near(a) })
	return out
}

// carryOnOptions are all a dead player can do.
func (b *Town) carryOnOptions() []ActionOption {
	who := b.CarryOnChoices()
	var out []ActionOption
	for _, id := range who[:min(len(who), carryOnShown)] {
		out = append(out, ActionOption{Action: ActionCarryOn, Args: ActionArgs{Target: b.Entities[id].Name}})
	}
	return out
}

// CarryOnAsk is what the player is told once they've died.
func (b *Town) CarryOnAsk() string {
	who := b.CarryOnChoices()
	if len(who) == 0 {
		return ""
	}
	return fillVars(b.packLine("brawl-you-died", "That was the end of you. The town goes on, though, and so can you, as somebody else in it. Type “carry on as {name}”, or the name of any grown-up who lives here."),
		map[string]string{"name": b.Entities[who[0]].Name})
}

// carryOn is the turn in which the player becomes someone else.
func (s State) carryOn(scope Scope, lastSequence uint64, actorID string, p Proposal, result Result) (Result, *Transition) {
	town := s.Town
	reject := func(code, message string) (Result, *Transition) {
		result.Status, result.Code, result.Message = "rejected", code, message
		return result, nil
	}
	if actorID != town.playerID() || !town.Entities[actorID].Dead {
		return reject("action_unavailable", town.packLine("fail-carry-on", "You're alive, and yourself. There's nobody else to be."))
	}
	target := p.Args.Target
	if p.ByName {
		target = town.carryOnNamed(target)
	}
	if !town.carriesOn(target) {
		return reject("action_unavailable", town.packLine("fail-carry-on-who", "Nobody grown who lives here goes by that name."))
	}
	next := *s.Clock
	next.draws = maps.Clone(s.Clock.draws)
	if err := next.Advance(1); err != nil {
		return reject("resolution_failed", "The town could not go on.")
	}
	back, err := town.liveAs(target, s.Clock)
	if err != nil {
		return reject("resolution_failed", "The town could not go on.")
	}
	advanced := Event{Scope: scope, ID: eventID(scope, lastSequence+1), Sequence: lastSequence + 1,
		Tick: next.Tick(), Version: contractVersion, RequestID: p.RequestID, ActorID: actorID,
		Engine: "spatial", Kind: "tick_advanced", PayloadVersion: 1, Payload: EventPayload{Delta: 1}}
	events := []Event{advanced, advanced.child(advanced.Sequence+1, actorID, "spatial", "carried_on", EventPayload{Target: target})} // Target: the name the dead one has now.
	scene, err := (State{Clock: &next, Town: back}).Scene(scope, actorID)
	if err != nil {
		return reject("resolution_failed", "The town could not go on.")
	}
	if err := back.Validate(); err != nil {
		return reject("resolution_failed", "The town could not go on.")
	}
	result.Status, result.Observation = "accepted", scene.Observation
	late := back.Entities[target].Name
	result.Message = fillVars(back.packLine("brawl-carry-on", "You're {name} now, of {address}, and {late} is dead."),
		map[string]string{"name": back.Entities[actorID].IdentityName, "address": back.Address(actorID), "late": late})
	return result, &Transition{State: State{Clock: &next, Town: back}, Scene: scene, Events: events}
}

// carryOnNamed is the grown-up a typed name means: all of it, or a first
// name only one of them has.
func (b *Town) carryOnNamed(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	first := ""
	for _, id := range b.CarryOnChoices() {
		full := strings.ToLower(b.Entities[id].Name)
		if full == name {
			return id
		}
		if f, _, _ := strings.Cut(full, " "); f == name {
			if first != "" {
				return ""
			}
			first = id
		}
	}
	return first
}

// liveAs is the town with the player and someone else having changed places
// in it.
func (b *Town) liveAs(id string, clock *Timeline) (*Town, error) {
	data, err := b.Snapshot()
	if err != nil {
		return nil, err
	}
	var saved townSnapshot
	if err := json.Unmarshal(swapNames(data, b.playerID(), id), &saved); err != nil {
		return nil, err
	}
	n, me := saved.Town, b.playerID()
	if n == nil {
		return nil, fmt.Errorf("no town to go on in")
	}
	n.Lives = append(slices.Clone(b.Lives), id)
	now, was := n.Entities[me], n.Entities[id]
	was.Name = was.IdentityName
	was.IdentityName, was.PlayerRole, was.PlayerRoleID = "", "", ""
	was.OutgoingStart = was.Outgoing - was.Grown
	now.IdentityName, now.Name = now.Name, b.Entities[me].Name
	now.PlayerRole, now.PlayerRoleID = n.livedRole(me), LocalRole
	now.OutgoingStart = now.Outgoing - now.Grown
	// What only the one being played has, and what a townsperson was up to.
	was.Places, was.DayVoices, was.Demand, was.PullFeltDay, was.KnownBefore = nil, nil, nil, 0, nil
	now.Outing, now.OutingDay, now.VisitedDay, now.VisitUntil, now.PlotUntil = "", 0, 0, 0, 0
	now.TripKind, now.TripDay, now.TripUntil, now.GoingOut = "", 0, 0, false
	now.SecondOutDay, now.PausedUntil, now.HeartDay, now.HeartFor, now.HeartUntil = 0, 0, 0, "", 0
	now.HelpingFor, now.HelpingDay = "", 0
	n.Entities[me], n.Entities[id] = now, was
	if n.Guide == me {
		n.Guide = ""
	}
	n.Quests = slices.DeleteFunc(n.Quests, func(q Quest) bool { return q.Giver == me })
	// Those who live here know each other, and the lists kept in order still are.
	for other, e := range n.Entities {
		if e.Kind != Actor {
			continue
		}
		slices.Sort(e.Parents)
		if e.SmallTalkWith != "" && (other == me || other == id || e.SmallTalkWith == me || e.SmallTalkWith == id) {
			e.SmallTalkWith, e.SmallTalkSince = "", 0 // They'd broken off, or it was the one now played.
		}
		if other == me || other == id { // How slowly each lets go of people is their own.
			for whom, left := range e.AffectionFade {
				e.AffectionFade[whom] = min(left, n.affectionStepOf(other))
			}
			for whom, left := range e.TrustFade {
				e.TrustFade[whom] = min(left, n.trustStepOf(other))
			}
		}
		e.KnownBefore = nil
		if other != me && n.isTownsfolk(other) && !e.Dead {
			e.KnownBefore = []string{me}
		}
		n.Entities[other] = e
	}
	now = n.Entities[me]
	for other, e := range n.Entities {
		if len(e.KnownBefore) > 0 {
			now.KnownBefore = append(now.KnownBefore, other)
		}
	}
	slices.Sort(now.KnownBefore)
	n.Entities[me] = now
	homes := []*Home{n.Home}
	for i := range n.Homes {
		homes = append(homes, &n.Homes[i])
	}
	for _, h := range homes { // Their doors, by who lives there now.
		if h == nil || h.Door == "" {
			continue
		}
		door := n.Entities[h.Door]
		door.Name = n.doorName(h)
		n.Entities[h.Door] = door
	}
	if data, err = n.Snapshot(); err != nil {
		return nil, err
	}
	return RestoreTown(data, b.WorldID, clock)
}

// swapNames changes two people's IDs for each other in a saved town,
// wherever they stand on their own or inside a longer key.
func swapNames(data []byte, a, z string) []byte {
	part := func(c byte) bool {
		return c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	var out bytes.Buffer
	for i := 0; i < len(data); {
		swapped := false
		for _, pair := range [2][2]string{{a, z}, {z, a}} {
			end := i + len(pair[0])
			if end <= len(data) && string(data[i:end]) == pair[0] && (i == 0 || !part(data[i-1])) && (end == len(data) || !part(data[end])) {
				out.WriteString(pair[1])
				i, swapped = end, true
				break
			}
		}
		if !swapped {
			out.WriteByte(data[i])
			i++
		}
	}
	return out.Bytes()
}

// livedBefore reports whether an ID is now that of someone the player was.
func (b *Town) livedBefore(id string) bool { return slices.Contains(b.Lives, id) }

// livedRole is how the opening would describe someone picked up part way
// through their life: by their work, or as a local.
func (b *Town) livedRole(id string) string {
	if bz := b.workplaceOf(id); bz != nil {
		return b.kindOf(bz).Job
	}
	return "local"
}

// ownHome is where the player lives: the home the game gave them, or, once
// they've carried on as someone else, that person's.
func (b *Town) ownHome() *Home {
	if len(b.Lives) == 0 {
		return b.Home
	}
	return b.homeOf(b.playerID())
}

// livedBed is the bed in the home of someone the player carried on as, or
// the square they're on, if there's none to be seen.
func (b *Town) livedBed(at CellPosition) SpatialEntity {
	h := b.ownHome()
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if e := b.Entities[id]; e.Placement.HolderID == "" && h != nil && h.onFloor(e.Placement.Cell.FloorID) && (e.Kind == Bed || strings.HasSuffix(e.Name, "bed")) && !e.Portable {
			return e
		}
	}
	return SpatialEntity{Name: "bed", Kind: Bed, Placement: Placement{Cell: at}}
}

// townsperson is anyone who has a place in town of their own: the townsfolk,
// and the player once they've carried on as one of them.
func (b *Town) townsperson(id string) bool {
	return b.isTownsfolk(id) || len(b.Lives) > 0 && id == b.playerID()
}

// livedIn reports whether a home is, or was, that of someone the player has
// been, so that its door and floor go by another's name.
func (b *Town) livedIn(h *Home) bool {
	return len(b.Lives) > 0 && slices.ContainsFunc(append([]string{h.Owner}, h.household()...), func(id string) bool { return id == b.playerID() || b.livedBefore(id) })
}

// staffPerson reports whether someone holds one of the workplace's posts.
func (b *Town) staffPerson(id string) bool {
	return slices.ContainsFunc(b.staffPosts(), func(p catalog.StaffPost) bool { return b.worldPrefix()+p.PersonID == id })
}
