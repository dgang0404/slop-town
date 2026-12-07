// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

const playStageWordingVersion = 177

func playStageTitleID(playID string, index int) string {
	return fmt.Sprintf("play-stage-%s-%d-title", playID, index)
}

func playLineTextID(lineID string) string {
	return "play-line-" + lineID + "-text"
}

func playLineSourceID(lineID string) string {
	return "play-line-" + lineID + "-source"
}

func (b *Town) playStagePhraseIDs() []string {
	var ids []string
	for _, p := range b.playList() {
		for i := range p.Stages {
			ids = append(ids, playStageTitleID(p.ID, i))
		}
		for _, s := range p.Stages {
			for _, l := range s.Lines {
				ids = append(ids, playLineTextID(l.ID), playLineSourceID(l.ID))
			}
		}
	}
	return ids
}

func (b *Town) playStageTitle(p Play, index int) string {
	if s := p.Stages[index]; s.ResidentTitle != "" && b.residentFraming() {
		return b.phrase(playStageResidentTitleID(p.ID, index), s.ResidentTitle)
	}
	return b.phrase(playStageTitleID(p.ID, index), p.Stages[index].Title)
}

func (b *Town) playStageLineQuoted(e Epigraph) string {
	text := b.phrase(playLineTextID(e.ID), e.Text)
	source := b.phrase(playLineSourceID(e.ID), e.Source)
	fallback := "“" + text + "” — " + source
	return b.fillPhrase("play-line-quoted", fallback, map[string]string{"text": text, "source": source})
}
