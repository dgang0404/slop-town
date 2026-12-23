// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
	"strings"
)

// Lies, and catching them (docs/plans/rich-talk.md, step 4; owner's answer,
// 22 December 2026: lying is in the base game, and catchable). A lie here is
// a sighting made up about someone the liar knows: "I saw Kai Tanaka drop
// their shopping." The made-up rumor that names a witness (lies.go) stays as
// it was, and both sit under the Lie act.
//   - Caught at once: a check by the listener, sharper if they notice
//     things, already distrust the liar, or have seen that person themselves
//     in the last hour. A lie about the listener themselves is always caught.
//     Caught, it costs the liar trust (as a made-up rumor does) and warmth.
//   - Believed, the listener keeps it in mind (LiesHeard, at most
//     liesHeardMost), and may find it out later: on meeting the one it was
//     about, who knows it isn't so, a check each day. Found out, it costs the
//     same, and the next time they're beside the liar they say so to their
//     face.
// The same rules hold for everyone: the player lies and is caught as anyone
// would be; townsfolk choosing to lie, and the "denying things" shadow side
// leaning them toward it, come with step 7.

// LieHeard is a made-up sighting someone was told and believed.
type LieHeard struct {
	Liar, About, Claim string
	Tick               int64
	Found              bool // Found out, and not yet said to the liar's face.
	Denied             bool `json:",omitempty"` // They said they knew nothing of About, and did.
}

const (
	LieIntent       = "lie_saw"
	lieFoundTopic   = "lie-found/"
	liesHeardMost   = 5 // Lies someone keeps in mind at once.
	liesOfferedMost = 6 // Made-up sightings offered at once, one a person.
)

var lieTarget = seededNumber{"see through a lie", 13, 18} // The number to beat, for each listener, to see through a lie at once.

var lieIDs = []string{"words-lie_claim", "words-lie_caught", "words-lie_believed", "words-lie_found", "words-lie_found_denied"}

// lieClaim is what someone could claim to have seen of a person today.
func (b *Town) lieClaim(liar, about string) string {
	key := "lie/claim/" + liar + "/" + about + "/" + strconv.FormatInt(townDay(b.now), 10)
	if b.hasWordList("lie_claim") {
		return b.fillSlots("{~lie_claim}", key)
	}
	return lieClaimsPlain[seededSample(b.Seed, key, 0)%uint64(len(lieClaimsPlain))]
}

// lieClaimsPlain are the claims for a town saved before the list came.
var lieClaimsPlain = []string{"drop their shopping", "talk to a pigeon", "fall asleep on a bench", "walk into a lamp post", "hide behind a hedge", "dance on their own", "leave a shop in a hurry", "lose their hat in the wind"}

// lieLines are made-up sightings about people the liar has noted, freshest
// first, a few at most. A prickly person never makes things up (lies.go).
func (b *Town) lieLines(entries []NotebookEntry, liar, listener string) []DialogueChoice {
	if liar == listener || b.prickly(liar) || !b.Entities[listener].aware() {
		return nil
	}
	group := b.phrase("talk-ask-about-group", "About someone…")
	var out []DialogueChoice
	had := map[string]bool{liar: true}
	for i := len(entries) - 1; i >= 0 && len(out) < liesOfferedMost; i-- {
		about := b.noteAbout(entries[i])
		if had[about] || b.Entities[about].Kind != Actor || b.Entities[about].Name == "" {
			continue
		}
		had[about] = true
		words := "I saw " + b.Entities[about].Name + " " + b.lieClaim(liar, about) + "."
		if about == listener {
			words = "I saw you " + strings.ReplaceAll(b.lieClaim(liar, about), "their", "your") + "."
		}
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: about, Intent: LieIntent, Tone: "plain"}, Words: words, Group: group, About: about})
	}
	return out
}

// seesThrough is the listener's check against a lie told them now.
func (b *Town) seesThrough(listener, liar, about string) bool {
	if about == listener {
		return true // They know what they did.
	}
	mods := []int{b.eye(listener), -modifier(b.charmNow(b.Entities[liar]))}
	if b.distrusts(listener, liar) {
		mods = append(mods, 3)
	}
	for _, e := range b.Notebooks[listener] {
		if e.Reported == 0 && e.Subject == about && e.Tick >= b.now-60 {
			mods = append(mods, 3) // They saw that person themselves, just now.
			break
		}
	}
	return b.check("lie/see/"+listener+"/"+liar+"/"+about, uint64(b.now), b.numberOf(listener, lieTarget), mods...)
}

// lieReply is the listener's answer to a lie, caught or believed.
func (b *Town) lieReply(listener string, caught bool) string {
	list, said := "lie_believed", "Really? Fancy that."
	if caught {
		list, said = "lie_caught", "That's not true, and you know it."
	}
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", "lie/reply/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	return said
}

// noteLie is a lie told: caught, it costs the liar; believed, it's kept. A
// denial ("I don't know much about Kai Tanaka.", knowing) is kept by the one
// who asked, believed.
func (b *Town) noteLie(event Event) {
	x := event.Payload.Dialogue
	if event.Kind != "actors_conversed" {
		return
	}
	b.catchDenial(event)
	if x.Statement.Intent == AskAboutIntent && x.Delivery == "denied" {
		b.keepLie(event.ActorID, LieHeard{Liar: event.Payload.Target, About: x.Statement.Topic, Tick: event.Tick, Denied: true})
		return
	}
	if x.Statement.Intent != LieIntent {
		return
	}
	liar, listener, about := event.ActorID, event.Payload.Target, x.Statement.Topic
	if x.Delivery == "caught" {
		b.trustLess(listener, liar, b.lieCost(listener, ""))
		b.coolTo(listener, liar)
		return
	}
	claim := strings.TrimSuffix(x.Words, ".")
	if i := strings.Index(claim, " saw "); i >= 0 {
		claim = claim[i+len(" saw "):]
	}
	b.keepLie(listener, LieHeard{Liar: liar, About: about, Claim: claim, Tick: event.Tick})
}

func (b *Town) keepLie(id string, l LieHeard) {
	e := b.Entities[id]
	e.LiesHeard = append(e.LiesHeard, l)
	if len(e.LiesHeard) > liesHeardMost {
		e.LiesHeard = e.LiesHeard[len(e.LiesHeard)-liesHeardMost:]
	}
	b.Entities[id] = e
}

// catchDenial is someone who was told "I don't know" hearing the one who
// said it tell what they know of that person after all, told it or within
// earshot: found out.
func (b *Town) catchDenial(event Event) {
	x := event.Payload.Dialogue
	teller, source := event.ActorID, x.SpeakerSource
	if source == 0 {
		teller, source = event.Payload.Target, x.ReplySource
	}
	if source == 0 {
		return
	}
	fact, ok := b.entryAt(teller, source)
	if !ok {
		return
	}
	about := b.noteAbout(fact)
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		for i, l := range e.LiesHeard {
			if !l.Denied || l.Found || l.Liar != teller || l.About != about || l.Tick >= event.Tick {
				continue
			}
			told := id == event.ActorID || id == event.Payload.Target
			if !told && !(e.aware() && b.withinEarshot(id, b.Entities[teller].Placement.Cell, conversationReach)) {
				continue
			}
			e.LiesHeard[i].Found = true
			b.Entities[id] = e
			b.trustLess(id, teller, b.lieCost(id, ""))
			b.coolTo(id, teller)
			e = b.Entities[id]
		}
	}
}

// lieFoundTurn is a townsperson finding out a lie they believed, on meeting
// the one it was about, or saying so to the liar, beside them.
func (b *Town) lieFoundTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.isTownsfolk(id) || len(b.Entities[id].LiesHeard) == 0 {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || b.residentBusy(id, tick) {
		return planned
	}
	for i, l := range e.LiesHeard {
		about, liar := b.Entities[l.About], b.Entities[l.Liar]
		switch {
		case !l.Found && !l.Denied && l.Tick < tick && about.aware() && inReach(e.Placement.Cell, about.Placement.Cell) &&
			b.check("lie/found/"+id+"/"+l.Liar+"/"+l.About, uint64(townDay(tick)), b.numberOf(id, lieTarget), b.eye(id), 4):
			e.LiesHeard[i].Found = true // The one it was about knows it isn't so.
			b.Entities[id] = e
			b.trustLess(id, l.Liar, b.lieCost(id, ""))
			b.coolTo(id, l.Liar)
			return planned
		case l.Found && liar.aware() && inReach(e.Placement.Cell, liar.Placement.Cell) && liar.HeldUntil == 0:
			e = b.Entities[id]
			e.LiesHeard = append(e.LiesHeard[:i:i], e.LiesHeard[i+1:]...)
			b.Entities[id] = e
			said, list := "You told me you saw {name} {claim}. That wasn't true.", "lie_found"
			if l.Denied {
				said, list = "You told me you didn't know anything about {name}. You did.", "lie_found_denied"
			}
			if b.hasWordList(list) {
				said = b.fillSlots("{~"+list+"}", "lie/found/words/"+id+"/"+strconv.FormatInt(tick, 10))
			}
			name := about.Name
			if l.About == l.Liar {
				name = "yourself"
			}
			said = strings.NewReplacer("{name}", name, "{claim}", strings.TrimPrefix(l.Claim, about.Name+" ")).Replace(said)
			return b.socialEffect(id, l.Liar, Exchange{Statement: SpeechLine{Intent: "personal", Topic: lieFoundTopic + l.About, Tone: "plain"}, Words: said})
		}
	}
	return planned
}

func validLiesHeard(b *Town, id string, list []LieHeard) error {
	if len(list) > liesHeardMost {
		return fmt.Errorf("too many lies kept by %q", id)
	}
	for _, l := range list {
		if b.Entities[l.Liar].Kind != Actor || b.Entities[l.About].Kind != Actor || l.Liar == id || l.Claim == "" && !l.Denied || l.Tick < 0 {
			return fmt.Errorf("invalid lie kept by %q", id)
		}
	}
	return nil
}
