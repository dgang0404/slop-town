// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// JournalSpeech preserves the words heard by a participant.
type JournalSpeech struct {
	With         string
	WithRef      string
	Address      string // An address explicitly given to this reader.
	Number       string
	ByPhone      bool
	IStarted     bool
	ToTable      bool   // The reader put the question to everyone at a table.
	Asked        bool   // The opening line was a question. Older saves keep no intent, so the words decide.
	AskedFor     string // The person the reader asked, when someone else answered first.
	Quietly      bool   // The reader asked one person at a table quietly.
	DrewIn       bool   // The reader drew one person at a table into the talk by name.
	CutInOn      string // The person whose talk the reader cut in on.
	Lost         bool   // The cut-in was talked over.
	TalkedOverBy string // The person at the table who talked over the reader's question.
	Complained   bool   // The reader complained to someone at a table.
	HeardOut     bool   // The reader heard out someone at a table who had complained.
	Words, Reply string
	Subject      string // The other person's subject pronoun, in a sized town. Empty keeps they.
}

// JournalEntry holds an actor's own action, audible dialogue, firsthand sightings
// and discoveries in the action's saved observation. Entries are in turn order.
type JournalEntry struct {
	Date           TownDate
	Opening        string             // The line the day opens with, in a town with a narrator (narrator.go).
	Pull           string             // A pull the player feels toward their life goal that morning (goals.go).
	Recap          DayRecap           // On a day's first entry: the day before, looked back on, in the voice it ended in (recap.go).
	Stage          string             // A stage of the play the story resembles, reached on this entry (plays.go).
	Place          JournalObservation // Location stated in the observer's own receipt, when present.
	Conversation   JournalSpeech
	Felt           string // How the reader felt when their line was received, in the past tense.
	Action         ActionKind
	Outcome        string
	WalkEnd        string
	WalkTarget     string
	WalkArrival    ObservedTarget
	ContinueWalk   bool
	IntroducedTo   ObservedTarget
	ExaminedRef    string // Resolved target of the character’s own examination.
	ExaminedDetail string
	OutcomeTarget  string // The action already introduces this object in the journal.
	Witnessed      []WitnessedAction
	Observations   []JournalObservation
	FirstSeen      []Discovery // From this character's saved observation.
	DiscoveryGrid  string      // The same receipt's view at the time of a first sighting.
	LastSeen       []Discovery // Latest recorded view of each target, on the turn it was seen.
}

// Journal reads existing history on demand. Both backends visit committed events
// in sequence and retrieve receipts only for the observer's own accepted turns.
func (b *Town) Journal(scope Scope, actor string, visit func(func(Event) error) error, receipt func(string) (*Receipt, error)) ([]JournalEntry, error) {
	if b == nil || b.WorldID != scope.WorldID || b.Entities[actor].Kind != Actor {
		return nil, fmt.Errorf("no journal for this character")
	}
	var entries []JournalEntry
	var ticks []int64 // Each entry's tick, for the recaps.
	var lastTick int64
	entryAt := func(tick int64) *JournalEntry {
		if len(entries) == 0 || tick != lastTick {
			entries = append(entries, JournalEntry{Date: b.dateAt(tick), Opening: b.DayOpening(tick), Pull: b.DayPull(actor, tick)})
			ticks = append(ticks, tick)
			lastTick = tick
		}
		return &entries[len(entries)-1]
	}
	memory := journalMemory{latest: make(map[string]recordedSighting)}
	sightings := b.Notebooks[actor]
	seenKnocks := make(map[string]bool)
	err := visit(func(e Event) error {
		if e.Scope != scope {
			return fmt.Errorf("mismatched journal history")
		}
		if e.Tick < 0 {
			return fmt.Errorf("invalid journal tick %d", e.Tick)
		}
		if e.Kind == "tick_advanced" {
			clear(seenKnocks)
		}
		if e.Kind == "tick_advanced" && e.ActorID == actor {
			r, err := receipt(e.RequestID)
			if err != nil {
				return err
			}
			if !r.AcceptedFor(scope, actor, e.RequestID) {
				return fmt.Errorf("missing or mismatched journal receipt")
			}
			page := entryAt(e.Tick)
			page.Action = r.Proposal.Action
			if r.Result.Busy {
				page.Action = ActionWait // The minutes after a long action read like time spent waiting.
			}
			message := r.Result.Message
			if page.Action == ActionApproach {
				message, page.WalkArrival = r.Result.SplitWalkArrival()
			}
			outcome, rest, _ := strings.Cut(message, "\n")
			page.Outcome = outcome
			page.WalkTarget, page.ContinueWalk = r.Result.SelectedTarget, r.Result.ContinueWalk
			if page.Action == ActionApproach && !page.ContinueWalk && page.WalkArrival.Ref == "" && rest != "" {
				// The last line records the interruption. Addressed speech
				// has its own event and is included below in the order it was heard.
				page.WalkEnd = rest[strings.LastIndexByte(rest, '\n')+1:]
			}
			page.Place, page.Observations, page.FirstSeen = memory.observe(b, r.Result.Observation, len(entries)-1)
			if len(page.FirstSeen) > 0 {
				page.DiscoveryGrid = r.Result.Observation.Grid
			}
			if page.Action == ActionListen {
				page.Outcome = "" // The journal keeps what the listener perceived that turn.
				if b.ContentVersion < dropSoundContentVersion {
					// Earlier timelines kept journal sounds in the listening receipt.
					for _, sound := range r.Result.Observation.Heard {
						page.Observations = append(page.Observations, JournalObservation{Kind: sound, Text: b.perceptionDescription(sound)})
					}
				}
			}
		}

		if e.ActorID == actor {
			switch e.Kind {
			case "target_examined":
				if person := b.Entities[e.Payload.Target]; person.Kind == Actor {
					page := entryAt(e.Tick)
					page.ExaminedRef, page.ExaminedDetail = e.Payload.Target, e.Payload.PersonDetail
					if b.ContentVersion < landmarkContentVersion {
						// Older examinations kept the visible detail only in the reader's receipt.
						if finding, ok := strings.CutPrefix(page.Outcome, "You find the "+person.Name+" "); ok {
							_, detail, _ := strings.Cut(strings.TrimSuffix(finding, "."), ", ")
							page.ExaminedDetail = detail
						}
					}
				}
			case "letter_posted":
				page := entryAt(e.Tick)
				page.Action = ActionPost
				page.Outcome = "You post a letter to the " + b.Entities[e.Payload.Target].Name + " at " + e.Payload.Address + ". “" + e.Payload.Body + "”"
			case "letter_read":
				page := entryAt(e.Tick)
				page.Action = ActionReadLetter
				page.Outcome = "You read a letter from the " + b.Entities[e.Payload.Target].Name + ". “" + e.Payload.Body + "”"
			case "plant_watered":
				entryAt(e.Tick).OutcomeTarget = e.Payload.Target
			case "plant_harvested":
				entryAt(e.Tick).OutcomeTarget = e.Payload.ItemID
			}
		}
		if e.Kind == "officer_came" && e.Payload.Target == actor {
			page := entryAt(e.Tick) // An officer came to a shout for help (alarm.go).
			reply := b.phrase("law-trouble-nothing", "Nothing, as it turns out.")
			if e.Payload.Verdict == "fight" {
				reply = b.phrase("law-trouble-fight", "There's been a fight.")
			}
			page.Conversation = JournalSpeech{WithRef: e.ActorID, With: b.Entities[e.ActorID].Name, Words: b.phrase("law-trouble-question", "What's the trouble?"),
				Reply: reply, Asked: true, Subject: b.pronounSubject(e.ActorID)}
		}
		if e.Kind == CameToSee && e.Payload.Target == actor {
			page := entryAt(e.Tick) // Someone came to see the reader (seek.go).
			_, said, _ := strings.Cut(e.Payload.Body, "“")
			said, _, _ = strings.Cut(said, "”")
			page.Conversation = JournalSpeech{WithRef: e.ActorID, With: b.Entities[e.ActorID].Name, Words: said,
				Asked: strings.HasSuffix(said, "?"), Subject: b.pronounSubject(e.ActorID)}
		}
		if e.Kind == "actor_released" && e.ActorID == actor {
			page := entryAt(e.Tick) // Out of the cell (arrest.go): a going out, however it was asked for.
			page.Action, page.Outcome = ActionGoOut, b.releasedLine()
		}
		if e.Kind == "actor_arrested" && e.Payload.Target == actor {
			page := entryAt(e.Tick) // Taken away (arrest.go).
			page.Witnessed = append(page.Witnessed, WitnessedAction{Action: SightArrest, Actor: ObservedTarget{Ref: e.ActorID, Name: b.Entities[e.ActorID].Name}, Target: ObservedTarget{Ref: actor}})
		}
		if e.Kind == "actor_attacked" && e.Payload.Target == actor {
			page := entryAt(e.Tick) // A blow at the journal's owner (fight.go).
			seen := WitnessedAction{Action: SightAttack, Actor: ObservedTarget{Ref: e.ActorID, Name: b.Entities[e.ActorID].Name}, Target: ObservedTarget{Ref: actor}}
			if e.Payload.Delta == 0 {
				seen.Action = SightSwing
			}
			page.Witnessed = append(page.Witnessed, seen)
		}
		if (e.Kind == "actors_conversed" || e.Kind == "call_answered") && (e.ActorID == actor || e.Payload.Target == actor) {
			page := entryAt(e.Tick)
			other := e.ActorID
			started := e.ActorID == actor
			if started {
				other = e.Payload.Target
				page.Outcome = "" // The exchange includes the actor's own words.
			}
			words, reply, err := b.exchangeLines(e)
			if err != nil {
				return err
			}
			page.Conversation = JournalSpeech{ByPhone: e.Kind == "call_answered", WithRef: other, With: b.Entities[other].Name, IStarted: started,
				Words: words, Reply: reply, ToTable: e.Payload.Dialogue.Statement.Intent == askTableIntent,
				Asked: strings.HasSuffix(words, "?"), Quietly: e.Payload.Dialogue.Statement.Intent == askQuietlyIntent,
				DrewIn: e.Payload.Dialogue.Statement.Intent == drawInIntent, Lost: e.Payload.Dialogue.Lost,
				Complained: e.Payload.Dialogue.Statement.Intent == complainIntent, HeardOut: e.Payload.Dialogue.Statement.Intent == hearOutIntent}
			if b.sized() {
				page.Conversation.Subject = b.pronounSubject(other)
			}
			if by := e.Payload.Dialogue.TalkedOverBy; by != "" {
				page.Conversation.TalkedOverBy = b.Entities[by].Name
			}
			if on := e.Payload.Dialogue.CutIn; on != "" {
				page.Conversation.CutInOn = b.Entities[on].Name
			}
			if started && e.Payload.Felt != "" {
				page.Felt = e.Payload.Felt.Remembered()
			}
			if asked := e.Payload.Dialogue.AskedFor; asked != "" && started {
				page.Conversation.AskedFor = b.Entities[asked].Name
			}
			if x := e.Payload.Dialogue; x.ContactGiver == other {
				page.Conversation.Address, page.Conversation.Number = x.Address, x.Number
			}
		}
		if e.Kind == "letter_delivered" && e.ActorID == actor {
			page := entryAt(e.Tick)
			page.Observations = append(page.Observations, JournalObservation{Text: "A letter arrived for me."})
		}

		// The notebook retains the first introduction for familiarity. Every
		// introduction addressed to this actor, including a repeat, was audible.
		if e.Kind == "actor_introduced" {
			switch {
			case e.Payload.Target == actor:
				page := entryAt(e.Tick)
				page.Witnessed = append(page.Witnessed, WitnessedAction{
					Action: ActionIntroduce, Actor: ObservedTarget{Ref: e.ActorID, Name: b.Entities[e.ActorID].Name},
				})
			case e.ActorID == actor:
				target := e.Payload.Target
				entryAt(e.Tick).IntroducedTo = ObservedTarget{Ref: target, Name: b.Entities[target].Name}
			}
		}
		if len(sightings) > 0 && sightings[0].SourceSequence == e.Sequence {
			s := sightings[0]
			sightings = sightings[1:]
			if s.Action == ActionListen {
				if b.ContentVersion >= dropSoundContentVersion && !seenKnocks[e.ParentID] {
					// An impact may be heard during another character's turn.
					page := entryAt(e.Tick)
					page.Observations = append(page.Observations, JournalObservation{Kind: s.Sound, Text: b.perceptionDescription(s.Sound)})
				}
			} else if s.Murmur {
				page := entryAt(e.Tick)
				page.Observations = append(page.Observations, JournalObservation{Text: b.murmurWords()})
			} else if s.Confessed != "" && (s.Fragment || s.Aside) {
				page := entryAt(e.Tick)
				page.Observations = append(page.Observations, JournalObservation{Text: b.confessionHeard(s)}) // confide.go
			} else if s.Fragment {
				page := entryAt(e.Tick)
				page.Observations = append(page.Observations, JournalObservation{Text: b.fragmentWords()})
			} else if s.Joined && s.Target != actor && s.Target != s.Subject {
				page := entryAt(e.Tick)
				page.Observations = append(page.Observations, JournalObservation{Text: b.tableWords(s, actor, "")})
			} else if s.Aside {
				page := entryAt(e.Tick)
				page.Observations = append(page.Observations, JournalObservation{Text: b.asideWords(s)})
			} else if s.Overheard {
				page := entryAt(e.Tick)
				text := b.overheardCheckIn(s)
				if own := b.ownAnswerJournal(actor, s); own != "" {
					text = own
				}
				page.Observations = append(page.Observations, JournalObservation{Text: text})
			} else if s.Action == SightExpression {
				page := entryAt(e.Tick)
				page.Observations = append(page.Observations, JournalObservation{Text: b.expressionWords(s)})
			} else if s.Action != ActionIntroduce && s.Action != ActionSpeak {
				page := entryAt(e.Tick)
				page.Witnessed = append(page.Witnessed, b.witnessedAction(s))
				if s.Action == ActionKnock {
					// Seeing the knock tells the whole incident. The sound
					// remains in the notebook for questions about hearing.
					seenKnocks[e.ID] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(sightings) != 0 {
		return nil, fmt.Errorf("missing history for a journal sighting")
	}
	// Targets sharing a final observation keep the same reference order as
	// the saved view. Each entry supplies the setting and date of that view.
	for _, ref := range slices.Sorted(maps.Keys(memory.latest)) {
		last := memory.latest[ref]
		page := &entries[last.page]
		page.LastSeen = append(page.LastSeen, b.locatedDiscovery(last.target, last.description, last.place))
	}
	if b.recaps() && len(entries) > 0 {
		// Each day that has ended is looked back on as the next one begins (recap.go).
		story, err := b.Story(actor, visit)
		if err != nil {
			return nil, err
		}
		for i := 1; i < len(entries); i++ {
			if day := townDay(ticks[i-1]); townDay(ticks[i]) != day {
				entries[i].Recap = DayRecap{Lines: b.dayRecap(actor, story, day), Voice: b.Entities[actor].DayVoices[day]}
			}
		}
		// The play the story resembles: a chapter for each stage reached, and
		// its lines to open the days after (plays.go).
		beats, err := b.Beats(actor, visit)
		if err != nil {
			return nil, err
		}
		if play, ok := b.playOf(actor, beats); ok {
			for stage, tick := range play.Reached {
				if i := slices.IndexFunc(ticks, func(t int64) bool { return t >= tick }); i >= 0 {
					entries[i].Stage = b.playStageTitle(play.Play, stage)
				}
			}
			for i := range entries {
				if entries[i].Opening == "" {
					continue
				}
				if line := b.playOpening(play, ticks[i]); line != "" {
					entries[i].Opening = line
				}
			}
		}
	}
	return entries, nil
}

type recordedSighting struct {
	page        int
	target      ObservedTarget
	description string
	plant       PlantCondition
	place       PerceptionKind
}

type journalMemory struct {
	latest map[string]recordedSighting
	self   []string
}

// A version-one receipt pairs its ordered selectable targets with one visible
// description each. Preserve the wording and location the observer saw then.
func (m *journalMemory) observe(b *Town, v Observation, page int) (place JournalObservation, observations []JournalObservation, firstSeen []Discovery) {
	location, details, _ := strings.Cut(v.Text, "\n")
	place = b.personalObservation(location)
	var self, descriptions []string
	for line := range strings.SplitSeq(details, "\n") {
		if b.isForSaleLine(line) {
			continue // Prices are for the moment, not the journal (shops.go).
		}
		if strings.HasPrefix(line, "You see the ") || strings.HasPrefix(line, "You carry the ") ||
			strings.HasPrefix(line, "You see a ") || strings.HasPrefix(line, "You see an ") { // A first sight (first_sight.go).
			descriptions = append(descriptions, line)
		} else if len(descriptions) == 0 && line != "" {
			// Personal sensations precede the visible targets.
			self = append(self, line)
			if !slices.Contains(m.self, line) {
				observations = append(observations, b.personalObservation(line))
			}
		}
	}
	m.self = self
	for i, target := range v.Targets {
		var description string
		if len(descriptions) == len(v.Targets) {
			description = descriptions[i]
		}
		previous, seen := m.latest[target.Ref]
		condition := v.Plants[target.Ref]
		if !seen {
			firstSeen = append(firstSeen, b.locatedDiscovery(target, description, v.Landmarks[target.Ref]))
		} else if condition == newLeaves && previous.plant != newLeaves {
			observations = append(observations, JournalObservation{Text: b.journalPlantNewLeaves(target.Name)})
		} else if condition == clippedStems && previous.plant != clippedStems {
			observations = append(observations, JournalObservation{Text: b.journalPlantClippedStems(target.Name)})
		}
		m.latest[target.Ref] = recordedSighting{page: page, target: target, description: description, plant: condition, place: v.Landmarks[target.Ref]}
	}
	return place, observations, firstSeen
}

func (b *Town) witnessedAction(s NotebookEntry) WitnessedAction {
	w := WitnessedAction{Action: s.Action, Actor: ObservedTarget{Ref: s.Subject, Name: b.Entities[s.Subject].Name}}
	if s.Target != "" {
		w.Target = ObservedTarget{Ref: s.Target, Name: b.Entities[s.Target].Name}
	}
	if s.Container != "" {
		w.Container = ObservedTarget{Ref: s.Container, Name: b.Entities[s.Container].Name}
	}
	if b.sized() {
		w.PronounSubject = b.pronounSubject(s.Subject)
		w.PronounObject = b.pronounObject(s.Subject)
		w.PronounPossessive = b.pronounPossessive(s.Subject)
	}
	return w
}

func (c *Coordinator) Journal(actor string) ([]JournalEntry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	visit := func(record func(Event) error) error {
		for _, e := range c.kept() {
			if err := record(e); err != nil {
				return err
			}
		}
		return nil
	}
	return c.town.Journal(c.scope, actor, visit, func(request string) (*Receipt, error) {
		return c.receipts[requestKey{actor, request}], nil
	})
}
