// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/dgang0404/slop-town/internal/view"
	"github.com/dgang0404/slop-town/internal/view/listen"
)

// runListen opens a page with every sound and piece of music in the game on it,
// to hear them outside a game ("sloptown listen"). It serves until it's stopped.
func runListen(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sloptown listen", flag.ContinueOnError)
	flags.SetOutput(stderr)
	open := flags.Bool("open", true, "open the page in the browser")
	port := flags.Int("port", 8044, "the port it's on, or 0 for any")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port)) // Only this computer can reach it.
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	host := ln.Addr().String()
	fmt.Fprintf(stdout, "Have a listen at http://%s. Press Ctrl+C to stop.\n", host)
	if *open {
		if err := openBrowser("http://" + host); err != nil {
			fmt.Fprintln(stdout, "The browser wouldn't open by itself. Open that address in it.")
		}
	}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: view.Local(host, listen.Handler())}
	fmt.Fprintln(stderr, server.Serve(ln))
	return 1
}
