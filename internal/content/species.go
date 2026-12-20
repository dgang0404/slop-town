// SPDX-License-Identifier: GPL-3.0-or-later
package content

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Keep the larger species file separate from the ordinary pack lists.
func readSpecies(root *os.Root) ([]simulation.Species, error) {
	data, err := readFile(root, "species.tsv", 8<<20, true)
	if err != nil || data == nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("species.tsv: expected UTF-8")
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = '\t'
	r.ReuseRecord = true
	columns, err := r.Read()
	if err != nil || strings.Join(columns, " ") != "col taxon parent scientific common country occurrence date habitat time group" || len(columns) != 11 {
		return nil, fmt.Errorf("species.tsv: invalid header")
	}
	var list []simulation.Species
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(row[7]) < 10 || row[7][4] != '-' || row[7][7] != '-' {
			return nil, fmt.Errorf("species.tsv: missing date")
		}
		month, err := strconv.Atoi(row[7][5:7])
		if err != nil {
			return nil, err
		}
		entry := simulation.Species{ID: row[1], Scientific: row[3], Common: row[4], Country: row[5], Month: month, Group: row[10]}
		if !entry.Valid() {
			return nil, fmt.Errorf("species.tsv: invalid species at row %d", len(list)+2)
		}
		list = append(list, entry)
	}
	return list, nil
}
