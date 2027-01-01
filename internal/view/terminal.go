// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Terminal joins the browser to the running game's input loop. The loop
// services map requests between keystrokes, while it owns the current scene.
type Terminal struct {
	Input chan TerminalInput
	Done  chan struct{}
	mu    sync.Mutex
	log   []byte
	end   int64
	style Style
	clock terminalClock
	asked time.Time // When a page last looked for more to print.
	tell  sync.Once
	told  chan struct{}     // Closed once a page has heard that the game is over.
	Saved bool              // The game has a save file, so leaving loses nothing. Set before the page is served.
	Form  func() *StartForm // What's asked before there's a town (start.go), or nil. Only the input loop touches it.
}

// Style is how the player has chosen to have the page: its font, its text size
// and whether its tips show.
type Style struct {
	Font  string `json:"font"`
	Size  string `json:"size"`
	Tips  string `json:"tips,omitempty"`  // "off" when they're hidden.
	Sound string `json:"sound,omitempty"` // "on" when the page plays the music.
	// The page's colours, and its terminal's with them: "" for the usual
	// kawaii, or kawaii-dark, dark, light, contrast, colour-blind or night.
	Palette string `json:"palette,omitempty"`
}

// A long command owns the town until the next prompt. The page can
// still read the latest observed time with the transcript, even in silence.
type terminalClock struct {
	ShiftTitle string `json:"shiftTitle,omitempty"`
	Turns      int64  `json:"turns"`
	Clock      string `json:"clock"`
	TimeOfDay  string `json:"time_of_day"`
	Weather    string `json:"weather,omitempty"`
}

func (t *Terminal) SetClock(turns int64, clock, part, weather, shift string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.clock = terminalClock{shift, turns, clock, part, weather}
}

func (t *Terminal) SetStyle(s Style) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.style = s
}

func (t *Terminal) Style() Style {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.style
}

type TerminalInput struct {
	Command   string
	DrawsLine bool
	Serve     func()
	Menu      chan<- []MenuItem // Asks for the choices Up and Down browse at the prompt now (docs/plans/terminal.md, step 2).
}

// MenuItem is one choice the terminal's Up and Down offer: how it reads, and
// the command it sends.
type MenuItem struct {
	Ink        string     `json:"ink,omitempty"` // The terminal colour for the button label.
	ShiftTitle string     `json:"shiftTitle,omitempty"`
	Reminder   string     `json:"reminder,omitempty"`
	Act        bool       `json:"act,omitempty"`
	Quick      bool       `json:"quick,omitempty"` // Wanted often: the page gives it a place of its own.
	Ends       string     `json:"ends,omitempty"`  // This ends an open question; here is the question, such as "Talking with Ana Kim".
	Label      string     `json:"label"`
	Value      string     `json:"value,omitempty"`
	Items      []MenuItem `json:"items,omitempty"` // A choice that opens to these.
	Of         string     `json:"of,omitempty"`    // The thing on the map it's about, by name; "you" for the character.
	Sure       string     `json:"sure,omitempty"`  // Asked above Items, when going on could be a mistake.
	Stay       bool       `json:"stay,omitempty"`  // Choosing it leaves the same list open, as a setting does.
	Ask        string     `json:"ask,omitempty"`   // What to type to finish the command, such as a letter: it follows Value.
	Back       string     `json:"back,omitempty"`  // On a word to flip: the command for the word before; Value gives the next.
}

func NewTerminal() *Terminal {
	return &Terminal{Input: make(chan TerminalInput), Done: make(chan struct{}), told: make(chan struct{})}
}

// End is the game over: it tells an open page, which asks again within the
// second, so quitting in the terminal shows there too. With no page
// open there's nobody to wait for.
func (t *Terminal) End() {
	close(t.Done)
	t.mu.Lock()
	open := time.Since(t.asked) < 3*time.Second
	t.mu.Unlock()
	if !open {
		return
	}
	select {
	case <-t.told:
	case <-time.After(1500 * time.Millisecond):
	}
}

// over reports whether the game has ended, to be told to a page.
func (t *Terminal) over() bool {
	select {
	case <-t.Done:
		return true
	default:
		return false
	}
}

// Only game output goes into scrollback. The physical editor draws separately.
var (
	ansiStyle  = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	textColour = regexp.MustCompile(`^\x1b\[(3[1-9]|9[1-7])m$`)
)

func (t *Terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	plain := ansiStyle.ReplaceAllFunc(p, func(code []byte) []byte {
		if textColour.Match(code) {
			return code // The page shows these (view.js).
		}
		return nil
	})
	t.log = append(t.log, plain...)
	t.end += int64(len(plain))
	const limit = 256 << 10
	if len(t.log) > limit {
		start := len(t.log) - limit/2
		if i := bytes.IndexByte(t.log[start:], '\n'); i >= 0 && start+i+1 < len(t.log) {
			start += i + 1
		}
		t.log = append([]byte(nil), t.log[start:]...)
	}
	return len(p), nil
}

func (t *Terminal) handler(game http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", game)
	mux.HandleFunc("GET /style", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(t.Style())
	})
	mux.HandleFunc("GET /terminal", func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		over := t.over()
		t.mu.Lock()
		t.asked = time.Now()
		start := t.end - int64(len(t.log))
		reset := after < start || after > t.end
		if reset {
			after = start
		}
		text, end, clock := string(t.log[after-start:]), t.end, t.clock
		t.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Progress terminalClock `json:"progress"`
			Text     string        `json:"text"`
			End      int64         `json:"end"`
			Reset    bool          `json:"reset"`
			Over     bool          `json:"over,omitempty"` // The game has been left.
		}{clock, text, end, reset, over})
		if over {
			t.tell.Do(func() { close(t.told) })
		}
	})
	mux.HandleFunc("POST /command", func(w http.ResponseWriter, r *http.Request) {
		var line string
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&line); err != nil || strings.TrimSpace(line) == "" || strings.IndexFunc(line, unicode.IsControl) >= 0 {
			http.Error(w, "Enter one game command.", 400)
			return
		}
		select {
		case t.Input <- TerminalInput{Command: line}:
			w.WriteHeader(http.StatusAccepted)
		case <-r.Context().Done():
		case <-t.Done:
			http.Error(w, "The game has ended.", 410)
		}
	})
	mux.HandleFunc("GET /start", t.startForm)
	mux.HandleFunc("GET /menu", func(w http.ResponseWriter, r *http.Request) {
		reply := make(chan []MenuItem, 1)
		select {
		case t.Input <- TerminalInput{Menu: reply}:
			items := <-reply
			if items == nil {
				items = []MenuItem{}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(items)
		case <-r.Context().Done():
		case <-t.Done:
			http.Error(w, "The game has ended.", http.StatusGone)
		}
	})
	for _, route := range []string{"GET /view", "GET /turns", "POST /turn"} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			done := make(chan struct{})
			select {
			case t.Input <- TerminalInput{DrawsLine: r.Method == "POST", Serve: func() { defer close(done); game.ServeHTTP(w, r) }}:
				<-done
			case <-r.Context().Done():
			case <-t.Done:
				http.Error(w, "The game has ended.", 410)
			}
		})
	}
	return mux
}
