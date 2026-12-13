// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// The map beside the terminal (sloptown town -play -view). The same game
// shows on a local web page drawn in tiles (internal/view): the page follows
// what's typed here, and a turn taken on the page plays here too, printed
// like a typed one, so the terminal's scrollback stays the whole record.

const mapPort = 8042 // Tried first, so the address stays the same between games; any free port if it's taken.

type mapSource struct {
	scope  simulation.Scope
	player string
	town   func() *simulation.Town
	act    func(townCommand) (simulation.Result, error) // Without the lock: the page's handler holds it.
	out    io.Writer
	turns  *int64
	read   *mapRead // The town as last read, for the turn it was read on: a save is read once a turn.
}

type mapRead struct {
	town  *simulation.Town
	turns int64
}

func (m mapSource) live() (*simulation.Town, error) {
	if m.read.town != nil && m.read.turns == *m.turns {
		return m.read.town, nil
	}
	b := m.town()
	if b == nil {
		return nil, errors.New("the game isn't readable")
	}
	*m.read = mapRead{town: b, turns: *m.turns}
	return b, nil
}

func (m mapSource) Observe() (simulation.Observation, error) {
	b, err := m.live()
	if err != nil {
		return simulation.Observation{}, err
	}
	return b.Observe(m.scope, m.player)
}

func (m mapSource) Squares() (simulation.SquareView, error) {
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
	b, err := m.live()
	if err != nil {
		return nil, err
	}
	return b.AvailableActions(m.scope, m.player)
}

func (m mapSource) Dialogue(listener string) ([]simulation.DialogueChoice, error) {
	b, err := m.live()
	if err != nil {
		return nil, err
	}
	return b.DialogueChoices(m.scope, m.player, listener)
}

// Submit plays the page's turn through the terminal, so it's narrated there.
func (m mapSource) Submit(p simulation.Proposal, label string) simulation.Result {
	fmt.Fprintf(m.out, "\n> %s (on the map)\n", label)
	result, err := m.act(townCommand{Proposal: p})
	if err != nil {
		return simulation.Result{Status: "rejected", Message: err.Error()}
	}
	if result.Status != "accepted" && result.Message != "" {
		fmt.Fprintln(m.out, result.Message)
	}
	return result
}

func (m mapSource) Turns() int64 { return *m.turns }

// serveMap starts the page for this game and wraps act so the page and the
// terminal take turns one at a time. It returns the page's address.
func serveMap(s *townSession, scope simulation.Scope, out io.Writer) (string, error) {
	var turns sync.Mutex
	count := new(int64)
	inner := s.act
	s.act = func(cmd townCommand) (simulation.Result, error) {
		turns.Lock()
		defer turns.Unlock()
		result, err := inner(cmd)
		if err == nil && result.Status == "accepted" {
			*count++
		}
		return result, err
	}
	counted := func(cmd townCommand) (simulation.Result, error) { // Under the page's lock already.
		result, err := inner(cmd)
		if err == nil && result.Status == "accepted" {
			*count++
		}
		return result, err
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", mapPort))
	if err != nil {
		if ln, err = net.Listen("tcp4", "127.0.0.1:0"); err != nil {
			return "", err
		}
	}
	host := ln.Addr().String()
	src := mapSource{scope: scope, player: s.player, town: s.liveTown, act: counted, out: out, turns: count, read: &mapRead{}}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: view.Local(host, view.Handler(src, scope, &turns))}
	go server.Serve(ln)
	return "http://" + host, nil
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
