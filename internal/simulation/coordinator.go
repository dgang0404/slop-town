// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

const contractVersion = 1

// Scope identifies a single history of a generated world.
type Scope struct {
	WorldID    string `json:"world_id"`
	TimelineID string `json:"timeline_id"`
}

type ActionKind string

const (
	ActionCall         ActionKind = "call"
	ActionPost         ActionKind = "post"
	ActionReadLetter   ActionKind = "read_letter"
	ActionWait         ActionKind = "wait"
	ActionListen       ActionKind = "listen"
	ActionRest         ActionKind = "rest"
	ActionHide         ActionKind = "hide"
	ActionEmerge       ActionKind = "emerge"
	ActionMove         ActionKind = "move"
	ActionOpen         ActionKind = "open"
	ActionKnock        ActionKind = "knock"
	ActionExamine      ActionKind = "examine"
	ActionWater        ActionKind = "water"
	ActionHarvest      ActionKind = "harvest"
	ActionWork         ActionKind = "work" // A session of the task in reach, or the one named (work.go).
	ActionClose        ActionKind = "close"
	ActionTake         ActionKind = "take"
	ActionDiscreetTake ActionKind = "discreet_take"
	ActionPut          ActionKind = "put"
	ActionDrop         ActionKind = "drop"
	ActionIntroduce    ActionKind = "introduce"
	ActionApproach     ActionKind = "approach"
	ActionEnter        ActionKind = "enter"
	ActionGoHome       ActionKind = "go_home"
	ActionGoOut        ActionKind = "go_out"
	ActionSleep        ActionKind = "sleep"
	ActionNap          ActionKind = "nap" // A short sleep of 1 to 4 hours (sleep_length.go).
	ActionGoInto       ActionKind = "go_into"
	ActionTravel       ActionKind = "travel"
	ActionAskTable     ActionKind = "ask_table"
	ActionSpeak        ActionKind = "speak"
	ActionGive         ActionKind = "give" // Hand a carried item to someone within reach. The recipient is the container argument.
	ActionUse          ActionKind = "use"
	ActionRead         ActionKind = "read" // Read something written that you carry.
)

type ActionArgs struct {
	Stream    string     `json:"stream,omitempty"`
	Direction Direction  `json:"direction,omitempty"`
	Target    string     `json:"target,omitempty"`
	Container string     `json:"container,omitempty"` // Destination of a put, or the person given an item.
	Body      string     `json:"body,omitempty"`
	Speech    SpeechLine `json:"speech,omitzero"`
	Minutes   int        `json:"minutes,omitempty"` // Turns left in a long wait, counting this one; or how long to sleep or nap (sleep_length.go).
	Until     string     `json:"until,omitempty"`   // Time of day a long wait ends at, on the minute clock.
	Place     string     `json:"place,omitempty"`   // Where an accusation says it happened: PlaceStreet or PlaceHome.
	Weapon    string     `json:"weapon,omitempty"`  // The weapon an accusation names.
	Said      string     `json:"said,omitempty"`    // A greeting or news question in the speaker's own words (everyday_voice.go).
	Task      string     `json:"task,omitempty"`    // The workplace task asked for, by action: "make", "restock" (work.go).
}

type FixtureArgs = ActionArgs

// A named command may carry the references it matched in the caller's view.
// These guard its first execution. The name remains the request's retry identity.
type NameBindings struct {
	Target    string `json:"target,omitempty"`
	Container string `json:"container,omitempty"`
}

type Proposal struct {
	Scope
	Version   int          `json:"version"`
	RequestID string       `json:"request_id"`
	ByName    bool         `json:"by_name,omitempty"` // Resolve target names against the acting character's view.
	Action    ActionKind   `json:"action"`
	Args      ActionArgs   `json:"args"`
	Observed  NameBindings `json:"observed,omitzero"`
}

type Observation struct {
	Scope
	Version    int                       `json:"version"`
	ObserverID string                    `json:"observer_id"`
	Text       string                    `json:"text"`
	Grid       string                    `json:"grid,omitempty"`
	Targets    []ObservedTarget          `json:"targets,omitempty"`
	People     []MapTag                  `json:"people,omitempty"`    // Who each number on the map is (map_tags.go).
	Sightings  []Sighting                `json:"sightings,omitempty"` // Animals and bugs seen, where (sightings.go).
	Heard      []PerceptionKind          `json:"heard,omitempty"`     // Sounds heard during this turn, in order.
	Plants     map[string]PlantCondition `json:"plants,omitempty"`    // Only planters visible to this observer.
	Landmarks  map[string]PerceptionKind `json:"landmarks,omitempty"` // Visible targets across a threshold.
}

// ObservedTarget is a reference the observer may select in the current view.
type ObservedTarget struct {
	Ref  string `json:"ref"`
	Name string `json:"name"`
	Also string `json:"also,omitempty"` // What a shop calls it, when its own name is drawn: "bug jar" (ware_names.go).
}

type Result struct {
	Version        int         `json:"version"`
	RequestID      string      `json:"request_id"`
	Status         string      `json:"status"`
	Code           string      `json:"code,omitempty"`
	Message        string      `json:"message,omitempty"`
	Observation    Observation `json:"observation,omitzero"`
	SelectedTarget string      `json:"selected_target,omitempty"`
	ContinueWalk   bool        `json:"continue_walk,omitempty"`
	WalkPaused     bool        `json:"walk_paused,omitempty"` // A trip stopped short for something on the way, and can go on (travel.go).
	Busy           bool        `json:"busy,omitempty"`        // This turn carried on a long action started earlier.
	Remembered     []RecapLine `json:"remembered,omitempty"`  // Memories the player recalled on seeing someone (remember.go).
	TalkWith       string      `json:"talk_with,omitempty"`   // Someone who came to see the actor and is waiting for an answer (seek.go).
	Emoji          string      `json:"emoji,omitempty"`       // The emoji beside the reply in Message, if any (emoji.go).
	Face           string      `json:"face,omitempty"`        // The text face for the same feeling, for a screen to show in its place.
	TalkAbout      SpeechLine  `json:"talk_about,omitzero"`   // The line that answers why they came.
	StoryPull      string      `json:"story_pull,omitempty"`  // How the town's story pulls the player today, felt once a day (pull.go).
}

// Event is a developer-facing record. ParentID points to an earlier event
// in the same history. A root event is caused directly by its request.
type Event struct {
	Scope
	ID             string
	Sequence       uint64
	Tick           int64
	Version        int
	RequestID      string
	ActorID        string
	Engine         string
	Kind           string
	ParentID       string
	PayloadVersion int
	Payload        EventPayload
}

func eventID(scope Scope, sequence uint64) string {
	return fmt.Sprintf("%s/%s/%d", url.PathEscape(scope.WorldID), url.PathEscape(scope.TimelineID), sequence)
}

// All effects of a turn share its scope, tick and causing request.
func (parent Event) child(sequence uint64, actor, engine, kind string, payload EventPayload) Event {
	e := parent
	e.ID, e.ParentID, e.Sequence = eventID(e.Scope, sequence), parent.ID, sequence
	e.ActorID, e.Engine, e.Kind, e.Payload = actor, engine, kind, payload
	return e
}

// A transfer identifies the item in Target and its new parent in HolderID or Destination.
type EventPayload struct {
	Pet               *Pet `json:",omitempty"`
	Delta             int64
	Stream            string
	Value             uint64
	Destination       CellPosition    `json:",omitzero"`
	Target            string          `json:",omitempty"`
	HolderID          string          `json:",omitempty"`
	Shop              string          `json:",omitempty"` // The shop something was bought at (shops.go).
	ItemID            string          `json:",omitempty"` // The cutting produced when Target is harvested.
	Address           string          `json:",omitempty"`
	Body              string          `json:",omitempty"`
	LetterSequence    uint64          `json:",omitempty"` // Original posting for a read, delivery, or reply.
	Call              DialedLine      `json:",omitzero"`
	PersonDetail      string          `json:",omitempty"` // Distinguishing detail actually seen during an examination.
	EndurancePractice bool            `json:",omitempty"`
	ReliefStarted     bool            `json:",omitempty"`
	Felt              FeltChange      `json:",omitempty"` // How the speaker's feelings changed because of how this line was received.
	Expression        string          `json:",omitempty"` // The change in Target's face an onlooker saw.
	Blow              *Blow           `json:",omitempty"` // An attack by the brawler's rules (brawl.go).
	Shadow            *ShadowEvidence `json:",omitempty"` // Developer evidence only.
	Dialogue          Exchange        `json:",omitzero"`
	Sound             PerceptionKind  `json:",omitempty"`
	StealthPractice   string          `json:",omitempty"` // First qualifying reach from the floor or a container.
	MakingPractice    bool            `json:",omitempty"`
	WorkHelped        string          `json:",omitempty"` // The worker a knead helped (lend_a_hand.go).
	Task              string          `json:",omitempty"` // The workplace task done, by action (work.go).
	Reward            string          `json:",omitempty"` // What the recipient of a give handed back for it.
	Errand            string          `json:",omitempty"` // The request a give brought what was asked for (changes.go).
	Goal              string          `json:",omitempty"` // The life goal that came true (goals.go).
	Batch             int             `json:",omitempty"` // How a batch of bread turned out (work_outcomes.go).
	Die               int             `json:",omitempty"` // The die a mini-game stood for, when one was played (care.go).
	Reading           *MirrorReading  `json:",omitempty"` // What the user of a mirror saw of themselves.
	Euchre            *EuchreTable    `json:",omitempty"` // A card game after this step, when one is being played (cards.go).
	Bridge            *BridgeTable    `json:",omitempty"` // A game of bridge after this step (bridge.go).
	Occasion          *HobbyOccasion  `json:",omitempty"` // A performance after this step (hobby_show.go).
	Football          *Kickabout      `json:",omitempty"` // A kickabout after this step (football.go).
	Cricket           *CricketMatch   `json:",omitempty"` // A game of cricket after this step (cricket.go).
	Contest           *Contest        `json:",omitempty"`
	Poker             *HoldemTable    `json:",omitempty"` // A hand of poker after this step (holdem.go).
	Dominoes          *DominoGame     `json:",omitempty"` // A game of dominoes after this step (dominoes.go).
	Bingo             *BingoNight     `json:",omitempty"` // The bingo evening after this step (bingo.go).
	Meeting           *CouncilMeeting `json:",omitempty"` // The council's meeting after this step (council_meeting.go).
	Ruin              *Ruin           `json:",omitempty"` // A building being taken down, as this go leaves it (building_ruin.go).
	Hands             string          `json:",omitempty"` // Who lent a hand pulling a building down, by ID (building_down_help.go).
	Woken             string          `json:",omitempty"` // Who the noise of it woke, by ID (building_noise.go).
	Extras            *HomeExtras     `json:",omitempty"` // What's been added to a home, as this go leaves it (building_extras.go).
	Council           *Council        `json:",omitempty"` // The council, when a meeting has changed it.
	Shift             *ShiftMoment    `json:",omitempty"` // Something that passed between two on shift (shift_moments.go).
	Seat              *CouncilMatter  `json:",omitempty"` // A council seat just settled, who stood and who took it (council_seat.go).
	Viewers           string          `json:",omitempty"` // Who saw this person where they met and knows them, space-separated (faces_met.go).
	Quiet             bool            `json:",omitempty"` // A deft hand set the dropped item down without its sound.
	Verdict           string          `json:",omitempty"` // How an accusation turned out (accuse.go).
	Victim            string          `json:",omitempty"` // Who was hurt in a fight someone was taken away for (arrest.go).
}

type requestKey struct{ actorID, requestID string }

// CommandInput preserves the player's noun phrases and one-based answers for
// a reference proposal. The simulation replays the resolved proposal itself.
type CommandInput struct {
	Target          string `json:"target"`
	Container       string `json:"container,omitempty"`
	TargetChoice    int    `json:"target_choice,omitempty"`
	ContainerChoice int    `json:"container_choice,omitempty"`
	LineChoice      int    `json:"line_choice,omitempty"`
}

type Receipt struct {
	Proposal Proposal
	Result   Result
	Input    *CommandInput `json:"input,omitempty"`
}

// AcceptedFor checks that this receipt belongs to the requested workplace observer.
func (r *Receipt) AcceptedFor(scope Scope, actor, request string) bool {
	return r != nil && r.Proposal.Scope == scope && r.Proposal.RequestID == request &&
		r.Result.Status == "accepted" && r.Result.RequestID == request &&
		r.Result.Observation.Scope == scope && r.Result.Observation.ObserverID == actor
}

// Coordinator serializes submissions and owns a timeline's in-memory state.
type Coordinator struct {
	mu       sync.Mutex
	scope    Scope
	clock    *Timeline
	town     *Town
	events   []Event
	receipts map[requestKey]*Receipt
}

func validID(id string) bool { return id != "" && utf8.ValidString(id) }

func (s Scope) Valid() bool { return validID(s.WorldID) && validID(s.TimelineID) }

func NewCoordinator(scope Scope, seed int64) (*Coordinator, error) {
	if !scope.Valid() {
		return nil, fmt.Errorf("world and timeline IDs must be nonempty UTF-8")
	}
	return &Coordinator{scope: scope, clock: NewTimeline(seed), receipts: make(map[requestKey]*Receipt)}, nil
}

// Town returns the live town for terminal wording. The caller must not mutate it.
func (c *Coordinator) Town() *Town {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town
}

// History returns a detached copy for diagnostics.
func (c *Coordinator) History() []Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.events)
}

// Submit binds the actor from the caller's context. A committed request can
// be retried after later submissions and still returns its original result.
func (c *Coordinator) Submit(actorID string, p Proposal) Result {
	return c.SubmitTurn(actorID, p).Result
}

// Turn carries the receipt result and the live actor view from the same commit.
// A retry supplies the original result with an empty scene.
type Turn struct {
	Result
	Scene    Scene
	Repeated bool
}

func (c *Coordinator) SubmitTurn(actorID string, p Proposal) Turn {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := requestKey{actorID, p.RequestID}
	result, step := (State{Clock: c.clock, Town: c.town}).Resolve(c.scope, uint64(len(c.events)), actorID, p, c.receipts[key])
	turn := Turn{Repeated: step == nil && result.Status == "accepted"}
	if step != nil {
		turn.Scene = step.Scene
		c.clock = step.Clock
		c.town = step.Town
		c.events = append(c.events, step.Events...)
		c.receipts[key] = &Receipt{Proposal: p, Result: result}
	}
	result.Observation.Targets = slices.Clone(result.Observation.Targets)
	result.Observation.Heard = slices.Clone(result.Observation.Heard)
	result.Observation.Plants = maps.Clone(result.Observation.Plants)
	result.Observation.Landmarks = maps.Clone(result.Observation.Landmarks)
	turn.Result = result
	if step != nil && step.Town != nil {
		turn.Scene.Observation = result.Observation
	}
	return turn
}

// State is the authoritative simulation state at one point in a timeline.
type State struct {
	Clock *Timeline
	Town  *Town
}

// Transition holds the staged state and events for a single commit.
type Transition struct {
	State
	Scene  Scene
	Events []Event
}

// Resolve stages a Phase 1 fixture command. A nil transition denotes
// a rejection or an identical retry. Callers publish only after commit.
func Resolve(scope Scope, clock *Timeline, lastSequence uint64, actorID string, p Proposal, saved *Receipt) (Result, *Transition) {
	return (State{Clock: clock}).Resolve(scope, lastSequence, actorID, p, saved)
}

func (s State) Resolve(scope Scope, lastSequence uint64, actorID string, p Proposal, saved *Receipt) (Result, *Transition) {
	clock, town := s.Clock, s.Town
	result := Result{Version: contractVersion, RequestID: p.RequestID}
	reject := func(code, message string) Result {
		result.Status, result.Code, result.Message = "rejected", code, message
		return result
	}
	if p.Version != contractVersion {
		return reject("unsupported_version", "Unsupported action version."), nil
	}
	if !scope.Valid() || p.Scope != scope || !validID(actorID) || !validID(p.RequestID) ||
		clock == nil || (town != nil && town.WorldID != scope.WorldID) {
		return reject("invalid_request", "Invalid request context."), nil
	}
	if p.Observed != (NameBindings{}) && (!p.ByName || p.Observed.Target == "" || p.Args.Target == "" ||
		(p.Observed.Container != "" && p.Action != ActionPut && p.Action != ActionGive && p.Action != ActionGift && p.Action != ActionSell)) { // Giving names the recipient as the container.
		return reject("invalid_request", "Invalid observed targets."), nil
	}
	if saved != nil {
		original := saved.Proposal
		// A retry can arrive from a later view. Explicit numbered selections
		// are reference proposals, whose arguments must still match exactly.
		original.Observed, p.Observed = NameBindings{}, NameBindings{}
		if original != p {
			return reject("request_conflict", "That request ID was already used for a different action."), nil
		}
		return saved.Result, nil
	}
	if town == nil && (p.Action != "fixture_step" || p.ByName || !validID(p.Args.Stream) || p.Args != (ActionArgs{Stream: p.Args.Stream})) {
		return reject("invalid_request", "Expected a fixture step with a named stream."), nil
	}
	if town != nil && p.Action == ActionCarryOn {
		return s.carryOn(scope, lastSequence, actorID, p, result) // carry_on.go
	}
	if town != nil && p.Action == ActionTurnBack {
		return s.turnBack(scope, lastSequence, actorID, p, result) // rewind.go
	}
	next := *clock
	next.draws = maps.Clone(clock.draws)
	if err := next.Advance(1); err != nil {
		return reject("resolution_failed", "The fixture could not advance."), nil
	}
	var nextTown *Town
	var primary spatialEffect
	var engine, kind, message string
	var payload EventPayload
	if town == nil {
		value, err := next.Draw(p.Args.Stream)
		if err != nil {
			return reject("resolution_failed", "The fixture could not draw a value."), nil
		}
		engine, kind, message = "fixture", "stream_drawn", "The fixture advanced."
		payload = EventPayload{Stream: p.Args.Stream, Value: value}
	} else {
		var failure *actionFailure
		resolving := *town
		resolving.now = next.Tick()
		primary, failure = resolving.resolveSpatial(actorID, p)
		if failure != nil {
			return reject(failure.code, failure.message), nil
		}
		staged := *town
		staged.Entities = maps.Clone(town.Entities)
		staged.Notebooks = maps.Clone(town.Notebooks)
		staged.Letters = slices.Clone(town.Letters)
		nextTown = &staged
		engine, kind, payload, message = "spatial", primary.kind, primary.payload, primary.message
	}
	advanced := Event{Scope: scope, ID: eventID(scope, lastSequence+1), Sequence: lastSequence + 1,
		Tick: next.Tick(), Version: contractVersion, RequestID: p.RequestID, ActorID: actorID,
		Engine: engine, Kind: "tick_advanced", PayloadVersion: 1, Payload: EventPayload{Delta: 1}}
	events := []Event{advanced, advanced.child(advanced.Sequence+1, actorID, engine, kind, payload)}
	result.Status = "accepted"
	var scene Scene
	if nextTown == nil {
		result.Observation = Observation{Scope: scope, Version: contractVersion, ObserverID: actorID, Text: message}
	} else {
		action := &events[1]
		if err := nextTown.applySpatial(action, primary, &next); err != nil {
			return reject("resolution_failed", "The action could not be completed."), nil
		}
		if action.Kind == "actor_went_out" {
			nextTown.packMeal(actorID, action.Payload.Target, action.Tick, p.Action)
		}
		if nextTown.activity(p.Action).FarFood {
			nextTown.prepareActivity(*action, p.Action)
		}
		nextTown.rememberDeed(town, clock, lastSequence, actorID, p, *action) // rewind.go
		if l := nextTown.Entities[actorID].Loop; action.Kind == "actors_conversed" && l != nil && l.With == action.Payload.Target && loopLine(action.Payload.Dialogue.Statement) {
			result.TalkWith, result.TalkAbout = l.With, loopFirst(l.Kind) // The next turn, first in the talk menu (loops.go).
			if l.Turn >= loopMost {
				result.TalkAbout = SpeechLine{Topic: loopTopic + l.Kind + "/end", Intent: "personal", Tone: "plain"}
			}
		}
		if t := nextTown.Entities[actorID].Thread; action.Kind == "actors_conversed" && t != nil && t.With == action.Payload.Target {
			switch topic := action.Payload.Dialogue.Statement.Topic; {
			case strings.HasPrefix(topic, threadTopic):
				result.TalkWith, result.TalkAbout = t.With, ThreadOnLine // How to lead on, first in the talk menu (threads.go).
			case strings.HasPrefix(topic, threadReplyTopic):
				result.TalkWith, result.TalkAbout = t.With, ThreadLastLine // And the last word.
			}
		}
		residents, heard, err := nextTown.advanceResidents(&next, *action, nextTown.chatListener(actorID, p, next.Tick()))
		if err != nil {
			return reject("resolution_failed", "The resident could not finish the turn."), nil
		}
		events = append(events, residents...)
		nextTown.advanceNeeds(next.Tick())    // needs.go
		nextTown.advanceMemories(next.Tick()) // memories.go
		nextTown.advanceGoals(next.Tick())    // goals.go
		nextTown.workPractice(next.Tick())
		nextTown.workOutcomes(next.Tick())
		nextTown.townChanges(next.Tick())
		events = nextTown.recordChanges(events)
		nextTown.notePlace(actorID)
		if len(nextTown.Letters) > 0 {
			events = nextTown.deliverMail(events)
		}

		events = nextTown.advancePlants(events)

		nextTown.advanceRelief(events)

		nextTown.advanceWeight()
		drift := nextTown.driftMoods() // mood.go
		faces := nextTown.faces()
		// How each looked when the turn began, for the emojis: a line's own
		// blush or bristle has already landed by now, and would otherwise
		// read as a sigh. A mood easing by itself, or worn down by the
		// hour, isn't the line's doing.
		started := town.faces()
		for id, d := range drift {
			if f, ok := started[id]; ok {
				f.mood += d
				started[id] = f
			}
		}
		nextTown.advanceGroupFeelings(events)
		nextTown.advanceEmotionalEndurance(scope, events)
		for id, d := range nextTown.advanceMood(town) {
			if f, ok := started[id]; ok {
				f.mood += d // Tiredness, as drift: not the line's doing.
				started[id] = f
			}
		}
		nextTown.fadeRelationships()
		nextTown.advanceAffection(events)
		nextTown.advanceFeeding(events) // famished.go
		nextTown.advanceTrust(events)
		events = nextTown.noticeExpressions(faces, events)
		events = nextTown.markEmojis(started, events) // emoji.go
		var emoji, textFace string
		if len(events) > 1 && events[1].Kind == "actors_conversed" {
			message = withEmoji(message, events[1].Payload.Dialogue)
			emoji, textFace = events[1].Payload.Dialogue.Emoji, events[1].Payload.Dialogue.Face
		}
		var slipped []string
		events, slipped = nextTown.noticeSlips(events, actorID) // slips.go
		nextTown.advanceGrowth(events)
		nextTown.followTownStory(town, events)
		if !nextTown.spreadCrowd() {
			return reject("movement_blocked", "There isn't room for everyone there."), nil
		} // town_story.go
		if nextTown.firstSights() && len(nextTown.FirstSeen[actorID]) == 0 {
			// The view before a first turn was seen too (first_sight.go).
			if before, err := town.observe(scope, actorID, nil); err == nil {
				nextTown.noteSeen(actorID, before.Targets, next.Tick()-1)
			}
		}
		scene, err = (State{Clock: &next, Town: nextTown}).Scene(scope, actorID)
		if err != nil {
			return reject("resolution_failed", "You cannot observe your surroundings."), nil
		}
		nextTown.noteSeen(actorID, scene.Targets, next.Tick()) // first_sight.go
		var soundLines []string
		for _, sound := range heard {
			nextTown.answerAlarm(sound, next.Tick()) // An officer hears a shout for help (alarm.go).
			if sound.listener == actorID {
				scene.Heard = append(scene.Heard, sound.kind)
				soundLines = append(soundLines, nextTown.perceptionDescription(sound.kind))
			}

			memory := sound.cause.child(events[len(events)-1].Sequence+1, sound.listener, "perception", "sound_heard", EventPayload{Sound: sound.kind})
			events = append(events, memory)
			nextTown.appendSighting(sound.listener, NotebookEntry{Tick: memory.Tick, SourceSequence: memory.Sequence, Action: ActionListen, Sound: sound.kind})
		}
		if len(soundLines) != 0 {
			if p.Action != ActionListen {
				soundLines = append([]string{message}, soundLines...)
			}
			message = strings.Join(soundLines, "\n")
		}
		if p.Action == ActionListen {
			for _, line := range nextTown.quietSounds(actorID, next.Tick()) { // Listening closely (quiet_sounds.go).
				message += "\n" + line
			}
		}
		result.Remembered = nextTown.recallOnMeeting(actorID, scene, next.Tick()) // remember.go
		result.StoryPull = nextTown.feelStoryPull(actorID, next.Tick())           // pull.go
		nextTown.noteVoice(actorID, next.Tick())                                  // voice.go
		for _, liar := range slipped {
			message += "\n" + nextTown.slipLine(liar) // A liar's face slipping, seen (slips.go).
		}
		result.Observation = scene.Observation
		scene.ActionTarget = primary.payload.Target
		// The notebook records visibility at the instant of each effect, even
		// if a later effect moves its subject out of the final scene.
		for _, entry := range nextTown.Notebooks[actorID][len(town.Notebooks[actorID]):] {
			if entry.Action != ActionSpeak && entry.Action != ActionListen {
				scene.Witnessed = append(scene.Witnessed, nextTown.witnessedAction(entry))
			}
		}
		if beat := nextTown.backToWork(scope, actorID, town, next.Tick()); beat != "" {
			// Moving on from a talk, told right after what you did (connected_beats.go).
			first, rest, more := strings.Cut(message, "\n")
			message = first + "\n" + beat
			if more {
				message += "\n" + rest
			}
		}
		result.Message = message
		if emoji != "" && strings.Contains(message, emoji) {
			result.Emoji, result.Face = emoji, textFace
		}
		if line := nextTown.famishedLine(actorID, next.Tick()); line != "" {
			result.Message += "\n" + line // Days without food, in everything (famished.go).
		}
		for _, e := range events {
			if d, _ := nextTown.deathOf(e.Payload.Target); e.Kind == BodyComeAcross && e.ActorID == actorID && d.CrimeTick != next.Tick() { // Not if they watched it happen.
				result.Message += "\n" + nextTown.comeAcrossMessage(e.Payload.Target) // body_found.go
			}
			if e.Kind != "body_found" {
				continue
			}
			if line := nextTown.passingNews(actorID, e.ActorID); line != "" {
				result.Message += "\n" + line // passing.go
			} else if m := nextTown.Mystery; m != nil && m.Victim == e.ActorID && nextTown.FoundLine() != "" {
				result.Message += "\n" + nextTown.foundLineFor(actorID) // News the whole town hears (crime.go).
			}
		}
		if news := nextTown.mysteryNews(town, actorID); news != "" {
			result.Message += "\n" + news // How the mystery ended with the law (mystery_law.go).
		}
		for _, e := range events {
			if e.ActorID == actorID && e.Payload.Felt != "" {
				result.Message += "\n" + e.Payload.Felt.Line()
			}
			if e.Kind == "letter_delivered" && e.ActorID == actorID {
				result.Message += "\nA letter arrives for you."
			}
		}
		interrupted, fought := false, false
		stopped := func(by, line string) { scene.Interrupted = append(scene.Interrupted, Interruption{By: by, Line: line}) } // interruption.go
		spoken := func(who, line string) {
			scene.Interrupted = append(scene.Interrupted, Interruption{By: StoppedByPerson, Line: line, Who: who})
		}
		asked := func(who, line string) {
			scene.Interrupted = append(scene.Interrupted, Interruption{By: StoppedByPerson, Line: line, Who: who, NeedsReply: true})
		}
		overheard := 0
		for _, e := range events {
			if e.Kind == "actor_attacked" { // fight.go
				fought = fought || e.ActorID == actorID || e.Payload.Target == actorID
				switch {
				case e.Payload.Target == actorID:
					interrupted = true
					line := nextTown.struckMessage(e)
					result.Message += "\n" + line
					stopped(StoppedByDanger, line)
				case e.ActorID != actorID && scene.hasTarget(e.ActorID) && scene.hasTarget(e.Payload.Target):
					result.Message += "\n" + nextTown.seenFightMessage(e)
				}
			}
			if e.Kind == "bout_blow" { // brawl_ring.go
				switch {
				case e.Payload.Target == actorID:
					fought = true
					result.Message += "\n" + nextTown.struckMessage(e)
				case e.ActorID == actorID:
					fought = true
				case scene.hasTarget(e.ActorID) && scene.hasTarget(e.Payload.Target):
					result.Message += "\n" + nextTown.seenFightMessage(e)
				}
			}
			if line := nextTown.robbedTold(actorID, scene.hasTarget(e.ActorID), e); line != "" {
				result.Message += "\n" + line // brawl_town.go
				if e.Payload.Target == actorID {
					interrupted = true
					stopped(StoppedByDanger, line)
				}
			}
			if line := nextTown.pickedTold(actorID, scene.hasTarget(e.ActorID), e); line != "" {
				result.Message += "\n" + line // brawl_pockets.go
				if e.Payload.Target == actorID {
					interrupted = true
					stopped(StoppedByDanger, line)
				}
			}
			if line := nextTown.glassesTold(actorID, e); line != "" {
				result.Message += "\n" + line // glasses.go
			}
			if line := nextTown.leanedTold(actorID, scene.hasTarget(e.ActorID), e); line != "" {
				result.Message += "\n" + line // brawl_rackets.go
			}
			if line := nextTown.forcedTold(actorID, scene.hasTarget(e.ActorID), e); line != "" {
				result.Message += "\n" + line // brawl_burglars.go
			}
			if line := cmp.Or(nextTown.partTold(actorID, e), nextTown.ruinSeen(actorID, e)); line != "" {
				result.Message += "\n" + line // building_parts.go
			}
			if line := nextTown.chestTold(actorID, e); line != "" {
				result.Message += "\n" + line // brawl_chests.go
			}
			if line := nextTown.brawlWitness(actorID, scene.hasTarget(e.ActorID), e); line != "" {
				result.Message += "\n" + line // A guard, a power or a mending spell (brawl_magic.go).
			}
			if e.Kind == "officer_shaken_off" && (e.Payload.Target == actorID || scene.hasTarget(e.ActorID)) { // brawl.go
				line := nextTown.shakenOffLine(e, actorID)
				result.Message += "\n" + line
				if e.Payload.Target == actorID {
					interrupted = true
					stopped(StoppedByDanger, line)
				}
			}
			if e.Kind == "actor_arrested" { // arrest.go
				switch {
				case e.Payload.Target == actorID:
					interrupted = true
					line := nextTown.arrestMessage(e)
					if nextTown.Keepsake != "" {
						line += " " + nextTown.offerLine() // rewind.go
					}
					result.Message += "\n" + line
					stopped(StoppedByDanger, line)
				case slices.ContainsFunc(nextTown.Notebooks[actorID], func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence && n.Action == SightArrest }):
					result.Message += "\n" + nextTown.arrestSeenMessage(e)
				}
			}
			if e.Kind == BodyBuried && slices.ContainsFunc(nextTown.Notebooks[actorID], func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence && n.Action == SightBurial }) {
				result.Message += "\n" + nextTown.buriedSeenMessage(e) // funeral.go
			}
			if e.Kind == BodyToGraveyard && e.ActorID != actorID && scene.hasTarget(e.ActorID) {
				result.Message += "\n" + nextTown.toGraveyardSeenMessage(e) // funeral.go
			}
			if e.Kind == BodyCarried && slices.ContainsFunc(nextTown.Notebooks[actorID], func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence && n.Action == SightCarried }) {
				result.Message += "\n" + nextTown.carriedSeenMessage(e) // laying_out.go
			}
			if e.Kind == "forms_practised" && e.ActorID != actorID && slices.ContainsFunc(nextTown.Notebooks[actorID], func(n NotebookEntry) bool { return n.SourceSequence == e.Sequence && n.Action == SightForms }) {
				result.Message += "\n" + nextTown.formsSeenMessage(e) // master.go
			}
			if e.Kind == "officer_came" && e.Payload.Target != actorID && scene.hasTarget(e.ActorID) && scene.hasTarget(e.Payload.Target) {
				result.Message += "\n" + nextTown.officerSeenMessage(e) // fight.go
			}
			if e.Kind == "officer_came" && e.Payload.Target == actorID {
				interrupted = true
				result.Message += "\n" + e.Payload.Body // alarm.go
				stopped(StoppedByDanger, e.Payload.Body)
			}
			if e.Payload.Target == actorID && (e.Kind == CameToSee || e.Kind == "actors_conversed" && (e.Payload.Verdict == seekForChat || e.Payload.Verdict == seekForSorry || e.Payload.Verdict == seekForOwed)) {
				interrupted = true
				result.Message += "\n" + e.Payload.Body // Someone came to see them (seek.go).
				spoken(e.ActorID, e.Payload.Body)
				result.TalkWith, result.TalkAbout = e.ActorID, cameAbout(e.Payload.Verdict)
				if e.Payload.Dialogue.Open {
					result.TalkAbout, _ = nextTown.respondLine(actorID, e.ActorID)
				}
				continue
			}
			if (e.Kind == "walk_ended" || e.Kind == "walk_left" || e.Kind == "run_ended") && e.Payload.Target == actorID {
				interrupted = interrupted || e.Kind == "walk_ended" // Someone leaving doesn't stop the rest.
				result.Message += "\n" + e.Payload.Body             // walk_together.go
			}
			if e.Kind == "promise_settled" && e.Payload.Body != "" && e.ActorID == actorID {
				interrupted = true
				result.Message += "\n" + e.Payload.Body // A meeting promised, kept or not (promises.go).
			}
			if e.Kind == "hobby_shared" && e.Payload.Body != "" && (e.ActorID == actorID || e.Payload.Target == actorID) {
				interrupted = true
				result.Message += "\n" + e.Payload.Body // A hobby kept, or missed (hobby_share.go).
			}
			if (e.Kind == "hobby_shown" || e.Kind == "hobby_missed") && e.Payload.Body != "" && (e.ActorID == actorID || e.Payload.Target == actorID) {
				interrupted = true
				result.Message += "\n" + e.Payload.Body // A performance kept, or missed (hobby_show.go).
				if line := nextTown.showPaidLine(actorID, e); line != "" {
					result.Message += "\n" + line // hobby_earnings.go
				}
			}
			if line := nextTown.buskLine(actorID, e, e.Payload.Target == actorID || scene.hasTarget(e.ActorID)); line != "" {
				result.Message += "\n" + line // busking.go
			}
			if line := nextTown.doorLine(actorID, e); line != "" {
				interrupted = true // Theirs to answer (door_knock.go).
				result.Message += "\n" + line
				stopped(StoppedByCall, line)
			}
			if line, asks := nextTown.musicPassedLine(actorID, e); line != "" {
				result.Message += "\n" + line // music_passed.go
				if asks {
					interrupted = true // Theirs to answer.
					stopped(StoppedByCall, line)
				}
			}
			if line := nextTown.tipWorkLine(actorID, e); line != "" {
				result.Message += "\n" + line // job_tips.go
			}
			if line, asks := nextTown.shiftTradeLine(actorID, e); line != "" {
				result.Message += "\n" + line // shift_trade.go
				if asks {
					interrupted = true // Theirs to answer.
					stopped(StoppedByCall, line)
				}
			}
			if line := nextTown.singLine(actorID, e); line != "" {
				result.Message += "\n" + line // singing.go
			}
			if line := nextTown.musicOrderLine(actorID, e); line != "" {
				result.Message += "\n" + line // music_orders.go
			}
			if line := nextTown.carriedLine(actorID, e); line != "" {
				result.Message += "\n" + line // carried_music.go
			}
			if line := nextTown.danceOfferLine(actorID, e); line != "" {
				interrupted = true // Theirs to answer (bandstand.go).
				result.Message += "\n" + line
				stopped(StoppedByCall, line)
			}
			if line := nextTown.bandWarnedLine(actorID, e, scene.hasTarget(e.ActorID)); line != "" {
				result.Message += "\n" + line // band_leaving.go
			}
			if line := nextTown.gigLine(actorID, e); line != "" {
				result.Message += "\n" + line // gigs.go
			}
			if line := nextTown.bandLine(actorID, e, scene.hasTarget(e.ActorID)); line != "" {
				result.Message += "\n" + line // bands.go
			}
			if line := nextTown.playDateLine(actorID, e); line != "" {
				interrupted = true // Worth stopping for (meet_to_play.go).
				result.Message += "\n" + line
				stopped(StoppedByCall, line)
			}
			if line := nextTown.cameInLine(actorID, e, scene.hasTarget(e.ActorID)); line != "" {
				result.Message += "\n" + line // playing_together.go
			}
			if line := nextTown.musicNoticedLine(actorID, e); line != "" {
				result.Message += "\n" + line // music_noticed.go
			}
			if e.Kind == "hobby_shown" && e.ActorID != actorID && e.Payload.Target != actorID {
				if line := nextTown.showSeenLine(actorID, e); line != "" {
					result.Message += "\n" + line
				}
			}
			if line := nextTown.euchreHeard(actorID, e); line != "" {
				if e.Payload.Euchre != nil && e.Payload.Euchre.Asked == actorID {
					interrupted = true
					spoken(e.ActorID, line)
				}
				result.Message += "\n" + line // A game watched, or a fourth asked (cards_gather.go).
			}
			if game := e.Payload.Contest; game != nil && primary.kind == "sport_watched" && primary.payload.Body == game.Name && nextTown.seesGame(actorID, *game) {
				result.Message += "\n" + e.Payload.Body
			}
			if e.ActorID != actorID && (e.Kind == "yard_mend" || e.Kind == "yard_fixed") && inReach(nextTown.Entities[e.ActorID].Placement.Cell, nextTown.Entities[actorID].Placement.Cell) {
				line := nextTown.phrase("yard-seen", "Someone fits a piece into place.")
				if e.Kind == "yard_fixed" {
					line = nextTown.repairWords("fixed")
				}
				result.Message += "\n" + line
			}
			if e.ActorID == actorID && e.Kind == "notice_finished" {
				result.Message += "\n" + nextTown.phrase("board-finished", "Your last shift is over.")
				interrupted = true
			}
			if e.ActorID == actorID && e.Kind == "ward_recovered" {
				result.Message += "\n" + nextTown.phrase("ward-recovered", "You feel better.")
				interrupted = true
			}
			if e.ActorID == actorID && e.Kind == "practice_bell" {
				result.Message += "\n" + nextTown.phrase("bucket-drill-bell", "The practice bell rings.")
				interrupted = true
			}
			if e.ActorID == actorID && e.Kind == "practice_startled" {
				result.Message += "\n" + nextTown.phrase("bucket-drill-shaken", "The bell startles you.")
			}
			if e.ActorID != actorID && (e.Kind == "bucket_pass" || e.Kind == "bucket_done") && inReach(nextTown.Entities[e.ActorID].Placement.Cell, nextTown.Entities[actorID].Placement.Cell) {
				key := "bucket-drill-seen"
				if e.Kind == "bucket_done" {
					key = "bucket-drill-done"
				}
				result.Message += "\n" + nextTown.phrase(key, "A bucket changes hands.")
			}
			if e.Kind == "tonic_eased" && e.ActorID == actorID {
				result.Message += "\n" + nextTown.phrase("herb-lift", "The weight of the loss feels lighter.")
			}
			if e.Kind == "flower_faded" && e.Payload.HolderID == actorID {
				result.Message += "\n" + nextTown.fillPhrase("flower-fade", "Your {item} has faded.", map[string]string{"item": nextTown.Entities[e.Payload.Target].Name})
			}
			if e.Kind == "item_given" && e.Payload.HolderID == actorID && e.Payload.Body == "gift" {
				id, line := "gift-received", "{who} gives you a {item}. “I saw it and thought of you.”"
				if nextTown.birthdayToday(actorID, e.Tick) {
					id, line = "present-birthday-received", "{who} gives you a {item}. “Happy birthday!”" // presents.go
				}
				result.Message += "\n" + nextTown.fillPhrase(id, line, map[string]string{"who": capitalize(nextTown.theName(e.ActorID)), "item": nextTown.Entities[e.Payload.Target].Name})
				interrupted = true
			}
			if e.Kind == "item_given" && e.Payload.HolderID == actorID && strings.HasPrefix(e.Payload.Body, "flower/") {
				result.Message += "\n" + nextTown.fillPhrase("flower-received", "{who} gives you a {item}.", map[string]string{"who": capitalize(nextTown.theName(e.ActorID)), "item": nextTown.Entities[e.Payload.Target].Name})
				interrupted = true
			}
			if line := nextTown.gardenWitness(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.plotWitness(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.swapWitness(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.showWitness(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.petWitness(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.bugWitness(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if e.Kind == "football_played" {
				if e.Payload.Football != nil && e.Payload.Football.Asked == actorID {
					interrupted = true
				}
				if line := nextTown.footballHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
					if w, ok := nextTown.watchedGame(actorID, e, line); ok {
						scene.Watched = append(scene.Watched, w) // watched_game.go
					}
					result.Message += "\n" + line // A kickabout, seen or heard (football.go).
					if e.Payload.Football.Asked == actorID {
						spoken(e.ActorID, line)
					}
				}
			}
			if e.Kind == "cricket_played" {
				if e.Payload.Cricket != nil && e.Payload.Cricket.Asked == actorID {
					interrupted = true
				}
				if line := nextTown.cricketHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
					if w, ok := nextTown.watchedGame(actorID, e, line); ok {
						scene.Watched = append(scene.Watched, w) // watched_game.go
					}
					result.Message += "\n" + line
					if e.Payload.Cricket.Asked == actorID {
						spoken(e.ActorID, line)
					}
				}
			}
			if line := nextTown.pokerHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.bingoHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if line := nextTown.councilHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // council_meeting.go
			}
			if line := nextTown.siteHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // building_day.go
			}
			if line := nextTown.lessonSeen(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // coaching.go
			}
			if line := nextTown.danceSeen(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // hall_dance.go
			}
			if line := nextTown.starsSeen(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // night_sky.go
			}
			if line := nextTown.firesideSeen(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // fireside.go
			}
			if line := nextTown.swimSeen(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // swimming.go
			}
			if line := nextTown.kitchenSeen(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // council_kitchen.go
			}
			if line := nextTown.wildSeenBy(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // wildlife_watch.go
			}
			if line := nextTown.shiftHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // shift_moments.go
				if x := e.Payload.Shift; x.Kind == "asked" && x.B == actorID {
					interrupted = true
					asked(e.ActorID, line) // A coworker waits on an answer.
				}
			}
			if line := nextTown.talkHeard(actorID, e); line != "" && overheard < overheardMost && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line // Two others talking nearby (overheard_talk.go).
				overheard++
			}
			if line := nextTown.dominoHeard(actorID, e); line != "" && !strings.Contains(result.Message, line) {
				result.Message += "\n" + line
			}
			if e.Kind == "actors_conversed" && e.Payload.Target == actorID {
				switch e.Payload.Dialogue.Statement.Intent {
				case "bond", "personal", "joke", teaseIntent, FreeIntent, WarnIntent, LieIntent, PromiseIntent, gravesideIntent, SecretIntent, TellSecretIntent, letSlipIntent, passLieIntent, missedIntent, askWrongIntent:
					interrupted = true
					line := nextTown.lineAt("social-heard", "", map[string]string{"who": capitalized(nextTown.theName(e.ActorID)), "words": e.Payload.Dialogue.Words}, wordMoment{person: e.ActorID, key: actorID, tick: e.Tick})
					result.Message += "\n" + line
					if x := e.Payload.Dialogue; x.Statement.Intent == "bond" && x.Delivery == "pending" {
						asked(e.ActorID, line)
						result.TalkWith = e.ActorID // The listener chooses from the live replies, including refusal.
						result.TalkAbout = SpeechLine{}
					} else {
						spoken(e.ActorID, line)
					}
					if asksToWalk(e.Payload.Dialogue.Statement.Topic) {
						result.TalkWith, result.TalkAbout = e.ActorID, WalkYesLine
					}
					if e.Payload.Dialogue.Statement.Topic == tellSelf {
						result.TalkWith, result.TalkAbout = e.ActorID, TellThanksLine // telling.go
					}
					if strings.HasPrefix(e.Payload.Dialogue.Statement.Topic, threadTopic) {
						result.TalkWith, result.TalkAbout = e.ActorID, ThreadReplyLine // A thread opened with them, to answer (threads.go).
					}
					if e.Payload.Dialogue.Statement.Topic == loopTopic+"sorry" {
						result.TalkWith, result.TalkAbout = e.ActorID, MakeUpYesLine // Someone says sorry for a row (loops.go).
					}
					if owedLine(e.Payload.Dialogue.Statement) {
						result.TalkWith, result.TalkAbout = e.ActorID, OwedYesLine // Someone comes back to what they said they would: theirs to answer (owed.go).
					}
					if e.Payload.Dialogue.Statement.Topic == dishTopic {
						result.TalkWith, result.TalkAbout = e.ActorID, DishLikedLine // Asked about a meal: theirs to answer (dish_back.go).
					}
					if t := e.Payload.Dialogue.Statement.Topic; t == "feel-back" || t == lookBackTopic {
						result.TalkWith, result.TalkAbout = e.ActorID, FeelBetterLine // Asked after: theirs to answer (feel_back.go).
					}
					if strings.HasPrefix(e.Payload.Dialogue.Statement.Topic, threadBackTopic) {
						result.TalkWith, result.TalkAbout = e.ActorID, ThreadBackLine // Asked whether it happened (threads.go).
					}
				case hobbyAskIntent, hobbyInviteIntent, showAskIntent:
					interrupted = true
					line := nextTown.hobbyHeardLine(e) // They ask, or invite the player (hobby_share.go, hobby_show.go).
					result.Message += "\n" + line
					spoken(e.ActorID, line)
				}
			}
		}
		if d := nextTown.Entities[actorID].DateEvidence; d != nil && d.Tick == next.Tick() && d.Saw {
			result.Message += "\n" + nextTown.dateWords(actorID, "noticed-date", d)
		}
		if line := nextTown.StandingInFight(actorID); (fought || slices.Contains([]string{"actor_defended", "actor_grabbed", "arm_readied", "slop_mended", "magic_changed", "magic_power"}, primary.kind)) && line != "" {
			result.Message += "\n" + line // Their own health, in a fight (brawl.go).
		}
		if d, ok := nextTown.deathOf(actorID); ok && d.CrimeTick == next.Tick() {
			interrupted = true
			result.Message += "\n" + nextTown.CarryOnAsk() // carry_on.go
			stopped(StoppedByDanger, nextTown.CarryOnAsk())
		} else if view, err := nextTown.sightOf(p.Scope, actorID); err == nil {
			if line := nextTown.sinkingTold(actorID, view, next.Tick()); line != "" {
				interrupted = true
				result.Message += "\n" + line // brawl_dying.go
				stopped(StoppedByDanger, line)
			}
		}
		if primary.kind == "item_dropped" {
			if line := nextTown.brokeLine(town, actorID, primary.payload.Target); line != "" {
				result.Message += "\n" + line // condition.go
			}
		}
		if line := nextTown.toothTold(town, actorID); line != "" {
			result.Message += "\n" + line // teeth.go
		}
		if line := nextTown.laundryTold(town, actorID); line != "" {
			result.Message += "\n" + line // laundry.go
		}
		if line := nextTown.stallSold(town, actorID); line != "" {
			result.Message += "\n" + line // market_stall.go
		}
		if line := nextTown.tailTold(actorID, next.Tick()); line != "" {
			interrupted = true
			result.Message += "\n" + line // brawl_tails.go
			stopped(StoppedByPerson, line)
		}
		if line := nextTown.armsTold(actorID, next.Tick()); line != "" {
			interrupted = true
			result.Message += "\n" + line // brawl_arms.go
			stopped(StoppedByPerson, line)
		}
		if line := nextTown.ringTold(actorID, next.Tick()); line != "" {
			interrupted = true
			result.Message += "\n" + line // brawl_ring.go
			stopped(StoppedByPerson, line)
		}
		if line := nextTown.racketTold(actorID, next.Tick()); line != "" {
			interrupted = true
			result.Message += "\n" + line // brawl_rackets.go
			stopped(StoppedByDanger, line)
		}
		if line := nextTown.burgledTold(actorID, next.Tick()); line != "" {
			interrupted = true
			result.Message += "\n" + line // brawl_burglars.go
			stopped(StoppedByDanger, line)
		}
		if line := nextTown.missedTold(actorID, next.Tick()); line != "" {
			interrupted = true
			result.Message += "\n" + line // brawl_pockets.go
			stopped(StoppedByDanger, line)
		}
		if news := nextTown.funeralNews(town, actorID); news != "" {
			result.Message += "\n" + news // After what was seen (funeral.go).
		}
		if line := nextTown.dutyCall(town, actorID); line != "" {
			interrupted = true
			result.Message += "\n" + line // A recruit hears of trouble (join_law.go).
			stopped(StoppedByDuty, line)
		}
		if line := nextTown.showWatched(town, actorID); line != "" {
			interrupted = true
			result.Message += "\n" + line // On the stage in front of them (stage_show.go).
			stopped(StoppedByShow, line)
		}
		for _, e := range residents {
			if e.Kind == "actor_introduced" && e.Payload.Target == actorID {
				interrupted = true
				line := e.Payload.Body
				if line != "" {
					result.TalkWith, result.TalkAbout = e.ActorID, greetingLine
				} else {
					// By name or by role, and in their own pronouns.
					line = capitalize(nextTown.theName(e.ActorID)) + " introduces " + nextTown.pronounReflexive(e.ActorID) + " to you."
				}
				result.Message += "\n" + line
				spoken(e.ActorID, line)
			}
		}
		if line := nextTown.walkRemark(town, actorID, next.Tick()); line != "" {
			result.Message += "\n" + line // Company on the way (walk_together.go).
		}
		result.SelectedTarget = p.Observed.Target
		if p.Action == ActionHarvest {
			result.SelectedTarget = primary.payload.ItemID
		}
		if p.Action == ActionApproach {
			ref := primary.payload.Target
			result.SelectedTarget = ref
			// An addressed introduction leaves the next decision to the walker.
			switch {
			case strings.HasPrefix(ref, squarePrefix): // A square in sight (square_walk.go).
				result.ContinueWalk, result.WalkPaused = nextTown.squareWalkGoesOn(actorID, ref, interrupted, events)
				if result.WalkPaused {
					result.Message += "\n" + nextTown.walkPausedMessage()
				}
			case interrupted:
				result.Message += "\n" + nextTown.walkPausedMessage()
			case !scene.hasTarget(ref):
				result.Message += "\n" + nextTown.walkLostDestinationMessage()
			default:
				dest, _ := nextTown.PositionOf(ref)
				was, _ := town.PositionOf(ref)
				switch {
				case inReach(nextTown.Entities[actorID].Placement.Cell, dest):
					if looks := nextTown.looksUpMessage(scope, actorID, ref); looks != "" {
						result.Message += "\n" + looks // They see you coming (connected_beats.go).
					}
					result.Message += "\n" + nextTown.walkWithinReachMessage(nextTown.nameSeenBy(actorID, ref))
				case dest != was && dest.FloorID == was.FloorID &&
					manhattanDistance(nextTown.Entities[actorID].Placement.Cell, dest) < manhattanDistance(town.Entities[actorID].Placement.Cell, was):
					result.ContinueWalk = true // Following someone on the move, while gaining on them (readable.go).
				case dest != was && dest.FloorID == was.FloorID &&
					manhattanDistance(nextTown.Entities[actorID].Placement.Cell, dest) == manhattanDistance(town.Entities[actorID].Placement.Cell, was):
					result.ContinueWalk = true // Keeping pace with them, while they're in sight (everyday.go).
				case dest != was:
					result.Message += "\n" + nextTown.walkDestinationMovedMessage()
				default:
					result.ContinueWalk = true
				}
			}
		}
		if m := nextTown.Entities[actorID].Comic; m != nil && m.Tick == next.Tick() && m.Reaction != "" {
			result.Message += "\n" + nextTown.socialLine(actorID, actorID, m.Reaction)
		}
		if p.Action == ActionWait {
			noticed, why := nextTown.waitNoticed(town, scope, actorID, events, scene, next.Tick())
			if !noticed {
				result.Message += why
				why = ""
			}
			noticed = noticed || interrupted
			var stop string
			result.ContinueWalk, stop = nextTown.continueWait(p, next.Tick(), noticed, why)
			if stop != "" && !interrupted {
				stop += nextTown.heardWhileWaiting(town, actorID) // What voices stopped it (reread.go).
			}
			result.Message += stop
		}
		if (p.Action == ActionSleep || p.Action == ActionNap || p.Action == ActionToilet || p.Action == ActionWash || p.Action == ActionBathe || p.Action == ActionMirror || p.Action == ActionPlaySong || p.Action == ActionStopSong || p.Action == ActionPlayPiece || p.Action == ActionTake || p.Action == ActionDiscreetTake) && primary.kind == "actor_moved" {
			result.ContinueWalk = !interrupted // On the way to bed: sleep once there (readable.go). The toilet the same.
		} else if nextTown.MinuteClock && nextTown.ClockRules >= longActionsOnTownTime {
			busy, more, stop := nextTown.trackLongAction(town, actorID, p.Action, p.Args.Minutes, next.Tick(), interrupted || nextTown.addressed(actorID, events))
			result.Busy, result.ContinueWalk = busy, result.ContinueWalk || more
			result.Message += stop
		}
		if p.Action == ActionWork && p.Args.Until == "shift" && !interrupted {
			nextTown.continueShift(town, scope, actorID, next.Tick(), events, scene, p.Args.Stream == "auto" || p.Args.Stream == "easy" || p.Args.Stream == "hard", &result)
		}
		if d := p.Args.Direction; p.Action == ActionMove && (d == Up || d == Down) && !interrupted {
			if _, climbed := town.stepFrom(town.Entities[actorID].Placement.Cell, d); !climbed {
				result.ContinueWalk = true // On the way over to an inn's stair (night_rooms.go).
			}
		}
		if bz := nextTown.businessAt(nextTown.Entities[actorID].Placement.Cell); p.Action == ActionGoOut && bz != nil && bz.Upstairs != nil && !interrupted {
			result.ContinueWalk = true // Down from a room at an inn, then out of its door.
		}
		if p.Action == ActionGoField || p.Action == ActionGoSpot || p.Action == ActionGoInto || p.Action == ActionGoHome || p.Action == ActionTravel || p.Action == ActionHike {
			var paused bool
			result.ContinueWalk, paused = nextTown.tripGoesOn(p, actorID, interrupted, events)
			result.WalkPaused = paused
			if paused {
				result.Message += "\n" + nextTown.walkPausedMessage()
			}
			if p.Action == ActionHike && nextTown.Entities[actorID].LostUntil != 0 && town.Entities[actorID].LostUntil == 0 {
				result.ContinueWalk = false // Lost the path: told, and the hiker chooses (hiking.go).
			}
			if p.Action == ActionHike && !result.ContinueWalk && !paused && primary.kind == "actor_moved" {
				if spent := nextTown.hikeSpent(actorID); spent != "" {
					result.Message += "\n" + spent // Worn out short of the end (hiking.go).
				}
			}
		}
		if p.Action == ActionTail { // brawl_tails.go
			result.ContinueWalk = !interrupted && nextTown.Entities[actorID].Tailing != nil && !nextTown.addressed(actorID, events)
		}
		if w := nextTown.Entities[actorID].WalkWith; p.Action == ActionWalkWith && w != nil && !w.Leads && town.Entities[actorID].WalkWith != nil {
			result.ContinueWalk = !interrupted && !nextTown.addressed(actorID, events) // Along with whoever leads.
		}
		if p.Action == ActionEnter {
			result.SelectedTarget = primary.payload.Target
			switch {
			case interrupted:
				result.Message += "\n" + nextTown.walkPausedMessage()
			case nextTown.Entities[actorID].Placement.Cell.FloorID != nextTown.InteriorID:
				result.ContinueWalk = true // On the way to its door; going in is the last step (workplace_floor.go).
			}
		}
	}

	return result, &Transition{State: State{Clock: &next, Town: nextTown}, Scene: scene, Events: events}
}
