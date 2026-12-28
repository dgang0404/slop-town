// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Finding out, in a private evening (owner, 27 December 2026). A trans
// person's body can tell someone what they hadn't been told (telling.go).
// Then they know, the same as if they'd been told, and it stays between the
// two. Whoever finds out is easy about it or keen, never put out: a
// townsperson by their nature, and the player by what they choose to say, if
// they say anything. The words are a pack's.

const (
	closeFoundEasy = "found-easy"
	closeFoundKeen = "found-keen"
)

// findsOut reports whether seeing them undressed tells id something about
// other that they didn't know.
func (b *Town) findsOut(id, other string) bool {
	switch b.Entities[other].Identity {
	case "trans woman", "trans man":
		return b.hasThisToTell(other) && !b.alreadyKnows(other, id)
	}
	return false // No body tells who else somebody is.
}

// closeFoundTold is that moment, told to the player.
func (b *Town) closeFoundTold(speaker, listener string) string {
	s := b.closeOf(speaker, listener)
	you, them := b.closeYouThem(speaker, listener)
	if s == nil || s.Step != 1 {
		return ""
	}
	list := ""
	switch {
	case b.findsOut(you, them):
		list = "cl_found_you"
	case b.findsOut(them, you):
		list = "cl_found_them_easy"
		e := b.Entities[them]
		if b.chance("close/found/"+them+"/"+you, uint64(s.Tick), 2*maxDrawn, int64(e.DrawnTo[you]+e.Curious)) {
			list = "cl_found_them_keen"
		}
	}
	if list == "" || !b.hasWordList(list) {
		return ""
	}
	return b.closeWords(speaker, listener, b.pickWord(list, b.closeTalkKey(s, speaker, "found")))
}

// closeFindOut keeps it, for both of them, once their clothes are off.
func (b *Town) closeFindOut(a, z string) {
	for _, p := range [][2]string{{a, z}, {z, a}} {
		if id, other := p[0], p[1]; b.findsOut(id, other) {
			b.changeBond(other, id, func(r *Bond) { r.ToldSelf, r.ToldHeard, r.FoundOut = max(b.now, 1), true, max(b.now, 1) })
		}
	}
}

// closeFoundLines are what someone may say about it, once, in that evening.
func (b *Town) closeFoundLines(speaker, listener string) []DialogueChoice {
	s := b.closeOf(speaker, listener)
	if found := b.Entities[listener].Bonds[speaker].FoundOut; s == nil || found == 0 || found < s.Tick || s.closeSaid(speaker, closeFoundEasy) || s.closeSaid(speaker, closeFoundKeen) {
		return nil
	}
	var out []DialogueChoice
	for _, how := range []struct{ topic, list string }{{closeFoundEasy, "cl_found_easy"}, {closeFoundKeen, "cl_found_keen"}} {
		if b.hasWordList(how.list) {
			out = append(out, DialogueChoice{Line: SpeechLine{Topic: how.topic, Intent: closeIntent, Tone: "plain"}, Words: b.closeSpeechWords(speaker, listener, b.pickWord(how.list, b.closeTalkKey(s, speaker, how.topic)))})
		}
	}
	return out
}

// closeCheckReply is an answer to a check-in that isn't a stop: in the
// colours, if they agreed on those (agreed_play.go), and otherwise plainly,
// how they like it.
func (b *Town) closeCheckReply(id, asker string) string {
	const plain = "Yes. Keep going."
	if b.safeWord(id, asker) != "" {
		return b.closeCheckLine("close-check-ok", id, asker, plain)
	}
	if s := b.closeOf(id, asker); s != nil && s.Full && b.Content != nil {
		if line := fmt.Sprintf("close-check-ok-%s-%d", b.closePaceOf(id), s.Step+1); b.Content.Lines[line] != "" {
			return b.closeSpeechWords(id, asker, b.closeLine(line, plain))
		}
	}
	return b.closeStepLine("close-check-ok", id, asker, plain)
}
