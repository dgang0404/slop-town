// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strconv"

// Humour with the grown-up pack (docs/plans/humour.md, step 6; rich talk
// step 5). With close company switched on, a grown-up with a drink in them
// (loosened by ale, mild_drink.go) is easier to amuse: jokes land better
// with them, unless the drink goes the other way that day, a seeded chance,
// and they're maudlin and find nothing funny. Judgement goes too: with a
// drink in them, people tease more readily, even those who don't usually,
// and those they barely know. A drinker's tease lands better with another
// drinker and worse with the sober; one that stings a sober listener starts
// a falling-out (Rows, loops.go). The pack's own drunken joke, if it brings
// one ("drink-joke"), is offered under Joke or tease…. The same for the player and the
// townsfolk; children are left out, as with all drink.

const (
	maudlinOutOf = 6 // A drinker is maudlin one day in this many.
	drinkLaugh   = 2 // What a drink adds to finding a joke funny, or a drinker's tease takes off for the sober.
)

// tipsy is a grown-up with a drink in them, with the pack switched on.
func (b *Town) tipsy(id string) bool { return b.drinkGrown(id) && b.loose(id) }

// maudlin is a drinker on a day the drink goes the other way.
func (b *Town) maudlin(id string) bool {
	return b.tipsy(id) && b.rangeFor("maudlin/"+id+"/"+strconv.FormatInt(townDay(b.now), 10), 0, maudlinOutOf-1) == 0
}

// drinkHumour is what drink does to whether a joke lands.
func (b *Town) drinkHumour(listener, teller, style string) int {
	switch {
	case b.maudlin(listener):
		return -traitMiddle // Nothing's funny tonight.
	case b.tipsy(listener):
		return drinkLaugh
	case b.tipsy(teller) && style == "tease":
		return -drinkLaugh // The sober don't take to a drinker's teasing.
	}
	return 0
}

// drinkJokes are the riskier jokes a drinker reaches for.
func (b *Town) drinkJokes(id, other string, have []DialogueChoice) []DialogueChoice {
	if !b.tipsy(id) || b.solemn(id) || b.solemn(other) {
		return nil
	}
	var out []DialogueChoice
	if !hasTopic(have, "tease") {
		out = append(out, b.socialChoice(id, other, "tease", "joke"))
	}
	if line := b.packLine("drink-joke", ""); line != "" {
		out = append(out, DialogueChoice{Line: SpeechLine{Intent: "joke", Topic: "drink-joke", Tone: "plain"}, Words: line})
	}
	return out
}

func hasTopic(choices []DialogueChoice, topic string) bool {
	for _, c := range choices {
		if c.Line.Topic == topic {
			return true
		}
	}
	return false
}

// drunkSting is a drinker's tease stinging a sober listener: a falling-out.
func (b *Town) drunkSting(teller, listener string, tick int64) {
	if !b.tipsy(teller) || b.tipsy(listener) {
		return
	}
	for _, p := range [][2]string{{listener, teller}, {teller, listener}} {
		e := b.Entities[p[0]]
		e.Rows = setDay(e.Rows, p[1], townDay(tick))
		b.Entities[p[0]] = e
	}
}
