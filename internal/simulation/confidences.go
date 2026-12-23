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
}

const (
	SecretIntent = "confide_secret"
	secretFond   = "fond"
	secretRow    = "row"
	secretsMost  = 5 // Secrets someone keeps at once.
	fondLevel    = 8 // Affection from which someone is fond enough to have it as a secret.
)

var secretIDs = []string{"words-secret_fond", "words-secret_row", "words-secret_kept"}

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
	e.Secrets = append(e.Secrets, s)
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

func validSecrets(b *Town, id string, list []Secret) error {
	if len(list) > secretsMost {
		return fmt.Errorf("too many secrets kept by %q", id)
	}
	for _, s := range list {
		if b.Entities[s.From].Kind != Actor || b.Entities[s.About].Kind != Actor || s.From == id || s.Kind != secretFond && s.Kind != secretRow || s.Tick < 0 {
			return fmt.Errorf("invalid secret kept by %q", id)
		}
	}
	return nil
}
