// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// What there is to do on a shift, to pick from (owner, 27 December 2026: "im
// tying to lplay 2 times tops and talk to a few ppl and do 1-3 suplly chani";
// the shape by the question tool: "I pick from a few"). It offers more than
// anybody needs, and leaving some undone is fine. The rest of the shift runs
// by itself. Each thing is an ordinary command, so nothing here is a rule.

const (
	shiftGamesMost = 2 // The most mini-games offered in a shift (owner: "2 times tops").
	shiftTalksMost = 3 // The most people offered to talk to at once ("a few").
)

var shiftListIDs = []string{"shift-game", "shift-game-again", "shift-talk", "shift-rest", "shift-packed", "shift-carried", "shift-put", "shift-later", "shift-away", "shift-left"}

// ShiftItem is one thing to do, and the command that does it; "" for one
// that's done, or not ready yet.
type ShiftItem struct {
	Say, Command string
	Done         bool
}

// ShiftItems are the observer's to pick from today. It's empty off shift.
func (b Town) ShiftItems(scene Scene) (items []ShiftItem) {
	b.now = scene.tick
	id, day := scene.ObserverID, townDay(b.now)
	place, _, start, end, ok := b.workShiftOf(id)
	minute := b.ClockMinute(b.now)
	if !ok || b.offWork(id, day) || minute < start || minute >= end {
		return nil
	}
	here := b.onShiftHere(id)
	e := b.Entities[id]
	for _, p := range b.chainPartsOf(id, day) {
		vars := map[string]string{"goods": p.Goods, "place": b.placeName(p.To), "from": b.placeName(p.From)}
		item := ShiftItem{Done: p.Done}
		held := slices.ContainsFunc(b.Deliveries, func(d Delivery) bool {
			return d.To == p.To && b.Entities[d.Item].Placement.HolderID == id
		})
		switch p.Part {
		case partPack:
			item.Say = b.fillPhrase("chain-part-pack", "Pack up the {goods} for {place}", vars)
			if p.Done {
				item.Say = b.fillPhrase("shift-packed", "The {goods} for {place}: packed", vars)
			} else if p.Ready && here {
				item.Command = "pack the goods"
			}
		case partCarry:
			item.Say = b.fillPhrase("chain-part-carry", "Take the {goods} to {place}", vars)
			switch {
			case p.Done:
				item.Say = b.fillPhrase("shift-carried", "The {goods} for {place}: taken round", vars)
			case held:
				if e.Placement.Cell.FloorID != p.To {
					item.Command = "go to " + b.placeName(p.To)
				}
			case p.Ready:
				item.Command = "pick up the " + p.Goods
			}
		default:
			item.Say = b.fillPhrase("chain-part-put-out", "Put out the {goods} from {from}", vars)
			if p.Done {
				item.Say = b.fillPhrase("shift-put", "The {goods} from {from}: put out", vars)
			} else if p.Ready && here {
				item.Command = "put the goods out"
			}
		}
		if item.Command == "" && !item.Done {
			switch {
			case held:
				item.Say += b.phrase("shift-later", " (hand it to somebody who works there)")
			case p.Part != partCarry && p.Ready:
				item.Say += b.phrase("shift-away", " (back at work)")
			default:
				item.Say += b.phrase("shift-left", " (not ready yet)")
			}
		}
		items = append(items, item)
	}
	if !here {
		return items
	}
	if duties := b.tasksInReach(id); len(duties) > 0 && slices.Contains(jobGameKinds, duties[0].Kind) {
		played := 0
		if e.Attendance.GameDay == day {
			played = e.Attendance.Games
		}
		words := b.wordsFor(id, duties[0].Action)
		if vars := map[string]string{"work": strings.TrimSpace(words.Doing + " " + words.Thing)}; played < shiftGamesMost {
			line, fallback := "shift-game", "Play {work} as a game"
			if played > 0 {
				line, fallback = "shift-game-again", "Another game of {work}"
			}
			items = append(items, ShiftItem{Say: b.fillPhrase(line, fallback, vars), Command: "work game"})
		}
	}
	talks := 0
	for _, who := range b.peopleOn(place) {
		w := b.Entities[who]
		if talks == shiftTalksMost {
			break
		}
		if last := e.Bonds[who].LastTalk; who == id || !w.aware() || w.Dead || !scene.hasTarget(who) || last > 0 && townDay(last) == day {
			continue
		}
		talks++
		name := b.theName(who)
		items = append(items, ShiftItem{Say: b.fillPhrase("shift-talk", "Have a word with {name}", map[string]string{"name": name}), Command: "talk to " + name})
	}
	return append(items, ShiftItem{Say: b.phrase("shift-rest", "Get on with it, and let the rest of the shift go by"), Command: "work until something happens"})
}

// playedAtWork counts a work game begun today.
func (b *Town) playedAtWork(e *SpatialEntity) {
	if day := townDay(b.now); e.Attendance.GameDay != day {
		e.Attendance.GameDay, e.Attendance.Games = day, 0
	}
	e.Attendance.Games++
}
