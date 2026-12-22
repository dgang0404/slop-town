// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

func playStageTitleID(playID string, index int) string {
	return fmt.Sprintf("play-stage-%s-%d-title", playID, index)
}

func (b *Town) playStageTitle(p Play, index int) string {
	if b.residentTitle(p, index) != "" && b.residentFraming() {
		return b.phrase(playStageResidentTitleID(p.ID, index), b.residentTitle(p, index))
	}
	return b.phrase(playStageTitleID(p.ID, index), p.Stages[index].Title)
}
