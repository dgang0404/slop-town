// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// The allotment show (docs/plans/growing.md; owner, 15 December 2026: "a
// little rivalry over the biggest marrow"). Once in summer and once in
// autumn, on a day the seed picks, the allotments put a table out. Anyone,
// player or townsperson, can enter one thing they grew themselves, on a
// plot, a bench or at home. A couple of hours later the secretary judges:
// how well it's grown and shown is a roll with the grower's care and
// coordination. The best has a rosette, and what was shown goes to the
// town's table. A card on the shed gives notice in the days before.

// AllotmentShow is the last show there was, or the one that's on.
type AllotmentShow struct {
	Day     int64
	Entries []ShowEntry
	Judged  bool
}

// ShowEntry is one thing on the table. Best first, once it's judged.
type ShowEntry struct {
	Who, Item, Name string
	Score           int
}

// Seeded: each draws its own (seeded_number.go).
var (
	showOpens   = seededNumber{"allotment show opens", 9 * 60, 11 * 60}   // The minute entries open.
	showLasts   = seededNumber{"allotment show lasts", 100, 150}          // Minutes until the judging.
	showNotice  = seededNumber{"allotment show notice", 3, daysPerSeason} // Days before that the card goes up.
	showGoes    = seededNumber{"allotment show goes", 6, 12}              // Whether someone with something to enter goes along.
	showLingers = seededNumber{"allotment show lingers", 5, 25}           // Minutes they stay after the judging.
)

var showPhraseIDs = []string{"plot-show-enter", "plot-show-watch", "plot-show-first", "plot-show-second", "plot-show-third", "plot-show-you", "plot-show-none", "plot-show-today", "plot-show-tomorrow", "plot-show-days", "plot-show-rosette", "plot-show-rosette-waits", "plot-show-table", "plot-show-fail"}

// showDay is whether the allotment show is on this town day (from 1).
func (b *Town) showDay(day int64) bool {
	if day < 1 || b.ownPlotPlace(false) == nil {
		return false
	}
	count, gone := b.seasonAt(day - 1)
	if season := b.seasonNamed(count); season != "summer" && season != "autumn" {
		return false
	}
	return gone == 1+int64(seededSample(b.Seed, "plot/show/day", uint64(count))%uint64(b.seasonLength(slices.Index(seasons[:], b.seasonNamed(count)))-1))
}

// showOpensAt is the minute entries open, on a quarter hour as a card puts it.
func (b *Town) showOpensAt() int64 { return int64(b.number(showOpens)) / 15 * 15 }

// showOpen is whether entries are being taken now.
func (b *Town) showOpen(tick int64) bool {
	opens := b.showOpensAt()
	minute := b.ClockMinute(tick)
	return b.showDay(townDay(tick)) && minute >= opens && minute < opens+int64(b.number(showLasts))
}

// showNow is today's show, or nil before anyone has entered.
func (b *Town) showNow(tick int64) *AllotmentShow {
	if b.PlotShow != nil && b.PlotShow.Day == townDay(tick) {
		return b.PlotShow
	}
	return nil
}

func (b *Town) hasEntered(id string, tick int64) bool {
	s := b.showNow(tick)
	return s != nil && slices.ContainsFunc(s.Entries, func(e ShowEntry) bool { return e.Who == id })
}

// grownBy is whether someone grew an item themselves on a plot, a bench or
// at home, by how it was made (plots.go, gardens.go).
func (b *Town) grownBy(id, item string) bool {
	name := strings.TrimPrefix(item, b.worldPrefix())
	for _, from := range []string{"plot-", "bench-", "garden-"} {
		if strings.HasPrefix(name, from+url.PathEscape(id)+"-") {
			return true
		}
	}
	return false
}

// showable is what someone has in their hands that they grew themselves, by
// name, the lowest ID first for each.
func (b *Town) showable(id string) map[string]string {
	out := map[string]string{}
	for item, e := range b.Entities {
		if e.Placement.HolderID == id && !e.Gone && b.grownBy(id, item) && (out[e.Name] == "" || item < out[e.Name]) {
			out[e.Name] = item
		}
	}
	return out
}

// showOptions are the entries someone at the allotments could make now.
func (b *Town) showOptions(id string) []string {
	if glass, there := b.ownPlotAt(id); !there || glass || b.isChild(id) || !b.showOpen(b.now) || b.hasEntered(id, b.now) {
		return nil
	}
	var moves []string
	for name := range b.showable(id) {
		moves = append(moves, "enter "+name)
	}
	slices.Sort(moves)
	return moves
}

// enterShow puts something on the table.
func (b *Town) enterShow(id, name string) spatialEffect {
	return spatialEffect{kind: "show_entered", entityID: id, entity: b.Entities[id], payload: EventPayload{Body: name, ItemID: b.showable(id)[name]},
		message: b.fillPhrase("plot-show-enter", "", map[string]string{"item": name})}
}

// installEntry keeps an entry, and takes the thing onto the table.
func (b *Town) installEntry(event Event) error {
	item := event.Payload.ItemID
	if e, ok := b.Entities[item]; !ok || e.Gone || e.Placement.HolderID != event.ActorID {
		return fmt.Errorf("bad show entry %q", item)
	}
	next := AllotmentShow{Day: townDay(event.Tick)}
	if s := b.showNow(event.Tick); s != nil {
		next.Entries = slices.Clone(s.Entries) // A staged turn shares it with the committed state.
	}
	e := b.Entities[event.ActorID]
	score := 1 + int(seededSample(b.Seed, "plot/show/"+item, uint64(next.Day))%20) + modifier(e.Careful) + modifier(e.Coordination)
	next.Entries = append(next.Entries, ShowEntry{event.ActorID, item, event.Payload.Body, score})
	b.PlotShow = &next
	b.makeGone(item)
	return nil
}

// judgeShow judges the table once its time is up. Called each minute.
func (b *Town) judgeShow(tick int64) {
	s := b.showNow(tick)
	if s == nil || s.Judged || b.showOpen(tick) {
		return
	}
	next := AllotmentShow{Day: s.Day, Judged: true, Entries: slices.Clone(s.Entries)}
	slices.SortStableFunc(next.Entries, func(x, y ShowEntry) int {
		if x.Score != y.Score {
			return y.Score - x.Score
		}
		return strings.Compare(x.Who, y.Who)
	})
	b.PlotShow = &next
	for i, entry := range next.Entries[:min(3, len(next.Entries))] {
		e := b.Entities[entry.Who]
		if e.Dead {
			continue
		}
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(entry.Who), FeltPleased, FeltMorePleased, FeltEased)
		b.Entities[entry.Who] = e
		if i == 0 {
			b.giveRosette(entry.Who, next.Day)
		}
	}
	b.note(b.ownPlotPlace(false).Worker, "show_judged", EventPayload{})
}

// giveRosette hands the winner their rosette, or leaves it at the
// allotments for them if they've gone or their hands are full.
func (b *Town) giveRosette(id string, day int64) {
	item := SpatialEntity{Kind: Item, Portable: true, Name: b.phrase("plot-show-rosette", "red rosette"), Placement: Placement{HolderID: id}}
	if !b.rosetteInHand(id) {
		item.Placement = Placement{Cell: b.ownPlotPlace(false).Entry}
	}
	b.Entities[fmt.Sprintf("%srosette-%d", b.worldPrefix(), day)] = item
}

func (b *Town) rosetteInHand(id string) bool {
	glass, there := b.ownPlotAt(id)
	return there && !glass && b.canCarry(id, SpatialEntity{Kind: Item, Name: "rosette", Portable: true}, true) == nil
}

// showWitness is the show as someone at the allotments sees it.
func (b *Town) showWitness(viewer string, e Event) string {
	if glass, there := b.ownPlotAt(viewer); !there || glass || !b.Entities[viewer].aware() {
		return ""
	}
	switch {
	case e.Kind == "show_entered" && e.ActorID != viewer:
		return b.fillPhrase("plot-show-watch", "", map[string]string{"who": capitalize(b.theName(e.ActorID)), "item": e.Payload.Body})
	case e.Kind == "show_judged" && b.PlotShow != nil && b.PlotShow.Judged:
		return b.showResults(viewer)
	}
	return ""
}

// showResults is the secretary reading out the cards.
func (b *Town) showResults(viewer string) string {
	var lines []string
	mine := -1
	for i, entry := range b.PlotShow.Entries {
		if entry.Who == viewer {
			mine = i
		}
		if i > 2 {
			continue
		}
		who := b.theName(entry.Who)
		if entry.Who == viewer {
			who = b.phrase("plot-show-you", "you")
		}
		lines = append(lines, b.fillPhrase([]string{"plot-show-first", "plot-show-second", "plot-show-third"}[i], "", map[string]string{"who": who, "item": entry.Name}))
	}
	if mine > 2 {
		lines = append(lines, b.fillPhrase("plot-show-none", "", map[string]string{"item": b.PlotShow.Entries[mine].Name}))
	}
	if mine == 0 && b.Entities[fmt.Sprintf("%srosette-%d", b.worldPrefix(), b.PlotShow.Day)].Placement.HolderID != viewer {
		lines = append(lines, b.phrase("plot-show-rosette-waits", ""))
	}
	return strings.Join(lines, " ")
}

// showCard is the notice on the shed in the days before a show, and the
// table on the day; "" the rest of the year.
func (b *Town) showCard(day int64) string {
	hour := b.spokenClock(b.showOpensAt())
	for n := range int64(b.number(showNotice)) {
		if !b.showDay(day + n) {
			continue
		}
		switch n {
		case 0:
			if b.showOpen(b.now) {
				return b.phrase("plot-show-table", "")
			}
			if b.ClockMinute(b.now) >= b.showOpensAt() {
				return ""
			}
			return b.fillPhrase("plot-show-today", "", map[string]string{"hour": hour})
		case 1:
			return b.fillPhrase("plot-show-tomorrow", "", map[string]string{"hour": hour})
		}
		return b.fillPhrase("plot-show-days", "", map[string]string{"days": numberWord(int(n)), "hour": hour})
	}
	return ""
}

// fromLarder is something someone grew themselves in their larder, or "".
func (b *Town) fromLarder(id string) string {
	home := b.homeOf(id)
	if home == nil {
		return ""
	}
	larder, best := b.larderOn(home.FloorID), ""
	for item, e := range b.Entities {
		if larder != "" && e.Placement.HolderID == larder && !e.Gone && b.grownBy(id, item) && (best == "" || item < best) {
			best = item
		}
	}
	return best
}

// plotShowTurn takes a townsperson with something they've grown to the show, if
// they're free and they go in for it, and keeps them there for the judging.
func (b *Town) plotShowTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day := townDay(tick)
	if e.ShowUntil == 0 {
		if !b.showOpen(tick) {
			return spatialEffect{}, false
		}
		opens := b.showOpensAt()
		sets := opens + int64(seededSample(b.Seed, "plot/show/sets off/"+id, uint64(day))%uint64(b.number(showLasts)/2))
		bz := b.ownPlotPlace(false)
		if b.ClockMinute(tick) != sets || b.isChild(id) || !b.shopOpen(bz, tick) || b.worksShifts(id) && !b.offWork(id, day) ||
			b.homeAt(e.Placement.Cell) != b.homeOf(id) || b.onShift(id) || b.residentBusy(id, tick) || b.gameOf(id) != "" ||
			b.grieving(id) || b.exhausted(e) || e.needsToilet(tick) || b.hasEntered(id, tick) {
			return spatialEffect{}, false
		}
		larder := b.fromLarder(id)
		ripe := e.Plot != nil && e.Plot.Crop != "" && b.plotStage(*e.Plot, tick) == "ripe" // To pick on the way in.
		if len(b.showable(id)) == 0 && !ripe && (larder == "" || b.canCarryThing(id, larder, b.Entities[larder], true) != nil) ||
			!b.check("plot/show/goes/"+id, uint64(day), b.numberOf(id, showGoes), modifier(e.Outgoing), modifier(e.Careful)) {
			return spatialEffect{}, false
		}
		if len(b.showable(id)) == 0 && !ripe {
			item := b.Entities[larder]
			item.Placement = Placement{HolderID: id}
			b.Entities[larder] = item
		}
		e.ShowUntil = tickAt(day, opens+int64(b.number(showLasts))) + b.minutesOf(id, showLingers)
		b.Entities[id] = e
	}
	bz := b.ownPlotPlace(false)
	glass, there := b.ownPlotAt(id)
	there = there && !glass
	if bz == nil || tick >= e.ShowUntil || !b.shopOpen(bz, tick) || b.exhausted(e) || e.needsToilet(tick) {
		e.ShowUntil = 0
		b.Entities[id] = e
		if !there {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoOut}), true
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	if !there {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}}), true
	}
	if enter := b.showOptions(id); len(enter) > 0 {
		return act(Proposal{Action: ActionPlot, Args: ActionArgs{Body: enter[0]}}), true
	}
	if b.showOpen(tick) && !b.hasEntered(id, tick) && slices.Contains(b.plotOptions(id), "pick") &&
		b.canCarry(id, SpatialEntity{Kind: Item, Name: "bag", Portable: true}, true) == nil {
		return act(Proposal{Action: ActionPlot, Args: ActionArgs{Body: "pick"}}), true
	}
	return spatialEffect{}, true // Looking along the table.
}

func (b *Town) validShow() error {
	s := b.PlotShow
	if s == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, e := range s.Entries {
		if item, ok := b.Entities[e.Item]; ok && !item.Gone || b.Entities[e.Who].Kind != Actor || seen[e.Who] || e.Name == "" {
			return fmt.Errorf("invalid show entry by %q", e.Who)
		}
		seen[e.Who] = true
	}
	if !b.showDay(s.Day) || len(s.Entries) == 0 {
		return fmt.Errorf("invalid allotment show")
	}
	return nil
}
