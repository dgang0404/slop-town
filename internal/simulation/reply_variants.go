// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Everyday replies, each voice worded several ways (richer words, owner,
// 15 December 2026: "richer-words should also extend into conversation so
// it's not always the same"). The first wording of each is the phrase itself;
// these are its variants (variant.go), so the same answer in the same voice
// still reads differently from one day to the next.
var replyVariants = map[string]string{
	"reply-greet-known-2":        "Nice to see you again.",
	"reply-greet-known-3":        "Hello again. Good to see you.",
	"reply-greet-known-2~curt":   "Oh. You.",
	"reply-greet-known-3~curt":   "Hm. Hello.",
	"reply-greet-known-2~warm":   "There you are! Lovely to see you.",
	"reply-greet-known-3~warm":   "Oh, hello, you. Good to see you.",
	"reply-greet-known-2~chatty": "Hello again! I was just thinking it'd be nice to see a friendly face.",
	"reply-greet-known-3~chatty": "Back again? Good, I've been wanting someone to talk to.",
	"reply-greet-known-2~brief":  "Hi again.",
	"reply-greet-known-3~brief":  "Oh, hello.",

	"reply-no-news-2":        "Nothing I can think of.",
	"reply-no-news-3":        "Can't say I've noticed anything.",
	"reply-no-news-2~curt":   "Nothing worth saying.",
	"reply-no-news-3~curt":   "No. Nothing.",
	"reply-no-news-2~warm":   "Nothing much, I'm sorry to say.",
	"reply-no-news-3~warm":   "I wish I had something for you, but no.",
	"reply-no-news-2~chatty": "Oh, it's been quiet. Nothing to speak of, really.",
	"reply-no-news-3~chatty": "Nothing much at all, which is a shame. I do like a bit of news.",
	"reply-no-news-2~brief":  "Nothing.",
	"reply-no-news-3~brief":  "Not that I know.",

	"help-no-2":        "I'm all right for now, thanks.",
	"help-no-3":        "No need, thank you.",
	"help-no-2~curt":   "No.",
	"help-no-3~curt":   "I'm fine on my own.",
	"help-no-2~warm":   "Kind of you to offer. I'm managing, though.",
	"help-no-3~warm":   "Bless you, but I'm all right for now.",
	"help-no-2~chatty": "Oh, no, I'm fine, thanks! Maybe later, though.",
	"help-no-3~chatty": "Nothing just now, but it's good of you to ask!",
	"help-no-2~brief":  "I'm fine.",
	"help-no-3~brief":  "No need.",

	"check-in-fine-2":        "Fine, thanks.",
	"check-in-fine-3":        "Getting along all right, thanks.",
	"check-in-fine-2~curt":   "Same as ever.",
	"check-in-fine-3~curt":   "Getting by.",
	"check-in-fine-2~warm":   "Doing well, thank you. It's kind of you to ask.",
	"check-in-fine-3~warm":   "Not bad at all, thank you for asking.",
	"check-in-fine-2~chatty": "Oh, can't complain! Busy, but in a good way.",
	"check-in-fine-3~chatty": "Doing well, thanks. Plenty to keep me going!",
	"check-in-fine-2~brief":  "Fine.",
	"check-in-fine-3~brief":  "Can't complain.",
	"check-in-fine-2~flat":   "Oh, you know. Getting by.",
	"check-in-fine-3~flat":   "Not too bad, I suppose.",

	"reply-report-thanks-2":  "Good to know. Thank you.",
	"reply-report-thanks-3":  "Thank you. I appreciate you telling me.",
	"reply-report-thanks-4":  "Oh? Thanks for letting me know.",
	"reply-apology-2":        "Don't give it another thought.",
	"reply-apology-3":        "It's forgotten.",
	"reply-apology-4":        "That's all right.",
	"reply-quiet-2":          "Not now, if you don't mind.",
	"reply-quiet-3":          "I'd rather be quiet for a bit.",
	"reply-quiet-4":          "Maybe another time.",
	"reply-witness-denied-2": "I didn't see anything like that.",
	"reply-witness-denied-3": "That's news to me. I saw no such thing.",
	"talk-short-reply-2":     "And you.",
	"talk-short-reply-3":     "Take care.",
}
