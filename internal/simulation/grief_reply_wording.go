// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

const griefReplyWordingVersion = 189

var griefReplyPhraseIDs = []string{
	"condole-reply-partner", "condole-reply-parent", "condole-reply-child",
	"grief-reply-open-0", "grief-reply-open-1", "grief-reply-open-2", "grief-reply-open-3",
	"grief-reply-quiet-0", "grief-reply-quiet-1", "grief-reply-quiet-2",
	"grief-reply-brisk-0", "grief-reply-brisk-1", "grief-reply-brisk-2",
	"grief-reply-raw-0", "grief-reply-raw-1", "grief-reply-raw-2",
}

var griefReplyFallbackByWay = map[string][]string{
	griefOpen: {
		"They'd have liked that you came by.",
		"It helps to hear it. I keep telling myself they'll be home soon.",
		"It means a lot. I keep setting a place for them.",
		"Come and sit a minute. I don't want to be alone with it.",
	},
	griefQuiet: {
		"Yes. I'd rather not talk about it just now.",
		"I know. I can't say much yet.",
		"Mm. I'd rather just sit a while.",
	},
	griefBrisk: {
		"There's a lot to see to. But it's kind of you.",
		"We're managing. Someone has to.",
		"I'm keeping busy. It helps.",
	},
	griefRaw: {
		"Everyone keeps saying that.",
		"Sorry doesn't bring them back.",
		"I don't want to hear it today.",
	},
}

func griefReplyPhraseID(way string, index int) string {
	return fmt.Sprintf("grief-reply-%s-%d", way, index)
}

func (b *Town) griefReplyLine(way string, index int) string {
	lines := griefReplyFallbackByWay[way]
	if len(lines) == 0 {
		return ""
	}
	if index < 0 || index >= len(lines) {
		index = 0
	}
	return b.phrase(griefReplyPhraseID(way, index), lines[index])
}

func (b *Town) griefReplyLines(way string) []string {
	lines := griefReplyFallbackByWay[way]
	out := make([]string, len(lines))
	for i := range lines {
		out[i] = b.griefReplyLine(way, i)
	}
	return out
}

func (b *Town) condoleRelationReply(listener, dead string) string {
	switch {
	case slices.Contains(b.Entities[listener].Parents, dead):
		return b.phrase("condole-reply-parent", condoleParent)
	case slices.Contains(b.Entities[dead].Parents, listener):
		return b.phrase("condole-reply-child", condoleChild)
	}
	return b.phrase("condole-reply-partner", condolePartner)
}
