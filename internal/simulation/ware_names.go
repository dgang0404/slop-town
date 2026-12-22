// SPDX-License-Identifier: GPL-3.0-or-later

package simulation

// Some wares are each a little different: one bug jar is an old biscuit tin,
// another a battered matchbox (owner, 22 December 2026). Its name is drawn
// when it's made (ware-bug-jar); Ware keeps the name the shops, prices and
// bug catching know it by, and a command finds it by either name
// (MatchingTargets): "buy bug jar" or "take matchbox".
func (e SpatialEntity) wareName() string {
	if e.Ware != "" {
		return e.Ware
	}
	return e.Name
}

// wareNames are the wares whose names are drawn, by their pattern.
var wareNames = map[string]string{"bug jar": "ware-bug-jar"}

func (b *Town) nameWare(id string) {
	e := b.Entities[id]
	pattern, ok := wareNames[e.Name]
	if !ok {
		return
	}
	if name := b.lineAt(pattern, e.Name, nil, wordMoment{stable: true, key: id}); name != "" && name != e.Name {
		e.Ware, e.Name = e.Name, name
		b.Entities[id] = e
	}
}
