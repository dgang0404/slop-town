// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// A specialist performs or competes (hobbies and play, step 4). Skill of 7
// or more in a hobby is the specialist's. An opportunity comes along once,
// at a seeded minute, and can be let pass. Preparation and the size of the
// gathering are drawn from seeded ranges. A second person who shares the
// hobby may be asked to compete, and may refuse or miss it. What a witness
// notices depends on the distance and on whether they can see or only hear.
// The same rules hold for anyone. An empty occasion still loads.

const (
	ActionPerform ActionKind = "perform"
	showSkill                = 7
	showAskIntent            = "show_ask"
	showYesIntent            = "show_yes"
	showNoIntent             = "show_no"
)

// HobbyOccasion is one performance being prepared or about to start.
// Nil means none: a save from before this step, or a town given from outside.
type HobbyOccasion struct {
	Kind   string
	Lead   string
	Rival  string // Empty when nobody was asked, or they refused.
	Place  string
	Size   int // 1 is close by, 2 a little further, 3 the wide one.
	Begin  int64
	Until  int64
	Asked  bool // The rival has not answered. The player is asked this way.
	Coming bool // The rival means to be there.
}

var hobbyShowPhraseIDs = []string{
	"perform-ready", "perform-did", "perform-with", "perform-missed",
	"perform-ask", "perform-yes", "perform-no", "perform-yes-reply", "perform-no-reply",
	"perform-saw", "perform-saw-two", "perform-see", "perform-see-two",
	"observed-show", "observed-show-two", "fail-perform",
	"long-keep-preparing", "long-finish-preparing", "long-stop-preparing",
}

func init() {
	longActionMinutes[ActionPerform] = 10
	longActionVerb[ActionPerform] = "preparing"
}

func performAction(kind string) ActionKind { return ActionKind("perform_" + kind) }

func performKind(action ActionKind) string {
	kind, ok := strings.CutPrefix(string(action), "perform_")
	if ok && slices.Contains(hobbyKinds[:], kind) {
		return kind
	}
	return ""
}

func showDoing(kind string) string {
	switch kind {
	case "yo-yo":
		return "working a yo-yo"
	case "music":
		return "playing music"
	case "dancing":
		return "dancing"
	case "whittling":
		return "whittling"
	case "painting":
		return "showing a painting"
	default:
		return kind
	}
}

func showDistance(size int) int {
	switch size {
	case 1:
		return 1
	case 3:
		return 8
	default:
		return 4
	}
}

func showEarshot(size int) int {
	switch size {
	case 1:
		return 2
	case 3:
		return 6
	default:
		return 4
	}
}

func (b *Town) specialistHobbies(id string) []string {
	var kinds []string
	for _, h := range b.Entities[id].Hobbies {
		if h.Skill >= showSkill && slices.Contains(hobbyKinds[:], h.Kind) {
			kinds = append(kinds, h.Kind)
		}
	}
	return kinds
}

func (b *Town) showReady(id string, tick int64) bool {
	e := b.Entities[id]
	return e.Kind == Actor && e.aware() && e.HeldUntil == 0 && e.PausedUntil <= tick && !b.residentBusy(id, tick) && !b.onShift(id)
}

// showMinute is the one minute, between 3 and 5 in the afternoon, when this
// person's chance comes. It is stable for the day.
func (b *Town) showMinute(id string, day int64) int64 {
	return 15*60 + int64(seededSample(b.Seed, "show/when/"+id, uint64(day))%120)
}

// showChance is how often the chance is taken up. Curiosity raises it and
// being set in one's ways lowers it. Neither end is certain.
func (b *Town) showChance(id string, day int64) bool {
	n := 8
	if b.curious(id) {
		n += 10
	}
	if b.setInWays(id) {
		n -= 5
	}
	if n < 3 {
		n = 3
	}
	return b.chance("show/chance/"+id, uint64(day), uint64(100), int64(n))
}

func (b *Town) showPrep(id string, tick int64) int {
	n := 15 + int(seededSample(b.Seed, "show/prep/"+id, uint64(tick))%30) // 15 to 44 minutes.
	if b.careful(id) {
		n += 8
	}
	if b.easygoing(id) {
		n -= 8
	}
	if n < 10 {
		n = 10
	}
	if n > 55 {
		n = 55
	}
	return n
}

func (b *Town) showSize(id string, tick int64) int {
	n := 1 + int(seededSample(b.Seed, "show/size/"+id, uint64(tick))%3)
	lean := seededSample(b.Seed, "show/size-lean/"+id, uint64(tick))%2 == 0
	out := b.Entities[id].Outgoing
	if out >= outgoingLevel && n < 3 && lean {
		n++
	}
	if out > 0 && out <= introvertedLevel && n > 1 && lean {
		n--
	}
	return n
}

// staysForShow is whether someone who agreed still means to be there.
// A careful person stays more often. An easygoing one finds something else
// more often. The player stays, and misses only by not being there.
func (b *Town) staysForShow(id string, tick int64) bool {
	if id == b.playerID() {
		return true
	}
	n := 55
	if b.careful(id) {
		n = 82
	}
	if b.easygoing(id) {
		n = 28
	}
	return b.chance("show/stay/"+id, uint64(tick), uint64(100), int64(n))
}

func (b *Town) acceptsShow(listener, kind string, tick int64) bool {
	if !b.hasHobby(listener, kind) {
		return false
	}
	e := b.Entities[listener]
	chance := 25 + 5*e.Warm + 2*e.Outgoing
	return b.chance("show/join/"+listener+"/"+kind, uint64(townDay(tick)), uint64(100), int64(chance))
}

func (b *Town) showCompany(id, kind, place string, tick int64) []string {
	var ids []string
	for other, e := range b.Entities {
		if other == id || e.Kind != Actor || !e.aware() || e.HeldUntil > 0 || b.onShift(other) || b.residentBusy(other, tick) {
			continue
		}
		if b.hobbyPlace(other) != place || !b.hasHobby(other, kind) {
			continue
		}
		ids = append(ids, other)
	}
	slices.Sort(ids)
	return ids
}

func (b *Town) performOffered(id string) bool {
	return b.Occasion == nil && slices.Contains(b.specialistHobbies(id), b.ShowOffer)
}

func (b *Town) refreshShowOffer(id string, tick int64) {
	if id == "" {
		return
	}
	if b.Occasion != nil || (b.ShowUntil > 0 && tick > b.ShowUntil) {
		b.ShowOffer, b.ShowUntil = "", 0
	}
	if b.ShowOffer != "" || b.Occasion != nil || b.ShowDay == townDay(tick) || !b.showReady(id, tick) {
		return
	}
	day := townDay(tick)
	if b.ClockMinute(tick) != b.showMinute(id, day) || !b.showChance(id, day) {
		return
	}
	kinds := b.specialistHobbies(id)
	if len(kinds) == 0 {
		return
	}
	b.ShowOffer = kinds[seededSample(b.Seed, "show/kind/"+id, uint64(day))%uint64(len(kinds))]
	b.ShowUntil = tick + 30
}

func (b *Town) planPerform(id string) (spatialEffect, *actionFailure) {
	if !b.performOffered(id) || !b.showReady(id, b.now) {
		return spatialEffect{}, b.actionUnavailable("fail-perform", "There isn't a chance for that just now.")
	}
	return b.startShow(id, b.now, b.ShowOffer), nil
}

func (b *Town) occasionTurn(id string, tick int64) spatialEffect {
	if b.Occasion != nil || b.ShowDay == townDay(tick) || id == b.playerID() || !b.showReady(id, tick) {
		return spatialEffect{}
	}
	day := townDay(tick)
	if b.ClockMinute(tick) != b.showMinute(id, day) || !b.showChance(id, day) {
		return spatialEffect{}
	}
	kinds := b.specialistHobbies(id)
	if len(kinds) == 0 {
		return spatialEffect{}
	}
	kind := kinds[seededSample(b.Seed, "show/kind/"+id, uint64(day))%uint64(len(kinds))]
	return b.startShow(id, tick, kind)
}

func (b *Town) startShow(id string, tick int64, kind string) spatialEffect {
	if !slices.Contains(hobbyKinds[:], kind) || !b.showReady(id, tick) {
		return spatialEffect{}
	}
	place := b.hobbyPlace(id)
	o := &HobbyOccasion{
		Kind: kind, Lead: id, Place: place,
		Size:  b.showSize(id, tick),
		Begin: tick + int64(b.showPrep(id, tick)),
	}
	o.Until = o.Begin + 8 + int64(seededSample(b.Seed, "show/length/"+id, uint64(tick))%13) // 8 to 20 minutes.
	company := b.showCompany(id, kind, place, tick)
	if len(company) > 0 && seededSample(b.Seed, "show/contest/"+id, uint64(tick))%2 == 0 {
		rival := company[seededSample(b.Seed, "show/who/"+id, uint64(tick))%uint64(len(company))]
		if rival == b.playerID() {
			o.Rival, o.Asked = rival, true
		} else if b.acceptsShow(rival, kind, tick) {
			o.Rival, o.Coming = rival, b.staysForShow(rival, tick)
		}
	}
	e := b.Entities[id]
	e.BusyWith, e.BusyUntil = ActionPerform, o.Begin
	doing := showDoing(kind)
	if o.Asked {
		words := b.fillPhrase("perform-ask", "Will you spend a while "+doing+" with me?", map[string]string{"doing": doing})
		x := Exchange{Words: words, Statement: SpeechLine{Topic: kind, Intent: showAskIntent, Tone: "open"}}
		return spatialEffect{
			kind: "actors_conversed", message: b.dialogueMessage(x, b.Entities[o.Rival].Name),
			entityID: id, entity: e, payload: EventPayload{Target: o.Rival, Dialogue: x, Occasion: o},
		}
	}
	message := ""
	if id == b.playerID() {
		message = b.fillPhrase("perform-ready", "You get ready to spend a while "+doing+".", map[string]string{"doing": doing})
	}
	return spatialEffect{
		kind: "hobby_ready", message: message, entityID: id, entity: e,
		payload: EventPayload{Body: kind, Occasion: o},
	}
}

func (b *Town) installOccasion(o *HobbyOccasion, tick int64) {
	if o == nil || o.Lead == "" {
		return
	}
	saved := *o
	b.Occasion = &saved
	b.ShowDay = townDay(tick)
	b.ShowOffer, b.ShowUntil = "", 0
}

func (b *Town) applyOccasion(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	tick := clock.Tick()
	b.refreshShowOffer(primary.ActorID, tick)
	o := b.Occasion
	if o == nil || tick < o.Begin {
		return events, nil
	}
	effect := b.resolveShow(tick)
	if effect.kind == "" {
		return events, nil
	}
	action := primary.child(primary.Sequence+uint64(len(events))+1, effect.entityID, "spatial", effect.kind, effect.payload)
	if err := b.applySpatial(&action, effect, clock); err != nil {
		return nil, err
	}
	return append(events, action), nil
}

func (b *Town) resolveShow(tick int64) spatialEffect {
	o := b.Occasion
	if o == nil {
		return spatialEffect{}
	}
	if tick > o.Until {
		b.Occasion = nil
		return spatialEffect{}
	}
	leadHere := b.atShow(o.Lead, o)
	rivalHere := o.Rival != "" && o.Coming && b.atShow(o.Rival, o)
	b.Occasion = nil
	if !leadHere {
		if o.Rival == b.playerID() && b.atShow(b.playerID(), o) {
			who := b.theName(o.Lead)
			body := b.fillPhrase("perform-missed", "You were ready, but "+who+" didn't come.", map[string]string{"who": who})
			return spatialEffect{
				kind: "hobby_missed", message: body, entityID: b.playerID(), entity: b.Entities[b.playerID()],
				payload: EventPayload{Target: o.Lead, Body: body, Verdict: "missed"},
			}
		}
		return spatialEffect{}
	}
	b.countSharedHobby(o.Lead, o.Kind)
	if rivalHere {
		b.countSharedHobby(o.Rival, o.Kind)
	}
	doing := showDoing(o.Kind)
	body := ""
	player := b.playerID()
	switch {
	case o.Lead == player && rivalHere:
		body = b.fillPhrase("perform-with", "You spend a while "+doing+" with "+b.theName(o.Rival)+".", map[string]string{"doing": doing, "who": b.theName(o.Rival)})
	case o.Lead == player:
		body = b.fillPhrase("perform-did", "You spend a while "+doing+".", map[string]string{"doing": doing})
	case rivalHere && o.Rival == player:
		body = b.fillPhrase("perform-with", "You spend a while "+doing+" with "+b.theName(o.Lead)+".", map[string]string{"doing": doing, "who": b.theName(o.Lead)})
	}
	target := ""
	if rivalHere {
		target = o.Rival
	}
	return spatialEffect{
		kind: "hobby_shown", message: body, entityID: o.Lead, entity: b.Entities[o.Lead],
		payload: EventPayload{Target: target, Body: o.Kind, Value: uint64(o.Size), Verdict: "shown"},
	}
}

func (b *Town) atShow(id string, o *HobbyOccasion) bool {
	if o == nil || id == "" {
		return false
	}
	e := b.Entities[id]
	return e.aware() && e.HeldUntil == 0 && !b.onShift(id) && b.hobbyPlace(id) == o.Place
}

func (b *Town) showLines(speaker, listener string) []DialogueChoice {
	o := b.Occasion
	if o == nil || !o.Asked || speaker != o.Rival || listener != o.Lead {
		return nil
	}
	return []DialogueChoice{
		{Line: SpeechLine{Topic: o.Kind, Intent: showYesIntent, Tone: "warm"}, Words: b.phrase("perform-yes", "Yes, I'll be there.")},
		{Line: SpeechLine{Topic: o.Kind, Intent: showNoIntent, Tone: "plain"}, Words: b.phrase("perform-no", "Not this time.")},
	}
}

func (b *Town) noteHobbyShow(event Event) {
	o := b.Occasion
	if o == nil {
		return
	}
	switch event.Payload.Dialogue.Statement.Intent {
	case showYesIntent:
		if event.ActorID == o.Rival {
			o.Asked, o.Coming = false, true
		}
	case showNoIntent:
		if event.ActorID == o.Rival {
			o.Asked, o.Coming, o.Rival = false, false, ""
		}
	default:
		return
	}
	b.Occasion = o
}

func (b *Town) noteShowWitnesses(event Event) {
	if event.Payload.Verdict != "shown" {
		return
	}
	kind := event.Payload.Body
	if performKind(performAction(kind)) == "" {
		return
	}
	size := int(event.Payload.Value)
	lead := event.ActorID
	leadCell := b.Entities[lead].Placement.Cell
	rival := event.Payload.Target
	var saw []string
	defer func() { b.paidForShow(event, saw) }() // hobby_earnings.go
	for id, e := range b.Entities {
		if !e.aware() || id == lead || e.Placement.Cell.FloorID != leadCell.FloorID {
			continue
		}
		if manhattanDistance(e.Placement.Cell, leadCell) > showDistance(size) {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(lead) {
			continue
		}
		entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: lead, Action: performAction(kind)}
		if rival != "" && rival != id && b.Entities[rival].Placement.Cell.FloorID == e.Placement.Cell.FloorID &&
			manhattanDistance(e.Placement.Cell, b.Entities[rival].Placement.Cell) <= showDistance(size) && view.hasTarget(rival) {
			entry.Target = rival
		}
		b.appendSighting(id, entry)
		saw = append(saw, id)
	}
}

func (b *Town) showSeenLine(viewer string, event Event) string {
	var entry NotebookEntry
	found := false
	for _, n := range b.Notebooks[viewer] {
		if n.SourceSequence == event.Sequence && performKind(n.Action) != "" {
			entry, found = n, true
		}
	}
	if !found {
		return ""
	}
	doing := showDoing(performKind(entry.Action))
	who := b.theName(entry.Subject)
	if entry.Target != "" {
		other := b.theName(entry.Target)
		return b.fillPhrase("perform-see-two", "You see "+who+" and "+other+" "+doing+".", map[string]string{"who": who, "other": other, "doing": doing})
	}
	return b.fillPhrase("perform-see", "You see "+who+" "+doing+".", map[string]string{"who": who, "doing": doing})
}

func (b *Town) validOccasion() error {
	if err := b.validMusicNoticed(); err != nil { // music_noticed.go
		return err
	}
	if err := b.validBands(); err != nil {
		return err
	}
	if err := b.validShifts(); err != nil {
		return err // shift_trade.go
	}
	if err := b.validMusicPassed(); err != nil {
		return err
	}
	if err := b.validDoor(); err != nil {
		return err
	}
	if err := b.validShown(); err != nil {
		return err
	}
	if b.ShowDay < 0 || b.ShowUntil < 0 {
		return fmt.Errorf("invalid performance")
	}
	if b.ShowOffer != "" && !slices.Contains(hobbyKinds[:], b.ShowOffer) {
		return fmt.Errorf("invalid performance")
	}
	o := b.Occasion
	if o == nil {
		return nil
	}
	placeOK := strings.HasPrefix(o.Place, "home:") || strings.HasPrefix(o.Place, "floor:")
	if !slices.Contains(hobbyKinds[:], o.Kind) || o.Lead == "" || b.Entities[o.Lead].Kind != Actor ||
		o.Size < 1 || o.Size > 3 || o.Begin <= 0 || o.Until <= o.Begin || !placeOK {
		return fmt.Errorf("invalid performance")
	}
	if o.Rival != "" && (o.Rival == o.Lead || b.Entities[o.Rival].Kind != Actor) {
		return fmt.Errorf("invalid performance")
	}
	if o.Asked && o.Rival == "" {
		return fmt.Errorf("invalid performance")
	}
	return nil
}
