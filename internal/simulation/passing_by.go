// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From passingByVersion a townsperson the waiter knows, stopping a wait by
// passing beside them, is told as what happened: “Lina Rossi passes close
// by.”, not “Lina Rossi comes up to you.” Townsfolk walk only to a shop, to
// work and home (outings.go), never to someone, so in the seed-42 watching
// printout seven people “came up” to the player and none said a word. The
// wait still stops, so a player waiting on the street can catch them; whether
// passing by should stop a wait at all is the owner's to decide (depth.md).
const passingByVersion = 234

var passingByPhraseIDs = []string{"wait-passes-by"}
