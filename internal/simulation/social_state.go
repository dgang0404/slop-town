// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

func (b *Town) validSocial(id string, e SpatialEntity) error {
	if e.StrollUntil == 0 && e.EveningAt == "" && e.ListeningThrough == 0 && len(e.Bonds) == 0 && e.Comic == nil && e.OutTogether == nil && e.DateEvidence == nil && e.WitnessedWedding == nil {
		return nil
	}
	person := func(z string) bool { return z != id && b.Entities[z].Kind == Actor }
	bad := func() error { return fmt.Errorf("invalid relationship record for %q", id) }
	if e.Kind != Actor || e.ListeningThrough < 0 || e.StrollUntil < 0 || !b.validEvening(e) {
		return bad()
	}
	if m := e.Comic; m != nil && (m.Sequence == 0 || m.Tick <= 0 || m.Kind != "spilled" && m.Kind != "shutout" || m.Reaction != "" && m.Reaction != "escape" && m.Reaction != "contain") {
		return bad()
	}
	if w := e.WitnessedWedding; w != nil && (!person(w.A) || !person(w.Z) || w.A == w.Z || w.Tick <= 0 || b.isChild(w.A) || b.isChild(w.Z)) {
		return bad()
	}
	if d := e.DateEvidence; d != nil && (!person(d.A) || !person(d.Z) || d.A == d.Z || d.Tick <= 0 || b.isChild(d.A) || b.isChild(d.Z) || d.InConfidence != "" && (!person(d.InConfidence) || d.Saw || d.InConfidence == d.A || d.InConfidence == d.Z)) {
		return bad()
	}
	if t := e.OutTogether; t != nil {
		if !person(t.Other) || t.Until <= 0 || b.businessOn(t.Place) == nil {
			return bad()
		}
		switch t.Topic {
		case "time", toothTrip:
		case "casual":
			// Someone waiting doesn't yet know why nobody came.
			if !e.Dead && !b.Entities[t.Other].Dead && (!b.courtshipFree(id) || !b.courtshipFree(t.Other) || !b.adults(id, t.Other)) {
				return bad()
			}
		case "date", "secret":
			if b.isChild(id) || b.isChild(t.Other) || b.kin(id, t.Other) {
				return bad()
			}
		default:
			return bad()
		}
	}
	for z, r := range e.Bonds {
		if !person(z) || r.Last < 0 || r.Since < 0 || r.RefusedUntil < 0 || r.LastTalk < 0 || r.Outings < 0 || r.Support < 0 || r.Rank < 0 || r.Rank > 3 || r.SpaceBy != "" && r.SpaceBy != id && r.SpaceBy != z {
			return bad()
		}
		if r.LastOuting != "" && b.businessOn(r.LastOuting) == nil {
			return bad()
		}
		if r.OfferTick < 0 || (r.OfferTick == 0) != (r.Offer == "") {
			return bad()
		}
		if r.Engaged && (e.Partner != z || e.Married) || r.Separated && (!e.Married || e.Partner != z) {
			return bad()
		}
		reverse := b.Entities[z].Bonds[id]
		if r.LastDate != reverse.LastDate || r.LastDate < 0 || r.LastDate > 0 && !e.Dead && !b.Entities[z].Dead && (!b.courtshipFree(id) || !b.courtshipFree(z) || !b.adults(id, z) || r.Outings == 0) {
			return bad()
		}
		if r.Rank != reverse.Rank || r.Engaged != reverse.Engaged || r.AtOdds != reverse.AtOdds || r.Separated != reverse.Separated || r.Former != reverse.Former || r.Estranged != reverse.Estranged {
			return bad()
		}
	}
	return nil
}
