// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

func journalSubjectWord(subject string) string {
	if subject == "" {
		return "they"
	}
	return subject
}

func journalSubjectCap(subject string) string {
	return capitalized(journalSubjectWord(subject))
}

// JournalSpeechLines is how the journal book tells a conversation the reader took part in.
func JournalSpeechLines(b *Town, s JournalSpeech) []string {
	if b == nil {
		b = &Town{}
	}
	if s.With == "" {
		return nil
	}
	vars := map[string]string{"with": s.With, "words": s.Words, "reply": s.Reply}
	pair := func(openID, openFallback, closeID, closeFallback string, extra map[string]string) []string {
		openVars, closeVars := map[string]string{}, map[string]string{}
		for k, v := range vars {
			openVars[k], closeVars[k] = v, v
		}
		for k, v := range extra {
			openVars[k], closeVars[k] = v, v
		}
		opening := b.fillPeoplePhrase(openID, openFallback, openVars)
		if b.sized() && closeID == "journal-i-replied" && s.Reply == "" {
			return []string{opening} // The visitor asked, but the player moved on.
		}
		return []string{opening, b.fillPeoplePhrase(closeID, closeFallback, closeVars)}
	}
	replyWith := func() []string {
		return pair("journal-ask-with", "I asked the "+s.With+", “"+s.Words+"”",
			"journal-reply-with", b.theWhoCap(s.With)+" replied, “"+s.Reply+"”", nil)
	}
	switch {
	case s.ByPhone && s.IStarted:
		return []string{b.fillPeoplePhrase("journal-call-out",
			"I called the "+s.With+" and asked, “"+s.Words+"” They replied, “"+s.Reply+"”", vars)}
	case s.ByPhone:
		return []string{b.fillPeoplePhrase("journal-call-in",
			b.theWhoCap(s.With)+" called and asked, “"+s.Words+"” I replied, “"+s.Reply+"”", vars)}
	case s.AskedFor != "":
		return pair("journal-ask-other-open", "I asked the "+s.AskedFor+", “"+s.Words+"”",
			"journal-answer-first", b.theWhoCap(s.With)+" answered first, “"+s.Reply+"”",
			map[string]string{"asked": s.AskedFor})
	case s.TalkedOverBy != "" && s.IStarted:
		return pair("journal-table-ask", "I asked the table, “"+s.Words+"”",
			"journal-talked-over", b.theWhoCap(s.TalkedOverBy)+" talked over me.",
			map[string]string{"over": s.TalkedOverBy})
	case s.CutInOn != "" && s.IStarted && s.Lost:
		return pair("journal-cutin-try", "I tried to cut in, “"+s.Words+"”",
			"journal-talked-over", b.theWhoCap(s.CutInOn)+" talked over me.",
			map[string]string{"over": s.CutInOn})
	case s.CutInOn != "" && s.IStarted && s.Reply == "":
		return pair("journal-cutin-on", "I cut in on the "+s.CutInOn+", “"+s.Words+"”",
			"journal-table-none", "Nobody answered.",
			map[string]string{"on": s.CutInOn})
	case s.CutInOn != "" && s.IStarted:
		return pair("journal-cutin-on", "I cut in on the "+s.CutInOn+", “"+s.Words+"”",
			"journal-reply-with", b.theWhoCap(s.With)+" replied, “"+s.Reply+"”",
			map[string]string{"on": s.CutInOn})
	case s.Complained && s.IStarted:
		return pair("journal-complain", "I complained to the "+s.With+", “"+s.Words+"”",
			"journal-reply-with", b.theWhoCap(s.With)+" replied, “"+s.Reply+"”", nil)
	case s.HeardOut && s.IStarted:
		sub := journalSubjectCap(s.Subject)
		return pair("journal-heard-out", "I heard the "+s.With+" out. “"+s.Words+"”",
			"journal-heard-out-reply", sub+" told me about it and said, “"+s.Reply+"”",
			map[string]string{"subject": sub})
	case s.Quietly && s.IStarted:
		return pair("journal-quiet-ask", "I quietly asked the "+s.With+", “"+s.Words+"”",
			"journal-quiet-reply", b.theWhoCap(s.With)+" answered quietly, “"+s.Reply+"”", nil)
	case s.DrewIn && s.IStarted:
		return pair("journal-drew-in", "I drew the "+s.With+" into the talk and asked, “"+s.Words+"”",
			"journal-reply-with", b.theWhoCap(s.With)+" replied, “"+s.Reply+"”", nil)
	case s.ToTable && s.Reply == "":
		return pair("journal-table-ask", "I asked the table, “"+s.Words+"”",
			"journal-table-none", "Nobody answered.", nil)
	case s.ToTable:
		return pair("journal-table-ask", "I asked the table, “"+s.Words+"”",
			"journal-reply-with", b.theWhoCap(s.With)+" replied, “"+s.Reply+"”", nil)
	case s.IStarted && s.Reply == "":
		sub := journalSubjectCap(s.Subject)
		return pair("journal-ask-with", "I asked the "+s.With+", “"+s.Words+"”",
			"journal-held-reply", sub+" didn't answer straight away.",
			map[string]string{"subject": sub})
	case s.IStarted && s.Asked:
		return replyWith()
	case s.IStarted:
		return pair("journal-said-to", "I said to the "+s.With+", “"+s.Words+"”",
			"journal-reply-with", b.theWhoCap(s.With)+" replied, “"+s.Reply+"”", nil)
	case s.Asked && b.sized():
		return pair("journal-asked-me", b.theWhoCap(s.With)+" asked me, “"+s.Words+"”",
			"journal-i-replied", "I replied, “"+s.Reply+"”", nil) // An officer come to a shout (alarm.go).
	default:
		return pair("journal-said-to-me", b.theWhoCap(s.With)+" said to me, “"+s.Words+"”",
			"journal-i-replied", "I replied, “"+s.Reply+"”", nil)
	}
}

func (b *Town) JournalWaitLine(quietWaits int) string {
	if quietWaits == 1 {
		return b.phrase("journal-wait", "I waited.")
	}
	return b.phrase("journal-wait-while", "I waited a while.")
}

func (b *Town) journalEmptyLine() string {
	return b.phrase("journal-empty", "I haven't recorded anything yet.")
}

func JournalEmptyLine(b *Town) string {
	if b == nil {
		b = &Town{}
	}
	return b.journalEmptyLine()
}
