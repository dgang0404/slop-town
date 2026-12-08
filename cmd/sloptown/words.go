// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strings"
)

// Other ways to say it (owner ideas, 1 December 2026). Each game takes one
// everyday word for some commands, drawn from the town's seed, so one game
// says “chill” where another says “hang out”:
//   - a word for waiting, such as “chill”, with any length after it;
//   - a greeting, such as “howdy NAME”, to say hello or introduce yourself;
//   - a way of asking what's new, such as “what's good, NAME?”, to ask what
//     someone has seen around here.
//
// The plain commands always work too. The words are a bundled list, so more
// can be added without touching the game, and they're full words, so they
// work on every level.

//go:embed words.en.json
var wordsEnglish []byte

var otherWords struct {
	Waiting, Greetings, News []string
}

func init() {
	if err := json.Unmarshal(wordsEnglish, &otherWords); err != nil {
		panic(err)
	}
}

// askNews is the plain command for asking someone what they've seen.
const askNews = "what they've seen"

// gameWords are the everyday words one game takes.
type gameWords struct {
	Wait, Greet, News string
	QuickGreetings    bool
}

// wordsFor draws a game's words from the seed's draw.
func wordsFor(draw uint64) gameWords {
	pick := func(group string, list []string) string {
		h := fnv.New64a()
		fmt.Fprint(h, draw, "/", group)
		return list[h.Sum64()%uint64(len(list))]
	}
	return gameWords{Wait: pick("wait", otherWords.Waiting), Greet: pick("greet", otherWords.Greetings), News: pick("news", otherWords.News)}
}

// help says which words this game takes.
func (w gameWords) help() string {
	if w.QuickGreetings {
		return fmt.Sprintf("In this town, %s means wait, %s NAME says hello or introduces you to a stranger, and %s, NAME? asks what someone has seen.", w.Wait, w.Greet, w.News)
	}
	return fmt.Sprintf("In this town, %s means wait, %s NAME introduces you, and %s, NAME? asks what someone has seen.", w.Wait, w.Greet, w.News)
}

// inOtherWords reads a line typed in this game's everyday words as the
// command it means, or returns it as it was. hint is set when the words need
// a name.
func (w gameWords) inOtherWords(line string) (command, hint string) {
	// Apostrophes are optional: “whats up” is “what's up”.
	clean := strings.Join(strings.Fields(strings.NewReplacer(",", " ", "?", " ", "!", " ", "'", "", "’", "").Replace(line)), " ")
	clean = strings.TrimSuffix(clean, ".")
	after := func(phrase string) (string, bool) {
		phrase = strings.ReplaceAll(phrase, "'", "")
		if phrase == "" {
			return "", false
		}
		if clean == phrase {
			return "", true
		}
		return strings.CutPrefix(clean, phrase+" ")
	}
	if rest, ok := after(w.News); ok {
		if rest == "" {
			return line, "Say who you're asking: " + w.News + ", NAME?"
		}
		return "ask " + rest + " " + askNews, ""
	}
	if name, ok := strings.CutPrefix(clean, "ask "); ok && w.News != "" {
		if who, ok := strings.CutSuffix(name, " "+strings.ReplaceAll(w.News, "'", "")); ok && who != "" {
			return "ask " + who + " " + askNews, ""
		}
	}
	if rest, ok := after(w.Wait); ok {
		return strings.TrimSpace("wait " + strings.TrimPrefix(rest, "for ")), ""
	}
	if rest, ok := after(w.Greet); ok {
		rest = strings.TrimPrefix(strings.TrimPrefix(rest, "to "), "there ")
		if rest == "" || rest == "there" {
			return line, "Say who you're greeting: " + w.Greet + " NAME."
		}
		if w.QuickGreetings {
			return "greet " + rest, ""
		}
		return "introduce yourself to " + rest, ""
	}
	return line, ""
}

// saidWords maps an everyday command to the words the player says with it.
// Words that only describe the act, such as “wave to”, say nothing of their own.
var saidWords = map[string]string{"say hi to": "hi", "say hello to": "hello", "greet": "", "wave to": ""}

// saidIn is what the player says, in their own words, with a greeting or a
// news question typed in this game's everyday words.
func (w gameWords) saidIn(line string) string {
	clean := strings.Join(strings.Fields(strings.NewReplacer(",", " ", "?", " ", "!", " ").Replace(line)), " ")
	for _, phrase := range []string{w.Greet, w.News} {
		if phrase == "" || !strings.HasPrefix(strings.ReplaceAll(clean, "'", ""), strings.ReplaceAll(phrase, "'", "")) {
			continue
		}
		if said, ok := saidWords[phrase]; ok {
			return said
		}
		return phrase
	}
	return ""
}
