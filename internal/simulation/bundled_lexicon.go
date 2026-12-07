// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// ApplyBundledLexicon is set by internal/bootstrap from cmd and storage init. It
// fills catalog callbacks for normal new games without pulling storage into simulation.
var ApplyBundledLexicon func(*TownSetup)
