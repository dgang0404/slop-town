// SPDX-License-Identifier: GPL-3.0-or-later
package music

import (
	"bytes"
	"reflect"
	"testing"
)

// A piece in parts is played by as many as there are: each part on its player's
// instrument, one nobody has left out, and who plays what goes in an address.
func TestPlayingTogether(t *testing.T) {
	t.Parallel()
	n := 0
	var duet *Piece
	for i := range Pieces {
		p := &Pieces[i]
		if ways := p.Together(); ways != nil {
			if n++; len(p.Parts) == 2 && len(ways[0]) > 0 && len(ways[1]) > 0 && duet == nil {
				duet = p
			}
			if len(p.Alone()) > 0 {
				t.Error(p.ID, "is for one and for several")
			}
		}
	}
	if n < 150 || duet == nil {
		t.Fatal(n, "pieces to play together")
	}
	ways := duet.Together()
	both := []Hand{{0, ways[0][0], 0, 1}, {1, ways[1][0], 30, 2}}
	if back, err := Handed(Hands(both)); err != nil || !reflect.DeepEqual(back, both) {
		t.Fatal(back, err)
	}
	if _, err := Handed("0.violin"); err == nil {
		t.Fatal("half a player")
	}
	whole, err := duet.PlayedTogether(both)
	if err != nil {
		t.Fatal(err)
	}
	thin, err := duet.PlayedTogether(both[:1])
	if err != nil || bytes.Equal(whole, thin) || len(thin) != len(whole) {
		t.Fatal(err, len(whole), len(thin))
	}
	if _, err := duet.PlayedTogether([]Hand{{9, "violin", 0, 0}}); err == nil {
		t.Fatal("a part there isn't")
	}
	t.Log(n, "pieces;", duet.Title, ways)
}
