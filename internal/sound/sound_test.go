// SPDX-License-Identifier: GPL-3.0-or-later
package sound

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"
)

// What they're like to listen to is for a person to say. This is what a person
// shouldn't have to check.
func TestEverySound(t *testing.T) {
	began := time.Now()
	for i := range Kinds {
		k := &Kinds[i]
		one := k.WAV(42)
		if k.Name == "" || k.Words == "" || Named(k.ID) != k {
			t.Error(k.ID)
		}
		if !bytes.Equal(one, k.WAV(42)) {
			t.Error(k.ID, "came out different")
		}
		if bytes.Equal(one, k.WAV(7)) {
			t.Error(k.ID, "is the same in every town")
		}
		most, power, n := 0.0, 0.0, 0.0
		at := func(i int) float64 { return float64(int16(binary.LittleEndian.Uint16(one[44+2*i:]))) / math.MaxInt16 }
		all := (len(one) - 44) / 2
		for i := range all {
			v := at(i)
			most, power, n = max(most, math.Abs(v)), power+v*v, n+1
		}
		if math.IsNaN(power) || math.Abs(most-k.Loud) > .01 || math.Sqrt(power/n) < .004 {
			t.Error(k.ID, "loudness", most, math.Sqrt(power/n))
		}
		if seam := math.Abs(at(0) - at(all-1)); seam > .35*k.Loud {
			t.Error(k.ID, "clicks where it joins", seam)
		}
		t.Logf("%-12s %4.1f seconds, about %.3f loud", k.ID, n/Rate, math.Sqrt(power/n))
	}
	t.Log("made three of each in", time.Since(began))
}
