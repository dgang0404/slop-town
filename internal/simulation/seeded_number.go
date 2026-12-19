// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// seededNumber is a tuning number: a least and a most, never one fixed value
// (docs/plans/full-town-cleanup.md, step 5). Where in the range it falls
// comes from the town's seed, and stays the same for the whole story.
type seededNumber struct {
	name        string // Its own stream, so one number's draw never moves another's.
	least, most int
}

// number is the town's own draw of a tuning number.
func (b *Town) number(n seededNumber) int { return b.rangeFor("number/"+n.name, n.least, n.most) }

// numberOf is one person's, place's or thing's own draw of it.
func (b *Town) numberOf(id string, n seededNumber) int {
	return b.rangeFor("number/"+n.name+"/"+id, n.least, n.most)
}

// minutes and minutesOf are the same draws, for numbers of minutes or days.
func (b *Town) minutes(n seededNumber) int64 { return int64(b.number(n)) }

func (b *Town) minutesOf(id string, n seededNumber) int64 { return int64(b.numberOf(id, n)) }
