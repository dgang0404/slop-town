// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const ActionSport ActionKind = "sport"

var sportNames = []string{"hide-and-seek", "marbles", "skipping", "hopscotch", "darts", "skittles", "chess", "draughts", "tag", "athletics", "rugby", "archery", "rounders", "hockey", "tennis", "badminton", "basketball", "baseball", gridironName, "volleyball", "squash", "netball"}

func SportName(name string) bool { return slices.Contains(sportNames, name) }

// Contest is the position after one choice. Event positions are immutable.
// A human plays seat zero. In a town game both seats choose by nature and seed.
type Contest struct {
	Name        string
	Players     [2]string
	Started     int64
	Turn, Round int
	Goal        int `json:",omitempty"`
	Score       [2]int
	Rugby       RugbySet  `json:",omitzero"`
	Best        [2]int    `json:",omitzero"`
	Court       CourtPlay `json:",omitzero"` // court_sports.go
	Diamond     Diamond   `json:",omitzero"` // baseball.go
	Drive       Drive     `json:",omitzero"` // gridiron.go
	Done, Quit  bool
	Moves       []string `json:",omitempty"`
	Page        int      `json:",omitempty"`
}

func (b *Town) playingSport(id string) string {
	for name, g := range b.Contests {
		if id != "" && (g.Players[0] == id || g.Players[1] == id) {
			return name
		}
	}
	return ""
}
func (b *Town) installContest(g Contest) {
	key := b.playingSport(g.Players[0])
	if key == "" {
		key = g.Name
		if _, busy := b.Contests[key]; busy {
			key += "/" + g.Players[0]
		}
	}
	b.Contests = maps.Clone(b.Contests)
	if !g.Done {
		if b.Contests == nil {
			b.Contests = map[string]Contest{}
		}
		b.Contests[key] = g
		return
	}
	delete(b.Contests, key)
	if g.Quit {
		return
	}
	b.SportSkills = maps.Clone(b.SportSkills)
	if b.SportSkills == nil {
		b.SportSkills = map[string]map[string]int{}
	}
	levels := maps.Clone(b.SportSkills[g.Name])
	if levels == nil {
		levels = map[string]int{}
	}
	for _, id := range g.Players {
		if id != "" {
			levels[id] = min(10, levels[id]+1)
		}
	}
	b.SportSkills[g.Name] = levels
}
func (b *Town) validContests() error {
	for name, levels := range b.SportSkills {
		if !SportName(name) {
			return fmt.Errorf("invalid sport skill")
		}
		for id, n := range levels {
			if !b.IsSomeone(id) || n < 1 || n > 10 {
				return fmt.Errorf("invalid %s skill", name)
			}
		}
	}
	used := map[string]bool{}
	for key, g := range b.Contests {
		name := g.Name
		if !SportName(name) || (key != name && key != name+"/"+g.Players[0]) || g.Done || g.Quit || g.Started < 0 || g.Round < 0 || g.Turn < 0 || g.Turn > 1 || g.Players[g.Turn] == "" || g.Players[0] == "" || g.Players[0] == b.playerID() && g.Turn != 0 || !g.validPosition() {
			return fmt.Errorf("invalid contest %s", name)
		}
		if shortFieldGame(name) && g.Goal != b.fieldLength(name) {
			return fmt.Errorf("invalid field length")
		}
		if fieldSport(name) && !b.onField(g.Players[0]) {
			return fmt.Errorf("off the field")
		}
		if boardGame(name) && !b.sameTable(g.Players[0], g.Players[1]) {
			return fmt.Errorf("no shared table")
		}
		for i, id := range g.Players {
			if id == "" && soloSport(name) && i == 1 {
				continue
			}
			if !b.IsSomeone(id) || used[id] || !b.sportPlace(id, name) || i == 1 && id == b.playerID() {
				return fmt.Errorf("invalid %s player", name)
			}
			used[id] = true
		}
	}
	return nil
}
func (g Contest) validPosition() bool {
	if g.Name != "rugby" && g.Rugby != (RugbySet{}) {
		return false
	}
	if _, court := courtSportOf(g.Name); court {
		return g.Best == [2]int{} && g.Page == 0 && len(g.Moves) == 0 && g.validCourt()
	}
	if g.Court != (CourtPlay{}) {
		return false
	}
	if g.Name == "baseball" {
		return g.Best == [2]int{} && g.Page == 0 && len(g.Moves) == 0 && g.validBaseball()
	}
	if g.Diamond != (Diamond{}) {
		return false
	}
	if g.Name == gridironName {
		return g.Best == [2]int{} && g.Page == 0 && len(g.Moves) == 0 && g.validGridiron()
	}
	if g.Drive != (Drive{}) {
		return false
	}
	if g.Name != "athletics" && g.Best != [2]int{} {
		return false
	}
	if g.Name != "hopscotch" && !shortFieldGame(g.Name) && g.Goal != 0 {
		return false
	}
	if boardGame(g.Name) {
		return g.validBoardGame()
	}
	if g.Page != 0 || len(g.Moves) != 0 {
		return false
	}
	switch g.Name {
	case "athletics":
		return g.validAthletics()
	case "archery", "hockey", "rounders":
		return g.validField()
	case "rugby":
		return g.validRugby()
	case "hopscotch":
		return g.validHops()
	case "skipping":
		return g.validSkipping()
	case "marbles":
		return g.validMarbles()
	case "hide-and-seek":
		return g.Turn == 0 && g.Round < 6 && g.Score[0] >= 0 && g.Score[1] >= 0 && g.Score[0] <= g.Round && g.Score[1] == g.Round-g.Score[0]
	case "tag":
		return g.Score[0] >= 0 && g.Score[0] <= 1 && g.Score[1] >= 5 && g.Score[1] <= 9 && g.Round < g.Score[1] && g.Turn == 0
	case "skittles":
		return g.validSkittles()
	case "darts":
		for _, v := range g.Score {
			if v < 1 || v > 301 {
				return false
			}
		}
		if g.Round == 0 && g.Score != [2]int{301, 301} {
			return false
		}
		if g.Players[1] == "" {
			return g.Score[1] == 301 && g.Turn == 0
		}
		return g.Turn == g.Round%2
	}
	return false
}
func soloSport(name string) bool {
	return name == "darts" || name == "skittles" || name == "athletics" || name == "archery"
}
func fieldSport(name string) bool {
	return shortFieldGame(name) || name == "athletics" || name == "rugby"
}

func (b *Town) sportPlace(id, name string) bool {
	at := b.Entities[id].Placement.Cell
	if fieldSport(name) {
		end, ok := b.sportsField()
		return ok && inReach(at, end)
	}
	if streetGame(name) {
		return b.isChild(id) && b.inPlace(at, b.StreetID)
	}
	switch name {
	case "chess", "draughts":
		_, _, ok := b.gameTable(id)
		return ok
	case "darts", "skittles":
		bz := b.businessAt(at)
		return bz != nil && (bz.Kind == "pub" || bz.Kind == townInnKind) || b.atWork(at) && b.workplaceKind() == "pub"
	}
	return false
}

// Catalog workers and the helpers on the town roster have different
// schedules. Leave time to get to a shift and let staff leave their post.
func (b *Town) sportDuty(id string, t int64) bool {
	place, _, start, end, ok := b.workShiftOf(id)
	if !ok || b.offWork(id, townDay(t)) {
		return false
	}
	at := b.Entities[id].Placement.Cell
	minute := b.ClockMinute(t)
	return at.FloorID == place || b.inPlace(at, place) || minute >= start-60 && minute < end
}
func (b *Town) sportFree(id, name string, t int64) bool {
	return b.sportPlace(id, name) && !b.sportDuty(id, t) && !b.inFootball(id) && b.footballFree(id, t)
}
func (b *Town) sportOffered(id, name string) bool {
	if !b.sportFree(id, name, b.now) || shortFieldGame(name) && !b.hasFieldGames() {
		return false
	}
	if fieldSport(name) {
		return b.onField(id)
	}
	if streetGame(name) {
		return b.playtime(b.now)
	}
	return !boardGame(name) || b.tableFree(id, name)
}
func (b *Town) sportPartner(id, name string, t int64) string {
	view, err := b.sightOf(Scope{b.WorldID, "sport"}, id)
	if err != nil {
		return ""
	}
	if boardGame(name) && !b.tableFree(id, name) {
		return ""
	}
	var others []string
	for _, other := range b.idsOfKind(Actor) {
		e := b.Entities[other]
		if streetGame(name) && (!b.isChild(other) || !inReach(b.Entities[id].Placement.Cell, e.Placement.Cell) && e.Placement.Cell != b.Entities[id].Placement.Cell) {
			continue
		}
		if boardGame(name) && (e.Kind != Actor || !view.hasTarget(other) || !b.sameTable(id, other)) {
			continue
		}
		if id != other && other != b.playerID() && e.Kind == Actor && e.Placement.Cell.FloorID == b.Entities[id].Placement.Cell.FloorID && b.sportFree(other, name, t) && view.hasTarget(other) && b.acceptsFootball(other, t) {
			others = append(others, other)
		}
	}
	slices.Sort(others)
	if len(others) == 0 {
		return ""
	}
	return others[seededSample(b.Seed, name+"/partner/"+id, uint64(t))%uint64(len(others))]
}
func sportError() *actionFailure {
	return &actionFailure{code: "action_unavailable", message: "You can't play that here just now. Each game has its own place, and most take someone to play with."}
}

// autoMove leaves the turn to the character, by roll, as in the card games.
const autoMove = "let my character play"

// choices are the moves open now. Leaving the game is always last.
func (g Contest) choices() []string {
	moves := g.ownChoices()
	if n := len(moves) - 1; n >= 0 {
		moves = append(slices.Clip(moves[:n]), autoMove, moves[n])
	}
	return moves
}
func (g Contest) ownChoices() []string {
	if boardGame(g.Name) {
		return g.boardChoices()
	}
	if _, court := courtSportOf(g.Name); court {
		return g.courtChoices(0)
	}
	switch g.Name {
	case "baseball":
		return g.baseballChoices(0)
	case gridironName:
		return g.gridironChoices(0)
	case "athletics":
		return g.athleticsChoices()
	case "archery", "hockey", "rounders":
		return g.fieldChoices()
	case "rugby":
		return g.rugbyChoices()
	case "hopscotch":
		return []string{"toss underarm", "toss with a bounce", "leave game"}
	case "skipping":
		return []string{"keep a steady rhythm", "turn the rope fast", "leave game"}
	case "marbles":
		return []string{"flick gently", "shoot hard", "leave game"}
	case "hide-and-seek":
		if g.Round%2 == 1 {
			return []string{"search near base", "search farther away", "leave game"}
		}
		return []string{"hide near base", "hide farther away", "leave game"}
	case "tag":
		if g.Score[0] == 0 {
			return []string{"chase straight", "cut across", "leave game"}
		}
		return []string{"sprint away", "change direction", "leave game"}
	case "skittles":
		return []string{"roll straight", "roll hard", "leave game"}
	case "darts":
		return []string{"aim for the treble", "aim for the single", "leave game"}
	}
	return nil
}

// spokenSport is a sport's name in a sentence.
func spokenSport(name string) string {
	if name == gridironName {
		return "American football"
	}
	return name
}

func (b *Town) startContest(id, other, name string, t int64) (Contest, string) {
	g := Contest{Name: name, Started: t, Players: [2]string{id, other}}
	line := "You practise " + spokenSport(name) + " alone."
	if id != b.playerID() {
		line = capitalized(b.theName(id)) + " practises " + spokenSport(name) + " alone."
	}
	if other != "" {
		line = capitalized(b.theName(other)) + " joins the game of " + spokenSport(name) + "."
	}
	switch name {
	case "tennis", "badminton", "basketball", "volleyball", "squash", "netball":
		g.Goal = b.fieldLength(name)
		g.Court.Side = int(seededSample(b.Seed, name+"/first/"+id, uint64(t)) % 2)
		line += " " + b.phrase("sport-"+name, "")
	case "baseball":
		g.Goal = b.fieldLength(name)
		line += " " + b.fillPhrase("sport-baseball", "", map[string]string{"count": numberWord(g.Goal)})
	case gridironName:
		g.Goal = b.fieldLength(name)
		line += " " + b.fillPhrase("sport-american-football", "", map[string]string{"count": numberWord(g.Goal)})
	case "archery", "hockey", "rounders":
		g.Goal = b.fieldLength(name)
		line += " " + b.fillPhrase("sport-"+name, "", map[string]string{"count": fmt.Sprint(g.Goal)})
	case "athletics":
		line += " " + b.phrase("sport-athletics", "A hundred metres, then three long jumps and three puts of the shot. Best legal distance counts. One point for each event won.")
	case "rugby":
		line += " " + b.phrase("sport-rugby", "Touch rugby, one against one. Two attacks each from thirty metres out. Ground the ball for a try before the sixth touch. A try is worth one point.")
	case "hopscotch":
		g.Goal = 8 + int(seededSample(b.Seed, "hopscotch/grid/"+id, uint64(t))%3)
		line += fmt.Sprintf(" First through square %d wins.", g.Goal)
		line += " " + b.phrase("sport-hopscotch", "Take turns tossing a marker and hopping out and back. Skip the marked square and pick up the marker on the way back.")
	case "skipping":
		line += " " + b.phrase("sport-skipping", "Three goes each with the rope. Count the jumps until the rope catches or thirty seconds are up. Best count wins.")
	case "marbles":
		line += " " + b.phrase("sport-marbles", "Thirteen marbles in a ring. Knock seven out to win. Shoot again if you score and your shooter stays in.")
	case "hide-and-seek":
		line += " " + b.phrase("sport-hide-and-seek", "Take turns counting to ten. Spot the hider before they reach base or they score instead. Three goes each.")
	case "tag":
		g.Score = [2]int{int(seededSample(b.Seed, "tag/it/"+id, uint64(t)) % 2), 5 + int(seededSample(b.Seed, "tag/time/"+id, uint64(t))%5)}
		line += " " + b.phrase("sport-tag", "One chases and one dodges. A tag swaps the roles. Whoever is it at the whistle loses.")
		if g.Score[0] == 0 {
			line += " You are it."
		} else {
			line += " " + capitalized(b.theName(other)) + " is it."
		}
	case "draughts":
		line += " " + b.phrase("sport-draughts", "You play black. Jump when you can and finish the whole sequence.")
	case "chess":
		line += " " + b.phrase("sport-chess", "You play white. Choose a move or ask for the position.")
	case "skittles":
		line += " " + b.phrase("sport-skittles", "Six hands of three balls each. Clear all nine pins and they go back up. Most pins wins.")
	case "darts":
		g.Score = [2]int{301, 301}
		line += " " + b.phrase("sport-darts", "Start at 301 and reach zero exactly. A bust wipes out this visit.")
	}
	return g, line
}
func sportEffect(g Contest, id, line string) spatialEffect {
	return spatialEffect{kind: "sport_played", entityID: id, payload: EventPayload{Contest: &g, Body: line}, message: line}
}
func (b *Town) planSport(id, body string) (spatialEffect, *actionFailure) {
	name, move, _ := strings.Cut(body, " ")
	if !SportName(name) {
		return spatialEffect{}, sportError()
	}
	g, active := b.Contests[b.playingSport(id)]
	if active && g.Name != name {
		return spatialEffect{}, sportError()
	}
	if move == "watch" && b.canWatchSport(id, name) {
		return spatialEffect{kind: "sport_watched", payload: EventPayload{Body: name}, message: "You watch the game of " + spokenSport(name) + ".", entityID: id, entity: b.Entities[id]}, nil
	}
	var line string
	if !active {
		if move != "" || !b.sportOffered(id, name) {
			return spatialEffect{}, sportError()
		}
		other := b.sportPartner(id, name, b.now)
		if !soloSport(name) && other == "" {
			return spatialEffect{kind: "sport_declined", message: "Nobody takes up the offer of " + spokenSport(name) + ".", entityID: id, entity: b.Entities[id]}, nil
		}
		g, line = b.startContest(id, other, name, b.now)
	} else {
		if g.Players[0] != id || g.Turn != 0 || !slices.Contains(g.choices(), move) && !g.boardMove(move) {
			return spatialEffect{}, sportError()
		}
		if move == "leave game" {
			g.Done, g.Quit = true, true
			line = "You leave the game."
		} else if move == "position" || move == "more moves…" || move == "first moves" {
			line = g.browse(move)
		} else {
			if move == autoMove {
				move = ""
			}
			line = b.playContest(&g, move)
			// A scoring shot in marbles can earn another shot.
			for !g.Done && g.Turn == 1 {
				line += "\n" + b.playContest(&g, "")
			}
		}
	}
	if !g.Done {
		for i, m := range g.choices() {
			line += fmt.Sprintf("\n%d. %s", i+1, m)
		}
	}
	effect := sportEffect(g, id, line)
	effect.entity = b.Entities[id]
	return effect, nil
}
func (b *Town) playContest(g *Contest, move string) string {
	id := g.Players[g.Turn]
	who := capitalized(b.theName(id))
	if id == b.playerID() {
		who = "You"
	}
	skill := b.sportEdge(g.Name, id)
	salt := uint64(g.Started)*1000003 + uint64(g.Round)*8
	g.Round++
	var line string
	switch g.Name {
	case "athletics":
		return b.athleticsTurn(g, move, salt)
	case "tennis", "badminton", "basketball", "volleyball", "squash", "netball":
		return b.courtTurn(g, move, salt)
	case "baseball":
		return b.baseballTurn(g, move, salt)
	case gridironName:
		return b.gridironTurn(g, move, salt)
	case "archery", "hockey", "rounders":
		return b.fieldTurn(g, move, salt)
	case "rugby":
		return b.rugbyTurn(g, move, salt)
	case "hopscotch":
		line = b.hopTurn(g, id, who, move, skill, salt)
	case "skipping":
		line = b.skipTurn(g, id, who, move, skill, salt)
	case "marbles":
		return b.marbleShot(g, id, who, move, skill, salt)
	case "hide-and-seek":
		return b.seekTurn(g, move, salt)
	case "tag":
		return b.tagTurn(g, move, salt)
	case "chess", "draughts":
		line = b.boardTurn(g, move, id, skill, salt)
	case "skittles":
		line = b.skittleHand(g, id, who, move, skill, salt)
	case "darts":
		line = b.dartVisit(g, id, who, move, skill, salt)
	}
	if g.Players[1] != "" {
		g.Turn = 1 - g.Turn
	}
	return line
}

// A town game advances once per minute, independent of who takes the next turn.
func (b *Town) advanceContests(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	t := clock.Tick()
	// Only the games already under way take a turn. The empty key is
	// one chance to start another game with free participants.
	for _, name := range sportNames {
		keys := []string{}
		for key, g := range b.Contests {
			if g.Name == name {
				keys = append(keys, key)
			}
		}
		slices.Sort(keys)
		for _, key := range append(keys, "") {
			g, playing := b.Contests[key]
			var line string
			if playing {
				if b.groupAway(g.Players[:], t) {
					continue
				}
				if fieldSport(name) && !b.onField(g.Players[0]) || slices.ContainsFunc(g.Players[:], func(id string) bool {
					return id != "" && (!b.sportPlace(id, name) || !b.Entities[id].aware() || b.sportDuty(id, t))
				}) {
					g.Done, g.Quit = true, true
				} else if g.Players[0] == b.playerID() {
					continue
				} else {
					line = b.playContest(&g, "")
				}
			} else {
				if t%5 != 0 || streetGame(name) && !b.playtime(t) {
					continue
				}
				for n := 1; n <= b.townsfolkCount(); n++ {
					id := b.TownsfolkID(n)
					if fieldSport(name) && !b.onField(id) || streetGame(name) && !b.isChild(id) {
						continue
					}
					sample := int(seededSample(b.Seed, name+"/start/"+id, uint64(t)) % 1000)
					if streetGame(name) {
						if sample >= 12*b.footballGatherChance(id) || !b.sportFree(id, name, t) {
							continue
						}
					} else if shortFieldGame(name) {
						if !b.offersFieldGame(id, name, t) {
							continue
						}
					} else if sample >= 36 || !b.footballTime(id, t) || sample >= b.footballGatherChance(id) || !b.sportFree(id, name, t) {
						continue
					}
					other := b.sportPartner(id, name, t)
					if other == "" && !soloSport(name) {
						continue
					}
					g, line = b.startContest(id, other, name, t)
					break
				}
				if g.Name == "" {
					continue
				}
			}
			id := g.Players[0]
			effect := sportEffect(g, id, line)
			effect.entity = b.Entities[id]
			event := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
			if err := b.applySpatial(&event, effect, clock); err != nil {
				return nil, err
			}
			events = append(events, event)
		}
	}
	return events, nil
}
