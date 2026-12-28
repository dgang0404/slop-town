// SPDX-License-Identifier: GPL-3.0-or-later

// Package listen is a page for hearing every sound and piece of music in the game
// by itself or together, to judge by ear what no test can (owner, 28 December
// 2026: "you kinda have to feel it"). It isn't part of playing.
package listen

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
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

func play(w http.ResponseWriter, r *http.Request, wav []byte) {
	w.Header().Set("Content-Type", "audio/wav")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(wav))
}

// made is the last piece made: a browser asks for one in several parts.
var made struct {
	sync.Mutex
	id  string
	wav []byte
}

// Piece serves the piece of music named in the path, for this page and the game's.
func Piece(w http.ResponseWriter, r *http.Request) {
	p := music.Named(r.PathValue("id"))
	if p == nil {
		http.NotFound(w, r)
		return
	}
	// Somebody's own playing says on what, how badly, and which time it was.
	own := r.URL.Query().Get("on")
	slips, _ := strconv.Atoi(r.URL.Query().Get("slips"))
	seed, _ := strconv.ParseUint(r.URL.Query().Get("seed"), 10, 64)
	together := r.URL.Query().Get("hands") // Several people's, a part each.
	id := fmt.Sprint(p.ID, own, slips, seed, together)
	made.Lock()
	if made.id != id {
		wav, err := p.Played(own, slips, seed)
		if together != "" {
			var hands []music.Hand
			if hands, err = music.Handed(together); err == nil {
				wav, err = p.PlayedTogether(hands)
			}
		}
		if err != nil {
			made.Unlock()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		made.id, made.wav = id, wav
	}
	wav := made.wav
	made.Unlock()
	play(w, r, wav)
}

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
	mux.HandleFunc("GET /music/{id}", Piece)
	mux.HandleFunc("GET /sound/{id}", Noise)
	return mux
}

// Noise serves the sound named in the path, made from its seed.
func Noise(w http.ResponseWriter, r *http.Request) {
	k := sound.Named(r.PathValue("id"))
	seed, err := strconv.ParseUint(r.FormValue("seed"), 10, 64)
	if k == nil || err != nil {
		http.NotFound(w, r)
		return
	}
	play(w, r, k.WAV(seed))
}
