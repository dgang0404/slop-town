// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
)

// Making things (docs/plans/materials.md, “Crafting”; the owner's answers, 27
// December 2026). Anybody grown can, at the bench of a trade that does it,
// while there's somebody there to lend it. Every part has to be to hand.
//
// It takes two steps. Raw stuff becomes a material: a log a length of timber,
// ore and coal an iron bar. That only takes the time. The material becomes the
// thing, and on the way there are two small choices, or none if it's left to
// the character. How it turns out is a check of the hand or the arm, the
// craft's skill, how tired and hungry they are, and the choices: rough, plain
// or fine. Nothing's ever lost, and the practice always counts.
const (
	ActionMake  ActionKind = "make_thing"
	thingMade              = "thing_made"
	makingAsked            = "making_asked"

	makeAuto = "auto" // Left to the character: no choices.

	finishPlain = 0 // Nobody's work in particular, or neither good nor bad.
	finishRough = 1
	finishFine  = 2

	makeAt     = 9  // To beat, for it not to come out rough.
	makeFineAt = 17 // To beat, on the same work, for it to come out fine.
	makeAsks   = 2  // Choices on the way.

	roughWorth = 60 // In a hundred of the usual price.
	fineWorth  = 150
)

var makeTakes = seededNumber{"making takes", 40, 80}

var craftingIDs = []string{"make-stuff", "make-rough", "make-plain", "make-fine", "make-asks", "thing-rough", "thing-fine",
	"fail-make-args", "fail-make-what", "fail-make-bench", "fail-make-shut", "fail-make-parts", "fail-make-none", "fail-make-hands"}

func init() {
	longActionMinutes[ActionMake], longActionVerb[ActionMake] = int64(makeTakes.most), "making"
}

// Recipe is one thing somebody can make, and what goes into it. What it's made
// of is what its first part is made of, unless Of says otherwise.
type Recipe struct {
	Makes string   `json:"makes"`
	Parts []string `json:"parts"`
	Of    string   `json:"of,omitempty"`
	Stuff bool     `json:"stuff,omitempty"` // The first step: a material, with no choices and no rough or fine.
	Heavy bool     `json:"heavy,omitempty"` // Strength does it, not a neat hand.
}

// The first step of each material, and the things that need more than their
// trade's material. Everything else of a kind is made of what its trade works
// in (tradeStuff), so whatever's in town can be made.
var thingRecipes = []Recipe{
	{Makes: "length of timber", Parts: []string{"log"}, Stuff: true},
	{Makes: "iron bar", Parts: []string{"lump of ore", "sack of coal"}, Of: "iron", Stuff: true},
	{Makes: "brass bar", Parts: []string{"lump of copper ore", "sack of coal"}, Of: "brass", Stuff: true},
	{Makes: "sheet of glass", Parts: []string{"bucket of sand", "sack of coal"}, Of: "glass", Stuff: true},
	{Makes: "bolt of cloth", Parts: []string{"sheaf of flax"}, Of: "linen", Stuff: true},
	{Makes: "roll of leather", Parts: []string{"bundle of bark"}, Of: "leather", Stuff: true}, // A plant leather (the owner, 27 December 2026).
	{Makes: "ream of paper", Parts: []string{"log"}, Of: "paper", Stuff: true},

	{Makes: "footstool", Parts: []string{"length of timber", "bag of nails"}},
	{Makes: "small shelf", Parts: []string{"length of timber", "bag of nails"}},
	{Makes: "cushion", Parts: []string{"bolt of cloth", "reel of thread"}},
	{Makes: "scarf", Parts: []string{"bolt of cloth", "reel of thread"}},
	{Makes: "pair of gloves", Parts: []string{"bolt of cloth", "reel of thread"}},
	{Makes: "mirror", Parts: []string{"sheet of glass", "length of timber"}, Of: "glass"},
	{Makes: "picture", Parts: []string{"bolt of cloth", "length of timber"}, Of: "canvas"},
	{Makes: "lantern", Parts: []string{"iron bar", "sheet of glass"}},
	{Makes: "broom", Parts: []string{"length of timber", "bundle of willow"}},
	{Makes: "pair of reading glasses", Parts: []string{"brass bar", "sheet of glass"}},
	{Makes: "leather notebook", Parts: []string{"ream of paper", "roll of leather"}, Of: "leather"},
	{Makes: "bar of soap", Parts: []string{"cake of beeswax"}, Of: "soap"},
}

// tradeStuff is what each craft works in. Of is the material it comes out as,
// where that isn't the same.
var tradeStuff = map[string]struct {
	Part, Of string
	Heavy    bool
}{
	"carpenter": {Part: "length of timber"}, "cooper": {Part: "length of timber"}, "basket maker": {Part: "bundle of willow"}, "painter": {Part: "bolt of cloth"},
	"smithy": {Part: "iron bar", Heavy: true}, "mason": {Part: "block of stone", Heavy: true}, "glazier": {Part: "sheet of glass"}, "pottery": {Part: "bucket of clay", Of: "earthenware"},
	"tailor": {Part: "bolt of cloth"}, "haberdasher": {Part: "bolt of cloth"}, "milliner": {Part: "bolt of cloth", Of: "felt"}, "ropemaker": {Part: "sheaf of flax", Of: "hemp"},
	"cobbler": {Part: "roll of leather"}, "saddler": {Part: "roll of leather"}, "watchmaker": {Part: "brass bar"}, "jeweller": {Part: "brass bar"}, "optician": {Part: "brass bar"},
	"bindery": {Part: "ream of paper"}, "printer": {Part: "ream of paper"}, "stationer": {Part: "ream of paper"}, "chandler": {Part: "cake of beeswax"},
}

// notMade are things that are more than what they're made of: somebody wrote
// them, took them or cut them to fit, or a system of the game has them.
var notMade = []string{"letter", "photograph", "newspaper", "magazine", "novel", "book", "guidebook", "map", "catalog", "ledger", "calendar", "postcard", "bundle of old postcards",
	"key", "spare key", "lockpick", "star chart", "phone", "telephone", "type", "stone"}

// Making is something part made, waiting on a choice.
type Making struct {
	Makes string
	Cell  CellPosition
	Began int64 // The minute it began, which draws its choices.
	Step  int   `json:",omitempty"`
	Bonus int   `json:",omitempty"`
}

// craftMoment is a choice on the way: what comes up, the better and the worse
// thing to do about it, and what comes of each.
type craftMoment struct{ Ask, Good, Poor, SaidGood, SaidPoor string }

// momentsOf are a craft's choices: its own, or those of a craft like it.
func momentsOf(craft string) []craftMoment {
	switch craft {
	case "cooper", "basket maker":
		craft = "carpenter"
	case "haberdasher", "milliner", "ropemaker", "painter", "saddler", "cobbler":
		craft = "tailor"
	case "jeweller", "optician", "glazier":
		craft = "watchmaker"
	case "printer", "stationer", "chandler":
		craft = "bindery"
	}
	return craftMoments[craft]
}

var craftMoments = map[string][]craftMoment{
	"tailor": {
		{"The piece is laid out, and it looks straight.", "pin it first", "cut by eye", "It shifts as you pin it, so it's as well you did.", "It shifts under the blade, and one side comes out longer."},
		{"The stitches have begun to pull.", "undo the last few", "sew on", "It costs you ten minutes, and lies flat again.", "It puckers all along the seam."},
		{"One seam will take most of the strain.", "go over it twice", "leave it at once", "It won't be that seam that goes first.", "You can already see daylight through it."},
	},
	"watchmaker": {
		{"The last piece won't quite seat.", "take it out and look", "press harder", "There's a burr no bigger than a crumb. It goes in with a click.", "It goes in, and something bends to let it."},
		{"Your hand isn't as steady as it was.", "rest it a minute", "get it over with", "The next part goes in first time.", "You slip, and leave a scratch across the front."},
		{"It wants polishing.", "use the soft cloth", "use the coarse one", "It comes up so you can see your face.", "It's bright, and covered in fine scratches."},
	},
	"bindery": {
		{"The edges don't quite meet.", "square them up", "trim it later", "Tapped on the bench, they come true.", "Later, there isn't enough left to trim."},
		{"It's still wet.", "leave it under a weight", "carry on", "It dries as flat as a table.", "It cockles as it dries."},
		{"There's a smudge starting in one corner.", "wash your hands", "work round it", "The rest stays clean.", "It's soon in all four corners."},
	},
	"carpenter": {
		{"You've marked your line, and it looks right.", "measure it again", "cut now", "It was out by a thumb's width. Lucky you looked.", "The saw goes in, and you see it's a thumb's width out."},
		{"There's a knot just where the join goes.", "turn the wood round", "work through it", "The other end is clean, and the join goes in sweetly.", "The knot fights you all the way, and the edge splinters."},
		{"It's nearly there, with one rough edge left.", "take it down slowly", "give it one hard pass", "Fine curls come away, and the edge is smooth.", "It takes off more than you meant."},
	},
	"smithy": {
		{"The iron's glowing a dull red.", "wait for it to brighten", "start hammering", "It turns bright, and moves like toffee.", "It's too cold to move, and only rings at you."},
		{"The end's cooling while you shape the middle.", "put it back in the fire", "finish while you're at it", "Back in, and out again, and it bends where you want.", "It goes stiff under the hammer, and the bend comes out crooked."},
		{"It's the right shape now, and very hot.", "let it cool in the air", "plunge it straight in", "It ticks and darkens, and stays true.", "It hisses, and twists a little as it goes."},
	},
	"pottery": {
		{"The clay has air in it.", "knead it again", "get it on the wheel", "It takes a while, and then it's smooth all through.", "It wobbles from the first turn, and never quite stops."},
		{"The wall is thin on one side.", "slow the wheel down", "press on", "It evens out under your fingers.", "It sags, and you have to push it back by eye."},
		{"It's shaped, and still damp.", "leave it to dry", "fire it now", "It dries evenly, and comes out of the kiln sound.", "The heat finds the damp, and there's a crack you have to fill."},
	},
	"mason": {
		{"There's a faint line running through the stone.", "work along it", "cut across it", "It splits as neatly as bread.", "A corner goes where you didn't want it to."},
		{"The chisel has begun to skid.", "stop and sharpen it", "hit it harder", "It bites again, and the face comes up clean.", "It leaves a long white scar."},
		{"One face stands a little proud.", "rub it down", "knock it off", "It's dull work, and it comes up flat.", "Too much comes away, and it rocks when you set it down."},
	},
}

// recipeFor is how a thing's made, or nil: its own recipe, or its trade's
// material for anything else of a kind the town knows.
func (b *Town) recipeFor(makes string) *Recipe {
	for i := range thingRecipes {
		if thingRecipes[i].Makes == makes {
			return &thingRecipes[i]
		}
	}
	if slices.Contains(notMade, makes) || slices.ContainsFunc(gatherings, func(g Gathering) bool { return g.Name == makes }) {
		return nil
	}
	kind := b.kindOfThing(makes)
	if kind == nil || !slices.Contains(kind.Names, makes) && !slices.ContainsFunc(b.wares(), func(name string) bool { return name == makes }) {
		return nil // Only what there really is, not “a purple nonsense chair”.
	}
	stuff, ok := tradeStuff[kind.Craft]
	if !ok {
		return nil
	}
	return &Recipe{Makes: makes, Parts: []string{stuff.Part}, Of: stuff.Of, Heavy: stuff.Heavy}
}

// wares are the names of everything the shops here sell.
func (b *Town) wares() []string {
	var out []string
	for _, w := range b.CatalogWares {
		out = append(out, w.Name)
	}
	return out
}

// makingIdeas are what's offered at a bench: the things with a recipe of their
// own, and what that shop sells. Anything else can still be asked for by name.
func (b *Town) makingIdeas(id string) []string {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	var out []string
	for i := range thingRecipes {
		out = append(out, thingRecipes[i].Makes)
	}
	if bz == nil {
		return append(out, homeIdeas()...) // crafting_home.go
	}
	for _, w := range b.CatalogWares {
		if w.Kind == bz.Kind && !slices.Contains(out, w.Name) {
			out = append(out, w.Name)
		}
	}
	return out
}

// craftFor is the craft a thing is made by: whoever mends one can make one.
func (b *Town) craftFor(makes string) string {
	if kind := b.kindOfThing(makes); kind != nil {
		return kind.Craft
	}
	return ""
}

// partsFor is the things somebody has that would go into this, in its order,
// and the first part they haven't got.
func (b *Town) partsFor(id string, r *Recipe) (parts []string, missing string) {
	for _, want := range r.Parts {
		found := ""
		for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
			e := b.Entities[item]
			if e.Kind == Item && !e.Gone && e.Placement.HolderID == id && e.Name == want && e.Condition < conditionBroken && !slices.Contains(parts, item) {
				found = item
				break
			}
		}
		if found == "" {
			return nil, want
		}
		parts = append(parts, found)
	}
	return parts, ""
}

// makesAt reports whether this is made at the place somebody's in, and whether
// there's anybody to lend the bench.
func (b *Town) makesAt(id string, r *Recipe) (here, open bool) {
	at := b.Entities[id].Placement.Cell
	if h := b.homeAt(at); h != nil && h == b.homeOf(id) && slices.Contains(homeCrafts, b.craftFor(r.Makes)) && !r.Stuff {
		return true, true // crafting_home.go
	}
	if b.atOwnShed(id) || b.roomHere(id) == roomWorkshop {
		return true, true // building_extras.go
	}
	bz := b.businessAt(at)
	if bz == nil || !slices.Contains(mendersOf[b.craftFor(r.Makes)], bz.Kind) {
		return false, false
	}
	return true, b.employedAt(bz, id) || b.shopOpen(bz, b.now) && b.staffedNow(bz)
}

// makeable is what somebody could make where they are, with what they have.
func (b *Town) makeable(id string) []ActionArgs {
	e := b.Entities[id]
	if b.isChild(id) || e.Kind != Actor {
		return nil
	}
	if b.makingNow(id) != nil {
		return []ActionArgs{{Body: "1"}, {Body: "2"}, {Body: makeAuto}}
	}
	var out []ActionArgs
	for _, name := range b.makingIdeas(id) {
		r := b.recipeFor(name)
		if r == nil {
			continue
		}
		if here, open := b.makesAt(id, r); !here || !open {
			continue
		}
		if _, missing := b.partsFor(id, r); missing == "" {
			out = append(out, ActionArgs{Body: r.Makes})
		}
	}
	return out
}

// makingNow is what somebody has begun and is still standing over, or nil.
func (b *Town) makingNow(id string) *Making {
	e := b.Entities[id]
	if e.Making == nil || e.Making.Cell != e.Placement.Cell || b.recipeFor(e.Making.Makes) == nil {
		return nil
	}
	return e.Making
}

// makingMoment is the choice in front of them, and whether the better thing to
// do is offered first.
func (b *Town) makingMoment(id string, m Making) (craftMoment, bool) {
	moments := momentsOf(b.craftFor(m.Makes))
	key := fmt.Sprintf("making/%s/%d", id, m.Began)
	order := make([]string, len(moments))
	for i := range order {
		order[i] = fmt.Sprint(i)
	}
	shuffle(b.Seed, key, order)
	i := 0
	fmt.Sscan(order[m.Step%len(order)], &i)
	return moments[i], b.rangeFor(fmt.Sprintf("%s/side/%d", key, m.Step), 0, 1) == 0
}

// makingChoices are the two things to do about it, as offered.
func (b *Town) makingChoices(id string) []string {
	m := b.makingNow(id)
	if m == nil {
		return nil
	}
	q, first := b.makingMoment(id, *m)
	if first {
		return []string{q.Good, q.Poor}
	}
	return []string{q.Poor, q.Good}
}

// planMake begins making something, answers a choice, or gets on with it.
func (b *Town) planMake(id string, actor SpatialEntity, what string) (spatialEffect, *actionFailure) {
	vars := map[string]string{"thing": what}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	said, bonus, answered := "", 0, false
	begun := b.makingNow(id)
	if what == "1" || what == "2" || what == makeAuto {
		if begun == nil {
			return no("fail-make-none", "You aren't in the middle of making anything.")
		}
		m := *begun
		if what != makeAuto {
			q, first := b.makingMoment(id, m)
			if first == (what == "1") {
				m.Bonus, said = m.Bonus+1, q.SaidGood+" "
			} else {
				m.Bonus, said = m.Bonus-1, q.SaidPoor+" "
			}
			m.Step++
			answered = m.Step < makeAsks
		}
		begun, what, bonus = &m, m.Makes, m.Bonus
	} else {
		begun = nil
	}
	r := b.recipeFor(what)
	vars["thing"] = what
	if r == nil || b.isChild(id) {
		return no("fail-make-what", "You wouldn't know where to start with that.")
	}
	here, open := b.makesAt(id, r)
	switch {
	case !here:
		return no("fail-make-bench", "You'd need the right bench for that: the place of somebody whose trade it is.")
	case !open:
		return no("fail-make-shut", "There's nobody here to lend you the bench just now.")
	}
	parts, missing := b.partsFor(id, r)
	if missing != "" {
		vars["part"] = missing
		return no("fail-make-parts", "You'd need a {part} for that, and you haven't got one with you.")
	}
	if !r.Stuff && (begun == nil || answered) {
		if begun == nil {
			begun = &Making{Makes: what, Cell: actor.Placement.Cell, Began: b.now}
		}
		actor.Making = begun
		q, first := b.makingMoment(id, *begun)
		vars["ask"], vars["one"], vars["two"] = q.Ask, q.Good, q.Poor
		if !first {
			vars["one"], vars["two"] = q.Poor, q.Good
		}
		return spatialEffect{kind: makingAsked, payload: EventPayload{Body: what}, entityID: id, entity: actor,
			message: said + b.fillPhrase("make-asks", "{ask} Do you {one} (make 1), or {two} (make 2)?", vars)}, nil
	}
	made := SpatialEntity{Kind: Item, Name: r.Makes, Portable: true, MadeBy: id, Material: b.madeFrom(r, parts)}
	freed := 0
	for _, part := range parts {
		freed += b.weightOf(part, b.Entities[part])
	}
	if weight := b.weightOf(b.madeID(), made); weight > freed && b.load(id)-freed+weight > b.strengthNow(actor) {
		return no("fail-make-hands", "You couldn't carry a {thing} as well as what you have.")
	}
	line, fallback, finish := "make-stuff", "It's hot, dull work, and at the end of it you have a {thing}, ready to be made into something.", finishPlain
	if !r.Stuff {
		stat := actor.Coordination
		if r.Heavy {
			stat = b.strengthNow(actor)
		}
		mods := []int{modifier(stat), b.skillOf(id, craftSkill(b.craftFor(r.Makes))) / 2, b.BodyModifier(id, b.now), bonus}
		key, tick := "make/"+id, uint64(b.now)
		switch { // One roll: whatever's good enough to be fine is good enough to be plain.
		case b.check(key, tick, makeFineAt, mods...):
			line, fallback, finish = "make-fine", "You turn the {thing} over, looking for what's wrong with it, and there's nothing. It's fine work, and it's yours.", finishFine
		case b.check(key, tick, makeAt, mods...):
			line, fallback = "make-plain", "It's a {thing}, and a good honest one. It'll do what it's for."
		default:
			line, fallback, finish = "make-rough", "It's a {thing}, if you're kind about it. It's rough, but it's yours, and the next one will be better.", finishRough
		}
	}
	actor.Making = nil
	actor.BusyWith, actor.BusyUntil = ActionMake, b.now+b.minutesOf(id, makeTakes)-1
	return spatialEffect{kind: thingMade, payload: EventPayload{Body: r.Makes, Value: uint64(finish)}, entityID: id, entity: actor, message: said + b.fillPhrase(line, fallback, vars)}, nil
}

// madeFrom is the material a thing comes out of.
func (b *Town) madeFrom(r *Recipe, parts []string) string {
	if r.Of != "" {
		return r.Of
	}
	if m := b.madeOf(parts[0], b.Entities[parts[0]]); m != nil {
		return m.ID
	}
	return ""
}

func (b *Town) madeID() string {
	return fmt.Sprintf("%s/made-%d", url.PathEscape(b.WorldID), b.ThingsMade+1)
}

// madeThing uses the parts up and puts the thing in their hands (notebook.go).
func (b *Town) madeThing(event Event, e *SpatialEntity) {
	r := b.recipeFor(event.Payload.Body)
	if r == nil {
		return
	}
	parts, missing := b.partsFor(event.ActorID, r)
	if missing != "" {
		return
	}
	made := SpatialEntity{Kind: Item, Name: r.Makes, Portable: true, MadeBy: event.ActorID, Finish: int(event.Payload.Value),
		Material: b.madeFrom(r, parts), Placement: Placement{HolderID: event.ActorID}}
	for _, part := range parts {
		if who := b.Entities[part].GiftFor; who != "" {
			made.GiftFor = who // Bought to make a present of (crafting_home.go).
		}
		b.makeGone(part)
	}
	b.Entities[b.madeID()] = made
	b.ThingsMade++
	if craft := b.craftFor(r.Makes); craft != "" {
		b.Entities[event.ActorID] = *e
		b.practiseSkill(event.ActorID, craftSkill(craft), event.Tick, maxStat, false)
		*e = b.Entities[event.ActorID]
	}
}

// finishLook is how well somebody made it.
func (b *Town) finishLook(id string) string {
	switch b.Entities[id].Finish {
	case finishRough:
		return b.phrase("thing-rough", "Whoever made it was still learning.")
	case finishFine:
		return b.phrase("thing-fine", "It's fine work. Whoever made it took their time.")
	}
	return ""
}

// finishPrice is what rough or fine work does to a price.
func finishPrice(price int64, e SpatialEntity) int64 {
	switch e.Finish {
	case finishRough:
		return max(1, price*roughWorth/100)
	case finishFine:
		return price * fineWorth / 100
	}
	return price
}

func (b *Town) validMade(id string, e SpatialEntity) error {
	if e.Finish < finishPlain || e.Finish > finishFine || e.Kind != Item && (e.Finish != 0 || e.MadeBy != "") {
		return fmt.Errorf("invalid making of %q", id)
	}
	if m := e.Making; m != nil && (e.Kind != Actor || b.recipeFor(m.Makes) == nil || m.Step < 0 || m.Step >= makeAsks || m.Bonus < -makeAsks || m.Bonus > makeAsks) {
		return fmt.Errorf("invalid thing being made by %q", id)
	}
	return nil
}
