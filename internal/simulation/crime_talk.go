// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Talk about crime, with the brawler's pack (docs/plans/mods.md). Whoever
// sees someone robbed, a pocket picked, a door forced, a shop leaned on or
// smashed up remembers it, as they do a blow, and it's news: told unasked,
// passed on, and what they answer when asked about the person or the evening.
// So it's also how a thief nobody else saw is found: a victim who's told who
// it was may go to the law, and an officer who's told goes after them. A gang
// or a family says nothing of its own. The words are plain, or slang by the
// speaker's habit and era (slang.go); the slots are in crime_talk.sql.
const (
	SightRobbery ActionKind = "go_through_pockets" // Seeing someone rob a person lying knocked out.
	SightPick    ActionKind = "pick_pocket"
	SightBreakIn ActionKind = "force_door" // Its Target is the door.
	SightDemand  ActionKind = "demand_money"
	SightSmash   ActionKind = "smash_shop"
)

// lawMinds is how many days after a crime telling the law of it still sends them.
var lawMinds = seededNumber{"law minds a crime", 1, 3}

var crimeTalkIDs = []string{"words-crime_saw_who", "observed-robbery", "observed-pick", "observed-break-in", "observed-demand", "observed-smash", "observed-armed", "observed-bout"}

func crimeSight(a ActionKind) bool {
	switch a {
	case SightRobbery, SightPick, SightBreakIn, SightDemand, SightSmash, SightArmed, SightBout:
		return true
	}
	return false
}

// sawCrime writes a crime down for someone who saw it.
func (b *Town) sawCrime(id string, event Event, target string, what ActionKind) {
	if thief := event.ActorID; id == thief || b.sameGang(id, thief) || b.isFamily(id, thief) || b.Entities[id].Kind != Actor {
		return
	}
	b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: target, Action: what})
}

// wronged is whether a crime was done to someone: to them, or to the home or
// the shop they belong to.
func (b *Town) wronged(id string, fact NotebookEntry) bool {
	if fact.Action != SightBreakIn {
		return fact.Target == id
	}
	_, _, belong, _ := b.placeBehind(fact.Target)
	return slices.Contains(belong, id)
}

// crimePhrase is “Ana Lopez pick your pocket”, for reports, in the words of
// whoever tells it.
func (b *Town) crimePhrase(fact NotebookEntry, who, me, you, teller string) string {
	whose, whom := b.personName(fact.Target)+"'s", b.personName(fact.Target)
	id, line := "observed-robbery", "{who} go through {whose} pockets"
	switch fact.Action {
	case SightPick:
		id, line = "observed-pick", "{who} {verb:pick_pocket} {whose} pocket"
	case SightDemand:
		id, line = "observed-demand", "{who} {verb:demand_money} {whom} for money"
	case SightSmash:
		id, line = "observed-smash", "{who} {verb:smash_shop} the shop with {whom} at the counter"
	case SightBout: // brawl_ring.go
		id, line = "observed-bout", "{who} {verb:win_bout} {whom} at the fights"
	case SightBreakIn:
		id, line = "observed-break-in", "{who} {verb:force_door} {whose}"
	}
	if teller == "" {
		teller = me
	}
	thing := ""
	if fact.Action == SightArmed { // brawl_arms.go
		id, line = "observed-armed", "{who} {verb:go_armed} {thing} in plain sight"
		thing = withArticle(b.Entities[fact.Target].Name)
	}
	if fact.Action == SightBreakIn {
		_, _, belong, shop := b.placeBehind(fact.Target)
		switch {
		case b.wronged(me, fact):
			whose = "my place"
		case b.wronged(you, fact):
			whose = "your place"
		case shop != nil:
			whose = "the " + b.shopName(shop)
		case len(belong) > 0:
			whose = b.personName(belong[0]) + "'s place"
		default:
			whose = b.Entities[fact.Target].Name // Nobody's there now.
		}
	} else if fact.Target == me {
		whose, whom = "my", "me"
	} else if fact.Target == you {
		whose, whom = "your", "you"
	}
	vars := map[string]string{"who": who, "whom": whom, "whose": whose, "thing": thing}
	m := wordMoment{person: teller, key: you, tick: fact.Tick}
	return b.dropTheBeforeNames(fillVars(b.wordsAt(b.phraseBodyBy(id, line, m.person), id, vars, m), vars), vars)
}

// hearCrime is what someone makes of being told of a crime by a person who
// saw it, unless they distrust the teller. An officer goes after whoever it
// was; so may the law, if it was the hearer who was wronged and they go to it.
// The player, told, decides for themselves.
func (b *Town) hearCrime(event Event) {
	x := event.Payload.Dialogue
	told := func(teller, hearer string, source uint64) {
		fact, ok := b.firsthandAt(teller, source)
		if source == 0 || !ok || !crimeSight(fact.Action) || fact.Action == SightArmed || fact.Action == SightBout || hearer == fact.Subject || b.distrusts(hearer, teller) ||
			b.sameGang(hearer, fact.Subject) || b.isFamily(hearer, fact.Subject) {
			return
		}
		thief, wronged := fact.Subject, b.wronged(hearer, fact)
		b.coolTo(hearer, thief)
		if wronged {
			e := b.Entities[hearer]
			b.irritate(&e, hearer, 2)
			b.Entities[hearer] = e
			b.trustLess(hearer, thief, 2)
		}
		them, e := b.Entities[thief], b.Entities[hearer]
		if hearer == b.playerID() || b.isChild(hearer) || them.LawTold >= source || them.HeldUntil > 0 ||
			townDay(event.Tick)-townDay(fact.Tick) > int64(b.numberOf(thief, lawMinds)) {
			return
		}
		if !b.isOfficer(hearer) && !(wronged && b.check("told-law/"+hearer+"/"+thief, event.Sequence, b.numberOf(hearer, tellsAnyway), modifier(e.Careful), modifier(e.Outgoing))) {
			return
		}
		victim := fact.Target
		if fact.Action == SightBreakIn {
			_, _, belong, _ := b.placeBehind(fact.Target)
			if len(belong) == 0 {
				return
			}
			victim = belong[0]
		}
		at := e.Placement.Cell
		if victim == thief || at.FloorID == "" {
			return
		}
		b.Fights = append([]Fight{{Attacker: thief, Victim: victim, At: at, Tick: event.Tick, Harm: 1}}, b.Fights...) // First, so it's this they come for.
		if b.fetchLaw(at, hearer, event.Tick) {
			them.LawTold = source
			b.Entities[thief] = them
		}
	}
	told(event.ActorID, event.Payload.Target, x.SpeakerSource)
	told(event.Payload.Target, event.ActorID, x.ReplySource)
}

func (b *Town) validCrimeSighting(owner string, e NotebookEntry) error {
	want := Actor
	if e.Action == SightBreakIn {
		want = Door
	}
	if e.Action == SightArmed {
		want = Item
	}
	if b.Entities[e.Subject].Kind != Actor || b.Entities[e.Target].Kind != want || e.Subject == e.Target || e.Subject == owner {
		return fmt.Errorf("invalid crime sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

// What someone finds has been taken from them, to tell people as they do how
// they feel (feelings_told.go): their pocket's money, or things from the home
// or the shop they belong to. They don't know who; whoever they tell may.
const (
	lossPocket = "robbed"
	lossHome   = "burgled"
)

// robbedLately is the loss someone would still be telling people of.
func (b *Town) robbedLately(id string) (string, map[string]string) {
	recent := func(found int64) bool {
		return found > 0 && townDay(b.now)-townDay(found) <= int64(b.numberOf(id, lawMinds))
	}
	for _, g := range slices.Backward(b.Burglaries) {
		if recent(g.Found) && slices.Contains(b.belongOn(g.Floor), id) {
			took := b.amount(g.Money)
			if g.Thing != "" {
				took = "the " + g.Thing
			}
			return lossHome, map[string]string{"took": took}
		}
	}
	if e := b.Entities[id]; e.FoundMissing > 0 && recent(e.FoundAt) {
		return lossPocket, map[string]string{"took": b.amount(e.FoundMissing)}
	}
	return "", nil
}

// sawLoss is what the one told of a loss saw of it, if they'll say.
func (b *Town) sawLoss(id, victim, kind string) (NotebookEntry, bool) {
	for _, n := range slices.Backward(b.Notebooks[id]) {
		if n.Reported != 0 || !(kind == lossPocket && n.Action == SightPick || kind == lossHome && n.Action == SightBreakIn) || !b.wronged(victim, n) ||
			townDay(b.now)-townDay(n.Tick) > int64(b.numberOf(victim, lawMinds)) {
			continue
		}
		return n, b.tellsAbout(id, victim, n.Subject)
	}
	return NotebookEntry{}, false
}
