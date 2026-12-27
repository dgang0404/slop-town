// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// A death, whoever's and however it came (docs/plans/mods.md, "A brawler's
// pack"). Being found, the word going round, grief, the laying-out, the
// funeral, the grave and the callers all follow a Passing. A mystery's
// victim has one inside the Mystery; every other death is in Town.Deaths, in
// the order they happened. Several can be under way at once.
type Passing struct {
	Victim    string
	Done      bool   `json:",omitempty"` // It has happened.
	CrimeTick int64  `json:",omitempty"` // When.
	By        string `json:",omitempty"` // Whose blow it was, outside a mystery.
	Answered  bool   `json:",omitempty"` // They've been taken for it (brawl_dying.go).
	Found     bool   `json:",omitempty"` // The town has heard.
	FoundTick int64  `json:",omitempty"` // When it did.
	FoundBy   string `json:",omitempty"` // Who came across the body (body_found.go).
	SeenTick  int64  `json:",omitempty"` // When they did.
	// The papers (undertaker.go).
	Certifier  string `json:",omitempty"`
	PreparedBy string `json:",omitempty"`
	PutBack    int64  `json:",omitempty"` // Minutes the funeral is put back by sloppy papers, if it isn't yet set.
	// Laying out (laying_out.go).
	Bearer  string       `json:",omitempty"` // The officer on their way for the body.
	LaidOut int64        `json:",omitempty"` // When the body was laid out at home.
	FellAt  CellPosition `json:",omitzero"`  // Where a body carried home off the street had lain.
	// The funeral (funeral.go).
	FuneralTick int64 `json:",omitempty"` // When it starts, settled at the laying-out.
	Buried      int64 `json:",omitempty"` // When the dead were laid to rest.
}

// passings are the deaths that have happened, the latest first.
func (b *Town) passings() []Passing {
	m := b.Mystery
	if len(b.Deaths) == 0 && (m == nil || !m.Done) {
		return nil
	}
	out := slices.Clone(b.Deaths)
	slices.Reverse(out)
	if m != nil && m.Done {
		at := slices.IndexFunc(out, func(p Passing) bool { return p.CrimeTick < m.CrimeTick })
		if at < 0 {
			at = len(out)
		}
		out = slices.Insert(out, at, m.Passing)
	}
	return out
}

// deathOf is someone's death, if they've died.
func (b *Town) deathOf(victim string) (Passing, bool) {
	if m := b.Mystery; m != nil && m.Done && m.Victim == victim {
		return m.Passing, true
	}
	if i := slices.IndexFunc(b.Deaths, func(p Passing) bool { return p.Victim == victim }); i >= 0 {
		return b.Deaths[i], true
	}
	return Passing{}, false
}

// setPassing puts a changed death back. A staged turn shares the lists, so
// they're copied.
func (b *Town) setPassing(p Passing) {
	if b.ofMystery(p) {
		m := *b.Mystery
		m.Passing = p
		b.Mystery = &m
		return
	}
	b.Deaths = slices.Clone(b.Deaths)
	if i := slices.IndexFunc(b.Deaths, func(d Passing) bool { return d.Victim == p.Victim }); i >= 0 {
		b.Deaths[i] = p
		return
	}
	b.Deaths = append(b.Deaths, p)
}

func (b *Town) ofMystery(p Passing) bool { return b.Mystery != nil && b.Mystery.Victim == p.Victim }

// killerOf is whose doing a death was: the mystery's culprit, or whoever
// struck the blow. "" for nobody.
func (b *Town) killerOf(p Passing) string {
	if b.ofMystery(p) {
		return b.Mystery.Culprit
	}
	return p.By
}

// passingKey keeps one death's draws apart from another's. A mystery's keep
// the names they've always had.
func (b *Town) passingKey(p Passing, key string) string {
	if b.ofMystery(p) {
		return key
	}
	return key + "/" + p.Victim
}

// known reports whether word of someone's death has gone round.
func (b *Town) deathKnown(id string) bool {
	p, ok := b.deathOf(id)
	return ok && p.Found
}

// heard spreads the word of a death: it's news now, and the grieving can be
// told sorry again, and the book signed again, for this one.
func (b *Town) heard(p Passing, tick int64) {
	p.Found, p.FoundTick = true, tick // FoundTick starts the law's part (mystery_law.go).
	b.setPassing(p)
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if !e.SignedCondolences && (len(e.Condoled) == 0 || b.mourns(id) != p.Victim) {
			continue
		}
		e.SignedCondolences = false
		if b.mourns(id) == p.Victim {
			e.Condoled = nil
		}
		b.Entities[id] = e
	}
	b.note(p.Victim, "body_found", EventPayload{Target: p.Victim})
}

// stopLiving ends all that someone was in the middle of.
func (b *Town) stopLiving(id string, tick int64) {
	v := b.Entities[id]
	if v.BusyWith == ActionStudy && v.ReadingFrom != 0 {
		b.finishStudy(id, &v, tick) // Count the sitting cut short (reading.go).
	}
	v.Dead, v.Seated, v.HiddenBehind, v.BusyWith, v.BusyUntil, v.ReadingFrom = true, false, "", "", 0, 0
	v.Asleep, v.WakeAt, v.SleptNight, v.Pause = false, 0, 0, Pause{} // Their nights and breaks are over (validNight).
	b.Entities[id] = v
}

// die is someone's death outside a mystery. mark is what's seen of it close
// to; by is whose blow it was, or "".
func (b *Town) die(id, by, mark string, tick int64) {
	b.stopLiving(id, tick)
	v := b.Entities[id]
	v.CloseDetail = mark
	v.WardUntil, v.WardTended, v.WardVisitor, v.WardAsked, v.WardVisitUntil, v.HelpingToWard = 0, false, "", "", 0, ""
	v.WalkWith, v.WalkAsked, v.OutTogether, v.Tailing, v.Sinking = nil, nil, nil, nil, nil
	b.Entities[id] = v
	b.Ward = slices.DeleteFunc(slices.Clone(b.Ward), func(p string) bool { return p == id })
	b.Reactions = slices.DeleteFunc(slices.Clone(b.Reactions), func(r Reaction) bool { return r.Who == id })
	b.setPassing(Passing{Victim: id, Done: true, CrimeTick: tick, By: by})
}

// passingNews is the word that goes round of a death outside a mystery.
func (b *Town) passingNews(viewer, victim string) string {
	p, ok := b.deathOf(victim)
	if !ok || !p.Found || b.ofMystery(p) || viewer == victim {
		return ""
	}
	name := b.Entities[victim].Name
	return b.fillPhrase("death-news", "Word goes round: "+name+" has died.", map[string]string{"name": name})
}

func (b *Town) validPassings() bool {
	for i, p := range b.Deaths {
		if !p.Done || b.ofMystery(p) || !b.Entities[p.Victim].Dead || p.By != "" && b.Entities[p.By].Kind != Actor ||
			p.Found && (p.FoundTick < p.CrimeTick) || !p.Found && p.FoundTick != 0 || !b.validFinder(p) ||
			slices.ContainsFunc(b.Deaths[:i], func(d Passing) bool { return d.Victim == p.Victim }) {
			return false
		}
	}
	graves := 0
	all := b.passings()
	if m := b.Mystery; m != nil && !m.Done {
		all = append(all, m.Passing) // Nothing of a funeral before there's a death.
	}
	for _, p := range all {
		if !b.validLayingOut(p) || !b.validFuneral(p) {
			return false
		}
		if p.Buried != 0 && b.graveyard() != nil {
			graves++
		}
	}
	for id := range b.Entities {
		if b.isGrave(id) {
			graves--
		}
	}
	return graves == 0
}

// graveID is the grave of a mystery's victim, once they're buried.
func (b *Town) graveID() string { return b.worldPrefix() + "grave" }

// graveOf is the grave of anyone, once they're buried.
func (b *Town) graveOf(victim string) string {
	if b.Mystery != nil && b.Mystery.Victim == victim {
		return b.graveID()
	}
	return b.graveID() + "-" + strings.TrimPrefix(victim, b.worldPrefix())
}

func (b *Town) isGrave(id string) bool {
	return id == b.graveID() || strings.HasPrefix(id, b.graveID()+"-")
}
