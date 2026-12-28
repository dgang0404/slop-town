// SPDX-License-Identifier: GPL-3.0-or-later

// Package listen is a page for hearing every sound and piece of music in the game
// by itself or together, to judge by ear what no test can (owner, 28 December
// 2026: "you kinda have to feel it"). It isn't part of playing.
package listen

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/music"
	"github.com/dgang0404/slop-town/internal/sound"
)

//go:embed listen.html.tmpl
var source string

var page = template.Must(template.New("listen").Funcs(template.FuncMap{
	"next":  func(i int) int { return i + 1 },
	"after": func(n, i int) int { return n + i + 1 },
	"moods": func(p music.Piece) string { return strings.Join(p.Moods, ", ") },
	"players": func(p music.Piece) string {
		var names []string
		for _, one := range p.Parts {
			names = append(names, strings.ToLower(one.Name))
		}
		return strings.Join(names, ", ")
	},
	"lasts": func(p music.Piece) string { return p.Lasts().Round(time.Second).String() },
}).Parse(source))

// Handler serves the page and what's on it.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var sorts, moods []string
		for _, p := range music.Pieces {
			sorts, moods = append(sorts, p.Kind), append(moods, p.Moods...)
		}
		slices.Sort(sorts)
		slices.Sort(moods)
		page.Execute(w, map[string]any{"Pieces": music.Pieces, "Kinds": sound.Kinds, "Sorts": slices.Compact(sorts), "Moods": slices.Compact(moods)})
	})
	play := func(w http.ResponseWriter, r *http.Request, wav []byte) {
		w.Header().Set("Content-Type", "audio/wav")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(wav))
	}
	mux.HandleFunc("GET /music/{id}", func(w http.ResponseWriter, r *http.Request) {
		p := music.Named(r.PathValue("id"))
		if p == nil {
			http.NotFound(w, r)
			return
		}
		wav, err := p.WAV()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		play(w, r, wav)
	})
	mux.HandleFunc("GET /sound/{id}", func(w http.ResponseWriter, r *http.Request) {
		k := sound.Named(r.PathValue("id"))
		seed, err := strconv.ParseUint(r.FormValue("seed"), 10, 64)
		if k == nil || err != nil {
			http.NotFound(w, r)
			return
		}
		play(w, r, k.WAV(seed))
	})
	return mux
}
