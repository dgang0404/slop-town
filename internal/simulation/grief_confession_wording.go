// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const griefConfessionWordingVersion = 187

var griefConfessionPhraseIDs = []string{
	"sympathy-heard",
	"confession-words", "confession-heard-fragment", "confession-heard-full",
}

func (b *Town) confessionWordsLine(victim string) string {
	fallback := "I have to tell someone. It was me. " + victim + ". I never meant it to go so far."
	return b.fillPhrase("confession-words", fallback, map[string]string{"victim": victim})
}

func (b *Town) confessionHeardLine(n NotebookEntry) string {
	victim := b.Entities[n.Confessed].Name
	words := b.confessionWordsLine(victim)
	if n.Fragment {
		fallback := "“" + words + "” I couldn't tell who said it."
		return b.fillPhrase("confession-heard-fragment", fallback, map[string]string{"words": words})
	}
	subject, target := capitalize(b.theName(n.Subject)), b.theName(n.Target)
	fallback := subject + " told " + target + ", “" + words + "”"
	return b.fillPhrase("confession-heard-full", fallback, map[string]string{"subject": subject, "target": target, "words": words})
}

func (b *Town) sympathyHeardLine(e NotebookEntry) string {
	words := b.condoleWords(e.Subject, b.shortName(e.Sympathy))
	speaker, target := b.theName(e.Subject), b.theName(e.Target)
	answer := b.griefReply(e.Subject, e.Target, e.Sympathy)
	fallback := "You hear " + speaker + " tell " + target + ", “" + words + "” " + capitalize(target) + " answers, “" + answer + "”"
	return b.fillPhrase("sympathy-heard", fallback, map[string]string{
		"speaker": speaker, "target": target, "words": words, "answer": answer, "answerer": capitalize(target),
	})
}
