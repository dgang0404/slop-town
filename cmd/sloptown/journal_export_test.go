// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestJournalExportErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.sqlite")
	var out, diag bytes.Buffer
	if code := run([]string{"journal", "-db", path}, &out, &diag); code != 1 || out.Len() != 0 || diag.Len() == 0 {
		t.Fatalf("missing save: exit %d, %s, %s", code, &out, &diag)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing save was created: %v", err)
	}
	journalVisit(t, "journal\n", "-db", path)
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	diag.Reset()
	if code := run([]string{"journal", "-db", path}, w, &diag); code != 1 || diag.Len() == 0 {
		t.Fatalf("write error: exit %d, %s", code, &diag)
	}
}
