// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func publicPack() *TownContent {
	c, err := ComposeContent([]Pack{{
		Ref:    PackRef{"grown-up", 1},
		Themes: []string{ThemeCloseCompany},
		Adult:  true,
	}, {
		Ref:    PackRef{"public", 1},
		Themes: []string{ThemeOpenCompany},
		Adult:  true,
	}})
	if err != nil {
		panic(err)
	}
	return c
}

func publicTown(t *testing.T, seed int64) *Town {
	t.Helper()
	return townWith(t, seed, TownVillage, 0, -1, publicPack()).town
}

func aChild(b *Town) string {
	for id, e := range b.Entities {
		if e.Kind == Actor && b.isChild(id) {
			return id
		}
	}
	return ""
}

func aGrownWitness(b *Town, a, z string) string {
	for _, id := range b.closeGrown() {
		if id != a && id != z && id != b.playerID() && !b.isOfficer(id) {
			return id
		}
	}
	return ""
}

func putBy(b *Town, id string, at CellPosition) {
	e := b.Entities[id]
	e.Placement = Placement{Cell: at}
	e.Asleep = false
	b.Entities[id] = e
}

func TestOpenCompanyLetsGrownUpsStayNearby(t *testing.T) {
	for seed := int64(1); seed <= 16; seed++ {
		plain := closeTown(t, seed)
		open := publicTown(t, seed)
		if !hasClosePair(plain) || !hasClosePair(open) {
			continue
		}
		a, z := closePair(t, plain)
		if !plain.closeReady(a, z) {
			t.Fatal("a private pair was refused", seed)
		}
		w := aGrownWitness(plain, a, z)
		if w == "" {
			continue
		}
		putBy(plain, w, plain.Entities[a].Placement.Cell)
		if plain.closeReady(a, z) {
			t.Fatal("without the open pack a grown-up nearby still allowed an evening", seed)
		}
		a, z = closePair(t, open)
		w = aGrownWitness(open, a, z)
		if w == "" {
			continue
		}
		putBy(open, w, open.Entities[a].Placement.Cell)
		if !open.closeReady(a, z) {
			t.Fatal("with the open pack a grown-up nearby refused an evening", seed)
		}
		return
	}
	t.Fatal("no town with a pair and a witness")
}

func TestAChildNearStopsAnEveningEvenIfTheyWereQuiet(t *testing.T) {
	for seed := int64(1); seed <= 16; seed++ {
		b := publicTown(t, seed)
		if !hasClosePair(b) {
			continue
		}
		a, z := closePair(t, b)
		child := aChild(b)
		if child == "" {
			continue
		}
		if !b.closeReady(a, z) {
			t.Fatal("a ready pair was refused", seed)
		}
		b.finishCloseAsk(a, z, true, b.now)
		b.Closes[0].Full = true
		putBy(b, child, b.Entities[a].Placement.Cell)
		if !b.closeChildNear(a, z) {
			t.Fatal("a child on the same square was not near", seed)
		}
		if told := b.closeTold(a, z); told != "" {
			t.Fatal("sex was shown with a child near:", told)
		}
		words := b.publicWatchPair(a, z)
		if b.closeOf(a, z) != nil {
			t.Fatal("the evening went on with a child near", seed)
		}
		if words != "" && (strings.Contains(strings.ToLower(words), "sex") || strings.Contains(strings.ToLower(words), "caught")) {
			t.Fatal("the stop was made weird:", words)
		}
		if b.playerID() == a || b.playerID() == z {
			if !strings.Contains(words, "comfortable") && !strings.Contains(words, "stop") && !strings.Contains(words, "end") {
				t.Fatal("the player was not told they stopped:", words)
			}
		}
		return
	}
	t.Fatal("no town with a pair and a child")
}

func TestAChildNearStopsTheShow(t *testing.T) {
	for seed := int64(1); seed <= 24; seed++ {
		c, err := ComposeContent([]Pack{{
			Ref:    PackRef{"show-pack", 1},
			Themes: []string{ThemeCloseCompany, ThemeStageShow, ThemeOpenCompany},
			Rules: ActivityRules{Activities: map[string]Activity{
				"show": {Label: "the show", Minutes: 8},
			}},
			Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{{ID: "music-hall", Name: "music hall", Job: "host", Opens: 17, Closes: 22}}},
		}})
		if err != nil {
			t.Fatal(err)
		}
		b := townWith(t, seed, TownVillage, 0, -1, c).town
		b.now = 14 * 60
		bz := b.stagePlace()
		child := aChild(b)
		if bz == nil || child == "" {
			continue
		}
		grown := b.closeGrown()
		if len(grown) == 0 {
			continue
		}
		for id, e := range b.Entities {
			if e.Kind == Actor && b.isChild(id) {
				e.Placement.Cell.X += 40
				e.Placement.Cell.Y += 40
				b.Entities[id] = e
			}
		}
		if b.showChildNear() {
			t.Fatal("a child far away still stopped the show", seed)
		}
		putBy(b, child, bz.Entry)
		if !b.showChildNear() {
			t.Fatal("a child on the show floor was not near", seed)
		}
		if !takeStage(t, b, grown[0]) {
			continue
		}
		if b.StageWell {
			t.Fatal("the show went well with a child near", seed)
		}
		if line := b.showWatched(&Town{}, grown[0]); line != "" && !strings.Contains(line, "comfortable") && !strings.Contains(line, "child") && !strings.Contains(line, "near") {
			t.Fatal("watching with a child near:", line)
		}
		return
	}
	t.Fatal("no town with a stage and a child")
}

func TestAWitnessLooksTellsOrCallsByNature(t *testing.T) {
	b := publicTown(t, 42)
	if !hasClosePair(b) {
		t.Fatal("no pair")
	}
	a, z := closePair(t, b)
	w := aGrownWitness(b, a, z)
	if w == "" {
		t.Fatal("no witness")
	}
	set := func(careful, warm, outgoing, curious int) {
		e := b.Entities[w]
		e.Careful, e.Warm, e.Outgoing, e.Curious = careful, warm, outgoing, curious
		b.Entities[w] = e
	}
	set(1, 10, 1, 1)
	if how := b.publicWitness(w, a, z); how != "look" {
		t.Fatal("an easygoing witness did not look away:", how)
	}
	set(1, 1, 10, 10)
	if how := b.publicWitness(w, a, z); how != "tell" {
		t.Fatal("an outgoing witness did not tell:", how)
	}
	set(10, 1, 1, 1)
	if how := b.publicWitness(w, a, z); how != "call" {
		t.Fatal("a careful witness did not call the law:", how)
	}
}

func TestOpenCompanyFinesThenCommunityService(t *testing.T) {
	b := publicTown(t, 42)
	id := b.closeGrown()[0]
	e := b.Entities[id]
	e.Money = b.coins(200)
	b.Entities[id] = e
	before := b.moneyTotal()
	b.publicJudge(id)
	if b.Entities[id].PublicOffences != 1 || b.Entities[id].ServiceUntil != 0 {
		t.Fatal("a first offence was not a fine alone", b.Entities[id].PublicOffences, b.Entities[id].ServiceUntil)
	}
	first := e.Money - b.Entities[id].Money
	if first != b.coins(int64(b.number(publicSmallFine))) {
		t.Fatal("the first fine was not the small one", first)
	}
	b.publicJudge(id)
	second := b.Entities[id]
	if second.PublicOffences != 2 {
		t.Fatal("a later offence was not counted")
	}
	b.publicJudge(id)
	b.publicJudge(id)
	last := b.Entities[id]
	if last.PublicOffences != 4 || last.ServiceUntil <= b.now {
		t.Fatal("after several there was no community service", last.PublicOffences, last.ServiceUntil)
	}
	if b.moneyTotal() != before {
		t.Fatal("a fine lost money from the town", before, b.moneyTotal())
	}
}

func TestAfterHoursTheNightDeskOrTheBeatTakesTheCall(t *testing.T) {
	b := publicTown(t, 42)
	if b.Law == nil || b.station() == nil {
		t.Fatal("no law")
	}
	b.now = 14 * 60 // 19:00
	if !b.publicNight() {
		t.Fatal("19:00 was not after hours")
	}
	bz := b.station()
	for _, id := range staffOf(bz) {
		e := b.Entities[id]
		e.Placement.Cell.X += 40
		e.Asleep = false
		b.Entities[id] = e
	}
	desk := b.publicLawTakes()
	if desk == "" {
		t.Fatal("after hours nobody could take the call")
	}
	if desk != bz.Worker && !slices.Contains(bz.Helpers, desk) {
		t.Fatal("the call was taken by someone who is not the law", desk)
	}
	plain := closeTown(t, 42)
	plain.now = 14 * 60
	if plain.publicCompany() {
		t.Fatal("the close pack opened open company")
	}
	if plain.Law != nil && plain.station() != nil {
		for _, id := range staffOf(plain.station()) {
			e := plain.Entities[id]
			e.Placement.Cell.X += 40
			plain.Entities[id] = e
		}
		if plain.publicLawTakes() != "" {
			t.Fatal("without the open pack the night call was taken")
		}
	}
}

func TestTheBaseTownHasNoOpenCompany(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.publicCompany() {
		t.Fatal("the base town opened open company")
	}
}
