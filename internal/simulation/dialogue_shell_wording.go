// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var dialogueShellPhraseIDs = []string{
	"dialogue-say", "dialogue-say-reply", "dialogue-tell-reply",
	"dialogue-table-ask-silent", "dialogue-table-ask-reply", "dialogue-ask-chime",
	"dialogue-quiet-ask", "dialogue-draw-in", "dialogue-hear-out",
	"dialogue-cut-in-lost", "dialogue-table-talked-over",
}

func (b *Town) sayLineMessage(words string) string {
	return b.fillPhrase("dialogue-say", "You say, “"+words+"”", map[string]string{"words": words})
}

func (b *Town) sayReplyMessage(name, words, reply string) string {
	fallback := "You say, “" + words + "”\nThe " + name + " replies, “" + reply + "”"
	return b.fillPhrase("dialogue-say-reply", fallback, map[string]string{"name": name, "words": words, "reply": reply})
}

func (b *Town) tellReplyMessage(name, words, reply string) string {
	fallback := "You tell the " + name + ", “" + words + "”\nThe " + name + " replies, “" + reply + "”"
	return b.fillPhrase("dialogue-tell-reply", fallback, map[string]string{"name": name, "words": words, "reply": reply})
}

func (b *Town) tableAskSilentMessage(words string) string {
	return b.fillPhrase("dialogue-table-ask-silent", "You ask the table, “"+words+"”\nNobody at the table answers.", map[string]string{"words": words})
}

func (b *Town) tableAskReplyMessage(name, words, reply string) string {
	fallback := "You ask the table, “" + words + "”\nThe " + name + " replies, “" + reply + "”"
	return b.fillPhrase("dialogue-table-ask-reply", fallback, map[string]string{"name": name, "words": words, "reply": reply})
}

// askChimeMessage tells of someone else answering first, with the names as
// the asker knows them: "the porter", or a known person's own name.
func (b *Town) askChimeMessage(asker, askedID, nameID, words, reply string) string {
	asked, name := b.theWho(b.nameSeenBy(asker, askedID)), b.theWhoCap(b.nameSeenBy(asker, nameID))
	fallback := "You ask " + asked + ", “" + words + "” " + name + " answers first, “" + reply + "”"
	return b.fillPhrase("dialogue-ask-chime", fallback, map[string]string{"asked": asked, "name": name, "words": words, "reply": reply})
}

func (b *Town) quietAskMessage(name, words, reply string) string {
	fallback := "You quietly ask the " + name + ", “" + words + "”\nThe " + name + " answers quietly, “" + reply + "”"
	return b.fillPhrase("dialogue-quiet-ask", fallback, map[string]string{"name": name, "words": words, "reply": reply})
}

func (b *Town) drawInMessage(name, address, reply string) string {
	fallback := "You turn to the " + name + ". “" + address + "”\nThe " + name + " replies, “" + reply + "”"
	return b.fillPhrase("dialogue-draw-in", fallback, map[string]string{"name": name, "address": address, "reply": reply})
}

func (b *Town) hearOutMessage(name, words, reply string) string {
	fallback := "You turn to the " + name + ". “" + words + "”\nThe " + name + " tells you about it, then says, “" + reply + "”"
	return b.fillPhrase("dialogue-hear-out", fallback, map[string]string{"name": name, "words": words, "reply": reply})
}

func (b *Town) cutInLostMessage(name, words string) string {
	fallback := "You try to cut in, “" + words + "”\nThe " + name + " talks over you, and nobody hears it."
	return b.fillPhrase("dialogue-cut-in-lost", fallback, map[string]string{"name": name, "words": words})
}

func (b *Town) tableTalkedOverMessage(name, words string) string {
	fallback := "You ask the table, “" + words + "”\nThe " + name + " talks over you, and nobody hears your question."
	return b.fillPhrase("dialogue-table-talked-over", fallback, map[string]string{"name": name, "words": words})
}
