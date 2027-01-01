// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// CombatSport is a practice match. Even the spectators, belongings and
// relationships affected by an area spell belong to this private copy.
type CombatSport struct {
	town  *Town
	sides [2][]string
	trial FightTrial
}

func (b *Town) CombatSportAvailable() bool {
	return b != nil && b.brawls() && b.Entities[b.playerID()].aware()
}

func (b *Town) StartCombatSport(size int, tick int64) (*CombatSport, error) {
	if !b.CombatSportAvailable() || size < 2 || size > 5 {
		return nil, fmt.Errorf("choose two to five a side in a Brawler town")
	}
	data, err := b.Snapshot()
	if err != nil {
		return nil, err
	}
	var copy townSnapshot
	if err = json.Unmarshal(data, &copy); err != nil {
		return nil, err
	}
	t := copy.Town
	t.practiceSide = map[string]int{}
	me := t.playerID()
	home := t.homeOf(me)
	if home == nil {
		return nil, fmt.Errorf("no practice street here")
	}
	t.now = tickAt(2+townDay(tick), noonMinute)
	t.Fights, t.Reactions, t.Callouts = nil, nil, nil
	var pool []string
	for _, id := range t.Residents() {
		if id != me && !t.isChild(id) && !t.Entities[id].Dead && t.isTownsfolk(id) && !slices.Contains(pool, id) {
			pool = append(pool, id)
		}
	}
	if len(pool) == 0 {
		return nil, fmt.Errorf("no grown-ups for practice")
	}
	game := &CombatSport{town: t, trial: FightTrial{Winner: -1, Powers: map[string]int{}, Moves: map[string]int{}, Blows: map[string]int{}, Harm: map[string]int{}}}
	start := int(seededSample(t.Seed, "combat sport", uint64(tick)) % uint64(len(pool)))
	near := home.Outside
	far, _, ok := t.routeStep(near, func(c CellPosition) bool {
		return c.FloorID == near.FloorID && t.outdoors(c) && !t.frontDoorway(c) && c != near
	})
	if !ok {
		far = near
	}
	// Line up opposing pairs on neighbouring stretches of the street.
	pairs := [][2]CellPosition{{near, far}}
	used := map[CellPosition]bool{near: true, far: true}
	// Reserve an opening for the player's first move.
	for _, dir := range []Direction{North, East, South, West} {
		at, _ := near.neighbor(dir)
		if !used[at] && t.isFloorCell(at) && !t.frontDoorway(at) {
			used[at] = true
			break
		}
	}
	for n := 0; n < len(pairs) && len(pairs) < size; n++ {
		for _, dir := range []Direction{North, East, South, West} {
			a, _ := pairs[n][0].neighbor(dir)
			z, _ := pairs[n][1].neighbor(dir)
			if !used[a] && !used[z] && t.isFloorCell(a) && t.isFloorCell(z) && !t.frontDoorway(a) && !t.frontDoorway(z) {
				pairs = append(pairs, [2]CellPosition{a, z})
				used[a], used[z] = true, true
			}
		}
	}
	// A narrow street may only have space lengthwise. Extend the
	// line in either direction, keeping each opponent within reach.
	for n := 0; n < len(pairs) && len(pairs) < size; n++ {
		for _, at := range pairs[n] {
			for _, dir := range []Direction{North, East, South, West} {
				a, _ := at.neighbor(dir)
				z, _ := a.neighbor(dir)
				if !used[a] && !used[z] && t.isFloorCell(a) && t.isFloorCell(z) && !t.frontDoorway(a) && !t.frontDoorway(z) {
					pairs = append(pairs, [2]CellPosition{a, z})
					used[a], used[z] = true, true
				}
			}
		}
	}
	if near == far || len(pairs)*4 < size {
		return nil, fmt.Errorf("there isn't room for this match")
	}
	for i := 0; i < 2*size; i++ {
		id := me
		if i > 0 {
			id = pool[(start+i-1)%len(pool)]
			if i > len(pool) {
				// Small villages can field a full team with named arcade doubles.
				e := t.Entities[id]
				id = fmt.Sprintf("%ssport-%d", t.worldPrefix(), i)
				e.Name = fmt.Sprintf("%s (double %d)", e.Name, (i-1)/len(pool))
				e.IdentityName = ""
				t.Entities[id] = e
			}
		}
		side := i % 2
		t.practiceSide[id] = side + 1
		game.sides[side] = append(game.sides[side], id)
		e := t.Entities[id]
		t.readyForTrial(id, TrialFighter{Strength: e.Strength, Coordination: e.Coordination, Perception: e.Perception, Intellect: e.Intellect, Fighting: e.Fighting, Magic: e.Magic, Warm: e.Warm}, pairs[(i/2)%len(pairs)][side])
	}
	game.setCover()
	return game, nil
}

// Use the ordinary cover rule. Give each team an empty crate on a
// free street square in the practice copy only, away from doorways.
func (g *CombatSport) setCover() {
	b := g.town
	taken := b.blockedByPeople()
	for side, team := range g.sides {
	placed:
		for _, id := range team {
			from := b.Entities[id].Placement.Cell
			for _, dir := range []Direction{North, East, South, West} {
				at, _ := from.neighbor(dir)
				if taken[at] || !b.isFloorCell(at) || b.frontDoorway(at) {
					continue
				}
				key := fmt.Sprintf("%spractice-crate-%d", b.worldPrefix(), side)
				if _, exists := b.Entities[key]; exists {
					break placed
				}
				b.Entities[key] = SpatialEntity{Kind: Container, Name: []string{"red crate", "blue crate"}[side], ProvidesCover: true, Placement: Placement{Cell: at}}
				taken[at] = true
				break placed
			}
		}
	}
}

// Duck behind nearby cover while recovering from ranged attacks.
// Stay up to defend at arm's length and come out to act next round.
func (g *CombatSport) takeCover(id, foe string) (Event, bool) {
	b := g.town
	e := b.Entities[id]
	if e.HiddenBehind != "" || b.flying(id) || b.nearFoe(id, foe) {
		return Event{}, false
	}
	f := b.fighter(id, e)
	if f.Health*2 > b.mostHealth() && (!b.spells() || f.Kind == kindSlop || 2*f.Shield > mostShield(f.Kind)) {
		return Event{}, false
	}
	for _, cover := range b.containersOn(e.Placement.Cell.FloorID) {
		if !b.canHideBehind(e, cover) {
			continue
		}
		p := Proposal{Scope: Scope{WorldID: b.WorldID, TimelineID: "main"}, Action: ActionHide, Args: ActionArgs{Target: cover}}
		if effect, fail := b.resolveSpatial(id, p); fail == nil {
			g.trial.Moves["hid"]++
			return b.trialDone(id, f, p, effect, &g.trial), true
		}
	}
	return Event{}, false
}

// Squares draws the match from the player's point of view. The real
// street and its passers-by stay outside the practice match.
func (g *CombatSport) Squares() (SquareView, error) {
	b := g.town
	view, err := b.Squares(Scope{WorldID: b.WorldID, TimelineID: "main"}, b.playerID())
	if err != nil {
		return SquareView{}, err
	}
	for _, row := range view.Squares {
		for i := range row {
			row[i].Things = slices.DeleteFunc(row[i].Things, func(t ObservedThing) bool {
				return t.Kind == string(Actor) && b.practiceSide[t.Ref] == 0
			})
			for j := range row[i].Things {
				t := &row[i].Things[j]
				if t.Kind == string(Actor) && t.Detail != DetailYou {
					t.Look = "teammate"
					if b.practiceSide[t.Ref] == 2 {
						t.Look = "opponent"
					}
				}
			}
		}
	}
	return view, nil
}

type SportMove struct {
	Action             ActionKind
	Body, Target, Name string
}

func (g *CombatSport) Standing() (round int, teams [2][]string, self string) {
	b := g.town
	for side, ids := range g.sides {
		for _, id := range ids {
			if !b.Entities[id].down() {
				teams[side] = append(teams[side], b.theName(id))
			}
		}
	}
	return g.trial.Rounds, teams, b.StandingInFight(b.playerID())
}

func (g *CombatSport) plan(move SportMove) (Proposal, spatialEffect, *actionFailure) {
	b := g.town
	p := Proposal{Scope: Scope{WorldID: b.WorldID, TimelineID: "main"}, Action: move.Action, Args: ActionArgs{Target: move.Target, Body: move.Body}}
	if move.Action == ActionMove {
		p.Args = ActionArgs{Direction: Direction(move.Body)}
	}
	effect, fail := b.resolveSpatial(b.playerID(), p)
	return p, effect, fail
}

func (g *CombatSport) Moves() []SportMove {
	b := g.town
	me := b.playerID()
	if b.Entities[me].down() {
		return []SportMove{{Action: ActionWait}}
	}
	var moves []SportMove
	add := func(action ActionKind, target, body string) {
		m := SportMove{Action: action, Target: target, Body: body}
		if target != "" {
			m.Name = b.theName(target)
		}
		if _, _, fail := g.plan(m); fail == nil {
			moves = append(moves, m)
		}
	}
	for _, id := range g.sides[1] {
		if b.Entities[id].down() {
			continue
		}
		add(ActionAttack, id, "")
		add(ActionAttack, id, heavyBlow)
		if b.spells() {
			add(ActionCast, id, "")
			add(ActionPower, id, "")
		}
		if !inReach(b.Entities[id].Placement.Cell, b.Entities[me].Placement.Cell) {
			add(ActionApproach, id, "")
		}
	}
	for _, cover := range b.containersOn(b.Entities[me].Placement.Cell.FloorID) {
		if b.canHideBehind(b.Entities[me], cover) {
			add(ActionHide, cover, "")
		}
	}
	add(ActionDefend, "", "")
	if b.spells() {
		add(ActionPower, "", "")
		add(ActionLand, "", "")
		for _, kind := range append(slices.Clone(magicKinds), kindSlop) {
			add(ActionSwitch, "", kind)
		}
	}
	for _, d := range []Direction{North, East, South, West} {
		add(ActionMove, "", string(d))
	}
	add(ActionWait, "", "")
	return moves
}

// Each team starts together. When distances tie, look across at the
// corresponding opponent first instead of piling onto the first name.
func (g *CombatSport) opponent(side, slot int) string {
	ids := g.sides[1-side]
	b, id := g.town, g.sides[side][slot]
	order := slices.Concat(ids[slot:], ids[:slot])
	var seen []string
	for _, foe := range order {
		if !b.Entities[foe].aware() || !b.seesPerson(id, foe) {
			continue
		}
		if g.trial.Rounds > 1 && b.flanked(foe, id) && b.flying(id) == b.flying(foe) {
			return foe
		}
		seen = append(seen, foe)
	}
	if len(seen) == 0 {
		// Keep approaching across a bend. Strikes and spells still require sight.
		return b.nearestUp(id, order)
	}
	return b.nearestUp(id, seen)
}

// A close fighter can step beside a visible opponent already engaged
// by a teammate. Test the position on a copy before committing the move.
func (g *CombatSport) flankStep(side int, id, foe string) (spatialEffect, bool) {
	b := g.town
	e := b.Entities[id]
	if b.nearFoe(id, foe) || b.flying(id) || b.spells() && e.Magic > e.Fighting && !b.quickened(id) {
		return spatialEffect{}, false
	}
	for _, enemy := range g.sides[1-side] {
		if !b.Entities[enemy].aware() || b.flying(enemy) || manhattanDistance(e.Placement.Cell, b.Entities[enemy].Placement.Cell) != 2 || !b.seesPerson(id, enemy) {
			continue
		}
		for _, d := range []Direction{North, East, South, West} {
			at, _ := e.Placement.Cell.neighbor(d)
			if !inReach(at, b.Entities[enemy].Placement.Cell) || b.frontDoorway(at) {
				continue
			}
			step, fail := b.move(id, e, d)
			if fail != nil || step.entity.Placement.Cell != at {
				continue
			}
			next := *b
			next.Entities = maps.Clone(b.Entities)
			next.Entities[id] = step.entity
			if next.flanked(enemy, id) {
				return step, true
			}
		}
	}
	return spatialEffect{}, false
}

func (g *CombatSport) takeTurn(side int, id, foe string) Event {
	b := g.town
	if event, ok := g.takeCover(id, foe); ok {
		return event
	}
	if step, ok := g.flankStep(side, id, foe); ok {
		b.Entities[id] = step.entity
		g.trial.Moves[TrialWalked]++
		g.trial.Moves["flank step"]++
		return Event{ActorID: id, Kind: step.kind, Payload: step.payload}
	}
	// A grounded fist cannot hit a flyer. Guard rather than losing
	// the turn when there is no valid attack.
	if b.nearFoe(id, foe) && (!b.seesPerson(id, foe) || b.flying(id) != b.flying(foe)) {
		p := b.brawlMove(id, foe)
		if !b.seesPerson(id, foe) || p.Action == ActionAttack && !b.shoots(id, foe) {
			guard := Proposal{Action: ActionDefend, Scope: Scope{WorldID: b.WorldID, TimelineID: "main"}}
			if e, fail := b.resolveSpatial(id, guard); fail == nil {
				return b.trialDone(id, b.fighter(id, b.Entities[id]), guard, e, &g.trial)
			}
		}
	}
	return b.trialTurn(id, foe, &g.trial)
}

// Play advances only the match clock. The same opponents and allies
// keep playing after a knockout, with the player free to watch or leave.
func (g *CombatSport) Play(move SportMove) (string, bool, error) {
	b := g.town
	me := b.playerID()
	if g.trial.Winner != -1 || g.trial.Rounds >= mostTrialRounds || !slices.Contains(g.Moves(), move) {
		return "", false, fmt.Errorf("choose a current practice move")
	}
	line := ""
	if !b.Entities[me].down() {
		p, effect, fail := g.plan(move)
		if fail != nil {
			return "", false, fmt.Errorf("%s", fail.message)
		}
		line = effect.message
		b.trialDone(me, b.fighter(me, b.Entities[me]), p, effect, &g.trial)
	}
	g.trial.Rounds++
	for side, ids := range g.sides {
		for slot, id := range ids {
			if id == me || b.Entities[id].down() {
				continue
			}
			if foe := g.opponent(side, slot); foe != "" {
				wasVisible := b.seesPerson(me, id)
				event := g.takeTurn(side, id, foe)
				if event.ActorID == "" {
					continue
				}
				visible := b.seesPerson(me, id)
				if event.Kind == "actor_hid" && wasVisible {
					line += "\n" + capitalize(b.theName(id)) + " ducks behind the " + b.Entities[event.Payload.Target].Name + "."
				}
				if event.Kind == "actor_moved" && visible {
					line += "\n" + capitalize(b.theName(id)) + " moves in to flank."
				}
				if words := b.brawlWitness(me, visible, event); words != "" {
					line += "\n" + words
				}
				if event.Payload.Blow != nil {
					if event.Payload.Target == me {
						line += "\n" + b.struckMessage(event)
					} else if visible && b.seesPerson(me, event.Payload.Target) {
						line += "\n" + b.seenFightMessage(event)
					}
				}
			}
		}
	}
	b.now++
	for side, ids := range g.sides {
		if b.nearestUp(me, ids) == "" {
			g.trial.Winner = 1 - side
			return line, true, nil
		}
	}
	return line, g.trial.Rounds >= mostTrialRounds, nil
}
