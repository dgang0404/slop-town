// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const actionFailureWordingVersion = 172

var actionFailurePhraseIDs = []string{
	"fail-target-unavailable", "fail-ambiguous-target", "fail-examine-not-here",
	"fail-not-portable", "fail-hold-to-read", "fail-movement-blocked",
	"fail-doorway-occupied", "fail-locked", "fail-already-open-state",
	"fail-need-door-knock", "fail-no-street-door", "fail-go-out-street-first",
	"fail-already-inside-bakery", "fail-at-door-enter", "fail-door-closed",
	"fail-no-way-inside", "fail-enter-walk-bakery", "fail-shop-closed",
	"fail-already-in-place", "fail-go-out-first", "fail-route-into-place",
	"fail-sleep-only-home", "fail-walk-to-bed", "fail-no-home-here",
	"fail-already-home", "fail-route-home", "fail-cant-go-out-from-here",
	"fail-no-unread-letters", "fail-address-unknown", "fail-address-ambiguous",
	"fail-no-phone-service", "fail-phone-ambiguous", "fail-number-unknown",
	"fail-same-phone", "fail-phone-unreachable",
}

func (b *Town) actionFail(code, id, fallback string) *actionFailure {
	if b.ContentVersion >= actionFailureWordingVersion {
		return &actionFailure{code, b.phrase(id, fallback)}
	}
	return &actionFailure{code, fallback}
}

func (b *Town) targetUnavailable() *actionFailure {
	return b.actionFail("target_unavailable", "fail-target-unavailable", "You can't reach that target.")
}

func (b *Town) namedActionFail(code, id, fallback string, vars map[string]string) *actionFailure {
	return &actionFailure{code, b.fillPhrase(id, fallback, vars)}
}

func (b *Town) enterWalkTowardBakeryMessage() string {
	return b.phrase("fail-enter-walk-bakery", enterMessage)
}

func (b *Town) selectTarget(view Observation, query string, byName bool, observed string) (string, *actionFailure) {
	if !byName {
		if view.hasTarget(query) {
			return query, nil
		}
		return "", b.targetUnavailable()
	}
	matches := view.MatchingTargets(query)
	if observed != "" {
		for _, t := range matches {
			if t.Ref == observed {
				return observed, nil
			}
		}
		return "", b.targetUnavailable()
	}
	switch len(matches) {
	case 0:
		return "", b.targetUnavailable()
	case 1:
		return matches[0].Ref, nil
	default:
		return "", b.actionFail("ambiguous_target", "fail-ambiguous-target", "That name matches more than one visible target.")
	}
}