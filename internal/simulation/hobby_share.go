// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Sharing a hobby (hobbies and play, step 3). Someone who saw another person
// practise can ask about it, or, if they share that interest, invite them to
// join in. Either person can turn the invitation down. A meeting is a little
// later, in the same place. Either person can miss it: townsfolk sometimes
// find something else to do, and anyone misses it by not being there.
// The same rules hold for anyone. An empty share still loads.

const (
	hobbyAskIntent    = "ask_hobby"
	hobbyInviteIntent = "invite_hobby"
	hobbyYesIntent    = "hobby_yes"
	hobbyNoIntent     = "hobby_no"
)

// HobbyShare is one open question or one meeting about a hobby someone saw.
// Zero means none: a save from before this step, or a person given from outside.
type HobbyShare struct {
	Who    string // The other person.
	Kind   string
	Place  string // "home:" or "floor:" and the floor they agreed on.
	Meet   int64  // The tick they agreed to meet. Zero is not a meeting.
	Day    int64  // The town day this was last spoken about.
	Open   bool   // An invitation this person has not answered.
	Coming bool   // They mean to be there.
}

var hobbySharePhraseIDs = []string{
	"hobby-ask", "hobby-ask-reply", "hobby-invite", "hobby-yes", "hobby-no",
	"hobby-come", "hobby-decline", "hobby-together", "hobby-missed", "hobby-heard",
}

func (b *Town) hasHobby(id, kind string) bool {
	return slices.ContainsFunc(b.Entities[id].Hobbies, func(h Hobby) bool { return h.Kind == kind })
}

// hobbySeen is the latest hobby this witness saw that person practise.
// Music only heard, with no one in view, is not a sighting.
func (b *Town) hobbySeen(witness, subject string) string {
	entries := b.Notebooks[witness]
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Subject != subject {
			continue
		}
		if kind := entries[i].Action.Hobby(); kind != "" {
			return kind
		}
	}
	return ""
}

func (b *Town) hobbySettled(speaker, listener, kind string) bool {
	s := b.Entities[speaker].Share
	if s.Meet > b.now {
		return true
	}
	return s.Day == townDay(b.now) && s.Who == listener && s.Kind == kind && !s.Open
}

func (b *Town) hobbyPlace(id string) string {
	cell := b.Entities[id].Placement.Cell
	if h := b.homeAt(cell); h != nil {
		return "home:" + h.FloorID
	}
	return "floor:" + cell.FloorID
}

func (b *Town) atShare(id string, s HobbyShare) bool {
	cell := b.Entities[id].Placement.Cell
	if strings.HasPrefix(s.Place, "home:") {
		h := b.homeAt(cell)
		return h != nil && "home:"+h.FloorID == s.Place
	}
	if s.Place != "floor:"+cell.FloorID {
		return false
	}
	other := b.Entities[s.Who].Placement.Cell
	if "floor:"+other.FloorID != s.Place {
		return true // The other person left. This one is still here.
	}
	return inReach(cell, other)
}

func (b *Town) hobbyMeetAt(a, c string, now int64) int64 {
	gap := int64(20 + seededSample(b.Seed, "hobby-meet/"+a+"/"+c, uint64(now))%70) // 20 to 89 minutes.
	return now + gap
}

func (b *Town) hobbyWhen(now, meet int64) string {
	m := b.ClockMinute(meet)
	if m < 0 {
		return "later"
	}
	when := b.spokenClock(m) // As people say it: "half past two" (spoken_time.go).
	if townDay(meet) != townDay(now) {
		return "tomorrow at " + when
	}
	return when
}

// acceptsHobby is the listener's answer. Warm, outgoing people agree more often.
func (b *Town) acceptsHobby(listener, speaker, kind string) bool {
	if !b.hasHobby(listener, kind) {
		return false
	}
	e := b.Entities[listener]
	chance := 25 + 5*e.Warm + 2*e.Outgoing // 32 to 95, out of 100.
	chance /= 1 + e.Loss.level(closedOff)
	return b.chance("hobby-join/"+listener+"/"+speaker+"/"+kind, uint64(townDay(b.now)), uint64(100), int64(chance))
}

// hobbyComing reports whether this person means to keep the meeting.
// The player keeps it, and misses only by not being there.
func (b *Town) hobbyComing(id, other string, meet int64) bool {
	if id == b.playerID() {
		return true
	}
	e := b.Entities[id]
	chance := 45 + 5*e.Careful // 50 to 95. Careful people miss less often.
	return b.chance("hobby-show/"+id+"/"+other, uint64(meet), uint64(100), int64(chance))
}

func (b *Town) setShare(id string, s HobbyShare) {
	e := b.Entities[id]
	e.Share = s
	b.Entities[id] = e
}

func (b *Town) agreeHobby(inviter, guest, kind string) {
	meet := b.hobbyMeetAt(inviter, guest, b.now)
	place := b.hobbyPlace(inviter)
	day := townDay(b.now)
	b.setShare(inviter, HobbyShare{Who: guest, Kind: kind, Place: place, Meet: meet, Day: day, Coming: true})
	b.setShare(guest, HobbyShare{Who: inviter, Kind: kind, Place: place, Meet: meet, Day: day, Coming: true})
	b.keepHobbyMeet(inviter, guest, meet)
	b.keepHobbyMeet(guest, inviter, meet)
}

// keepHobbyMeet drops a townsfolk's intention when the seed says something
// else came up, and otherwise holds them at the place until the meeting.
func (b *Town) keepHobbyMeet(id, other string, meet int64) {
	if b.hobbyComing(id, other, meet) {
		if b.isTownsfolk(id) {
			e := b.Entities[id]
			e.PausedUntil = meet
			b.Entities[id] = e
		}
		return
	}
	e := b.Entities[id]
	e.Share.Coming = false
	b.Entities[id] = e
}

func (b *Town) declineHobby(a, c, kind string) {
	day := townDay(b.now)
	b.setShare(a, HobbyShare{Who: c, Kind: kind, Day: day})
	b.setShare(c, HobbyShare{Who: a, Kind: kind, Day: day})
}

func (b *Town) openHobbyInvite(speaker, listener, kind string) {
	day := townDay(b.now)
	b.setShare(speaker, HobbyShare{Who: listener, Kind: kind, Day: day})
	b.setShare(listener, HobbyShare{Who: speaker, Kind: kind, Day: day, Open: true})
}

func (b *Town) noteHobbyShare(event Event) {
	if event.Kind != "actors_conversed" {
		return
	}
	line := event.Payload.Dialogue.Statement
	kind := line.Topic
	if !slices.Contains(hobbyKinds[:], kind) {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	switch line.Intent {
	case hobbyAskIntent:
		b.setShare(speaker, HobbyShare{Who: listener, Kind: kind, Day: townDay(b.now)})
	case hobbyInviteIntent:
		switch line.Tone {
		case "open":
			b.openHobbyInvite(speaker, listener, kind)
		case "yes":
			b.agreeHobby(speaker, listener, kind)
		case "no":
			b.declineHobby(speaker, listener, kind)
		default:
			if b.acceptsHobby(listener, speaker, kind) {
				b.agreeHobby(speaker, listener, kind)
			} else {
				b.declineHobby(speaker, listener, kind)
			}
		}
	case hobbyYesIntent:
		b.agreeHobby(listener, speaker, kind)
	case hobbyNoIntent:
		b.declineHobby(speaker, listener, kind)
	}
}

func (b *Town) hobbyLines(speaker, listener string) []DialogueChoice {
	if speaker == listener || !b.Entities[listener].aware() {
		return nil
	}
	s := b.Entities[speaker].Share
	if s.Open && s.Who == listener && slices.Contains(hobbyKinds[:], s.Kind) && (s.Day == 0 || s.Day == townDay(b.now)) {
		return []DialogueChoice{
			{Line: SpeechLine{Topic: s.Kind, Intent: hobbyYesIntent, Tone: "warm"}, Words: b.phrase("hobby-come", "Yes, I'll come.")},
			{Line: SpeechLine{Topic: s.Kind, Intent: hobbyNoIntent, Tone: "plain"}, Words: b.phrase("hobby-decline", "No, not this time.")},
		}
	}
	if s.Meet > b.now {
		return nil
	}
	kind := b.hobbySeen(speaker, listener)
	if kind == "" || b.hobbySettled(speaker, listener, kind) {
		return nil
	}
	lines := []DialogueChoice{{
		Line:  SpeechLine{Topic: kind, Intent: hobbyAskIntent, Tone: "curious"},
		Words: b.fillPhrase("hobby-ask", "I saw you practising {hobby}.", map[string]string{"hobby": kind}),
	}}
	if b.hasHobby(speaker, kind) {
		lines = append(lines, DialogueChoice{Line: SpeechLine{Topic: kind, Intent: hobbyInviteIntent, Tone: "warm"}, Words: b.fillPhrase("hobby-invite", "Would you practise {hobby} with me a little later?", map[string]string{"hobby": kind})})
	}
	return lines
}

func (b *Town) hobbyAskReply() string {
	return b.phrase("hobby-ask-reply", "I like it. I pick it up when I can.")
}

func (b *Town) hobbyYesReply(inviter, guest string) string {
	meet := b.hobbyMeetAt(inviter, guest, b.now)
	return b.fillPhrase("hobby-yes", "I'll be here around {when}.", map[string]string{"when": b.hobbyWhen(b.now, meet)})
}

func (b *Town) hobbyNoReply() string {
	return b.phrase("hobby-no", "Not today.")
}

// hobbyHeardLine is an invitation or a question said to the player.
func (b *Town) hobbyHeardLine(event Event) string {
	return b.fillPhrase("hobby-heard", "{who} says, “{words}”.", map[string]string{
		"who": b.theName(event.ActorID), "words": event.Payload.Dialogue.Words,
	})
}

// hobbyShareTurn is one townsfolk's chance, once in an afternoon or evening,
// to speak to someone in reach whose practice they saw.
func (b *Town) hobbyShareTurn(id string, tick int64) spatialEffect {
	e := b.Entities[id]
	if (len(e.Hobbies) == 0 && len(b.Notebooks[id]) == 0) || !e.aware() || e.HeldUntil > 0 || b.onShift(id) || e.Share.Meet > tick || e.Share.Open {
		return spatialEffect{}
	}
	minute := b.ClockMinute(tick)
	day := uint64(townDay(tick))
	key := "hobby-share/" + id
	if minute < 0 || minute != 14*60+int64(seededSample(b.Seed, key+"/when", day)%360) {
		return spatialEffect{}
	}
	if !b.chance(key+"/chance", day, uint64(100), int64(15+4*e.Curious)) {
		return spatialEffect{}
	}
	var found []string
	for other, oe := range b.Entities {
		if other == id || oe.Kind != Actor || !oe.aware() || !inReach(e.Placement.Cell, oe.Placement.Cell) {
			continue
		}
		kind := b.hobbySeen(id, other)
		if kind == "" || b.hobbySettled(id, other, kind) {
			continue
		}
		found = append(found, other+"\t"+kind)
	}
	if len(found) == 0 {
		return spatialEffect{}
	}
	slices.Sort(found)
	other, kind, _ := strings.Cut(found[seededSample(b.Seed, key+"/who", day)%uint64(len(found))], "\t")
	return b.hobbyRemark(id, other, kind, b.hasHobby(id, kind) && seededSample(b.Seed, key+"/invite", day)%2 == 0)
}

func (b *Town) hobbyRemark(id, other, kind string, invite bool) spatialEffect {
	var x Exchange
	if invite {
		x.Words = b.fillPhrase("hobby-invite", "Would you practise {hobby} with me a little later?", map[string]string{"hobby": kind})
		tone := "open"
		if other != b.playerID() {
			if b.acceptsHobby(other, id, kind) {
				tone = "yes"
			} else {
				tone = "no"
			}
		}
		x.Statement = SpeechLine{Topic: kind, Intent: hobbyInviteIntent, Tone: tone}
		switch tone {
		case "yes":
			x.Reply = b.hobbyYesReply(id, other)
		case "no":
			x.Reply = b.hobbyNoReply()
		}
	} else {
		x.Words = b.fillPhrase("hobby-ask", "I saw you practising {hobby}.", map[string]string{"hobby": kind})
		x.Statement = SpeechLine{Topic: kind, Intent: hobbyAskIntent, Tone: "curious"}
		if other != b.playerID() {
			x.Reply = b.hobbyAskReply()
		}
	}
	return spatialEffect{
		kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: b.Entities[id],
	}
}

func (b *Town) expireHobbyAsks(tick int64) {
	today := townDay(tick)
	for id, e := range b.Entities {
		s := e.Share
		if s.Open && s.Meet == 0 && s.Day > 0 && s.Day < today {
			e.Share = HobbyShare{}
			b.Entities[id] = e
		}
	}
}

func (b *Town) hobbyPairsDue(tick int64) [][2]string {
	var pairs [][2]string
	for id, e := range b.Entities {
		s := e.Share
		if s.Meet != tick || s.Who == "" || id >= s.Who {
			continue
		}
		other := b.Entities[s.Who].Share
		if other.Meet == tick && other.Who == id && other.Kind == s.Kind {
			pairs = append(pairs, [2]string{id, s.Who})
		}
	}
	slices.SortFunc(pairs, func(a, b [2]string) int { return strings.Compare(a[0]+a[1], b[0]+b[1]) })
	return pairs
}

func (b *Town) showedForHobby(id string, s HobbyShare) bool {
	e := b.Entities[id]
	return s.Coming && e.aware() && e.HeldUntil == 0 && !b.onShift(id) && b.atShare(id, s)
}

func (b *Town) countSharedHobby(id, kind string) {
	e := b.Entities[id]
	if !b.hasHobby(id, kind) {
		return
	}
	if e.ReadingFrom != 0 { // Joining in closes the book (reading.go).
		b.finishStudy(id, &e, b.now)
		e.BusyWith, e.BusyUntil = "", 0
		b.Entities[id] = e
	}
	effect, fail := b.planHobby(id, e, Proposal{Action: hobbyAction(kind)}, kind)
	if fail != nil || effect.kind != "hobby_practised" {
		return
	}
	e = effect.entity
	e.BusyWith, e.BusyUntil = "", 0 // Joining in counts as a session. It does not take the afternoon.
	b.Entities[id] = e
}

func (b *Town) resolveHobbyMeet(a, c string, tick int64) spatialEffect {
	sa := b.Entities[a].Share
	kind := sa.Kind
	aHere := b.showedForHobby(a, sa)
	cHere := b.showedForHobby(c, b.Entities[c].Share)
	if aHere && cHere {
		b.countSharedHobby(a, kind)
		b.countSharedHobby(c, kind)
	}
	day := townDay(tick)
	b.setShare(a, HobbyShare{Who: c, Kind: kind, Day: day})
	b.setShare(c, HobbyShare{Who: a, Kind: kind, Day: day})
	if !aHere && !cHere {
		return spatialEffect{} // Neither came. Nothing was seen.
	}
	met := aHere && cHere
	present, absent := a, c
	if met && (a == b.playerID() || c == b.playerID()) {
		present = b.playerID()
		absent = a
		if present == a {
			absent = c
		}
	} else if !aHere {
		present, absent = c, a
	}
	body := ""
	if present == b.playerID() {
		who := b.theName(absent)
		if met {
			body = b.fillPhrase("hobby-together", "You practise {hobby} with {who}.", map[string]string{"hobby": kind, "who": who})
		} else {
			body = b.fillPhrase("hobby-missed", "You waited, but {who} didn't come.", map[string]string{"who": who})
		}
	}
	verdict := "missed"
	if met {
		verdict = "met"
	}
	return spatialEffect{
		kind: "hobby_shared", entityID: present, entity: b.Entities[present], message: body,
		payload: EventPayload{Target: absent, Body: body, Verdict: verdict, Stream: kind},
	}
}

func (b *Town) applyHobbyMeetings(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	tick := clock.Tick()
	b.expireHobbyAsks(tick)
	for _, pair := range b.hobbyPairsDue(tick) {
		effect := b.resolveHobbyMeet(pair[0], pair[1], tick)
		if effect.kind == "" {
			continue
		}
		action := primary.child(primary.Sequence+uint64(len(events))+1, effect.entityID, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, err
		}
		events = append(events, action)
	}
	return events, nil
}

func (b *Town) validHobbyShare(id string, e SpatialEntity) error {
	s := e.Share
	if s == (HobbyShare{}) {
		return nil
	}
	placeOK := s.Place == "" || strings.HasPrefix(s.Place, "home:") || strings.HasPrefix(s.Place, "floor:")
	if e.Kind != Actor || s.Who == "" || s.Who == id || b.Entities[s.Who].Kind != Actor ||
		!slices.Contains(hobbyKinds[:], s.Kind) || s.Meet < 0 || s.Day < 0 || !placeOK {
		return fmt.Errorf("invalid hobby share for %q", id)
	}
	return nil
}
