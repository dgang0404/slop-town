// SPDX-License-Identifier: GPL-3.0-or-later

// Command underslop serves the first-person game by itself, on this computer
// only. The arcade's machine in the main game takes over from it later
// (docs/plans/arcade-underslop.md, step 5).
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/dgang0404/slop-town/internal/underslop/page"
)

func main() {
	port := flag.Int("port", 8043, "local port (0 chooses a free port)")
	flag.Parse()
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: local(ln.Addr().String(), page.Handler())}
	fmt.Printf("Open http://%s to play. Press Ctrl+C to finish.\n", ln.Addr())
	log.Fatal(server.Serve(ln))
}

// local answers only to the printed address, so no other site can reach in
// under a name of its own.
func local(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "Use the printed local address.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
