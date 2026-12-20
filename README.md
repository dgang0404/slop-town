# Slop Town

Slop Town is a design for a text-first simulation game set in a persistent, procedurally generated town. Residents follow their own routines, form relationships, and remember what happens. A walk across town takes time, and someone the player meets along the way can interrupt the trip.

For tested devices, hardware targets and offline play, see the [player system requirements](docs/system-requirements.md).

## Design documents

- [Where this is going](docs/plans/end-goal.md) records the owner's purpose: a free, open-source release, made easy for others to bring into games that allow modding.
- [Master Design and Architecture, revision 7](docs/design/Slop_Town_Master_Design_Revised_v7.docx) describes the town, its residents, player commands, and how the simulation resolves actions.
- The [grid illustration decision](docs/plans/phase-7.md#the-full-town-display) updates the camera direction in sections 7.8 and 47. The [engine and data status](docs/decisions/0002-simulation-contracts.md#what-the-game-reads-today) distinguishes working APIs and save data from planned services. The [graphical client decision](docs/decisions/0003-own-graphical-client.md) keeps the planned graphical client a thin one of our own, drawing the simulation's observations.
- [Phase 0 Development Foundation](docs/design/Slop_Town_Phase_0_Development_Foundation.docx) outlines the first development milestone, including the headless runner, persistence, and tests.
- [Getting through doorways and fast travel](docs/plans/travel.md) records the planned one-command walk through an entrance and fast travel on easy and medium.
- [Stats, personality and feelings](docs/plans/stats.md) records the owner's decisions on stats such as strength, intellect and charm, personality on the five-factor model, and a proposal for how feelings tie them together.
- [Inner life](docs/plans/inner-life.md) plans clashes and kinship between personalities, ways of talking that come from someone's nature, values with a town's culture, needs that shape each day, life goals, and a history before day 1.
- [Printouts of three played games](docs/printouts/README.md) show whole mystery games exactly as the player saw them in the terminal, every command and response, with what playing them showed and what was fixed.
- [The narration engine](docs/plans/narration-engine.md) plans turning what happened into a story: the moments that mattered, the day in a few lines, story shapes from the player's hopes, memories in the telling and the book of a life.
- [Mods: directions from the owner](docs/plans/mods.md) records the planned example mods, from a grown-up town to a magical one, and how a mod will change the game's procedural lists.
- [Talk of the Town: a comparison](docs/research/talk-of-the-town.md) reviews James Owen Ryan's open-source town simulation and lists ideas Slop Town could borrow, such as salience, fading memories and story sifting.

See the [Phase 0 plan](docs/plans/phase-0.md) for the Go foundation milestones.

The [Phase 0 acceptance report](docs/plans/phase-0-results.md) collects the foundation test evidence. The [Phase 1 plan](docs/plans/phase-1.md) covers time, events, saves and replay. Its [acceptance report](docs/plans/phase-1-results.md) gives the reproducible restart and rollback checks and the CI status.

Phase 2 follows a wooden spoon from a workplace crate to the street. The runner can reopen the town and replay that journey. [Phase 2 plan](docs/plans/phase-2.md) · [Acceptance results](docs/plans/phase-2-results.md)

Phase 3 adds a playable text-command session, contextual actions and numbered choices for ambiguous names. Its acceptance test compares a typed walkthrough with explicit commands across restarts. [Phase 3 plan](docs/plans/phase-3.md) · [Acceptance results](docs/plans/phase-3-results.md)

In Phase 4 the worker and porter follow work routines, choose where to rest and keep private notebooks. The acceptance walkthrough follows a break the porter witnesses while the player is down the street. [Phase 4 plan](docs/plans/phase-4.md) · [Acceptance results](docs/plans/phase-4-results.md)

In Phase 5, the player and residents build endurance, feel relief after a tiring walk, and recognize people who have introduced themselves. [Phase 5 plan](docs/plans/phase-5.md) · [Acceptance results](docs/plans/phase-5-results.md)

Phase 6 begins with a living mint plant outside the practice workplace. Its leaves can unfold while the player is elsewhere. A character can harvest a sprig, wait for clipped mint to regrow, and take a second cutting. [Phase 6 plan](docs/plans/phase-6.md)

The Phase 7 narrator offers brief and story settings. Both describe what your character notices, with new details in bold on supported terminals. In the practice workplace, workers can talk while you are elsewhere. Ask what someone has heard and they can tell you who witnessed it. The player journal recalls the visit and its conversations in chapters. Export it as plain text or as an illustrated book you can read offline. [Phase 7 presentation plan](docs/plans/phase-7.md)

The demo writes its prose locally. Phase 10 adds optional narration from a local model first and a cloud API later. Both the built-in narrator and a model will work from what the character could see, feel or hear. [Narration API roadmap](docs/plans/phase-7.md#when-will-the-game-call-a-narration-api)

To make your own mod, run `go run ./cmd/sloptown newmod my-mod`, fill in `mods/my-mod/lists.json`, and start a game with `-mod my-mod`; repeat `-mod` to stack mods, and `go run ./cmd/sloptown mods` lists the ones the game can find. [Making a mod](docs/content-packs.md#making-a-mod) To validate a local content pack, run `go run ./cmd/packcheck PACK_DIRECTORY` (or its ID). The [manifest guide](docs/content-packs.md) includes a bundled example. A pack can change the game's lists, such as the reasons you might be staying in someone's basement, the keepsakes, and what a resident asks you for: start a new save with `-mod content/example-lists` (repeat `-mod` for more packs). The save keeps the lists, so later visits need no `-mod`. A pack can also switch on mod-only themes; the first is `death`, the start of the [murder mystery mod](docs/plans/murder-mystery.md). [Lists](docs/content-packs.md#lists)

## Run the Phase 0 fixture

With Go 1.25 or newer, run these commands from the repository root. The first build needs access to the module dependencies.

```sh
go mod download
go test ./...
go build -o sloptown ./cmd/sloptown
./sloptown -seed 42
```

`go test ./...` runs every test, about two minutes. While working, `go test -short ./...` skips the long scenario and replay tests and takes a few seconds; run the full suite before committing. [Test speed](docs/plans/test-speed.md)

The runner writes a fixture to `slop-town-smoke.sqlite`, closes the database, reopens it, and checks the saved value. Repeat the command to verify the same hash. Use `-db PATH` to choose another file. Once built, the runner works offline.

Use `./sloptown -trace -seed 42` to print a JSON record to standard error after each successful step or when a step fails. Standard output carries the usual seed and hash on success. Exit codes are 0 for success or help, 1 for a save or verification failure, and 2 for invalid arguments.

## Try a persistent Phase 1 step

After building the runner, run the following commands against the same save. Each invocation opens and closes SQLite. The first two request IDs advance the timeline to tick 2. The third invocation returns the original receipt for `r1` and leaves the clock at tick 2.

```sh
./sloptown step -seed 42 -request r1
./sloptown step -seed 42 -request r2
./sloptown step -seed 42 -request r1
```

This example assumes a fresh timeline. The step command uses actor `player` in world `smoke`, timeline `main`. Use `-db PATH` to select another save. The seed initializes a new timeline. Later invocations use its saved clock and streams. Changing `-stream` on a committed request ID returns `request_conflict` and exits 1.

## Replay a timeline from a checkpoint

With the runner built, try a fresh save on Linux. The first step ends at event sequence 2. Bookmark it, take a second step, then replay from the bookmark:

```sh
save_dir=$(mktemp -d)
./sloptown step -db "$save_dir/town.sqlite" -seed 42 -request r1
./sloptown checkpoint -db "$save_dir/town.sqlite"
./sloptown step -db "$save_dir/town.sqlite" -request r2
./sloptown replay -db "$save_dir/town.sqlite" -from 2
```

Use the sequence printed by `checkpoint` when trying an existing timeline. Replay opens the save read-only, checks each subsequent event, and compares the reconstructed state with the committed head. The example ends at tick 2 and sequence 4 with SHA-256 `d508c6d2e9416be9d60c32bbc51cb36d2c2be7e13c146057d74dad10c525554d`.

## Play a game

From the repository root:

```sh
go run ./cmd/sloptown play
```

This opens the game in your web browser with the terminal beside it, offers your saved games or a new one, and keeps its saves in `saves/`. Add `-terminal` for the terminal alone, or choose it under "Opens in" on the first screen to have it remembered.

`go run ./cmd/sloptown town -play` starts a game from the command line instead, with nothing saved unless you give `-db`. A new game is always a full town made from its seed. Its choices, all of them on the start screen too:

- `-town village` (7 to 12 people), `town` (13 to 24), `large` (150 to 200, the default), `city` (250 to 420), or `-town N` for 7 to 420 people. `-businesses N` sets how many businesses line the streets; otherwise the seed picks.
- `-food vegan` makes a town where all the food is vegan, for everyone in it: the coop lays bean burger eggs, and there is no butcher's or fishmonger's. `-food everything` is the default.
- `-difficulty easy`, `medium` (the default), `hard`, `super-hard`, `super-duper-hard`, `super-duper-duper-hard` or `super-duper-duper-duper-hard`. Put `kinda-` in front of hard or above (`kinda-hard`) to keep the quick commands.
- `-mod PACK` adds a content pack, such as `-mod murder-mystery` or `-mod hedge-magic`; repeat it to stack packs. `go run ./cmd/sloptown mods` lists them.
- `-seed N` chooses the town. The same seed and choices always make the same town.
- `-db PATH` keeps the game in a save so you can come back to it; without it the game is in memory only.
- `-narration story` starts in fuller narration (`brief` is the default; type `narration` in play to switch). `-view` opens a map of the same game in your browser.

A new game opens with a look at what the seed made: the town, a few things from the years before, some of its people and how you feel on arriving. Type `regenerate` to draw another town, or any command to begin; from hard up there's no drawing another.

### Playing

Press **Up** or **Down** to browse what you can do and **Enter** to choose; that's all the game needs, and it works with a screen reader. Typed commands work too: `help` lists them, `actions` shows what you can do where you stand, `look` describes the scene with a map (`key` explains it), and `quit` leaves. Asking, looking and cancelling take no time.

Each turn is one minute of town time, from 7:00 on day one. `time` and `calendar` tell you the time and date. `wait 30`, `wait an hour` or `wait until evening` spend longer in one command; a long wait stops early when something happens around you. Everyone in town carries on while you act: they work, visit, talk, remember, and may never meet you at all.

The difficulty decides your start and how saving works. On easy everyone knows you and you live in a house; on medium the workers know you and you have an apartment; on hard you arrive a stranger with a van; from super hard you're down on your luck in someone's basement. `go home` walks you there. On easy and medium `save as NAME` keeps a copy you can go back to, `saves` lists them, and `places` with `travel to PLACE` takes you back to somewhere you've been. From hard up there's one save and no take-backs, and every command is typed in full; from super hard each prompt also has a real-time limit. `difficulty` reminds you of your story. [Difficulty plan](docs/plans/difficulty.md)

Your character keeps a `journal` of what they saw and did, in dated chapters. `journal discoveries` and `journal last seen` look things up, `journal people` lists who you know, `story` gives your day so far, and `book` your whole story. `export journal`, `export illustrated journal` and `export book` save copies beside the game. None of this takes game time.

Add `-echo` to `-play` to print each command as it's read, so the output reads as a transcript; `-pretty` lays it out as in a terminal. The [printouts](docs/printouts/README.md) are whole games played this way, each with the command that replays it.

### Developer tools

These read a save and never show anything in play, but for the Creep Sheet. Each takes `-db PATH`.

- `go run ./cmd/sloptown journal -db PATH > visit.txt` exports a journal (`-illustrated` for the HTML book with maps); `book` prints the story as a book.
- `census` lists who lives in town; `chronicle` tells everything that happened, day by day; `beats [-actor ID]` lists the moments one character's story could be about.
- `creep` prints the Creep Sheet, everything about everyone in town (`-name NAME` for one person, `-html` for a page to search). Easy and medium also have it in play: `creep sheet`, `creep sheet here` and `creep sheet NAME`.
- `profile -actor ID` shows someone's hidden traits, stats and feelings; `notebook -actor ID` shows what they've seen.
- `checkpoint` and `replay -from SEQ` bookmark a save and check its history replays to the same state.
- `measure` shows what bigger towns cost on your machine, and `balance -town 100 -days 3` whether a town holds together.

## Run the Linux CI checks locally

From the repository root, restore the pinned Go modules once, then run the same verification script used for pushes and pull requests.

```sh
go mod download
sh scripts/check-phase-0.sh
```

The script disables Go downloads, runs vet and the full test suite, builds both commands, and validates the sample pack. It runs seed 42 twice against the same temporary save and checks both outputs against the reference hash. It removes the temporary binaries and save on exit.

In the test output, `TestPhase1Acceptance` shows the runner reopening a separate temporary timeline, retrying a request and recovering from a failed receipt write. It logs the replay hash before and after rollback.

To run the Phase 3 restart check on its own, use `go test -count=1 -v -run '^TestPhase3Acceptance$' ./internal/storage`.

## License

The Go source code is licensed under the [GNU General Public License, version 3 or later](LICENSE-CODE).

The Slop Town documentation is licensed under [Creative Commons Attribution-ShareAlike 4.0 International](https://creativecommons.org/licenses/by-sa/4.0/). You may share and adapt it, including commercially. When sharing, credit the Slop Town contributors, link to the license, and indicate any changes. Share adaptations under the same license or a compatible license as described in the [full terms](LICENSE).
