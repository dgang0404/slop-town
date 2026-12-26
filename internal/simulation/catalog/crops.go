// SPDX-License-Identifier: GPL-3.0-or-later
package catalog

// Crop is a real crop a town's farms, orchards and plots may grow
// (docs/plans/growing.md).
type Crop struct {
	ID, Kind, Name string
	Yield          string   // What a harvest comes as: a sack of wheat.
	Climates       string   // The climates it grows in, space-separated.
	Sown           string   // The season it's sown or planted in.
	Harvest        string   // The seasons it's picked in, space-separated.
	Keeps          int      // Days it keeps once picked.
	GoesTo         string   // mill, press or greengrocer.
	Rarity         int      // 1 common where it suits, 2 less often grown, 3 a speciality.
	Varieties      []string `json:",omitempty"` // Named ones, for the seed to pick from.
}
