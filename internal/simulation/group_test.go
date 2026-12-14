// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"strings"
	"testing"
)

func TestFreshTownCheckInIsOverheard(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.ContentVersion < groupConversationVersion {
		t.Fatalf("new practice town is content %d", c.town.ContentVersion)
	}
	const baker, porter, player = "town/baker", "town/porter", "town/player"
	spot := c.town.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := c.town.Entities[id]
		actor.Placement = spot
		c.town.Entities[id] = actor
	}
	if r := c.Submit(baker, spatialProposal(c, "check-in", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" {
		t.Fatal(r)
	}
	var overheard bool
	for _, note := range c.town.Notebooks[player] {
		if note.Overheard && note.Subject == baker && note.Target == porter {
			overheard = true
		}
	}
	if !overheard {
		t.Fatal(c.town.Notebooks[player])
	}
}

func TestBystanderRemembersAVisibleCheckIn(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	b.ContentVersion = groupConversationVersion
	const baker, porter, player = "town/baker", "town/porter", "town/player"
	spot := b.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := b.Entities[id]
		actor.Placement = spot
		b.Entities[id] = actor
	}
	event := Event{Scope: scope, Tick: 2, Sequence: 4, Kind: "actors_conversed", ActorID: baker,
		Payload: EventPayload{Target: porter, Dialogue: Exchange{Condition: doingFine}}}
	b.recordWitnesses(event)
	notes := b.Notebooks[player]
	if len(notes) != 1 || !notes[0].Overheard || notes[0].Subject != baker || notes[0].Target != porter || notes[0].Condition != doingFine {
		t.Fatal(notes)
	}
	if err := b.validateNotebooks(event.Tick); err != nil {
		t.Fatal(err)
	}
	pages, err := b.Journal(scope, player, func(yield func(Event) error) error { return yield(event) }, func(string) (*Receipt, error) { return nil, nil })
	if err != nil || len(pages) != 1 || len(pages[0].Observations) != 1 ||
		!strings.Contains(pages[0].Observations[0].Text, "I heard the baker check in on the porter") {
		t.Fatal(pages, err)
	}
	view, err := b.Observe(scope, baker)
	if err != nil {
		t.Fatal(err)
	}
	asked, fail := b.speak(view, player, SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"})
	if fail != nil || !strings.Contains(asked.message, "I heard you check in on the porter. They said they felt fine.") {
		t.Fatal(asked, fail)
	}

	away := b.Entities[player]
	away.Placement = b.Entities["town/door"].Placement
	away.Placement.Cell.X = 0
	b.Entities[player] = away
	b.Notebooks[player] = nil
	b.recordWitnesses(event)
	if len(b.Notebooks[player]) != 0 {
		t.Fatal("a bystander out of sight remembered the check-in", b.Notebooks[player])
	}

	b.ContentVersion = conversationContentVersion
	b.Entities[player] = SpatialEntity{Name: "player", Kind: Actor, Placement: spot}
	b.Notebooks = nil
	b.recordWitnesses(event)
	if len(b.Notebooks[player]) != 0 {
		t.Fatal("older towns recorded an overheard check-in")
	}
}

func TestParticipantConfirmsWhatTheBystanderHeard(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	b.ContentVersion = groupConversationVersion
	const baker, porter, player = "town/baker", "town/porter", "town/player"
	spot := b.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := b.Entities[id]
		actor.Placement = spot
		b.Entities[id] = actor
	}
	event := Event{Scope: scope, Tick: 1, Sequence: 1, Kind: "actors_conversed", ActorID: baker,
		Payload: EventPayload{Target: porter, Dialogue: Exchange{Condition: doingFine}}}
	b.recordWitnesses(event)
	ask := SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: player, Speech: ask})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard you check in on the porter. They said they felt fine.") {
		t.Fatal(r)
	}
	b = c.town
	heard := b.Entities[player]
	heard.Placement = b.Entities[baker].Placement
	b.Entities[player] = heard
	hearsay := SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}
	if r := c.Submit(player, spatialProposal(c, "hearsay", ActionSpeak, ActionArgs{Target: baker, Speech: hearsay})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You told me you heard me check in on the porter. They said they felt fine.") {
		t.Fatal(r)
	}
	b = c.town
	heard = b.Entities[player]
	heard.Placement = b.Entities[baker].Placement
	b.Entities[player] = heard
	choices, err := c.DialogueChoices(baker, player)
	if err != nil {
		t.Fatal(err)
	}
	var confirm SpeechLine
	for _, choice := range choices {
		if choice.Words == "So you heard me check in on the porter?" {
			confirm = choice.Line
		}
	}
	if confirm.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(baker, spatialProposal(c, "confirm", ActionSpeak, ActionArgs{Target: player, Speech: confirm})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "Yes. I heard you check in on the porter. They said they felt fine.") {
		t.Fatal(r)
	}
	b = c.town
	beside := b.Entities[porter]
	beside.Placement = b.Entities[baker].Placement
	b.Entities[porter] = beside
	const passed = "The player told me they heard me check in on you. They said they felt fine."
	choices, err = c.DialogueChoices(baker, porter)
	if err != nil {
		t.Fatal(err)
	}
	var relay SpeechLine
	for _, choice := range choices {
		if choice.Words == passed {
			relay = choice.Line
		}
	}
	if relay.Intent != "relay" {
		t.Fatal(choices)
	}
	if r := c.Submit(baker, spatialProposal(c, "relay", ActionSpeak, ActionArgs{Target: porter, Speech: relay})); r.Status != "accepted" ||
		!strings.Contains(r.Message, passed) {
		t.Fatal(r)
	}
	b = c.town
	back := b.Entities[baker]
	back.Placement = b.Entities[porter].Placement
	b.Entities[baker] = back
	const check = "Did the player tell you they heard you check in on me?"
	choices, err = c.DialogueChoices(porter, baker)
	if err != nil {
		t.Fatal(err)
	}
	var follow SpeechLine
	for _, choice := range choices {
		if choice.Words == check {
			follow = choice.Line
		}
	}
	if follow.Intent != "confirm_source" {
		t.Fatal(choices)
	}
	if r := c.Submit(porter, spatialProposal(c, "follow", ActionSpeak, ActionArgs{Target: baker, Speech: follow})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "Yes. "+passed) {
		t.Fatal(r)
	}
	b = c.town
	askPorter := b.Entities[player]
	askPorter.Placement = b.Entities[porter].Placement
	b.Entities[player] = askPorter
	const secondhand = "The baker told me you heard the baker check in on me. They said they felt fine."
	if r := c.Submit(player, spatialProposal(c, "porter-hearsay", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, secondhand) {
		t.Fatal(r)
	}
	b = c.town
	askPorter = b.Entities[player]
	askPorter.Placement = b.Entities[porter].Placement
	b.Entities[player] = askPorter
	if r := c.Submit(player, spatialProposal(c, "porter-talk", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The baker checked in on me. I told them I felt fine.") || strings.Contains(r.Message, "you heard") {
		t.Fatal(r)
	}
}

func TestBystanderAnswersBeforeThePersonAsked(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player = "town/baker", "town/porter", "town/player"
	place := func() {
		b := c.town
		b.ContentVersion = answerFirstVersion
		spot := b.Entities[baker].Placement
		for _, id := range []string{porter, player} {
			actor := b.Entities[id]
			actor.Placement = spot
			b.Entities[id] = actor
		}
	}
	place()
	if r := c.Submit(baker, spatialProposal(c, "standing", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "Doing all right, thank you.") {
		t.Fatal(r)
	}
	place()
	seated := c.town.Entities[porter]
	seated.Seated = true
	c.town.Entities[porter] = seated
	if r := c.Submit(baker, spatialProposal(c, "sitting", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "How are you holding up?") || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	place()
	seated = c.town.Entities[porter]
	seated.Seated = true
	c.town.Entities[porter] = seated
	var open NotebookEntry
	for _, note := range c.town.Notebooks[player] {
		if note.Overheard && note.Open && note.Subject == baker && note.Target == porter && note.Condition == "" {
			open = note
		}
	}
	if open.SourceSequence == 0 {
		t.Fatal(c.town.Notebooks[player])
	}
	for _, note := range c.town.Notebooks[porter] {
		if note.Open && note.Condition != "" {
			t.Fatal(note)
		}
	}
	choices, err := c.DialogueChoices(player, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	const words = "The porter is taking a breather."
	for _, choice := range choices {
		if choice.Words == words {
			answer = choice.Line
		}
	}
	if answer.Intent != "answer_first" || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(player, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" ||
		!strings.Contains(r.Message, words) || !strings.Contains(r.Message, "The baker replies, “All right.”") {
		t.Fatal(r)
	}
	var answered bool
	for _, note := range c.town.Notebooks[player] {
		if note.Answered && note.Subject == porter && note.Condition == resting {
			answered = true
		}
	}
	if !answered {
		t.Fatal(c.town.Notebooks[player])
	}
	var heardAnswer bool
	for _, note := range c.town.Notebooks[porter] {
		if note.Heard && note.Subject == player && note.Condition == resting {
			heardAnswer = true
		}
		if note.SourceSequence >= open.SourceSequence && note.Condition != "" && !note.Heard {
			t.Fatal("the porter answered", note)
		}
	}
	if !heardAnswer {
		t.Fatal(c.town.Notebooks[porter])
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	place()
	if r := c.Submit(baker, spatialProposal(c, "own-answer", ActionSpeak, ActionArgs{Target: player, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I said the porter was taking a breather.") || strings.Contains(r.Message, "checked in on me") || strings.Contains(r.Message, "I told them") {
		t.Fatal(r)
	}
	place()
	if r := c.Submit(porter, spatialProposal(c, "asker", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The player said you were taking a breather.") || strings.Contains(r.Message, "I told") || strings.Contains(r.Message, "felt fine") {
		t.Fatal(r)
	}
	place()
	if r := c.Submit(baker, spatialProposal(c, "stand", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The player said I was taking a breather.") || strings.Contains(r.Message, "I told") {
		t.Fatal(r)
	}
	place()
	seated = c.town.Entities[porter]
	seated.Seated = true
	c.town.Entities[porter] = seated
	choices, err = c.DialogueChoices(porter, baker)
	if err != nil {
		t.Fatal(err)
	}
	var pickUp SpeechLine
	const agreed = "Yes. I was taking a breather."
	for _, choice := range choices {
		if choice.Words == agreed {
			pickUp = choice.Line
		}
	}
	if pickUp.Intent != "pick_up" || pickUp.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(porter, spatialProposal(c, "pick-up", ActionSpeak, ActionArgs{Target: baker, Speech: pickUp})); r.Status != "accepted" ||
		!strings.Contains(r.Message, agreed) || !strings.Contains(r.Message, "The baker replies, “All right.”") {
		t.Fatal(r)
	}
	var own bool
	for _, note := range c.town.Notebooks[porter] {
		if note.Condition == resting && !note.Asked && !note.Answered && note.Subject == baker && note.SourceSequence > open.SourceSequence {
			own = true
		}
	}
	if !own {
		t.Fatal(c.town.Notebooks[porter])
	}
	var heard bool
	for _, note := range c.town.Notebooks[player] {
		if note.Overheard && !note.Open && note.Subject == baker && note.Target == porter && note.Condition == resting {
			heard = true
		}
	}
	if !heard {
		t.Fatal(c.town.Notebooks[player])
	}
	place()
	if r := c.Submit(baker, spatialProposal(c, "after", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I had stopped for a breather.") {
		t.Fatal(r)
	}
	place()
	if r := c.Submit(baker, spatialProposal(c, "still-own", ActionSpeak, ActionArgs{Target: player, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I said the porter was taking a breather.") || strings.Contains(r.Message, "I heard the baker check in") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestUnheardAnswerLeavesTheQuestionOpen(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player = "town/baker", "town/porter", "town/player"
	spot := c.town.Entities[baker].Placement
	c.town.ContentVersion = answerFirstVersion
	together := func() {
		b := c.town
		for _, id := range []string{baker, porter, player} {
			actor := b.Entities[id]
			actor.Placement = spot
			b.Entities[id] = actor
		}
	}
	together()
	seated := c.town.Entities[porter]
	seated.Seated = true
	c.town.Entities[porter] = seated
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	together()
	away := c.town.Entities[porter]
	away.Seated = false
	doorY := c.town.Entities["town/door"].Placement.Cell.Y
	hidden := false
	for y := 0; y < roomHeight; y++ {
		if y == doorY {
			continue
		}
		away.Placement = c.town.Entities["town/door"].Placement
		away.Placement.Cell.X, away.Placement.Cell.Y = 0, y
		c.town.Entities[porter] = away
		view, err := c.town.Observe(scope, porter)
		if err == nil && !view.hasTarget(baker) && !view.hasTarget(player) {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("no cell hides the other conversation")
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[player] {
		if note.Overheard && note.Open && note.Subject == baker && note.Target == porter {
			open = note
		}
	}
	choices, err := c.DialogueChoices(player, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The porter is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Intent != "answer_first" || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(player, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	for _, note := range c.town.Notebooks[porter] {
		if note.Heard {
			t.Fatal("the porter heard an answer given out of sight", note)
		}
	}
	together()
	if r := c.Submit(baker, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You asked how I was holding up. I haven't answered.") || strings.Contains(r.Message, "player") || strings.Contains(r.Message, "breather") {
		t.Fatal(r)
	}
	together()
	ready := c.town.Entities[porter]
	ready.Seated, ready.SeekingRestSpot, ready.Fatigue, ready.ReliefTurns = false, false, 0, 0
	c.town.Entities[porter] = ready
	choices, err = c.DialogueChoices(porter, baker)
	if err != nil {
		t.Fatal(err)
	}
	var respond SpeechLine
	const own = "Doing all right, thank you."
	for _, choice := range choices {
		if choice.Words == own {
			respond = choice.Line
		}
	}
	if respond.Intent != "respond" || respond.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(porter, spatialProposal(c, "respond", ActionSpeak, ActionArgs{Target: baker, Speech: respond})); r.Status != "accepted" ||
		!strings.Contains(r.Message, own) || !strings.Contains(r.Message, "The baker replies, “All right.”") {
		t.Fatal(r)
	}
	together()
	if r := c.Submit(baker, spatialProposal(c, "own-reply", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "haven't answered") || strings.Contains(r.Message, "player") {
		t.Fatal(r)
	}
	var differed bool
	for _, note := range c.town.Notebooks[player] {
		if note.Overheard && note.Condition == doingFine && note.Target == porter {
			differed = true
		}
	}
	if !differed {
		t.Fatal(c.town.Notebooks[player])
	}
	together()
	if r := c.Submit(baker, spatialProposal(c, "different", ActionSpeak, ActionArgs{Target: player, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I said the porter was taking a breather.") || strings.Contains(r.Message, "felt fine") {
		t.Fatal(r)
	}
	playerJournal, err := c.Journal(player)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	playerText, porterText := journalSpeech(playerJournal), journalSpeech(porterJournal)
	if !strings.Contains(playerText, "I said the porter was taking a breather.") || strings.Contains(playerText, "felt fine") ||
		!strings.Contains(porterText, "Doing all right, thank you.") || strings.Contains(porterText, "taking a breather") {
		t.Fatal(playerText, porterText)
	}
}

func TestOverlappingStartIsMissed(t *testing.T) {
	t.Parallel()
	c := separateCircle(t, true, false)
	const baker, porter, player, customer = "town/baker", "town/porter", "town/player", "town/customer"
	playerJournal, err := c.Journal(player)
	besideJournal, err2 := c.Journal(porter)
	speakerJournal, err3 := c.Journal(customer)
	if err != nil || err2 != nil || err3 != nil {
		t.Fatal(err, err2, err3)
	}
	playerText, besideText, speakerText := journalSpeech(playerJournal), journalSpeech(besideJournal), journalSpeech(speakerJournal)
	if strings.Contains(playerText, "spoke at once") || strings.Contains(playerText, "other table") ||
		strings.Contains(besideText, "other table") || strings.Contains(besideText, "let them") ||
		!strings.Contains(besideText, "The customer and the neighbor spoke at once. I missed what they said.") ||
		!strings.Contains(speakerText, "Hello from the other table.") {
		t.Fatal(playerText, besideText, speakerText)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	at := c.town.Entities[baker].Placement
	who := c.town.Entities[porter]
	who.Placement = at
	c.town.Entities[porter] = who
	if r := c.Submit(baker, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The customer and the neighbor spoke at once. I missed what they said.") ||
		strings.Contains(r.Message, "other table") || strings.Contains(r.Message, "breather") || strings.Contains(r.Message, "checked in") {
		t.Fatal(r)
	}
}

func TestSeparateCircleSpeaksDuringTheSameTurn(t *testing.T) {
	t.Parallel()
	c := separateCircle(t, false, false)
	const baker, porter, player = "town/baker", "town/porter", "town/player"
	playerJournal, err := c.Journal(player)
	besideJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	playerText, besideText := journalSpeech(playerJournal), journalSpeech(besideJournal)
	if strings.Contains(playerText, "other table") || strings.Contains(playerText, "let them") ||
		!strings.Contains(besideText, "I heard the customer speak from the other table.") || !strings.Contains(besideText, "The neighbor let them go first.") {
		t.Fatal(playerText, besideText)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	at := c.town.Entities[baker].Placement
	who := c.town.Entities[porter]
	who.Placement = at
	c.town.Entities[porter] = who
	if r := c.Submit(baker, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") || !strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "breather") || strings.Contains(r.Message, "checked in") {
		t.Fatal(r)
	}
}

func TestRestedListenerAnswersBothCircles(t *testing.T) {
	t.Parallel()
	c := separateCircle(t, false, true)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	pages, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I heard the baker ask the porter how they were holding up.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	ask := func(who, id string) Result {
		at := c.town.Entities[who].Placement
		listener := c.town.Entities[guest]
		listener.Placement = at
		c.town.Entities[guest] = listener
		return c.Submit(who, spatialProposal(c, id, ActionSpeak, ActionArgs{Target: guest, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "check-in"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the baker ask the porter how they were holding up.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask(customer, "greeting"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		strings.Contains(r.Message, "holding up") || strings.Contains(r.Message, "breather") {
		t.Fatal(r)
	}
	if r := ask(baker, "still-open"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the baker ask the porter how they were holding up.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask(customer, "still-greeting"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "holding up") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonWeighsOnTheBaker(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, false)
	const baker, porter = "town/baker", "town/porter"
	if c.town.Entities[porter].Occupied || !c.town.Entities[baker].Occupied {
		t.Fatal(c.town.Entities[porter].Occupied, c.town.Entities[baker].Occupied)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonMakesTheBakerMiss(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if c.town.Entities[porter].Occupied || !c.town.Entities[baker].Occupied {
		t.Fatal(c.town.Entities[porter].Occupied, c.town.Entities[baker].Occupied)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(journalSpeech(before), "other table") {
		t.Fatal(journalSpeech(before))
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if c.town.Entities[porter].Occupied || !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonDrawsTheBakersAttention(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	const guestFocus = "town/guest"
	if c.town.Entities[baker].Attention != guestFocus || c.town.Entities[porter].Attention != "" {
		t.Fatal(c.town.Entities[baker].Attention, c.town.Entities[porter].Attention)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, porter} {
		who := c.town.Entities[id]
		who.Placement = heard
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Attention != "" || !strings.Contains(journalSpeech(pages), "I was following another conversation. I missed what they said.") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(c.town.Entities[baker].Attention, journalSpeech(pages))
	}
}

func TestRoutineAnswerLetsTheAttentionGo(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if c.town.Entities[baker].Attention != guest {
		t.Fatal(c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, porter} {
		who := c.town.Entities[id]
		who.Placement = heard
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if c.town.Entities[baker].Attention != "" || !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(c.town.Entities[baker].Attention, text)
	}
}

func TestBringerStillFollowsTheHeavyAnswer(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, clerk = "town/baker", "town/porter", "town/player", "town/guest", "town/spare", "town/clerk"
	if c.town.Entities[guest].Attention != baker || c.town.Entities[baker].Attention != guest {
		t.Fatal(c.town.Entities[guest].Attention, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.town.Entities[baker].Attention != "" || c.town.Entities[guest].Attention != baker {
		t.Fatal(r, c.town.Entities[baker].Attention, c.town.Entities[guest].Attention)
	}
	c.town.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: station}
	for _, id := range []string{player, spare, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestJournal, err := c.Journal(guest)
	bakerJournal, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	guestText, bakerText := journalSpeech(guestJournal), journalSpeech(bakerJournal)
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "other table") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
}

func TestReleasedAttentionSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := releasedBringerHearsTheCircle(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	guestText, bakerText := journalSpeech(afterGuest), journalSpeech(afterBaker)
	if journalSpeech(beforeGuest) != guestText || journalSpeech(beforeBaker) != bakerText ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[baker].Attention != "" {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheHeardLine(t *testing.T) {
	t.Parallel()
	c := releasedBringerHearsTheCircle(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
			strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := releasedBringerHearsTheCircle(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
			strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRoutineAnswerReleasesDrawnAttention(t *testing.T) {
	t.Parallel()
	c, heard, station := attentionDrawnBack(t)
	const baker, player = "town/baker", "town/player"
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "release", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if c.town.Entities[baker].Attention != "" || !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(c.town.Entities[baker].Attention, text)
	}
}

func TestFadedFreshAnswerSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := fadedFreshAnswerHearsTheCircle(t)
	const baker = "town/baker"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(text, restored.Entities[baker].Attention, restored.Entities[baker].Occupied)
	}
}

func TestFadedBringerRepeatsTheHeardLine(t *testing.T) {
	t.Parallel()
	c := fadedBringerHearsTheCircle(t)
	if r := askFadedBringer(c, "ask-bringer"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestFadedBringerReplySurvivesReopen(t *testing.T) {
	t.Parallel()
	c := fadedBringerHearsTheCircle(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	if r := askFadedBringer(c, "reopened-bringer"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestDrawnBringerSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsTheBringerBack(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnBringerSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsTheBringerBack(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnBringerRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsTheBringerBack(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestBothRepeatTheLineAfterTheMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestDrawnAgainSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAgain(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAgainRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAgain(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestBothRepeatTheLineAfterTheSecondMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheSecondMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "second-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheSecondMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheSecondMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-second-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestDrawnOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestBothRepeatTheLineAfterTheLatestMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheLatestMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "latest-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheLatestMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheLatestMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-latest-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestDrawnYetAgainSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-yet-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-yet-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnYetAgainRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-yet-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-yet-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestBothRepeatTheLineAfterTheFurtherMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "further-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheFurtherMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-further-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnYetOverAndOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnYetOverAndOverAgainAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-yet-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-yet-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnYetOverAndOverAgainAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-yet-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-yet-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "town/baker", "town/guest", "town/player", "town/precentor", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor-yet-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == precentor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The precentor is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-yet-over-and-over-again-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOnceMoreOverAndOverAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOnceMoreOverAndOverAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-once-more-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-once-more-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceMoreOverAndOverAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-once-more-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-once-more-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "town/baker", "town/guest", "town/player", "town/archivist", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == archivist {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The archivist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-once-more-over-and-over-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-more-over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOverAndOverAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "town/baker", "town/guest", "town/player", "town/precentor", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == precentor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The precentor is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
}

func TestDrawnAfreshOverAndOverOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAfreshOverAndOverOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-afresh-over-and-over-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-afresh-over-and-over-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAfreshOverAndOverOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-afresh-over-and-over-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-afresh-over-and-over-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "town/baker", "town/guest", "town/player", "town/registrar", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == registrar {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The registrar is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-afresh-over-and-over-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOverAndOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverAgainAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverAgainAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "town/baker", "town/guest", "town/player", "town/precentor", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == precentor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The precentor is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-again-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAllOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAllOverAgainAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-all-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-all-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAllOverAgainAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-all-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-all-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "town/baker", "town/guest", "town/player", "town/archivist", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-all-over-again-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == archivist {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The archivist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-all-over-again-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheAllOverAgainAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "all-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-all-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAgainAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAgainAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "town/baker", "town/guest", "town/player", "town/registrar", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-over-again-afresh", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == registrar {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The registrar is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-again-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAgainAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAgainAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAgainAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-again-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, verger, clerk = "town/baker", "town/guest", "town/player", "town/verger", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[verger] = SpatialEntity{Name: "verger", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, verger, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == verger
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-verger-again-afresh", ActionSpeak, ActionArgs{Target: verger, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == verger {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The verger is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-again-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheAgainAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
}

func TestDrawnFreshlyAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnFreshlyAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-freshly-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-freshly-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnFreshlyAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-freshly-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-freshly-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "town/baker", "town/guest", "town/player", "town/registrar", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-freshly-afresh", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == registrar {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The registrar is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-freshly-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheFreshlyAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "freshly-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheFreshlyAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-freshly-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAnewAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAnewAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-anew-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-anew-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAnewAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-anew-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-anew-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "town/baker", "town/guest", "town/player", "town/archivist", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-anew-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == archivist {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The archivist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-anew-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAnewAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheAnewAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "anew-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAnewAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-anew-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
}

func TestDrawnStillAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnStillAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-still-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-still-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnStillAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-still-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-still-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "town/baker", "town/guest", "town/player", "town/registrar", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-still-afresh", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == registrar {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The registrar is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-still-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheStillAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheStillAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "still-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheStillAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-still-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
}

func TestDrawnYetAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnYetAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-yet-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-yet-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnYetAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-yet-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-yet-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "town/baker", "town/guest", "town/player", "town/archivist", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-yet-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == archivist {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The archivist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-yet-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheYetAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheYetAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheYetAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, sacristan, organist, clerk = "town/baker", "town/guest", "town/player", "town/sacristan", "town/organist", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[sacristan] = SpatialEntity{Name: "sacristan", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, sacristan} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sacristan
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sacristan-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: sacristan, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == sacristan {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sacristan is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[organist] = SpatialEntity{Name: "organist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, organist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == organist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-organist-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: organist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == organist {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The organist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, curate, canon, clerk = "town/baker", "town/guest", "town/player", "town/curate", "town/canon", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[curate] = SpatialEntity{Name: "curate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, curate} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == curate
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curate-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: curate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == curate {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The curate is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[canon] = SpatialEntity{Name: "canon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, canon, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == canon
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-canon-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: canon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == canon {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The canon is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, chaplain, sexton, clerk = "town/baker", "town/guest", "town/player", "town/chaplain", "town/sexton", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[chaplain] = SpatialEntity{Name: "chaplain", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chaplain} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == chaplain
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chaplain-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: chaplain, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == chaplain {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The chaplain is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[sexton] = SpatialEntity{Name: "sexton", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sexton, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sexton
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sexton-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: sexton, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sexton {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sexton is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-once-more-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, illuminator, rubricator, clerk = "town/baker", "town/guest", "town/player", "town/illuminator", "town/rubricator", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator-yet-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == illuminator {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The illuminator is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-over-and-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[rubricator] = SpatialEntity{Name: "rubricator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rubricator, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == rubricator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rubricator-yet-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: rubricator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == rubricator {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The rubricator is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-yet-over-and-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, sacristan, organist, clerk = "town/baker", "town/guest", "town/player", "town/sacristan", "town/organist", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[sacristan] = SpatialEntity{Name: "sacristan", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, sacristan} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sacristan
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sacristan-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: sacristan, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == sacristan {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sacristan is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[organist] = SpatialEntity{Name: "organist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, organist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == organist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-organist-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: organist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == organist {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The organist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, curate, canon, clerk = "town/baker", "town/guest", "town/player", "town/curate", "town/canon", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[curate] = SpatialEntity{Name: "curate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, curate} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == curate
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curate-all-over-again-afresh", ActionSpeak, ActionArgs{Target: curate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == curate {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The curate is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-all-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[canon] = SpatialEntity{Name: "canon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, canon, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == canon
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-canon-all-over-again-afresh", ActionSpeak, ActionArgs{Target: canon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == canon {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The canon is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-all-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, beadle, sentry, clerk = "town/baker", "town/guest", "town/player", "town/beadle", "town/sentry", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[beadle] = SpatialEntity{Name: "beadle", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, beadle} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == beadle
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-beadle-over-again-afresh", ActionSpeak, ActionArgs{Target: beadle, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == beadle {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The beadle is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[sentry] = SpatialEntity{Name: "sentry", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sentry, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sentry
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sentry-over-again-afresh", ActionSpeak, ActionArgs{Target: sentry, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sentry {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sentry is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, chaplain, sexton, clerk = "town/baker", "town/guest", "town/player", "town/chaplain", "town/sexton", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[chaplain] = SpatialEntity{Name: "chaplain", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chaplain} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == chaplain
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chaplain-again-afresh", ActionSpeak, ActionArgs{Target: chaplain, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == chaplain {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The chaplain is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[sexton] = SpatialEntity{Name: "sexton", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sexton, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sexton
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sexton-again-afresh", ActionSpeak, ActionArgs{Target: sexton, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sexton {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sexton is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, illuminator, copyist, clerk = "town/baker", "town/guest", "town/player", "town/illuminator", "town/copyist", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator-freshly-afresh", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == illuminator {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The illuminator is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-freshly-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[copyist] = SpatialEntity{Name: "copyist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, copyist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == copyist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-copyist-freshly-afresh", ActionSpeak, ActionArgs{Target: copyist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == copyist {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The copyist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-freshly-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, proctor, binder, clerk = "town/baker", "town/guest", "town/player", "town/proctor", "town/binder", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[proctor] = SpatialEntity{Name: "proctor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, proctor} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == proctor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-proctor-anew-afresh", ActionSpeak, ActionArgs{Target: proctor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == proctor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The proctor is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-anew-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[binder] = SpatialEntity{Name: "binder", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, binder, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == binder
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-binder-anew-afresh", ActionSpeak, ActionArgs{Target: binder, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == binder {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The binder is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-anew-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, librarian, curator, clerk = "town/baker", "town/guest", "town/player", "town/librarian", "town/curator", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[librarian] = SpatialEntity{Name: "librarian", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, librarian} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == librarian
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-librarian-still-afresh", ActionSpeak, ActionArgs{Target: librarian, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == librarian {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The librarian is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-still-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[curator] = SpatialEntity{Name: "curator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, curator, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == curator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curator", ActionSpeak, ActionArgs{Target: curator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == curator {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The curator is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-still-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAfreshOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAfreshOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-afresh-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "town/baker", "town/guest", "town/player", "town/registrar", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == registrar {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The registrar is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-afresh-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheAfreshOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, illuminator, rubricator, clerk = "town/baker", "town/guest", "town/player", "town/illuminator", "town/rubricator", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator-yet-afresh", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == illuminator {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The illuminator is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[rubricator] = SpatialEntity{Name: "rubricator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rubricator, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == rubricator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rubricator", ActionSpeak, ActionArgs{Target: rubricator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == rubricator {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The rubricator is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-yet-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	const baker, guest, player, proctor, binder, clerk = "town/baker", "town/guest", "town/player", "town/proctor", "town/binder", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[proctor] = SpatialEntity{Name: "proctor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, proctor} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == proctor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-proctor", ActionSpeak, ActionArgs{Target: proctor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == proctor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The proctor is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[binder] = SpatialEntity{Name: "binder", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, binder, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == binder
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-binder", ActionSpeak, ActionArgs{Target: binder, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == binder {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The binder is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
}

func TestDrawnOverAndOverAfreshOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverAfreshOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-afresh-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-afresh-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverAfreshOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-afresh-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-afresh-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	const baker, guest, player, archivist, clerk = "town/baker", "town/guest", "town/player", "town/archivist", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == archivist {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The archivist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-afresh-once-more-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverAfreshOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverAfreshOnceMoreMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-afresh-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAfreshOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-afresh-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	const baker, guest, player, illuminator, copyist, clerk = "town/baker", "town/guest", "town/player", "town/illuminator", "town/copyist", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == illuminator {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The illuminator is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-afresh-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[copyist] = SpatialEntity{Name: "copyist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, copyist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == copyist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-copyist", ActionSpeak, ActionArgs{Target: copyist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == copyist {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The copyist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-afresh-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
}

func TestDrawnOnceMoreAfreshOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOnceMoreAfreshOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-once-more-afresh-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-once-more-afresh-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceMoreAfreshOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-once-more-afresh-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-once-more-afresh-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	const baker, guest, player, collator, clerk = "town/baker", "town/guest", "town/player", "town/collator", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[collator] = SpatialEntity{Name: "collator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, collator, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == collator
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-collator", ActionSpeak, ActionArgs{Target: collator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == collator {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The collator is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-once-more-afresh-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOnceMoreAfreshOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOnceMoreAfreshOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-afresh-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreAfreshOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-more-afresh-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, player, laybrother, mason, clerk = "town/baker", "town/guest", "town/player", "town/laybrother", "town/mason", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[laybrother] = SpatialEntity{Name: "laybrother", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, laybrother} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == laybrother
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-laybrother", ActionSpeak, ActionArgs{Target: laybrother, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == laybrother {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The laybrother is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-afresh-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[mason] = SpatialEntity{Name: "mason", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, mason, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == mason
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-mason", ActionSpeak, ActionArgs{Target: mason, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == mason {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The mason is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-once-more-afresh-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
}

func TestDrawnAfreshOverAndOverOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAfreshOverAndOverOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-afresh-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-afresh-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAfreshOverAndOverOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-afresh-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-afresh-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	const baker, guest, player, cellarer, clerk = "town/baker", "town/guest", "town/player", "town/cellarer", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[cellarer] = SpatialEntity{Name: "cellarer", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, cellarer, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == cellarer
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-cellarer", ActionSpeak, ActionArgs{Target: cellarer, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == cellarer {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The cellarer is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-afresh-over-and-over-once-more-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAfreshOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheAfreshOverAndOverOnceMoreMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "afresh-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAfreshOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-afresh-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	const baker, guest, player, infirmarian, hospitaller, clerk = "town/baker", "town/guest", "town/player", "town/infirmarian", "town/hospitaller", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[infirmarian] = SpatialEntity{Name: "infirmarian", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, infirmarian} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == infirmarian
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-infirmarian", ActionSpeak, ActionArgs{Target: infirmarian, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == infirmarian {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The infirmarian is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[hospitaller] = SpatialEntity{Name: "hospitaller", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, hospitaller, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == hospitaller
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-hospitaller", ActionSpeak, ActionArgs{Target: hospitaller, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == hospitaller {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The hospitaller is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-afresh-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
}

func TestDrawnOverAndOverOnceMoreAfreshSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverOnceMoreAfreshSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-once-more-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-once-more-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverOnceMoreAfreshRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-once-more-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-once-more-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	const baker, guest, player, custodian, clerk = "town/baker", "town/guest", "town/player", "town/custodian", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[custodian] = SpatialEntity{Name: "custodian", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, custodian, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == custodian
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-custodian", ActionSpeak, ActionArgs{Target: custodian, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == custodian {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The custodian is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-once-more-afresh-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverOnceMoreAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverOnceMoreAfreshMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-once-more-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverOnceMoreAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-once-more-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	const baker, guest, player, oblate, anchorite, clerk = "town/baker", "town/guest", "town/player", "town/oblate", "town/anchorite", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[oblate] = SpatialEntity{Name: "oblate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, oblate} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == oblate
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-oblate", ActionSpeak, ActionArgs{Target: oblate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == oblate {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The oblate is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-once-more-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[anchorite] = SpatialEntity{Name: "anchorite", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, anchorite, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == anchorite
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-anchorite", ActionSpeak, ActionArgs{Target: anchorite, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == anchorite {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The anchorite is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-once-more-afresh", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
}

func TestDrawnOnceMoreOverAndOverAfreshSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOnceMoreOverAndOverAfreshSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-once-more-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-once-more-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceMoreOverAndOverAfreshRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-once-more-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-once-more-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	const baker, guest, player, postulant, clerk = "town/baker", "town/guest", "town/player", "town/postulant", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[postulant] = SpatialEntity{Name: "postulant", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, postulant, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == postulant
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-postulant", ActionSpeak, ActionArgs{Target: postulant, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == postulant {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The postulant is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-once-more-over-and-over-afresh-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOnceMoreOverAndOverAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOnceMoreOverAndOverAfreshMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-over-and-over-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreOverAndOverAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-more-over-and-over-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	const baker, guest, player, almoner, lector, clerk = "town/baker", "town/guest", "town/player", "town/almoner", "town/lector", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[almoner] = SpatialEntity{Name: "almoner", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, almoner} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == almoner
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-almoner", ActionSpeak, ActionArgs{Target: almoner, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == almoner {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The almoner is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[lector] = SpatialEntity{Name: "lector", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, lector, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == lector
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-lector", ActionSpeak, ActionArgs{Target: lector, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == lector {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The lector is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAfresh(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
}

func TestDrawnOverAndOverAfreshSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverAfreshSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverAfreshRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverAfreshMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	const baker, guest, player, novice, clerk = "town/baker", "town/guest", "town/player", "town/novice", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[novice] = SpatialEntity{Name: "novice", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, novice, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == novice
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-novice", ActionSpeak, ActionArgs{Target: novice, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == novice {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The novice is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-afresh-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverAfreshMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func freshAnswerDrawsAttentionBackOverAndOverAfresh(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, player, penitent, pilgrim, clerk = "town/baker", "town/guest", "town/player", "town/penitent", "town/pilgrim", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[penitent] = SpatialEntity{Name: "penitent", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, penitent} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == penitent
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-penitent", ActionSpeak, ActionArgs{Target: penitent, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == penitent {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The penitent is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[pilgrim] = SpatialEntity{Name: "pilgrim", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, pilgrim, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == pilgrim
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-pilgrim", ActionSpeak, ActionArgs{Target: pilgrim, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == pilgrim {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The pilgrim is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-afresh", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
}

func freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, player, abbess, nun, clerk = "town/baker", "town/guest", "town/player", "town/abbess", "town/nun", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[abbess] = SpatialEntity{Name: "abbess", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, abbess} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == abbess
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-abbess", ActionSpeak, ActionArgs{Target: abbess, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == abbess {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The abbess is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[nun] = SpatialEntity{Name: "nun", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, nun, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == nun
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-nun", ActionSpeak, ActionArgs{Target: nun, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == nun {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The nun is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-yet-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnYetOverAndOverOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnYetOverAndOverOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-yet-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-yet-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnYetOverAndOverOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-yet-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-yet-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	const baker, guest, player, hermit, clerk = "town/baker", "town/guest", "town/player", "town/hermit", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[hermit] = SpatialEntity{Name: "hermit", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, hermit, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == hermit
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-hermit", ActionSpeak, ActionArgs{Target: hermit, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == hermit {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The hermit is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-yet-over-and-over-once-more-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheYetOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheYetOverAndOverOnceMoreMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheYetOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverOnceMore(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
}

func freshAnswerDrawsAttentionBackOverAndOverOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, bellringer, layreader, clerk = "town/baker", "town/guest", "town/player", "town/bellringer", "town/layreader", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[bellringer] = SpatialEntity{Name: "bellringer", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, bellringer} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == bellringer
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-bellringer", ActionSpeak, ActionArgs{Target: bellringer, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == bellringer {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The bellringer is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[layreader] = SpatialEntity{Name: "layreader", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, layreader, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == layreader
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-layreader", ActionSpeak, ActionArgs{Target: layreader, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == layreader {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The layreader is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOverAndOverOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	const baker, guest, player, sidesman, clerk = "town/baker", "town/guest", "town/player", "town/sidesman", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[sidesman] = SpatialEntity{Name: "sidesman", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sidesman, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sidesman
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sidesman", ActionSpeak, ActionArgs{Target: sidesman, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sidesman {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sidesman is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-once-more-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverOnceMoreMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOnceMoreOverAndOver(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
}

func freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	const baker, guest, player, chorister, cantor, clerk = "town/baker", "town/guest", "town/player", "town/chorister", "town/cantor", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[chorister] = SpatialEntity{Name: "chorister", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chorister} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == chorister
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chorister", ActionSpeak, ActionArgs{Target: chorister, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == chorister {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The chorister is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[cantor] = SpatialEntity{Name: "cantor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, cantor, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == cantor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-cantor", ActionSpeak, ActionArgs{Target: cantor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == cantor {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The cantor is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOnceMoreOverAndOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceMoreOverAndOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-once-more-over-and-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "town/baker", "town/guest", "town/player", "town/precentor", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == precentor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The precentor is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-once-more-over-and-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOnceMoreOverAndOverMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAgain(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAgain(t)
}

func freshAnswerDrawsAttentionBackOverAndOverAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	const baker, guest, player, sacristan, organist, clerk = "town/baker", "town/guest", "town/player", "town/sacristan", "town/organist", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[sacristan] = SpatialEntity{Name: "sacristan", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, sacristan} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sacristan
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sacristan", ActionSpeak, ActionArgs{Target: sacristan, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == sacristan {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sacristan is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[organist] = SpatialEntity{Name: "organist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, organist, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == organist
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-organist", ActionSpeak, ActionArgs{Target: organist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == organist {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The organist is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-and-over-again", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOverAndOverAgainSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnOverAndOverAgainSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-and-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-and-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAndOverAgainRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-and-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-and-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheOverAndOverAgainMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	const baker, guest, player, dean, clerk = "town/baker", "town/guest", "town/player", "town/dean", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[dean] = SpatialEntity{Name: "dean", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, dean, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == dean
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-dean", ActionSpeak, ActionArgs{Target: dean, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == dean {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The dean is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-and-over-again-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheOverAndOverAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheOverAndOverAgainMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAllOverAgain(t *testing.T) {
	t.Parallel()
	scenario(t)
	freshAnswerDrawsAttentionBackAllOverAgain(t)
}

func freshAnswerDrawsAttentionBackAllOverAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	const baker, guest, player, chaplain, sexton, clerk = "town/baker", "town/guest", "town/player", "town/chaplain", "town/sexton", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[chaplain] = SpatialEntity{Name: "chaplain", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chaplain} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == chaplain
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chaplain", ActionSpeak, ActionArgs{Target: chaplain, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == chaplain {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The chaplain is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-all-over-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[sexton] = SpatialEntity{Name: "sexton", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sexton, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sexton
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sexton", ActionSpeak, ActionArgs{Target: sexton, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sexton {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sexton is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-all-over-again", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnAllOverAgainSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestDrawnAllOverAgainSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-all-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-all-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAllOverAgainRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-all-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-all-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestNextCircleAfterTheAllOverAgainMissIsHeard(t *testing.T) {
	t.Parallel()
	scenario(t)
	nextCircleAfterTheAllOverAgainMissIsHeard(t)
}

func nextCircleAfterTheAllOverAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	const baker, guest, player, verger, clerk = "town/baker", "town/guest", "town/player", "town/verger", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[verger] = SpatialEntity{Name: "verger", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, verger, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == verger
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-verger", ActionSpeak, ActionArgs{Target: verger, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == verger {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The verger is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-all-over-again-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheAllOverAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheLineAfterTheAllOverAgainMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "all-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAllOverAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-all-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAnewOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-anew-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheAnewOnceMoreMiss(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "anew-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheAnewOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheAnewOnceMoreMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheAnewOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	const baker, guest, player, rector, clerk = "town/baker", "town/guest", "town/player", "town/rector", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[rector] = SpatialEntity{Name: "rector", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rector, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == rector
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rector", ActionSpeak, ActionArgs{Target: rector, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == rector {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The rector is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-anew-once-more-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnAnewOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-anew-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-anew-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAnewOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-anew-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-anew-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAnewOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackAnewOnceMore(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackAnewOnceMore(t)
}

func freshAnswerDrawsAttentionBackAnewOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	const baker, guest, player, curate, canon, clerk = "town/baker", "town/guest", "town/player", "town/curate", "town/canon", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[curate] = SpatialEntity{Name: "curate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, curate} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == curate
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curate", ActionSpeak, ActionArgs{Target: curate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == curate {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The curate is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-anew-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[canon] = SpatialEntity{Name: "canon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, canon, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == canon
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-canon", ActionSpeak, ActionArgs{Target: canon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == canon {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The canon is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-anew-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheOverAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheOverAgainMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheOverAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheOverAgainMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheOverAgainMissIsHeard(t)
}

func nextCircleAfterTheOverAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	const baker, guest, player, vicar, clerk = "town/baker", "town/guest", "town/player", "town/vicar", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[vicar] = SpatialEntity{Name: "vicar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, vicar, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == vicar
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-vicar", ActionSpeak, ActionArgs{Target: vicar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == vicar {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The vicar is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-again-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOverAgainRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAgainSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverAgainSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackOverAgain(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackOverAgain(t)
}

func freshAnswerDrawsAttentionBackOverAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	const baker, guest, player, deacon, sheriff, clerk = "town/baker", "town/guest", "town/player", "town/deacon", "town/sheriff", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[deacon] = SpatialEntity{Name: "deacon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, deacon} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == deacon
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-deacon", ActionSpeak, ActionArgs{Target: deacon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == deacon {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The deacon is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[sheriff] = SpatialEntity{Name: "sheriff", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sheriff, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sheriff
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sheriff", ActionSpeak, ActionArgs{Target: sheriff, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sheriff {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sheriff is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over-again", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheFreshlyMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-freshly-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheFreshlyMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "freshly-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheFreshlyMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheFreshlyMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheFreshlyMissIsHeard(t)
}

func nextCircleAfterTheFreshlyMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackFreshly(t)
	const baker, guest, player, abbot, clerk = "town/baker", "town/guest", "town/player", "town/abbot", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[abbot] = SpatialEntity{Name: "abbot", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, abbot, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == abbot
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-abbot", ActionSpeak, ActionArgs{Target: abbot, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == abbot {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The abbot is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-freshly-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnFreshlyRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackFreshly(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-freshly"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-freshly"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnFreshlySplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackFreshly(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-freshly"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-freshly"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnFreshlySplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackFreshly(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackFreshly(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackFreshly(t)
}

func freshAnswerDrawsAttentionBackFreshly(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheStillMissIsHeard(t)
	const baker, guest, player, duke, monk, clerk = "town/baker", "town/guest", "town/player", "town/duke", "town/monk", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[duke] = SpatialEntity{Name: "duke", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, duke} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == duke
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-duke", ActionSpeak, ActionArgs{Target: duke, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == duke {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The duke is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-freshly", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[monk] = SpatialEntity{Name: "monk", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, monk, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == monk
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-monk", ActionSpeak, ActionArgs{Target: monk, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == monk {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The monk is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-freshly", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheStillMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheStillMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-still-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheStillMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheStillMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "still-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheStillMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheStillMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheStillMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheStillMissIsHeard(t)
}

func nextCircleAfterTheStillMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackStill(t)
	const baker, guest, player, prior, clerk = "town/baker", "town/guest", "town/player", "town/prior", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[prior] = SpatialEntity{Name: "prior", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, prior, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == prior
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-prior", ActionSpeak, ActionArgs{Target: prior, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == prior {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The prior is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-still-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnStillRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackStill(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-still"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-still"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnStillSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackStill(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-still"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-still"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnStillSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackStill(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackStill(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackStill(t)
}

func freshAnswerDrawsAttentionBackStill(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	const baker, guest, player, acolyte, baron, clerk = "town/baker", "town/guest", "town/player", "town/acolyte", "town/baron", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[acolyte] = SpatialEntity{Name: "acolyte", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, acolyte} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == acolyte
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-acolyte", ActionSpeak, ActionArgs{Target: acolyte, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == acolyte {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The acolyte is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-still", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[baron] = SpatialEntity{Name: "baron", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, baron, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == baron
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-baron", ActionSpeak, ActionArgs{Target: baron, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == baron {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The baron is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-still", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheYetOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheYetOnceMoreMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheYetOnceMoreMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheYetOnceMoreMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheYetOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheYetOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	const baker, guest, player, squire, clerk = "town/baker", "town/guest", "town/player", "town/squire", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[squire] = SpatialEntity{Name: "squire", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, squire, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == squire
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-squire", ActionSpeak, ActionArgs{Target: squire, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == squire {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The squire is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-yet-once-more-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnYetOnceMoreRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-yet-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-yet-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnYetOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-yet-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-yet-once-more"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnYetOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackYetOnceMore(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackYetOnceMore(t)
}

func freshAnswerDrawsAttentionBackYetOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	const baker, guest, player, beadle, sentry, clerk = "town/baker", "town/guest", "town/player", "town/beadle", "town/sentry", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[beadle] = SpatialEntity{Name: "beadle", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, beadle} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == beadle
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-beadle", ActionSpeak, ActionArgs{Target: beadle, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == beadle {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The beadle is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[sentry] = SpatialEntity{Name: "sentry", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sentry, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == sentry
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sentry", ActionSpeak, ActionArgs{Target: sentry, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == sentry {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The sentry is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-yet-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheOnceAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheOnceAgainMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheOnceAgainMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheOnceAgainMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheOnceAgainMissIsHeard(t)
}

func nextCircleAfterTheOnceAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	const baker, guest, player, warden, clerk = "town/baker", "town/guest", "town/player", "town/warden", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[warden] = SpatialEntity{Name: "warden", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, warden, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == warden
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-warden", ActionSpeak, ActionArgs{Target: warden, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == warden {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The warden is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-once-again-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOnceAgainRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-once-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-once-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceAgainSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-once-again"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-once-again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOnceAgainSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackOnceAgain(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackOnceAgain(t)
}

func freshAnswerDrawsAttentionBackOnceAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverMissIsHeard(t)
	const baker, guest, player, crier, notary, clerk = "town/baker", "town/guest", "town/player", "town/crier", "town/notary", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[crier] = SpatialEntity{Name: "crier", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, crier} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == crier
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-crier", ActionSpeak, ActionArgs{Target: crier, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == crier {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The crier is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-once-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[notary] = SpatialEntity{Name: "notary", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, notary, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == notary
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-notary", ActionSpeak, ActionArgs{Target: notary, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == notary {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The notary is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-once-again", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOverMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheOverMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOverMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheOverMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheOverMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheOverMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheOverMissIsHeard(t)
}

func nextCircleAfterTheOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOver(t)
	const baker, guest, player, usher, clerk = "town/baker", "town/guest", "town/player", "town/usher", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[usher] = SpatialEntity{Name: "usher", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, usher, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == usher
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-usher", ActionSpeak, ActionArgs{Target: usher, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == usher {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The usher is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-over-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOverRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOver(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOver(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-over"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-over"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnOverSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOver(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackOver(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackOver(t)
}

func freshAnswerDrawsAttentionBackOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	const baker, guest, player, marshal, scribe, clerk = "town/baker", "town/guest", "town/player", "town/marshal", "town/scribe", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[marshal] = SpatialEntity{Name: "marshal", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, marshal} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == marshal
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-marshal", ActionSpeak, ActionArgs{Target: marshal, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == marshal {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The marshal is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[scribe] = SpatialEntity{Name: "scribe", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, scribe, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == scribe
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-scribe", ActionSpeak, ActionArgs{Target: scribe, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == scribe {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The scribe is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-over", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheAfreshMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheAfreshMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheAfreshMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheAfreshMissIsHeard(t)
}

func nextCircleAfterTheAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfresh(t)
	const baker, guest, player, herald, clerk = "town/baker", "town/guest", "town/player", "town/herald", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[herald] = SpatialEntity{Name: "herald", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, herald, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == herald
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-herald", ActionSpeak, ActionArgs{Target: herald, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == herald {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The herald is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-afresh-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnAfreshRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAfresh(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAfreshSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAfresh(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-afresh"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAfreshSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAfresh(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackAfresh(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackAfresh(t)
}

func freshAnswerDrawsAttentionBackAfresh(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAnewMissIsHeard(t)
	const baker, guest, player, steward, valet, clerk = "town/baker", "town/guest", "town/player", "town/steward", "town/valet", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[steward] = SpatialEntity{Name: "steward", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, steward} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == steward
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-steward", ActionSpeak, ActionArgs{Target: steward, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == steward {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The steward is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[valet] = SpatialEntity{Name: "valet", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, valet, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == valet
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-valet", ActionSpeak, ActionArgs{Target: valet, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == valet {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The valet is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-afresh", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestRepeatedLineAfterTheAnewMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheAnewMissIsHeard(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-anew-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheAnewMiss(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheAnewMissIsHeard(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "anew-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheAnewMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheAnewMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheAnewMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheAnewMissIsHeard(t)
}

func nextCircleAfterTheAnewMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAnew(t)
	const baker, guest, player, envoy, clerk = "town/baker", "town/guest", "town/player", "town/envoy", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[envoy] = SpatialEntity{Name: "envoy", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, envoy, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == envoy
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-envoy", ActionSpeak, ActionArgs{Target: envoy, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == envoy {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The envoy is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-anew-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnAnewRepliesSurviveReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAnew(t)
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "reopened-baker-anew"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "reopened-guest-anew"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAnewSplitIsWhatTheyRepeat(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAnew(t)
	const baker, guest, customer = "town/baker", "town/guest", "town/customer"
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		c.town.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "ask-baker-anew"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(baker, r)
	}
	if r := ask(guest, "ask-guest-anew"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") {
		t.Fatal(guest, r)
	}
}

func TestDrawnAnewSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAnew(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackAnew(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackAnew(t)
}

func freshAnswerDrawsAttentionBackAnew(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	const baker, guest, player, pilot, guard, clerk = "town/baker", "town/guest", "town/player", "town/pilot", "town/guard", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[pilot] = SpatialEntity{Name: "pilot", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, pilot} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == pilot
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-pilot", ActionSpeak, ActionArgs{Target: pilot, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == pilot {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The pilot is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-anew", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[guard] = SpatialEntity{Name: "guard", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, guard, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == guard
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-guard", ActionSpeak, ActionArgs{Target: guard, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == guard {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The guard is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-anew", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheFurtherMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheFurtherMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheFurtherMissIsHeard(t)
}

func nextCircleAfterTheFurtherMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	const baker, guest, player, scout, clerk = "town/baker", "town/guest", "town/player", "town/scout", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[scout] = SpatialEntity{Name: "scout", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, scout, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == scout
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-scout", ActionSpeak, ActionArgs{Target: scout, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == scout {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The scout is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-further-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnYetAgainSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackYetAgain(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackYetAgain(t)
}

func freshAnswerDrawsAttentionBackYetAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheLatestMissIsHeard(t)
	const baker, guest, player, guide, host, clerk = "town/baker", "town/guest", "town/player", "town/guide", "town/host", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[guide] = SpatialEntity{Name: "guide", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, guide} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == guide
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-guide", ActionSpeak, ActionArgs{Target: guide, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == guide {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The guide is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[host] = SpatialEntity{Name: "host", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, host, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == host
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-host", ActionSpeak, ActionArgs{Target: host, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == host {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The host is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-yet-again", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheLatestMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheLatestMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheLatestMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheLatestMissIsHeard(t)
}

func nextCircleAfterTheLatestMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	const baker, guest, player, rider, clerk = "town/baker", "town/guest", "town/player", "town/rider", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[rider] = SpatialEntity{Name: "rider", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rider, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == rider
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rider", ActionSpeak, ActionArgs{Target: rider, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == rider {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The rider is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-latest-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnOnceMoreSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackOnceMore(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackOnceMore(t)
}

func freshAnswerDrawsAttentionBackOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheSecondMissIsHeard(t)
	const baker, guest, player, miller, page, clerk = "town/baker", "town/guest", "town/player", "town/miller", "town/page", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[miller] = SpatialEntity{Name: "miller", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, miller} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == miller
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-miller", ActionSpeak, ActionArgs{Target: miller, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == miller {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The miller is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[page] = SpatialEntity{Name: "page", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, page, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == page
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-page", ActionSpeak, ActionArgs{Target: page, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == page {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The page is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-once-more", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheSecondMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheSecondMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheSecondMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheSecondMissIsHeard(t)
}

func nextCircleAfterTheSecondMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAgain(t)
	const baker, guest, player, courier, clerk = "town/baker", "town/guest", "town/player", "town/courier", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[courier] = SpatialEntity{Name: "courier", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, courier, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == courier
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-courier", ActionSpeak, ActionArgs{Target: courier, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == courier {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The courier is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-second-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestDrawnAgainSplitSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := freshAnswerDrawsAttentionBackAgain(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestFreshAnswerDrawsAttentionBackAgain(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsAttentionBackAgain(t)
}

func freshAnswerDrawsAttentionBackAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheMissIsHeard(t)
	const baker, guest, player, patron, regular, clerk = "town/baker", "town/guest", "town/player", "town/patron", "town/regular", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[patron] = SpatialEntity{Name: "patron", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, patron} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == patron
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-patron", ActionSpeak, ActionArgs{Target: patron, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == patron {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The patron is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[regular] = SpatialEntity{Name: "regular", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, regular, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == regular
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-regular", ActionSpeak, ActionArgs{Target: regular, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == regular {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The regular is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "circle-again", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestHeardCircleAfterTheMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextCircleAfterTheMissIsHeard(t)
	const baker, guest = "town/baker", "town/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	afterGuest, err := c.Journal(guest)
	afterBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(afterGuest) == 0 || len(afterBaker) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(afterGuest[len(afterGuest)-1:])
	bakerText := journalSpeech(afterBaker[len(afterBaker)-1:])
	if journalSpeech(beforeGuest) != journalSpeech(afterGuest) || journalSpeech(beforeBaker) != journalSpeech(afterBaker) ||
		!strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestNextCircleAfterTheMissIsHeard(t *testing.T) {
	t.Parallel()
	nextCircleAfterTheMissIsHeard(t)
}

func nextCircleAfterTheMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsTheBringerBack(t)
	const baker, guest, player, zeal, clerk = "town/baker", "town/guest", "town/player", "town/zeal", "town/clerk"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" || c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention, c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[zeal] = SpatialEntity{Name: "zeal", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, zeal, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == zeal
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-zeal", ActionSpeak, ActionArgs{Target: zeal, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == zeal {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The zeal is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "after-the-miss", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestFreshAnswerDrawsTheBringerBack(t *testing.T) {
	t.Parallel()
	freshAnswerDrawsTheBringerBack(t)
}

func freshAnswerDrawsTheBringerBack(t *testing.T) *Coordinator {
	t.Helper()
	c := fadedBringerHearsTheCircle(t)
	const baker, guest, player, visitor, calm, clerk = "town/baker", "town/guest", "town/player", "town/visitor", "town/calm", "town/clerk"
	heard := c.town.Entities[guest].Placement
	station := c.town.Entities[player].Placement
	c.town.Entities[visitor] = SpatialEntity{Name: "visitor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, visitor} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == visitor
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-visitor", ActionSpeak, ActionArgs{Target: visitor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == visitor {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The visitor is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "draw-back", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.town.Entities[guest].Attention != player || !c.town.Entities[guest].Occupied || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	c.town.Entities[calm] = SpatialEntity{Name: "calm", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, calm, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == calm
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-calm", ActionSpeak, ActionArgs{Target: calm, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == calm {
			open = note
		}
	}
	choices, err = c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The calm is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "again-later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestPages, err := c.Journal(guest)
	bakerPages, err2 := c.Journal(baker)
	if err != nil || err2 != nil || len(guestPages) == 0 || len(bakerPages) == 0 {
		t.Fatal(err, err2)
	}
	guestText := journalSpeech(guestPages[len(guestPages)-1:])
	bakerText := journalSpeech(bakerPages[len(bakerPages)-1:])
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "I heard the customer speak from the other table.") || !strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func askFadedBringer(c *Coordinator, name string) Result {
	const guest, customer = "town/guest", "town/customer"
	who := c.town.Entities[guest]
	who.Placement = c.town.Entities[customer].Placement
	c.town.Entities[guest] = who
	return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: guest, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
}

func TestFadedBringerSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := fadedBringerHearsTheCircle(t)
	const guest = "town/guest"
	before, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") || restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied {
		t.Fatal(text, restored.Entities[guest].Attention, restored.Entities[guest].Occupied)
	}
}

func TestFadedBringerHearsTheCircle(t *testing.T) {
	t.Parallel()
	fadedBringerHearsTheCircle(t)
}

func fadedBringerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c := fadedFreshAnswerHearsTheCircle(t)
	const guest = "town/guest"
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention)
	}
	pages, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(text)
	}
	return c
}

func TestFadedFreshAnswerReleasesAttention(t *testing.T) {
	t.Parallel()
	fadedFreshAnswerHearsTheCircle(t)
}

func fadedFreshAnswerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c, heard, station := attentionDrawnBack(t)
	const baker, player = "town/baker", "town/player"
	if c.town.Entities[baker].Attention == "" || !c.town.Entities[baker].Occupied {
		t.Fatal(c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	for _, name := range []string{"quiet-a", "quiet-b", "quiet-c", "quiet-d"} {
		if !c.town.Entities[baker].Occupied {
			break
		}
		for _, id := range []string{baker, player} {
			who := c.town.Entities[id]
			who.Placement = station
			who.Seated = false
			c.town.Entities[id] = who
		}
		if r := c.Submit(player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") {
			t.Fatal(r)
		}
	}
	if c.town.Entities[baker].Occupied || c.town.Entities[baker].Attention != "" {
		t.Fatal(c.town.Entities[baker].Occupied, c.town.Entities[baker].Attention)
	}
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(text)
	}
	return c
}

func TestFreshHeavyAnswerDrawsAttentionBack(t *testing.T) {
	t.Parallel()
	c, heard, station := attentionDrawnBack(t)
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal("town/baker")
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities["town/baker"].Attention != "" || !strings.Contains(journalSpeech(pages), "I was following another conversation. I missed what they said.") {
		t.Fatal(c.town.Entities["town/baker"].Attention, journalSpeech(pages))
	}
}

func attentionDrawnBack(t *testing.T) (*Coordinator, Placement, Placement) {
	t.Helper()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, clerk = "town/baker", "town/porter", "town/player", "town/guest", "town/spare", "town/clerk"
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.town.Entities[baker].Attention != "" {
		t.Fatal(r, c.town.Entities[baker].Attention)
	}
	for _, id := range []string{baker, player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == player
		c.town.Entities[id] = who
	}
	if r := c.Submit(baker, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == player {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, baker)
	if err != nil {
		t.Fatal(err)
	}
	var heavy SpeechLine
	for _, choice := range choices {
		if choice.Words == "The player is taking a breather." && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: heavy})); r.Status != "accepted" || c.town.Entities[baker].Attention != guest {
		t.Fatal(r, c.town.Entities[baker].Attention)
	}
	return c, heard, station
}

func finishDrawnAside(t *testing.T, c *Coordinator, heard, station Placement) {
	t.Helper()
	const baker, guest, player, spare, clerk = "town/baker", "town/guest", "town/player", "town/spare", "town/clerk"
	c.town.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: station}
	for _, id := range []string{player, spare, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		person := c.town.Entities[id]
		person.Placement = station
		person.Seated = false
		c.town.Entities[id] = person
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
}

func TestRoutineAnswerReleasesTheBringer(t *testing.T) {
	t.Parallel()
	releasedBringerHearsTheCircle(t)
}

func releasedBringerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, clerk = "town/baker", "town/porter", "town/player", "town/guest", "town/spare", "town/clerk"
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.town.Entities[guest].Attention != baker {
		t.Fatal(r, c.town.Entities[guest].Attention)
	}
	for _, id := range []string{guest, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "guest-routine", ActionSpeak, ActionArgs{Target: guest, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[guest].Attention != "" || c.town.Entities[guest].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied)
	}
	c.town.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: station}
	for _, id := range []string{player, spare, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[clerk] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(clerk, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(clerk, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestJournal, err := c.Journal(guest)
	bakerJournal, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	guestText, bakerText := journalSpeech(guestJournal), journalSpeech(bakerJournal)
	if !strings.Contains(guestText, "I heard the customer speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the customer speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestUnrestoredMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := weightLiftedAfterTheMiss(t)
	const baker, customer = "town/baker", "town/customer"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || strings.Contains(text, "other table") || restored.Entities[baker].Occupied {
		t.Fatal(text, restored.Entities[baker].Occupied)
	}
	if r := c.Submit(customer, spatialProposal(c, "reopened", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
}

func TestRoutineAskerStillHearsTheCheckIn(t *testing.T) {
	t.Parallel()
	c := weightLiftedAfterTheMiss(t)
	const baker, player = "town/baker", "town/player"
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[player].Placement
	who.Seated = false
	c.town.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") ||
		strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(journalSpeech(pages))
	}
}

func TestHeardLineIsWhatGetsRepeated(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, customer = "town/baker", "town/customer"
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[customer].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(customer, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(journalSpeech(pages))
	}
}

func TestRoutineAskerDoesNotHearTheOtherCircle(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, player = "town/baker", "town/player"
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[player].Placement
	who.Seated = false
	c.town.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
}

func TestSplitAccountSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, player, customer = "town/baker", "town/player", "town/customer"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[player].Placement
	who.Seated = false
	c.town.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	who = c.town.Entities[baker]
	who.Placement = c.town.Entities[customer].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(customer, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "felt fine") {
		t.Fatal(r)
	}
}

func TestYieldedListenerHearsThatTheyLetThemGoFirst(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, neighbor = "town/baker", "town/neighbor"
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[neighbor].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(neighbor, spatialProposal(c, "yield", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(journalSpeech(pages))
	}
}

func TestYieldSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, neighbor = "town/baker", "town/neighbor"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[neighbor].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(neighbor, spatialProposal(c, "yield", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestOutsiderHearsTheYield(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, spare = "town/baker", "town/spare"
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[spare].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(spare, spatialProposal(c, "outside", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(journalSpeech(pages))
	}
}

func TestCheckInReplyLeavesTheOutsiderAccount(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, player, spare = "town/baker", "town/player", "town/spare"
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[player].Placement
	who.Seated = false
	c.town.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	who = c.town.Entities[baker]
	who.Placement = c.town.Entities[spare].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(spare, spatialProposal(c, "outside", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(journalSpeech(pages))
	}
}

func TestCheckInThenOutsiderSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	const baker, player, spare = "town/baker", "town/player", "town/spare"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[player].Placement
	who.Seated = false
	c.town.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	who = c.town.Entities[baker]
	who.Placement = c.town.Entities[spare].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(spare, spatialProposal(c, "outside", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestNextWordsGetThroughAfterTheLift(t *testing.T) {
	t.Parallel()
	c := nextWordsAfterTheLift(t)
	pages, err := c.Journal("town/baker")
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
}

func nextWordsAfterTheLift(t *testing.T) *Coordinator {
	t.Helper()
	c := weightLiftedAfterTheMiss(t)
	const baker, player, guest, spare, customer, neighbor = "town/baker", "town/player", "town/guest", "town/spare", "town/customer", "town/neighbor"
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	hide := c.town.Entities[customer].Placement
	found := false
	for y := 0; y < roomHeight && !found; y++ {
		for x := 0; x < roomWidth; x++ {
			heard := hide
			heard.Cell.X, heard.Cell.Y = x, y
			if heard == hide || !c.town.isFloorCell(heard.Cell) {
				continue
			}
			who := c.town.Entities[baker]
			who.Placement, who.Seated = heard, false
			c.town.Entities[baker] = who
			view, err := c.town.Observe(c.scope, baker)
			if err == nil && view.hasTarget(customer) && view.hasTarget(neighbor) && view.hasTarget(player) && view.hasTarget(guest) &&
				c.town.soundReaches(hide.Cell, heard.Cell, conversationReach) {
				found = true
				break
			}
		}
	}
	if !found || c.town.Entities[baker].Occupied {
		t.Fatal(found, c.town.Entities[baker].Occupied)
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "next", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	return c
}

func TestLiftedWeightLeavesTheMiss(t *testing.T) {
	t.Parallel()
	c := weightLiftedAfterTheMiss(t)
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func weightLiftedAfterTheMiss(t *testing.T) *Coordinator {
	t.Helper()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, customer = "town/baker", "town/porter", "town/player", "town/guest", "town/spare", "town/customer"
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	missed, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(missed), "I missed what they said.") || strings.Contains(journalSpeech(missed), "other table") {
		t.Fatal(journalSpeech(missed))
	}
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[customer].Placement
	c.town.Entities[baker] = who
	if r := c.Submit(customer, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	return c
}

func TestRoutineAnswerLiftsTheDeliveryWeight(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the delivery time to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentAnswersBothCircles(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, false)
	const baker, porter, customer = "town/baker", "town/porter", "town/customer"
	var said []string
	for _, e := range c.History() {
		if e.ActorID == porter && e.Payload.Dialogue.Statement.Intent == "both" {
			said = append(said, e.Payload.Target+" "+e.Payload.Dialogue.Words)
		}
	}
	if len(said) != 2 || !strings.Contains(said[0], baker) || !strings.Contains(said[0], "Two trays.") ||
		!strings.Contains(said[1], customer) || !strings.Contains(said[1], "At noon.") || strings.Contains(said[0], "At noon.") || strings.Contains(said[1], "Two trays.") {
		t.Fatal(said)
	}
	ask := func(who, id string) Result {
		at := c.town.Entities[who].Placement
		listener := c.town.Entities[porter]
		listener.Placement = at
		c.town.Entities[porter] = listener
		return c.Submit(who, spatialProposal(c, id, ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "check-in"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the baker ask the player how they were holding up.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask(customer, "greeting"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "holding up") {
		t.Fatal(r)
	}
	again := 0
	for _, e := range c.History() {
		if e.ActorID == porter && e.Payload.Dialogue.Statement.Intent == "both" {
			again++
		}
	}
	if again != 2 {
		t.Fatal(again)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentAsksToRepeatOverlap(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, true, false, false)
	const baker, porter, customer = "town/baker", "town/porter", "town/customer"
	var said []string
	for _, e := range c.History() {
		if e.ActorID == porter && e.Payload.Dialogue.Statement.Intent == "both" {
			said = append(said, e.Payload.Target+" "+e.Payload.Dialogue.Words)
		}
	}
	if len(said) != 2 || !strings.Contains(said[0], baker) || !strings.Contains(said[0], "Two trays.") ||
		!strings.Contains(said[1], customer) || !strings.Contains(said[1], "Could you say that again? I missed what you said.") ||
		strings.Contains(said[1], "other table") || strings.Contains(said[1], "Hello from") || strings.Contains(said[1], "At noon.") {
		t.Fatal(said)
	}
	ask := func(who, id string) Result {
		at := c.town.Entities[who].Placement
		listener := c.town.Entities[porter]
		listener.Placement = at
		c.town.Entities[porter] = listener
		return c.Submit(who, spatialProposal(c, id, ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "check-in"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the baker ask the player how they were holding up.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask(customer, "again"); r.Status != "accepted" || !strings.Contains(r.Message, "Could you say that again? I missed what you said.") ||
		strings.Contains(r.Message, "other table") || strings.Contains(r.Message, "Hello from") {
		t.Fatal(r)
	}
	again := 0
	for _, e := range c.History() {
		if e.ActorID == porter && e.Payload.Dialogue.Statement.Intent == "both" {
			again++
		}
	}
	if again != 2 {
		t.Fatal(again)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerMissesTheOtherCircle(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, true, false)
	const baker, porter, customer, calm = "town/baker", "town/porter", "town/customer", "town/calm"
	var said []string
	for _, e := range c.History() {
		if e.ActorID == porter && e.Payload.Dialogue.Statement.Intent == "both" {
			said = append(said, e.Payload.Target+" "+e.Payload.Dialogue.Words)
		}
	}
	if len(said) != 2 || !strings.Contains(said[0], baker) || !strings.Contains(said[0], "Two trays.") ||
		!strings.Contains(said[1], customer) || !strings.Contains(said[1], "Could you say that again? I missed what you said.") ||
		strings.Contains(said[1], "other table") || strings.Contains(said[1], "At noon.") {
		t.Fatal(said)
	}
	calmJournal, err := c.Journal(calm)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(calmJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(calmJournal))
	}
	at := c.town.Entities[customer].Placement
	who := c.town.Entities[porter]
	who.Placement = at
	c.town.Entities[porter] = who
	if r := c.Submit(customer, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerEases(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, true, true)
	const baker, porter, spare = "town/baker", "town/porter", "town/spare"
	if c.town.Entities[porter].Occupied {
		t.Fatal("still occupied")
	}
	pages, err := c.Journal(porter)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(journalSpeech(pages))
	}
	station := c.town.Entities["town/player"].Placement
	for _, id := range []string{baker, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[spare] {
		if note.Overheard && note.Open && note.Target == "town/player" {
			open = note
		}
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The player is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(spare, spatialProposal(c, "ease", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	after, err := c.Journal(porter)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[porter].Occupied || !strings.Contains(journalSpeech(after), "I heard the customer speak from the other table.") || !strings.Contains(journalSpeech(after), "I missed what they said.") {
		t.Fatal(journalSpeech(after))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerOccupiesTheSpeaker(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, guest, spare = "town/baker", "town/porter", "town/guest", "town/spare"
	if !c.town.Entities[guest].Occupied || c.town.Entities[porter].Occupied {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[porter].Occupied)
	}
	who := c.town.Entities[guest]
	who.Placement = c.town.Entities[porter].Placement
	c.town.Entities[guest] = who
	station := c.town.Entities["town/player"].Placement
	for _, id := range []string{baker, spare} {
		at := c.town.Entities[id]
		at.Placement = station
		c.town.Entities[id] = at
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[spare] {
		if note.Overheard && note.Open && note.Target == "town/player" {
			open = note
		}
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The player is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(spare, spatialProposal(c, "occupy", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestJournal, err := c.Journal(guest)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if c.town.Entities[guest].Occupied || !strings.Contains(journalSpeech(guestJournal), "I missed what they said.") || strings.Contains(journalSpeech(guestJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(guestJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyNewsOccupiesTheListener(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if !c.town.Entities[baker].Occupied || c.town.Entities[porter].Occupied {
		t.Fatal(c.town.Entities[baker].Occupied, c.town.Entities[porter].Occupied)
	}
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		if id == spare {
			who.Seated = true
		}
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	heard := c.town.Entities[porter].Placement
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		if id == spare {
			who.Seated = true
		}
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "told", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestRoutineAnswerLeavesTheCircleOpen(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyFeelingOutlastsTheSubject(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "other-subject", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") || !c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyFeelingFades(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, name := range []string{"quiet-a", "quiet-b", "quiet-c", "quiet-d"} {
		if !c.town.Entities[baker].Occupied {
			break
		}
		for _, id := range []string{baker, player} {
			who := c.town.Entities[id]
			who.Placement = station
			who.Seated = false
			c.town.Entities[id] = who
		}
		if r := c.Submit(player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Entities[baker].Occupied {
		t.Fatal("still occupied")
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerReinforcesTheFeeling(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "town/baker", "town/porter", "town/player", "town/guest", "town/spare"
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	news := func(name string) {
		t.Helper()
		for _, id := range []string{baker, player} {
			who := c.town.Entities[id]
			who.Placement = station
			who.Seated = false
			c.town.Entities[id] = who
		}
		if r := c.Submit(player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") {
			t.Fatal(r)
		}
	}
	news("before")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("faded before the fresh answer")
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.town.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var reinforce SpeechLine
	for _, choice := range choices {
		if choice.Words == "The player is taking a breather." {
			reinforce = choice.Line
		}
	}
	if reinforce.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(spare, spatialProposal(c, "reinforce", ActionSpeak, ActionArgs{Target: baker, Speech: reinforce})); r.Status != "accepted" || !c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	news("after-a")
	news("after-b")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("faded despite the fresh answer")
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == spare {
			open = note
		}
	}
	again, err := c.DialogueChoices(guest, player)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range again {
		if choice.Words == "The spare is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(again)
	}
	if r := c.Submit(guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyNewsStaysWithTheAsker(t *testing.T) {
	t.Parallel()
	c := residentBetween(t, false, false, true)
	const baker, player, spare = "town/baker", "town/player", "town/spare"
	heardNews := false
	for _, note := range c.town.Notebooks[player] {
		if note.Heard && note.Condition == resting {
			heardNews = true
		}
	}
	if !heardNews || c.town.Entities[player].Occupied || !c.town.Entities[baker].Occupied {
		t.Fatal(heardNews, c.town.Entities[player].Occupied, c.town.Entities[baker].Occupied)
	}
	heard := c.town.Entities["town/porter"].Placement
	station := c.town.Entities[player].Placement
	playerAt := c.town.Entities[player]
	playerAt.Placement = heard
	playerAt.Seated = false
	c.town.Entities[player] = playerAt
	for _, id := range []string{baker, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.Seated = false
		c.town.Entities[id] = who
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var told SpeechLine
	for _, choice := range choices {
		if choice.Words == "The player is taking a breather." {
			told = choice.Line
		}
	}
	if told.Source == 0 {
		t.Fatal(choices)
	}
	if r := c.Submit(spare, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: told})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[player].Occupied || !c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[player].Occupied, c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func residentBetween(t *testing.T, overlap, weighted, spare bool) *Coordinator {
	t.Helper()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player, guest, customer = "town/baker", "town/porter", "town/player", "town/guest", "town/customer"
	c.town.ContentVersion = answerFirstVersion
	spot := c.town.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := c.town.Entities[id]
		actor.Placement = spot
		c.town.Entities[id] = actor
	}
	seated := c.town.Entities[player]
	seated.Seated = true
	c.town.Entities[player] = seated
	c.town.Entities[guest] = SpatialEntity{Name: "guest", Kind: Actor, Placement: spot}
	if spare {
		c.town.Entities["town/spare"] = SpatialEntity{Name: "spare", Kind: Actor, Placement: spot}
	}
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, player, guest} {
		actor := c.town.Entities[id]
		actor.Placement = spot
		if id == player {
			actor.Seated = true
		}
		c.town.Entities[id] = actor
	}
	doorY := c.town.Entities["town/door"].Placement.Cell.Y
	hidden := false
	var hide Placement
	for y := 0; y < roomHeight; y++ {
		if y == doorY {
			continue
		}
		hide = c.town.Entities["town/door"].Placement
		hide.Cell.X, hide.Cell.Y = 0, y
		away := c.town.Entities[porter]
		away.Placement, away.Seated = hide, false
		c.town.Entities[porter] = away
		view, err := c.town.Observe(scope, porter)
		if err == nil && !view.hasTarget(baker) && !view.hasTarget(player) {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("no cell hides the other conversation")
	}
	c.town.Entities[customer] = SpatialEntity{Name: "customer", Kind: Actor, Placement: hide}
	const neighbor = "town/neighbor"
	c.town.Entities[neighbor] = SpatialEntity{Name: "neighbor", Kind: Actor, Placement: hide, Seated: overlap}
	found := false
	for y := 0; y < roomHeight && !found; y++ {
		for x := 0; x < roomWidth; x++ {
			at := hide
			at.Cell.X, at.Cell.Y = x, y
			if at == hide || !c.town.isFloorCell(at.Cell) {
				continue
			}
			who := c.town.Entities[porter]
			who.Placement, who.Seated, who.Fatigue = at, false, 0
			c.town.Entities[porter] = who
			view, err := c.town.Observe(scope, porter)
			if err == nil && view.hasTarget(baker) && view.hasTarget(player) && view.hasTarget(customer) && view.hasTarget(neighbor) &&
				c.town.soundReaches(hide.Cell, at.Cell, conversationReach) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("no cell sees both circles")
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[guest] {
		if note.Overheard && note.Open && note.Target == player {
			open = note
		}
	}
	choices, err := c.DialogueChoices(guest, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The player is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if weighted {
		who := c.town.Entities[porter]
		who.Occupied = true
		c.town.Entities[porter] = who
		c.town.Entities["town/calm"] = SpatialEntity{Name: "calm", Kind: Actor, Placement: who.Placement}
	}
	if r := c.Submit(guest, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	return c
}

func TestSpeechBeyondEarshotStaysMissing(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, true, false, false, false)
	const porter, customer, zeal = "town/porter", "town/customer", "town/zeal"
	nearJournal, err := c.Journal(porter)
	farJournal, err2 := c.Journal(zeal)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(nearJournal), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(farJournal), "other table") {
		t.Fatal(journalSpeech(nearJournal), journalSpeech(farJournal))
	}
	at := c.town.Entities[customer].Placement
	who := c.town.Entities[zeal]
	who.Placement = at
	c.town.Entities[zeal] = who
	if r := c.Submit(customer, spatialProposal(c, "closer", ActionSpeak, ActionArgs{Target: zeal, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "other table") || strings.Contains(r.Message, "customer speak") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestMissedLineSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, true, false, false)
	const zeal, baker = "town/zeal", "town/baker"
	before, err := c.Journal(zeal)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	after, err := c.Journal(zeal)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I was following another conversation. I missed what they said.") || strings.Contains(text, "other table") {
		t.Fatal(journalSpeech(before), text)
	}
	if restored.Entities[zeal].Attention != baker {
		t.Fatal(restored.Entities[zeal].Attention)
	}
}

func separateCircle(t *testing.T, neighborSeated, between bool) *Coordinator {
	t.Helper()
	return separateCircleFar(t, neighborSeated, between, false, false, false, false)
}

func TestAttentionSwitchLeavesTheMiss(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, true, false, false)
	const porter, customer, zeal = "town/porter", "town/customer", "town/zeal"
	nearJournal, err := c.Journal(porter)
	awayJournal, err2 := c.Journal(zeal)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(nearJournal), "I heard the customer speak from the other table.") ||
		!strings.Contains(journalSpeech(awayJournal), "I was following another conversation. I missed what they said.") ||
		strings.Contains(journalSpeech(awayJournal), "other table") {
		t.Fatal(journalSpeech(nearJournal), journalSpeech(awayJournal))
	}
	who := c.town.Entities[zeal]
	who.Attention = customer
	who.Placement = c.town.Entities[customer].Placement
	c.town.Entities[zeal] = who
	if r := c.Submit(customer, spatialProposal(c, "switch", ActionSpeak, ActionArgs{Target: zeal, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestFragmentHidesTheSpeaker(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, false, true, false)
	const baker, visitor = "town/baker", "town/visitor"
	pages, err := c.Journal(visitor)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I heard “after closing.” I don't know who spoke.") || strings.Contains(journalSpeech(pages), "customer") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(journalSpeech(pages))
	}
	who := c.town.Entities[visitor]
	who.Placement = c.town.Entities[baker].Placement
	c.town.Entities[visitor] = who
	if r := c.Submit(baker, spatialProposal(c, "fragment", ActionSpeak, ActionArgs{Target: visitor, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestMurmurIsNotWords(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, false, false, true)
	const baker, listener = "town/baker", "town/murmur"
	pages, err := c.Journal(listener)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I heard a murmur.") || strings.Contains(journalSpeech(pages), "after closing") || strings.Contains(journalSpeech(pages), "customer") {
		t.Fatal(journalSpeech(pages))
	}
	who := c.town.Entities[listener]
	who.Placement = c.town.Entities[baker].Placement
	c.town.Entities[listener] = who
	if r := c.Submit(baker, spatialProposal(c, "murmur", ActionSpeak, ActionArgs{Target: listener, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		strings.Contains(r.Message, "after closing") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestFragmentRetellingKeepsTheSpeakerUnknown(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, false, true, false)
	const visitor, clerk = "town/visitor", "town/clerk"
	c.town.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: c.town.Entities[visitor].Placement}
	before, err := c.Journal(clerk)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(journalSpeech(before), "after closing") || strings.Contains(journalSpeech(before), "customer") {
		t.Fatal(journalSpeech(before))
	}
	ask := func(name, from, to, topic string) Result {
		t.Helper()
		return c.Submit(from, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: to, Speech: SpeechLine{Topic: topic, Intent: "ask", Tone: "curious"}}))
	}
	if r := ask("news", visitor, clerk, "news"); r.Status != "accepted" || strings.Contains(r.Message, "after closing") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask("hearsay", visitor, clerk, "hearsay"); r.Status != "accepted" || strings.Contains(r.Message, "after closing") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask("retell", clerk, visitor, "conversation"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	pages, err := c.Journal(clerk)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I heard “after closing.” I don't know who spoke.") || strings.Contains(journalSpeech(pages), "customer") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(journalSpeech(pages))
	}
	if r := ask("again", visitor, clerk, "conversation"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentKeepsTheCircleTheyJoined(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, false, true, false)
	const baker, porter, clerk = "town/baker", "town/porter", "town/clerk"
	spot := c.town.Entities[baker].Placement
	for _, id := range []string{porter, clerk} {
		who := c.town.Entities[id]
		if id == clerk {
			who = SpatialEntity{Name: "clerk", Kind: Actor}
		}
		who.Placement = spot
		c.town.Entities[id] = who
	}
	if r := c.Submit(porter, spatialProposal(c, "joined", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The player said you were taking a breather.") || strings.Contains(r.Message, "after closing") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := c.Submit(clerk, spatialProposal(c, "outside", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "checked in") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestFragmentSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := separateCircleFar(t, false, false, false, false, true, false)
	const visitor, clerk = "town/visitor", "town/clerk"
	c.town.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: c.town.Entities[visitor].Placement}
	if r := c.Submit(clerk, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: visitor, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") {
		t.Fatal(r)
	}
	heard, err := c.Journal(visitor)
	passed, err2 := c.Journal(clerk)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.town = restored
	heardAgain, err := c.Journal(visitor)
	passedAgain, err2 := c.Journal(clerk)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	heardText, passedText := journalSpeech(heardAgain), journalSpeech(passedAgain)
	if journalSpeech(heard) != heardText || journalSpeech(passed) != passedText ||
		!strings.Contains(heardText, "I heard “after closing.” I don't know who spoke.") ||
		!strings.Contains(passedText, "I heard “after closing.” I don't know who spoke.") ||
		strings.Contains(heardText, "customer") || strings.Contains(passedText, "customer") ||
		strings.Contains(heardText, "other table") || strings.Contains(passedText, "other table") {
		t.Fatal(heardText, passedText)
	}
	if r := c.Submit(visitor, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: clerk, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
}

func separateCircleFar(t *testing.T, neighborSeated, between, far, attend, fragment, murmur bool) *Coordinator {
	t.Helper()
	scope := Scope{"town", "main"}
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player, customer = "town/baker", "town/porter", "town/player", "town/customer"
	c.town.ContentVersion = answerFirstVersion
	spot := c.town.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := c.town.Entities[id]
		actor.Placement = spot
		c.town.Entities[id] = actor
	}
	seated := c.town.Entities[porter]
	seated.Seated = true
	c.town.Entities[porter] = seated
	if between {
		c.town.Entities["town/guest"] = SpatialEntity{Name: "guest", Kind: Actor, Placement: spot}
	}
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, player} {
		actor := c.town.Entities[id]
		actor.Placement = spot
		c.town.Entities[id] = actor
	}
	doorY := c.town.Entities["town/door"].Placement.Cell.Y
	hidden := false
	var hide Placement
	for y := 0; y < roomHeight; y++ {
		if y == doorY {
			continue
		}
		hide = c.town.Entities["town/door"].Placement
		hide.Cell.X, hide.Cell.Y = 0, y
		away := c.town.Entities[porter]
		away.Placement, away.Seated = hide, false
		c.town.Entities[porter] = away
		view, err := c.town.Observe(scope, porter)
		if err == nil && !view.hasTarget(baker) && !view.hasTarget(player) {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("no cell hides the other conversation")
	}
	c.town.Entities[customer] = SpatialEntity{Name: "customer", Kind: Actor, Placement: hide}
	const neighbor = "town/neighbor"
	c.town.Entities[neighbor] = SpatialEntity{Name: "neighbor", Kind: Actor, Placement: hide, Seated: neighborSeated}
	if between {
		const guest = "town/guest"
		found := false
		var at Placement
		for y := 0; y < roomHeight && !found; y++ {
			for x := 0; x < roomWidth; x++ {
				at = hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.town.isFloorCell(at.Cell) {
					continue
				}
				who := c.town.Entities[guest]
				who.Placement = at
				c.town.Entities[guest] = who
				view, err := c.town.Observe(scope, guest)
				if err == nil && view.hasTarget(baker) && view.hasTarget(player) && view.hasTarget(customer) && view.hasTarget(neighbor) &&
					c.town.soundReaches(hide.Cell, at.Cell, conversationReach) {
					found = true
					break
				}
			}
		}
		if !found {
			t.Fatal("no cell sees both circles")
		}
	}
	if far {
		const zeal = "town/zeal"
		c.town.Entities[zeal] = SpatialEntity{Name: "zeal", Kind: Actor, Placement: hide}
		found := false
		for y := 0; y < roomHeight && !found; y++ {
			for x := 0; x < roomWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.town.isFloorCell(at.Cell) {
					continue
				}
				who := c.town.Entities[zeal]
				who.Placement = at
				c.town.Entities[zeal] = who
				view, err := c.town.Observe(scope, zeal)
				if err != nil || !view.hasTarget(customer) || !view.hasTarget(neighbor) || c.town.soundReaches(hide.Cell, at.Cell, conversationReach+1) {
					continue
				}
				found = true
				break
			}
		}
		if !found {
			t.Fatal("no cell sees the other table from beyond earshot")
		}
	}
	if attend {
		const zeal = "town/zeal"
		c.town.Entities[zeal] = SpatialEntity{Name: "zeal", Kind: Actor, Placement: hide, Attention: baker}
		found := false
		for y := 0; y < roomHeight && !found; y++ {
			for x := 0; x < roomWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.town.isFloorCell(at.Cell) {
					continue
				}
				who := c.town.Entities[zeal]
				who.Placement = at
				c.town.Entities[zeal] = who
				view, err := c.town.Observe(scope, zeal)
				if err != nil || !view.hasTarget(customer) || !view.hasTarget(neighbor) || !c.town.soundReaches(hide.Cell, at.Cell, conversationReach) {
					continue
				}
				found = true
				break
			}
		}
		if !found {
			t.Fatal("no cell hears the other table")
		}
	}
	if fragment {
		const visitor = "town/visitor"
		c.town.Entities[visitor] = SpatialEntity{Name: "visitor", Kind: Actor, Placement: hide}
		found := false
		for y := 0; y < roomHeight && !found; y++ {
			for x := 0; x < roomWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.town.isFloorCell(at.Cell) {
					continue
				}
				who := c.town.Entities[visitor]
				who.Placement = at
				c.town.Entities[visitor] = who
				view, err := c.town.Observe(scope, visitor)
				if err != nil || view.hasTarget(customer) || !c.town.soundReaches(hide.Cell, at.Cell, fragmentReach) {
					continue
				}
				found = true
				break
			}
		}
		if !found {
			t.Fatal("no cell hears the speaker without seeing them")
		}
	}
	if murmur {
		const listener = "town/murmur"
		c.town.Entities[listener] = SpatialEntity{Name: "murmur", Kind: Actor, Placement: hide}
		found := false
		for y := 0; y < roomHeight && !found; y++ {
			for x := 0; x < roomWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.town.isFloorCell(at.Cell) {
					continue
				}
				who := c.town.Entities[listener]
				who.Placement = at
				c.town.Entities[listener] = who
				view, err := c.town.Observe(scope, listener)
				if err != nil || view.hasTarget(customer) || c.town.soundReaches(hide.Cell, at.Cell, fragmentReach) || !c.town.soundReaches(hide.Cell, at.Cell, murmurReach) {
					continue
				}
				found = true
				break
			}
		}
		if !found {
			t.Fatal("no cell hears only a murmur")
		}
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[player] {
		if note.Overheard && note.Open && note.Target == porter {
			open = note
		}
	}
	choices, err := c.DialogueChoices(player, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == "The porter is taking a breather." {
			answer = choice.Line
		}
	}
	if answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := c.Submit(player, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	return c
}

func journalSpeech(pages []JournalEntry) string {
	var text strings.Builder
	for _, page := range pages {
		text.WriteString(page.Conversation.Words)
		text.WriteString("\n")
		text.WriteString(page.Conversation.Reply)
		text.WriteString("\n")
		for _, obs := range page.Observations {
			text.WriteString(obs.Text)
			text.WriteString("\n")
		}
	}
	return text.String()
}
