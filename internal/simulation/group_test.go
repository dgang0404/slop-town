// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"strings"
	"testing"
)

func TestFreshTownCheckInIsOverheard(t *testing.T) {
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.bakery.ContentVersion < groupConversationVersion {
		t.Fatalf("new practice town is content %d", c.bakery.ContentVersion)
	}
	const baker, porter, player = "bakery/baker", "bakery/porter", "bakery/player"
	spot := c.bakery.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := c.bakery.Entities[id]
		actor.Placement = spot
		c.bakery.Entities[id] = actor
	}
	if r := c.Submit(baker, spatialProposal(c, "check-in", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" {
		t.Fatal(r)
	}
	var overheard bool
	for _, note := range c.bakery.Notebooks[player] {
		if note.Overheard && note.Subject == baker && note.Target == porter {
			overheard = true
		}
	}
	if !overheard {
		t.Fatal(c.bakery.Notebooks[player])
	}
}

func TestBystanderRemembersAVisibleCheckIn(t *testing.T) {
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.bakery
	b.ContentVersion = groupConversationVersion
	const baker, porter, player = "bakery/baker", "bakery/porter", "bakery/player"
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
	away.Placement = b.Entities["bakery/door"].Placement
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
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.bakery
	b.ContentVersion = groupConversationVersion
	const baker, porter, player = "bakery/baker", "bakery/porter", "bakery/player"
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
	b = c.bakery
	heard := b.Entities[player]
	heard.Placement = b.Entities[baker].Placement
	b.Entities[player] = heard
	hearsay := SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}
	if r := c.Submit(player, spatialProposal(c, "hearsay", ActionSpeak, ActionArgs{Target: baker, Speech: hearsay})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You told me you heard me check in on the porter. They said they felt fine.") {
		t.Fatal(r)
	}
	b = c.bakery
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
	b = c.bakery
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
	b = c.bakery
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
	b = c.bakery
	askPorter := b.Entities[player]
	askPorter.Placement = b.Entities[porter].Placement
	b.Entities[player] = askPorter
	const secondhand = "The baker told me you heard the baker check in on me. They said they felt fine."
	if r := c.Submit(player, spatialProposal(c, "porter-hearsay", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, secondhand) {
		t.Fatal(r)
	}
	b = c.bakery
	askPorter = b.Entities[player]
	askPorter.Placement = b.Entities[porter].Placement
	b.Entities[player] = askPorter
	if r := c.Submit(player, spatialProposal(c, "porter-talk", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The baker checked in on me. I told them I felt fine.") || strings.Contains(r.Message, "you heard") {
		t.Fatal(r)
	}
}

func TestBystanderAnswersBeforeThePersonAsked(t *testing.T) {
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player = "bakery/baker", "bakery/porter", "bakery/player"
	place := func() {
		b := c.bakery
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
	seated := c.bakery.Entities[porter]
	seated.Seated = true
	c.bakery.Entities[porter] = seated
	if r := c.Submit(baker, spatialProposal(c, "sitting", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "How are you holding up?") || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	place()
	seated = c.bakery.Entities[porter]
	seated.Seated = true
	c.bakery.Entities[porter] = seated
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[player] {
		if note.Overheard && note.Open && note.Subject == baker && note.Target == porter && note.Condition == "" {
			open = note
		}
	}
	if open.SourceSequence == 0 {
		t.Fatal(c.bakery.Notebooks[player])
	}
	for _, note := range c.bakery.Notebooks[porter] {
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
	for _, note := range c.bakery.Notebooks[player] {
		if note.Answered && note.Subject == porter && note.Condition == resting {
			answered = true
		}
	}
	if !answered {
		t.Fatal(c.bakery.Notebooks[player])
	}
	var heardAnswer bool
	for _, note := range c.bakery.Notebooks[porter] {
		if note.Heard && note.Subject == player && note.Condition == resting {
			heardAnswer = true
		}
		if note.SourceSequence >= open.SourceSequence && note.Condition != "" && !note.Heard {
			t.Fatal("the porter answered", note)
		}
	}
	if !heardAnswer {
		t.Fatal(c.bakery.Notebooks[porter])
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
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
	seated = c.bakery.Entities[porter]
	seated.Seated = true
	c.bakery.Entities[porter] = seated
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
	for _, note := range c.bakery.Notebooks[porter] {
		if note.Condition == resting && !note.Asked && !note.Answered && note.Subject == baker && note.SourceSequence > open.SourceSequence {
			own = true
		}
	}
	if !own {
		t.Fatal(c.bakery.Notebooks[porter])
	}
	var heard bool
	for _, note := range c.bakery.Notebooks[player] {
		if note.Overheard && !note.Open && note.Subject == baker && note.Target == porter && note.Condition == resting {
			heard = true
		}
	}
	if !heard {
		t.Fatal(c.bakery.Notebooks[player])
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestUnheardAnswerLeavesTheQuestionOpen(t *testing.T) {
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player = "bakery/baker", "bakery/porter", "bakery/player"
	spot := c.bakery.Entities[baker].Placement
	c.bakery.ContentVersion = answerFirstVersion
	together := func() {
		b := c.bakery
		for _, id := range []string{baker, porter, player} {
			actor := b.Entities[id]
			actor.Placement = spot
			b.Entities[id] = actor
		}
	}
	together()
	seated := c.bakery.Entities[porter]
	seated.Seated = true
	c.bakery.Entities[porter] = seated
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	together()
	away := c.bakery.Entities[porter]
	away.Seated = false
	doorY := c.bakery.Entities["bakery/door"].Placement.Cell.Y
	hidden := false
	for y := 0; y < bakeryHeight; y++ {
		if y == doorY {
			continue
		}
		away.Placement = c.bakery.Entities["bakery/door"].Placement
		away.Placement.Cell.X, away.Placement.Cell.Y = 0, y
		c.bakery.Entities[porter] = away
		view, err := c.bakery.Observe(scope, porter)
		if err == nil && !view.hasTarget(baker) && !view.hasTarget(player) {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("no cell hides the other conversation")
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[player] {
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
	for _, note := range c.bakery.Notebooks[porter] {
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
	ready := c.bakery.Entities[porter]
	ready.Seated, ready.SeekingRestSpot, ready.Fatigue, ready.ReliefTurns = false, false, 0, 0
	c.bakery.Entities[porter] = ready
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
	for _, note := range c.bakery.Notebooks[player] {
		if note.Overheard && note.Condition == doingFine && note.Target == porter {
			differed = true
		}
	}
	if !differed {
		t.Fatal(c.bakery.Notebooks[player])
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
	c := separateCircle(t, true, false)
	const baker, porter, player, customer = "bakery/baker", "bakery/porter", "bakery/player", "bakery/customer"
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	at := c.bakery.Entities[baker].Placement
	who := c.bakery.Entities[porter]
	who.Placement = at
	c.bakery.Entities[porter] = who
	if r := c.Submit(baker, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The customer and the neighbor spoke at once. I missed what they said.") ||
		strings.Contains(r.Message, "other table") || strings.Contains(r.Message, "breather") || strings.Contains(r.Message, "checked in") {
		t.Fatal(r)
	}
}

func TestSeparateCircleSpeaksDuringTheSameTurn(t *testing.T) {
	c := separateCircle(t, false, false)
	const baker, porter, player = "bakery/baker", "bakery/porter", "bakery/player"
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	at := c.bakery.Entities[baker].Placement
	who := c.bakery.Entities[porter]
	who.Placement = at
	c.bakery.Entities[porter] = who
	if r := c.Submit(baker, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") || !strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "breather") || strings.Contains(r.Message, "checked in") {
		t.Fatal(r)
	}
}

func TestRestedListenerAnswersBothCircles(t *testing.T) {
	c := separateCircle(t, false, true)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	pages, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if !strings.Contains(text, "I heard the baker ask the porter how they were holding up.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	ask := func(who, id string) Result {
		at := c.bakery.Entities[who].Placement
		listener := c.bakery.Entities[guest]
		listener.Placement = at
		c.bakery.Entities[guest] = listener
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonWeighsOnTheBaker(t *testing.T) {
	c := residentBetween(t, false, false, false)
	const baker, porter = "bakery/baker", "bakery/porter"
	if c.bakery.Entities[porter].Occupied || !c.bakery.Entities[baker].Occupied {
		t.Fatal(c.bakery.Entities[porter].Occupied, c.bakery.Entities[baker].Occupied)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonMakesTheBakerMiss(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if c.bakery.Entities[porter].Occupied || !c.bakery.Entities[baker].Occupied {
		t.Fatal(c.bakery.Entities[porter].Occupied, c.bakery.Entities[baker].Occupied)
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(journalSpeech(before), "other table") {
		t.Fatal(journalSpeech(before))
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	porterAt := c.bakery.Entities[porter]
	porterAt.Placement = heard
	c.bakery.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[porter].Occupied || !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestNoonDrawsTheBakersAttention(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	const guestFocus = "bakery/guest"
	if c.bakery.Entities[baker].Attention != guestFocus || c.bakery.Entities[porter].Attention != "" {
		t.Fatal(c.bakery.Entities[baker].Attention, c.bakery.Entities[porter].Attention)
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, porter} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[baker].Attention != "" || !strings.Contains(journalSpeech(pages), "I was following another conversation. I missed what they said.") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(c.bakery.Entities[baker].Attention, journalSpeech(pages))
	}
}

func TestRoutineAnswerLetsTheAttentionGo(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if c.bakery.Entities[baker].Attention != guest {
		t.Fatal(c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, porter} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[baker].Attention != "" || !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(c.bakery.Entities[baker].Attention, text)
	}
}

func TestBringerStillFollowsTheHeavyAnswer(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, clerk = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare", "bakery/clerk"
	if c.bakery.Entities[guest].Attention != baker || c.bakery.Entities[baker].Attention != guest {
		t.Fatal(c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[guest].Attention != baker {
		t.Fatal(r, c.bakery.Entities[baker].Attention, c.bakery.Entities[guest].Attention)
	}
	c.bakery.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: station}
	for _, id := range []string{player, spare, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := releasedBringerHearsTheCircle(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	c := releasedBringerHearsTheCircle(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := releasedBringerHearsTheCircle(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c, heard, station := attentionDrawnBack(t)
	const baker, player = "bakery/baker", "bakery/player"
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "release", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(pages)
	if c.bakery.Entities[baker].Attention != "" || !strings.Contains(text, "I heard the customer speak from the other table.") || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(c.bakery.Entities[baker].Attention, text)
	}
}

func TestFadedFreshAnswerSurvivesReopen(t *testing.T) {
	c := fadedFreshAnswerHearsTheCircle(t)
	const baker = "bakery/baker"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	c := fadedBringerHearsTheCircle(t)
	if r := askFadedBringer(c, "ask-bringer"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestFadedBringerReplySurvivesReopen(t *testing.T) {
	c := fadedBringerHearsTheCircle(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	if r := askFadedBringer(c, "reopened-bringer"); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestDrawnBringerSplitSurvivesReopen(t *testing.T) {
	c := freshAnswerDrawsTheBringerBack(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	c := freshAnswerDrawsTheBringerBack(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsTheBringerBack(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := nextCircleAfterTheMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestDrawnAgainSplitIsWhatTheyRepeat(t *testing.T) {
	c := freshAnswerDrawsAttentionBackAgain(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackAgain(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := nextCircleAfterTheSecondMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "second-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheSecondMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheSecondMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-second-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestDrawnOnceMoreSplitIsWhatTheyRepeat(t *testing.T) {
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := nextCircleAfterTheLatestMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "latest-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheLatestMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheLatestMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-latest-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestDrawnYetAgainSplitIsWhatTheyRepeat(t *testing.T) {
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "further-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheFurtherMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-further-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnYetOverAndOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/precentor", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor-yet-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOnceMoreOverAndOverAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/archivist", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-more-over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOverAndOverAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/precentor", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
}

func TestDrawnAfreshOverAndOverOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/registrar", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOverAndOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/precentor", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAllOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAllOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/archivist", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-all-over-again-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "all-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAllOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-all-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnOverAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/registrar", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-over-again-afresh", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAgainAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAgainAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, verger, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/verger", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[verger] = SpatialEntity{Name: "verger", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, verger, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == verger
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-verger-again-afresh", ActionSpeak, ActionArgs{Target: verger, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAgainAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAgainAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-again-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
}

func TestDrawnFreshlyAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackFreshlyAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/registrar", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-freshly-afresh", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "freshly-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheFreshlyAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheFreshlyAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-freshly-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAnewAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAnewAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/archivist", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-anew-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "anew-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAnewAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAnewAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-anew-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
}

func TestDrawnStillAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackStillAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/registrar", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar-still-afresh", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "still-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheStillAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheStillAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-still-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
}

func TestDrawnYetAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, archivist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/archivist", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist-yet-afresh", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheYetAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheYetAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, sacristan, organist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/sacristan", "bakery/organist", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[sacristan] = SpatialEntity{Name: "sacristan", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, sacristan} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sacristan
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sacristan-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: sacristan, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[organist] = SpatialEntity{Name: "organist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, organist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == organist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-organist-afresh-over-and-over-once-more-over-and-over", ActionSpeak, ActionArgs{Target: organist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, curate, canon, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/curate", "bakery/canon", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[curate] = SpatialEntity{Name: "curate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, curate} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == curate
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curate-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: curate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[canon] = SpatialEntity{Name: "canon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, canon, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == canon
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-canon-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: canon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, chaplain, sexton, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/chaplain", "bakery/sexton", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[chaplain] = SpatialEntity{Name: "chaplain", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chaplain} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == chaplain
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chaplain-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: chaplain, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-over-and-over-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[sexton] = SpatialEntity{Name: "sexton", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sexton, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sexton
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sexton-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: sexton, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, illuminator, rubricator, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/illuminator", "bakery/rubricator", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator-yet-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-over-and-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[rubricator] = SpatialEntity{Name: "rubricator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rubricator, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == rubricator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rubricator-yet-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: rubricator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, sacristan, organist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/sacristan", "bakery/organist", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[sacristan] = SpatialEntity{Name: "sacristan", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, sacristan} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sacristan
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sacristan-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: sacristan, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[organist] = SpatialEntity{Name: "organist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, organist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == organist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-organist-over-and-over-again-afresh", ActionSpeak, ActionArgs{Target: organist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, curate, canon, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/curate", "bakery/canon", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[curate] = SpatialEntity{Name: "curate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, curate} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == curate
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curate-all-over-again-afresh", ActionSpeak, ActionArgs{Target: curate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-all-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[canon] = SpatialEntity{Name: "canon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, canon, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == canon
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-canon-all-over-again-afresh", ActionSpeak, ActionArgs{Target: canon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, beadle, sentry, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/beadle", "bakery/sentry", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[beadle] = SpatialEntity{Name: "beadle", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, beadle} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == beadle
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-beadle-over-again-afresh", ActionSpeak, ActionArgs{Target: beadle, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[sentry] = SpatialEntity{Name: "sentry", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sentry, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sentry
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sentry-over-again-afresh", ActionSpeak, ActionArgs{Target: sentry, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, chaplain, sexton, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/chaplain", "bakery/sexton", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[chaplain] = SpatialEntity{Name: "chaplain", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chaplain} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == chaplain
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chaplain-again-afresh", ActionSpeak, ActionArgs{Target: chaplain, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-again-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[sexton] = SpatialEntity{Name: "sexton", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sexton, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sexton
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sexton-again-afresh", ActionSpeak, ActionArgs{Target: sexton, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, illuminator, copyist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/illuminator", "bakery/copyist", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator-freshly-afresh", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-freshly-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[copyist] = SpatialEntity{Name: "copyist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, copyist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == copyist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-copyist-freshly-afresh", ActionSpeak, ActionArgs{Target: copyist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, proctor, binder, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/proctor", "bakery/binder", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[proctor] = SpatialEntity{Name: "proctor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, proctor} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == proctor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-proctor-anew-afresh", ActionSpeak, ActionArgs{Target: proctor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-anew-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[binder] = SpatialEntity{Name: "binder", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, binder, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == binder
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-binder-anew-afresh", ActionSpeak, ActionArgs{Target: binder, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, librarian, curator, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/librarian", "bakery/curator", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[librarian] = SpatialEntity{Name: "librarian", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, librarian} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == librarian
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-librarian-still-afresh", ActionSpeak, ActionArgs{Target: librarian, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-still-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[curator] = SpatialEntity{Name: "curator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, curator, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == curator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curator", ActionSpeak, ActionArgs{Target: curator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
}

func TestDrawnAfreshOnceMoreOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfreshOnceMoreOverAndOver(t)
	const baker, guest, player, registrar, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/registrar", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[registrar] = SpatialEntity{Name: "registrar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, registrar, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == registrar
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-registrar", ActionSpeak, ActionArgs{Target: registrar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "afresh-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAfreshOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAfreshOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, illuminator, rubricator, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/illuminator", "bakery/rubricator", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator-yet-afresh", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[rubricator] = SpatialEntity{Name: "rubricator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rubricator, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == rubricator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rubricator", ActionSpeak, ActionArgs{Target: rubricator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const baker, guest, player, proctor, binder, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/proctor", "bakery/binder", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[proctor] = SpatialEntity{Name: "proctor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, proctor} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == proctor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-proctor", ActionSpeak, ActionArgs{Target: proctor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[binder] = SpatialEntity{Name: "binder", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, binder, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == binder
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-binder", ActionSpeak, ActionArgs{Target: binder, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
}

func TestDrawnOverAndOverAfreshOnceMoreSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAfreshOnceMore(t)
	const baker, guest, player, archivist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/archivist", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[archivist] = SpatialEntity{Name: "archivist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, archivist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == archivist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-archivist", ActionSpeak, ActionArgs{Target: archivist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-afresh-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAfreshOnceMoreMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshOnceMoreMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, illuminator, copyist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/illuminator", "bakery/copyist", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[illuminator] = SpatialEntity{Name: "illuminator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, illuminator} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == illuminator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-illuminator", ActionSpeak, ActionArgs{Target: illuminator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-afresh-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[copyist] = SpatialEntity{Name: "copyist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, copyist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == copyist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-copyist", ActionSpeak, ActionArgs{Target: copyist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
}

func TestDrawnOnceMoreAfreshOverAndOverSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreAfreshOverAndOver(t)
	const baker, guest, player, collator, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/collator", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[collator] = SpatialEntity{Name: "collator", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, collator, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == collator
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-collator", ActionSpeak, ActionArgs{Target: collator, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-afresh-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreAfreshOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOnceMoreAfreshOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, laybrother, mason, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/laybrother", "bakery/mason", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[laybrother] = SpatialEntity{Name: "laybrother", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, laybrother} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == laybrother
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-laybrother", ActionSpeak, ActionArgs{Target: laybrother, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-afresh-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[mason] = SpatialEntity{Name: "mason", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, mason, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == mason
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-mason", ActionSpeak, ActionArgs{Target: mason, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
}

func TestDrawnAfreshOverAndOverOnceMoreSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfreshOverAndOverOnceMore(t)
	const baker, guest, player, cellarer, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/cellarer", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[cellarer] = SpatialEntity{Name: "cellarer", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, cellarer, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == cellarer
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-cellarer", ActionSpeak, ActionArgs{Target: cellarer, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "afresh-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAfreshOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAfreshOverAndOverOnceMoreMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, infirmarian, hospitaller, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/infirmarian", "bakery/hospitaller", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[infirmarian] = SpatialEntity{Name: "infirmarian", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, infirmarian} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == infirmarian
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-infirmarian", ActionSpeak, ActionArgs{Target: infirmarian, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[hospitaller] = SpatialEntity{Name: "hospitaller", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, hospitaller, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == hospitaller
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-hospitaller", ActionSpeak, ActionArgs{Target: hospitaller, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
}

func TestDrawnOverAndOverOnceMoreAfreshSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMoreAfresh(t)
	const baker, guest, player, custodian, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/custodian", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[custodian] = SpatialEntity{Name: "custodian", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, custodian, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == custodian
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-custodian", ActionSpeak, ActionArgs{Target: custodian, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-once-more-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverOnceMoreAfreshMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreAfreshMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, oblate, anchorite, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/oblate", "bakery/anchorite", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[oblate] = SpatialEntity{Name: "oblate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, oblate} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == oblate
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-oblate", ActionSpeak, ActionArgs{Target: oblate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-once-more-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[anchorite] = SpatialEntity{Name: "anchorite", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, anchorite, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == anchorite
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-anchorite", ActionSpeak, ActionArgs{Target: anchorite, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
}

func TestDrawnOnceMoreOverAndOverAfreshSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOverAfresh(t)
	const baker, guest, player, postulant, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/postulant", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[postulant] = SpatialEntity{Name: "postulant", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, postulant, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == postulant
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-postulant", ActionSpeak, ActionArgs{Target: postulant, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-over-and-over-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreOverAndOverAfreshMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverAfreshMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, almoner, lector, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/almoner", "bakery/lector", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[almoner] = SpatialEntity{Name: "almoner", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, almoner} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == almoner
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-almoner", ActionSpeak, ActionArgs{Target: almoner, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-over-and-over-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[lector] = SpatialEntity{Name: "lector", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, lector, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == lector
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-lector", ActionSpeak, ActionArgs{Target: lector, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
}

func TestDrawnOverAndOverAfreshSplitSurvivesReopen(t *testing.T) {
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAfresh(t)
	const baker, guest, player, novice, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/novice", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[novice] = SpatialEntity{Name: "novice", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, novice, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == novice
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-novice", ActionSpeak, ActionArgs{Target: novice, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAfreshMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverAfreshMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	const baker, guest, player, penitent, pilgrim, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/penitent", "bakery/pilgrim", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[penitent] = SpatialEntity{Name: "penitent", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, penitent} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == penitent
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-penitent", ActionSpeak, ActionArgs{Target: penitent, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[pilgrim] = SpatialEntity{Name: "pilgrim", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, pilgrim, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == pilgrim
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-pilgrim", ActionSpeak, ActionArgs{Target: pilgrim, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
}

func freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, player, abbess, nun, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/abbess", "bakery/nun", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[abbess] = SpatialEntity{Name: "abbess", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, abbess} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == abbess
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-abbess", ActionSpeak, ActionArgs{Target: abbess, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[nun] = SpatialEntity{Name: "nun", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, nun, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == nun
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-nun", ActionSpeak, ActionArgs{Target: nun, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetOverAndOverOnceMore(t)
	const baker, guest, player, hermit, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/hermit", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[hermit] = SpatialEntity{Name: "hermit", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, hermit, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == hermit
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-hermit", ActionSpeak, ActionArgs{Target: hermit, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheYetOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheYetOverAndOverOnceMoreMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverOnceMore(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
}

func freshAnswerDrawsAttentionBackOverAndOverOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, player, bellringer, layreader, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/bellringer", "bakery/layreader", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[bellringer] = SpatialEntity{Name: "bellringer", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, bellringer} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == bellringer
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-bellringer", ActionSpeak, ActionArgs{Target: bellringer, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[layreader] = SpatialEntity{Name: "layreader", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, layreader, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == layreader
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-layreader", ActionSpeak, ActionArgs{Target: layreader, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverOnceMore(t)
	const baker, guest, player, sidesman, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/sidesman", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[sidesman] = SpatialEntity{Name: "sidesman", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sidesman, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sidesman
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sidesman", ActionSpeak, ActionArgs{Target: sidesman, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverOnceMoreMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverOnceMoreMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOnceMoreOverAndOver(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
}

func freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	const baker, guest, player, chorister, cantor, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/chorister", "bakery/cantor", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[chorister] = SpatialEntity{Name: "chorister", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chorister} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == chorister
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chorister", ActionSpeak, ActionArgs{Target: chorister, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more-over-and-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[cantor] = SpatialEntity{Name: "cantor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, cantor, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == cantor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-cantor", ActionSpeak, ActionArgs{Target: cantor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
}

func nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMoreOverAndOver(t)
	const baker, guest, player, precentor, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/precentor", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[precentor] = SpatialEntity{Name: "precentor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, precentor, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == precentor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-precentor", ActionSpeak, ActionArgs{Target: precentor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOnceMoreOverAndOverMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOnceMoreOverAndOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-more-over-and-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackOverAndOverAgain(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackOverAndOverAgain(t)
}

func freshAnswerDrawsAttentionBackOverAndOverAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	const baker, guest, player, sacristan, organist, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/sacristan", "bakery/organist", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[sacristan] = SpatialEntity{Name: "sacristan", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, sacristan} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sacristan
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sacristan", ActionSpeak, ActionArgs{Target: sacristan, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-and-over-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[organist] = SpatialEntity{Name: "organist", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, organist, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == organist
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-organist", ActionSpeak, ActionArgs{Target: organist, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
}

func nextCircleAfterTheOverAndOverAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAndOverAgain(t)
	const baker, guest, player, dean, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/dean", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[dean] = SpatialEntity{Name: "dean", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, dean, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == dean
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-dean", ActionSpeak, ActionArgs{Target: dean, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-and-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheOverAndOverAgainMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAndOverAgainMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-and-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestFreshAnswerDrawsAttentionBackAllOverAgain(t *testing.T) {
	scenario(t)
	freshAnswerDrawsAttentionBackAllOverAgain(t)
}

func freshAnswerDrawsAttentionBackAllOverAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	const baker, guest, player, chaplain, sexton, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/chaplain", "bakery/sexton", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[chaplain] = SpatialEntity{Name: "chaplain", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, chaplain} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == chaplain
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-chaplain", ActionSpeak, ActionArgs{Target: chaplain, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-all-over-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[sexton] = SpatialEntity{Name: "sexton", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sexton, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sexton
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sexton", ActionSpeak, ActionArgs{Target: sexton, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	nextCircleAfterTheAllOverAgainMissIsHeard(t)
}

func nextCircleAfterTheAllOverAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAllOverAgain(t)
	const baker, guest, player, verger, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/verger", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[verger] = SpatialEntity{Name: "verger", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, verger, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == verger
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-verger", ActionSpeak, ActionArgs{Target: verger, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scenario(t)
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "all-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAllOverAgainMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAllOverAgainMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-all-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestRepeatedLineAfterTheAnewOnceMoreMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-anew-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheAnewOnceMoreMiss(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "anew-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheAnewOnceMoreMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheAnewOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheAnewOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	const baker, guest, player, rector, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/rector", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[rector] = SpatialEntity{Name: "rector", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rector, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == rector
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rector", ActionSpeak, ActionArgs{Target: rector, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackAnewOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackAnewOnceMore(t)
}

func freshAnswerDrawsAttentionBackAnewOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	const baker, guest, player, curate, canon, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/curate", "bakery/canon", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[curate] = SpatialEntity{Name: "curate", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, curate} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == curate
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-curate", ActionSpeak, ActionArgs{Target: curate, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-anew-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[canon] = SpatialEntity{Name: "canon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, canon, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == canon
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-canon", ActionSpeak, ActionArgs{Target: canon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheOverAgainMiss(t *testing.T) {
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheOverAgainMissSurvivesReopen(t *testing.T) {
	scenario(t)
	c := nextCircleAfterTheOverAgainMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheOverAgainMissIsHeard(t)
}

func nextCircleAfterTheOverAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	const baker, guest, player, vicar, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/vicar", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[vicar] = SpatialEntity{Name: "vicar", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, vicar, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == vicar
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-vicar", ActionSpeak, ActionArgs{Target: vicar, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	scenario(t)
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOverAgain(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackOverAgain(t)
}

func freshAnswerDrawsAttentionBackOverAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	const baker, guest, player, deacon, sheriff, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/deacon", "bakery/sheriff", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[deacon] = SpatialEntity{Name: "deacon", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, deacon} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == deacon
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-deacon", ActionSpeak, ActionArgs{Target: deacon, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[sheriff] = SpatialEntity{Name: "sheriff", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sheriff, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sheriff
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sheriff", ActionSpeak, ActionArgs{Target: sheriff, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-freshly-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheFreshlyMiss(t *testing.T) {
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "freshly-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheFreshlyMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheFreshlyMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheFreshlyMissIsHeard(t)
}

func nextCircleAfterTheFreshlyMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackFreshly(t)
	const baker, guest, player, abbot, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/abbot", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[abbot] = SpatialEntity{Name: "abbot", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, abbot, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == abbot
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-abbot", ActionSpeak, ActionArgs{Target: abbot, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackFreshly(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackFreshly(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackFreshly(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackFreshly(t)
}

func freshAnswerDrawsAttentionBackFreshly(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheStillMissIsHeard(t)
	const baker, guest, player, duke, monk, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/duke", "bakery/monk", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[duke] = SpatialEntity{Name: "duke", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, duke} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == duke
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-duke", ActionSpeak, ActionArgs{Target: duke, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-freshly", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[monk] = SpatialEntity{Name: "monk", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, monk, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == monk
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-monk", ActionSpeak, ActionArgs{Target: monk, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheStillMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-still-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheStillMiss(t *testing.T) {
	c := nextCircleAfterTheStillMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "still-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheStillMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheStillMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheStillMissIsHeard(t)
}

func nextCircleAfterTheStillMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackStill(t)
	const baker, guest, player, prior, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/prior", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[prior] = SpatialEntity{Name: "prior", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, prior, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == prior
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-prior", ActionSpeak, ActionArgs{Target: prior, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackStill(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackStill(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackStill(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackStill(t)
}

func freshAnswerDrawsAttentionBackStill(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	const baker, guest, player, acolyte, baron, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/acolyte", "bakery/baron", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[acolyte] = SpatialEntity{Name: "acolyte", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, acolyte} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == acolyte
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-acolyte", ActionSpeak, ActionArgs{Target: acolyte, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-still", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[baron] = SpatialEntity{Name: "baron", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, baron, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == baron
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-baron", ActionSpeak, ActionArgs{Target: baron, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-yet-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheYetOnceMoreMiss(t *testing.T) {
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "yet-once-more-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheYetOnceMoreMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheYetOnceMoreMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheYetOnceMoreMissIsHeard(t)
}

func nextCircleAfterTheYetOnceMoreMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	const baker, guest, player, squire, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/squire", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[squire] = SpatialEntity{Name: "squire", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, squire, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == squire
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-squire", ActionSpeak, ActionArgs{Target: squire, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackYetOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackYetOnceMore(t)
}

func freshAnswerDrawsAttentionBackYetOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	const baker, guest, player, beadle, sentry, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/beadle", "bakery/sentry", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[beadle] = SpatialEntity{Name: "beadle", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, beadle} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == beadle
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-beadle", ActionSpeak, ActionArgs{Target: beadle, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[sentry] = SpatialEntity{Name: "sentry", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, sentry, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == sentry
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-sentry", ActionSpeak, ActionArgs{Target: sentry, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-once-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheOnceAgainMiss(t *testing.T) {
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "once-again-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheOnceAgainMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheOnceAgainMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheOnceAgainMissIsHeard(t)
}

func nextCircleAfterTheOnceAgainMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	const baker, guest, player, warden, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/warden", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[warden] = SpatialEntity{Name: "warden", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, warden, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == warden
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-warden", ActionSpeak, ActionArgs{Target: warden, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOnceAgain(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackOnceAgain(t)
}

func freshAnswerDrawsAttentionBackOnceAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheOverMissIsHeard(t)
	const baker, guest, player, crier, notary, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/crier", "bakery/notary", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[crier] = SpatialEntity{Name: "crier", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, crier} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == crier
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-crier", ActionSpeak, ActionArgs{Target: crier, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-once-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[notary] = SpatialEntity{Name: "notary", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, notary, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == notary
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-notary", ActionSpeak, ActionArgs{Target: notary, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheOverMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheOverMiss(t *testing.T) {
	c := nextCircleAfterTheOverMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "over-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheOverMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheOverMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheOverMissIsHeard(t)
}

func nextCircleAfterTheOverMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOver(t)
	const baker, guest, player, usher, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/usher", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[usher] = SpatialEntity{Name: "usher", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, usher, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == usher
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-usher", ActionSpeak, ActionArgs{Target: usher, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackOver(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOver(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackOver(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackOver(t)
}

func freshAnswerDrawsAttentionBackOver(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	const baker, guest, player, marshal, scribe, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/marshal", "bakery/scribe", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[marshal] = SpatialEntity{Name: "marshal", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, marshal} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == marshal
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-marshal", ActionSpeak, ActionArgs{Target: marshal, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-over", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[scribe] = SpatialEntity{Name: "scribe", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, scribe, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == scribe
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-scribe", ActionSpeak, ActionArgs{Target: scribe, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheAfreshMiss(t *testing.T) {
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "afresh-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheAfreshMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheAfreshMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheAfreshMissIsHeard(t)
}

func nextCircleAfterTheAfreshMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAfresh(t)
	const baker, guest, player, herald, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/herald", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[herald] = SpatialEntity{Name: "herald", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, herald, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == herald
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-herald", ActionSpeak, ActionArgs{Target: herald, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackAfresh(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackAfresh(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackAfresh(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackAfresh(t)
}

func freshAnswerDrawsAttentionBackAfresh(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheAnewMissIsHeard(t)
	const baker, guest, player, steward, valet, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/steward", "bakery/valet", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[steward] = SpatialEntity{Name: "steward", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, steward} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == steward
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-steward", ActionSpeak, ActionArgs{Target: steward, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-afresh", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[valet] = SpatialEntity{Name: "valet", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, valet, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == valet
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-valet", ActionSpeak, ActionArgs{Target: valet, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheAnewMissIsHeard(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "reopened-anew-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestBothRepeatTheLineAfterTheAnewMiss(t *testing.T) {
	c := nextCircleAfterTheAnewMissIsHeard(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
		return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: id, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
	}
	for _, id := range []string{baker, guest} {
		if r := ask(id, "anew-"+id); r.Status != "accepted" || !strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I was following another conversation.") || strings.Contains(r.Message, "I missed what you said.") {
			t.Fatal(id, r)
		}
	}
}

func TestHeardCircleAfterTheAnewMissSurvivesReopen(t *testing.T) {
	c := nextCircleAfterTheAnewMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheAnewMissIsHeard(t)
}

func nextCircleAfterTheAnewMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAnew(t)
	const baker, guest, player, envoy, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/envoy", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[envoy] = SpatialEntity{Name: "envoy", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, envoy, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == envoy
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-envoy", ActionSpeak, ActionArgs{Target: envoy, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackAnew(t)
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackAnew(t)
	const baker, guest, customer = "bakery/baker", "bakery/guest", "bakery/customer"
	ask := func(id, name string) Result {
		who := c.bakery.Entities[id]
		who.Placement = c.bakery.Entities[customer].Placement
		c.bakery.Entities[id] = who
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
	c := freshAnswerDrawsAttentionBackAnew(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackAnew(t)
}

func freshAnswerDrawsAttentionBackAnew(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	const baker, guest, player, pilot, guard, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/pilot", "bakery/guard", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[pilot] = SpatialEntity{Name: "pilot", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, pilot} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == pilot
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-pilot", ActionSpeak, ActionArgs{Target: pilot, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-anew", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[guard] = SpatialEntity{Name: "guard", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, guard, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == guard
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-guard", ActionSpeak, ActionArgs{Target: guard, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheFurtherMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheFurtherMissIsHeard(t)
}

func nextCircleAfterTheFurtherMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	const baker, guest, player, scout, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/scout", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[scout] = SpatialEntity{Name: "scout", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, scout, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == scout
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-scout", ActionSpeak, ActionArgs{Target: scout, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackYetAgain(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackYetAgain(t)
}

func freshAnswerDrawsAttentionBackYetAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheLatestMissIsHeard(t)
	const baker, guest, player, guide, host, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/guide", "bakery/host", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[guide] = SpatialEntity{Name: "guide", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, guide} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == guide
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-guide", ActionSpeak, ActionArgs{Target: guide, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-yet-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[host] = SpatialEntity{Name: "host", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, host, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == host
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-host", ActionSpeak, ActionArgs{Target: host, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheLatestMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheLatestMissIsHeard(t)
}

func nextCircleAfterTheLatestMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	const baker, guest, player, rider, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/rider", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[rider] = SpatialEntity{Name: "rider", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, rider, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == rider
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-rider", ActionSpeak, ActionArgs{Target: rider, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackOnceMore(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackOnceMore(t)
}

func freshAnswerDrawsAttentionBackOnceMore(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheSecondMissIsHeard(t)
	const baker, guest, player, miller, page, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/miller", "bakery/page", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[miller] = SpatialEntity{Name: "miller", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, miller} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == miller
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-miller", ActionSpeak, ActionArgs{Target: miller, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-once-more", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[page] = SpatialEntity{Name: "page", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, page, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == page
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-page", ActionSpeak, ActionArgs{Target: page, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheSecondMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheSecondMissIsHeard(t)
}

func nextCircleAfterTheSecondMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsAttentionBackAgain(t)
	const baker, guest, player, courier, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/courier", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[courier] = SpatialEntity{Name: "courier", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, courier, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == courier
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-courier", ActionSpeak, ActionArgs{Target: courier, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := freshAnswerDrawsAttentionBackAgain(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	freshAnswerDrawsAttentionBackAgain(t)
}

func freshAnswerDrawsAttentionBackAgain(t *testing.T) *Coordinator {
	t.Helper()
	c := nextCircleAfterTheMissIsHeard(t)
	const baker, guest, player, patron, regular, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/patron", "bakery/regular", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[patron] = SpatialEntity{Name: "patron", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, patron} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == patron
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-patron", ActionSpeak, ActionArgs{Target: patron, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-again", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[regular] = SpatialEntity{Name: "regular", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, regular, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == regular
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-regular", ActionSpeak, ActionArgs{Target: regular, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := nextCircleAfterTheMissIsHeard(t)
	const baker, guest = "bakery/baker", "bakery/guest"
	beforeGuest, err := c.Journal(guest)
	beforeBaker, err2 := c.Journal(baker)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	nextCircleAfterTheMissIsHeard(t)
}

func nextCircleAfterTheMissIsHeard(t *testing.T) *Coordinator {
	t.Helper()
	c := freshAnswerDrawsTheBringerBack(t)
	const baker, guest, player, zeal, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/zeal", "bakery/clerk"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention, c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
	}
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[zeal] = SpatialEntity{Name: "zeal", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, zeal, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == zeal
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-zeal", ActionSpeak, ActionArgs{Target: zeal, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	freshAnswerDrawsTheBringerBack(t)
}

func freshAnswerDrawsTheBringerBack(t *testing.T) *Coordinator {
	t.Helper()
	c := fadedBringerHearsTheCircle(t)
	const baker, guest, player, visitor, calm, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/visitor", "bakery/calm", "bakery/clerk"
	heard := c.bakery.Entities[guest].Placement
	station := c.bakery.Entities[player].Placement
	c.bakery.Entities[visitor] = SpatialEntity{Name: "visitor", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{baker, guest, player, visitor} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == visitor
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-visitor", ActionSpeak, ActionArgs{Target: visitor, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "draw-back", ActionSpeak, ActionArgs{Target: player, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != player || !c.bakery.Entities[guest].Occupied || c.bakery.Entities[baker].Attention != "" || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied, c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	c.bakery.Entities[calm] = SpatialEntity{Name: "calm", Kind: Actor, Placement: station, Seated: true}
	for _, id := range []string{player, calm, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == calm
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-calm", ActionSpeak, ActionArgs{Target: calm, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	open = NotebookEntry{}
	for _, note := range c.bakery.Notebooks[clerk] {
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
	const guest, customer = "bakery/guest", "bakery/customer"
	who := c.bakery.Entities[guest]
	who.Placement = c.bakery.Entities[customer].Placement
	c.bakery.Entities[guest] = who
	return c.Submit(customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: guest, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
}

func TestFadedBringerSurvivesReopen(t *testing.T) {
	c := fadedBringerHearsTheCircle(t)
	const guest = "bakery/guest"
	before, err := c.Journal(guest)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	fadedBringerHearsTheCircle(t)
}

func fadedBringerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c := fadedFreshAnswerHearsTheCircle(t)
	const guest = "bakery/guest"
	if c.bakery.Entities[guest].Occupied || c.bakery.Entities[guest].Attention != "" {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[guest].Attention)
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
	fadedFreshAnswerHearsTheCircle(t)
}

func fadedFreshAnswerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c, heard, station := attentionDrawnBack(t)
	const baker, player = "bakery/baker", "bakery/player"
	if c.bakery.Entities[baker].Attention == "" || !c.bakery.Entities[baker].Occupied {
		t.Fatal(c.bakery.Entities[baker].Attention, c.bakery.Entities[baker].Occupied)
	}
	for _, name := range []string{"quiet-a", "quiet-b", "quiet-c", "quiet-d"} {
		if !c.bakery.Entities[baker].Occupied {
			break
		}
		for _, id := range []string{baker, player} {
			who := c.bakery.Entities[id]
			who.Placement = station
			who.Seated = false
			c.bakery.Entities[id] = who
		}
		if r := c.Submit(player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") {
			t.Fatal(r)
		}
	}
	if c.bakery.Entities[baker].Occupied || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(c.bakery.Entities[baker].Occupied, c.bakery.Entities[baker].Attention)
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
	c, heard, station := attentionDrawnBack(t)
	finishDrawnAside(t, c, heard, station)
	pages, err := c.Journal("bakery/baker")
	if err != nil {
		t.Fatal(err)
	}
	if c.bakery.Entities["bakery/baker"].Attention != "" || !strings.Contains(journalSpeech(pages), "I was following another conversation. I missed what they said.") {
		t.Fatal(c.bakery.Entities["bakery/baker"].Attention, journalSpeech(pages))
	}
}

func attentionDrawnBack(t *testing.T) (*Coordinator, Placement, Placement) {
	t.Helper()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, clerk = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare", "bakery/clerk"
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.bakery.Entities[baker].Attention != "" {
		t.Fatal(r, c.bakery.Entities[baker].Attention)
	}
	for _, id := range []string{baker, player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == player
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(baker, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if r := c.Submit(guest, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: heavy})); r.Status != "accepted" || c.bakery.Entities[baker].Attention != guest {
		t.Fatal(r, c.bakery.Entities[baker].Attention)
	}
	return c, heard, station
}

func finishDrawnAside(t *testing.T, c *Coordinator, heard, station Placement) {
	t.Helper()
	const baker, guest, player, spare, clerk = "bakery/baker", "bakery/guest", "bakery/player", "bakery/spare", "bakery/clerk"
	c.bakery.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: station}
	for _, id := range []string{player, spare, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		person := c.bakery.Entities[id]
		person.Placement = station
		person.Seated = false
		c.bakery.Entities[id] = person
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	releasedBringerHearsTheCircle(t)
}

func releasedBringerHearsTheCircle(t *testing.T) *Coordinator {
	t.Helper()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, clerk = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare", "bakery/clerk"
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || c.bakery.Entities[guest].Attention != baker {
		t.Fatal(r, c.bakery.Entities[guest].Attention)
	}
	for _, id := range []string{guest, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "guest-routine", ActionSpeak, ActionArgs{Target: guest, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.bakery.Entities[guest].Attention != "" || c.bakery.Entities[guest].Occupied {
		t.Fatal(r, c.bakery.Entities[guest].Attention, c.bakery.Entities[guest].Occupied)
	}
	c.bakery.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: station}
	for _, id := range []string{player, spare, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, guest} {
		who := c.bakery.Entities[id]
		who.Placement = heard
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	for _, id := range []string{player, clerk} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[clerk] {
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
	c := weightLiftedAfterTheMiss(t)
	const baker, customer = "bakery/baker", "bakery/customer"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	c := weightLiftedAfterTheMiss(t)
	const baker, player = "bakery/baker", "bakery/player"
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[player].Placement
	who.Seated = false
	c.bakery.Entities[baker] = who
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
	c := nextWordsAfterTheLift(t)
	const baker, customer = "bakery/baker", "bakery/customer"
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[customer].Placement
	c.bakery.Entities[baker] = who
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
	c := nextWordsAfterTheLift(t)
	const baker, player = "bakery/baker", "bakery/player"
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[player].Placement
	who.Seated = false
	c.bakery.Entities[baker] = who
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
	c := nextWordsAfterTheLift(t)
	const baker, player, customer = "bakery/baker", "bakery/player", "bakery/customer"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[player].Placement
	who.Seated = false
	c.bakery.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	who = c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[customer].Placement
	c.bakery.Entities[baker] = who
	if r := c.Submit(customer, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") || strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "felt fine") {
		t.Fatal(r)
	}
}

func TestYieldedListenerHearsThatTheyLetThemGoFirst(t *testing.T) {
	c := nextWordsAfterTheLift(t)
	const baker, neighbor = "bakery/baker", "bakery/neighbor"
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[neighbor].Placement
	c.bakery.Entities[baker] = who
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
	c := nextWordsAfterTheLift(t)
	const baker, neighbor = "bakery/baker", "bakery/neighbor"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[neighbor].Placement
	c.bakery.Entities[baker] = who
	if r := c.Submit(neighbor, spatialProposal(c, "yield", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestOutsiderHearsTheYield(t *testing.T) {
	c := nextWordsAfterTheLift(t)
	const baker, spare = "bakery/baker", "bakery/spare"
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[spare].Placement
	c.bakery.Entities[baker] = who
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
	c := nextWordsAfterTheLift(t)
	const baker, player, spare = "bakery/baker", "bakery/player", "bakery/spare"
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[player].Placement
	who.Seated = false
	c.bakery.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	who = c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[spare].Placement
	c.bakery.Entities[baker] = who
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
	c := nextWordsAfterTheLift(t)
	const baker, player, spare = "bakery/baker", "bakery/player", "bakery/spare"
	before, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
	after, err := c.Journal(baker)
	if err != nil {
		t.Fatal(err)
	}
	text := journalSpeech(after)
	if journalSpeech(before) != text || !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, "I heard the customer speak from the other table.") {
		t.Fatal(text)
	}
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[player].Placement
	who.Seated = false
	c.bakery.Entities[baker] = who
	if r := c.Submit(player, spatialProposal(c, "own-check-in", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "You checked in on me. I told you I felt fine.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	who = c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[spare].Placement
	c.bakery.Entities[baker] = who
	if r := c.Submit(spare, spatialProposal(c, "outside", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard the customer speak from the other table.") ||
		!strings.Contains(r.Message, "The neighbor let them go first.") ||
		strings.Contains(r.Message, "felt fine") || strings.Contains(r.Message, "I missed what you said.") {
		t.Fatal(r)
	}
}

func TestNextWordsGetThroughAfterTheLift(t *testing.T) {
	c := nextWordsAfterTheLift(t)
	pages, err := c.Journal("bakery/baker")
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
	const baker, player, guest, spare, customer, neighbor = "bakery/baker", "bakery/player", "bakery/guest", "bakery/spare", "bakery/customer", "bakery/neighbor"
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-again", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	hide := c.bakery.Entities[customer].Placement
	found := false
	for y := 0; y < bakeryHeight && !found; y++ {
		for x := 0; x < bakeryWidth; x++ {
			heard := hide
			heard.Cell.X, heard.Cell.Y = x, y
			if heard == hide || !c.bakery.isFloorCell(heard.Cell) {
				continue
			}
			who := c.bakery.Entities[baker]
			who.Placement, who.Seated = heard, false
			c.bakery.Entities[baker] = who
			view, err := c.bakery.Observe(c.scope, baker)
			if err == nil && view.hasTarget(customer) && view.hasTarget(neighbor) && view.hasTarget(player) && view.hasTarget(guest) &&
				c.bakery.soundReaches(hide.Cell, heard.Cell, conversationReach) {
				found = true
				break
			}
		}
	}
	if !found || c.bakery.Entities[baker].Occupied {
		t.Fatal(found, c.bakery.Entities[baker].Occupied)
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	c := weightLiftedAfterTheMiss(t)
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func weightLiftedAfterTheMiss(t *testing.T) *Coordinator {
	t.Helper()
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare, customer = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare", "bakery/customer"
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	for _, id := range []string{player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Occupied)
	}
	who := c.bakery.Entities[baker]
	who.Placement = c.bakery.Entities[customer].Placement
	c.bakery.Entities[baker] = who
	if r := c.Submit(customer, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	return c
}

func TestRoutineAnswerLiftsTheDeliveryWeight(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("expected the delivery time to linger")
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	porterAt := c.bakery.Entities[porter]
	porterAt.Placement = heard
	c.bakery.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.bakery.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentAnswersBothCircles(t *testing.T) {
	c := residentBetween(t, false, false, false)
	const baker, porter, customer = "bakery/baker", "bakery/porter", "bakery/customer"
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
		at := c.bakery.Entities[who].Placement
		listener := c.bakery.Entities[porter]
		listener.Placement = at
		c.bakery.Entities[porter] = listener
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentAsksToRepeatOverlap(t *testing.T) {
	c := residentBetween(t, true, false, false)
	const baker, porter, customer = "bakery/baker", "bakery/porter", "bakery/customer"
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
		at := c.bakery.Entities[who].Placement
		listener := c.bakery.Entities[porter]
		listener.Placement = at
		c.bakery.Entities[porter] = listener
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerMissesTheOtherCircle(t *testing.T) {
	c := residentBetween(t, false, true, false)
	const baker, porter, customer, calm = "bakery/baker", "bakery/porter", "bakery/customer", "bakery/calm"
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
	at := c.bakery.Entities[customer].Placement
	who := c.bakery.Entities[porter]
	who.Placement = at
	c.bakery.Entities[porter] = who
	if r := c.Submit(customer, spatialProposal(c, "again", ActionSpeak, ActionArgs{Target: porter, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "Could you say that again? I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerEases(t *testing.T) {
	c := residentBetween(t, false, true, true)
	const baker, porter, spare = "bakery/baker", "bakery/porter", "bakery/spare"
	if c.bakery.Entities[porter].Occupied {
		t.Fatal("still occupied")
	}
	pages, err := c.Journal(porter)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I missed what they said.") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(journalSpeech(pages))
	}
	station := c.bakery.Entities["bakery/player"].Placement
	for _, id := range []string{baker, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[spare] {
		if note.Overheard && note.Open && note.Target == "bakery/player" {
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
	if c.bakery.Entities[porter].Occupied || !strings.Contains(journalSpeech(after), "I heard the customer speak from the other table.") || !strings.Contains(journalSpeech(after), "I missed what they said.") {
		t.Fatal(journalSpeech(after))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerOccupiesTheSpeaker(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, guest, spare = "bakery/baker", "bakery/porter", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[guest].Occupied || c.bakery.Entities[porter].Occupied {
		t.Fatal(c.bakery.Entities[guest].Occupied, c.bakery.Entities[porter].Occupied)
	}
	who := c.bakery.Entities[guest]
	who.Placement = c.bakery.Entities[porter].Placement
	c.bakery.Entities[guest] = who
	station := c.bakery.Entities["bakery/player"].Placement
	for _, id := range []string{baker, spare} {
		at := c.bakery.Entities[id]
		at.Placement = station
		c.bakery.Entities[id] = at
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[spare] {
		if note.Overheard && note.Open && note.Target == "bakery/player" {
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
	if c.bakery.Entities[guest].Occupied || !strings.Contains(journalSpeech(guestJournal), "I missed what they said.") || strings.Contains(journalSpeech(guestJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(guestJournal), journalSpeech(porterJournal))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyNewsOccupiesTheListener(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[baker].Occupied || c.bakery.Entities[porter].Occupied {
		t.Fatal(c.bakery.Entities[baker].Occupied, c.bakery.Entities[porter].Occupied)
	}
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		if id == spare {
			who.Seated = true
		}
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	heard := c.bakery.Entities[porter].Placement
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		if id == spare {
			who.Seated = true
		}
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[baker].Occupied || !strings.Contains(journalSpeech(bakerJournal), "I missed what they said.") || strings.Contains(journalSpeech(bakerJournal), "other table") ||
		!strings.Contains(journalSpeech(porterJournal), "I heard the customer speak from the other table.") {
		t.Fatal(journalSpeech(bakerJournal), journalSpeech(porterJournal))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestRoutineAnswerLeavesTheCircleOpen(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !strings.Contains(r.Message, "Doing all right, thank you.") || c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	porterAt := c.bakery.Entities[porter]
	porterAt.Placement = heard
	c.bakery.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.bakery.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyFeelingOutlastsTheSubject(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, id := range []string{baker, player} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "other-subject", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") || !c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Occupied)
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	porterAt := c.bakery.Entities[porter]
	porterAt.Placement = heard
	c.bakery.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyFeelingFades(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	for _, name := range []string{"quiet-a", "quiet-b", "quiet-c", "quiet-d"} {
		if !c.bakery.Entities[baker].Occupied {
			break
		}
		for _, id := range []string{baker, player} {
			who := c.bakery.Entities[id]
			who.Placement = station
			who.Seated = false
			c.bakery.Entities[id] = who
		}
		if r := c.Submit(player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.bakery.Entities[baker].Occupied {
		t.Fatal("still occupied")
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	porterAt := c.bakery.Entities[porter]
	porterAt.Placement = heard
	c.bakery.Entities[porter] = porterAt
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if c.bakery.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.bakery.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyAnswerReinforcesTheFeeling(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, porter, player, guest, spare = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/spare"
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("expected the heavy news to linger")
	}
	heard := c.bakery.Entities[porter].Placement
	station := c.bakery.Entities[player].Placement
	news := func(name string) {
		t.Helper()
		for _, id := range []string{baker, player} {
			who := c.bakery.Entities[id]
			who.Placement = station
			who.Seated = false
			c.bakery.Entities[id] = who
		}
		if r := c.Submit(player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "Doing all right") {
			t.Fatal(r)
		}
	}
	news("before")
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("faded before the fresh answer")
	}
	for _, id := range []string{player, guest, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = id == spare
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(player, spatialProposal(c, "ask-spare", ActionSpeak, ActionArgs{Target: spare, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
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
	if r := c.Submit(spare, spatialProposal(c, "reinforce", ActionSpeak, ActionArgs{Target: baker, Speech: reinforce})); r.Status != "accepted" || !c.bakery.Entities[baker].Occupied {
		t.Fatal(r, c.bakery.Entities[baker].Occupied)
	}
	news("after-a")
	news("after-b")
	if !c.bakery.Entities[baker].Occupied {
		t.Fatal("faded despite the fresh answer")
	}
	bakerAt := c.bakery.Entities[baker]
	bakerAt.Placement = heard
	c.bakery.Entities[baker] = bakerAt
	porterAt := c.bakery.Entities[porter]
	porterAt.Placement = heard
	c.bakery.Entities[porter] = porterAt
	for _, id := range []string{player, guest} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestHeavyNewsStaysWithTheAsker(t *testing.T) {
	c := residentBetween(t, false, false, true)
	const baker, player, spare = "bakery/baker", "bakery/player", "bakery/spare"
	heardNews := false
	for _, note := range c.bakery.Notebooks[player] {
		if note.Heard && note.Condition == resting {
			heardNews = true
		}
	}
	if !heardNews || c.bakery.Entities[player].Occupied || !c.bakery.Entities[baker].Occupied {
		t.Fatal(heardNews, c.bakery.Entities[player].Occupied, c.bakery.Entities[baker].Occupied)
	}
	heard := c.bakery.Entities["bakery/porter"].Placement
	station := c.bakery.Entities[player].Placement
	playerAt := c.bakery.Entities[player]
	playerAt.Placement = heard
	playerAt.Seated = false
	c.bakery.Entities[player] = playerAt
	for _, id := range []string{baker, spare} {
		who := c.bakery.Entities[id]
		who.Placement = station
		who.Seated = false
		c.bakery.Entities[id] = who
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
	if c.bakery.Entities[player].Occupied || !c.bakery.Entities[baker].Occupied || !strings.Contains(journalSpeech(pages), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(pages), "I missed what they said.") {
		t.Fatal(c.bakery.Entities[player].Occupied, c.bakery.Entities[baker].Occupied, journalSpeech(pages))
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func residentBetween(t *testing.T, overlap, weighted, spare bool) *Coordinator {
	t.Helper()
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player, guest, customer = "bakery/baker", "bakery/porter", "bakery/player", "bakery/guest", "bakery/customer"
	c.bakery.ContentVersion = answerFirstVersion
	spot := c.bakery.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := c.bakery.Entities[id]
		actor.Placement = spot
		c.bakery.Entities[id] = actor
	}
	seated := c.bakery.Entities[player]
	seated.Seated = true
	c.bakery.Entities[player] = seated
	c.bakery.Entities[guest] = SpatialEntity{Name: "guest", Kind: Actor, Placement: spot}
	if spare {
		c.bakery.Entities["bakery/spare"] = SpatialEntity{Name: "spare", Kind: Actor, Placement: spot}
	}
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: player, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, player, guest} {
		actor := c.bakery.Entities[id]
		actor.Placement = spot
		if id == player {
			actor.Seated = true
		}
		c.bakery.Entities[id] = actor
	}
	doorY := c.bakery.Entities["bakery/door"].Placement.Cell.Y
	hidden := false
	var hide Placement
	for y := 0; y < bakeryHeight; y++ {
		if y == doorY {
			continue
		}
		hide = c.bakery.Entities["bakery/door"].Placement
		hide.Cell.X, hide.Cell.Y = 0, y
		away := c.bakery.Entities[porter]
		away.Placement, away.Seated = hide, false
		c.bakery.Entities[porter] = away
		view, err := c.bakery.Observe(scope, porter)
		if err == nil && !view.hasTarget(baker) && !view.hasTarget(player) {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("no cell hides the other conversation")
	}
	c.bakery.Entities[customer] = SpatialEntity{Name: "customer", Kind: Actor, Placement: hide}
	const neighbor = "bakery/neighbor"
	c.bakery.Entities[neighbor] = SpatialEntity{Name: "neighbor", Kind: Actor, Placement: hide, Seated: overlap}
	found := false
	for y := 0; y < bakeryHeight && !found; y++ {
		for x := 0; x < bakeryWidth; x++ {
			at := hide
			at.Cell.X, at.Cell.Y = x, y
			if at == hide || !c.bakery.isFloorCell(at.Cell) {
				continue
			}
			who := c.bakery.Entities[porter]
			who.Placement, who.Seated, who.Fatigue = at, false, 0
			c.bakery.Entities[porter] = who
			view, err := c.bakery.Observe(scope, porter)
			if err == nil && view.hasTarget(baker) && view.hasTarget(player) && view.hasTarget(customer) && view.hasTarget(neighbor) &&
				c.bakery.soundReaches(hide.Cell, at.Cell, conversationReach) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("no cell sees both circles")
	}
	var open NotebookEntry
	for _, note := range c.bakery.Notebooks[guest] {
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
		who := c.bakery.Entities[porter]
		who.Occupied = true
		c.bakery.Entities[porter] = who
		c.bakery.Entities["bakery/calm"] = SpatialEntity{Name: "calm", Kind: Actor, Placement: who.Placement}
	}
	if r := c.Submit(guest, spatialProposal(c, "answer", ActionSpeak, ActionArgs{Target: baker, Speech: answer})); r.Status != "accepted" {
		t.Fatal(r)
	}
	return c
}

func TestSpeechBeyondEarshotStaysMissing(t *testing.T) {
	c := separateCircleFar(t, false, false, true, false, false, false)
	const porter, customer, zeal = "bakery/porter", "bakery/customer", "bakery/zeal"
	nearJournal, err := c.Journal(porter)
	farJournal, err2 := c.Journal(zeal)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if !strings.Contains(journalSpeech(nearJournal), "I heard the customer speak from the other table.") || strings.Contains(journalSpeech(farJournal), "other table") {
		t.Fatal(journalSpeech(nearJournal), journalSpeech(farJournal))
	}
	at := c.bakery.Entities[customer].Placement
	who := c.bakery.Entities[zeal]
	who.Placement = at
	c.bakery.Entities[zeal] = who
	if r := c.Submit(customer, spatialProposal(c, "closer", ActionSpeak, ActionArgs{Target: zeal, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || strings.Contains(r.Message, "other table") || strings.Contains(r.Message, "customer speak") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestMissedLineSurvivesReopen(t *testing.T) {
	c := separateCircleFar(t, false, false, false, true, false, false)
	const zeal, baker = "bakery/zeal", "bakery/baker"
	before, err := c.Journal(zeal)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	c := separateCircleFar(t, false, false, false, true, false, false)
	const porter, customer, zeal = "bakery/porter", "bakery/customer", "bakery/zeal"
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
	who := c.bakery.Entities[zeal]
	who.Attention = customer
	who.Placement = c.bakery.Entities[customer].Placement
	c.bakery.Entities[zeal] = who
	if r := c.Submit(customer, spatialProposal(c, "switch", ActionSpeak, ActionArgs{Target: zeal, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I missed what you said.") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestFragmentHidesTheSpeaker(t *testing.T) {
	c := separateCircleFar(t, false, false, false, false, true, false)
	const baker, visitor = "bakery/baker", "bakery/visitor"
	pages, err := c.Journal(visitor)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I heard “after closing.” I don't know who spoke.") || strings.Contains(journalSpeech(pages), "customer") || strings.Contains(journalSpeech(pages), "other table") {
		t.Fatal(journalSpeech(pages))
	}
	who := c.bakery.Entities[visitor]
	who.Placement = c.bakery.Entities[baker].Placement
	c.bakery.Entities[visitor] = who
	if r := c.Submit(baker, spatialProposal(c, "fragment", ActionSpeak, ActionArgs{Target: visitor, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestMurmurIsNotWords(t *testing.T) {
	c := separateCircleFar(t, false, false, false, false, false, true)
	const baker, listener = "bakery/baker", "bakery/murmur"
	pages, err := c.Journal(listener)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(journalSpeech(pages), "I heard a murmur.") || strings.Contains(journalSpeech(pages), "after closing") || strings.Contains(journalSpeech(pages), "customer") {
		t.Fatal(journalSpeech(pages))
	}
	who := c.bakery.Entities[listener]
	who.Placement = c.bakery.Entities[baker].Placement
	c.bakery.Entities[listener] = who
	if r := c.Submit(baker, spatialProposal(c, "murmur", ActionSpeak, ActionArgs{Target: listener, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		strings.Contains(r.Message, "after closing") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestFragmentRetellingKeepsTheSpeakerUnknown(t *testing.T) {
	c := separateCircleFar(t, false, false, false, false, true, false)
	const visitor, clerk = "bakery/visitor", "bakery/clerk"
	c.bakery.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: c.bakery.Entities[visitor].Placement}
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
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestResidentKeepsTheCircleTheyJoined(t *testing.T) {
	c := separateCircleFar(t, false, false, false, false, true, false)
	const baker, porter, clerk = "bakery/baker", "bakery/porter", "bakery/clerk"
	spot := c.bakery.Entities[baker].Placement
	for _, id := range []string{porter, clerk} {
		who := c.bakery.Entities[id]
		if id == clerk {
			who = SpatialEntity{Name: "clerk", Kind: Actor}
		}
		who.Placement = spot
		c.bakery.Entities[id] = who
	}
	if r := c.Submit(porter, spatialProposal(c, "joined", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "The player said you were taking a breather.") || strings.Contains(r.Message, "after closing") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if r := c.Submit(clerk, spatialProposal(c, "outside", ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "checked in") || strings.Contains(r.Message, "customer") || strings.Contains(r.Message, "other table") {
		t.Fatal(r)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

func TestFragmentSurvivesReopen(t *testing.T) {
	c := separateCircleFar(t, false, false, false, false, true, false)
	const visitor, clerk = "bakery/visitor", "bakery/clerk"
	c.bakery.Entities[clerk] = SpatialEntity{Name: "clerk", Kind: Actor, Placement: c.bakery.Entities[visitor].Placement}
	if r := c.Submit(clerk, spatialProposal(c, "retell", ActionSpeak, ActionArgs{Target: visitor, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" ||
		!strings.Contains(r.Message, "I heard “after closing.” I don't know who spoke.") || strings.Contains(r.Message, "customer") {
		t.Fatal(r)
	}
	heard, err := c.Journal(visitor)
	passed, err2 := c.Journal(clerk)
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	raw, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreBakery(raw, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.Snapshot()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal(err)
	}
	c.bakery = restored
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
	scope := Scope{"bakery", "main"}
	c, err := (BakerySetup{Practice: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const baker, porter, player, customer = "bakery/baker", "bakery/porter", "bakery/player", "bakery/customer"
	c.bakery.ContentVersion = answerFirstVersion
	spot := c.bakery.Entities[baker].Placement
	for _, id := range []string{porter, player} {
		actor := c.bakery.Entities[id]
		actor.Placement = spot
		c.bakery.Entities[id] = actor
	}
	seated := c.bakery.Entities[porter]
	seated.Seated = true
	c.bakery.Entities[porter] = seated
	if between {
		c.bakery.Entities["bakery/guest"] = SpatialEntity{Name: "guest", Kind: Actor, Placement: spot}
	}
	if r := c.Submit(baker, spatialProposal(c, "ask", ActionSpeak, ActionArgs{Target: porter, Speech: checkInQuestion})); r.Status != "accepted" || strings.Contains(r.Message, "replies") {
		t.Fatal(r)
	}
	for _, id := range []string{baker, player} {
		actor := c.bakery.Entities[id]
		actor.Placement = spot
		c.bakery.Entities[id] = actor
	}
	doorY := c.bakery.Entities["bakery/door"].Placement.Cell.Y
	hidden := false
	var hide Placement
	for y := 0; y < bakeryHeight; y++ {
		if y == doorY {
			continue
		}
		hide = c.bakery.Entities["bakery/door"].Placement
		hide.Cell.X, hide.Cell.Y = 0, y
		away := c.bakery.Entities[porter]
		away.Placement, away.Seated = hide, false
		c.bakery.Entities[porter] = away
		view, err := c.bakery.Observe(scope, porter)
		if err == nil && !view.hasTarget(baker) && !view.hasTarget(player) {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("no cell hides the other conversation")
	}
	c.bakery.Entities[customer] = SpatialEntity{Name: "customer", Kind: Actor, Placement: hide}
	const neighbor = "bakery/neighbor"
	c.bakery.Entities[neighbor] = SpatialEntity{Name: "neighbor", Kind: Actor, Placement: hide, Seated: neighborSeated}
	if between {
		const guest = "bakery/guest"
		found := false
		var at Placement
		for y := 0; y < bakeryHeight && !found; y++ {
			for x := 0; x < bakeryWidth; x++ {
				at = hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.bakery.isFloorCell(at.Cell) {
					continue
				}
				who := c.bakery.Entities[guest]
				who.Placement = at
				c.bakery.Entities[guest] = who
				view, err := c.bakery.Observe(scope, guest)
				if err == nil && view.hasTarget(baker) && view.hasTarget(player) && view.hasTarget(customer) && view.hasTarget(neighbor) &&
					c.bakery.soundReaches(hide.Cell, at.Cell, conversationReach) {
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
		const zeal = "bakery/zeal"
		c.bakery.Entities[zeal] = SpatialEntity{Name: "zeal", Kind: Actor, Placement: hide}
		found := false
		for y := 0; y < bakeryHeight && !found; y++ {
			for x := 0; x < bakeryWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.bakery.isFloorCell(at.Cell) {
					continue
				}
				who := c.bakery.Entities[zeal]
				who.Placement = at
				c.bakery.Entities[zeal] = who
				view, err := c.bakery.Observe(scope, zeal)
				if err != nil || !view.hasTarget(customer) || !view.hasTarget(neighbor) || c.bakery.soundReaches(hide.Cell, at.Cell, conversationReach+1) {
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
		const zeal = "bakery/zeal"
		c.bakery.Entities[zeal] = SpatialEntity{Name: "zeal", Kind: Actor, Placement: hide, Attention: baker}
		found := false
		for y := 0; y < bakeryHeight && !found; y++ {
			for x := 0; x < bakeryWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.bakery.isFloorCell(at.Cell) {
					continue
				}
				who := c.bakery.Entities[zeal]
				who.Placement = at
				c.bakery.Entities[zeal] = who
				view, err := c.bakery.Observe(scope, zeal)
				if err != nil || !view.hasTarget(customer) || !view.hasTarget(neighbor) || !c.bakery.soundReaches(hide.Cell, at.Cell, conversationReach) {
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
		const visitor = "bakery/visitor"
		c.bakery.Entities[visitor] = SpatialEntity{Name: "visitor", Kind: Actor, Placement: hide}
		found := false
		for y := 0; y < bakeryHeight && !found; y++ {
			for x := 0; x < bakeryWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.bakery.isFloorCell(at.Cell) {
					continue
				}
				who := c.bakery.Entities[visitor]
				who.Placement = at
				c.bakery.Entities[visitor] = who
				view, err := c.bakery.Observe(scope, visitor)
				if err != nil || view.hasTarget(customer) || !c.bakery.soundReaches(hide.Cell, at.Cell, fragmentReach) {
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
		const listener = "bakery/murmur"
		c.bakery.Entities[listener] = SpatialEntity{Name: "murmur", Kind: Actor, Placement: hide}
		found := false
		for y := 0; y < bakeryHeight && !found; y++ {
			for x := 0; x < bakeryWidth; x++ {
				at := hide
				at.Cell.X, at.Cell.Y = x, y
				if at == hide || !c.bakery.isFloorCell(at.Cell) {
					continue
				}
				who := c.bakery.Entities[listener]
				who.Placement = at
				c.bakery.Entities[listener] = who
				view, err := c.bakery.Observe(scope, listener)
				if err != nil || view.hasTarget(customer) || c.bakery.soundReaches(hide.Cell, at.Cell, fragmentReach) || !c.bakery.soundReaches(hide.Cell, at.Cell, murmurReach) {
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
	for _, note := range c.bakery.Notebooks[player] {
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
