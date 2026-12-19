// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "golang.org/x/sys/unix"

const getTermios, setTermios = unix.TIOCGETA, unix.TIOCSETA
