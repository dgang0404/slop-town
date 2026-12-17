// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func askFadedBringer(t *testing.T, c *Coordinator, name string) Result {
	guest, customer := role(t, c, "guest"), role(t, c, "customer")
	who := c.town.Entities[guest]
	who.Placement = c.town.Entities[customer].Placement
	who.WalkedCells = 0
	c.town.Entities[guest] = who
	return sceneSubmit(t, c, customer, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: guest, Speech: SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}}))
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
	if !strings.Contains(text, named(c.town, "I heard the clerk speak from the other table.")) || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(text)
	}
	return c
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
		if r := sceneSubmit(t, c, player, spatialProposal(c, name, ActionSpeak, ActionArgs{Target: baker, Speech: SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}})); r.Status != "accepted" || saysAny(c.town, r.Message, "check-in-fine") {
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
	if !strings.Contains(text, named(c.town, "I heard the clerk speak from the other table.")) || strings.Contains(text, "I was following another conversation.") {
		t.Fatal(text)
	}
	return c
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
	if r := sceneSubmit(t, c, player, spatialProposal(c, "guest-routine", ActionSpeak, ActionArgs{Target: guest, Speech: checkInQuestion})); r.Status != "accepted" || !saysAny(c.town, r.Message, "check-in-fine") || c.town.Entities[guest].Attention != "" || c.town.Entities[guest].Occupied {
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
	if !strings.Contains(guestText, named(c.town, "I heard the clerk speak from the other table.")) || strings.Contains(guestText, "I was following another conversation.") ||
		!strings.Contains(bakerText, named(c.town, "I heard the clerk speak from the other table.")) || strings.Contains(bakerText, "I was following another conversation.") {
		t.Fatal(guestText, bakerText)
	}
	return c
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
	if !strings.Contains(text, "I missed what they said.") || !strings.Contains(text, named(c.town, "I heard the clerk speak from the other table.")) {
		t.Fatal(text)
	}
	return c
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
	if r := sceneSubmit(t, c, player, spatialProposal(c, "routine", ActionSpeak, ActionArgs{Target: baker, Speech: checkInQuestion})); r.Status != "accepted" || !saysAny(c.town, r.Message, "check-in-fine") || c.town.Entities[baker].Occupied {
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
