// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var sceneAppearancePhraseIDs = []string{
	"visible-label-open", "visible-label-closed",
	"visible-state-open", "visible-state-closed",
	"visible-label-sitting", "visible-label-crouching", "visible-label-lying-still",
	"visible-state-sitting", "visible-state-crouching", "visible-state-lying-still", "visible-state-standing",
	"visible-state-telephone-disconnected", "visible-state-telephone-working",
	"visible-label-carrying", "visible-state-carrying",
}

func (b *Town) catalogEntityAppearance(id string, e SpatialEntity, regrowth bool) (label, glyph, state string) {
	switch e.Kind {
	case Telephone:
		if e.Disconnected {
			return e.Name, "T", b.phrase("visible-state-telephone-disconnected", "disconnected")
		}
		return e.Name, "T", b.phrase("visible-state-telephone-working", "in working order")
	case Planter:
		return b.plantConditionAppearance(e.Growth.condition(regrowth), e.Name)
	case Door:
		name := e.Name
		if e.Open {
			label = b.fillPhrase("visible-label-open", "open "+name, map[string]string{"name": name})
			return label, "/", b.phrase("visible-state-open", "open")
		}
		label = b.fillPhrase("visible-label-closed", "closed "+name, map[string]string{"name": name})
		return label, "+", b.phrase("visible-state-closed", "closed")
	case Container:
		name := e.Name
		if e.Open {
			label = b.fillPhrase("visible-label-open", "open "+name, map[string]string{"name": name})
			return label, "c", b.phrase("visible-state-open", "open")
		}
		label = b.fillPhrase("visible-label-closed", "closed "+name, map[string]string{"name": name})
		return label, "C", b.phrase("visible-state-closed", "closed")
	case Actor:
		name := e.Name
		if e.Dead && b.deadLaidOut(id) {
			label = b.fillPhrase("visible-label-laid-out", name+", laid out", map[string]string{"name": name})
			return label, "a", b.phrase("visible-state-laid-out", "laid out") // laying_out.go
		}
		if e.Dead {
			label = b.fillPhrase("visible-label-lying-still", name+" lying still", map[string]string{"name": name})
			return label, "a", b.phrase("visible-state-lying-still", "lying still")
		}
		if e.down() {
			state = woundWord(e.Hurt)
			return name + " " + state, "a", state
		}
		if e.HiddenBehind != "" {
			label = b.fillPhrase("visible-label-crouching", name+" crouching", map[string]string{"name": name})
			return label, "a", b.phrase("visible-state-crouching", "crouching")
		}
		if b.atTheTable(e) {
			label = b.fillPhrase("visible-label-at-table", name+" sitting at the table", map[string]string{"name": name})
			return label, "a", b.phrase("visible-state-at-table", "sitting at the table") // table_seats.go
		}
		if e.Seated {
			label = b.fillPhrase("visible-label-sitting", name+" sitting", map[string]string{"name": name})
			return label, "a", b.phrase("visible-state-sitting", "sitting")
		}
		if load := b.Entities[e.Carrying]; e.Carrying != "" && !load.Gone {
			// A delivery in hand (supply_chains.go).
			what := indefinite(load.Name) + " " + load.Name
			label = b.fillPhrase("visible-label-carrying", name+" carrying "+what, map[string]string{"name": name, "thing": what})
			return label, "a", b.fillPhrase("visible-state-carrying", "carrying "+what, map[string]string{"thing": what})
		}
		return name, "a", b.phrase("visible-state-standing", "standing")
	default:
		return e.Name, "*", ""
	}
}
