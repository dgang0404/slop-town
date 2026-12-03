// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const askTableIntent = "ask_table"

// The open questions someone can put to everyone at a table.
var tableQuestions = []DialogueChoice{
	{SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}, "Have you had a chance to talk with anyone lately?"},
	{SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}, "What have you seen around here?"},
	{SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}, "What have you heard from other people?"},
	{SpeechLine{Topic: "sounds", Intent: "ask", Tone: "curious"}, "What sounds have you heard lately?"},
}

func (c *Coordinator) TableChoices(actor string) ([]DialogueChoice, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// The choices are for the next turn, as a submitted line is.
	next := *c.bakery
	next.now = c.clock.Tick() + 1
	return next.TableChoices(c.scope, actor)
}

// TableChoices lists the lines this actor can say at a nearby table on the
// turn after this state.
func (s State) TableChoices(scope Scope, actor string) ([]DialogueChoice, error) {
	if s.Bakery == nil {
		return nil, fmt.Errorf("this timeline has no bakery")
	}
	next := *s.Bakery
	next.now = s.Clock.Tick() + 1
	return next.TableChoices(scope, actor)
}

// TableChoices lists the questions this actor can put to a nearby table, or none.
func (b *Bakery) TableChoices(scope Scope, actor string) ([]DialogueChoice, error) {
	view, err := b.Observe(scope, actor)
	if err != nil {
		return nil, err
	}
	members := b.tableMembers(view)
	if len(members) < 2 {
		return nil, nil
	}
	return b.tableWays(view.ObserverID, members), nil
}

// Everyone else sitting together at the second table, the most recent speaker
// first. The asker must be within reach of the table and see each of them.
func (b *Bakery) tableMembers(view Observation) []string {
	if b.ContentVersion < secondTableVersion {
		return nil
	}
	guest := url.PathEscape(b.WorldID) + "/guest"
	table := b.Entities[guest].Placement
	if b.Entities[guest].Kind != Actor || !inReach(b.Entities[view.ObserverID].Placement.Cell, table.Cell) {
		return nil
	}
	var members []string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != view.ObserverID && e.Placement == table && e.Seated && view.hasTarget(id) {
			members = append(members, id)
		}
	}
	slices.SortFunc(members, func(x, y string) int {
		switch {
		case x == guest:
			return -1
		case y == guest:
			return 1
		}
		return strings.Compare(x, y)
	})
	return members
}

// Whoever has a memory that fits the question answers for the table. If
// nobody does, the last person to speak there says so. The others let it stand.
func (b *Bakery) askTable(view Observation, line SpeechLine) (spatialEffect, *actionFailure) {
	var choice DialogueChoice
	for _, q := range tableQuestions {
		if q.Line == line {
			choice = q
		}
	}
	members := b.tableMembers(view)
	if line.To != "" || b.ContentVersion >= tableWaysVersion {
		if len(members) < 2 {
			return spatialEffect{}, &actionFailure{"action_unavailable", "There is no table you can talk to here."}
		}
		if !slices.ContainsFunc(b.tableWays(view.ObserverID, members), func(c DialogueChoice) bool { return c.Line == line }) {
			return spatialEffect{}, &actionFailure{"line_unavailable", "That line is no longer available."}
		}
		if line.Intent == cutInIntent {
			return b.cutIn(view, line, members)
		}
		if line.Intent == complainIntent || line.Intent == hearOutIntent {
			return b.speakComplaint(view, line)
		}
		if line.To != "" {
			return b.askOneAtTable(view, line)
		}
	}
	if choice.Words == "" {
		return spatialEffect{}, &actionFailure{"line_unavailable", "That line is no longer available."}
	}
	if effect, ok := b.talkedOverAtTable(view, choice, members); ok {
		return effect, nil
	}
	return b.askWholeTable(view, line, members)
}

// askWholeTable puts an ordinary question to everyone at the table.
func (b *Bakery) askWholeTable(view Observation, line SpeechLine, members []string) (spatialEffect, *actionFailure) {
	var choice DialogueChoice
	for _, q := range tableQuestions {
		if q.Line == line {
			choice = q
		}
	}
	if len(members) < 2 {
		return spatialEffect{}, &actionFailure{"action_unavailable", "There is no table you can talk to here."}
	}
	blank := b.noMemoryReply(line.Topic)
	answers := make(map[string]Exchange)
	for _, id := range members {
		listening, err := b.Observe(view.Scope, id)
		if err != nil {
			continue
		}
		answers[id] = b.answer(view.ObserverID, listening, choice)
	}
	circle := append(slices.Clone(members), view.ObserverID)
	answerer := b.tableAnswerer(circle, members, func(id string) bool { return answers[id].Reply != blank })
	exchange := answers[answerer]
	if exchange.Words == "" {
		return spatialEffect{}, &actionFailure{"action_unavailable", "There is no table you can talk to here."}
	}
	exchange.Statement = SpeechLine{Topic: tableTopic, Intent: askTableIntent}
	name := b.Entities[answerer].Name
	if b.tableStaysQuiet(answerer, circle, exchange, blank) && !b.breaksSilence(answerer, circle) {
		exchange.Reply = ""
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: answerer, Dialogue: exchange},
			message:  "You ask the table, “" + exchange.Words + "”\nNobody at the table answers.",
			entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
	}
	exchange.SpokeUp = b.spokeUp(answerer, circle, exchange.Reply != blank)
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: answerer, Dialogue: exchange},
		message:  "You ask the table, “" + exchange.Words + "”\nThe " + name + " replies, “" + exchange.Reply + "”",
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// Choose who speaks for the table. Before outgoing levels existed, the first person
// who knew answered, or else the first person at the table. With outgoing levels,
// the most outgoing person who knows answers. An introvert who is the only
// one who knows lets someone else reply. If nobody knows, the most outgoing
// person says so. Ties keep the table's order.
func (b *Bakery) tableAnswerer(circle, members []string, knows func(string) bool) string {
	if len(members) == 0 {
		return ""
	}
	if b.ContentVersion < outgoingVersion {
		for _, id := range members {
			if knows(id) {
				return id
			}
		}
		return members[0]
	}
	boldest := func(ids []string) string {
		best := ""
		for _, id := range ids {
			if best == "" || b.readinessIn(id, circle) > b.readinessIn(best, circle) {
				best = id
			}
		}
		return best
	}
	var knowers, others []string
	for _, id := range members {
		if knows(id) {
			knowers = append(knowers, id)
		} else {
			others = append(others, id)
		}
	}
	if len(knowers) == 0 {
		return boldest(members)
	}
	speaker := boldest(knowers)
	if b.readinessIn(speaker, circle) <= introvertedLevel && len(others) > 0 {
		return boldest(others)
	}
	return speaker
}

// chimeInLevel is the outgoing level at which someone answers for another person at their table.
const chimeInLevel = 7

// speaksUp reports whether this person answers first for someone else. At
// first the outgoing level was a threshold. From speakUpChanceVersion it is a chance:
// a seeded roll out of ten must fall below the person's outgoing level, and introvert
// people never answer for others. The roll is keyed by the turn, so asking
// again later can turn out differently while a replay of the same history
// always does the same thing.
func (b *Bakery) speaksUp(id string, circle []string) bool {
	outgoing := b.readinessIn(id, circle)
	if b.ContentVersion < speakUpChanceVersion {
		return outgoing >= chimeInLevel
	}
	if outgoing <= introvertedLevel {
		return false
	}
	return int(speakUpRoll(b.Seed, id, b.now)) < outgoing
}

func speakUpRoll(seed int64, id string, tick int64) uint64 {
	return seededSample(seed, "speak-up/"+id, uint64(tick)) % maxOutgoing
}

// When the person asked has nothing to say, an outgoing person sitting with
// them who knows answers first. The reply belongs to whoever gave it.
func (b *Bakery) chimeIn(view Observation, asked string, choice DialogueChoice, exchange Exchange) (spatialEffect, bool) {
	line := choice.Line
	if b.ContentVersion < chimeInVersion || !slices.ContainsFunc(tableQuestions, func(q DialogueChoice) bool { return q.Line == line }) {
		return spatialEffect{}, false
	}
	blank := b.noMemoryReply(line.Topic)
	members := b.tableMembers(view)
	if exchange.Reply != blank || !slices.Contains(members, asked) {
		return spatialEffect{}, false
	}
	circle := append(slices.Clone(members), view.ObserverID)
	best, bestExchange := "", Exchange{}
	for _, id := range members {
		if id == asked || (best != "" && b.readinessIn(id, circle) <= b.readinessIn(best, circle)) || !b.speaksUp(id, circle) {
			continue
		}
		listening, err := b.Observe(view.Scope, id)
		if err != nil || !listening.hasTarget(view.ObserverID) || !listening.hasTarget(asked) {
			continue
		}
		if x := b.answer(view.ObserverID, listening, choice); x.Reply != blank {
			best, bestExchange = id, x
		}
	}
	if best == "" {
		return spatialEffect{}, false
	}
	bestExchange.AskedFor = asked
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: best, Dialogue: bestExchange},
		message: "You ask the " + b.Entities[asked].Name + ", “" + bestExchange.Words + "”\nThe " + b.Entities[best].Name +
			" answers first, “" + bestExchange.Reply + "”",
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, true
}
