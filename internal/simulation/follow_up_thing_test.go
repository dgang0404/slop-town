// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func followUpChoice(t *testing.T, c *Coordinator, speaker, listener, intent string) *DialogueChoice {
	t.Helper()
	choices, err := c.DialogueChoices(speaker, listener)
	if err != nil {
		t.Fatal(err)
	}
	for i, ch := range choices {
		if ch.Line.Intent == intent {
			return &choices[i]
		}
	}
	return nil
}
