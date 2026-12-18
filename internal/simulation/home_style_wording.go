// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// homeSpatialFallbacks are the version-169 enter/exit lines; kept for saves below catalog gates.
var homeSpatialFallbacks = map[string]string{
	"spatial-home-enter-house":           "You head home to your house.",
	"spatial-home-enter-apartment":       goHomeMessage,
	"spatial-home-enter-van":             "You climb into your van.",
	"spatial-home-exit-van":              "You climb out onto the street.",
	"spatial-home-enter-basement":        "You go down to the basement.",
	"spatial-home-exit-workplace-stairs": "You climb the stairs into the {workplace}.",
	"spatial-home-enter-hosted-basement": "You go down to {host}'s basement.",
	"spatial-home-exit-up-street":        "You climb up to the street.",
	"spatial-home-exit-street":           goOutMessage,
}

func homeSpatialFallback(id string) string {
	if body, ok := homeSpatialFallbacks[id]; ok {
		return body
	}
	return ""
}

func (b *Town) homeEnterLine(home *Home) string {
	style := b.styleOf(home)
	id := homeEnterPhraseID(b, home, style)
	if id == "" {
		return ""
	}
	return b.fillPhrase(id, homeSpatialFallback(id), map[string]string{"host": b.hostName()})
}

func (b *Town) homeExitLine(home *Home) string {
	style := b.styleOf(home)
	id := homeExitPhraseID(b, home, style)
	if id == "" {
		return goOutMessage
	}
	return b.phrase(id, homeSpatialFallback(id))
}
