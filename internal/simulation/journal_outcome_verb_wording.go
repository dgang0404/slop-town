// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

type journalOutcomeVerb struct {
	present string
	past    string
}

var journalOutcomeVerbList = []journalOutcomeVerb{
	{"introduce yourself", "introduced myself"},
	{"discreetly take", "discreetly took"},
	{"walk", "walked"},
	{"move", "moved"},
	{"open", "opened"},
	{"close", "closed"},
	{"take", "took"},
	{"put", "put"},
	{"drop", "dropped"},
	{"crouch", "crouched"},
	{"go", "went"},
	{"head", "headed"},
	{"step", "stepped"},
	{"make", "made"},
	{"arrive", "arrived"},
	{"stand", "stood"},
	{"knock", "knocked"},
	{"find", "found"},
	{"water", "watered"},
	{"harvest", "harvested"},
	{"get no answer", "got no answer"},
	{"post", "posted"},
	{"read", "read"},
	{"feel", "felt"},
	{"wait", "waited"},
	{"are", "was"},
	{"see", "saw"},
	{"carry", "carried"},
}

var journalOutcomeVerbPhraseIDs []string

func init() {
	for _, verb := range journalOutcomeVerbList {
		journalOutcomeVerbPhraseIDs = append(journalOutcomeVerbPhraseIDs, journalOutcomeVerbPhraseID(verb.present))
	}
	journalOutcomeVerbPhraseIDs = append(journalOutcomeVerbPhraseIDs, "journal-outcome-verb-make-task")
}

func journalOutcomeVerbPhraseID(present string) string {
	return "journal-outcome-verb-" + strings.ReplaceAll(present, " ", "-")
}

func journalRememberedVerb(b *Town, sentence string) (string, bool) {
	for _, d := range b.workplaceTasks() { // Each task's own verb at the workplace (work.go).
		m := b.Tasks[d.Action]
		if tail, ok := strings.CutPrefix(sentence, "You "+m.Verb+" "); ok && m.Verb != "" {
			return b.fillPhrase("journal-outcome-verb-make-task", "I "+m.Done+" "+tail, map[string]string{"done": m.Done, "tail": " " + tail}), true
		}
	}
	for _, sat := range [][2]string{{"You sit down ", "I sat down "}, {"You pull out a chair and sit down ", "I pulled out a chair and sat down "}} {
		if tail, ok := strings.CutPrefix(sentence, sat[0]); ok {
			return sat[1] + tail, true // What they sat on (room_comforts.go).
		}
	}
	if tail, ok := strings.CutPrefix(sentence, "You give "); ok {
		return b.fillPhrase("journal-outcome-verb-give", "I gave "+tail, map[string]string{"tail": " " + tail}), true
	}
	if tail, ok := strings.CutPrefix(sentence, "You eat "); ok && b.eats() {
		return b.fillPhrase("journal-outcome-verb-eat", "I ate "+tail, map[string]string{"tail": " " + tail}), true // eating.go
	}
	if tail, ok := strings.CutPrefix(sentence, "You crack open "); ok && b.laysEggs() {
		egg, inside, _ := strings.Cut(strings.TrimSuffix(tail, "."), " and eat ")
		return b.fillPhrase("journal-outcome-verb-egg", "I cracked open "+egg+" and ate "+inside+".",
			map[string]string{"egg": egg, "inside": inside}), true // food_eggs.go
	}
	for _, verb := range journalOutcomeVerbList {
		prefix := "You " + verb.present
		tail, ok := strings.CutPrefix(sentence, prefix)
		if !ok || tail != "." && !strings.HasPrefix(tail, " ") {
			continue
		}
		replaced := journalOwnHome.Replace(tail)
		if verb.present == "make" {
			replaced = strings.Replace(replaced, " your way", " my way", 1)
		}
		fallback := "I " + verb.past + replaced

		return b.fillPhrase(journalOutcomeVerbPhraseID(verb.present), fallback, map[string]string{"tail": replaced}), true
	}
	return "", false
}
