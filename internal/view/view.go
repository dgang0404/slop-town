// SPDX-License-Identifier: GPL-3.0-or-later

// Package view serves the graphical town view: a local web page that draws
// what the player's character sees as tiles and offers the same actions as
// the terminal. It shows only the player's own observations. The terminal
// (sloptown town -view) and the stand-alone viewer (slopview) both use it.
package view

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view/listen"
)

//go:embed web assets
var bundled embed.FS

// Source is the game the page shows and plays: one player's view of it, and
// a way to submit their turns.
type Source interface {
	Scene() (simulation.Scene, error)
	Squares() (simulation.SquareView, error)
	// TownPlan is the town as the character knows it, for the small map.
	TownPlan() (simulation.TownPlan, error)
	Actions() ([]simulation.ActionOption, error)
	Dialogue(listener string) ([]simulation.DialogueChoice, error)
	// Submit plays one turn. Label is how the page names it, such as "walk north".
	Submit(p simulation.Proposal, label string) simulation.Result
	// Turns changes whenever the game moves on, from the page or elsewhere.
	Turns() int64
}

type page struct {
	Standing string `json:"standing,omitempty"`
	Flying   bool   `json:"flying,omitempty"`
	Electric bool   `json:"electric,omitempty"`
	simulation.SquareView
	Terminal  bool                        `json:"terminal,omitempty"`
	Clock     string                      `json:"clock,omitempty"`
	TimeOfDay string                      `json:"time_of_day,omitempty"`
	Weather   string                      `json:"weather,omitempty"` // Out of doors, what it's doing.
	AboutYou  simulation.AboutYou         `json:"about_you"`         // The character's name, age, birthday and address.
	Text      string                      `json:"text"`
	Marked    string                      `json:"marked,omitempty"` // Text with {} round its slotted words, while a developer has them shown.
	Options   []control                   `json:"options"`
	Message   string                      `json:"message,omitempty"`
	Continue  bool                        `json:"continue,omitempty"`
	Paused    bool                        `json:"paused,omitempty"` // A walk stopped for something on the way: it can go on.
	Listener  string                      `json:"listener,omitempty"`
	Turns     int64                       `json:"turns"`
	Plan      simulation.TownPlan         `json:"plan"`
	Mouse     bool                        `json:"mouse,omitempty"` // Resting on the map looks, and a click examines.
	Looks     []SquareLook                `json:"looks,omitempty"`
	Game      *simulation.GameBoard       `json:"game,omitempty"`   // The card game the character sits at, for the game window.
	Things    []simulation.CollectedThing `json:"things,omitempty"` // What the character has, for the collection viewer in the same window.
	Figure    int                         `json:"figure,omitempty"` // The player's own figure on the map, from 1; 0 is the seed's (tile-view.md).
	Sounds    []Sound                     `json:"sounds,omitempty"` // What else can, while sound's on.
	Music     []simulation.HeardSong      `json:"music,omitempty"`  // What can be heard playing.
	Saved     bool                        `json:"saved,omitempty"`  // The game is kept in a save file.
}

// bareNames drops the “the” a scene puts before everything it lists where it's
// a person's own name: “You see the Ada Reed here.” The terminal does the same.
func bareNames(people []simulation.MapTag) *strings.Replacer {
	var pairs []string
	for _, p := range people {
		if first, _ := utf8.DecodeRuneInString(p.Name); unicode.IsUpper(first) {
			pairs = append(pairs, "see the "+p.Name, "see "+p.Name, "see the {"+p.Name, "see {"+p.Name)
		}
	}
	return strings.NewReplacer(pairs...)
}

func writeView(w http.ResponseWriter, src Source, result simulation.Result, listener string) {
	scene, err := src.Scene()
	if err != nil {
		http.Error(w, "Could not read your view.", 500)
		return
	}
	squares, err := src.Squares()
	if err != nil {
		http.Error(w, "Could not read your map.", 500)
		return
	}
	plan, err := src.TownPlan()
	if err != nil {
		http.Error(w, "Could not read the town's map.", 500)
		return
	}
	options, err := offeredControls(src, scene.Observation)
	if err != nil {
		http.Error(w, "Could not read your choices.", 500)
		return
	}
	if result.TalkWith != "" {
		listener = result.TalkWith
	}
	for i := range options {
		o := &options[i]
		if o.Key == simulation.ActionSpeak && o.Target == listener {
			for j, line := range o.Lines {
				if line.Line == result.TalkAbout {
					copy(o.Lines[1:j+1], o.Lines[:j])
					o.Lines[0] = line
					break
				}
			}
		}
	}
	mouse, looks := true, []SquareLook(nil)
	figure := 0
	if f, ok := src.(interface{ Figure() int }); ok {
		figure = f.Figure()
	}
	var sounds []Sound
	if h, ok := src.(interface{ Sounds() []Sound }); ok {
		sounds = h.Sounds()
	}
	if m, ok := src.(interface{ Mouse() bool }); ok {
		mouse = m.Mouse()
	}
	if mouse {
		actions, err := src.Actions()
		if err != nil {
			http.Error(w, "Could not read your choices.", 500)
			return
		}
		looks = Looks(squares, scene.People, actions)
	}
	text, marked := ShortText(scene, true), ""
	bare := bareNames(scene.People)
	if m, ok := src.(interface{ Mark(string) string }); ok {
		if marked = m.Mark(text); marked == text {
			marked = ""
		}
	}
	w.Header().Set("Content-Type", "application/json")
	joined, terminal := src.(interface{ Terminal() *Terminal })
	var standing string
	var flying, electric bool
	if f, ok := src.(interface{ FightAndTravel() (string, bool, bool) }); ok {
		standing, flying, electric = f.FightAndTravel()
	}
	json.NewEncoder(w).Encode(page{
		Standing: standing, Flying: flying, Electric: electric,
		SquareView: squares, Text: bare.Replace(text), Marked: bare.Replace(marked), Clock: scene.Clock, TimeOfDay: scene.TimeOfDay, Weather: scene.Self.Weather, AboutYou: scene.You,
		Options: options, Message: result.Message, Continue: result.ContinueWalk, Paused: result.WalkPaused,
		Listener: listener, Turns: src.Turns(), Plan: plan, Terminal: terminal, Game: scene.Game, Things: scene.Things, Music: scene.Music, Sounds: sounds, Mouse: mouse, Looks: looks, Figure: figure, Saved: terminal && joined.Terminal() != nil && joined.Terminal().Saved,
	})
}

// Handler serves the page, its art, the view and turns. Every read and turn
// holds turns, so a look and its map always come from the same moment; a
// game played from elsewhere too must hold it for its own turns.
func Handler(src Source, scope simulation.Scope, turns *sync.Mutex) http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(bundled, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.FileServerFS(web))
	mux.Handle("GET /assets/", http.FileServerFS(bundled))
	mux.HandleFunc("GET /music/{id}", listen.Piece)
	mux.HandleFunc("GET /sound/{id}", listen.Noise)
	mux.HandleFunc("GET /view", func(w http.ResponseWriter, r *http.Request) {
		turns.Lock()
		defer turns.Unlock()
		writeView(w, src, simulation.Result{}, "")
	})
	mux.HandleFunc("GET /turns", func(w http.ResponseWriter, r *http.Request) {
		turns.Lock()
		defer turns.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(src.Turns())
	})
	mux.HandleFunc("POST /turn", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			ID, Key, Target, Label string
			After                  *int64 // Only an automatic next step depends on the preceding turn.
			Line                   simulation.SpeechLine
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		if err := decoder.Decode(&input); err != nil || input.ID == "" {
			http.Error(w, "Invalid turn.", 400)
			return
		}
		p := simulation.Proposal{Scope: scope, Version: 1, RequestID: input.ID, Action: simulation.ActionWait}
		switch input.Key {
		case "north", "south", "west", "east":
			p.Action = simulation.ActionMove
			p.Args.Direction = simulation.Direction(input.Key)
		case "teleport":
			p.Action, p.Args.Target = simulation.ActionPower, input.Target
			if !strings.HasPrefix(input.Target, "square/") {
				http.Error(w, "Pick a square first.", 400)
				return
			}
		case "approach", "go_home", "go_into", "speak", "examine":
			p.Action = simulation.ActionKind(input.Key)
			p.Args.Target = input.Target
			if p.Action == simulation.ActionSpeak {
				p.Args.Speech = input.Line
			}
		case "wait":
		default:
			http.Error(w, "Choose an available action.", 400)
			return
		}
		turns.Lock()
		defer turns.Unlock()
		if input.After != nil && *input.After != src.Turns() {
			http.Error(w, "The walk stopped because another turn was played.", http.StatusConflict)
			return
		}
		result := src.Submit(p, cleanLabel(input.Label, input.Key))
		if result.Status != "accepted" {
			http.Error(w, result.Message, 422)
			return
		}
		listener := ""
		if p.Action == simulation.ActionSpeak {
			listener = input.Target
		}
		writeView(w, src, result, listener)
	})
	var handler http.Handler = mux
	if src, ok := src.(interface{ Terminal() *Terminal }); ok {
		handler = src.Terminal().handler(mux)
	}
	return http.NewCrossOriginProtection().Handler(handler)
}

// StartHandler serves the page before there's a town: the terminal and its
// menu, which the new-game screen is played with. The view says only that
// the game hasn't begun.
func StartHandler(t *Terminal) http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(bundled, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.FileServerFS(web))
	mux.Handle("GET /assets/", http.FileServerFS(bundled))
	mux.HandleFunc("GET /music/{id}", listen.Piece) // To hear one before picking it.
	mux.HandleFunc("GET /view", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"starting": true, "terminal": true})
	})
	mux.HandleFunc("GET /turns", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(-1)
	})
	mux.HandleFunc("POST /turn", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "The game hasn't begun yet.", http.StatusConflict)
	})
	return http.NewCrossOriginProtection().Handler(t.handler(mux))
}

// cleanLabel keeps the page's name for a turn short and printable.
func cleanLabel(label, key string) string {
	label = strings.Join(strings.FieldsFunc(label, unicode.IsControl), " ")
	if label = strings.TrimSpace(label); label == "" {
		label = strings.ReplaceAll(key, "_", " ")
	}
	if r := []rune(label); len(r) > 80 {
		label = string(r[:80]) + "…"
	}
	return label
}

// Local wraps a handler for a server on loopback: only the printed address
// is answered, and nothing is cached.
func Local(host string, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(r.Host, host) {
			http.Error(w, "Use the printed local address.", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		handler.ServeHTTP(w, r)
	})
}

// Coordinator is a Source for a game held in memory.
type Coordinator struct {
	C      *simulation.Coordinator
	Player string
	turns  int64
}

func (c *Coordinator) Scene() (simulation.Scene, error) {
	scene, err := c.C.Scene(c.Player)
	if err != nil {
		return scene, err
	}
	// Keep the fresh look used by the tile labels and approach references.
	text := scene.Text
	scene.Observation, err = c.C.Observe(c.Player)
	scene.Text = text // It goes with the scene's details (scene_text.go).
	return scene, err
}
func (c *Coordinator) Squares() (simulation.SquareView, error) { return c.C.Squares(c.Player) }
func (c *Coordinator) TownPlan() (simulation.TownPlan, error)  { return c.C.TownPlan(c.Player) }
func (c *Coordinator) Actions() ([]simulation.ActionOption, error) {
	return c.C.AvailableActions(c.Player)
}
func (c *Coordinator) Dialogue(listener string) ([]simulation.DialogueChoice, error) {
	return c.C.DialogueChoices(c.Player, listener)
}
func (c *Coordinator) Submit(p simulation.Proposal, _ string) simulation.Result {
	result := c.C.Submit(c.Player, p)
	if result.Status == "accepted" {
		c.turns++
	}
	return result
}
func (c *Coordinator) Turns() int64 { return c.turns }

// figureSet is tileset.json's figures for people, and the folder they're in.
func figureSet() (directory string, figures []string) {
	var set struct {
		Directory string   `json:"directory"`
		Figures   []string `json:"figures"`
	}
	data, err := bundled.ReadFile("assets/tileset.json")
	if err != nil || json.Unmarshal(data, &set) != nil {
		return "", nil
	}
	return set.Directory, set.Figures
}

// FigureCount is how many figures the map has for people (tileset.json's
// figures; tile-view.md, "Everyone's own figure").
func FigureCount() int {
	_, figures := figureSet()
	return len(figures)
}

// FigureImage is where the page finds figure n's picture, from 1, so the
// new-game menu can show each figure; "" if there's no such figure.
func FigureImage(n int) string {
	directory, figures := figureSet()
	if n < 1 || n > len(figures) {
		return ""
	}
	return "/" + directory + figures[n-1]
}

// Sound is something heard, with the words that say it.
type Sound struct {
	simulation.HeardSound
	Words string `json:"words"`
	Loops bool   `json:"loops,omitempty"` // It goes on for as long as it's heard.
}
