// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// replyBase are the replies' first wordings, for towns made without the
// catalog.
var replyBase = map[string]string{
	"reply-report-thanks": "Thanks for telling me.", "reply-apology": "No harm done.",
	"reply-quiet": "I don't feel like talking just now.", "reply-witness-denied": "I don't remember seeing that.",
	"talk-short-reply": "You too.", "check-in-fine": "Doing all right, thank you.", "help-no": "Not right now, thanks.",
	"reply-no-news": "Nothing comes to mind.", "reply-greet-known": "Good to see you again.",
}

// wordingsOf are all of a reply's wordings, in any voice (everyday_voice.go,
// reply_variants.go), from the catalog and the fallbacks.
func wordingsOf(b *Town, id string) []string {
	ours := func(key string) bool {
		base, _, _ := strings.Cut(key, "~")
		return base == id || strings.HasPrefix(base, id+"-") && strings.Trim(base[len(id)+1:], "0123456789") == ""
	}
	words := []string{replyBase[id]}
	for _, m := range []map[string]string{b.Phrases, replyVariants} {
		for key, w := range m {
			if w != "" && ours(key) {
				words = append(words, w)
			}
		}
	}
	return words
}

// saysAny reports whether a message says one of a reply's wordings.
func saysAny(b *Town, message, id string) bool {
	for _, w := range wordingsOf(b, id) {
		switch {
		case w == "":
		case !strings.Contains(w, "{~"):
			if strings.Contains(message, w) {
				return true
			}
		default: // A template: any of its words in its slots.
			anchored := b.slotMatcher(w).String()
			if regexp.MustCompile(anchored[1 : len(anchored)-1]).MatchString(message) {
				return true
			}
		}
	}
	return false
}

// isAny reports whether text is exactly one of a reply's wordings.
func isAny(b *Town, text, id string) bool {
	return text != "" && slices.ContainsFunc(wordingsOf(b, id), func(w string) bool {
		return w == text || strings.Contains(w, "{~") && b.slotMatcher(w).MatchString(text)
	})
}

// A wording never changes what a reply does: thanks stay thanks, and nothing
// else becomes one (being thanked pleases, group_feelings.go).
func TestWordingsKeepWhatARepliesDoes(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for id, base := range replyBase {
		for _, w := range wordingsOf(b, id) {
			if w != "" && thanks(w) != thanks(base) {
				t.Errorf("%s: %q thanks %t, its first wording %t", id, w, thanks(w), thanks(base))
			}
		}
	}
}

// feelsIt reports whether a line of text is the character feeling k, with
// whichever words its slots drew.
func feelsIt(b *Town, text string, k PerceptionKind) bool {
	for _, line := range strings.Split(text, "\n") {
		if line == k.Description() || b.saidAs(scenePhraseID(k), line) {
			return true
		}
	}
	return false
}
