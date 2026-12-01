// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Complaining (group-talk-feelings.md, owner decision 12). Someone irritated
// can complain to one person at the table instead of talking over anyone.
// Complaining lets off a step of steam, and a second step when the listener is
// someone they like. A listener who hears it out is liked a little more for
// it. Each complaint may wear on the listener and irritate them, more likely
// the more complaining they have heard lately and if they are irritated
// already. Liking someone doesn't protect them from that.
//
// Residents complain at the table's talk when the one who starts it is
// irritated. The player can complain to someone at the table when irritated,
// and can hear out someone they just heard complain.
const (
	complainIntent = "complain"
	hearOutIntent  = "hear_out"
	complaintTopic = "complaint"
	complaintWords = "Someone talked right over me earlier. It's still bothering me."
	complaintReply = "That sounds hard."
	hearOutWords   = "That sounds hard. What happened?"
	hearOutReply   = "Thanks for listening."
	wearChance     = 4 // A complaint wears on the listener with chance (1 + complaints heard lately + 1 if irritated) in 4. A placeholder to tune.
)

// complains reports whether this person complains when they start the table's talk.
func (b *Bakery) complains(id string) bool {
	return b.ContentVersion >= complainVersion && b.Entities[id].Irritated > 0
}

// tableComplainer is the person at the table the actor heard complain on the
// last turn, if any.
func (b *Bakery) tableComplainer(actor string, members []string) string {
	if b.ContentVersion < complainVersion || b.now <= 1 {
		return ""
	}
	notes := b.Notebooks[actor]
	for i := len(notes) - 1; i >= 0 && notes[i].Tick >= b.now-1; i-- {
		e := notes[i]
		if e.Tick != b.now-1 || !e.Complaint || e.Missed {
			continue
		}
		// At the table, the one addressed keeps the speaker as Subject and
		// Target; anyone else keeps the speaker as Subject.
		if who := e.Subject; who != actor && slices.Contains(members, who) && (e.Aside || e.Joined) && !(e.Joined && e.Target == actor && e.Subject != e.Target) {
			return who
		}
	}
	return ""
}

// complaintLines are the player's own ways to complain or to listen.
func (b *Bakery) complaintLines(actor string, members []string) []DialogueChoice {
	if b.ContentVersion < complainVersion {
		return nil
	}
	var lines []DialogueChoice
	if who := b.tableComplainer(actor, members); who != "" {
		line := SpeechLine{Topic: complaintTopic, Intent: hearOutIntent, Tone: "warm", To: who}
		lines = append(lines, DialogueChoice{Line: line, Words: "Hear the " + b.Entities[who].Name + " out: “" + hearOutWords + "”"})
	}
	if b.complains(actor) {
		for _, id := range members {
			line := SpeechLine{Topic: complaintTopic, Intent: complainIntent, Tone: "sore", To: id}
			lines = append(lines, DialogueChoice{Line: line, Words: "Complain to the " + b.Entities[id].Name + ": “" + complaintWords + "”"})
		}
	}
	return lines
}

// speakComplaint resolves the player's complaint or hearing someone out.
func (b *Bakery) speakComplaint(view Observation, line SpeechLine) (spatialEffect, *actionFailure) {
	name := b.Entities[line.To].Name
	x := Exchange{Words: complaintWords, Reply: complaintReply, Statement: SpeechLine{Topic: tableTopic, Intent: line.Intent}, Complaint: true}
	message := "You tell the " + name + ", “" + complaintWords + "”\nThe " + name + " replies, “" + complaintReply + "”"
	if line.Intent == hearOutIntent {
		x = Exchange{Words: hearOutWords, Reply: hearOutReply, Statement: SpeechLine{Topic: tableTopic, Intent: hearOutIntent}}
		message = "You turn to the " + name + ". “" + hearOutWords + "”\nThe " + name + " tells you about it, then says, “" + hearOutReply + "”"
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: line.To, Dialogue: x},
		message: message, entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// wearsOn rolls whether a complaint wears on this listener.
func (b *Bakery) wearsOn(listener string, tick int64) bool {
	e := b.Entities[listener]
	odds := 1 + e.HeardComplaints
	if e.Irritated > 0 {
		odds++
	}
	return int(seededSample(b.Seed, "wears-on/"+listener, uint64(tick))%wearChance) < odds
}

// advanceComplaints applies this turn's complaints and hearing-outs. It runs
// after the other group feelings, so a worn listener's line replaces the
// pleasure of being thanked.
func (b *Bakery) advanceComplaints(events []Event) {
	if b.ContentVersion < complainVersion {
		return
	}
	for i, e := range events {
		x := e.Payload.Dialogue
		if e.Kind != "actors_conversed" || b.Entities[e.ActorID].Kind != Actor || b.Entities[e.Payload.Target].Kind != Actor {
			continue
		}
		var complainer, listener string
		switch {
		case x.Complaint:
			complainer, listener = e.ActorID, e.Payload.Target
		case x.Statement.Intent == hearOutIntent:
			complainer, listener = e.Payload.Target, e.ActorID
		default:
			continue
		}
		b.letOffSteam(complainer)
		if x.Complaint && b.likes(complainer, listener) {
			b.letOffSteam(complainer)
		}
		b.warmTo(complainer, listener)
		worn := b.wearsOn(listener, e.Tick)
		heard := b.Entities[listener]
		heard.HeardComplaints, heard.HeardComplaintsFade = min(heard.HeardComplaints+1, maxFeeling), b.irritatedStepFor(heard)
		if worn {
			heard.Irritated, heard.IrritatedFade = min(heard.Irritated+1, maxFeeling), b.irritatedStepFor(heard)
		}
		b.Entities[listener] = heard
		if worn && listener == e.ActorID {
			events[i].Payload.Felt = FeltWornOn
		}
	}
}

// complaintTableWords retells a complaint at the table in the first person.
func (b *Bakery) complaintTableWords(fact NotebookEntry, owner, asker string) string {
	const about = " about being talked over."
	name := func(id string) string {
		if id == asker {
			return "you"
		}
		return "the " + b.Entities[id].Name
	}
	switch {
	case fact.Target != owner && fact.Target != fact.Subject:
		return "At the table, " + name(fact.Subject) + " complained to " + name(fact.Target) + about
	case fact.Target == owner && fact.Subject != owner:
		return "I complained to " + name(fact.Subject) + about
	}
	return capitalized(name(fact.Subject)) + " complained to me" + about
}

func complaintAside(speaker string) string {
	return "I heard the " + speaker + " complaining at the other table."
}

func (b *Bakery) validHeardComplaints(e SpatialEntity) bool {
	if e.HeardComplaints == 0 && e.HeardComplaintsFade == 0 {
		return true
	}
	return e.Kind == Actor && b.ContentVersion >= complainVersion && e.HeardComplaints > 0 && e.HeardComplaints <= maxFeeling &&
		e.HeardComplaintsFade > 0 && e.HeardComplaintsFade <= b.longestStep(e, b.irritatedStep())
}
