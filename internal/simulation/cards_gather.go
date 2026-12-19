// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Townsfolk get up a game on their own (hobbies and play). Anyone free, near
// a table the town already has, may ask three people they know. Each answers
// by the same mood as when the player offers. A short game is one hand; a
// long one runs to ten. Then they go back to what they were doing.
//
// The player may watch, and hears a line when it starts, one moment, and who
// won. They never see a hand. If only three can be found, they may be asked
// to sit in. Talk at the table is ordinary friendly talk, so it warms a
// friendship the same way any other chat does.

func (b *Town) euchreTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if b.inTownEuchre(id) {
		if step := b.townEuchreStep(id, tick); step.kind != "" {
			return step
		}
		return spatialEffect{}
	}
	if planned.kind != "" || b.Euchre != nil {
		return planned
	}
	return b.maybeGatherEuchre(id, tick)
}

func (b *Town) inTownEuchre(id string) bool {
	return b.Euchre != nil && b.Euchre.TownGame && b.Euchre.seatOf(id) >= 0
}

func (b *Town) maybeGatherEuchre(id string, tick int64) spatialEffect {
	if !b.isTownsfolk(id) || !b.euchreFree(id, tick) {
		return spatialEffect{}
	}
	if !b.chance("euchre/gather/"+id, uint64(tick), uint64(1000), int64(b.euchreGatherChance(id))) {
		return spatialEffect{}
	}
	effect, _ := b.gatherEuchre(id, tick)
	return effect
}

// euchreGatherChance is how many minutes in a thousand this person tries to
// get a game up. Outgoing and curious people try more often. An introvert,
// or someone set in their ways, tries less, and still sometimes.
func (b *Town) euchreGatherChance(id string) int {
	chance := 8 + int(seededSample(b.Seed, "euchre/often/"+id, 0)%17) // 8 to 24.
	out := b.Entities[id].Outgoing
	switch {
	case out >= outgoingLevel:
		chance += chance / 2
	case out > 0 && out <= introvertedLevel:
		chance /= 2
	}
	switch {
	case b.curious(id):
		chance += chance / 2
	case b.setInWays(id):
		chance /= 2
	}
	if chance < 1 {
		chance = 1
	}
	return chance
}

// euchreOneHand is whether this sitting is a single hand. A careful person
// usually stops after one; an easygoing person usually plays the game out.
// Either can still do the other.
func (b *Town) euchreOneHand(id string, tick int64) bool {
	draw := seededSample(b.Seed, "euchre/length/"+id, uint64(tick)) % 4
	switch {
	case b.careful(id):
		return draw != 0
	case b.easygoing(id):
		return draw == 0
	default:
		return draw%2 == 0
	}
}

func (b *Town) euchreFree(id string, tick int64) bool {
	e := b.Entities[id]
	if e.Kind != Actor || !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(id, tick) || b.onShift(id) {
		return false
	}
	return true
}

// gatherEuchre asks the people near the table. The string is a refusal, when
// someone says no and the game does not start. A started game has no refusal.
func (b *Town) gatherEuchre(id string, tick int64) (spatialEffect, string) {
	at, place, ok := b.cardTable(id)
	if !ok || !b.euchreFree(id, tick) {
		return spatialEffect{}, ""
	}
	var company []string
	for _, other := range b.euchreCompany(id, at) {
		if !b.isTownsfolk(other) || !b.euchreFree(other, tick) || !b.knowsForTalk(id, other) {
			continue
		}
		company = append(company, other)
	}
	company = b.euchreAskOrder(id, company, tick)
	var yes []string
	refused := ""
	for _, other := range company {
		if len(yes) == 3 {
			break
		}
		known := true
		for _, have := range yes {
			if !b.knowsForTalk(other, have) {
				known = false
				break
			}
		}
		if !known {
			continue
		}
		if !b.acceptsEuchre(other) {
			if refused == "" {
				refused = b.phrase("euchre-no", "Not just now.")
			}
			continue
		}
		yes = append(yes, other)
	}
	if len(yes) >= 3 {
		return b.startTownEuchre(id, place, at, yes[:3], tick), ""
	}
	pid := url.PathEscape(b.WorldID) + "/player"
	player := b.Entities[pid]
	near := player.Kind == Actor && (player.Placement.Cell == at || inReach(player.Placement.Cell, at))
	if len(yes) == 2 && near && b.euchreFree(pid, tick) && b.knowsForTalk(id, pid) {
		return b.askForFourth(id, place, at, yes, pid, tick), ""
	}
	return spatialEffect{}, refused
}

func (b *Town) euchreAskOrder(id string, ids []string, tick int64) []string {
	out := append([]string(nil), ids...)
	slices.SortStableFunc(out, func(a, c string) int {
		da := seededSample(b.Seed, "euchre/ask/"+id+"/"+a, uint64(tick))
		dc := seededSample(b.Seed, "euchre/ask/"+id+"/"+c, uint64(tick))
		if da < dc {
			return -1
		}
		if da > dc {
			return 1
		}
		return strings.Compare(a, c)
	})
	return out
}

func (b *Town) startTownEuchre(id, place string, at CellPosition, yes []string, tick int64) spatialEffect {
	g := &EuchreTable{Place: place, Cell: at, TownGame: true, OneHand: b.euchreOneHand(id, tick), Dealer: 0, Maker: -1}
	seats := append([]string{id}, yes...)
	for i, seat := range seats {
		g.Seats[i] = seat
		g.WasSeated[i] = b.Entities[seat].Seated
	}
	g.deal(b.Seed)
	effect := b.cardEffect(id, "", g, yes[0], id, b.phrase("euchre-yes", "Yes, deal me in."))
	effect.payload.Body = b.watchLine(g, "", "", true)
	return effect
}

func (b *Town) askForFourth(id, place string, at CellPosition, yes []string, player string, tick int64) spatialEffect {
	wait := int64(2 + seededSample(b.Seed, "euchre/fourth/"+id, uint64(tick))%4) // Two to five minutes.
	g := &EuchreTable{
		Place: place, Cell: at, TownGame: true, OneHand: b.euchreOneHand(id, tick),
		Dealer: 0, Maker: -1, Phase: "ask", Asked: player, AskUntil: tick + wait,
	}
	seats := append([]string{id}, yes...)
	for i, seat := range seats {
		g.Seats[i] = seat
		g.WasSeated[i] = b.Entities[seat].Seated
	}
	line := b.phrase("euchre-fourth", "We need a fourth. Will you play?")
	effect := b.cardEffect(id, "", g, id, player, line)
	effect.payload.Body = line
	return effect
}

func (b *Town) answerFourth(id, body string) (spatialEffect, *actionFailure) {
	g := b.Euchre
	if g == nil || g.Phase != "ask" || g.Asked != id {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-euchre", "There is no table free for cards.")}
	}
	here := b.Entities[id].Placement.Cell
	if here != g.Cell && !inReach(here, g.Cell) {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-euchre", "There is no table free for cards.")}
	}
	if body == "no" || body == "n" || strings.HasPrefix(body, "no ") || strings.Contains(body, "not") {
		left := g.clone()
		left.Phase = "left"
		return b.cardEffect(id, b.phrase("euchre-no", "Not just now."), left, "", "", ""), nil
	}
	if body != "" && body != "yes" && body != "y" && body != "euchre" && body != "cards" {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("euchre-fourth", "We need a fourth. Will you play?")}
	}
	joined := g.clone()
	seated := false
	for i := range joined.Seats {
		if joined.Seats[i] == "" {
			joined.Seats[i] = id
			joined.WasSeated[i] = b.Entities[id].Seated
			seated = true
			break
		}
	}
	if !seated {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-euchre", "There is no table free for cards.")}
	}
	joined.Asked = ""
	joined.AskUntil = 0
	joined.deal(b.Seed)
	run := &euchreRun{b: b, g: joined, viewer: id}
	run.dealt()
	run.playOut(id)
	run.remark()
	return b.finishRun(id, run), nil
}

func (b *Town) townEuchreStep(id string, tick int64) spatialEffect {
	if b.gamePaused(id, tick) {
		return spatialEffect{}
	}
	g := b.Euchre
	if g.Phase == "ask" {
		if id == g.Seats[0] && g.AskUntil > 0 && tick > g.AskUntil {
			left := g.clone()
			left.Phase = "left"
			return b.cardEffect(id, "", left, "", "", "")
		}
		return spatialEffect{}
	}
	seat := g.seatOf(id)
	if seat < 0 || g.Seats[g.Turn] != id || g.sittingOut(seat) {
		return spatialEffect{}
	}
	run := &euchreRun{b: b, g: g.clone(), viewer: id}
	run.playOut(url.PathEscape(b.WorldID) + "/player")
	run.remark()
	if strings.Contains(run.speech, "riffle") {
		run.speaker, run.spokenTo, run.speech = "", "", ""
	}
	if run.speaker != "" {
		next := run.g.nextActive(run.g.seatOf(run.speaker))
		if run.g.Seats[next] != "" && run.g.Seats[next] != run.speaker {
			run.spokenTo = run.g.Seats[next]
		}
	} else {
		run.speaker, run.spokenTo, run.speech = b.tableAside(run.g, id)
	}
	run.g.Noted = g.Noted
	body := b.watchLine(run.g, run.speaker, run.speech, false)
	effect := b.cardEffect(id, "", run.g, run.speaker, run.spokenTo, run.speech)
	effect.payload.Body = body
	return effect
}

func (b *Town) tableAside(g *EuchreTable, id string) (string, string, string) {
	var others []string
	for _, seat := range g.Seats {
		if seat != "" && seat != id {
			others = append(others, seat)
		}
	}
	if len(others) == 0 {
		return "", "", ""
	}
	to := others[int(seededSample(b.Seed, "euchre/aside/"+id, uint64(max(b.now, 1))+uint64(len(g.Played)))%uint64(len(others)))]
	words := b.phrase("euchre-trick", "Nice trick.")
	if len(g.Laid) < 4 && g.Tricks[0] == 0 && g.Tricks[1] == 0 {
		words = b.phrase("euchre-yes", "Yes, deal me in.")
	}
	return id, to, words
}

func (b *Town) watchLine(g *EuchreTable, speaker, speech string, started bool) string {
	if started {
		return b.fillPhrase("euchre-sit", "{names} sit down to euchre.", map[string]string{"names": b.cardNames(g.Seats[:])})
	}
	if g.Phase == "over" {
		return b.euchreResult(g)
	}
	if g.Noted {
		return ""
	}
	if g.Alone && g.Maker >= 0 && g.Maker < 4 && g.Phase == "play" {
		g.Noted = true
		name := capitalized(b.theName(g.Seats[g.Maker]))
		return b.fillPhrase("euchre-alone-out", name+" goes alone.", map[string]string{"name": name})
	}
	if speech == "" || speaker == "" {
		return ""
	}
	g.Noted = true
	name := capitalized(b.theName(speaker))
	return b.fillPhrase("euchre-says", name+" says, “"+speech+"”", map[string]string{"name": name, "line": speech})
}

func (b *Town) euchreResult(g *EuchreTable) string {
	side := 0
	if g.Score[1] > g.Score[0] {
		side = 1
	}
	names := b.cardNames([]string{g.Seats[side], g.Seats[side+2]})
	if g.OneHand || (g.Score[0] < 10 && g.Score[1] < 10) {
		return b.fillPhrase("euchre-hand", names+" take the hand.", map[string]string{"names": names})
	}
	score, other := strconv.Itoa(g.Score[side]), strconv.Itoa(g.Score[1-side])
	return b.fillPhrase("euchre-win", names+" win, "+score+" to "+other+".", map[string]string{
		"names": names, "score": score, "other": other,
	})
}

func (b *Town) cardNames(ids []string) string {
	var names []string
	for _, id := range ids {
		if id != "" {
			names = append(names, b.theName(id))
		}
	}
	switch len(names) {
	case 0:
		return "they"
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
}

// euchreHeard is the short line a person watching can catch. A seat at the
// table already has the board. Anyone else needs to be in sight or in earshot,
// and never hears a card that is still in a hand.
func (b *Town) euchreHeard(viewer string, e Event) string {
	g := e.Payload.Euchre
	if e.Payload.Body == "" || g == nil || !g.TownGame || g.seatOf(viewer) >= 0 {
		return ""
	}
	here := b.Entities[viewer].Placement.Cell
	if here != g.Cell && !inReach(here, g.Cell) && !b.soundReaches(g.Cell, here, smallTalkReach) {
		return ""
	}
	return e.Payload.Body
}
