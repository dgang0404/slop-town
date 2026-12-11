# First graphical town view

Run `go run ./cmd/slopview -seed 42` from the repository root and open the local address it prints. The arrow keys and the four direction buttons walk one square. Space and the Wait button submit a wait. Refreshing the page looks at the same player again. Stopping the command ends the in-memory game. Use `-port 0` to let the OS choose an available port.

## What the viewer draws

[The Go command](../../cmd/slopview/main.go) starts the same easy, second-table village and content catalog as the terminal example. It binds the player to the in-memory coordinator, reads the initial observation with `Observe`, and submits version 1 move and wait proposals. Retrying a turn after a lost response uses the same request ID.

[The page](../../cmd/slopview/web/) receives the grid and text of that player's observation. It splits the padded grid into rows and squares. Every different symbol on a square gets its own icon, and a count shows how many times the observation repeated a symbol. A dark square is out of sight. Moving redraws the map from the returned observation. The map key, square labels and scene text explain what the player can see.

A browser page keeps keyboard and touch controls in one client and works with a free, open-source browser such as Chromium. Go serves the embedded page and art on loopback using its BSD-licensed standard library. There is no graphics dependency to install and play works offline. [Go licence](https://go.dev/LICENSE) · [Chromium licence](https://chromium.googlesource.com/chromium/src/+/HEAD/LICENSE)

## Art

Kenney's 1-Bit Pack 1.1 supplies the tiles. Its enclosed licence was checked on 11 December 2026 and dedicates the art to the public domain under CC0 1.0. The pack directory holds the 16 × 16 crops, the licence as supplied and the download record. The page's Art credits button shows the bundled credits. [Pack and source record](../../cmd/slopview/assets/tiles/kenney-1bit/SOURCE.md) · [Credits](../../cmd/slopview/assets/credits.txt)

To replace the pack, put the new PNGs and their licence and source note in their own folder under `cmd/slopview/assets/tiles/`. Update the directory, image names, labels and tints in the tileset, update the credits, and rebuild. The page uses each PNG's alpha channel for its silhouette. [Tileset](../../cmd/slopview/assets/tileset.json)

## Checks on 11 December 2026

- `go vet ./...` and `go test ./cmd/... ./internal/storage/...` passed.
- The default ten-minute package timeout in `go test ./...` expired during `TestTheLargestTown`. All packages passed with `GOMAXPROCS=4 GOGC=250 go test -json -timeout 60m ./...`. The simulation package took 27 minutes 17 seconds.
- Checked all 13 symbol mappings against their 16 × 16 PNGs and compared the bundled licence byte for byte with the pack archive.
- Played the seed-42 village in Chromium. Walked south onto the phone, waited with Space and walked north with the on-screen control. The player and phone shared the square. The opening map also showed two people together and a pile of twelve thing symbols beside a box. Checked the map key, art credits, desktop and 375-pixel layouts. All page requests stayed local.
- Replayed and read the base-game printout. All 868 lines of game output matched the recorded run. [Base-game printout](../printouts/town-42-base-game.md)
- The SQLite fixture printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Scope still open

This slice supports walking and waiting in a fresh village. Saved games and controls for actions such as opening doors and talking are future work. The existing observation supplies everything needed for this slice. No owner decision is pending.
