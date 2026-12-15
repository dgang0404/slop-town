// SPDX-License-Identifier: GPL-3.0-or-later
package lexicon

import (
	"os/exec"
	"testing"
)

// words.sqlite3 is what the SQL files build. It drifted once: rows were
// added to the database by hand while five typos kept the SQL from building
// at all (15 December 2026). rebuild.py --check builds the SQL beside the
// database and compares every game table.
func TestTheWordDatabaseMatchesItsSQL(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 isn't installed")
	}
	cmd := exec.Command(python, "rebuild.py", "--check")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s\nAfter changing a .sql file, run python3 rebuild.py here.", err, out)
	} else {
		t.Log(string(out))
	}
}
