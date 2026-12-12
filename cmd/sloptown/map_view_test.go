// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// One game in two windows: a turn on the map plays in the terminal and is
// printed there, and the map follows what's typed in the terminal.
func TestTheMapFollowsTheTerminal(t *testing.T) {
	in, typed := io.Pipe()
	out, diag := &lockedBuffer{}, &lockedBuffer{}
	done := make(chan int)
	go func() { done <- runTown([]string{"-play", "-view", "-seed", "42"}, in, out, diag) }()
	wait := func(what string, ok func() bool) {
		t.Helper()
		for start := time.Now(); !ok(); time.Sleep(20 * time.Millisecond) {
			if time.Since(start) > 30*time.Second {
				t.Fatalf("waited for %s; output:\n%s\n%s", what, out, diag)
			}
		}
	}
	address := regexp.MustCompile(`http://127\.0\.0\.1:\d+`)
	wait("the map's address", func() bool { return address.MatchString(out.String()) })
	base := address.FindString(out.String())
	turnsNow := func() int64 {
		r, err := http.Get(base + "/turns")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var n int64
		json.NewDecoder(r.Body).Decode(&n)
		return n
	}
	if turnsNow() != 0 {
		t.Fatal("turns before any were played")
	}
	r, err := http.Post(base+"/turn", "application/json", strings.NewReader(`{"id":"a","key":"south","label":"walk south"}`))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatal("the map's turn:", r.Status)
	}
	if !strings.Contains(out.String(), "> walk south (on the map)") || turnsNow() != 1 {
		t.Fatal("the map's turn wasn't printed in the terminal:\n", out)
	}
	io.WriteString(typed, "wait\n")
	wait("the typed turn", func() bool { return turnsNow() == 2 })
	typed.Close()
	if code := <-done; code != 0 {
		t.Fatal("exit", code, diag)
	}
}
