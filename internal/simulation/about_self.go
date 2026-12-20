// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// AboutSelf is what someone would say of themselves (owner, 20 December
// 2026): who they are, how they look, where they live and work, their nature
// in words, and what they like and hope for. It gives no number, and leaves
// out what nobody knows of themselves for certain: their abilities, their
// shadow sides, and what others think of them. The keepsake and the Creep
// Sheet tell those.
func (b *Town) AboutSelf(id string) []string {
	e := b.Entities[id]
	if e.Kind != Actor {
		return nil
	}
	var lines []string
	add := func(parts ...string) {
		var said []string
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				said = append(said, p)
			}
		}
		if len(said) > 0 {
			lines = append(lines, strings.Join(said, " "))
		}
	}
	say := func(key, fallback, value string) string {
		if value == "" {
			return ""
		}
		return b.fillPhrase("about-"+key, fallback, map[string]string{"what": value})
	}

	player := id == b.playerID()
	who := say("name", "You are {what}.", b.theName(id))
	if player && b.playerIntroLine() != "" {
		who = b.playerIntroLine()
	} else if sentence := b.identitySentence(id); sentence != "" {
		who += " " + sentence
	}
	pronouns := ""
	if e.PronounSubject != "" && e.PronounObject != "" {
		pronouns = e.PronounSubject + " and " + e.PronounObject
	}
	drawn := ""
	if player {
		drawn = b.attractionLine()
	}
	add(who, say("pronouns", "People call you {what}.", pronouns), drawn)

	if !b.isChild(id) { // The same build and face anyone sees up close (closer.go).
		m := wordMoment{person: id, key: id, tick: b.now, stable: true}
		looks := strings.TrimSpace(b.lineAt("closer-build", "", nil, m) + " " + b.lineAt("closer-face", "", nil, m))
		add(say("looks", "To look at: {what}", looks))
	}

	home := ""
	if h := b.homeOf(id); h != nil {
		home = withArticle(h.Kind)
		if a := b.Address(id); a != "" {
			home += " at " + a
		}
	}
	partner := ""
	switch {
	case e.Partner == "" || b.Entities[e.Partner].Dead:
	case e.Married:
		partner = say("married", "You're married to {what}.", b.theName(e.Partner))
	default:
		partner = say("seeing", "You're seeing {what}.", b.theName(e.Partner))
	}
	work := b.phrase("about-no-work", "You haven't a job.")
	if job := b.Career(id); job != "" {
		work = say("work", "You work as {what}.", withArticle(job))
	}
	arrived := ""
	if player && b.Arrival != nil {
		arrived = b.Arrival.Line
	}
	add(say("home", "You live in {what}.", home), partner, work, arrived)

	var nature []string
	for _, t := range b.Traits(id) {
		if said := aboutNature[t.Name]; said != [3]string{} {
			i, key := 1, "middle"
			if t.Level <= introvertedLevel {
				i, key = 0, "low"
			} else if t.Level >= outgoingLevel {
				i, key = 2, "high"
			}
			nature = append(nature, b.phrase("about-"+t.Name+"-"+key, said[i]))
		}
	}
	add(nature...)

	var likes []string
	for _, h := range e.Hobbies {
		likes = append(likes, h.Kind)
	}
	hope, met := "", false
	if g, ok := b.goalOf(id); ok {
		hope, met = g.Name, e.GoalMet != 0
	}
	hoped := say("hope", "What you'd like most: {what}.", hope)
	if met {
		hoped = say("hope-met", "What you'd hoped for most has come true: {what}.", hope)
	}
	add(say("likes", "You enjoy {what}.", listWords(likes)), hoped)
	return lines
}

func withArticle(thing string) string {
	if thing != "" && strings.ContainsRune("aeiou", rune(thing[0])) {
		return "an " + thing
	}
	return "a " + thing
}

func listWords(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// aboutNature is each trait in someone's own words: low, between and high.
// Neither end is the better one.
var aboutNature = map[string][3]string{
	"outgoing": {"You're introverted: company is good, and so is getting home from it.", "You like company well enough, and quiet well enough.", "You're outgoing, and a room with people in it suits you."},
	"curious":  {"You know what you like, and don't go poking about.", "You'll ask, if a thing is odd enough.", "You can't leave a closed door alone, or a half-told story."},
	"careful":  {"You do things first and think about them after.", "You look before you leap, most days.", "You check a thing twice, and then once more."},
	"warm":     {"You're prickly, and people have to earn their way in.", "You're kind enough, without making a show of it.", "You're warm, and you take to people quickly."},
	"nerves":   {"Very little rattles you.", "You worry about as much as anybody does.", "You notice everything, and it stays with you."},
}

// aboutPhraseIDs are the lines above, for a town's own copy of the wording.
func aboutPhraseIDs() []string {
	ids := []string{"about-name", "about-pronouns", "about-looks", "about-married", "about-seeing", "about-home", "about-work", "about-no-work", "about-likes", "about-hope", "about-hope-met"}
	for _, t := range SelfTraits() {
		for _, end := range []string{"low", "middle", "high"} {
			ids = append(ids, "about-"+t+"-"+end)
		}
	}
	return ids
}
