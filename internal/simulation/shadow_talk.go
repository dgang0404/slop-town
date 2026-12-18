// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

var asideIDs = []string{"credit", "blame", "burden", "order", "rescue", "brag", "lean", "boss", "credit-back", "burden-back", "order-back", "grumble", "faint", "scene", "enough", "limit", "answer-back", "hear-out", "quibble", "fuss", "raise", "mess", "bad", "ruin", "ruining", "ruined"}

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
	if seen := a.Impression; seen != nil && !b.keepsToThemselves(id, other) && b.knowsForTalk(id, other) && b.chance("retell/"+id+"/"+other, uint64(b.now), noticeOutOf, int64(b.noticing(id)+a.Outgoing)) {
		topic := seen.Topic
		if seen.Who == other {
			switch topic {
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
	reply := "limit"
	if b.Entities[other].Warm >= traitMiddle && !b.distrusts(other, id) {
		reply = "enough"
	}
	if asImpression(c.Line.Topic) == "lean" {
		if r := b.ShadowAt(other, id)[control]; r.Shows {
			reply = "rescue"
			b.traceShadow(other, id, r)
		}
	}
	if c.Line.Source != 0 {
		reply = "hear-out"
	}
	x := Exchange{Statement: c.Line, Words: c.Words, Reply: b.remark(other, id, reply, nil)}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x}, message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: b.Entities[id]}
}

func asImpression(topic string) string {
	switch topic {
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
	if x.Statement.Source != 0 {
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
	if slices.Contains([]string{"quibble", "fuss", "brag", "lean", "boss"}, topic) {
		return nil
	}
	id, other := e.ActorID, e.Payload.Target
	if asImpression(topic) == "lean" && b.ShadowAt(other, id)[control].Shows {
		return []reaction{{who: other, feeling: feelPleased, steps: 1, about: id}, {who: id, feeling: feelPleased, steps: 1, about: other, ownLine: true}}
	}
	steps := 1
	if asImpression(topic) == "fuss" || asImpression(topic) == "quibble" && b.ShadowAt(other, id)[admiration].Shows {
		steps++
	}
	return []reaction{{who: other, feeling: feelIrritated, steps: steps, about: id}}
}
