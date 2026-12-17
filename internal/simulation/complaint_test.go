// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func complaintsIn(c *Coordinator) []Event {
	var out []Event
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Complaint {
			out = append(out, e)
		}
	}
	return out
}

func irritate(c *Coordinator, id string, level int) {
	e := c.town.Entities[id]
	e.Irritated, e.IrritatedFade = level, 6*60
	c.town.Entities[id] = e
}

func choiceWith(choices []DialogueChoice, intent, to string) *DialogueChoice {
	for i := range choices {
		if choices[i].Line.Intent == intent && (to == "" || choices[i].Line.To == to) {
			return &choices[i]
		}
	}
	return nil
}

// Complaining wears on a listener more the more of it they have heard lately,
// and more if they are irritated already. It fades on town time.
func TestComplainingWearsOnTheListener(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	b := fullFeelingsTown(t, 42).town
	count := func() (n int) {
		for tick := int64(1); tick <= 400; tick++ {
			if b.wearsOn(guest, tick) {
				n++
			}
		}
		return n
	}
	fresh := count()
	g := b.Entities[guest]
	g.HeardComplaints, g.HeardComplaintsFade = 2, 6*60
	b.Entities[guest] = g
	heard := count()
	g.Irritated, g.IrritatedFade = 1, 6*60
	b.Entities[guest] = g
	cross := count()
	t.Log(fresh, heard, cross)
	if fresh == 0 || fresh >= heard || heard >= cross || cross != 400 {
		t.Fatal(fresh, heard, cross)
	}
	fade(&g.HeardComplaints, &g.HeardComplaintsFade, b.irritatedStep())
	if g.HeardComplaints != 2 || g.HeardComplaintsFade != 6*60-1 {
		t.Fatal(g.HeardComplaints, g.HeardComplaintsFade)
	}
	for _, bad := range []SpatialEntity{
		{Kind: Actor, HeardComplaints: 1},
		{Kind: Actor, HeardComplaints: 4, HeardComplaintsFade: 1},
		{Kind: Item, HeardComplaints: 1, HeardComplaintsFade: 1},
	} {
		if b.validHeardComplaints(bad) {
			t.Fatal(bad)
		}
	}
}
