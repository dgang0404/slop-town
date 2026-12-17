// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
)

func between(s, from, to string) string {
	_, s, _ = strings.Cut(s, from)
	if to != "" {
		s, _, _ = strings.Cut(s, to)
	}
	return s
}
