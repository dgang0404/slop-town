// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// PersonFact is one thing the town knows about a person, as a label and its
// parts: “Values”, “craft +1”, “family +1”.
type PersonFact struct {
	Label string
	Items []string
}

// shadowPlain says each shadow side in ordinary words, never as a diagnosis.
var shadowPlain = [shadowCount]string{"needs admiring", "feels hard done by", "likes control", "finds fault", "all or nothing", "flares up", "denies things"}

// Residents lists everyone in town by ID, the player first.
func (b *Town) Residents() []string {
	all := b.residentIDs()
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if b.Entities[id].Kind == Actor && !slices.Contains(all, id) {
			all = append([]string{id}, all...)
		}
	}
	return all
}

// PersonName is someone's own name, the player's included.
func (b *Town) PersonName(id string) string { return b.theName(id) }

// WholePerson is everything the town keeps about someone that nobody in it
// could see all of: for developer tools and the Creep Sheet. It only reads.
// It never tells how someone looks or anything of their body: a look tells
// the first, and only they, or someone they've agreed to, sees the second
// (owner, 27 December 2026).
// A mystery's answer isn't in it, and a child has no love life to list.
func (b *Town) WholePerson(id string, tick int64) []PersonFact {
	e := b.Entities[id]
	if e.Kind != Actor {
		return nil
	}
	var facts []PersonFact
	add := func(label string, items ...string) {
		items = slices.DeleteFunc(items, func(s string) bool { return s == "" })
		if len(items) > 0 {
			facts = append(facts, PersonFact{label, items})
		}
	}
	when := func(yes bool, words string) string {
		if yes {
			return words
		}
		return ""
	}
	level := func(name string, n int) string { return when(n > 0, fmt.Sprintf("%s %d", name, n)) }
	child := b.isChild(id)

	var now []string
	if e.Dead {
		now = []string{"has died"}
	} else {
		if e.Placement.Cell.FloorID != "" {
			now = append(now, b.whereWords(id, e.Placement.Cell.FloorID))
		}
		now = append(now, when(e.Asleep, "asleep"), when(e.HeldUntil > tick, "in the cell"), when(e.Hungry, "hungry"), when(e.Exhausted, "worn out from no sleep"),
			when(e.Groggy, "groggy"), when(e.Irritable, "irritable after a bad night"), when(e.SocialWornOut, "worn out by people"),
			when(e.Occupied, "something heavy on their mind"), when(e.Embarrassed > 0, "embarrassed"), when(e.Irritated > 0, "irritated"),
			when(e.Pleased > 0, "pleased"), when(e.ToiletBy > 0 && tick >= e.ToiletBy, "needs the toilet"))
	}
	add("Now", now...)
	home := ""
	if h := b.homeOf(id); h != nil {
		home = h.Kind
		if a := b.Address(id); a != "" {
			home += " at " + a
		}
	}
	if born, ok := b.Birthday(id); ok {
		add("Age", fmt.Sprint(b.Age(id, tick)), "birthday "+birthdayWords(born)) // birthdays.go
	}
	add("Home", home)
	if b.isTownsfolk(id) {
		add("Work", b.Career(id))
	}
	add("Family", b.Ties(id))
	if identity, drawn, ok := b.CastIdentityOf(id); ok && !child {
		add("Identity", identity, "drawn to "+drawn)
	}
	if g := b.genitalsOf(id); g != "" {
		add("Body", g)
	}
	var nature []string
	for _, t := range b.Traits(id) {
		nature = append(nature, level(t.Name, t.Level))
	}
	add("Nature, out of 10", nature...)
	var shadow []string
	if b.Shadow != nil {
		for i, n := range b.shadowMix(id) {
			shadow = append(shadow, level(shadowPlain[i], n))
		}
	}
	add("Shadow sides, out of 10", shadow...)
	add("Abilities, out of 10", level("strength", e.Strength), level("walking", e.Walking), level("intellect", e.Intellect), level("charm", e.Charm), level("coordination", e.Coordination), level("perception", e.Perception), level("fighting", e.Fighting))
	add("Feelings", fmt.Sprintf("mood %+d, from -3 to +3", e.Mood), fmt.Sprintf("tired %d of %d", e.Fatigue, fatigueLimit),
		when(e.EmotionalEndurance > 0, fmt.Sprintf("strain from people %d of %d", e.SocialWear, e.EmotionalEndurance)),
		when(e.SleepQuality > 0, fmt.Sprintf("slept %d of 5", e.SleepQuality)), when(e.Hurt > 0, fmt.Sprintf("hurt %d of 8", e.Hurt)), b.LossProfile(id))
	add("Cares about, from -3 to +3", b.ValuesOf(id)...)
	add("Hopes for", b.GoalOf(id))
	var hobbies []string
	for _, h := range e.Hobbies {
		hobbies = append(hobbies, level(h.Kind, h.Skill))
	}
	add("Interests, with skill", hobbies...)
	add("Money", b.amount(e.Money))

	levels := func(of map[string]int) []string {
		ids := slices.Collect(maps.Keys(of))
		slices.SortFunc(ids, func(x, y string) int {
			if of[x] != of[y] {
				return of[y] - of[x]
			}
			return strings.Compare(b.theName(x), b.theName(y))
		})
		var out []string
		for _, other := range ids {
			out = append(out, fmt.Sprintf("%s %d", b.theName(other), of[other]))
		}
		return out
	}
	add("Likes, out of 10", levels(e.Affection)...)
	add("Trusts, from -10 to 10", levels(e.Trust)...)
	if !child {
		add("Drawn to, out of 10", levels(e.DrawnTo)...)
		var love, told []string
		for _, other := range slices.Sorted(maps.Keys(e.Bonds)) {
			k, name := e.Bonds[other], b.theName(other)
			told = append(told, when(k.ToldSelf > 0, name))
			love = append(love, when(k.Engaged, "engaged to "+name), when(k.Secret, "a secret with "+name), when(k.Jealous, "jealous over "+name),
				when(k.Former, "used to be with "+name), when(k.Separated, "separated from "+name))
		}
		add("Love", love...)
		add("Has told they're trans", told...) // telling.go
	}
	var apart []string
	for _, other := range slices.Sorted(maps.Keys(e.Bonds)) {
		k, name := e.Bonds[other], b.theName(other)
		apart = append(apart, when(k.Estranged, "estranged from "+name), when(k.AtOdds, "fallen out with "+name))
	}
	add("Trouble", apart...)
	named := func(ids []string) []string {
		var out []string
		for _, other := range ids {
			out = append(out, b.theName(other))
		}
		slices.Sort(out)
		return out
	}
	kindred, odds := b.Kin(id)
	add("Friends", b.friendsOf(id)...) // friendship.go
	add("Would get on with", named(kindred)...)
	add("Would clash with", named(odds)...)
	add("Keeps in mind", b.MemoriesOf(id)...)
	add("Notebook", b.notebookLines(id)...)
	return facts
}

// notebookLines reads someone's notebook back, newest first: what they saw,
// heard, asked and were told.
func (b *Town) notebookLines(id string) []string {
	var out []string
	for _, n := range slices.Backward(b.Notebooks[id]) {
		day, minute := minuteClockDay(n.Tick)
		out = append(out, fmt.Sprintf("Day %d, %d:%02d: %s.", day+1, minute/60, minute%60, b.notebookWords(n)))
	}
	return out
}

func (b *Town) notebookWords(n NotebookEntry) string {
	who, thing := "someone", ""
	if n.Subject != "" {
		who = b.theName(n.Subject)
	}
	if target := b.Entities[n.Target]; target.Name != "" {
		thing = " " + b.theName(n.Target)
	}
	switch n.Action {
	case ActionSpeak:
		switch {
		case n.Murmur || n.Fragment || n.Missed || n.Elsewhere:
			return "caught a few words"
		case n.Witness != "":
			return who + " told them " + b.theName(n.Witness) + " saw something"
		case n.Condition != "" && n.Asked:
			return "asked how " + who + " was: " + string(n.Condition)
		case n.Condition != "":
			return who + " asked how they were: " + string(n.Condition)
		case n.Reported != 0:
			return who + " told them something they'd seen"
		case n.Complaint:
			return "heard " + who + " complain"
		}
		return "talked with " + who
	case ActionListen:
		return "heard " + strings.ReplaceAll(string(n.Sound), "_", " ")
	case SightFace:
		return "met " + who
	case ActionIntroduce:
		return who + " introduced themselves"
	case ActionRest:
		return "saw " + who + " sit down"
	case SightHandMovement:
		return "saw a hand move"
	case SightFall:
		return "saw " + who + " fall"
	}
	if n.Expression != "" {
		if look, ok := personalExpression(n.Expression); ok {
			return "saw that " + who + strings.TrimSuffix(look.look, ".")
		}
		return "saw a look on " + who + "'s face"
	}
	return "saw " + who + " " + strings.ReplaceAll(string(n.Action), "_", " ") + thing
}

// Tick is the timeline's time the scene was seen at.
func (s Scene) Tick() int64 { return s.tick }
