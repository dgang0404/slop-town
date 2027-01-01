// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// The map beside the terminal (sloptown town -play -view). The same game
// shows on a local web page drawn in tiles (internal/view): the page follows
// what's typed here, and a turn taken on the page plays here too, printed
// like a typed one, so the terminal's scrollback stays the whole record.

const mapPort = 8042 // Tried first, so the address stays the same between games; any free port if it's taken.

// When a TTY supplies its own line echo, the game cannot see its draft.
// Keep browser output live and release the physical copy after Enter.
type mapOutput struct {
	sport *simulation.CombatSport
	*view.Terminal
	shiftTitle string // Current plan step, sent with each minute between menu requests.
	physical   io.Writer
	plain      bool // The terminal takes no colours, though the page does (paint.go).
	hold       bool
	pending    bytes.Buffer
	turning    func()                        // Before a turn on the page, while the terminal waits for a line (play.go).
	turned     func(simulation.Result)       // After one.
	music      func() []simulation.HeardSong // What can be heard, or nil (songs.go).
	sounds     func(int64) []view.Sound      // What else can be, or nil (town_sounds.go).
	arcade     *jobArcade                    // The job arcade, while it's open: the page draws its game (job_arcade.go).
	drawn      int64                         // Moves made in it. They take no turn, but the page has to draw them.
}

func (o *mapOutput) Write(p []byte) (int, error) {
	o.Terminal.Write(p)
	n := len(p)
	if o.plain {
		p = ansi.ReplaceAll(p, nil)
	}
	if o.hold {
		o.pending.Write(p)
		return n, nil
	}
	if _, err := o.physical.Write(p); err != nil {
		return 0, err
	}
	return n, nil
}

func (o *mapOutput) flush() {
	o.hold = false
	o.pending.WriteTo(o.physical)
}

type mapSource struct {
	dialogue func(string) ([]simulation.DialogueChoice, error)
	scope    simulation.Scope
	terminal *view.Terminal
	web      *mapOutput
	scene    *simulation.Scene
	player   string
	town     func() *simulation.Town
	act      func(townCommand) (simulation.Result, error) // Called on the terminal input loop.
	out      io.Writer
	turns    *int64
	mouse    *mouseSetting
	slots    *slotBraces
	clock    *clockSetting
	figure   func() int // The player's own figure (figure.go).
	read     *mapRead   // The town as last read, for the turn it was read on: a save is read once a turn.
}

type mapRead struct {
	town  *simulation.Town
	turns int64
	walk  walkStep
}

// walkStep is a walk the page takes a step at a time, each step a turn of its
// own. It's one command all the same, and told as one, as the terminal does.
type walkStep struct {
	action simulation.ActionKind
	target string
	turns  int64 // The turns played when it paused, so nothing has come between.
}

func (m mapSource) live() (*simulation.Town, error) {
	if m.read.town != nil && m.read.turns == *m.turns {
		return m.read.town, nil
	}
	b := m.town()
	if b == nil {
		return nil, errors.New("the game isn't readable")
	}
	m.read.town, m.read.turns = b, *m.turns
	return b, nil
}

func (m mapSource) Terminal() *view.Terminal { return m.terminal }

func (m mapSource) Scene() (simulation.Scene, error) {
	b, err := m.live()
	if err != nil {
		return simulation.Scene{}, err
	}
	obs, err := b.Observe(m.scope, m.player)
	if m.scene.Text != "" {
		obs.Text = m.clock.words(m.scene.Text) // As the terminal tells it, with the details that go with it.
	}
	game := b.SeatedGame(m.player)
	if m.web != nil && m.web.arcade != nil {
		game = m.web.arcade.board()
	}
	var music []simulation.HeardSong
	if m.web != nil && m.web.music != nil {
		music = m.web.music()
	}
	return simulation.Scene{Observation: obs, NamedText: m.clock.words(m.scene.NamedText), Details: m.scene.Details, Clock: m.clock.words(m.scene.Clock), TimeOfDay: m.scene.TimeOfDay, Game: game,
		Self: simulation.ObserverDetail{Weather: m.scene.Self.Weather}, You: m.scene.You, // The top line of the page.
		Things: b.Collection(m.player), Music: music}, err
}

func (m mapSource) FightAndTravel() (string, bool, bool) {
	if m.web != nil && m.web.sport != nil {
		_, _, self := m.web.sport.Standing()
		return "Practice · " + self, false, false
	}

	b, err := m.live()
	if err != nil || m.scene == nil {
		return "", false, false
	}
	return b.FightAndTravel(*m.scene)
}

func (m mapSource) Squares() (simulation.SquareView, error) {
	if m.web != nil && m.web.sport != nil {
		return m.web.sport.Squares()
	}

	b, err := m.live()
	if err != nil {
		return simulation.SquareView{}, err
	}
	return b.Squares(m.scope, m.player)
}

func (m mapSource) TownPlan() (simulation.TownPlan, error) {
	b, err := m.live()
	if err != nil {
		return simulation.TownPlan{}, err
	}
	return b.TownPlan(m.player)
}

func (m mapSource) Actions() ([]simulation.ActionOption, error) {
	if m.web != nil && m.web.sport != nil {
		return nil, nil
	}

	b, err := m.live()
	if err != nil {
		return nil, err
	}
	return b.AvailableActions(m.scope, m.player)
}

func (m mapSource) Dialogue(listener string) ([]simulation.DialogueChoice, error) {
	if m.dialogue != nil {
		choices, err := m.dialogue(listener)
		return m.clock.dialogue(choices), err
	}
	b, err := m.live()
	if err != nil {
		return nil, err
	}
	choices, err := b.DialogueChoices(m.scope, m.player, listener)
	return m.clock.dialogue(choices), err
}

// Submit plays the page's turn through the terminal, so it's narrated there.
func (m mapSource) Submit(p simulation.Proposal, label string) simulation.Result {
	if m.web != nil && m.web.sport != nil {
		return simulation.Result{Status: "rejected", Message: "Use the match buttons or leave combat sports first."}
	}

	if m.web != nil && m.web.turning != nil {
		m.web.turning()
	}
	step := walkStep{p.Action, p.Args.Target, *m.turns}
	continuing := m.read.walk == step
	m.read.walk = walkStep{}
	if !continuing {
		fmt.Fprintf(m.out, "\n> %s (on the map)\n", label)
	}
	result, err := m.act(townCommand{Proposal: p, target: promptChoice{ref: p.Args.Target}, continuation: continuing})
	if err != nil {
		return simulation.Result{Status: "rejected", Message: err.Error()}
	}
	if m.web != nil && m.web.turned != nil {
		m.web.turned(result)
	}
	if result.ContinueWalk {
		step.turns = *m.turns
		m.read.walk = step
	}
	if result.Status != "accepted" && result.Message != "" {
		fmt.Fprintln(m.out, result.Message)
	}
	return result
}

// Mouse reports whether the page's map answers the mouse (mouse.go).
// Mark puts {} round the slotted words, while they are shown (slots.go).
func (m mapSource) Mark(text string) string { return m.slots.mark(text) }

// Figure is the player's own figure on the map, from 1, or 0 for the seed's.
func (m mapSource) Figure() int {
	if m.figure == nil {
		return 0
	}
	return m.figure()
}

// Sounds is what can be heard round the player.
func (m mapSource) Sounds() []view.Sound {
	if m.web == nil || m.web.sounds == nil {
		return nil
	}
	return m.web.sounds(*m.turns)
}

func (m mapSource) Mouse() bool {
	if m.web != nil && m.web.sport != nil {
		return false
	}
	return m.mouse == nil || m.mouse.page
}

func (m mapSource) Turns() int64 {
	if m.web != nil {
		return *m.turns + m.web.drawn
	}
	return *m.turns
}

// mapServer is the page's server. It's up before the town is made, showing
// the new-game screen, and takes the game once it begins.
type mapServer struct {
	address, host string
	terminal      *view.Terminal
	server        *http.Server
	page          atomic.Pointer[http.Handler]
}

func startMap(terminal *view.Terminal) (*mapServer, error) {
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", mapPort))
	if err != nil {
		if ln, err = net.Listen("tcp4", "127.0.0.1:0"); err != nil {
			return nil, err
		}
	}
	m := &mapServer{host: ln.Addr().String(), terminal: terminal}
	m.address = "http://" + m.host
	m.show(view.StartHandler(terminal))
	// Only this computer can reach the page, and a request waits for its turn: a
	// long wait in a full town takes longer than any limit worth setting.
	m.server = &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		(*m.page.Load()).ServeHTTP(w, r)
	})}
	go m.server.Serve(ln)
	return m, nil
}

func (m *mapServer) show(page http.Handler) {
	page = view.Local(m.host, page)
	m.page.Store(&page)
}

func (m *mapServer) stop() {
	m.terminal.End()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := m.server.Shutdown(ctx); err != nil {
		m.server.Close()
	}
}

// play gives the page this game and wraps act so the page and the terminal
// take turns one at a time.
func (m *mapServer) play(s *townSession, scope simulation.Scope, out io.Writer, scene *simulation.Scene) {
	var turns sync.Mutex
	count := new(int64)
	// A different save needs a fresh view even at the same game time.
	s.refreshMap = func() {
		*count++
		s.web.SetClock(*count+s.web.drawn, s.clock.words(scene.Clock), scene.TimeOfDay, scene.Self.Weather, s.web.shiftTitle)
	}
	inner := s.act
	s.act = func(cmd townCommand) (simulation.Result, error) {
		result, err := inner(cmd)
		if err == nil && result.Status == "accepted" {
			s.refreshMap()
		}
		return result, err
	}
	s.web.Terminal.Saved = s.kept()
	src := mapSource{dialogue: s.dialogue, scope: scope, player: s.player, scene: scene, terminal: s.web.Terminal, web: s.web, town: s.liveTown, act: s.act, out: out, mouse: s.mouse, slots: s.braces, clock: s.clock, figure: s.figure, turns: count, read: &mapRead{}}
	m.show(view.Handler(src, scope, &turns))
}

// openBrowser opens the map in the player's web browser, without waiting.
func openBrowser(address string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", address)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // Not left behind as a zombie.
	return nil
}
