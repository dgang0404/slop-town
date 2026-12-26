// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// A hike walks out along the trail to its end, tiring the hiker as they go;
// mud, snow and frost tire them sooner; worn out, they stop short and say
// so; and the trail's weather is told along the way (hiking.go).
func TestHiking(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.Trail == nil {
		t.Fatal("no trail")
	}
	e := b.Entities[player]
	e.Asleep, e.Fatigue = false, 0
	b.Entities[player] = e
	if !b.hikeOffered(player) {
		t.Fatal("a hike not offered at home")
	}
	var last Result
	for i := 0; ; i++ {
		last = c.Submit(player, spatialProposal(c, fmt.Sprint("hike-", i), ActionHike, ActionArgs{}))
		if last.Status != "accepted" || !last.ContinueWalk {
			break
		}
		if i > 400 {
			t.Fatal("the hike never ended")
		}
	}
	b = c.town
	end := b.Entities[player]
	if end.Placement.Cell != b.Trail.far() || end.Fatigue == 0 || b.hikeOffered(player) {
		t.Fatal("the hike didn't end at the trail's end, tired:", last.Message, end.Placement.Cell, end.Fatigue)
	}
	if r := c.Submit(player, spatialProposal(c, "hike-again", ActionHike, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("hiked on from the end")
	}

	// Worn out short of the end.
	moveTo(b, player, Placement{Cell: b.Trail.mouth()})
	e = b.Entities[player]
	e.Fatigue, e.Strides = fatigueLimit-1, 11
	b.Entities[player] = e
	for i := 0; ; i++ {
		last = c.Submit(player, spatialProposal(c, fmt.Sprint("spent-", i), ActionHike, ActionArgs{}))
		if last.Status != "accepted" || !last.ContinueWalk || i > 400 {
			break
		}
	}
	if at := c.town.Entities[player].Placement.Cell; at == c.town.Trail.far() || last.Message == "" || c.town.hikeOffered(player) {
		t.Fatal("a worn-out hiker went on, or wasn't told:", last.Message, at)
	}
	if r := c.Submit(player, spatialProposal(c, "spent-again", ActionHike, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("hiked on worn out")
	}

	// Heavy going: a rainy, snowy or frosty hour costs more than a dry one.
	b = c.town
	var wet, dry int64 = -1, -1
	for tick := int64(0); tick < 60*24*120 && (wet < 0 || dry < 0); tick += 60 {
		switch b.weatherAt(tick) {
		case "rain", "snow", "frost":
			if wet < 0 {
				wet = tick
			}
		case "clear":
			if dry < 0 {
				dry = tick
			}
		}
	}
	if wet < 0 || dry < 0 || !b.heavyGoing(wet) || b.heavyGoing(dry) {
		t.Fatal("no wet and dry hours found", wet, dry)
	}
	strides := func(tick int64) int {
		saved := b.now
		defer func() { b.now = saved }()
		b.now = tick
		e := b.Entities[player]
		e.Fatigue, e.Strides, e.Placement.Cell, e.Seated = 0, 0, b.Trail.mouth(), false
		for range 8 {
			effect, fail := b.move(player, e, b.Trail.Way)
			if fail != nil {
				t.Fatal(fail.message)
			}
			e = effect.entity
		}
		return e.Fatigue*b.stridesPerLevel() + e.Strides
	}
	if strides(wet) <= strides(dry) {
		t.Fatal("heavy going costs no more:", strides(wet), strides(dry))
	}
	if line := b.trailWeather(b.Trail.square(3), wet); line == "" {
		t.Fatal("no weather on the trail")
	}
	if line := b.trailWeather(b.Homes[0].Outside, wet); line != "" {
		t.Fatal("the trail's weather on the street:", line)
	}
}
