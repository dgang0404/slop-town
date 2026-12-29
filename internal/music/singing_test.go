// SPDX-License-Identifier: GPL-3.0-or-later
package music

import "testing"

// Every piece can be sung: one note at a time, where a voice can reach, as long as the
// piece is, and none of it silent.
func TestEveryPieceCanBeSung(t *testing.T) {
	t.Parallel()
	for i := range Pieces {
		p := &Pieces[i]
		notes, _, long, err := p.Notes()
		if err != nil {
			t.Fatal(err)
		}
		for seed := range uint64(5) {
			sung := tune(notes, Hand{Seed: seed}, 0)
			if len(sung) == 0 {
				t.Error(p.ID, "has no tune")
				break
			}
			for j, n := range sung {
				if n.Pitch < middleOf(seed)-14 || n.Pitch > middleOf(seed)+14 || n.At > long || j > 0 && n.At < sung[j-1].At+sung[j-1].Long {
					t.Fatal(p.ID, seed, j, n, "after", sung[max(0, j-1)])
				}
			}
		}
	}
	p := &Pieces[0]
	for _, seed := range []uint64{100, 199} {
		if wav, err := p.Played(Sung, 20, seed); err != nil || len(wav) < 1000 {
			t.Error(len(wav), err)
		}
	}
	if len(p.Parts) == 1 {
		if wav, err := p.PlayedTogether([]Hand{{On: "piano"}, {Part: -1, On: Sung, Seed: 7}}); err != nil || len(wav) < 1000 {
			t.Error(len(wav), err)
		}
	}
}
