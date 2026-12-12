// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var discoveryBearings = []string{
	"north", "northeast", "east", "southeast", "south", "southwest", "west", "northwest",
}

func defaultDiscoveryLabels(name string) []string {
	return []string{name, "closed " + name, "open " + name, name + " sitting", name + " crouching",
		"dry " + name, "damp " + name, name + newLeavesLabel, name + clippedStemsLabel, name + " lying still", name + ", laid out"}
}

func (b *Town) discoveryLabelCandidates(name string) []string {
	if !b.sized() {
		return defaultDiscoveryLabels(name)
	}
	open := b.fillPhrase("visible-label-open", "open "+name, map[string]string{"name": name})
	closed := b.fillPhrase("visible-label-closed", "closed "+name, map[string]string{"name": name})
	sitting := b.fillPhrase("visible-label-sitting", name+" sitting", map[string]string{"name": name})
	crouching := b.fillPhrase("visible-label-crouching", name+" crouching", map[string]string{"name": name})
	lying := b.fillPhrase("visible-label-lying-still", name+" lying still", map[string]string{"name": name})
	laidOut := b.fillPhrase("visible-label-laid-out", name+", laid out", map[string]string{"name": name}) // laying_out.go
	dry, _, _ := b.plantConditionAppearance(soilDry, name)
	damp, _, _ := b.plantConditionAppearance(soilDamp, name)
	leaves, _, _ := b.plantConditionAppearance(newLeaves, name)
	clipped, _, _ := b.plantConditionAppearance(clippedStems, name)
	return []string{name, closed, open, sitting, crouching, dry, damp, leaves, clipped, lying, laidOut}
}

type discoveryLocationParse struct {
	here            string
	bearingPhrases  map[string]string
	containerPrefix string
	legacyBearings  map[string]string
}

func (b *Town) discoveryLocationParse() discoveryLocationParse {
	here := b.phrase("visible-location-here", "here")
	phrases := map[string]string{}
	legacy := map[string]string{}
	for _, bearing := range discoveryBearings {
		phrase := b.fillPhrase("visible-location-to", "to the "+bearing, map[string]string{"bearing": bearing})
		phrases[phrase] = bearing
		legacy["to the "+bearing] = bearing
	}
	return discoveryLocationParse{
		here:            here,
		bearingPhrases:  phrases,
		containerPrefix: "in the ",
		legacyBearings:  legacy,
	}
}

func (p discoveryLocationParse) locate(where string) (location DiscoveryLocation, bearing, container string) {
	if where == p.here || where == "here" {
		return LocationHere, "", ""
	}
	if b, ok := p.bearingPhrases[where]; ok {
		return LocationBearing, b, ""
	}
	if b, ok := p.legacyBearings[where]; ok {
		return LocationBearing, b, ""
	}
	if holder, ok := strings.CutPrefix(where, p.containerPrefix); ok && holder != "" {
		return LocationContainer, "", holder
	}
	return LocationUnspecified, "", ""
}

func (b *Town) validCheckInCondition(c workCondition) bool {
	if c == "" {
		return false
	}
	switch c {
	case doingFine, needsSeat, resting, relieved, shaken:
		if !b.sized() {
			_, ok := checkInRemembered[c]
			return ok
		}
		return true
	default:
		return false
	}
}

func (b *Town) locatedDiscovery(target ObservedTarget, text string, place PerceptionKind) Discovery {
	labels := b.discoveryLabelCandidates(target.Name)
	carry := b.sceneCarryLine(target.Name)
	if text == carry || text == "You carry the "+target.Name+"." {
		return Discovery{Target: target, Label: target.Name, Location: LocationInventory, Text: text}
	}
	parse := b.discoveryLocationParse()
	landmark := b.landmarkPhrase(place)
	if other := b.othersRoom(place); other != "" && !strings.Contains(text, landmark) && strings.Contains(text, other) {
		landmark = other // A room in someone else's home (meals.go).
	}
	return locatedDiscoveryFromLabels(target, text, landmark, labels, parse)
}

func locatedDiscovery(target ObservedTarget, text string, place PerceptionKind) Discovery {
	if text == "You carry the "+target.Name+"." {
		return Discovery{Target: target, Label: target.Name, Location: LocationInventory, Text: text}
	}
	return locatedDiscoveryFromLabels(target, text, place.landmarkFallback(), defaultDiscoveryLabels(target.Name), discoveryLocationParse{
		here:            "here",
		containerPrefix: "in the ",
		legacyBearings: map[string]string{
			"to the north": "north", "to the northeast": "northeast", "to the east": "east", "to the southeast": "southeast",
			"to the south": "south", "to the southwest": "southwest", "to the west": "west", "to the northwest": "northwest",
		},
	})
}

func locatedDiscoveryFromLabels(target ObservedTarget, text string, landmarkText string, labels []string, parse discoveryLocationParse) Discovery {
	d := Discovery{Target: target, Label: target.Name, Location: LocationUnspecified, Text: text}
	line, ok := strings.CutPrefix(text, "You see the ")
	if !ok {
		for _, a := range []string{"You see a ", "You see an "} { // A first sight (first_sight.go).
			if line, ok = strings.CutPrefix(text, a); ok {
				d.First = true
				break
			}
		}
	}
	if !ok {
		return d
	}
	line, ok = strings.CutSuffix(line, ".")
	if !ok {
		return d
	}
	for _, label := range labels {
		where, ok := strings.CutPrefix(line, label+" ")
		if !ok {
			continue
		}
		if landmarkText != "" {
			if where == landmarkText {
				d.Location, d.Label, d.Landmark = LocationLandmark, label, landmarkText
				break
			}
			if holder, found := strings.CutSuffix(where, " "+landmarkText); found {
				where, d.Landmark = holder, landmarkText
			}
		}
		location, bearing, container := parse.locate(where)
		if location == LocationUnspecified {
			continue
		}
		d.Location, d.Bearing, d.Container = location, bearing, container
		d.Label = label
		break
	}
	return d
}
