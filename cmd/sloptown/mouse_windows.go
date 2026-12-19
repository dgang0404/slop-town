// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "errors"

// openTerminal isn’t written for the Windows console, whose mouse comes another way.
func openTerminal() (<-chan terminalKey, func(), error) {
	return nil, nil, errors.New("no mouse here")
}
