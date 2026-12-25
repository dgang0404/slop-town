// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A ward round: hospital staff on shift go from bed to bed every hour or
// two. A neat round leaves every patient a little better looked after;
// a muddled one changes nothing. It's a check for townsfolk and player
// alike, and the player can play it as carrying's game, "the round"
// (job_games.go): "care round game", then "care 1" and so on for each bed.

// roundTask is a ward round's game, kept in the walker's choice.
const roundTask = "round"

// roundDue says whether someone can do a ward round now.
func (b *Town) roundDue(id string) bool {
	z := b.publicPlace("hospital")
	e := b.Entities[id]
	if z == nil || e.Placement.Cell.FloorID != z.FloorID || !b.freeForService(id) || b.serviceShift(id) != z && b.wardCover(z) != id {
		return false
	}
	if b.WardRound != 0 && b.now-b.WardRound < b.minutes(seededNumber{"ward round gap", 90, 150}) {
		return false
	}
	return len(b.roundPatients()) >= 2
}

// roundPatients are those on the ward now.
func (b *Town) roundPatients() []string {
	z := b.publicPlace("hospital")
	var out []string
	for _, p := range b.Ward {
		if x := b.Entities[p]; z != nil && !x.Dead && x.Placement.Cell.FloorID == z.FloorID {
			out = append(out, p)
		}
	}
	return out
}

// roundOptions are the round's choices: start it, or the beds while it goes on.
func (b *Town) roundOptions(id string) []string {
	q := b.Entities[id].Choice
	if q.Game != nil && q.Task == roundTask {
		var out []string
		for i := 0; i < q.Game.Spots; i++ {
			if !slices.Contains(q.Game.Places, i) {
				out = append(out, strconv.Itoa(i+1))
			}
		}
		if q.Game.Prev != nil {
			out = append(out, "undo")
		}
		return append(out, "round")
	}
	if !b.roundDue(id) {
		return nil
	}
	return []string{"round", "round game"}
}

// roundAction does the round, or a move of its game.
func (b *Town) roundAction(id, cmd string) (spatialEffect, bool) {
	cmd = strings.ToLower(cmd)
	opts := b.roundOptions(id)
	if !slices.Contains(opts, cmd) {
		return spatialEffect{}, false
	}
	e := b.Entities[id]
	if cmd == "round" {
		e.Choice = TaskChoice{} // Back to the roll, if a game was going.
		return b.roundDone(id, e, 0, ""), true
	}
	mode := cmd
	if cmd == "round game" {
		mode = "game"
	}
	duty := catalog.Duty{Action: roundTask, Kind: "carrying"}
	words := catalog.TaskWords{Verb: "do", Thing: b.phrase("round-thing", "the ward")}
	die, prompt, said, _ := b.jobGameTurn(id, &e, duty, words, mode)
	if mode == "game" && e.Choice.Game != nil {
		vars := b.jobGameVars(id, e.Choice, words)
		vars["command"] = "care round"
		prompt = b.lineAt("round-game-start", "You plan your round of the ward: {spots} beds, and the shortest way round is best.", vars, wordMoment{person: id, key: "start", tick: b.now}) +
			" " + b.jobGameAsk(id, e.Choice, words) + " " +
			b.lineAt("treat-game-auto", "To leave it to your own judgement, type “{command}” again.", vars, wordMoment{person: id, key: "auto", tick: b.now})
	}
	if prompt != "" {
		return spatialEffect{kind: "actor_waited", message: prompt, entityID: id, entity: e}, true
	}
	return b.roundDone(id, e, die, said), true
}

// roundDone ends the round: by the game's die, or a roll.
func (b *Town) roundDone(id string, e SpatialEntity, die int, said string) spatialEffect {
	target, mods := b.rangeFor("ward/round", 7, 13), modifier(e.Perception)+modifier(e.Careful)
	neat := die == 20 || die != 1 && die+mods >= target
	if die == 0 {
		neat = b.check("ward/round/"+id, uint64(b.now), target, mods)
	}
	line, verdict := b.phrase("round-muddled", "You go round the beds, but lose track of who's had what."), ""
	if neat {
		line, verdict = b.phrase("round-neat", "You go round the beds, and everyone is seen to."), "neat"
	}
	return spatialEffect{entityID: id, entity: e, kind: "ward_round", payload: EventPayload{Die: die, Verdict: verdict}, message: strings.TrimSpace(said + " " + line)}
}

// finishRound applies a round: a neat one takes a little off every stay.
func (b *Town) finishRound(ev Event) {
	b.WardRound = ev.Tick
	if ev.Payload.Verdict != "neat" {
		return
	}
	for _, p := range b.roundPatients() {
		x := b.Entities[p]
		x.WardUntil = max(ev.Tick+1, x.WardUntil-b.minutesOf(p, seededNumber{"round comfort", 3, 6}))
		b.Entities[p] = x
	}
}
