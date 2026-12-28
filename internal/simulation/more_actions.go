// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"maps"
	"slices"
)

// moreActions offers what a player could type but no menu listed
// (docs/plans/terminal.md, "The action button"): fighting, the law, lessons,
// an accusation, the station's keepsake, a game's answer, and what a pack adds
// to do. They come last, so they don't renumber the others, and each is only
// offered when it would be allowed now.
func (b *Town) moreActions(view Observation, add, offer func(ActionKind, ActionArgs)) {
	id := view.ObserverID
	e := b.Entities[id]
	offer(ActionShout, ActionArgs{})
	offer(ActionTrain, ActionArgs{})
	offer(ActionJoinLaw, ActionArgs{})
	if _, _, _, on := b.shiftHere(id, b.now); on && len(b.tasksInReach(id)) > 0 {
		add(ActionWork, ActionArgs{Until: "shift"}) // Only during the shift: week.go.
	}
	if b.Keepsake != "" && b.Deed != nil && id == b.playerID() {
		add(ActionTurnBack, ActionArgs{}) // rewind.go
		offer(ActionRefuse, ActionArgs{})
	}
	if g := b.Football; g != nil && g.Phase == "ask" && g.Asked == id {
		add(ActionFootball, ActionArgs{Body: "no"})
	}
	if e.aware() && !e.down() && e.HeldUntil == 0 && (e.BusyWith == "" || e.BusyUntil < b.now) {
		for _, key := range slices.Sorted(maps.Keys(b.Rules.Activities)) {
			if b.Rules.Activities[key].Minutes > 0 {
				offer(ActionKind("activity-"+key), ActionArgs{}) // A show needs a stage, and a room an inn.
			}
		}
	}
	if b.cabinetOffered(id) {
		for _, g := range b.JobArcadeGames() {
			add(ActionCabinet, ActionArgs{Body: g.Key}) // job_cabinet.go
		}
	}
	if b.canTakeClass(id) {
		add(ActionClass, ActionArgs{}) // hall_class.go
	}
	if b.canStargaze(id) {
		add(ActionStargaze, ActionArgs{}) // night_sky.go
	}
	if b.canRentStall(id) { // market_stall.go
		add(ActionStall, ActionArgs{})
	}
	if b.mayTakeTurn(id) { // fireside.go
		add(ActionStory, ActionArgs{})
		add(ActionSong, ActionArgs{})
	}
	if b.maySwim(id) { // swimming.go
		add(ActionSwim, ActionArgs{})
		add(ActionSwim, ActionArgs{Body: diveBody})
	}
	offer(ActionWalkWith, ActionArgs{Body: "part"}) // walk_together.go
	if b.brawls() {
		offer(ActionDefend, ActionArgs{}) // brawl.go
		if e := b.Entities[id]; e.BrokeIn != "" && e.Finds < mostFinds {
			offer(ActionRansack, ActionArgs{}) // brawl_burglars.go
		}
		if b.canOpenChest(id) { // brawl_chests.go
			offer(ActionOpenChest, ActionArgs{Body: chestForce})
			if b.lockpickOf(id) != "" {
				offer(ActionOpenChest, ActionArgs{Body: chestPick})
			}
		}
		if b.Entities[id].Demand != nil { // brawl_rackets.go
			offer(ActionPayUp, ActionArgs{})
			offer(ActionRefuse, ActionArgs{})
		}
		if b.canEnterRing(id) {
			offer(ActionEnterRing, ActionArgs{}) // brawl_ring.go
		}
		if b.inBout(id) {
			offer(ActionGiveIn, ActionArgs{})
		}
		if b.trades() && b.officerBeside(id) != "" {
			for _, who := range b.Entities[id].KnowsInTrade {
				offer(ActionInform, ActionArgs{Target: b.Entities[who].Name}) // brawl_trade.go
			}
		}
		if b.makes(id) {
			offer(ActionGetOn, ActionArgs{}) // brawl_trade.go
		}
		if b.canSmash(id) {
			offer(ActionSmash, ActionArgs{}) // brawl_rackets.go
		}
		if b.gangOf(id) >= 0 {
			offer(ActionLeaveGang, ActionArgs{}) // brawl_join.go
		}
		if b.canGrab(id) {
			offer(ActionGrab, ActionArgs{}) // brawl_hand.go
		}
		b.magicOptions(view, b.underAttack(id), offer)
	}
	offer(ActionRun, ActionArgs{}) // running.go
	offer(ActionRun, ActionArgs{Body: "stop"})
	for _, t := range view.Targets {
		if b.Entities[t.Ref].Kind == Door && b.canBreakIn(id, t.Ref) {
			offer(ActionBreakIn, ActionArgs{Target: t.Ref}) // brawl_burglars.go
			if b.lockpickOf(id) != "" {
				offer(ActionPickLock, ActionArgs{Target: t.Ref}) // brawl_locks.go
			}
		}
		if b.Entities[t.Ref].Kind != Actor {
			continue
		}
		args := ActionArgs{Target: t.Ref}
		offer(ActionTrain, args)
		if b.canGoAlong(id, t.Ref) {
			offer(ActionGoAlong, args) // teeth.go
		}
		offer(ActionWalkWith, args)
		offer(ActionWalkWith, ActionArgs{Target: t.Ref, Body: "run"})
		offer(ActionArrest, args)
		for _, weapon := range b.weaponsKnownTo(view) {
			for _, place := range []string{PlaceStreet, PlaceHome} {
				offer(ActionAccuse, ActionArgs{Target: t.Ref, Place: place, Weapon: weapon})
			}
		}
		offer(ActionAttack, args)
		if b.canJoin(id, t.Ref) {
			offer(ActionJoinGang, args) // brawl_join.go
		}
		if b.brawls() && b.Entities[t.Ref].Kind == Actor {
			offer(ActionTail, args) // brawl_tails.go
			if b.canFace(id, t.Ref) {
				offer(ActionFaceOne, args)
			}
		}
		b.offerCoaching(id, t.Ref, offer) // coaching.go
		if b.canDance(id, t.Ref) {
			offer(ActionDance, args) // hall_dance.go
		}
		if b.canStargazeWith(id, t.Ref) {
			offer(ActionStargaze, args) // night_sky.go
		}
		if b.canRace(id, t.Ref) {
			offer(ActionRace, args) // swimming.go
		}
		if b.canTip(id, t.Ref) {
			offer(ActionTip, args) // hobby_earnings.go
		}
		if b.canBet(id, t.Ref) {
			offer(ActionBet, ActionArgs{Target: t.Ref, Body: "1"}) // brawl_ring.go
		}
		if b.canLean(id, t.Ref) {
			offer(ActionLean, args) // brawl_rackets.go
		}
		b.offerTrade(id, args, offer) // brawl_trade.go
		if b.canPick(id, t.Ref) {
			offer(ActionPickPocket, args) // brawl_pockets.go
		}
		if b.knowsFence(id) && b.fence() == t.Ref && b.canAskPicks(id, t.Ref) {
			offer(ActionAskPicks, args) // brawl_locks.go
		}
		if b.canRob(id, t.Ref) {
			offer(ActionRob, args) // brawl_town.go
		}
		if b.spells() {
			offer(ActionCast, args) // brawl_magic.go
			if b.underAttack(id) {
				offer(ActionPower, args) // Beside them at once, for electric.
			}
		}
		if b.brawls() && (b.underAttack(id) || b.boxing(id, t.Ref)) {
			offer(ActionAttack, ActionArgs{Target: t.Ref, Body: heavyBlow}) // Once there's a fight on (brawl.go).
		}
	}
}

// weaponsKnownTo names the things that could have been the weapon which this
// person can see now or remembers. The rest can still be named by typing, so
// the list gives nothing away.
func (b *Town) weaponsKnownTo(view Observation) []string {
	if m := b.Mystery; m == nil || !m.Found || m.Solved != "" || m.Escaped || m.Outcome != "" {
		return nil
	}
	var names []string
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		w := b.Entities[id]
		if w.Weapon == "" || slices.Contains(names, w.Name) {
			continue
		}
		if view.hasTarget(id) || slices.Contains(b.Entities[view.ObserverID].Noticed, id) ||
			slices.ContainsFunc(b.Notebooks[view.ObserverID], func(n NotebookEntry) bool { return n.Target == id || n.Subject == id }) {
			names = append(names, w.Name)
		}
	}
	return names
}

// GameChoice is one thing to do at a card table now: how it reads, and what
// follows the game's name to choose it.
type GameChoice struct {
	Action      ActionKind
	Body, Label string
}

// GameChoices lists what this person can choose at their card table, by the
// rules that play it, or nothing when no choice is theirs.
func (b *Town) GameChoices(id string) []GameChoice {
	var choices []euchreChoice
	action := ActionCards
	switch g, t := b.Euchre, b.Bridge; {
	case g != nil && g.Phase == "ask" && g.Asked == id:
		return []GameChoice{{action, "yes", b.phrase("euchre-yes", "Yes, deal me in.")}, {action, "no", b.phrase("euchre-no", "Not just now.")}}
	case g != nil && g.seatOf(id) >= 0:
		if seat := g.seatOf(id); g.Phase != "over" && g.Phase != "left" && g.Seats[g.Turn] == id && !g.sittingOut(seat) {
			choices = b.euchreChoices(g, seat)
		}
	case t != nil && t.seatOf(id) >= 0:
		action = ActionBridge
		if t.Phase != "over" && t.Phase != "left" && t.chooser() == t.seatOf(id) {
			choices = b.bridgeChoices(t, t.seatOf(id))
		}
	}
	if p := b.Poker; p != nil && len(choices) == 0 && p.seatOf(id) >= 0 && p.Phase != "over" {
		action, choices = ActionPoker, b.pokerChoices(p, p.seatOf(id))
	}
	if extra := b.tableGameChoices(id); len(extra) > 0 {
		return extra
	}
	if len(choices) == 0 {
		return nil
	}
	var out []GameChoice
	for _, c := range b.withAuto(choices) {
		out = append(out, GameChoice{action, c.Token, cmp.Or(c.Label, c.Token)})
	}
	return out
}
