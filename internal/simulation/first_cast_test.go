// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// No code or test names the first cast: the baker and the porter are
// townsfolk with seeded names and IDs now, so an ID such as town/baker
// names nobody, and a check using it passes without checking anything
// (full-town-cleanup.md, step 1's done-when). The table's pair keep their
// IDs, town/clerk and town/guest, with names of their own (step 3, part 2a).
func TestNoCodeNamesTheFirstCast(t *testing.T) {
	t.Parallel()
	gone := []string{`"town/` + `baker"`, `"town/` + `porter"`}
	for _, root := range []string{"../../internal", "../../cmd"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasPrefix(d.Name(), "zz_") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, id := range gone {
				if strings.Contains(string(data), id) {
					t.Errorf("%s names %s", path, id)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
