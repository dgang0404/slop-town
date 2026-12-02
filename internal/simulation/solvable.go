// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"
)

// Every seed must be solvable (docs/plans/murder-mystery.md, step 9). The
// mystery must always leave enough to name the culprit, the place and the
// weapon:
//   - The place. The town is told where the body lies.
//   - The weapon. The harm on the body narrows it down, so the murder
//     weapon's harm must differ from every other weapon's, and the trace is
//     on it, at the culprit's home.
//   - The culprit. Asked about last night, the culprit gives an alibi naming
//     a witness, and asking the witness finds the lie out. So there must be a
//     grown-up townsperson to name, outside the culprit's household.
//
// If a draw falls short, the seed draws the whole mystery again, with the
// count of draws mixed in, up to 20 times: it stays deterministic and no
// clue is placed by hand. The first draw is the one older towns had.
//
// The crime must also happen. A culprit who lives with the victim, when the
// crime is out on the street, used to wait at home for a victim who had gone
// out, every evening; now they follow them out (crime.go). A tuning check
// plays 300 seeds through the crime night to confirm every one is found and
// can be solved.
const (
	solvableVersion = 93
	maxDraws        = 20
)

// drawStream names a seed stream for a draw of the mystery: the first draw
// keeps the names older towns used.
func drawStream(name string, draw int) string {
	if draw == 0 {
		return name
	}
	return fmt.Sprintf("%s/draw-%d", name, draw)
}

// unsolvable says why the town's mystery couldn't be solved, or "".
func (b *Bakery) unsolvable() string {
	m := b.Mystery
	weapon, ok := b.weaponKind(SpatialEntity{Weapon: b.weaponID(m.Weapon)})
	if !ok {
		return "the weapon isn't in the pack"
	}
	for _, w := range b.Content.Weapons {
		if w.ID != weapon.ID && w.Harm == weapon.Harm {
			return "the harm doesn't tell the weapon from the " + w.Name
		}
	}
	if b.alibiWitness(b.playerID()) == "" {
		return "the culprit has nobody to name in an alibi that could be checked"
	}
	return ""
}

// weaponID is the pack's ID for a weapon's entity ID.
func (b *Bakery) weaponID(entity string) string {
	id, ok := strings.CutPrefix(entity, url.PathEscape(b.WorldID)+"/"+weaponPrefix)
	if !ok {
		return ""
	}
	return id
}

// Unsolvable says why a town's mystery couldn't be solved, or "", for developer tools and tuning.
func (b *Bakery) Unsolvable() string {
	if b.Mystery == nil {
		return ""
	}
	return b.unsolvable()
}
