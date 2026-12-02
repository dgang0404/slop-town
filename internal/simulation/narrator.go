// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// The narrator (docs/plans/procedural-towns.md, step 8; master design §38
// and §39). The simulation produces facts; the narrator only tells them. It
// works from templates alone, with no model, and every line it writes stands
// for one recorded event, so it can never add a cause or an outcome that
// didn't happen.
//
//   - The town's changes are recorded. In a town the player sized, bread
//     baked, flour brought in or used up, a sprig wilting, and requests made
//     and dropped are now events, like anything else that happens.
//   - The chronicle. A developer tool tells a town's days from its events:
//     who went out, into the bakery or a shop, and home; what was asked for,
//     brought and dropped; what was baked, used up and worn away. It sees the
//     whole town, so it isn't for players (AGENTS.md).
//   - Words to begin the day. Each day opens with a line from Shakespeare,
//     whose plays are in the public domain, picked by the seed (an owner
//     idea, 1 December 2026). The player's journal shows it under each day's
//     heading; it states no fact, so it tells the player nothing they
//     couldn't know. Packs can change the list.
const narratorVersion = 79

// Epigraph is a line to open a day with, and where it comes from.
type Epigraph struct{ ID, Text, Source string }

// epigraphs are the base game's: well-known lines from Shakespeare's plays,
// which are in the public domain, in their modern-spelling form.
var epigraphs = []Epigraph{
	{"worlds-a-stage", "All the world's a stage, and all the men and women merely players.", "As You Like It, Act 2, Scene 7"},
	{"whats-in-a-name", "What's in a name? That which we call a rose by any other name would smell as sweet.", "Romeo and Juliet, Act 2, Scene 2"},
	{"course-of-true-love", "The course of true love never did run smooth.", "A Midsummer Night's Dream, Act 1, Scene 1"},
	{"little-candle", "How far that little candle throws his beams! So shines a good deed in a naughty world.", "The Merchant of Venice, Act 5, Scene 1"},
	{"such-stuff", "We are such stuff as dreams are made on, and our little life is rounded with a sleep.", "The Tempest, Act 4, Scene 1"},
	{"but-little", "Though she be but little, she is fierce.", "A Midsummer Night's Dream, Act 3, Scene 2"},
	{"uses-of-adversity", "Sweet are the uses of adversity.", "As You Like It, Act 2, Scene 1"},
	{"touch-of-nature", "One touch of nature makes the whole world kin.", "Troilus and Cressida, Act 3, Scene 3"},
	{"joys-soul", "Things won are done; joy's soul lies in the doing.", "Troilus and Cressida, Act 1, Scene 2"},
	{"thinking-makes-it-so", "There is nothing either good or bad, but thinking makes it so.", "Hamlet, Act 2, Scene 2"},
	{"love-all", "Love all, trust a few, do wrong to none.", "All's Well That Ends Well, Act 1, Scene 1"},
	{"food-of-love", "If music be the food of love, play on.", "Twelfth Night, Act 1, Scene 1"},
	{"three-hours-too-soon", "Better three hours too soon than a minute too late.", "The Merry Wives of Windsor, Act 2, Scene 2"},
	{"wise-man", "The fool doth think he is wise, but the wise man knows himself to be a fool.", "As You Like It, Act 5, Scene 1"},
}

func (b *Bakery) epigraphList() []Epigraph {
	if b.Content != nil && len(b.Content.Epigraphs) > 0 {
		return b.Content.Epigraphs
	}
	return epigraphs
}

// epigraphFor is the line that opens a town day, from the seed.
func (b *Bakery) epigraphFor(day int64) Epigraph {
	if e, ok := b.shapedEpigraph(day); ok {
		return e // The player's hope shapes the telling (goals.go).
	}
	list := b.epigraphList()
	return list[seededSample(b.Seed, "epigraph", uint64(day))%uint64(len(list))]
}

// DayOpening is how a day of this town begins in the player's journal: “All
// the world's a stage…” — As You Like It, Act 2, Scene 7. Empty in a town
// made before the narrator.
func (b *Bakery) DayOpening(tick int64) string {
	if b.ContentVersion < narratorVersion || !b.MinuteClock {
		return ""
	}
	e := b.epigraphFor(townDay(tick))
	return "“" + e.Text + "” — " + e.Source
}

// townNote is a change to the town to record as an event this turn.
type townNote struct {
	actor, kind string
	payload     EventPayload
}

// note keeps a change to record, in a town that records them.
func (b *Bakery) note(actor, kind string, payload EventPayload) {
	if b.ContentVersion >= narratorVersion {
		b.notes = append(b.notes, townNote{actor, kind, payload})
	}
}

// recordChanges turns this turn's changes into events.
func (b *Bakery) recordChanges(events []Event) []Event {
	turn := events[0]
	for _, n := range b.notes {
		events = append(events, turn.child(events[len(events)-1].Sequence+1, n.actor, "town", n.kind, n.payload))
	}
	b.notes = nil
	return events
}

// ChronicleDay is one town day as the chronicle tells it.
type ChronicleDay struct {
	Heading  string // Set instead of a date for the town's past (history.go).
	Date     BakeryDate
	Epigraph string
	Lines    []ChronicleLine
}

// ChronicleLine is one sentence and the event it stands for.
type ChronicleLine struct {
	Time     string
	Text     string
	Sequence uint64
}

// batchWords are how each batch of bread turned out.
var batchWords = map[int]string{denseBatch: "dense", plainBatch: "plain", goodBatch: "good", excellentBatch: "excellent"}

// Chronicle tells the town's days from its events, for developer tools.
func (b *Bakery) Chronicle(visit func(func(Event) error) error) ([]ChronicleDay, error) {
	var days []ChronicleDay
	if past := b.Past(); len(past) > 0 {
		before := ChronicleDay{Heading: "Before the story"}
		for _, line := range past {
			before.Lines = append(before.Lines, ChronicleLine{Text: line})
		}
		days = append(days, before)
	}
	var day int64 = -1
	err := visit(func(e Event) error {
		text := b.chronicleLine(e)
		if text == "" {
			return nil
		}
		if d := townDay(e.Tick); d != day || len(days) == 0 {
			day = d
			days = append(days, ChronicleDay{Date: b.dateAt(e.Tick), Epigraph: b.DayOpening(e.Tick)})
		}
		minute := b.ClockMinute(e.Tick)
		days[len(days)-1].Lines = append(days[len(days)-1].Lines, ChronicleLine{Time: fmt.Sprintf("%d:%02d", minute/60, minute%60), Text: text, Sequence: e.Sequence})
		return nil
	})
	return days, err
}

// chronicleLine is the sentence for one event, or "" if it isn't one the
// chronicle tells.
func (b *Bakery) chronicleLine(e Event) string {
	who := capitalize(b.called(e.ActorID))
	p := e.Payload
	switch e.Kind {
	case "actor_went_out":
		if bz := b.businessOn(p.Target); bz != nil {
			return who + " leaves the " + b.kindOf(bz).Name + "."
		}
		if address := b.Address(e.ActorID); address != "" && b.homeOf(e.ActorID).FloorID == p.Target {
			return who + " sets off from " + address + "."
		}
		return who + " goes out."
	case "actor_went_in":
		if bz := b.businessOn(p.Target); bz != nil {
			return who + " goes into the " + b.kindOf(bz).Name + "."
		}
	case "actor_moved":
		if p.Target == b.InteriorID && b.inPlace(p.Destination, b.InteriorID) {
			return who + " goes into the bakery."
		}
	case goalReached:
		if g, ok := b.goalOf(e.ActorID); ok {
			return who + "'s hope comes true: " + g.Name + "."
		}
	case "mystery_accused":
		return b.accusationLine(e)
	case "actor_went_home":
		return who + " goes home."
	case "item_given":
		if p.Errand == "" && p.Reward == "" {
			return ""
		}
		line := who + " brings " + b.called(p.HolderID) + " the " + b.Entities[p.Target].Name + ", as they asked"
		if p.Reward != "" {
			line += ", and is given the " + b.Entities[p.Reward].Name
		}
		return line + "."
	case "request_made", "request_dropped":
		want := ""
		for _, q := range b.Quests {
			if q.ID == p.Errand {
				w, _ := b.wantFor(q.Want)
				want = w.Item
			}
		}
		if e.Kind == "request_made" {
			return who + " would like a " + want + "."
		}
		return who + " gives up on the " + want + "."
	case "bread_baked":
		return who + " bakes the day's bread. It turns out " + batchWords[p.Batch] + "."
	case "flour_restocked":
		return who + " brings in a new sack of flour."
	case "item_used_up":
		return "The last of a sack of flour is used up."
	case "crime_committed":
		return who + " strikes " + b.called(p.Target) + " with the " + b.Entities[p.ItemID].Name + ". Nobody sees."
	case "body_found":
		return b.FoundLine()
	case "item_wilted":
		return "A " + b.Entities[e.ActorID].Name + " wilts away."
	}
	return ""
}

// called is how the chronicle names someone: a townsperson by name, a
// resident by their role, and the player as the player.
func (b *Bakery) called(id string) string {
	switch {
	case id == b.playerID():
		return "the player"
	case b.isTownsfolk(id):
		return b.Entities[id].Name
	}
	return "the " + b.Entities[id].Name
}

// placeLeft is the place someone going out left, for the narrator; towns
// from before it record no such thing.
func (b *Bakery) placeLeft(floor string) string {
	if b.ContentVersion < narratorVersion {
		return ""
	}
	return floor
}

func validEpigraph(e Epigraph) bool {
	return plainText(e.Text, 300) && plainText(e.Source, 80) && !strings.ContainsAny(e.Text+e.Source, "{}")
}
