// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Submit resolves one proposal against the latest committed state on disk.
// seed initializes a new timeline; existing timelines keep their saved seed.
func Submit(path string, scope simulation.Scope, seed int64, actor string, p simulation.Proposal) (simulation.Result, error) {
	turn, err := submit(path, scope, seed, actor, p, false, nil)
	return turn.Result, err
}

// SubmitTown requires an initialized town. The boolean identifies an old
// receipt, so a client need not display its historical scene as a new action.
func SubmitTown(path string, scope simulation.Scope, actor string, p simulation.Proposal) (simulation.Result, bool, error) {
	return SubmitTownInput(path, scope, actor, p, nil)
}

// SubmitTownInput commits the accepted terminal input with its authoritative receipt.
func SubmitTownInput(path string, scope simulation.Scope, actor string, p simulation.Proposal, input *simulation.CommandInput) (simulation.Result, bool, error) {
	turn, err := SubmitTownTurn(path, scope, actor, p, input)
	return turn.Result, turn.Repeated, err
}

// SubmitTownTurn also returns the actor's presentation details from the committed step.
func SubmitTownTurn(path string, scope simulation.Scope, actor string, p simulation.Proposal, input *simulation.CommandInput) (simulation.Turn, error) {
	return submit(path, scope, 0, actor, p, true, input)
}

func submit(path string, scope simulation.Scope, seed int64, actor string, p simulation.Proposal, requireTown bool, input *simulation.CommandInput) (simulation.Turn, error) {
	var empty simulation.Turn
	hold := heldFor(path)
	if requireTown && hold.waiting(scope) {
		return hold.submit(actor, p, input) // hold_turns.go
	}
	db, err := openTimelineDB(path, false)
	if err != nil {
		return empty, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	if err := migrate(tx); err != nil {
		return empty, fmt.Errorf("migrate save: %w", err)
	}
	k, err := keptCommitted(tx, path, scope)
	state := k.state
	if !requireTown && errors.Is(err, sql.ErrNoRows) {
		state.Clock = simulation.NewTimeline(seed)
		err = nil
	}
	if err != nil {
		return empty, err
	}
	if requireTown && state.Town == nil {
		return empty, fmt.Errorf("timeline contains a different fixture")
	}
	prior, err := loadReceipt(tx, scope, actor, p.RequestID)
	if err != nil {
		return empty, err
	}
	result, step := state.Resolve(scope, state.sequence, actor, p, prior)
	if step == nil {
		keep(nil) // Planning a refused turn may have touched it; read it again.
		return simulation.Turn{Result: result, Repeated: prior != nil && result.Status == "accepted"}, nil
	}
	turn := storedTurn{actor, step.Events, simulation.Receipt{Proposal: p, Result: result, Input: input}}
	if hold != nil && result.ContinueWalk && state.Town != nil {
		hold.begin(k, scope)
		hold.add(turn, step.State)
		return simulation.Turn{Result: result, Scene: step.Scene}, nil
	}
	keep(nil) // Until the turn is on disk.
	next, err := writeTurns(tx, scope, timelineState{step.State, step.Events[len(step.Events)-1].Sequence}, []storedTurn{turn}, k.rows)
	if err != nil {
		return empty, fmt.Errorf("save step: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return empty, err
	}
	k.path, k.scope = savePath(path), scope
	keepWritten(next, &k, 1)
	return simulation.Turn{Result: result, Scene: step.Scene}, nil
}

type timelineState struct {
	simulation.State
	sequence uint64
}

// storedState reads the committed bytes without decoding them.
func storedState(tx *sql.Tx, scope simulation.Scope, schema int) (clock, town []byte, sequence uint64, err error) {
	query := "SELECT clock,last_sequence,town FROM timeline_state WHERE world=? AND timeline=?"
	if schema == 3 {
		// Read historical Phase 1 saves without migrating them during replay.
		query = "SELECT clock,last_sequence,NULL FROM timeline_state WHERE world=? AND timeline=?"
	}
	err = tx.QueryRow(query, scope.WorldID, scope.TimelineID).Scan(&clock, &sequence, &town)
	if err != nil {
		err = fmt.Errorf("read committed timeline: %w", err)
	}
	return clock, town, sequence, err
}

// committedState reads the committed state and checks all of it.
func committedState(tx *sql.Tx, scope simulation.Scope, schema int) (timelineState, error) {
	clock, town, sequence, err := storedState(tx, scope, schema)
	if err != nil {
		return timelineState{}, err
	}
	return decodeState(scope, clock, town, sequence)
}

// keptCommitted is committedState, from what's kept when the save still
// holds exactly that (kept_state.go).
func keptCommitted(tx *sql.Tx, path string, scope simulation.Scope) (keptState, error) {
	clock, town, sequence, err := storedState(tx, scope, 4)
	if err != nil {
		return keptState{}, err
	}
	if k := keptFor(savePath(path), scope, clock, town, sequence); k != nil {
		return *k, nil
	}
	state, err := decodeState(scope, clock, town, sequence)
	if err != nil {
		return keptState{state: state}, err
	}
	k := keptState{path: savePath(path), scope: scope, clock: clock, town: town, state: state}
	if state.Town != nil {
		keep(&k)
	}
	return k, nil
}

func decodeState(scope simulation.Scope, clock, town []byte, sequence uint64) (timelineState, error) {
	state := timelineState{sequence: sequence}
	var err error
	state.Clock, err = simulation.RestoreTimeline(clock)
	if err == nil && town != nil {
		state.Town, err = simulation.RestoreTown(town, scope.WorldID, state.Clock)
	}
	return state, err
}

// OpenTown initializes a fresh timeline once. Each later open restores its
// saved layout and geography stream before projecting the current actor view.
func OpenTown(path string, scope simulation.Scope, seed int64, actor string) (simulation.Observation, error) {
	scene, err := OpenTownScene(path, scope, seed, actor)
	return scene.Observation, err
}

// OpenTownScene opens a saved timeline, or starts a new one as a village.
func OpenTownScene(path string, scope simulation.Scope, seed int64, actor string) (simulation.Scene, error) {
	return OpenTownSceneWithSetup(path, scope, seed, actor, simulation.TownSetup{Town: simulation.TownVillage})
}

// OpenTownSceneWithSetup applies the selected content only to a new timeline.
func OpenTownSceneWithSetup(path string, scope simulation.Scope, seed int64, actor string, setup simulation.TownSetup) (simulation.Scene, error) {
	var empty simulation.Scene
	if !scope.Valid() {
		return empty, fmt.Errorf("invalid world or timeline ID")
	}
	db, err := openTimelineDB(path, false)
	if err != nil {
		return empty, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	if err := migrate(tx); err != nil {
		return empty, err
	}
	k, err := keptCommitted(tx, path, scope)
	state := k.state
	if errors.Is(err, sql.ErrNoRows) {
		state.Clock = simulation.NewTimeline(seed)
		if setup.Workplace == nil {
			setup.Workplace = lexicon.Workplace
		}
		if setup.FoodCatalog == nil {
			setup.FoodCatalog = lexicon.Food
		}
		if setup.RoomFixtures == nil {
			setup.RoomFixtures = lexicon.RoomFixtures
		}
		if setup.Phrases == nil {
			setup.Phrases = lexicon.Pattern
		}
		if setup.PlayerProfile == nil {
			setup.PlayerProfile = lexicon.PlayerProfile
		}
		if setup.PlayerRoleAbilities == nil {
			setup.PlayerRoleAbilities = lexicon.PlayerRoleAbilities
		}
		if setup.Pronouns == nil {
			setup.Pronouns = lexicon.Pronouns
		}
		if setup.CastIdentity == nil {
			setup.CastIdentity = lexicon.CastIdentity
		}
		state.Town, err = setup.Generate(scope.WorldID, state.Clock)
		if err == nil {
			_, err = writeState(tx, scope, state, nil)
		}
	}
	if err != nil {
		return empty, err
	}
	if state.Town == nil {
		return empty, fmt.Errorf("timeline contains a different fixture")
	}
	view, err := state.Scene(scope, actor)
	if err != nil {
		return empty, err
	}
	if err := tx.Commit(); err != nil {
		return empty, err
	}
	return view, nil
}

// TownActions reads the current committed scene, including actions by other sessions.
func TownActions(path string, scope simulation.Scope, actor string) ([]simulation.ActionOption, error) {
	state, err := readTownState(path, scope)
	if err != nil {
		return nil, err
	}
	return state.Town.AvailableActionsAt(scope, actor, state.Clock.Tick())
}

// TownNotebook is a developer read of the selected actor's saved sightings.
func TownNotebook(path string, scope simulation.Scope, actor string) ([]simulation.NotebookEntry, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	return town.Notebook(actor)
}

// TownAccounts reads the named character's sources from one committed snapshot.
func TownAccounts(path string, scope simulation.Scope, actor string) ([]simulation.HeardAccount, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	return town.Accounts(actor)
}

// TownDialogueChoices projects one speaker's lines at the committed head.
func TownDialogueChoices(path string, scope simulation.Scope, actor, listener string) ([]simulation.DialogueChoice, error) {
	state, err := readTownState(path, scope)
	if err != nil {
		return nil, err
	}
	return state.Town.DialogueChoicesAt(scope, actor, listener, state.Clock.Tick())
}

func TownTableChoices(path string, scope simulation.Scope, actor string) ([]simulation.DialogueChoice, error) {
	db, err := openTimelineDB(path, true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	k, err := keptCommitted(tx, path, scope)
	if err != nil {
		return nil, err
	}
	return k.state.TableChoices(scope, actor)
}

// TownRestPreference exposes one saved tendency to the developer inspector.
func TownRestPreference(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].RestInPlacePercent == 0 {
		return 0, fmt.Errorf("no saved personality profile for %q", actor)
	}
	return town.Entities[actor].RestInPlacePercent, nil
}

// TownRelationships exposes how much one actor likes and trusts each other
// actor to the developer inspector. Both are hidden from players.
func TownRelationships(path string, scope simulation.Scope, actor string) (affection, trust map[string]int, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, nil, fmt.Errorf("no saved actor %q", actor)
	}
	e := town.Entities[actor]
	return maps.Clone(e.Affection), maps.Clone(e.Trust), nil
}

// TownTraits returns a saved character's personality traits for developer tools.
func TownTraits(path string, scope simulation.Scope, actor string) ([]simulation.Trait, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, fmt.Errorf("no saved actor %q", actor)
	}
	return town.Traits(actor), nil
}

// TownShadows is private to the developer profile.
func TownShadows(path string, scope simulation.Scope, actor string) []simulation.Trait {
	town, err := readTown(path, scope)
	if err != nil || town == nil {
		return nil
	}
	return town.ShadowProfile(actor)
}

// TownValues returns a saved character's values, for developer tools.
func TownValues(path string, scope simulation.Scope, actor string) ([]string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, fmt.Errorf("no saved actor %q", actor)
	}
	return town.ValuesOf(actor), nil
}

// TownMemories returns a saved character's kept memories, for developer tools.
func TownMemories(path string, scope simulation.Scope, actor string) ([]string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, fmt.Errorf("no saved actor %q", actor)
	}
	return town.MemoriesOf(actor), nil
}

// TownPlayerIdentity returns the player's seeded name, role and pronouns, for developer tools.
func TownPlayerIdentity(path string, scope simulation.Scope, actor string) (name, role, subject, object, possessive string, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", "", "", "", "", err
	}
	if town == nil {
		return "", "", "", "", "", fmt.Errorf("no saved town")
	}
	n, r, subj, obj, poss, ok := town.PlayerIdentityOf(actor)
	if !ok {
		return "", "", "", "", "", fmt.Errorf("no saved player identity for %q", actor)
	}
	return n, r, subj, obj, poss, nil
}

// TownCastIdentity returns a saved person's identity and attraction, for developer tools.
func TownCastIdentity(path string, scope simulation.Scope, actor string) (identity, attraction string, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", "", err
	}
	if town == nil {
		return "", "", fmt.Errorf("no saved town")
	}
	identity, attraction, ok := town.CastIdentityOf(actor)
	if !ok {
		return "", "", fmt.Errorf("no saved identity for %q", actor)
	}
	return identity, attraction, nil
}

// TownGoal returns a saved character's life goal, for developer tools.
func TownGoal(path string, scope simulation.Scope, actor string) (string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return "", fmt.Errorf("no saved actor %q", actor)
	}
	return town.GoalOf(actor), nil
}

// TownLossProfile returns a saved character's response to loss, for developer tools.
func TownLossProfile(path string, scope simulation.Scope, actor string) (string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return "", fmt.Errorf("no saved actor %q", actor)
	}
	return town.LossProfile(actor), nil
}

// TownGriefWay returns how a saved character grieves, and whether it shows, for developer tools.
func TownGriefWay(path string, scope simulation.Scope, actor string) (string, bool, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", false, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return "", false, fmt.Errorf("no saved actor %q", actor)
	}
	way, shows := town.GriefWayOf(actor)
	return way, shows, nil
}

// TownMoodPace returns how long a saved character's low and good spirits take
// to drift a step, in turns, and how many steps one feeling moves them, for developer tools.
func TownMoodPace(path string, scope simulation.Scope, actor string) (low, good, swing int, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, 0, 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, 0, 0, fmt.Errorf("no saved actor %q", actor)
	}
	low, good, swing = town.MoodPaceOf(actor)
	return low, good, swing, nil
}

// TownMoodLines returns where a saved person's low and good spirits begin, for developer tools.
func TownMoodLines(path string, scope simulation.Scope, actor string) (low, good int, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, 0, fmt.Errorf("no saved actor %q", actor)
	}
	low, good = town.MoodLinesOf(actor)
	return low, good, nil
}

// TownPleasure returns a saved character's pleasure pace and goal joy, for developer tools.
func TownPleasure(path string, scope simulation.Scope, actor string) (pace, goal int, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, 0, fmt.Errorf("no saved actor %q", actor)
	}
	pace, goal = town.PleasureOf(actor)
	return pace, goal, nil
}

// TownFaceWays returns a saved character's expression styles, for developer tools.
func TownFaceWays(path string, scope simulation.Scope, actor string) ([]string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, fmt.Errorf("no saved actor %q", actor)
	}
	return town.FaceWaysOf(actor), nil
}

// TownFearWay returns a saved character's fear response, for developer tools.
func TownFearWay(path string, scope simulation.Scope, actor string) ([]string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, fmt.Errorf("no saved actor %q", actor)
	}
	return town.FearWayOf(actor), nil
}

// TownKin returns who a saved character is kindred with and at odds with, for developer tools.
func TownKin(path string, scope simulation.Scope, actor string) (kindred, atOdds []string, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return nil, nil, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return nil, nil, fmt.Errorf("no saved actor %q", actor)
	}
	kindred, atOdds = town.Kin(actor)
	return kindred, atOdds, nil
}

// TownEmotionalStrain returns a saved character's emotional endurance and current strain.
func TownEmotionalStrain(path string, scope simulation.Scope, actor string) (level, strain int, err error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, 0, fmt.Errorf("no saved actor %q", actor)
	}
	level, strain = town.EmotionalStrain(actor)
	return level, strain, nil
}

// TownMood returns a saved character's mood for developer tools.
func TownMood(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, fmt.Errorf("no saved actor %q", actor)
	}
	return town.MoodOf(actor), nil
}

// TownCensus returns everyone who lives in a saved town, and the size of
// town the player chose, for developer tools.
func TownCensus(path string, scope simulation.Scope) (string, int, []simulation.Resident, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", 0, nil, err
	}
	if town == nil {
		return "", 0, nil, fmt.Errorf("no saved town")
	}
	size, population := town.TownSize()
	return size, population, town.Census(), nil
}

// TownStrength returns a saved character's strength for developer tools.
func TownStrength(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, fmt.Errorf("no saved actor %q", actor)
	}
	return town.StrengthOf(actor), nil
}

// TownIntellect returns a saved character's intellect for developer tools.
func TownIntellect(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, fmt.Errorf("no saved actor %q", actor)
	}
	return town.IntellectOf(actor), nil
}

// TownCardHands lists every hand in a saved card game, for developer tools.
func TownCardHands(path string, scope simulation.Scope, actor string) (string, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return "", err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return "", fmt.Errorf("no saved actor %q", actor)
	}
	return town.DeveloperEuchre(), nil
}

// TownCharm returns a saved character's charm for developer tools.
func TownCharm(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, fmt.Errorf("no saved actor %q", actor)
	}
	return town.CharmOf(actor), nil
}

// TownCoordination returns a saved character's coordination for developer tools.
func TownCoordination(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, fmt.Errorf("no saved actor %q", actor)
	}
	return town.CoordinationOf(actor), nil
}

// TownFighting returns a saved character's fighting, and whether they're the
// town's master, for developer tools.
func TownFighting(path string, scope simulation.Scope, actor string) (int, bool, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, false, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, false, fmt.Errorf("no saved actor %q", actor)
	}
	return town.FightingOf(actor), town.Master == actor, nil
}

// TownPerception returns a saved character's perception for developer tools.
func TownPerception(path string, scope simulation.Scope, actor string) (int, error) {
	town, err := readTown(path, scope)
	if err != nil {
		return 0, err
	}
	if town == nil || town.Entities[actor].Kind != simulation.Actor {
		return 0, fmt.Errorf("no saved actor %q", actor)
	}
	return town.PerceptionOf(actor), nil
}

// ReadTown returns the committed town state for catalogued journal and narration.
func ReadTown(path string, scope simulation.Scope) (*simulation.Town, error) {
	return readTown(path, scope)
}

// ReadTownAt is ReadTown with the timeline's time, for developer tools.
func ReadTownAt(path string, scope simulation.Scope) (*simulation.Town, int64, error) {
	state, err := readTownState(path, scope)
	if err != nil || state.Clock == nil {
		return nil, 0, err
	}
	return state.Town, state.Clock.Tick(), nil
}

func readTown(path string, scope simulation.Scope) (*simulation.Town, error) {
	state, err := readTownState(path, scope)
	return state.Town, err
}

func readTownState(path string, scope simulation.Scope) (timelineState, error) {
	if h := heldFor(path); h.waiting(scope) {
		return h.state, nil
	}
	db, err := openTimelineDB(path, true)
	if err != nil {
		return timelineState{}, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return timelineState{}, err
	}
	defer tx.Rollback()
	k, err := keptCommitted(tx, path, scope)
	if err != nil {
		return timelineState{}, err
	}
	return k.state, nil
}

// TownReceipt looks up one committed request when resuming an explicit batch.
func TownReceipt(path string, scope simulation.Scope, actor, request string) (*simulation.Receipt, error) {
	db, err := openTimelineDB(path, true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	receipt, err := loadReceipt(db, scope, actor, request)
	if err != nil || receipt == nil {
		return receipt, err
	}
	if !receipt.AcceptedFor(scope, actor, request) {
		return nil, fmt.Errorf("stored receipt does not match the requested actor and command")
	}
	return receipt, nil
}

func loadReceipt(reader interface{ QueryRow(string, ...any) *sql.Row }, scope simulation.Scope, actor, request string) (*simulation.Receipt, error) {
	var data []byte
	err := reader.QueryRow("SELECT receipt FROM request_receipt WHERE world=? AND timeline=? AND actor=? AND request=?", scope.WorldID, scope.TimelineID, actor, request).Scan(&data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var receipt simulation.Receipt
	if err := json.Unmarshal(data, &receipt); err != nil {
		return nil, err
	}
	return &receipt, nil
}

// writeTurns stores the state some turns came to, with their events and
// receipts in order.
func writeTurns(tx *sql.Tx, scope simulation.Scope, state timelineState, turns []storedTurn, rows map[rowKey]townRow) (*keptState, error) {
	k, err := writeState(tx, scope, state, rows)
	if err != nil {
		return nil, err
	}
	for _, turn := range turns {
		for _, event := range turn.events {
			data, err := json.Marshal(event)
			if err != nil {
				return nil, err
			}
			if _, err := tx.Exec("INSERT INTO timeline_event(world,timeline,seq,event) VALUES (?,?,?,?)", scope.WorldID, scope.TimelineID, event.Sequence, data); err != nil {
				return nil, err
			}
		}
		data, err := json.Marshal(turn.receipt)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec("INSERT INTO request_receipt(world,timeline,actor,request,receipt) VALUES (?,?,?,?,?)", scope.WorldID, scope.TimelineID, turn.actor, turn.receipt.Proposal.RequestID, data); err != nil {
			return nil, err
		}
	}
	return k, nil
}

// writeState stores a state. rows are what the town's queryable rows hold
// now, or nil to write them all.
func writeState(tx *sql.Tx, scope simulation.Scope, state timelineState, rows map[rowKey]townRow) (*keptState, error) {
	clock, err := state.Clock.Snapshot()
	if err != nil {
		return nil, err
	}
	var town []byte
	if state.Town != nil {
		town, err = state.Town.Snapshot()
		if err != nil {
			return nil, err
		}
	}
	_, err = tx.Exec(`INSERT INTO timeline_state(world,timeline,clock,last_sequence,town) VALUES (?,?,?,?,?)
		ON CONFLICT(world,timeline) DO UPDATE SET clock=excluded.clock, last_sequence=excluded.last_sequence, town=excluded.town`,
		scope.WorldID, scope.TimelineID, clock, state.sequence, town)
	if err != nil {
		return nil, err
	}
	rows, err = saveTownRows(tx, scope.WorldID, scope.TimelineID, state.Town, rows)
	if err != nil {
		return nil, err
	}
	return &keptState{clock: clock, town: town, state: state, rows: rows}, nil
}

// openTimelineDB opens a save with every resolved turn in it: any still
// waiting are written first (hold_turns.go).
func openTimelineDB(path string, readOnly bool) (*sql.DB, error) {
	if err := heldFor(path).write(); err != nil {
		return nil, err
	}
	return openDB(path, readOnly)
}

func openDB(path string, readOnly bool) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	name := filepath.ToSlash(abs)
	if !strings.HasPrefix(name, "/") {
		name = "/" + name // Windows drive letter in a file URI
	}
	// Acquire the writer lock before reading the clock or looking for a receipt.
	uri := url.URL{Scheme: "file", Path: name, RawQuery: "_txlock=immediate&_pragma=busy_timeout(10000)"}
	if readOnly {
		uri.RawQuery = "mode=ro&_pragma=busy_timeout(10000)"
	}
	return sql.Open("sqlite", uri.String())
}
