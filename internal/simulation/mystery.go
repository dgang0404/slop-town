// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// The murder mystery's lists (docs/plans/murder-mystery.md, step 3). The
// mystery is mod-only content: its rules live here in the simulation, and are
// switched on only by a pack whose lists.json sets the "mystery" theme, which
// needs the "death" theme too. Its words are the pack's own:
//   - weapons: each with a name, the harm it leaves, told plainly and without
//     gore, and a trace that examining it can find;
//   - motives: why someone might have done it, with {victim} for the victim;
//   - mystery_narration: the mod's own narrator lines for the discovery, a
//     wrong accusation, the mystery solved, and the culprit getting away.
//
// The base game has none of these, and a mystery pack must supply them all.
const (
	ThemeMystery = "mystery"

	minWeapons = 3
)

// Weapon is one thing a mystery's culprit might have used.
type Weapon struct {
	ID    string
	Name  string // Such as “rolling pin”.
	Harm  string // What examining the victim finds, such as “a bruise at the temple”.
	Trace string // What examining the weapon finds, such as “a smear of flour on its handle”.
	Look  string `json:",omitempty"` // Its build, which examining it always shows, such as “long and round, and heavy at the ends” (depth.go).
}

// Motive is one reason someone might have done it.
type Motive struct {
	ID, Text string
	Past     string `json:",omitempty"` // What between culprit and victim it fits: "quarrelled", "lied", or "" for any (reread.go).
}

// NarrationLine is one of the mod's own narrator lines, by the moment it is for.
type NarrationLine struct{ ID, Text string }

// mysteryMoments are the narrator lines a mystery needs, and the
// placeholders each may use.
var mysteryMoments = map[string][]string{
	"found":   {"{victim}", "{place}"},
	"wrong":   {"{accused}"},
	"solved":  {"{culprit}", "{victim}", "{place}", "{weapon}", "{motive}"},
	"escaped": {"{culprit}", "{motive}"}, // {motive} is the motive's text, with its victim named.
}

// validMystery checks a town's mystery lists against its themes.
func (c *TownContent) validMystery() error {
	mystery := slices.Contains(c.Themes, ThemeMystery)
	if !mystery {
		if len(c.Weapons) > 0 || len(c.Motives) > 0 || len(c.MysteryNarration) > 0 {
			return fmt.Errorf("mystery lists without the mystery theme")
		}
		return nil
	}
	if !slices.Contains(c.Themes, ThemeDeath) {
		return fmt.Errorf("the mystery theme needs the death theme")
	}
	if len(c.Weapons) < minWeapons {
		return fmt.Errorf("a mystery needs at least %d weapons", minWeapons)
	}
	if err := checkList("weapons", c.Weapons, func(w Weapon) string { return w.ID }, func(w Weapon) bool {
		return plainText(w.Name, 40) && plainText(w.Harm, 120) && plainText(w.Trace, 120) && (w.Look == "" || plainText(w.Look, 120)) &&
			!strings.ContainsAny(w.Name+w.Harm+w.Trace+w.Look, "{}")
	}); err != nil {
		return err
	}
	if err := checkList("motives", c.Motives, func(m Motive) string { return m.ID }, func(m Motive) bool {
		return plainText(m.Text, 200) && onlyPlaceholders(m.Text, "{victim}") && validMotivePast(m)
	}); err != nil {
		return err
	}
	if err := checkList("mystery narration", c.MysteryNarration, func(n NarrationLine) string { return n.ID }, func(n NarrationLine) bool {
		allowed, known := mysteryMoments[n.ID]
		if !known {
			allowed, known = optionalMoments[n.ID] // mystery_law.go
		}
		return known && plainText(n.Text, 300) && onlyPlaceholders(n.Text, allowed...)
	}); err != nil {
		return err
	}
	for moment := range mysteryMoments {
		if !slices.ContainsFunc(c.MysteryNarration, func(n NarrationLine) bool { return n.ID == moment }) {
			return fmt.Errorf("mystery narration needs a %q line", moment)
		}
	}
	return nil
}

// onlyPlaceholders reports whether text uses no braces but these placeholders.
func onlyPlaceholders(text string, allowed ...string) bool {
	for _, p := range allowed {
		text = strings.ReplaceAll(text, p, "")
	}
	return !strings.ContainsAny(text, "{}")
}

// The mystery's setup (step 4). When a town is made with a mystery pack, the
// seed decides what will happen on the first evening: who will die, who will
// do it, with which of the pack's weapons, why, where, and when. Every weapon
// on the pack's list is a real thing somewhere in town, so a red herring is
// as solid as the real one. The murder weapon is kept at the culprit's home,
// the others at other homes, in the shops and in the workplace's crate. The
// crime itself is played out by the rules (crime.go).
const (
	crimeEarliest = 19 * 60 // The first evening, from 19:00 ...
	crimeLatest   = 21 * 60 // ... to 21:00.

	PlaceStreet = "street" // On the street outside the victim's home, out walking.
	PlaceHome   = "home"   // In the victim's home, let in by the victim.

	weaponPrefix = "weapon-"
)

// Mystery is what the seed decided, saved so it replays and so developer
// tools can check a game. Nothing in it is shown to players.
type Mystery struct {
	Victim    string
	Culprit   string
	Weapon    string // The murder weapon's entity ID.
	Motive    string // A motive ID.
	Place     string // PlaceStreet or PlaceHome.
	Evening   int64  // The tick the culprit sets out.
	Done      bool   `json:",omitempty"` // The crime has happened (crime.go).
	CrimeTick int64  `json:",omitempty"`
	Found     bool   `json:",omitempty"` // The body has been found.
	Draw      int    `json:",omitempty"` // How many times the seed drew again to make it solvable (solvable.go).
	// Accusing (accuse.go).
	Wrong   map[string]int `json:",omitempty"` // Wrong accusations, by accuser.
	Solved  string         `json:",omitempty"` // Who named the culprit, place and weapon.
	Escaped bool           `json:",omitempty"` // An accuser's last guess was wrong, and the culprit got away.
	// The culprit's fear (fear.go).
	Feared   []string `json:",omitempty"` // Who the culprit fears: those who asked about last night or confronted them.
	Disposed bool     `json:",omitempty"` // The culprit has got rid of the weapon.
	Confided string   `json:",omitempty"` // Who the culprit told (confide.go).
	FearTick int64    `json:",omitempty"` // The first feared encounter, in a sized town.
	// With the law (mystery_law.go).
	Certifier  string `json:",omitempty"`
	PreparedBy string `json:",omitempty"`
	PutBack    int64  `json:",omitempty"` // Minutes the funeral is put back by sloppy papers, if it isn't yet set (undertaker.go).
	FoundTick  int64  `json:",omitempty"` // When the town heard of it.
	FoundBy    string `json:",omitempty"` // Who came across the body (body_found.go).
	SeenTick   int64  `json:",omitempty"` // When they did.
	Outcome    string `json:",omitempty"` // taken, owned_up or got_away.
	OwningUp   bool   `json:",omitempty"` // The culprit is on their way to own up.
	// Laying out (laying_out.go).
	Bearer  string       `json:",omitempty"` // The officer on their way for the body.
	LaidOut int64        `json:",omitempty"` // When the body was laid out at home.
	FellAt  CellPosition `json:",omitzero"`  // Where a body carried home off the street had lain.
	// The funeral (funeral.go).
	FuneralTick int64 `json:",omitempty"` // When it starts, settled at the laying-out.
	Buried      int64 `json:",omitempty"` // When the dead were laid to rest.
}

// addMystery makes the seed's decisions and puts the weapons in town.
func (b *Town) addMystery() error {
	if b.Content == nil || !slices.Contains(b.Content.Themes, ThemeMystery) {
		return nil
	}
	var m *Mystery
	var victim, culprit string
	var murder Weapon
	weapons := b.Content.Weapons
	// The seed draws the mystery, and draws again, with the count of draws
	// mixed in, while it couldn't be solved (solvable.go).
	for draw := 0; ; draw++ {
		stream := func(name string) string { return drawStream(name, draw) }
		var adults []string
		for n := 1; n <= b.townsfolkCount(); n++ {
			if id := b.TownsfolkID(n); !b.isChild(id) {
				adults = append(adults, id)
			}
		}
		if len(adults) < 2 {
			return fmt.Errorf("a mystery needs at least two grown-ups among the townsfolk")
		}
		shuffle(b.Seed, stream("mystery/people"), adults)
		// The workplace can't yet carry on without its staff (death.go), so
		// the victim is someone else; the culprit may be anyone.
		i := slices.IndexFunc(adults, func(id string) bool { return !b.isStaffMember(id) })
		if i < 0 {
			return fmt.Errorf("a mystery needs a grown-up victim outside the workplace's staff")
		}
		victim = adults[i]
		adults = slices.Delete(slices.Clone(adults), i, i+1)
		culprit = adults[0]
		murder = weapons[seededSample(b.Seed, stream("mystery/weapon"), 0)%uint64(len(weapons))]
		m = &Mystery{
			Victim: victim, Culprit: culprit,
			Weapon:  url.PathEscape(b.WorldID) + "/" + weaponPrefix + murder.ID,
			Motive:  b.drawMotive(culprit, victim, stream("mystery/motive")),
			Place:   []string{PlaceStreet, PlaceHome}[seededSample(b.Seed, stream("mystery/place"), 0)%2],
			Evening: crimeEarliest - dayStartMinute + int64(seededSample(b.Seed, stream("mystery/evening"), 0)%uint64(crimeLatest-crimeEarliest+1)),
			Draw:    draw,
		}
		b.Mystery = m
		if b.unsolvable() == "" || draw == maxDraws {
			break
		}
	}
	// Where each weapon is kept: the murder weapon at the culprit's home, and
	// the others wherever the seed puts them, never with the victim.
	var spots []Placement
	for _, h := range b.Homes {
		if !h.livesIn(culprit) && !h.livesIn(victim) {
			spots = append(spots, Placement{Cell: h.Entry})
		}
	}
	for _, bz := range b.Businesses {
		if !b.notShop(&bz) { // Not under the law's nose (law.go), nor in the graveyard.
			spots = append(spots, Placement{Cell: bz.Entry})
		}
	}
	spots = append(spots, Placement{HolderID: b.supplyHolderID()})
	shuffle(b.Seed, "mystery/spots", spots)
	next := 0
	for _, w := range weapons {
		place := Placement{Cell: b.livingSquare(b.homeOf(culprit))} // Upstairs in a flat, not in its hall (upstairs.go).
		if w.ID != murder.ID {
			place = spots[next%len(spots)]
			next++
		}
		b.Entities[url.PathEscape(b.WorldID)+"/"+weaponPrefix+w.ID] = SpatialEntity{Name: w.Name, Kind: Item, Portable: true, Weight: 2, Weapon: w.ID, Placement: place}
	}
	// In a home where others live too, someone would always be watching, so
	// it happens out on the street instead.
	if h := b.homeOf(victim).household(); m.Place == PlaceHome && !(len(h) == 1 || len(h) == 2 && b.homeOf(victim).livesIn(culprit)) {
		m.Place = PlaceStreet
	}
	b.Mystery = m
	return nil
}

// weaponKind is the pack's entry for a weapon item.
func (b *Town) weaponKind(e SpatialEntity) (Weapon, bool) {
	if b.Content == nil {
		return Weapon{}, false
	}
	i := slices.IndexFunc(b.Content.Weapons, func(w Weapon) bool { return w.ID == e.Weapon })
	if i < 0 {
		return Weapon{}, false
	}
	return b.Content.Weapons[i], true
}

func (b *Town) validMysterySetup() error {
	for id, e := range b.Entities {
		if e.Weapon == "" {
			continue
		}
		w, ok := b.weaponKind(e)
		if !ok || b.Mystery == nil || id != url.PathEscape(b.WorldID)+"/"+weaponPrefix+w.ID || e.Kind != Item || e.Name != w.Name {
			return fmt.Errorf("invalid weapon %q", id)
		}
	}
	m := b.Mystery
	if m == nil {
		return nil
	}
	if b.Content == nil || !slices.Contains(b.Content.Themes, ThemeMystery) {
		return fmt.Errorf("a mystery in a town without one")
	}
	weapon, ok := b.weaponKind(b.Entities[m.Weapon])
	if !b.isTownsfolk(m.Victim) || b.isStaffMember(m.Victim) || !b.isTownsfolk(m.Culprit) || m.Victim == m.Culprit || b.isChild(m.Victim) || b.isChild(m.Culprit) ||
		!ok || weapon.ID == "" || (m.Place != PlaceStreet && m.Place != PlaceHome) ||
		!slices.ContainsFunc(b.Content.Motives, func(x Motive) bool { return x.ID == m.Motive }) ||
		m.Evening < 0 || b.ClockMinute(m.Evening) < crimeEarliest || b.ClockMinute(m.Evening) > crimeLatest ||
		m.Draw < 0 || m.Draw > maxDraws {
		return fmt.Errorf("invalid mystery")
	}
	return nil
}
