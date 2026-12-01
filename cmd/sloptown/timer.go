// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
)

var (
	errTimedOut       = errors.New("time ran out")
	errUnknownCommand = errors.New("I don't understand that command. Type help for commands.")
)

// responseLimit is the real time for each prompt on a level. Tests shorten it.
var responseLimit = func(level string) time.Duration {
	return time.Duration(simulation.ResponseSeconds(level)) * time.Second
}

// scanLines feeds typed lines to a channel, closing it at the end of input.
func scanLines(lines *bufio.Scanner) <-chan string {
	typed := make(chan string)
	go func() {
		defer close(typed)
		for lines.Scan() {
			typed <- lines.Text()
		}
	}()
	return typed
}

func (s bakerySession) timeUp(out io.Writer) {
	if s.clear != nil {
		s.clear()
	}
	fmt.Fprintln(out, "Time's up.")
}

// clearScreen wipes an interactive terminal, or does nothing for other output.
func clearScreen(out io.Writer) func() {
	file, ok := terminalFile(out)
	if !ok || os.Getenv("TERM") == "dumb" || !supportsBold(file) {
		return nil
	}
	return func() { fmt.Fprint(out, "\x1b[H\x1b[2J") }
}
