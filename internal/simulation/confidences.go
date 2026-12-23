// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Secrets (docs/plans/rich-talk.md, step 4; owner's answer, 22 December
// 2026: secrets can be passed on, at a cost). A secret is something true
// about the one who tells it, confided with nobody else in earshot: that
// they're fond of someone (not a partner or family), or that they've fallen
// out with someone and it still rankles. Whoever hears it keeps it (Secrets,
// at most secretsMost). The player confides through the Confide act; a
// townsperson confides, now and then, in someone they trust, at a quiet
// moment beside them, readier if outgoing.

// Secret is something confided, kept by whoever heard it.
type Secret struct {
	From  string // Whose secret it is.
	Kind  string // secretFond or secretRow.
	About string // Who it's about.
	Tick  int64
	By    string `json:",omitempty"` // Who passed it on to them, if not its owner.
	Kept  bool   `json:",omitempty"` // Told it first-hand, they promised to keep it, and its owner has come to trust them for keeping it.
}

const (
	SecretIntent = "confide_secret"
	secretFond   = "fond"
	secretRow    = "row"
	secretsMost  = 5 // Secrets someone keeps at once.
	fondLevel    = 8 // Affection from which someone is fond enough to have it as a secret.
)

var secretIDs = []string{"words-secret_fond", "words-secret_row", "words-secret_kept", "words-secret_told_fond", "words-secret_told_row", "words-secret_heard", "words-secret_slip_fond", "words-secret_slip_row"}

const (
	TellSecretIntent = "tell_secret"
	letSlipIntent    = "let_slip"
	secretTellOutOf  = 48 // A day's chance to tell on a secret is the teller's outgoing level in this many.
	secretPromised   = 1  // What breaking the promise to keep a secret adds to its betrayal's cost.
)

// secretsOf are the secrets someone has to confide to this listener: about
// anyone but the listener, fondness first.
func (b *Town) secretsOf(id, listener string) []Secret {
	e := b.Entities[id]
	var out []Secret
	for _, other := range b.sortedActors() {
		if other == id || other == listener || e.Partner == other || b.isFamily(id, other) || b.related(id, other) {
			continue
		}
		if e.Affection[other] >= fondLevel {
			out = append(out, Secret{From: id, Kind: secretFond, About: other})
		}
	}
	for _, other := range slices.Sorted(func(yield func(string) bool) {
		for k := range e.Rows {
			if !yield(k) {
				return
			}
		}
	}) {
		if other != listener && b.Entities[other].Kind == Actor {
			out = append(out, Secret{From: id, Kind: secretRow, About: other})
		}
	}
	return out
}

// secretWords are the words of confiding a secret.
func (b *Town) secretWords(s Secret, key string) string {
	said := map[string]string{secretFond: "Between us, I'm fond of {name}.", secretRow: "Between us, I've fallen out with {name}, and it still rankles."}[s.Kind]
	if list := "secret_" + s.Kind; b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", key)
	}
	return strings.ReplaceAll(said, "{name}", b.Entities[s.About].Name)
}

// confideLines are the secrets someone could confide, out of anyone else's
// earshot, to someone they know.
func (b *Town) confideLines(speaker, listener string) []DialogueChoice {
	if speaker == listener || !b.Entities[listener].aware() || !b.knowsForTalk(speaker, listener) || !b.outOfEarshot(speaker, listener) {
		return nil
	}
	var out []DialogueChoice
	for _, s := range b.secretsOf(speaker, listener) {
		if b.holdsSecret(listener, s) {
			continue // Already told.
		}
		key := "secret/words/" + speaker + "/" + s.About + "/" + strconv.FormatInt(townDay(b.now), 10)
		out = append(out, DialogueChoice{Line: SpeechLine{Intent: SecretIntent, Topic: s.Kind + "/" + s.About, Tone: "low"}, Words: b.secretWords(s, key), About: s.About})
	}
	return out
}

func (b *Town) holdsSecret(id string, s Secret) bool {
	return slices.ContainsFunc(b.Entities[id].Secrets, func(h Secret) bool { return h.From == s.From && h.Kind == s.Kind && h.About == s.About })
}

// secretOfLine is the secret a confiding line tells.
func secretOfLine(from string, line SpeechLine) (Secret, bool) {
	kind, about, ok := strings.Cut(line.Topic, "/")
	if !ok || kind != secretFond && kind != secretRow || about == "" {
		return Secret{}, false
	}
	return Secret{From: from, Kind: kind, About: about}, true
}

// secretKeptReply is the listener's answer to a confidence.
func (b *Town) secretKeptReply(listener string) string {
	said := "I won't tell a soul."
	if b.hasWordList("secret_kept") {
		said = b.fillSlots("{~secret_kept}", "secret/kept/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	return said
}

// keepSecret is a confidence heard: whoever heard it keeps it.
func (b *Town) keepSecret(event Event) {
	x := event.Payload.Dialogue
	if event.Kind != "actors_conversed" || x.Statement.Intent != SecretIntent {
		return
	}
	s, ok := secretOfLine(event.ActorID, x.Statement)
	if !ok {
		return
	}
	s.Tick = event.Tick
	b.holdSecret(event.Payload.Target, s)
}

func (b *Town) holdSecret(id string, s Secret) {
	if b.holdsSecret(id, s) || s.From == id {
		return
	}
	e := b.Entities[id]
	e.Secrets = append(slices.Clone(e.Secrets), s)
	if len(e.Secrets) > secretsMost {
		e.Secrets = e.Secrets[len(e.Secrets)-secretsMost:]
	}
	b.Entities[id] = e
}

// confideTurnSecret is a townsperson confiding in someone they trust, beside
// them with nobody else in earshot: once a day at most, readier if outgoing.
func (b *Town) confideTurnSecret(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.isTownsfolk(id) {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(id, tick) || b.onShift(id) {
		return planned
	}
	for _, other := range b.sortedActors() {
		if other == id || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || e.Trust[other] < trustedLevel+2 ||
			b.Entities[other].HeldUntil > 0 || !b.chance("secret/confide/"+id+"/"+other, uint64(townDay(tick)), noticeOutOf, int64(max(e.Outgoing/2, 1))) {
			continue
		}
		lines := b.confideLines(id, other)
		if len(lines) == 0 {
			continue
		}
		x := Exchange{Statement: lines[0].Line, Words: lines[0].Words}
		if other != b.playerID() {
			x.Reply = b.secretKeptReply(other)
		}
		return b.socialEffect(id, other, x)
	}
	return planned
}

// Telling on a secret (owner's answer: anyone can, at a cost). Whoever holds
// a secret can pass it on under Tell… › A secret…: "Kai Tanaka told me,
// between us, that they're fond of Ana Shah." The one told keeps it too, and
// remembers who told them. Its owner finds out who told on them in one of
// two ways: by catching it being retold (hearsBreach, secrets.go), or when
// it comes back round, someone who heard it second-hand letting it slip to
// them: "Lina Brown told me you're fond of Ana Shah." Found out, it's a
// falling-out: trust drops hard (more for someone who values privacy), they
// cool, it's kept as a memory of a quarrel, and a row to make up (loops.go).
// Townsfolk tell on secrets as gossips do: readier if outgoing, never if they
// value privacy.

func secretTopic(s Secret) string { return s.From + "|" + s.Kind + "|" + s.About }

func secretOfTopic(topic string) (Secret, bool) {
	parts := strings.Split(topic, "|")
	if len(parts) != 3 || parts[1] != secretFond && parts[1] != secretRow {
		return Secret{}, false
	}
	return Secret{From: parts[0], Kind: parts[1], About: parts[2]}, true
}

// toldOnWords are the words of passing a secret on, or letting it slip to
// its owner.
func (b *Town) toldOnWords(s Secret, teller, list, key string) string {
	fallback := map[string]map[string]string{
		"secret_told": {secretFond: "{from} told me, between us, that they're fond of {name}.", secretRow: "{from} told me, between us, that they've fallen out with {name}."},
		"secret_slip": {secretFond: "{by} told me you're fond of {name}.", secretRow: "{by} told me you've fallen out with {name}."},
	}[list][s.Kind]
	said := fallback
	if full := list + "_" + s.Kind; b.hasWordList(full) {
		said = b.fillSlots("{~"+full+"}", key)
	}
	by := s.By
	if by == "" {
		by = teller
	}
	return strings.NewReplacer("{from}", b.Entities[s.From].Name, "{name}", b.Entities[s.About].Name, "{by}", b.Entities[by].Name).Replace(said)
}

// tellSecretLines are the secrets someone holds that they could pass on to
// this listener: anyone but the secret's owner.
func (b *Town) tellSecretLines(speaker, listener string) []DialogueChoice {
	if speaker == listener || !b.Entities[listener].aware() {
		return nil
	}
	group := b.phrase("talk-tell-secret-group", "A secret…")
	var out []DialogueChoice
	for _, s := range b.Entities[speaker].Secrets {
		if s.From == listener || b.holdsSecret(listener, s) {
			continue
		}
		key := "secret/told/" + speaker + "/" + listener + "/" + strconv.FormatInt(townDay(b.now), 10)
		out = append(out, DialogueChoice{Line: SpeechLine{Intent: TellSecretIntent, Topic: secretTopic(s), Tone: "low"}, Words: b.toldOnWords(s, speaker, "secret_told", key), Group: group, About: s.About})
	}
	return out
}

// secretHeardReply is the listener's answer to a secret passed on.
func (b *Town) secretHeardReply(listener string) string {
	said := "Did they now?"
	if b.hasWordList("secret_heard") {
		said = b.fillSlots("{~secret_heard}", "secret/heard/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	return said
}

// noteToldOn is a secret passed on, or let slip to its owner: the one told
// keeps it, and its owner, catching it retold or told it back, finds out.
func (b *Town) noteToldOn(event Event) {
	x := event.Payload.Dialogue
	if event.Kind != "actors_conversed" {
		return
	}
	s, ok := secretOfTopic(x.Statement.Topic)
	if !ok {
		return
	}
	teller, listener := event.ActorID, event.Payload.Target
	switch x.Statement.Intent {
	case TellSecretIntent:
		s.Tick, s.By = event.Tick, teller
		b.holdSecret(listener, s)
		if s.From != listener && b.hearsBreach(s.From, event) {
			b.betrayed(s.From, teller, s, event)
		}
	case letSlipIntent:
		if by := b.secretBy(teller, s); by != "" && listener == s.From {
			b.betrayed(s.From, by, s, event)
		}
	}
}

func (b *Town) secretBy(id string, s Secret) string {
	for _, h := range b.Entities[id].Secrets {
		if h.From == s.From && h.Kind == s.Kind && h.About == s.About {
			return h.By
		}
	}
	return ""
}

// betrayed is someone finding out who told on their secret.
func (b *Town) betrayed(owner, teller string, s Secret, event Event) {
	if owner == teller || b.Entities[owner].Kind != Actor || b.Entities[teller].Kind != Actor {
		return
	}
	cost := lieCost + 1
	if b.holdsSecret(teller, s) && b.secretBy(teller, s) == "" {
		cost += secretPromised // Told it first-hand, they'd promised to keep it.
	}
	if b.holds(owner, valuePrivacy) {
		cost++
	}
	b.trustLess(owner, teller, cost)
	b.coolTo(owner, teller)
	b.react(reaction{who: owner, about: teller, feeling: feelIrritated, steps: b.rangeFor("betrayed/"+owner, 2, maxFeeling), kind: memoryQuarel})
	e := b.Entities[owner]
	e.Rows = setDay(e.Rows, teller, townDay(event.Tick))
	b.Entities[owner] = e
}

// gossipTurn is a townsperson with a secret: letting it slip to its owner,
// if they heard it second-hand and are beside them; or telling on it to
// someone else beside them. Once a day each at most, readier if outgoing,
// never if they value privacy.
func (b *Town) gossipTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.isTownsfolk(id) || len(b.Entities[id].Secrets) == 0 || b.holds(id, valuePrivacy) {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(id, tick) || b.onShift(id) {
		return planned
	}
	day := uint64(townDay(tick))
	for _, other := range b.sortedActors() {
		if other == id || !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || !b.Entities[other].aware() || b.Entities[other].HeldUntil > 0 {
			continue
		}
		for _, s := range e.Secrets {
			key := "secret/gossip/" + id + "/" + other + "/" + strconv.FormatUint(day, 10)
			switch {
			case other == s.From && s.By != "" && s.By != other:
				if !b.chance("secret/slip/"+id+"/"+other, day, secretTellOutOf, int64(max(e.Outgoing, 1))) {
					continue
				}
				x := Exchange{Statement: SpeechLine{Intent: letSlipIntent, Topic: secretTopic(s), Tone: "plain"}, Words: b.toldOnWords(s, id, "secret_slip", key)}
				return b.socialEffect(id, other, x)
			case other != s.From && !b.holdsSecret(other, s) && b.knowsForTalk(id, other):
				if !b.chance("secret/tell/"+id+"/"+other, day, secretTellOutOf, int64(max(e.Outgoing, 1))) {
					continue
				}
				x := Exchange{Statement: SpeechLine{Intent: TellSecretIntent, Topic: secretTopic(s), Tone: "low"}, Words: b.toldOnWords(s, id, "secret_told", key)}
				if other != b.playerID() {
					x.Reply = b.secretHeardReply(other)
				}
				return b.socialEffect(id, other, x)
			}
		}
	}
	return planned
}

// The promise to keep a secret (step 3; owner's answer: promises the game
// can check). Whoever is confided in answers with a promise ("I won't tell a
// soul."). Broken, told on and found out, the betrayal costs a step more.
// Kept, its owner comes to trust them for it, once: after a seeded few days
// with nothing come back to them, a townsperson whose secret it is, beside
// the one they told, trusts them more.

var secretKeptDays = seededNumber{"secret kept days", 3, 7} // Town days before someone feels a secret has been kept.

// secretKeptTurn is a townsperson beside someone who has kept their secret
// long enough: they trust them more, once. It takes no turn.
func (b *Town) secretKeptTurn(id string, tick int64) {
	e := b.Entities[id]
	if !b.isTownsfolk(id) || !e.aware() {
		return
	}
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other == id || !inReach(e.Placement.Cell, o.Placement.Cell) {
			continue
		}
		for i, s := range o.Secrets {
			if s.From != id || s.By != "" || s.Kept || townDay(tick)-townDay(s.Tick) < int64(b.numberOf(id, secretKeptDays)) {
				continue
			}
			if _, row := e.Rows[other]; row {
				continue // Fallen out with them since, perhaps over this.
			}
			o.Secrets = slices.Clone(o.Secrets)
			o.Secrets[i].Kept = true
			b.Entities[other] = o
			b.trustMore(id, other)
			return
		}
	}
}

func validSecrets(b *Town, id string, list []Secret) error {
	if len(list) > secretsMost {
		return fmt.Errorf("too many secrets kept by %q", id)
	}
	for _, s := range list {
		if b.Entities[s.From].Kind != Actor || b.Entities[s.About].Kind != Actor || s.From == id || s.Kind != secretFond && s.Kind != secretRow || s.Tick < 0 ||
			s.By != "" && (b.Entities[s.By].Kind != Actor || s.By == id) {
			return fmt.Errorf("invalid secret kept by %q", id)
		}
	}
	return nil
}
