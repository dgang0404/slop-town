# First graphical town view

Run `go run ./cmd/slopview -seed 42` from the repository root and open the local address it prints. The arrow keys and the four direction buttons walk one square. Space and the Wait button submit a wait. Refreshing the page looks at the same player again. Stopping the command ends the in-memory game. Use `-port 0` to let the OS choose an available port.

## What the viewer draws

[The Go command](../../cmd/slopview/main.go) starts the same easy, second-table village and content catalog as the terminal example. It binds the player to the in-memory coordinator, reads the initial observation with `Observe`, and submits version 1 move and wait proposals. Retrying a turn after a lost response uses the same request ID.

[The page](../../cmd/slopview/web/) receives the grid and text of that player's observation. It splits the padded grid into rows and squares. Every different symbol on a square gets its own icon, and a count shows how many times the observation repeated a symbol. A dark square is out of sight. Open ground uses a paving tile. The text grid uses the same open-ground symbol indoors and outdoors. Moving redraws the map from the returned observation. The map key, square labels and scene text explain what the player can see.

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

### Viewer fixes

- Around you lists the eggs seen in each container together, counts each kind, and keeps the order of the first sightings. The seed-42 coop sentence matches the terminal printout. Labels for people, the planter and the other nearby things still come from the observation.
- Each square divides its own space among its icons. The icon rows and count badges fit within the square at desktop and phone widths. Checked both in Chromium, including six different icons and a stack of twelve in one 40-pixel square, and egg sightings interleaved across two containers.
- Replaced the open-ground sprigs with tile 16,0 from the previously verified pack. Read the seed-42 base-game replay and compared all 868 lines with the printout. Vet, the command and storage tests, the full suite with the longer timeout, and the seed-42 smoke hash passed.

## Before merging, give the viewer observed squares

The first slice reads the terminal's map key. A wording or glyph change can therefore change what players see in the graphical client. Replace that dependency before adding action controls.

1. **Simulation.** The simulation agent owns the new public method alongside `Observe`. It uses the same actor observation and exposes square positions, whether each square is in sight, and what the character can see there. Each thing has a kind such as wall, door, person, planter, container or item, its visible state and its name as the character knows it. Keep hidden contents and unseen terrain private.
2. **Kinds and recognition.** Supply stable kinds for observed people, doors, containers, plants and items. Supply a more specific kind when the character can perceive it, such as a shop entrance, a known porter or an egg. An unfamiliar person can use the general person kind. The client should be able to draw a new pack's item using the general item tile.
3. **Viewer.** Use the same structured projection for the initial look and after a turn. Key the tileset by stable kinds and visible states. Keep art paths, colours and layout in `cmd/slopview`. The terminal can keep its own map key.
4. **Acceptance.** Change the text map in a test and confirm that the graphical tiles stay the same. Check an unseen square, a closed container with contents, several things sharing a square, a changed door state and a retried turn. Compare the player's text and visible targets with the terminal run.

Keep using the text grid until the public method lands on `main`. Then switch the viewer to that method and remove its glyph parsing and symbol-based tileset keys.

## Actions after the map change

| Order | Control | Where the behaviour comes from |
| --- | --- | --- |
| 1 | Walk to | Offer the player's current approach targets from `AvailableActions`. Submit `ActionApproach` with the chosen reference. |
| 2 | Go into | Offer the destinations the simulation makes available. Submit `ActionGoInto` for the selected destination. |
| 3 | Go home | Submit `ActionGoHome` when offered. For all three journeys, take each further step only while the coordinator returns `ContinueWalk`. Show the updated view when travel pauses or finishes. |
| 4 | Talk | Let the player choose an available listener. Show the words from `DialogueChoices` and submit the selected speech through the coordinator. Refresh the choices after the reply. |

Saved games are outside this first slice.
