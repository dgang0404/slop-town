// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// ConfirmAdult asks once whether the player is 18 or over. The new-game menu
// can call it. A yes is remembered on this machine. The question names no pack
// and describes nothing a pack contains. Only the answer line is read.
func ConfirmAdult(in io.Reader, out io.Writer) (bool, error) {
	fmt.Fprintln(out, "This is for adults. Type yes if you are 18 or over.")
	line, err := readAnswer(in)
	if err != nil && line == "" {
		return false, err
	}
	if strings.EqualFold(strings.TrimSpace(line), "yes") {
		return true, rememberAdult()
	}
	return false, nil
}

// readAnswer reads one line without taking anything after it.
func readAnswer(in io.Reader) (string, error) {
	var b strings.Builder
	var buf [1]byte
	for {
		n, err := in.Read(buf[:])
		if n > 0 {
			if buf[0] == '\n' {
				return b.String(), nil
			}
			b.WriteByte(buf[0])
		}
		if err != nil {
			return b.String(), err
		}
	}
}

func adultMarkPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sloptown", "adult-confirmed"), nil
}

func adultRemembered() bool {
	path, err := adultMarkPath()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && strings.TrimSpace(string(data)) == "yes"
}

func rememberAdult() error {
	path, err := adultMarkPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("yes\n"), 0o600)
}

func contentNeedsAdult(c *simulation.TownContent) bool {
	return c != nil && len(c.AdultPacks) > 0
}

// ensureAdult asks when an adult pack is chosen, or when a save that names one
// is opened and this machine has not confirmed. play says whether a person is
// at the keys.
func ensureAdult(needed, play bool, in io.Reader, out io.Writer) error {
	if !needed || adultRemembered() {
		return nil
	}
	if !play {
		return fmt.Errorf("this is for adults: start with -play and confirm you are 18 or over")
	}
	ok, err := ConfirmAdult(in, out)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("this stays off until you confirm you are 18 or over")
	}
	return nil
}
