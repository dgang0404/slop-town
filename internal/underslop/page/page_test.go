// SPDX-License-Identifier: GPL-3.0-or-later
package page

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestThePageServesTheGame(t *testing.T) {
	s := httptest.NewServer(Handler("underslop", 1<<62))
	defer s.Close()
	for path, want := range map[string]struct{ kind, start string }{
		"/":               {"text/html; charset=utf-8", "<!doctype html>"},
		"/underslop.js":   {"text/javascript; charset=utf-8", "// SPDX"},
		"/menus.js":       {"text/javascript; charset=utf-8", "// SPDX"},
		"/slops.js":       {"text/javascript; charset=utf-8", "// SPDX"},
		"/controls.js":    {"text/javascript; charset=utf-8", "// SPDX"},
		"/underslop.css":  {"text/css; charset=utf-8", "/* SPDX"},
		"/wasm_exec.js":   {"text/javascript; charset=utf-8", "// Copyright"},
		"/game.json":      {"application/json", `{"map":"underslop","seed":"4611686018427387904"}`},
		"/underslop.wasm": {"application/wasm", "\x00asm"},
	} {
		r, err := http.Get(s.URL + path) // Unpacks as a browser does.
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil || r.StatusCode != 200 || r.Header.Get("Content-Type") != want.kind || !bytes.HasPrefix(b, []byte(want.start)) {
			t.Errorf("%s: %s, %q, %d bytes, %v", path, r.Status, r.Header.Get("Content-Type"), len(b), err)
		}
	}
}
