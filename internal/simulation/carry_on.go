// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Carrying on as someone else (docs/plans/mods.md, "A brawler's pack";
// owner, 27 December 2026). Alive, the player can become somebody else in
// town whenever they've their hands free, and the one they were lives on as
// anyone does: their home, their work, their friends and what they know. When the player dies the town goes on without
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

// keepsPrivate is out of a hundred: how many innocent people can't be played
// during a mystery either.
var (
	keepsPrivate = seededNumber{"keeps private", 8, 16}
	fewestKept   = seededNumber{"fewest kept private", 2, 3} // However small the town.
)

var switchIDs = []string{"switch-done", "fail-switch-busy", "fail-switch-who", "fail-switch-them"}

// carriesOn reports whether someone could be played from here on: anyone
// grown who lives here, but for the workplace's own staff and the law, whose
// days the town runs.
func (b *Town) carriesOn(id string) bool {
	return b.playable(id) && !b.notForPlaying()[id]
}

// playable is carriesOn, but for anyone kept back while a crime's unsolved.
func (b *Town) playable(id string) bool {
	e := b.Entities[id]
	return id != b.playerID() && b.isTownsfolk(id) && e.Kind == Actor && !e.Dead && !e.Gone && !b.isChild(id) && !b.isStaffMember(id) && !b.staffPerson(id) && !b.isOfficer(id) && e.Placement.HolderID == "" && b.homeOf(id) != nil
}

// notForPlaying is who can't be played while a crime's unsolved: whoever did
// it, whoever it's done to, and by the seed some others, always a few of them
// however small the town, so that being refused gives nobody away.
func (b *Town) notForPlaying() map[string]bool {
	m := b.Mystery
	if m == nil || m.over() {
		return nil
	}
	kept := map[string]bool{m.Culprit: true, m.Victim: true}
	var rest []string
	innocent := 0
	for _, id := range b.sortedActors() {
		switch {
		case kept[id] || !b.playable(id):
		case b.chance("carry-on/private/"+id, 0, 100, int64(b.number(keepsPrivate))):
			kept[id] = true
			innocent++
		default:
			rest = append(rest, id)
		}
	}
	slices.SortStableFunc(rest, func(a, z string) int {
		return cmp.Compare(seededSample(b.Seed, "carry-on/kept/"+a, 0), seededSample(b.Seed, "carry-on/kept/"+z, 0))
	})
	for _, id := range rest[:min(len(rest), max(0, b.number(fewestKept)-innocent))] {
		kept[id] = true
	}
	return kept
}

// selfOf is whose seeded nature someone has: their own, unless the player has
// changed places with people, when each keeps what was theirs from the start.
func (b *Town) selfOf(id string) string {
	if len(b.Lives) == 0 {
		return id
	}
	me := b.playerID()
	for i := len(b.Lives) - 1; i >= 0; i-- { // Back through the changes.
		switch id {
		case me:
			id = b.Lives[i]
		case b.Lives[i]:
			id = me
		}
	}
	return id
}

// selfKey is a seeded draw's key with everyone in it as selfOf has them, so
// that people's birthdays, habits and tastes go with them.
func (b *Town) selfKey(key string) string {
	if len(b.Lives) == 0 {
		return key
	}
	ids := append([]string{b.playerID()}, b.Lives...)
	var out strings.Builder
	for i := 0; i < len(key); {
		found := ""
		if i == 0 || !idPart(key[i-1]) {
			for _, id := range ids {
				if end := i + len(id); strings.HasPrefix(key[i:], id) && (end == len(key) || !idPart(key[end])) {
					found = id
					break
				}
			}
		}
		if found == "" {
			out.WriteByte(key[i])
			i++
			continue
		}
		out.WriteString(b.selfOf(found))
		i += len(found)
	}
	return out.String()
}

// idPart reports whether a letter could be part of a longer ID.
func idPart(c byte) bool {
	return c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// CarryOnChoices are the people the dead player can carry on as, those they
// were closest to first. Nil while they live.
func (b *Town) CarryOnChoices() []string {
	if !b.Entities[b.playerID()].Dead {
		return nil
	}
	return b.liveAsChoices()
}

// SwitchNames are the people the living player could be instead, whom they
// know by name, those they're closest to first. None while their hands are
// full.
func (b *Town) SwitchNames() []string {
	me := b.playerID()
	if b.Entities[me].Dead || !b.maySwitch() {
		return nil
	}
	var out []string
	for _, id := range b.liveAsChoices() {
		if b.knowsGreeting(me, id) && b.freeToBe(id) && len(out) < carryOnShown {
			out = append(out, b.Entities[id].Name)
		}
	}
	return out
}

// maySwitch reports whether the living player is free to be somebody else:
// not in a fight, a cell, a game, the middle of something or on a walk with
// somebody.
func (b *Town) maySwitch() bool {
	id := b.playerID()
	e := b.Entities[id]
	return e.aware() && !e.down() && b.freeToBe(id) && !b.residentBusy(id, b.now)
}

// freeToBe reports whether nobody else is counting on someone this minute.
func (b *Town) freeToBe(id string) bool {
	e := b.Entities[id]
	return e.HeldUntil == 0 && b.gameOf(id) == "" && !b.inBout(id) && e.WalkWith == nil && e.WalkAsked == nil && e.OutTogether == nil && e.Tailing == nil && e.Sinking == nil && e.Cabinet == nil &&
		!slices.ContainsFunc(b.Fights, func(f Fight) bool { return (f.Attacker == id || f.Victim == id) && b.now-f.Tick <= 3 })
}

// liveAsChoices is everyone who could be played, closest to the player first.
func (b *Town) liveAsChoices() []string {
	me := b.playerID()
	var out []string
	kept := b.notForPlaying()
	for _, id := range b.sortedActors() {
		if b.playable(id) && !kept[id] {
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
	if actorID != town.playerID() {
		return reject("action_unavailable", "Only the player can be somebody else.")
	}
	alive := !town.Entities[actorID].Dead
	if alive && !town.maySwitch() {
		return reject("action_unavailable", town.phrase("fail-switch-busy", "Finish what you're in the middle of first, or rest a minute. Then you can be somebody else."))
	}
	target := p.Args.Target
	if p.ByName {
		target = town.carryOnNamed(target)
	}
	if alive && target == "" {
		return reject("action_unavailable", town.phrase("fail-switch-who", "Nobody grown who lives here goes by that name, or more than one does. Give their whole name."))
	}
	if alive && (!town.carriesOn(target) || !town.freeToBe(target)) {
		return reject("action_unavailable", town.phrase("fail-switch-them", "You can't be them just now. Pick somebody else, or try later."))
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
	said := back.packLine("brawl-carry-on", "You're {name} now, of {address}, and {late} is dead.")
	if alive {
		said = back.phrase("switch-done", "You're {name} now, of {address}. {late} lives on in town, and gets on with things without you.")
	}
	result.Message = fillVars(said,
		map[string]string{"name": back.Entities[actorID].IdentityName, "address": back.Address(actorID), "late": late})
	return result, &Transition{State: State{Clock: &next, Town: back}, Scene: scene, Events: events}
}

// carryOnNamed is the grown-up a typed name means: all of it, or a first
// name only one of them has.
func (b *Town) carryOnNamed(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	first := ""
	who := b.liveAsChoices()
	if !b.Entities[b.playerID()].Dead { // Anyone grown, so that a refusal can say which it is.
		who = slices.DeleteFunc(b.sortedActors(), func(id string) bool { return id == b.playerID() || b.isChild(id) || b.Entities[id].Dead })
	}
	for _, id := range who {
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
	n.PlayerJob, n.PlayerWork = "", nil // Each has their own work.
	if j := now.Contract; j != nil && j.Floor == n.InteriorID {
		n.PlayerJob, n.PlayerWork = j.Role, &j.Duty
	}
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
	var out bytes.Buffer
	for i := 0; i < len(data); {
		swapped := false
		for _, pair := range [2][2]string{{a, z}, {z, a}} {
			end := i + len(pair[0])
			if end <= len(data) && string(data[i:end]) == pair[0] && (i == 0 || !idPart(data[i-1])) && (end == len(data) || !idPart(data[end])) {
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
	if len(b.Lives) == 0 && (b.Home == nil || !b.Home.Vacant && !b.Home.given()) {
		return b.Home
	}
	return b.homeOf(b.playerID()) // Or they've moved (building_home.go).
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
