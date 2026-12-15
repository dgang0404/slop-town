// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func plainRecapSuffixes() map[string]bool {
	out := map[string]bool{}
	for id := range journalRecapFallback {
		if strings.HasPrefix(id, "recap-") {
			out[strings.TrimPrefix(id, "recap-")] = true
		}
	}
	return out
}

func recapVoiceSuffix(id string) (string, bool) {
	if !strings.HasPrefix(id, "recap-voice-") {
		return "", false
	}
	rest := strings.TrimPrefix(id, "recap-voice-")
	for _, voice := range []string{VoiceLow, VoiceBright, VoiceBlunt, VoiceWarm} {
		if after, ok := strings.CutPrefix(rest, voice+"-"); ok {
			return after, true
		}
	}
	return "", false
}

// Voiced recap overrides only replace lines that also have plain catalog fallbacks.
func TestRecapVoiceOverridesSubsetOfPlain(t *testing.T) {
	t.Parallel()
	plain := plainRecapSuffixes()
	for id := range journalRecapVoiceFallback {
		suffix, ok := recapVoiceSuffix(id)
		if !ok || !plain[suffix] {
			t.Fatal(id, suffix)
		}
	}
}
