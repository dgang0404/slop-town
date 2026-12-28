// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheCommittedWebAssemblyIsUpToDate(t *testing.T) {
	const root = "../../../.."
	want, err := stamp(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, stampFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != want {
		t.Error("the engine has changed since its WebAssembly was built; run: go run ./internal/underslop/page/build")
	}
}
