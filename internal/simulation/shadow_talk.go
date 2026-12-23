// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

var asideIDs = []string{"repair", "pedestal", "dismiss", "disown", "insist", "swing", "twist", "swing-back", "twist-back", "credit", "blame", "burden", "order", "rescue", "brag", "lean", "boss", "credit-back", "burden-back", "order-back", "grumble", "faint", "scene", "enough", "limit", "answer-back", "hear-out", "quibble", "fuss", "raise", "mess", "bad", "ruin", "ruining", "ruined",
	"owned", "denied", "hear-out-pedestal",
	"enough-brag", "limit-brag", "repair-brag", "rescue-lean", "hear-out-lean", "enough-lean", "limit-lean", "repair-lean", "enough-boss", "limit-boss", "repair-boss",
	"enough-quibble", "limit-quibble", "repair-quibble", "enough-swing", "limit-swing", "repair-swing"}

// Saying it to the person's face. Any other remark about someone is gossip.
var toTheirFace = []string{"swing-back", "twist-back", "credit-back", "burden-back", "order-back", "answer-back", "raise"}

type impression struct {
	Who, Topic string
	Sequence   uint64
}

type aside struct {
	DialogueChoice
	reading ShadowReading
}

func (b *Town) remark(id, other, topic string, vars map[string]string) string {
	return b.lineAt("aside-"+topic, "", vars, wordMoment{person: id, key: other, tick: b.now})
}

func (b *Town) asideFor(id, other string) aside {
	a := b.Entities[id]
	var options []aside
	add := func(r ShadowReading, topic string, source uint64, vars map[string]string) {
		words := b.remark(id, other, topic, vars)
		if words != "" {
			options = append(options, aside{DialogueChoice{Line: SpeechLine{Topic: topic, Intent: "remark", Tone: "plain", Source: source}, Words: words}, r})
		}
	}
	pick := func(keys ...string) string {
		return keys[seededSample(b.Seed, "remark/"+id+"/"+other, uint64(b.now))%uint64(len(keys))]
	}
	readings := b.ShadowAt(id, other)
	doing, _ := b.visibleTask(id)
	finished := a.BakedDay == townDay(b.now) && a.Batch != 0
	if r := readings[admiration]; r.Shows && finished && a.Batch >= goodBatch && b.goods() != "" {
		add(r, "credit", 0, map[string]string{"goods": b.goods()})
	}
	if r := readings[hardship]; r.Shows {
		if finished && a.Batch < goodBatch {
			add(r, "blame", 0, nil)
		} else if doing != "" || a.NeedFelt != "" || a.Fatigue > 0 {
			add(r, "burden", 0, nil)
		}
	}
	if r := readings[control]; r.Shows {
		if task, _ := b.visibleTask(other); task != "" || doing != "" || a.Partner == other {
			add(r, "order", 0, nil)
		}
	}
	if r := readings[fault]; r.Shows {
		topic := pick("grumble", "bad", "ruin")
		if a.Warm >= traitMiddle && a.Irritated == 0 {
			topic = "faint"
		}
		add(r, topic, 0, nil)
	}
	if r := readings[flare]; r.Shows {
		add(r, pick("scene", "mess", "ruining", "ruined"), 0, nil)
	}
	if r := readings[extremes]; r.Shows && b.knowsForTalk(id, other) {
		if a.Irritated > 0 || b.distrusts(id, other) {
			add(r, "dismiss", 0, nil)
		} else if a.Pleased > 0 || b.likes(id, other) {
			add(r, "pedestal", 0, nil)
		}
	}
	if r := readings[denial]; r.Shows {
		// Only dispute a check-in that both parties recorded, never hearsay.
		notes := b.Notebooks[id]
		for i := len(notes) - 1; i >= 0; i-- {
			n := notes[i]
			if n.Subject != other || n.Condition == "" || !n.Asked || n.Overheard || n.Open || n.Joined {
				continue
			}
			if heard, ok := b.entryAt(other, n.SourceSequence); ok && !heard.Asked && heard.Subject == id && !heard.Overheard && heard.Condition == n.Condition {
				add(r, "disown", n.SourceSequence, nil)
				break
			}
		}
	}
	if seen := a.Impression; seen != nil && !b.keepsToThemselves(id, other) && b.knowsForTalk(id, other) && b.chance("retell/"+id+"/"+other, uint64(b.now), noticeOutOf, int64(b.noticing(id)+a.Outgoing)) {
		topic := seen.Topic
		if seen.Who == other {
			switch topic {
			case "swing":
				topic = "swing-back"
			case "twist":
				topic = "twist-back"
			case "brag":
				topic = "credit-back"
			case "lean":
				topic = "burden-back"
			case "boss":
				topic = "order-back"
			case "quibble":
				topic = "answer-back"
			case "fuss":
				topic = "raise"
			}
		}
		if seen.Who == other || b.recognizes(id, seen.Who) {
			add(ShadowReading{}, topic, seen.Sequence, map[string]string{"name": b.Entities[seen.Who].Name})
		}
	}
	if len(options) == 0 {
		return aside{}
	}
	return options[seededSample(b.Seed, "aside/"+id+"/"+other, uint64(b.now))%uint64(len(options))]
}

func (b *Town) sayAside(id, other string, c aside) spatialEffect {
	if c.reading.Shows {
		b.traceShadow(id, other, c.reading)
	}
	var response ShadowReading
	reply := "limit"
	if b.Entities[other].Warm >= traitMiddle && !b.distrusts(other, id) {
		reply = "enough"
	}
	if asImpression(c.Line.Topic) == "lean" {
		if r := b.ShadowAt(other, id)[control]; r.Shows {
			reply = "rescue"
			response = r
		}
	}
	if asImpression(c.Line.Topic) == "quibble" {
		if r := b.ShadowAt(other, id)[admiration]; r.Shows {
			response = r
			reply = "answer-back"
		}
	}
	if c.Line.Topic == "disown" {
		reply = "insist"
	} else if slices.Contains(toTheirFace, c.Line.Topic) {
		if reply == "enough" {
			reply = "owned"
		} else {
			reply = "denied"
		}
	} else if c.Line.Source != 0 || c.Line.Topic == "pedestal" {
		reply = "hear-out"
	}
	if reply == "enough" && b.trusts(id, other) {
		reply = "repair"
	}
	x := Exchange{Delivery: reply, Statement: c.Line, Words: c.Words, Reply: b.answerRemark(other, id, reply, c.Line.Topic)}
	payload := EventPayload{Target: other, Dialogue: x}
	if response.Shows {
		b.traceShadow(other, id, response)
	}
	if c.reading.Shows || response.Shows {
		payload.Shadow = &ShadowEvidence{Speaker: c.reading, Listener: response}
	}
	return spatialEffect{kind: "actors_conversed", payload: payload, message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: b.Entities[id]}
}

// The manner of a reply is drawn first. Its words answer what was said, where
// the catalog has some for that: a boast isn't met with “Take a breath.”
func (b *Town) answerRemark(id, other, reply, topic string) string {
	for _, about := range []string{topic, asImpression(topic)} {
		if about != "" && len(b.worded([]string{"aside-" + reply + "-" + about})) > 0 {
			return b.remark(id, other, reply+"-"+about, nil)
		}
	}
	if len(b.worded([]string{"aside-" + reply})) == 0 {
		reply = "hear-out" // A save from before this way of answering.
	}
	return b.remark(id, other, reply, nil)
}

func asImpression(topic string) string {
	switch topic {
	case "pedestal", "dismiss":
		return "swing"
	case "disown":
		return "twist"
	case "credit":
		return "brag"
	case "burden", "blame":
		return "lean"
	case "order":
		return "boss"
	case "grumble", "faint", "bad", "ruin":
		return "quibble"
	case "scene", "mess", "ruining", "ruined":
		return "fuss"
	}
	return ""
}

func (b *Town) noticeAside(e Event) {
	x := e.Payload.Dialogue
	if e.Kind != "actors_conversed" || x.Statement.Intent != "remark" || x.Lost || x.TalkedOverBy != "" {
		return
	}
	id, other := e.ActorID, e.Payload.Target
	if x.Delivery == "repair" && b.trusts(id, other) {
		for i, key := range []string{"brag", "lean", "boss", "quibble", "swing", "fuss", "twist"} {
			if asImpression(x.Statement.Topic) == key {
				b.driftShadow(id, i, -1, e.Sequence)
				break
			}
		}
	}
	switch x.Statement.Topic {
	case "dismiss":
		b.trustLess(id, other, trustedLevel)
	case "pedestal":
		for range trustedLevel {
			b.trustMore(id, other)
		}
	case "disown":
		b.trustLess(other, id, 1)
	}
	if x.Statement.Source != 0 && x.Statement.Topic != "disown" {
		a := b.Entities[id]
		if a.Impression != nil && a.Impression.Sequence == x.Statement.Source {
			a.Impression = nil
			b.Entities[id] = a
		}
		return
	}
	topic := asImpression(x.Statement.Topic)
	if topic == "" {
		return
	}
	if b.chance("notice-remark/"+other, e.Sequence, noticeOutOf, int64(b.noticing(other))) {
		a := b.Entities[other]
		a.Impression = &impression{id, topic, e.Sequence}
		b.Entities[other] = a
		if a.Warm < traitMiddle || b.distrusts(other, id) {
			b.coolTo(other, id)
		}
	}
}

func (b *Town) asideFeelings(e Event) []reaction {
	x := e.Payload.Dialogue
	if x.Statement.Intent != "remark" || x.Lost || x.TalkedOverBy != "" {
		return nil
	}
	topic := x.Statement.Topic
	if slices.Contains([]string{"quibble", "fuss", "brag", "lean", "boss", "swing", "twist"}, topic) {
		return nil
	}
	id, other := e.ActorID, e.Payload.Target
	if topic == "pedestal" {
		return []reaction{{who: other, feeling: feelPleased, steps: 1, about: id}}
	}
	if x.Delivery == "rescue" {
		return []reaction{{who: other, feeling: feelPleased, steps: 1, about: id}, {who: id, feeling: feelPleased, steps: 1, about: other, ownLine: true}}
	}
	steps := 1
	if asImpression(topic) == "fuss" || asImpression(topic) == "quibble" && x.Delivery == "answer-back" {
		steps++
	}
	return []reaction{{who: other, feeling: feelIrritated, steps: steps, about: id}}
}
