# First graphical town view

Run `go run ./cmd/slopview -seed 42` from the repository root and open the local address it prints. For the seed-28 mystery village, run `go run ./cmd/slopview -seed 28 -mod murder-mystery`. The arrow keys and the four direction buttons walk one square. Space and the Wait button submit a wait. Refreshing the page looks at the same player again. Stopping the command ends the in-memory game. Use `-port 0` to let the OS choose an available port.

## What the viewer draws

[The Go command](../../cmd/slopview/main.go) starts the same easy, second-table village and content catalog as the terminal example. It binds the player to the in-memory coordinator, reads the initial observation with `Observe`, and submits version 1 proposals for movement, waiting, travel and speech. Retrying a turn after a lost response uses the same request ID.

[The page](../../internal/view/web/) draws the rows from `Coordinator.Squares(player)`. Unseen squares are dark. Visible floor uses paving and visible walls use brick. Things share their observed square, including the contents of open containers. Carried things stay off the map. The player is marked by the actor detail `you`. The Around you panel reads the observation text.

A browser page keeps keyboard and touch controls in one client and works with a free, open-source browser such as Chromium. Go serves the embedded page and art on loopback using its BSD-licensed standard library. There is no graphics dependency to install and play works offline. [Go licence](https://go.dev/LICENSE) · [Chromium licence](https://chromium.googlesource.com/chromium/src/+/HEAD/LICENSE)

## Art

Kenney's 1-Bit Pack 1.1 supplies the tiles. Its enclosed licence was checked on 11 December 2026 and dedicates the art to the public domain under CC0 1.0. The pack directory holds the 16 × 16 crops, the licence as supplied and the download record. The page's Art credits button shows the bundled credits. [Pack and source record](../../internal/view/assets/tiles/kenney-1bit/SOURCE.md) · [Credits](../../internal/view/assets/credits.txt)

To replace the pack, put the new PNGs and their licence and source note in their own folder under `internal/view/assets/tiles/`. Update the directory, image names, labels and tints in the tileset, update the credits, and rebuild. The page uses each PNG's alpha channel for its silhouette. [Tileset](../../internal/view/assets/tileset.json)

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

## Switch to structured squares

The viewer uses the public projection introduced on main in `45a1d94`. A look and each accepted proposal, including a retry, read fresh squares and text. The local server keeps both reads together with the turn so another tab cannot advance the town between them. The HTTP response contains the structured view and text. The page has no text-map parser.

The tileset looks up kind and detail first, then kind and state, then the general kind. An unlisted kind uses the general item tile. Eggs and food have distinct art, and open doors and containers differ from closed ones. Each tile type gets one icon per square. Counts above twelve show `12+`. Square labels include names from the observation.

Checked the seed-42 coop, movement and waiting in Chromium. A browser fixture with 80 eggs, an open door, a new item kind, an unseen square and a conflicting text grid drew only the observed squares. The Go handler test compares the full map with an independent coordinator and retries an earlier move after a wait. The base-game printout on the integrated main revision matched all 864 lines. The seed-42 fixture hash matched the value recorded above. Vet, the command and storage tests, and the full Go suite with a 60-minute package timeout passed.

## Actions in the viewer

| Order | Control | Where the behaviour comes from |
| --- | --- | --- |
| 1 | Walk to | Offer the player's current approach targets from `AvailableActions`. Submit `ActionApproach` with the chosen reference. |
| 2 | Go into | Offer the destinations the simulation makes available. Submit `ActionGoInto` for the selected destination. |
| 3 | Go home | Submit `ActionGoHome` when offered. For all three journeys, take each further step only while the coordinator returns `ContinueWalk`. Show the updated view when travel pauses or finishes. |
| 4 | Talk | Let the player choose an available listener. Show the words from `DialogueChoices` and submit the selected speech through the coordinator. Refresh the choices after the reply. |

The Actions panel refreshes after each turn. A journey submits one step at a time with a new request ID. Stop walking ends the trip after the in-flight step. If someone comes up to talk, the viewer displays their message and opens their available lines. It puts the line matching `TalkAbout` first. A spoken line displays the reply and refreshes the conversation while the listener is available.

## Graveyard art

The same CC0 pack supplies two sideways figures for `lying_still` and `laid_out`, open and closed gate tiles, a headstone and grass. The gate and grave use their observed kinds and names. The viewer draws outdoor ground when the player's location line reads “You are in the graveyard.” Unseen squares remain dark. [Crop coordinates and transformations](../../internal/view/assets/tiles/kenney-1bit/SOURCE.md)

**Request for the simulation agent.** A perceived place kind on the square view would let the viewer select graveyard ground across changes in location wording. A gate detail and a grave detail would likewise support renamed objects. The current viewer uses only the player's observations for these choices.

*Answered on main (11 December 2026):* `SquareView.place` gives the place's kind (`street`, `home`, a business's kind such as `graveyard`, or `inside`), and the details `gate` and `grave` mark the graveyard's gate and a grave. The viewer uses them now (19 December 2026).

## Action and art checks

Played the seed-28 mystery village in Chromium. The salesperson replied to “Hello.” and the conversation menu refreshed. Walk to reached the clerk in two steps. From the opening street, Go into reached the confectionery in three steps and Go home reached the living room in three. Tested the seeker's preferred reply against live dialogue choices using an injected seeker result. A browser fixture checked automatic menu opening and all six new art cases, including that unseen ground stays dark.

Replayed and read the seed-42 base game (864 lines) and seed-28 funeral (247 lines). Both matched their recorded output. The funeral showed the graveyard arrival, the body laid out, burial and the named grave. Vet, the command tests and both passes of `sh scripts/check-smoke.sh` succeeded.

Saved games were outside this first slice. They can be saved and continued from the page's menu now ([terminal](terminal.md)).

## The map beside the terminal (12 December 2026)

The owner asked for the art to be part of the terminal game, not a second game. `sloptown town -play -view` now plays one game in two windows:
- **One game.** The terminal starts as usual, with any town size, difficulty, save or mod. It also serves the map page for that same game, on 127.0.0.1, port 8042 if it's free, otherwise any free port. It prints the address before the first command.
- **The map follows the terminal.** The page asks once a second whether a turn was played, and redraws when one was.
- **The terminal records the map.** A turn taken on the page is played through the terminal and printed there like a typed one, headed by what the page did: `> go home (on the map)`. The scrollback stays the whole record.
- **One turn at a time.** The page and the terminal share one lock, so a turn from each never interleaves. A look and its map always come from the same moment.

The page, its art and its handler moved from `cmd/slopview` to `internal/view`, so the terminal and the stand-alone viewer share them. The stand-alone viewer (`go run ./cmd/slopview`) still starts its own village as before. The page reads a saved town once a turn.

Checks: every printout replays exactly. `TestTheMapFollowsTheTerminal` plays a turn on the map, checks it's printed in the terminal, then plays a typed turn and checks the map's count follows. The viewer's own tests passed in `internal/view`. On a large saved town (seed 42), the page answered in under 0.1 s, a turn from the page took about 0.3 s, and the terminal printed it with the usual narration.

*Built since: the grouped list, the clock, and on 19 December 2026 a line under "Around you" for how the character is and what they carry.* Not yet, when this was written: the Walk to list names each egg separately, so the large town's coop fills it with eggs. A list grouped by name, and showing the page's clock and the player's own state, would read better. After the owner first tried it and saw only the terminal, the map opens in the web browser by itself when the game is played in a real terminal (`xdg-open`, `open`, or the Windows equivalent). With `-echo`, or when output goes to a file, it only prints the address.

## A small map of the town (13 December 2026)

The owner asked for a small map of the town beside the tile map, so the player can see where they are in town. It's the "Town" panel at the top of the right-hand column.

- **Changed on 19 December 2026 (C4):** only places the character has been into are shown, numbered as on the town map ([travel](travel.md)). What follows is how it was first built.
- **What it shows.** The town as a resident knows it: the streets, the workplace, every business (hover over one for its name), the houses, with only the player's own marked, and where the player is. Indoors, "you" is shown at the door of the place they're in. Nobody else is shown, and nothing says who lives in the other houses: those are things to find out by looking.
- **Who owns what.** The simulation builds the plan as data, `TownPlan` in `internal/simulation/town_plan.go`: rows of street and indoor squares, named places, street names, and the character's spot. `internal/view` sends it with every view, and `view.js` draws it as a small SVG.
- **Side streets.** Each side street is a floor of its own, and two can open a row apart. So the plan stretches the main street to give each side street three rows of its own: a sketch of how the streets join, not a survey. Houses and shops are marked at their front doors, so the two sides of a street stay apart.

Checks:
- `TestTheTownPlan` (simulation) checks that every place is on a street square, only the player's home is named, and the player is on the plan, for a town and a large town.
- `TestTheTownPlanOnThePage` (view) checks that the page's plan is the character's own, for a large town on seed 42: 11 shops named, 97 houses and one home of the player's.
- `go vet ./...` passed, and the view and terminal tests passed.
- The large town on seed 42 was played with `-view` and screenshotted in headless Chrome, at the workplace and after `go into the café`. The marker moved to the café's door on its side street.
- The terminal's output doesn't change, so the printouts don't need replaying.


## Page tidy-ups

The shared game now has a browser command line and scrollback beside the tile map, Town map and actions. Text entered there goes through the running terminal's input loop, including commands that take no time and numbered answers to questions. Completed commands and game narration from both windows appear in the transcript. Up and Down recall commands typed in the browser. Reloading the page picks up recent scrollback.

The desktop layout uses the available window height. On a phone, Maps, Actions and Terminal switch panels while keeping the command draft. The full browser command line is part of `sloptown town -play -view`. The standalone village uses the same maps, clock and actions. The small map's accessible name includes the character's observed location, including the street name when known. Space activates a focused button, and typing or recalling a command leaves the movement shortcuts idle.

Walk to shows each observed name once, with a count and the first observed reference. The terminal bridge passes that reference through to the game. The clock uses the same clock and time-of-day fields as the player's `time` command and stays hidden when the scene supplies neither.

The terminal input loop services a page turn between keystrokes and redraws the current draft or highlighted menu choice after the narration. The town preview hands its opening command to play separately so the interactive editor can keep using the terminal. Checked this on a controlling pseudo-terminal with a partial `time` command, a highlighted arrow-menu choice and a browser `help` command during typing.

Played the seed-42 large town with `-play -town large -second-table -seed 42 -view`. This revision requires `-second-table` for a sized town. Checked the page in Chrome at 1500 × 770 and at widths of 699, 375 and 320 pixels. The page stayed within each viewport, and the narrow panels were reachable. The opening coop's 161 eggs occupied ten Walk to choices. The clock read 7:00 in the early morning, advanced to 7:01 after a wait, and the Town map identified Honeysuckle Row.

Also tested a TTY with operating-system echo and no controlling terminal for the arrow-key editor. In that mode the browser shows its turns immediately and the physical terminal prints the queued narration after Enter. The two halves of a typed command stayed together.

In Chrome, a browser command read the clock, a grouped Walk to targeted an observed egg, and a numbered dialogue choice got a reply from the porter. The standalone village identified its single street by name and Space on the focused south button walked south. The seed-42 README smoke command produced the expected hash twice. All 882 lines of the base-game replay matched the recorded printout byte for byte.

`go vet ./...` passed. The view and terminal tests passed with `go test -timeout=45m ./internal/view/ ./cmd/sloptown/ ./cmd/slopview/`. The standalone command has no Go tests and was also checked live in Chrome.

### Two fixes while the page agent was on a break (13 December 2026)

- **A stopped game flooded the console.** When the game was closed in the terminal, the page went on asking for `/turns` and `/terminal` every 0.7 seconds, and the browser logged thousands of failed requests. Now it says once that the game isn't answering, then looks again after 1, 2, 4, 8 and 15 seconds. After six failures it stops and shows a Reconnect button. Tested with headless Chrome by stopping the game under an open page: 5 requests in the next 25 seconds, where there had been about 70, and the message showed.
- **The Actions menus stuck on a choice.** A menu choice made while a turn was still going, or after one had failed, was ignored but stayed shown (for example "prep bench"). Each menu now goes back to its title at once and says why nothing happened. Tested by choosing from "Walk to…" on the live page: the menu showed its title again.

`go test ./internal/view/` and `go vet` passed.


## No banner while playing (13 December 2026)

The owner's decision: the game's name isn't shown on the page while playing. "Slop Town" stays as the browser tab's title. The top bar keeps just the clock and a smaller Art credits button, which gives the panels about 40 pixels more. Checked in headless Chrome at 1300 and 420 pixels wide; `go test ./internal/view/` passed.

## Everything seen gets a tile (owner, 22 December 2026)

The owner: some people will play mainly on the map, with WASD and the mouse, and use the terminal only to read. So what the character notices must show on the map, not only in the words. The owner saw a fox and no tile appeared, and bugs and small things leave nothing behind. Four changes, built in this order (roadmap step 9, started 22 December 2026):

1. **Sightings on the map.** An animal or a bug the character has seen shows on the square where they saw it, for as long as the sighting lasts, then goes. Only what this character noticed: a missed roll shows nothing, and a good roll on look closer can bring up a tile that wasn't there. The simulation still reasons about places; the square is just where it was seen. Townsfolk see by the same rules; only the player's map draws it.
2. **What you drop or let go stays visible.** A dropped item already shows. A bug let go shows on its square until it wanders off; a caught bug shows while held or set down in its jar.
3. **Pictures for more kinds.** Stairs (up and down), animals by kind (fox, bird, cat and the rest), bugs, and the main kinds of items, not one picture for every item. New art is free/open, like the rest.
4. **A bigger map.** Zoom in and out, a larger view of the floor, and more of the town in view, for players who live on the map.

### Each fixed thing its own picture (owner, 22 December 2026)

The simulation tells the map what each fixed thing is in a plain word (`look` on a seen thing: toilet, washstand, table, seat, picture, bedside, station, counter, supplies, cupboard, wardrobe, pantry, coop, stand, stage), worked out from the thing's id (`internal/simulation/thing_looks.go`), never how it looks. The page picks a picture by kind and that word (`bench.toilet`, `container.coop`), and falls back to the kind's own picture. Before this, the sink, the armchair and the loo were all a bench, and the cupboard, the coop and the food basket all a box. Checked live in headless Chrome: a home (washstand, bed, seat, toilet, cupboard), the street (coop, stall) and a school (work station, phone, washstand, toilet, cupboard). Trees, bushes and flowers out of doors (owner, 22 December 2026, by the question tool: real things, seeded): a new kind of thing, `plant` (`internal/simulation/scenery.go`), seeded on the street's pavements and its square or green, never on or beside a doorway, about one free square in five (the walk itself only the odd tub of flowers). Each is named from 452 words by climate (cold, temperate, hot, dry, wet; 30 or so trees, 25 bushes and 25 to 50 flowers each), with a few by era, and has a close look of its own. They're seen, on the map and in what's near, and looked at like anything else, but not told at every step. A town has no climate yet, so it was temperate until the new-game menu offered Climate (built 23 December 2026, roadmap step 5); the `climate` word tag works. A game begun before them gets the same ones when it's opened. Checked live: a gorse bush, a bed of lavender, a tub of snapdragons and a clump of daisies on Honeysuckle Row.

### Sneakers on the map (owner, 22 December 2026)

With the waves pack's sneaking ([mods](mods.md), "Sneaking past slops in the waves"), the map draws people by what its viewer has noticed: a sneaker you haven't noticed isn't drawn, one you're suspicious of is drawn see-through, and once you've noticed them or been hit they're drawn plainly. Your own figure is drawn faded while you sneak unseen, with an eye beside the map (shut, half open, open) for how noticed you are. The page only ever draws what the character perceives, so this is the simulation saying who is noticed and how well; the page draws three strengths of a figure.

### Everyone's own figure (owner, 22 December 2026)

The tile set has about 24 ordinary-looking people (CC0, the same pack). Each townsperson gets one by the seed, so the map isn't a crowd of the same figure. The player picks theirs in the new-game menu and can change it later with a setting (chosen by the question tool); the choice is kept in the save. Armoured, magical and bony figures are left for packs.

### Built, 22 December 2026

Changes 1 and 3, first part: an animal seen stands on a seeded square near whoever saw it, for as long as the watch lasts (`sightings.go`), and a bug seen shows on the finder's square while it lingers; neither shows once it's gone, and a missed look shows nothing. Stairs show at their foot (up) and head (down). Clicking a seen animal offers to keep watching, a bug to catch it, and the stairs you stand on to go up or down; from further off a click on stairs walks there. Pictures for the fox, the sparrow and pigeon, the squirrel, any other animal, bugs, and stairs up and down, cropped from the same CC0 sheet (its checksum checked again). Tests: `TestSightingsShowOnTheMap`; the view, terminal and map tests passed.

Everyone's own figure, built the same day: 24 ordinary people from the same CC0 sheet, listed under `figures` in tileset.json. The page picks each person's by their ref, and the player's by their choice: `figure` says which you are, `figure 7` picks one, `figure seed` gives it back to the seed. Also in Settings and the new-game menu ("Your figure on the map"). The choice is the save's own, in storage's view settings, never the town's, so the simulation doesn't see it. Tests: `TestYourOwnFigure`, `TestViewSettingsAreKeptInTheSave`. The new-game menu on the page shows each figure's picture beside its number, drawn in your colour (the owner found the numbers alone told players nothing, 22 December 2026); the terminal still names them by number. Test: `TestTheMenuShowsEachFigure`; checked live in headless Chrome: all 24 pictures loaded.

Change 2, first part, built the same day: a bug let go lingers where it was let go for the 1 to 4 minutes a bug just found does, so it shows on the map and can be caught again; the same for townsfolk. Test: `TestABugLetGoStaysOnTheMap`. Still to come: a caught bug shown while held or set down in its jar.

Change 4, built the same day: zoom out and in (− and + by the map, or the keys − and + on the map; half size to two and a half times), and **Big map**, which gives the map most of the page and drops the small town map, in every layout (with the terminal, the game window, or both). The browser remembers both; they're how the page is shown, not part of the game. Checked live in headless Chrome on a new village (seed 42): the map drew, zoom went to 1.5, the big map gave the map 850 of 1,500 pixels across and the full height, `figure 3` drew the third figure, and the page showed no error.

### Things people carry, each by what it is (22 December 2026)

Loose and carried things are drawn by a word in their name (`itemLooks`, `thing_looks.go`): a loaf or a bun as bread and cakes, kippers as fish, a bundle of lavender as herbs, a felt hat as a hat, a spare key as a key, and so on, 22 kinds in all from the same open 1-bit sheet. A name with no such word is still the plain item. Food eggs keep the egg, and a bug jar its jar. The map key lists each picture, as it builds itself from the tileset.

## The UI pass (owner, 22 December 2026)

The owner's asks after the word batches: another pass at the sprites, every command reachable from the map, and a way for the map to take up more of the page. Done a piece at a time, each checked on the page in headless Chrome.

### Built: the ground, the big map and Commands (22 December 2026)

- **The ground under every square.** Indoor floors were drawn with a brick picture (16,0) that read as wall, so a room looked like solid stone, and the floor vanished under anything standing on it. Now the ground is drawn beneath whatever is on a square, faint, by the kind of place (`groundOf` in `view.js`): a quiet floor indoors (5,0), cobbles on the street (3,0), grass in the graveyard (7,0). An empty square says which in its label.
- **The big map fills its room.** "Big map" used to widen the panel but leave the squares the same size, so a shop sat small in a corner. Now it fits the squares to the space (`fitMap`, from 28 to 112 pixels a square), refitted on resize, with zoom still on top; pictures grow with their squares instead of stopping at 32 pixels.
- **More room for the map.** With the terminal beside it, the big map folds away the middle column (walk, the menu, "Around you"); the map and the terminal share the page. Walking stays on the keys, and everything in the folded column is under Commands and What's near me (E). On a narrow screen the tabs stay as they were.
- **Commands, on the map bar.** One press opens the terminal's whole menu, each entry with its note, the same as "All commands…" at the end of What's near me. A question waiting (a conversation, which-one) comes first.
- **Checked:** the seed's large town save, played on the page at 1400 × 900, in the fishmonger, normal and big; Commands listed all fourteen groups. `go vet` and the short tests for `internal/view` and `cmd/sloptown` passed.

### Built: more figures (22 December 2026)

- **39 figures for people, up from 24.** In a town of 200 or more the same 24 faces came round often. Fifteen more from the same CC0 sheet, all ordinary townsfolk (long hair, a bearded old man, hoods and shawls, hats and caps); the sheet's armed figures, shields and the witch's hat are left out. Each person's figure is still picked from their ref, so the whole town reshuffles once with this change (nothing is released, so no save minds), and the player can still choose their own from the larger set.
- **Checked:** on the large town's street (1400 × 900, big map) the street draws with its cobbles and the new figures; `go test -short` for `internal/view` and `cmd/sloptown` (the figure picker's pictures match the count) passed.

Full check at `59d6eeaa` (22 December 2026): `go test -short ./...` clean.

### From the owner's play, 22 December 2026

- **The mirror shows one part of your look,** picked by the moment (the hair one day, the eyes or the hands another), not the whole description at once (`mirrorLook`, `washing.go`). `TestTheMirror` checks exactly one part is told.
- **The menu no longer hides the map.** What's near me and Commands opened over a dark sheet that hid the map. Now nothing darkens behind them, and on a wide screen the menu sits at the right, over the terminal side, so the map stays in full view while choosing.
- **The braces round words** the owner saw in a mirror reading come from the developer setting for braces round slotted words (20 December 2026), which was on; with it off the line reads plainly.
- **One way out in the menu.** Go somewhere offered both "go out" and "go out to the street", which do the same from a shop or home; only "go out" stays.
- **Every place you know from Go somewhere.** After go home, go to work and go out, each place the character has been is a choice, "Go to the post office", walked there in one command (`knownPlaces`, `main_menu.go`); fast travel stays below it on easy and medium. From home, going into a shop or other place steps out of the front door first and goes on, as going to work already did, for townsfolk too (`enterBusiness`, `goInto`).
- **The way out shows indoors.** Going out leaves from anywhere inside, so no door was drawn; now the square someone arrives at inside is marked as the way out (`WayOut`, `wayOut`, `squares.go`), drawn as an open door with a dashed outline, and clicking it goes out. `TestTheMapShowsTheWayOut`.
- **Out of sight is grey out of doors.** On the street, squares out of sight are grey rather than near black; indoors they stay dark (owner's choice).
- **Left for the next UI pass:** drawing more of the town round a street so it isn't a thin strip. Indoors is right as it is (owner, 22 December 2026): you see into the next room through a doorway and out of a window, never through a wall. Thinning the repeated commands across the whole menu was done next (below).

Full check at `2b90657e` (22 December 2026): `go test -short ./...` clean.

- **The Commands list by what it's for** (owner, 28 December 2026: "all looking, listing, finding all needs to be together, like using your senses is the category"; how the rest is arranged was left to us). Eleven headings, down from about seventeen: What's near me, Talk to, Use your senses, Go somewhere, Work, Free time, Look after yourself, Pass the time, My things, Settings, and Help, saves and notes (`mainMenu`, `main_menu.go`). Any sense added later, such as smell, goes under Use your senses.
  - **Search can turn up anything** (`look_around.go`): a perception check for small things, and out of doors for a bug or a wild animal too. Looking for only bugs, only wildlife, or closer at one thing has better odds of finding that thing.
- **Each command in the menu once** (owner, 22 December 2026: "we are over loded with the same comands and it is cluddering the UI"). Counted in a fishmonger's: 143 commands, 19 of them repeats; now 129. Look around no longer has Look closer when What's near me is there, which already offers every person and thing (`withoutNear`, `main_menu.go`); the how-to questions sit under How to play only, not again in each group; the sports field is under Go somewhere only. Kept on purpose: Talk to lists the people close enough to talk to, the thing wanted most often, and a group with nothing else in it (Talk to with nobody near, Games and sport with no game) keeps its how-to so it never opens empty.

Full check at `48a5d089` (22 December 2026): `go test -short ./...` clean.

### The owner's asks for step 9's map piece (23 December 2026)

From the owner's play on the page, to build with step 9's map piece, after the words jobs and step 6:
- **The menu takes the terminal's place.** With a menu open (What's near me, Commands, which-one), it stands where the terminal is, not over it with the terminal showing behind; clicking the map puts the terminal back.
- **Stairs, both ways.** Clicking the stairs offers walk up (or down) and walk over; and standing on the stairs and clicking them goes up or down as it does now. Both work.
- **Move here, from the map alone.** Clicking a square the player can see, then Enter while the map has the focus, walks there: no trip to the menu or the terminal to choose "move to this square". Only squares in the player's own view.
- **The Big map button says which it is.** It reads "Big map" when the map is small and "Small map" when it's big.
- **Going to a place walks it, and stops on what happens** (owner, 23 December 2026). "Enter the florist" from home took the player through the street in one command: the map jumped, and there was no chance to stop for what was going on outside. Now the way is walked square by square, with the map following each step, and the walk pauses by itself when something happens near the player (a greeting, a face that catches the eye, a call for help, someone wanting a word), offering keep going or stop here. The same rule for townsfolk: their walks already pass through every tick. This belongs to the simulation's walk (it says when something is worth stopping for) and the page (it draws each step).
- **A bare number after a list.** "On the way you notice 10 people … Type “sights 1”" — the owner typed `1` and got "I don't understand that command." Make the shown command clickable, and take a bare number as the one the last line offered.
- **Settings go with the save** (owner, 23 December 2026). Every setting is now kept once for the whole game on this computer (`settings.json`, `font.go`). Instead, each save keeps its own: font, text size, palette, clock, tips, colours, the braces round slotted words, how much is shown, and the developer settings. A new game starts with the settings last used. Only "opens in" (browser or terminal) stays for the whole game, since it's chosen before any save is picked. The settings are stored in the save (`internal/storage`); the terminal reads and writes them through the save it has open.
- **Colour palettes in the UI settings** (owner, 23 December 2026). The current dark green stays, and five more join it: light (dark text on a warm paper page), high contrast (black and white with strong bright highlights, for low vision), colour-blind safe (names, speech and places easy to tell apart with the common kinds of colour blindness), night (dim warm browns for late at night), and kawaii (soft pastel pinks, mints and lilacs). Each palette sets the page's colours and the terminal colours together; checked for readable contrast.

### Built: the owner's asks of 23 December 2026 (24 December 2026)

- **The menu takes the terminal's place.** On a wide screen, What's near me, Commands and which-one open in the terminal's own box, with the terminal hidden behind, not over it (`showMenu`, `view.js`). A click on the map, or anywhere outside the menu, closes it and the terminal is back.
- **Stairs, both ways.** Clicked from further off, the stairs offer "Walk up" (or down) and "Walk over". Walk up walks there, then takes them. Standing on them, a click takes them as before (`stairsChoice`).
- **Move here, from the map alone.** A click picks any open square in sight, with a dashed outline, and puts the focus on the map. Enter walks there. This is a new kind of walk in the simulation: an approach may name a square in the walker's own sight (`square/X/Y`, `square_walk.go`). Each turn is one ordinary step on a shortest route in sight, and the walk stops on the square, or for something on the way. The same for anyone. Tests: `TestWalkingToASquareInSight`. Checked live: picked a square three to the east in the apartment, pressed Enter, and stood on it. **Picked, then Enter, 26 December 2026** (owner: "lets keep the click then hit enter to walk so we are not accidentally moving the character around however we need to show that the square is selected"). A picked square is shaded and outlined, and a line under the map says "Square picked. Press Enter to walk to it." While walking it says so, and the square stays marked until the player stands on it. Not yet checked live.
- **A click on someone or something fills the command box** (owner, 26 December 2026: "clicking something on the map loads something into the chatbox… there needs to be an easy way to tab and send"). With the terminal on the page, a click on a person or thing in sight no longer opens a window. It puts the first thing you can do with them into the command box, unsent, with the text selected (`fillCommand`, `view.js`). Tab goes to the next choice and Shift+Tab goes back, ending with "walk to NAME". Enter sends it, and a choice with more under it (Talk to…) opens there. Escape clears the box, as does a click on something else, and typing replaces it, so nothing ever has to be deleted by hand. A line under the map says how many choices there are and which keys to use. It works the same on every level. Without the terminal on the page, a click still looks closer, as before.
- **Flipping between the menu and the terminal** (owner, 26 December 2026: "how do you flip back and forth from the menu and terminal in the big map view?"). On a wide screen the menu (Commands, or What's near me with E) opens in the terminal's own box. Its close button now reads "Back to the terminal" there, in place of "Close", and its tip says that Esc does the same and that Commands or E open the menu again. A click on the map still closes it too. On a narrow screen, where the menu opens over the page, it still reads "Close".
- **The Big map button says which it is:** "Big map" when the map is small, "Small map" when it's big.
- **Going to a place walks it, and stops on what happens.** The simulation already walked a trip a step a turn and paused it when someone spoke to the walker. The page only used that for places in sight. "Go to …" and "enter …" from the menu went through the terminal in one go. Now any "go into …" or "enter …" on the page walks step by step, with the map following each step and Stop walking showing. A walk that stops for something shows **Keep going**, which goes on with it. A walk now also stops when someone shouts for help within earshot (`helpCalled`, `travel.go`; `TestAWalkStopsForAShoutForHelp`), and the turn says when a walk paused (`WalkPaused`). Checked live: "enter the school" from Elm Street walked through the street a step at a time, then went in. Not added: a face that catches the eye stopping the walk. Faces are told after a walk, gathered (walk_notices.go), and stopping for each one would break most walks on a busy street.
- **A bare number after a list.** Typed straight after a walk that offered “sights N”, a bare number opens that list (`walkNotices.open`; `TestABareNumberOpensTheSightsJustOffered`). On the page, anything the game says to type, in quotes, is a link that does it ("What can I do here?", “sights 1”).
- **`noticed`, not “sights 1”** (owner, 26 December 2026: the "1" left them wondering whether it counted something). After a walk or a wait the game now says “Type “noticed” for everyone you noticed.”, and `noticed` opens the latest list. `noticed 2` or `sights 2` still opens an earlier one, and a bare number straight after still works. Both carry their // note. Tests: `TestWalkNotices…` and `TestABareNumberOpensTheSightsJustOffered`, with the terminal's short tests.
- **Settings go with the save.** Each save keeps its own: font, text size, palette, clock, tips, colours, emojis, the braces round slotted words, how much is shown, and the developer settings, as one view setting in the save (`save_settings.go`). The settings file keeps the ones last used, which a new game starts with and keeps from then on. "Opens in" stays for the whole game. Test: `TestSettingsGoWithTheSave`. Checked live: kawaii was set, and the game was closed and opened again on the same save, still kawaii.
- **Kawaii is the usual palette, and text faces the usual emojis** (owner, 28 December 2026). Anyone can change them: `palette dark` for the old dark green, `emojis on` for pictures, `emojis both` for a picture and a face together (the owner asked why both couldn't be ticked), `emojis off` for none. A palette or emoji choice that was saved is kept, apart from the dark green, which used to be saved as nothing.
- **Kawaii, cuter, and a dark one** (owner, 28 December 2026: "can we have a dark mode for kawaii? this isn't very cute"). Dimming it had turned it dusty, so its pink, mint and lilac are proper colours again, still with no white grounds. `palette kawaii-dark` is new: plum, with pink and mint. Both have rounder corners, soft dots behind and a heart by the new-game title. Text checked at 4.5 to 1 or better on both.
- **Seven colour palettes:** dark green (as before), light, high contrast, colour-blind safe (the Okabe–Ito colours for names, speech and places), night and kawaii. They're in Settings under "The page's colours", or typed as `palette NAME`. Every colour on the page is now one of the palette's (`view.css`); only the playing cards, the shadows and the pick outline keep their own. Each palette's text on its ground was checked at 4.5 to 1 or better, for the words, the hints, the accent, names, speech, places and typed commands. On the two light palettes the tiles' pictures are darkened, since their colours were picked for a dark ground. A terminal outside the page keeps its own colours. Test: `TestChoosingAPalette`. Checked live: light and kawaii.
- Short tests passed for `internal/storage`, `internal/storage/lexicon`, `internal/simulation`, `internal/view` and `cmd/sloptown`.

## Out of doors: the street's buildings, and the map's memory (owner, 23 December 2026)

Chosen by the question tool, "Buildings and memory": draw the houses and shops lining the street behind their doors, and keep street already seen drawn, dimmed, so the map fills in as you walk. Built 24 December 2026:

- **Buildings behind their doors.** Out of doors, each front door in sight has its building drawn behind it: the square right behind the door shows its front, and the squares beside and behind it show roof, two rows deep (`building_fronts.go`). A house, a block of flats, a shop or a public building (the school, the station, the law's office, the council's places) each has its own picture, and houses and shops have several looks, chosen by the door so a building always looks the same. A square names its building as the street knows it: the shop's name, a house's number, or "your home". Where a door stands on the edge of the street's squares, its building goes past the edge, and the map grows a margin for it. The pictures are 14 more crops from Kenney's 1-Bit Pack (CC0), recorded in the tiles' SOURCE.md. Only what's in sight: a building is told only for a door the character can see. Test: `TestBuildingsAlongTheStreet`.
- **The map remembers the street.** On the page, street squares seen once stay drawn, dimmed, once they're out of sight, with the fixed things on them (doors, planters, trees) but no people, animals or loose things, and the buildings seen behind doors. It's kept in the browser, by town and street, so it's the page's memory, not the character's: the simulation still tells only what's in sight now. A remembered square says "Remembered" to a screen reader.
- Checked live, seed 42's village at dawn: 29 building squares drawn round the start, the player's own flats among them, nothing on the street itself.
- Short tests passed for `internal/storage`, `internal/storage/lexicon`, `internal/simulation`, `internal/view` and `cmd/sloptown`, after `buildingDepth` was listed in [fixed numbers](fixed-numbers.md) (the first run failed on that check alone).

## A picky player's playtest (26 December 2026)

The owner asked for the game to be played on the page "pretending to be a nit picky lazy user". Played in a real browser on easy, medium and hard, in a village, a town and a large town: every kind of thing on the map clicked, and about 400 menu choices tried one after another, each answer read.

**Broken, and fixed:**
- **The action menu was missing on easy and medium.** "Go, talk, do" was an empty box and What's near me was gone. The page is told to hide them from hard up, but the game's own page source never passed on which level it was, so every level lost them. "Your things" was always empty for the same reason. Test: `TestThePageKeepsItsMenuAndThings`.
- **"enter the tailor shop"**, which the game itself offered, answered "Use enter the workplace." Entering any place by name is now the same walk as going into it (`enterPlace`; `TestEnterAPlaceByName`), and a menu that has both shows one.
- **A click offered things that can't be done:** the toilet when it isn't needed, a bath away from home, sleep away from bed, "walk to you". Look after yourself has only what can be done now. Away from home, Go home is there and says why, so someone who needs the toilet or their bed still sees what to do.
- **A click on a square shared with someone** put your own choices first and them last. Now talking to them is first; for a place it's going in, and a fight is last. No choice comes twice.
- **A click on your own front door from inside threw you out at once.** It now fills the command box, like every other click.
- **Buildings didn't answer a click.** A house or shop is now clicked as its front door is.
- **Old choices stayed in the command box** after moving on, and quick clicks overtook each other.
- **No Stop walking on the big map.** Stop walking and Keep going stand on the map when the panel beside it is away.
- **Gossip said "the player"** ("told me the player saw you…"). It uses your name (`TestGossipNamesThePlayer`).
- "You see the Ada Reed here." on the page, and "you and Kiri get talking about a dog they both know".

**Easier:**
- "play chess", "play a game of darts" and the like start the game; "play cards" and "how to play poker" say how to find one. They got "I don't understand that command" or a list of subjects.
- "go to the toy store" goes in, like "enter the toy store"; "map" and "see the map" show the town map. They got "Choose north, south, east…" and "I don't understand". A game that can't be started says why. "An allotments" is "allotments".
- **The numbered lines in a conversation are links.** Only the ones the game would take now.
- **`help` is a short list of subjects**, each a link: "help walking", "help people" and so on. "help all" has every command. It was one paragraph of about 8,000 letters (`help.go`, `TestHelpBySubject`).
- **A long walk leaves out** every house door it passes and people already told of shifting about. Shops are still told.
- The map keeps you away from its edge, the marks on the town map's edge aren't cut off, the map's buttons share the page's font and no longer collide when Your things is open, and what you carry is told once.
- **Beside the big map, the terminal or the menu** (owner, 26 December 2026: "how do i switch to the menu vs terminal in big map"). Two buttons over the map, Terminal and Menu, say which is there, and the page remembers. With the menu there, a click on the map opens its list of choices.
- **What a click did is told under the map, not over its tiles,** and says what Enter will do: "Press Enter to: talk to Liesel Campos. Tab for 6 more choices. Esc to cancel."
- **One of three beside the big map:** Terminal, Menu or Commands (owner, 26 December 2026: "it needs to switch between all 3"). The commands stand in the page there, in the terminal's place and never over the menu, and what a command answers is told above them. Off the big map, Commands opens as before.
- **A house stays a house.** Walking on, a neighbour's side was remembered over the fronts just passed, leaving doors with only bricks behind them. A front seen once is kept (`known` in view.js).
- **Towns look like their era and climate** (owner, 26 December 2026: "having diffrent ears diffent climats look diffrent on the map"). From the same open tile set (`lands` in tileset.json): each of the six settings has its own houses, flats, shops, public buildings and paving, and each of the five climates its own paint and yards (pines and frost, palms, cactus, reeds, orchards and flower beds), with leaves turning in autumn. The yards replace the bricks beside and behind a building. The view tells the page the town's setting, climate and season, out of doors only (`SquareView`). Test: `TestEveryTownHasItsLook`.

## Pictures by name (owner, 27 December 2026)

"We should use as many as we can, it will add variety, like different plants should get different sprites", with rules: "these things get these sprites and these things get those". Every tree, bush and bed of flowers had one picture each, and most tools, goods and work stations shared one.

- **The rules** are in `internal/view/assets/tileset.json`, under `named`, by kind of tile: words in a thing's name give its picture, its colour, or both. The first rule that fits wins, and where a rule has several pictures each thing keeps one of its own. `view.js` (`named`) reads them. A new thing with a fitting name needs nothing more.
- **Plants:** palms, cacti, firs, pines, willows, birches, broad and round trees each look their own way, and flowers and flowering bushes have their own colours. In towns with winters, trees that aren't evergreen turn in autumn and stand bare in winter.
- **Things:** seats, bedside tables, pictures, counters, 40 work stations, tools and shop goods. Five pictures were wrong and are put right: an egg was a ring, a bowl a hat, bread was cheese, jewellery a crown and herbs a wand.
- **In use:** 229 of the pack's 1,056 pictures, up from 170. Much of the rest is letters, card faces, arrows, weapons and pieces of walls and pipes.
- **The building pack** (28 December 2026, after the owner asked whether it uses the pictures as much as it can; it used none): a plot pegged out, footings, walls going up, beams, a house without its door, one partly pulled down, rubble, and a broken window in the corner of its house. The town says how each building looks (`State` in building_fronts.go), and only for buildings in sight. Logs, blocks of stone, sheets of glass, ore and metal bars have their own pictures; a sheet of glass was drawn as a mug. 240 of the pack's pictures are in use now. Tests: `TestBuildingsLookAsTheyAre`, `TestThingsGetTheirPictures`.
- **Not done:** the pack has only two birds, both much alike, so birds still differ by colour. Bugs, floors and walls could vary more.
- **Checked:** `internal/view/named_test.go` draws every plant name of every climate: 7 to 12 looks for trees, 9 to 13 for bushes and 10 to 19 for flowers. The rest of the page's tests pass.
