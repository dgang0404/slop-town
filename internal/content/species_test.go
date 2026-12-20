// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"os"
	"strings"
	"testing"
)

func TestSpeciesFile(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	header := "col\ttaxon\tparent\tscientific\tcommon\tcountry\toccurrence\tdate\thabitat\ttime\tgroup\n"
	row := "A\tQ1\tQ2\tExample species\t\tCAN\tsample\t2001-05-22\t\t\tInsecta\n"
	for i, input := range []string{header + row, header + strings.Replace(row, "-05-", "-15-", 1), row, header + strings.Replace(row, "species", "{name}", 1)} {
		if err := os.WriteFile(dir+"/species.tsv", []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		list, err := readSpecies(root)
		if (err == nil) != (i == 0) || i == 0 && len(list) != 1 {
			t.Fatal(i, err)
		}
	}
}
