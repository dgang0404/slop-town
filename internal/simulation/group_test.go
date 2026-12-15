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
	c := fullResidentBetween(t, false, false, false)
	baker, porter := role(t, c, "baker"), role(t, c, "porter")
	if c.town.Entities[porter].Occupied || !c.town.Entities[baker].Occupied {
		t.Fatal(c.town.Entities[porter].Occupied, c.town.Entities[baker].Occupied)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonMakesTheBakerMiss(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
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
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	porterAt.WalkedCells = 0
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if c.town.Entities[porter].Occupied || !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the clerk speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonDrawsTheBakersAttention(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	guestFocus := role(t, c, "guest")
	if c.town.Entities[baker].Attention != guestFocus || c.town.Entities[porter].Attention != "" {
		t.Fatal(c.town.Entities[baker].Attention, c.town.Entities[porter].Attention)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, porter} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.WalkedCells = 0
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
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
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	if c.town.Entities[baker].Attention != guest {
		t.Fatal(c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, porter} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.WalkedCells = 0
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if c.town.Entities[baker].Attention != "" || !strings.Contains(text, "I heard the clerk speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(c.town.Entities[baker].Attention, text)
	}
}

func TestBringerStillFollowsTheHeavyAnswer(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare, clerk := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare"), role(t, c, "clerk")
	if c.town.Entities[guest].Attention != baker || c.town.Entities[baker].Attention != guest {
		t.Fatal(c.town.Entities[guest].Attention, c.town.Entities[baker].Attention)
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.town.Entities[baker].Attention != "" || c.town.Entities[guest].Attention != baker {
		t.Fatal(r, c.town.Entities[baker].Attention, c.town.Entities[guest].Attention)
	}
	putAt(c, clerk, station, false)
	for _, id := range []string{player, spare, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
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
		if choice.Words == breatherWords(t, c, "spare") && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, clerk, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestJournal, err := c.Journal(guest)
	bakerJournal, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	guestText, bakerText := journalSpeech(guestJournal), journalSpeech(bakerJournal)
	if !strings.Contains(guestText, "I was following another conversation. I missed what they said.") || strings.Contains(guestText, "other table") ||
		!strings.Contains(bakerText, "I heard the clerk speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
}

func TestReleasedAttentionSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := releasedBringerHearsTheCircle(t)
	baker, guest := role(t, c, "baker"), role(t, c, "guest")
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
		!strings.Contains(guestText, "I heard the clerk speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the clerk speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") ||
		restored.Entities[guest].Attention != "" || restored.Entities[baker].Attention != "" {
		t.Fatal(guestText, bakerText, restored.Entities[guest].Attention, restored.Entities[baker].Attention)
	}
}

func TestBothRepeatTheHeardLine(t *testing.T) {
	t.Parallel()
	c := releasedBringerHearsTheCircle(t)
	baker, guest, customer := role(t, c, "baker"), role(t, c, "guest"), role(t, c, "customer")
	ask := func(id, name string) Result {
		who := c.town.Entities[id]
		who.Placement = c.town.Entities[customer].Placement
		who.WalkedCells = 0
		c.town.Entities[id] = who
		return sceneSubmit(t, c, customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the clerk speak from the other table.") ||
			strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := releasedBringerHearsTheCircle(t)
	baker, guest, customer := role(t, c, "baker"), role(t, c, "guest"), role(t, c, "customer")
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
		who.WalkedCells = 0
		c.town.Entities[id] = who
		return sceneSubmit(t, c, customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the clerk speak from the other table.") ||
			strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRoutineAnswerReleasesDrawnAttention(t *testing.T) {
	t.Parallel()
	c, heard, station := attentionDrawnBack(t)
	baker, player := role(t, c, "baker"), role(t, c, "player")
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "release", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Attention != "" || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if c.town.Entities[baker].Attention != "" || !strings.Contains(text, "I heard the clerk speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(c.town.Entities[baker].Attention, text)
	}
}

func TestFadedFreshAnswerSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := fadedFreshAnswerHearsTheCircle(t)
	baker := role(t, c, "baker")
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
	if journalSpeech(before) != text || !strings.Contains(text, "I heard the clerk speak from the other table.") || strings.Contains(text, "I was following another conversation.") || restored.Entities[baker].Attention != "" || restored.Entities[baker].Occupied {
		t.Fatal(text, restored.Entities[baker].Attention, restored.Entities[baker].Occupied)
	}
}

func TestFadedBringerRepeatsTheHeardLine(t *testing.T) {
	t.Parallel()
	c := fadedBringerHearsTheCircle(t)
	if r := askFadedBringer(t, c, "ask-bringer"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the clerk speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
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
	if r := askFadedBringer(t, c, "reopened-bringer"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the clerk speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func askFadedBringer(t *testing.T, c *Coordinator, name string) Result {
	guest, customer := role(t, c, "guest"), role(t, c, "customer")
	who := c.town.Entities[guest]
	who.Placement = c.town.Entities[customer].Placement
	who.WalkedCells = 0
	c.town.Entities[guest] = who
	return sceneSubmit(t, c, customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: guest, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
}

func TestFadedBringerSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := fadedBringerHearsTheCircle(t)
	guest := role(t, c, "guest")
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
	if journalSpeech(before) != text || !strings.Contains(text, "I heard the clerk speak from the other table.") || strings.Contains(text, "I was following another conversation.") || restored.Entities[guest].Attention != "" || restored.Entities[guest].Occupied {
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
	guest := role(t, c, "guest")
	if c.town.Entities[guest].Occupied || c.town.Entities[guest].Attention != "" {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[guest].Attention)
	}
	pages, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I heard the clerk speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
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
	baker, player := role(t, c, "baker"), role(t, c, "player")
	if c.town.Entities[baker].Attention == "" || !c.town.Entities[baker].Occupied {
		t.Fatal(c.town.Entities[baker].Attention, c.town.Entities[baker].Occupied)
	}
	// The heavy answer lasts four hours of town time (weightLength); the
	// scene stands in for most of them passing with nothing to renew it, and
	// the last quiet minutes let it fade on its own.
	for id, e := range c.town.Entities {
		if e.WeightTurns > 2 {
			e.WeightTurns = 2
			c.town.Entities[id] = e
		}
	}
	for _, name := range []string{"quiet-a", "quiet-b", "quiet-c", "quiet-d"} {
		if !c.town.Entities[baker].Occupied {
			break
		}
		for _, id := range []string{baker, player} {
			who := c.town.Entities[id]
			who.Placement = station
			who.WalkedCells = 0
			who.Seated = false
			if who.Seated { // Sitting is resting.
				who.Fatigue, who.Strides = 0, 0
			}
			c.town.Entities[id] = who
		}
		if r := sceneSubmit(t, c, player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") {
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
	if !strings.Contains(text, "I heard the clerk speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(text)
	}
	return c
}

func TestFreshHeavyAnswerDrawsAttentionBack(t *testing.T) {
	t.Parallel()
	c, heard, station := attentionDrawnBack(t)
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal(role(t, c, "baker"))
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[role(t, c, "baker")].Attention != "" || !strings.Contains(journalSpeech(pages), "I was following another conversation. I missed what they said.") {
		t.Fatal(c.town.Entities[role(t, c, "baker")].Attention, journalSpeech(pages))
	}
}

func attentionDrawnBack(t *testing.T) (*Coordinator, Placement, Placement) {
	t.Helper()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest")
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.town.Entities[baker].Attention != "" {
		t.Fatal(r, c.town.Entities[baker].Attention)
	}
	for _, id := range []string{baker, player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == player
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, baker, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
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
		if choice.Words == breatherWords(t, c, "player") && choice.Line.Source == open.SourceSequence {
			heavy = choice.Line
		}
	}
	if heavy.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: heavy})); r.Status != "accepted" || c.town.Entities[baker].Attention != guest {
		t.Fatal(r, c.town.Entities[baker].Attention)
	}
	return c, heard, station
}

func finishDrawnAside(t *testing.T, c *Coordinator, heard, station Placement) {
	t.Helper()
	baker, guest, player, spare, clerk := role(t, c, "baker"), role(t, c, "guest"), role(t, c, "player"), role(t, c, "spare"), role(t, c, "clerk")
	putAt(c, clerk, station, false)
	for _, id := range []string{player, spare, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		person := c.town.Entities[id]
		person.Placement = station
		person.WalkedCells = 0
		person.Seated = false
		if person.Seated { // Sitting is resting.
			person.Fatigue, person.Strides = 0, 0
		}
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
		if choice.Words == breatherWords(t, c, "spare") && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, clerk, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
}

func TestRoutineAnswerReleasesTheBringer(t *testing.T) {
	t.Parallel()
	releasedBringerHearsTheCircle(t)
}

func releasedBringerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare, clerk := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare"), role(t, c, "clerk")
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.town.Entities[guest].Attention != baker {
		t.Fatal(r, c.town.Entities[guest].Attention)
	}
	for _, id := range []string{guest, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "guest-routine", ActionSpeak, ActionArgs{Target: guest, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[guest].Attention != "" || c.town.Entities[guest].Occupied {
		t.Fatal(r, c.town.Entities[guest].Attention, c.town.Entities[guest].Occupied)
	}
	putAt(c, clerk, station, false)
	for _, id := range []string{player, spare, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.town.Entities[id]
		who.Placement = heard
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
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
		if choice.Words == breatherWords(t, c, "spare") && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, clerk, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestJournal, err := c.Journal(guest)
	bakerJournal, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	guestText, bakerText := journalSpeech(guestJournal), journalSpeech(bakerJournal)
	if !strings.Contains(guestText, "I heard the clerk speak from the other table.") || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, "I heard the clerk speak from the other table.") || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
}

func TestUnrestoredMissSurvivesReopen(t *testing.T) {
	t.Parallel()
	c := weightLiftedAfterTheMiss(t)
	baker, customer := role(t, c, "baker"), role(t, c, "customer")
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
	if r := sceneSubmit(t, c, customer, spatialProposal(c, "reopened", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
}

func TestRoutineAskerStillHearsTheCheckIn(t *testing.T) {
	t.Parallel()
	c := weightLiftedAfterTheMiss(t)
	baker, player := role(t, c, "baker"), role(t, c, "player")
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[player].Placement
	who.WalkedCells = 0
	who.Seated = false
	if who.Seated { // Sitting is resting.
		who.Fatigue, who.Strides = 0, 0
	}
	c.town.Entities[baker] = who
	if r := sceneSubmit(t, c, player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!checkInAccount(r.Message) ||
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
	baker, customer := role(t, c, "baker"), role(t, c, "customer")
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[customer].Placement
	who.WalkedCells = 0
	c.town.Entities[baker] = who
	if r := sceneSubmit(t, c, customer, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the clerk speak from the other table.") || strings.Contains(r.Message, "I missed what you said.") {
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
	c := practiceNextWordsAfterTheLift(t)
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
	c := practiceNextWordsAfterTheLift(t)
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
	baker, neighbor := role(t, c, "baker"), role(t, c, "neighbor")
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[neighbor].Placement
	who.WalkedCells = 0
	c.town.Entities[baker] = who
	if r := sceneSubmit(t, c, neighbor, spatialProposal(c, "yield", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the clerk speak from the other table.") ||
		!strings.Contains(r.Message, yieldWords(t, c)) ||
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
	baker, neighbor := role(t, c, "baker"), role(t, c, "neighbor")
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
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the clerk speak from the other table.") {
		t.Fatal(text)
	}
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[neighbor].Placement
	who.WalkedCells = 0
	c.town.Entities[baker] = who
	if r := sceneSubmit(t, c, neighbor, spatialProposal(c, "yield", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the clerk speak from the other table.") ||
		!strings.Contains(r.Message, yieldWords(t, c)) ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestOutsiderHearsTheYield(t *testing.T) {
	t.Parallel()
	c := practiceNextWordsAfterTheLift(t)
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
	c := practiceNextWordsAfterTheLift(t)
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
	c := practiceNextWordsAfterTheLift(t)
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
	pages, err := c.Journal(role(t, c, "baker"))
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the clerk speak from the other table.") {
		t.Fatal(text)
	}
}

func nextWordsAfterTheLift(t *testing.T) *Coordinator {
	t.Helper()
	c := weightLiftedAfterTheMiss(t)
	baker, player, guest, spare, customer, neighbor := role(t, c, "baker"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare"), role(t, c, "customer"), role(t, c, "neighbor")
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	// The baker stands where both circles are in sight and earshot.
	putAt(c, baker, betweenCircles(t, c), false)
	if view, err := c.town.Observe(c.scope, baker); err != nil || !view.hasTarget(customer) || !view.hasTarget(neighbor) || !view.hasTarget(player) || !view.hasTarget(guest) || c.town.Entities[baker].Occupied {
		t.Fatal("the baker can't see both circles", err, c.town.Entities[baker].Occupied)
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
		if choice.Words == breatherWords(t, c, "spare") && choice.Line.Source == open.SourceSequence {
			answer = choice.Line
		}
	}
	if answer.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "next", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the clerk speak from the other table.") {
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
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare, customer := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare"), role(t, c, "customer")
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	// The baker takes the porter's square; the porter steps away down the
	// street, or the two coworkers would check in on each other there.
	away := heard
	away.Cell.Y = len(c.town.grid(away.Cell.FloorID)) - 1
	putAt(c, porter, away, false)
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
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
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	who := c.town.Entities[baker]
	who.Placement = c.town.Entities[customer].Placement
	who.WalkedCells = 0
	c.town.Entities[baker] = who
	if r := sceneSubmit(t, c, customer, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	return c
}

func TestRoutineAnswerLiftsTheDeliveryWeight(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the delivery time to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	porterAt.WalkedCells = 0
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the clerk speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentAnswersBothCircles(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, false)
	baker, porter, customer := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "customer")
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
		listener.WalkedCells = 0
		c.town.Entities[porter] = listener
		return sceneSubmit(t, c, who, spatialProposal(c, id, ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	if r := ask(baker, "check-in"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the baker ask the player how they were holding up.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := ask(customer, "greeting"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the clerk speak from the other table.") || strings.Contains(r.Message, "holding up") {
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
	c := fullResidentBetween(t, true, false, false)
	baker, porter, customer := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "customer")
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
		listener.WalkedCells = 0
		c.town.Entities[porter] = listener
		return sceneSubmit(t, c, who, spatialProposal(c, id, ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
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
	c := fullResidentBetween(t, false, true, false)
	baker, porter, customer, calm := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "customer"), role(t, c, "calm")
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
	if !strings.Contains(journalSpeech(calmJournal), "I heard the clerk speak from the other table.") {
		t.Fatal(journalSpeech(calmJournal))
	}
	at := c.town.Entities[customer].Placement
	who := c.town.Entities[porter]
	who.Placement = at
	who.WalkedCells = 0
	c.town.Entities[porter] = who
	if r := sceneSubmit(t, c, customer, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerEases(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, true, true)
	baker, porter, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "spare")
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
	station := c.town.Entities[role(t, c, "player")].Placement
	for _, id := range []string{baker, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		c.town.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[spare] {
		if note.Overheard && note.Open && note.Target == role(t, c, "player") {
			open = note
		}
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == breatherWords(t, c, "player") {
			answer = choice.Line
		}
	}
	if answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, spare, spatialProposal(c, "ease", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	after, err := c.Journal(porter)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[porter].Occupied || !strings.Contains(journalSpeech(after), "I heard the clerk speak from the other table.") || !strings.Contains(journalSpeech(after), "I missed what they said.") {
		t.Fatal(journalSpeech(after))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerOccupiesTheSpeaker(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "guest"), role(t, c, "spare")
	if !c.town.Entities[guest].Occupied || c.town.Entities[porter].Occupied {
		t.Fatal(c.town.Entities[guest].Occupied, c.town.Entities[porter].Occupied)
	}
	who := c.town.Entities[guest]
	who.Placement = c.town.Entities[porter].Placement
	who.WalkedCells = 0
	c.town.Entities[guest] = who
	station := c.town.Entities[role(t, c, "player")].Placement
	for _, id := range []string{baker, spare} {
		at := c.town.Entities[id]
		at.Placement = station
		at.WalkedCells = 0
		c.town.Entities[id] = at
	}
	var open NotebookEntry
	for _, note := range c.town.Notebooks[spare] {
		if note.Overheard && note.Open && note.Target == role(t, c, "player") {
			open = note
		}
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var answer SpeechLine
	for _, choice := range choices {
		if choice.Words == breatherWords(t, c, "player") {
			answer = choice.Line
		}
	}
	if answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, spare, spatialProposal(c, "occupy", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	guestJournal, err := c.Journal(guest)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if c.town.Entities[guest].Occupied || !strings.Contains(journalSpeech(guestJournal), "I missed what they said.") || strings.Contains(journalSpeech(guestJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the clerk speak from the other table.") {
		t.Fatal(journalSpeech(guestJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyNewsOccupiesTheListener(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	if !c.town.Entities[baker].Occupied || c.town.Entities[porter].Occupied {
		t.Fatal(c.town.Entities[baker].Occupied, c.town.Entities[porter].Occupied)
	}
	station := c.town.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		if id == spare {
			who.Seated = true
			if who.Seated { // Sitting is resting.
				who.Fatigue, who.Strides = 0, 0
			}
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	heard := c.town.Entities[porter].Placement
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		if id == spare {
			who.Seated = true
			if who.Seated { // Sitting is resting.
				who.Fatigue, who.Strides = 0, 0
			}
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "told", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the clerk speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestRoutineAnswerLeavesTheCircleOpen(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	porterAt.WalkedCells = 0
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the clerk speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyFeelingOutlastsTheSubject(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "other-subject", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") || !c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	porterAt.WalkedCells = 0
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the clerk speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyFeelingFades(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.town.Entities[porter].Placement
	station := c.town.Entities[player].Placement
	// The heavy answer lasts four hours of town time (weightLength); the
	// scene stands in for most of them passing with nothing to renew it, and
	// the last quiet minutes let it fade on its own.
	for id, e := range c.town.Entities {
		if e.WeightTurns > 2 {
			e.WeightTurns = 2
			c.town.Entities[id] = e
		}
	}
	for _, name := range []string{"quiet-a", "quiet-b", "quiet-c", "quiet-d"} {
		if !c.town.Entities[baker].Occupied {
			break
		}
		for _, id := range []string{baker, player} {
			who := c.town.Entities[id]
			who.Placement = station
			who.WalkedCells = 0
			who.Seated = false
			if who.Seated { // Sitting is resting.
				who.Fatigue, who.Strides = 0, 0
			}
			c.town.Entities[id] = who
		}
		if r := sceneSubmit(t, c, player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Entities[baker].Occupied {
		t.Fatal("still occupied")
	}
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	porterAt.WalkedCells = 0
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the clerk speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.town.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerReinforcesTheFeeling(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, porter, player, guest, spare := role(t, c, "baker"), role(t, c, "porter"), role(t, c, "player"), role(t, c, "guest"), role(t, c, "spare")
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
			who.WalkedCells = 0
			who.Seated = false
			if who.Seated { // Sitting is resting.
				who.Fatigue, who.Strides = 0, 0
			}
			c.town.Entities[id] = who
		}
		if r := sceneSubmit(t, c, player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") {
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
		who.WalkedCells = 0
		who.Seated = id == spare
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	if r := sceneSubmit(t, c, player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var reinforce SpeechLine
	for _, choice := range choices {
		if choice.Words == breatherWords(t, c, "player") {
			reinforce = choice.Line
		}
	}
	if reinforce.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, spare, spatialProposal(c, "reinforce", ActionSpeak, ActionArgs{Target: baker, Speech: reinforce})); r.Status != "accepted" || !c.town.Entities[baker].Occupied {
		t.Fatal(r, c.town.Entities[baker].Occupied)
	}
	news("after-a")
	news("after-b")
	if !c.town.Entities[baker].Occupied {
		t.Fatal("faded despite the fresh answer")
	}
	bakerAt := c.town.Entities[baker]
	bakerAt.Placement = heard
	bakerAt.WalkedCells = 0
	c.town.Entities[baker] = bakerAt
	porterAt := c.town.Entities[porter]
	porterAt.Placement = heard
	porterAt.WalkedCells = 0
	c.town.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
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
		if choice.Words == breatherWords(t, c, "spare") {
			answer = choice.Line
		}
	}
	if answer.Source == 0 || answer.Source != open.SourceSequence {
		t.Fatal(again)
	}
	if r := sceneSubmit(t, c, guest, spatialProposal(c, "later", ActionSpeak, ActionArgs{Target: player, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	bakerJournal, err := c.Journal(baker)
	porterJournal, err2 := c.Journal(porter)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the clerk speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyNewsStaysWithTheAsker(t *testing.T) {
	t.Parallel()
	c := fullResidentBetween(t, false, false, true)
	baker, player, spare := role(t, c, "baker"), role(t, c, "player"), role(t, c, "spare")
	heardNews := false
	for _, note := range c.town.Notebooks[player] {
		if note.Heard && note.Condition == resting {
			heardNews = true
		}
	}
	if !heardNews || c.town.Entities[player].Occupied || !c.town.Entities[baker].Occupied {
		t.Fatal(heardNews, c.town.Entities[player].Occupied, c.town.Entities[baker].Occupied)
	}
	heard := c.town.Entities[role(t, c, "porter")].Placement
	station := c.town.Entities[player].Placement
	playerAt := c.town.Entities[player]
	playerAt.Placement = heard
	playerAt.WalkedCells = 0
	playerAt.Seated = false
	if playerAt.Seated { // Sitting is resting.
		playerAt.Fatigue, playerAt.Strides = 0, 0
	}
	c.town.Entities[player] = playerAt
	for _, id := range []string{baker, spare} {
		who := c.town.Entities[id]
		who.Placement = station
		who.WalkedCells = 0
		who.Seated = false
		if who.Seated { // Sitting is resting.
			who.Fatigue, who.Strides = 0, 0
		}
		c.town.Entities[id] = who
	}
	choices, err := c.DialogueChoices(spare, baker)
	if err != nil {
		t.Fatal(err)
	}
	var told SpeechLine
	for _, choice := range choices {
		if choice.Words == breatherWords(t, c, "player") {
			told = choice.Line
		}
	}
	if told.Source == 0 {
		t.Fatal(choices)
	}
	if r := sceneSubmit(t, c, spare, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: told})); r.Status != "accepted" {
		t.Fatal(r)
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.Entities[player].Occupied || !c.town.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the clerk speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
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

// practiceNextWordsAfterTheLift is nextWordsAfterTheLift on the practice town, for the tests that wait on the
// talk-menu fix (docs/plans/full-town-cleanup.md).
func practiceNextWordsAfterTheLift(t *testing.T) *Coordinator {
	t.Helper()
	c := practiceWeightLiftedAfterTheMiss(t)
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

// practiceWeightLiftedAfterTheMiss is weightLiftedAfterTheMiss on the practice town, for the tests that wait on the
// talk-menu fix (docs/plans/full-town-cleanup.md).
func practiceWeightLiftedAfterTheMiss(t *testing.T) *Coordinator {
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
