// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Speech mods (owner, 27 December 2026, by the question tool): a pack whose
// lines are some people's way of talking and not everybody's. Each townsperson
// talks in one of those the town has, drawn by the seed and not by their
// nature, so a town with several has a mix. A few use two. Someone says their
// own mod's line, and the town's where it has none, so two mods never fight
// over a line. The player picks theirs, or leaves it to the seed.
type SpeechMod struct {
	Pack  string
	Name  string            // As the new-game screen offers it.
	Lines map[string]string // Catalog lines by id, as they say them.
}

const (
	// PlainSpeech is the player's pick to talk as the base game does.
	PlainSpeech = "plain"
	// twoWaysIn: one person in this many talks in two.
	twoWaysIn         = 50
	longestSpeechName = 40
)

func validSpeech(m SpeechMod) error {
	if strings.TrimSpace(m.Name) != m.Name || m.Name == "" || len(m.Name) > longestSpeechName || strings.ContainsAny(m.Name, "{}\n") {
		return fmt.Errorf("speech: a way of talking needs a short name")
	}
	if len(m.Lines) == 0 {
		return fmt.Errorf("speech: %q has no voice lines to talk in", m.Name)
	}
	for _, id := range slices.Sorted(maps.Keys(m.Lines)) {
		if m.Lines[id] == "" {
			return fmt.Errorf("speech: %q is empty; leave it out, and the town's own line is said", id)
		}
	}
	return validVoice(m.Lines)
}

// pickSpeech keeps the player's pick.
func (b *Town) pickSpeech(pick string) error {
	if pick != "" && pick != PlainSpeech && (b.Content == nil || !slices.ContainsFunc(b.Content.Speech, func(m SpeechMod) bool { return m.Pack == pick })) {
		return fmt.Errorf("no way of talking called %q in this town's packs", pick)
	}
	b.PlayerSpeech = pick
	return nil
}

// speechOf is the ways someone talks: none in a town without speech mods.
func (b *Town) speechOf(id string) []SpeechMod {
	if id == "" || b.Content == nil || len(b.Content.Speech) == 0 {
		return nil
	}
	mods := b.Content.Speech
	id = b.selfOf(id) // carry_on.go
	if id == b.playerID() && b.PlayerSpeech != "" {
		for _, m := range mods {
			if m.Pack == b.PlayerSpeech {
				return []SpeechMod{m}
			}
		}
		return nil
	}
	n := uint64(len(mods))
	first := seededSample(b.Seed, "speech/"+id, 0) % n
	out := []SpeechMod{mods[first]}
	if n > 1 && seededSample(b.Seed, "speech-two/"+id, 0)%twoWaysIn == 0 {
		other := (first + 1 + seededSample(b.Seed, "speech-other/"+id, 0)%(n-1)) % n
		out = append(out, mods[other])
	}
	return out
}

// speechLine is a line as someone says it, and the pack it came from. One who
// talks in two says a line that both have the same way each time.
func (b *Town) speechLine(id, person string) (string, string) {
	var says []SpeechMod
	for _, m := range b.speechOf(person) {
		if m.Lines[id] != "" {
			says = append(says, m)
		}
	}
	if len(says) == 0 {
		return "", ""
	}
	m := says[seededSample(b.Seed, "speech-line/"+person+"/"+id, 0)%uint64(len(says))]
	return m.Lines[id], m.Pack
}

// talking works something out while someone is the one speaking, for the many
// lines that don't say whose they are.
func talking[T any](b *Town, id string, say func() T) T {
	was := b.talker
	b.talker = id
	defer func() { b.talker = was }()
	return say()
}
