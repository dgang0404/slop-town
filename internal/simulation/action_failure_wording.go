// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const actionFailureWordingVersion = 175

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
	"fail-actor-dead", "fail-invalid-actor", "fail-no-mail", "fail-read-letter-args",
	"fail-emerge-args", "fail-already-in-open", "fail-listen-args", "fail-listen-unavailable",
	"fail-rest-args", "fail-rest-unavailable", "fail-knead-args", "fail-ask-table-args",
	"fail-enter-args", "fail-home-out-args", "fail-travel-args", "fail-go-into-args",
	"fail-sleep-args", "fail-move-args", "fail-speak-args", "fail-put-args", "fail-give-args",
	"fail-accuse-args", "fail-use-args", "fail-nothing-to-use", "fail-one-target",
	"fail-discreet-unavailable", "fail-unknown-action", "fail-unknown-item-action", "fail-examine-unavailable",
	"fail-knock-unavailable", "fail-hide-cover", "fail-already-crouching", "fail-intro-unavailable",
	"fail-move-direction", "fail-wait-args", "fail-wait-max-minutes", "fail-wait-until-invalid",
	"fail-wait-needs-clock", "fail-nothing-to-read", "fail-nothing-written",
	"fail-greetings-unavailable", "fail-no-table-nearby", "fail-go-into-choices",
	"fail-fast-travel-players", "fail-fast-travel-level", "fail-fast-travel-unknown",
	"fail-fast-travel-from-here", "fail-already-there", "fail-mail-body",
	"fail-call-args",
	"fail-line-unavailable",
	"fail-accuse-nothing", "fail-accuse-ended", "fail-accuse-place", "fail-accuse-face", "fail-accuse-weapon",
	"fail-give-unavailable", "fail-not-carrying", "fail-give-reach", "fail-use-nothing",
	"fail-knead-unavailable", "fail-knead-need-bench",
	"fail-too-heavy-you", "fail-too-heavy-other", "fail-hands-full",
	"fail-within-reach", "fail-route-blocked", "fail-route-blocked-travel",
	"fail-soil-damp", "fail-stems-only", "fail-no-leaves-harvest", "fail-wait-already",
	"fail-intro-already-knows",
}

func (b *Town) invalidRequest(id, fallback string) *actionFailure {
	return b.actionFail("invalid_request", id, fallback)
}

func (b *Town) actionUnavailable(id, fallback string) *actionFailure {
	return b.actionFail("action_unavailable", id, fallback)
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

func (b *Town) lineUnavailable() *actionFailure {
	return b.actionFail("line_unavailable", "fail-line-unavailable", "That line is no longer available.")
}

func (b *Town) introAlreadyKnowsFailure(target string) *actionFailure {
	name := capitalized(b.theName(target))
	return b.namedActionFail("already_in_state", "fail-intro-already-knows", name+" already knows you.", map[string]string{"name": name})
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
