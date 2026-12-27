// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestAFairStart(t *testing.T) {
	t.Parallel()
	skills := func(strong, weak int) *Self {
		s := &Self{Nature: map[string]string{"warm": SelfHigh}} // A trait is never counted.
		for i, name := range SelfAbilities() {
			switch {
			case i < strong:
				s.Nature[name] = SelfHigh
			case i < strong+weak:
				s.Nature[name] = SelfLow
			}
		}
		return s
	}
	for _, tc := range []struct {
		self *Self
		fair map[string]bool
	}{
		{nil, map[string]bool{Easy: true, Hard: true}},
		{skills(0, 7), map[string]bool{Easy: true, Hard: true}},
		{skills(3, 3), map[string]bool{Easy: true, Hard: true}},
		{skills(1, 0), map[string]bool{Easy: false, "": false, Hard: false}},
		{skills(4, 3), map[string]bool{Easy: false, Hard: false}},
		{&Self{Purse: SelfHigh, Home: houseHome, Known: KnownByAll}, map[string]bool{Easy: true, "": true, Medium: true, Hard: false, kindaPrefix + Hard: false, SuperHard: false}},
		{&Self{Purse: SelfHigh, Home: apartmentHome, Known: KnownAtWork}, map[string]bool{Hard: true, SuperHard: true}},
		{&Self{Home: houseHome, Known: KnownByAll}, map[string]bool{Hard: false}},
	} {
		for level, fair := range tc.fair {
			if err := tc.self.Fair(level); (err == nil) != fair {
				t.Error(tc.self, level, err)
			}
		}
	}
}
