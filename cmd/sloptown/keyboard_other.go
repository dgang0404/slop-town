// SPDX-License-Identifier: GPL-3.0-or-later
//go:build !linux && !darwin && !windows

package main

import "io"

func keyboardReader(io.Reader, io.Writer, *mapOutput) (readMenuLine, func()) { return nil, nil }
