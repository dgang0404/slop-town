// SPDX-License-Identifier: GPL-3.0-or-later

// Command underslop serves the first-person game by itself, on this computer
// only. The arcade's machine in the main game takes over from it later
// (docs/plans/arcade-underslop.md, step 5).
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/underslop/maps"
	"github.com/dgang0404/slop-town/internal/underslop/page"
)

func main() {
	port := flag.Int("port", 8043, "local port (0 chooses a free port)")
	place := flag.String("map", maps.Names[0], "where to play: "+strings.Join(maps.Names, ", ")+`, or "room NAME" for the room with a slop of that name`)
	seed := flag.Int64("seed", 0, "the Underslop to make; the same seed always makes the same one (left out, a new one)")
	flag.Parse()
	given := false
	flag.Visit(func(f *flag.Flag) { given = given || f.Name == "seed" })
	if !given {
		*seed = rand.Int64N(1_000_000_000) // Short enough to type again.
	}
	if _, ok := maps.Named(*place, *seed); !ok {
		if who, ok := strings.CutPrefix(*place, "room "); ok {
			log.Fatalf("There's no slop called %q.", who)
		}
		log.Fatalf("There's no map called %q. Choose from: %s.", *place, strings.Join(maps.Names, ", "))
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: local(ln.Addr().String(), page.Handler(*place, *seed))}
	if *place == "underslop" {
		fmt.Printf("The Underslop, seed %d. To play this one again, add -seed %d.\n", *seed, *seed)
	}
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
