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

Phase 2 follows a wooden spoon from a bakery crate to the street. The runner can reopen the town and replay that journey. You can also [play a bakery furnished from its seed](#play-a-bakery-furnished-from-its-seed). [Phase 2 plan](docs/plans/phase-2.md) · [Acceptance results](docs/plans/phase-2-results.md)

Phase 3 adds a playable text-command session, contextual actions and numbered choices for ambiguous names. Its acceptance test compares a typed walkthrough with explicit commands across restarts. [Phase 3 plan](docs/plans/phase-3.md) · [Acceptance results](docs/plans/phase-3-results.md)

In Phase 4 the baker and porter follow work routines, choose where to rest and keep private notebooks. The acceptance walkthrough follows a break the porter witnesses while the player is down the street. [Phase 4 plan](docs/plans/phase-4.md) · [Acceptance results](docs/plans/phase-4-results.md)

In Phase 5, the player and residents build endurance, feel relief after a tiring walk, and recognize people who have introduced themselves. [Phase 5 plan](docs/plans/phase-5.md) · [Acceptance results](docs/plans/phase-5-results.md)

Phase 6 begins with a living mint plant outside the practice bakery. Its leaves can unfold while the player is elsewhere. A character can harvest a sprig, wait for clipped mint to regrow, and take a second cutting. [Phase 6 plan](docs/plans/phase-6.md)

The Phase 7 bakery narrator offers brief and story settings. Both describe what your character notices, with new details in bold on supported terminals. In the practice bakery, workers can talk while you are elsewhere. Ask what someone has heard and they can tell you who witnessed it. The player journal recalls the visit and its conversations in chapters. Export it as plain text or as an illustrated book you can read offline. [Phase 7 presentation plan](docs/plans/phase-7.md)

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

## Look inside the bakery

To play one line at a time, start a session from the repository root.

```sh
go run ./cmd/sloptown town -play -seed 42
```

To see the same game as a map too, add `-view`. The map opens in your web browser; if it doesn't, open the address it prints. The map follows what you type, and you can walk and talk on the map as well. Turns taken there are printed in the terminal like typed ones.

Try these commands when the street appears.

```text
What can I do here?
open door
enter the bakery
open the crate
actions
pick up the spoon
put it in the crate
journal
```

Ask `What can I do here?` or type `actions` for commands you can use from where you stand. On the street, the list offers to open the bakery door. Once the door is open, it offers `enter the bakery`. That takes the usual two turns through the doorway into the room, so the town keeps moving while you walk in. `go in` does the same, and so do two `go east` steps. Beside the open crate, it offers to take the wooden spoon. Asking takes no game time.

You can use a short name such as `door` or `spoon`. If several visible objects match, the game lists them by name and location. Enter a number to choose one or type `cancel`. Asking and cancelling take no game time. In `put it in the crate`, `it` refers to the spoon you just picked up. The terminal remembers the primary object of your last successful interaction for the rest of that session.

Opening the crate gives you “You open the crate. Inside lies **a wooden spoon**.” If you wait there and nothing changes, you get “You wait.” Type `look` whenever you want the full description and grid. To turn off bold, start the game with `NO_COLOR=1`. Redirected output is always plain text.

For a fuller passage, type `narration story` or select it with the arrows and Enter. As you step into the bakery, you’ll read “You enter **the bakery**. The closed crate is **beside you now**.” If a worker speaks while you wait, you hear the worker straight away. On an uneventful compass step, a short “One step east.” acknowledges the move. Type `narration` to check the setting or `narration brief` to switch back. Changing the setting takes no game time. Each session starts in brief unless you launch it with `-narration story`.

Type `help` for the command forms or `quit` to leave. Add `-db bakery.sqlite` to resume the same town on your next visit. Each visit opens with the full current scene.

To walk somewhere through a doorway in one command, type `go into the bakery` or `go out to the street`: you walk to the door, open it if it's shut, and go through, a step a turn. Someone speaking to you pauses the walk; type it again to carry on. On easy and medium, `places` lists the places you've been into, and `travel to the bakery` (or `travel home`) takes you back to its entrance from anywhere in one command. It's still a walk that takes time, twice as fast on easy. There's no fast travel from hard up.

Choose a difficulty with `-difficulty easy`, `medium` (the default), `hard`, `super-hard`, `super-duper-hard`, `super-duper-duper-hard` or `super-duper-duper-duper-hard` when you create a save. The save keeps it, and `difficulty` tells you how saving works. On easy and medium, `save as before-lunch` keeps a copy next to your save, such as `bakery-before-lunch.sqlite`. Start with `-db bakery-before-lunch.sqlite` to go back to that moment; it has its own journal, and your main save carries on unchanged. `saves` lists your copies. From hard up there are no take-backs: there is one save, every visit carries it on, and `save as` is refused. From super hard, each prompt also has a real-time limit: a minute on super hard, then 50, 40 and 30 seconds. If time runs out, the screen clears, “Time's up.” is shown and your character waits a minute, saved like any other turn. A command the game doesn't understand also becomes a wait. The limit is only for answering: `wait 30` or a long action still takes its usual minutes. From hard up you type every command in full: there are no one-letter directions (`n`, `s`, `e`, `w`), and no `l` for look. The arrow-key menu stays at every level, so the game can be played with a screen reader. Put `kinda-` in front of the level (`-difficulty kinda-hard`, `kinda-super-hard` and so on) to keep the quick commands; otherwise a kinda level plays exactly like its plain level. On easy, the menu and the `actions` list also put a short note after each command, such as `look // get a description of what you see`. On easy you also have a history in town: everyone knows you and you know them, so they greet you as an old acquaintance and `journal people` lists them from the start. On medium the workers know you, and everyone else is a stranger. From hard up you arrive as a stranger to everyone. Each level also gives you a home. On easy it's a house with a living room and a bedroom, on medium an apartment and on hard a van: type `go home` to walk there, and `go out` to come back. From super hard up you're down on your luck, staying in a resident's basement: the town's seed decides whose, and why you're there, and your host already knows you. In a newly generated village or town, your host is an adult resident and `go home` takes you to their household’s street address. Type `difficulty` to be reminded of your story. Nobody can see or hear you inside, and the pantry, wardrobe, cupboard, storage box or old trunk keeps whatever you leave in it. Each home has a bed (a mattress in the van, a cot in the basement): stand beside it and type `sleep` to sleep for eight hours. Belongings, money and the other starting resources are still to come. [Difficulty plan](docs/plans/difficulty.md)

From the repository root, run the street-to-crate walkthrough in a fresh, in-memory session.

```sh
go run ./cmd/sloptown town -seed 42 open "bakery door" move east move east open crate
```

This command-line walkthrough shows the opening scene and then the changes. To inspect the grid at every step, add `-full` before `open`. On the grid, `@` marks the player, `?` a square out of sight, and `#` a wall. Opening the lid changes the crate's square from `C` to `c*` as the spoon comes into view. Omit `-db` for a fresh in-memory session.

### Talk to a worker

In a fresh practice game the seed chooses the workplace and its staff. Seed 42 has a baker and a porter. For a confectionery with a chef and a clerk, run `go run ./cmd/sloptown town -practice -play -seed 1`. The same staffing rule applies to `-generated`, `-workroom` and `-second-table`. A saved game keeps its roster. In the older walkthroughs below, use the names you see in your game.

Start a fresh practice bakery with `go run ./cmd/sloptown town -practice -difficulty hard -minute-clock=false -play -seed 42`. (On hard you start as a stranger; on medium the baker and the porter already know you, so nobody introduces themselves.) Enter `wait` three times at the shopfront, then `talk to baker`. Choose **“What have you seen around here?”** with the arrows and Enter, or type its number. The baker can tell you about a meeting you missed. Look for **“So the porter introduced themselves to you?”** in the refreshed choices.

Each exchange takes one turn. The workers keep their routines and can walk out of reach. Browsing the lines and typing `cancel` to leave cost no time. Type `journal` to read who said what.

### Catch up on a conversation you missed

In a fresh seed-42 practice bakery, enter these commands one per line.

```text
wait
east
east
south
journal
north
talk to porter
```

Stepping south takes you around a corner inside the bakery. While you are out of sight, the baker checks in on the porter at the shopfront. Your first journal reading covers your walk. Back within reach, choose **“Have you had a chance to talk with anyone lately?”** The porter will tell you what they said. You can ask a follow-up or type `cancel` and read `journal` again to see the porter's account.

This routine runs in newly created practice bakeries. To try it alongside an existing save, add `-practice -timeline coworker-visit` when starting a fresh timeline in that file.

### Find out who saw you

Start a fresh practice bakery with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42`. Enter `rest`, `east`, `east`, `south`, then `north`. The porter saw you sit down at the start of the visit. While you were around the corner, the porter told the baker.

Enter `talk to baker` and choose **“What have you heard from other people?”** The baker answers, “The porter told me they saw you sit down.” Choose **“Did the porter tell you they saw me sit down?”** to confirm the source. Type `journal` to read the baker's account. To check the story yourself, type `cancel`, then `talk to porter`. Choose **“The baker said you saw me sit down. Is that right?”** The porter answers, “I saw you sit down.” Your journal keeps both accounts. You can also do this after reopening a save where you already heard the baker’s story.

On another fresh visit, use `wait` in place of `rest` and ask the baker what they heard to see how the answer changes.

### Follow the spoon through town gossip

Start a fresh seed-42 practice visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42`. Enter these commands one per line.

```text
wait
east
east
open crate
take spoon
put it in crate
```

Wait nine more turns. Choose `talk to the porter` and ask **“What have you heard from other people?”** The porter tells you the baker saw you put the spoon in the crate. Read `journal leads`, cancel the conversation, then talk to the baker and choose **“The porter said you saw me put the wooden spoon in the crate. Is that right?”** The baker's reply closes that lead. You can select each question with the arrows and Enter.

New practice timelines use these item sightings. To try one in an existing save file, add `-db bakery.sqlite -timeline spoon-news` and use a fresh timeline name. [Item eyewitness checkpoint](docs/plans/phase-7.md#checkpoint-19--witnesses-to-item-transfers)

### Try a discreet pickup

Start a fresh practice visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 4`. Enter these commands one per line, or use the arrows and Enter to choose each action.

```text
wait
east
east
open crate
wait
discreetly take the wooden spoon
```

The pickup takes one turn. Talk to the baker, ask **“What have you seen around here?”**, then cancel and ask the porter the same question. The baker saw a hand move near the crate. The porter saw you take the spoon. Type `journal accounts` to read their words side by side. With an ordinary `take spoon`, anyone who sees both you and the spoon witnesses the pickup automatically. [Stealth and perception checkpoint](docs/plans/phase-7.md#checkpoint-20--stealth-and-perception-checks)

### Try the same pickup in different light

Start a fresh visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 2`. Try these commands one per line, or select the actions with the arrows and Enter.

```text
wait
east
east
open crate
wait
wait
close door
discreetly take spoon
talk to porter
```

Closing the door dims the room. Ask **“What have you seen around here?”** The porter says, “I saw a hand move near the crate.” To see what the daylight changes, start another fresh visit with the same seed and replace `close door` with `wait`. This time the porter says, “I saw you take the wooden spoon.” Both questions reach the porter on the same turn. [Bakery daylight checkpoint](docs/plans/phase-7.md#checkpoint-24--a-discreet-pickup-in-dim-light)

### Practice a discreet pickup

Start a fresh visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 51`. Try reaching into the crate and down to the floor while the workers are nearby. Enter these commands one per line, or choose the actions with the arrows and Enter.

```text
wait
east
east
open crate
wait
discreetly take spoon
drop spoon
discreetly take spoon
put spoon in crate
discreetly take spoon
talk to porter
```

Ask **“What have you seen around here?”** About the last pickup, the porter says, “I saw a hand move near the crate.” Run the same visit again and replace `drop spoon` with `put spoon in crate`. This time all three reaches are into the crate, and the porter says, “I saw you take the wooden spoon.” Choose `journal accounts` to read their words again. [Stealth practice checkpoint](docs/plans/phase-7.md#checkpoint-25--learning-from-discreet-pickups)

### Hide behind the crate

Start a fresh visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 2`. Walk to the far side of the crate and wait for the workers to reach the prep area. Enter these commands one per line, or choose them with the arrows and Enter.

```text
wait
east
east
east
north
wait
wait
wait
hide behind crate
look
listen
come out
talk to baker
```

From down low, the crate cuts off your view of the bakery door. You can still hear footsteps, and the baker comes into sight again as they pass to one side. Ask **“What have you seen around here?”** The baker says, “I saw you hide behind the crate.” Read `journal accounts` to see what they told you. [Hiding checkpoint](docs/plans/phase-7.md#checkpoint-26--hide-behind-the-crate)

### Knock on the bakery door

Start a fresh visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 43`. Type `knock on the door` or select **knock on the bakery door** with the arrows and Enter. The knock takes one turn.

1. Choose **talk to the porter** and ask **“What have you seen around here?”** From the street, the porter saw you knock.
2. Choose **cancel**, then **talk to the baker**. Ask **“What sounds have you heard lately?”** The baker was inside when you knocked and replies, “I heard a knock.”
3. Read `journal accounts` to see both accounts of that one moment. [Door-knocking checkpoint](docs/plans/phase-7.md#checkpoint-27--a-knock-at-the-bakery-door)

### Examine the bakery crate

Start a fresh visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42`. Try these commands one per line, or choose the named targets with the arrows and Enter.

```text
examine door
east
walk to crate
examine crate
open it
examine it
examine spoon
take it
examine crate
journal
```

Each examination takes one turn. Up close in daylight, you can see a scrape across the crate’s lid and a notch in the spoon’s handle. The last examination finds the crate empty. Your journal also remembers when the spoon was inside. Use `look` to read the current scene for free. [Examination checkpoint](docs/plans/phase-7.md#checkpoint-28--examine-a-visible-person-or-object)

### Water the mint outside the bakery

Start a fresh visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42`. Choose **water the mint planter** with the arrows and Enter, or type `water mint`. Its built-in spout wets the soil in one turn. If you stay on the street and wait six turns, you’ll see the mint put out new leaves. On the minute clock, the default for a new timeline, the mint grows over hours instead: four to six hours after watering, and as long again after a harvest.

To let it grow while you’re away, enter this sequence in a fresh visit.

```text
water mint
walk to baker
walk to crate
south
wait
wait
wait
journal last seen mint
north
journal
```

Around the corner, your last sighting still describes the damp planter. Step north to see the leaves for yourself. The journal records finding them on your return. [Plant growth and replay checks](docs/plans/phase-6.md#checkpoint-1-results)

### Harvest a sprig and carry it inside

Start a fresh practice visit with seed 42. Type `water mint` and then `wait` six times. When new leaves appear, the arrows offer **harvest the mint planter**. You can also type these commands.

```text
harvest planter
examine it
east
walk to crate
open crate
put sprig in crate
look
```

The cutting takes one turn and leaves short stems. After harvesting, `it` refers to the sprig in your hand. The open crate can hold the mint alongside the wooden spoon. [Harvest and restart checks](docs/plans/phase-6.md#checkpoint-2--harvest-a-sprig)

### Knead dough at the prep bench

Start a fresh practice visit with seed 42. Open the door, walk east twice to the prep bench, and type `knead`. Your first loaves feel dense. After two kneading turns, a third feels light and springy. The baker already kneads with a practiced touch on the same bench. Content version 22 and earlier saves do not offer kneading. [Baking skill checks](docs/plans/phase-5.md#baking-at-the-prep-bench--checkpoint-results)

### Harvest a second sprig from the same planter

After the first harvest, wait six turns on seed 42. The mint puts out new leaves again. Harvest a second time while you still hold the first sprig. You carry two mint sprigs. The planter then stays clipped. Older saves that use content version 22 or earlier keep the original single-cutting rule. [Second cutting checks](docs/plans/phase-6.md#checkpoint-3--a-second-cutting)

### Listen from the street

Start a fresh practice visit with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42`. At the first prompt, type `listen` or select it with the arrows and Enter. A door creaks, then you hear footsteps. Read `journal` to see how your character remembers the sounds.

To hear someone around a corner, start a fresh visit with seed `4`. Go south twice, wait three times, then choose `listen`. Both workers are out of sight. You hear footsteps, and your journal records “I heard footsteps.” Listening spends one turn while the town carries on. [Listening checkpoint](docs/plans/phase-7.md#checkpoint-21--listen-from-the-street)

### Tell someone what you heard

In a fresh seed-42 practice bakery, choose `listen`, then `talk to the porter`. You heard both a creak and footsteps. Select **“I heard footsteps.”** The creak stays in your journal and you can mention it separately.

While you’re still talking, ask **“What sounds have you heard lately?”** The porter has no firsthand sound to recall on this visit. Ask **“What have you heard from other people?”** and the porter replies, “You told me you heard footsteps.” Cancel the conversation and choose `journal accounts` to read who told you the story. [Sound accounts checkpoint](docs/plans/phase-7.md#checkpoint-22--talk-about-what-you-heard)

### Drop the spoon around the corner

Start a fresh practice bakery with `go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42`. Carry the spoon outside and drop it while the porter is still inside. Enter these commands one per line, or choose the actions with the arrows and Enter.

```text
wait
east
east
open crate
take spoon
west
west
south
drop it
walk to porter
talk to porter
```

Ask **“What sounds have you heard lately?”** The porter replies, “I heard a clatter.” The doorway let the sound carry around the corner. The porter heard it while working and never saw the drop. Open `journal accounts` to read the porter's words after the conversation. [Dropped spoon checkpoint](docs/plans/phase-7.md#checkpoint-23--hear-a-spoon-hit-the-floor)

### Recall who told you

Type `journal accounts` or select it with the arrows and Enter. This part of your journal collects accounts you personally heard about someone sitting down, opening or closing something, moving an item, or hearing a sound. Each line is dated when you heard it. You can read it during a conversation or after reopening a save, and it costs no turn.

In the visit above, read the accounts after speaking to the baker. You’ll see “The baker said the porter saw me sit down” and “I haven't heard it from the porter yet.” After you ask the porter, their own account appears beneath the baker’s. Returning to the same teller leaves one entry for that sighting.

Type `journal leads` to see who you can still ask for a firsthand account. After the baker tells you about your rest, it reads “Did the porter see me sit down, as the baker said?” The question is dated when you first heard the story. You can also choose `journal leads` with the arrows and Enter while deciding what to say. Reading spends no turn. Once the porter gives you their account, the question drops off the list. [Phase 7 journal leads](docs/plans/phase-7.md#checkpoint-18--open-questions-for-eyewitnesses)

### Read your journal

Type `journal` or choose it with the arrows and Enter. After the spoon walkthrough, the journal remembers where you saw the spoon, when you took it and where you put it. In a practice bakery it can also recall a greeting you heard or a resident you saw sit down. Reading costs no game time.

Start with `go run ./cmd/sloptown town -practice -play -db bakery.sqlite` to keep a journal across visits. Reopen the same save and type `journal` to read earlier turns. A fresh timeline starts with an empty journal.

In a fresh seed-42 practice bakery on hard (`-difficulty hard`, so the workers don't know you yet), wait four turns at the shopfront and open the journal. “Meeting the baker and the porter” begins on the turn they introduce themselves. Entering the bakery for the first time can also start a chapter.

Type `calendar` or choose it with the arrows and Enter to check today's date. The bakery opens on day 1 of spring, year 1. On the older day of 24 turns (`-minute-clock=false`), each 24 turns starts a new day. After seven days the season changes, from spring through summer, autumn and winter. Walking one square, waiting or resting each spends one turn. Checking the date and closing the game spend none.

A new timeline runs on the minute clock: each turn is one minute of town time. The town starts at 7:00 in the morning on day one, and a day holds 1,440 turns. `calendar` or `time` then also gives a rough time of day the way the character would sense it, such as “Day 1 of spring, year 1, early morning.” The save keeps its clock, so a timeline made before the minute clock became the default keeps its 24-turn day when reopened. To make a new timeline with the older day of 24 turns, add `-minute-clock=false`. Most walkthroughs in this README were written for that day, and their turn counts depend on it, so their commands include the flag. The plain bakery has no workers, so it plays the same either way. On this clock the workers switch between the shopfront and the prep area every 15 minutes and check in with each other about every half hour. The baker's workroom round is the last half hour of each two-hour shift. The bakery is open from 7:00 until 18:00. After closing, the baker and the porter sit in the back until it opens the next morning, so nobody checks in overnight. Tiredness builds over about an hour of walking, so the workers take one break in the afternoon. Feelings run on town time too: relief after a tiring walk lasts about an hour, and a heavy answer weighs on someone for about four. [Town clock plan](docs/plans/town-clock.md)

To spend more time in one command, type `wait 30`, `wait for 2 hours` or `wait an hour`. Each minute is still one turn, and everyone else in town carries on. On the minute clock you can also wait for a time of day: `wait until morning`, `noon`, `afternoon`, `evening`, `late evening`, `night` or `early morning`. A long wait stops early when you notice something: someone speaks to you or introduces themselves, a letter or call arrives, a person comes into view, or you can make out voices nearby. In a practice bakery an hour's wait usually ends at the workers' next check-in, about half an hour later.

On the minute clock some actions take longer than a minute. `rest` takes a quarter hour, and `knead` and `water` take five minutes. Each is still one command: the action happens on its first minute, and the minutes after read “You keep resting.” until “You finish resting.” Being spoken to, introduced to or called, or a letter arriving, stops it with “You stop resting.” Choosing the same action again before its time is up carries on with it. The workers rest for a quarter hour too. Kneading teaches your hands only once the dough has had an hour to rise: a second knead straight away still makes a dense loaf and doesn't count as practice. Two kneads an hour apart are enough for a light, springy one, the same two kneads it took on the 24-turn day. The journal keeps one line for the action and counts the minutes after it as time spent waiting.

```sh
go run ./cmd/sloptown town -practice -play -seed 42
```

The first thing your character records on a new day starts a dated chapter. If you walk into the bakery for the first time as spring turns to summer, the heading reads “Day 1 of summer, year 1 · Inside the bakery.” A day with no memories gets no chapter.

In the spoon walkthrough, that arrival heading leads straight to “I opened the crate. I saw the wooden spoon in the crate.” Travel goes into the story when it reveals something, changes how you feel, or gets interrupted. [Phase 7 bakery acceptance](docs/plans/phase-7-results.md)

The offline journal gets what your character saw through a local call to the simulation. If you play with `-db`, SQLite keeps that history on your device. The game ships the English phrases for places, sensations and discoveries in its executable, so opening the journal works without downloading prose. [English phrases](cmd/sloptown/journal.en.json) · [How discoveries are recorded](docs/plans/phase-7.md#checkpoint-14--where-i-first-saw-it)

Type `journal discoveries spoon` to recall when and where you first saw a spoon. After you open the crate, that entry reads “I was in the bakery. I saw the wooden spoon in the crate.” It keeps that first sighting even after you carry the spoon outside. Type `journal discoveries`, or choose it with the arrows and Enter, to list all first sightings by date. Reading takes no turn. [First-sighting lookup](docs/plans/phase-7.md#checkpoint-15--look-up-a-first-sighting)

To remember where you last saw something, type `journal last seen spoon`. If you carried the spoon outside and dropped it, the entry recalls the street. If the spoon disappeared behind a closed lid, the entry keeps the date and place of the last turn you saw it. Choose `journal last seen` with the arrows and Enter to browse the latest sighting of each person or object. [Last-sighting lookup](docs/plans/phase-7.md#checkpoint-16--where-i-last-saw-it)

Type `export journal` or select it with the arrows and Enter to save the chaptered text in the directory where you started the game. The first available name is `slop-town-journal.txt`, followed by `slop-town-journal-2.txt`, `slop-town-journal-3.txt` and so on. This also works during an in-memory visit.

To export directly from an existing save, give the shell a destination filename. Add `-timeline NAME` to select another timeline in that save.

```sh
go run ./cmd/sloptown journal -db bakery.sqlite > my-bakery-visit.txt
```

### Look through the doorway and remember people

In a fresh seed-42 practice town, type `wait`, `east`, `east`, then `look`. From inside the bakery you can see the porter **outside on the street**. The doorway has its own description when someone stands on the threshold. Closing the door cuts off the view.

To try the people book, start another fresh visit with `go run ./cmd/sloptown town -practice -difficulty hard -minute-clock=false -play -seed 42`.

```text
examine porter
examine porter
introduce yourself to porter
journal people porter
wait
contacts
```

The porter comes close enough for you to see a frayed sleeve on the second examination. After the introduction, their entry remembers it. The baker’s greeting on the next turn earns a separate entry. Choose **journal people** with the arrows, type `contacts` for everyone, or use `journal people NAME` to look someone up. Reading costs no turn. [People, places and plans for correspondence](docs/plans/phase-7.md#checkpoint-29--see-across-a-doorway-and-remember-people)

### Write to the porter

Start a fresh practice town with `go run ./cmd/sloptown town -practice -difficulty hard -minute-clock=false -play -seed 42 -db post.sqlite`. Wait twice, introduce yourself to the porter, then type `talk to porter`. Choose **Where can I write to you?** and then **You can write to me at Box 1, Town Post.** In this visit those are choices 7 and 8. Type `cancel` to leave the conversation. You can look up the porter’s box in `journal people porter`.

Walk south twice, then send your own note.

```text
write to porter: Did your shift go well?
```

You can also choose a ready-written note with the arrows and Enter. Posting takes one turn. Each envelope takes three more town turns to arrive. The porter opens it during a break in their routine and can send an acknowledgment if you shared your own address. On this route, wait ten turns after posting, then choose `read letter` to open the reply. You can quit and reopen the same save while the post is on its way. On the minute clock, the default for a new timeline, each envelope takes three hours instead, so a reply comes later in the day. Waiting with `wait 2 hours` is the quick way there, and “A letter arrives for you.” stops the wait. [Delivery and replay checks](docs/plans/phase-7.md#checkpoint-30--send-and-read-a-letter)

### Call the porter

Start a fresh town with `go run ./cmd/sloptown town -practice -difficulty hard -minute-clock=false -play -seed 42 -db calls.sqlite`. There’s a street phone within reach of the starting spot and another phone inside the bakery.

```text
wait
wait
introduce yourself to porter
ask porter for their number
cancel
journal people porter
call 202
south
south
call porter
```

The porter gives you extension **202**. The first call rings out. On the second call you’re down the street, still within reach of the street phone. The porter answers from inside the bakery. Each call takes one turn. Your journal remembers the exchange and keeps your last sighting of the porter in the doorway.

To use only the arrows and Enter, choose **talk to the porter**, then **What number can I reach you on?** and **cancel**. Choose **call the porter** for either call. You can also give someone your own number with `give my number to NAME`. Mailing addresses and telephone numbers are shared separately. [Phone checkpoint and restart checks](docs/plans/phase-7.md#checkpoint-31--place-a-phone-call)

### Play a bakery furnished from its seed

Start a fresh save with

```sh
go run ./cmd/sloptown town -generated -minute-clock=false -play -seed 42 -db furnished.sqlite
```

On this seed, type `open door`, `walk to crate`, `open crate`, then `examine scraper`. The dough scraper has a brass rivet in its handle. Try another seed with a fresh file or a new `-timeline` to change the furnishings and the extra utensil in the crate. Reopening an existing timeline uses its saved layout.

The room and street still have the same footprint. The crate, both phones and the planter get their places at creation, with a clear aisle to each. The original `-practice` walkthroughs keep their reference layouts. [Generation checks](docs/plans/phase-2.md#furnish-a-bakery-at-creation)

### Overhear two tables at once

Start a fresh visit with `go run ./cmd/sloptown town -second-table -minute-clock=false -play -seed 42`. A guest and a clerk sit at a table around the corner, down the street to the southwest. Whenever the baker checks in on the porter, the guest speaks to the clerk during the same turn. What you keep depends on where you stand. Type `south`, wait about fifteen turns, then read `journal`. From that square you can see and hear both conversations, so one passage reads “I heard the baker check in on the porter. They said they felt fine. I heard the guest speak from the other table.” If you only `wait` where you start, the table is in view but out of earshot, so the journal mentions only the check-ins. The workers are around the corner from the table, so they catch only “after closing” and don't know who said it.

To find out what the table said, walk over and ask. From the start, type `south`, wait four times, then `south` and `west` to reach the table. Choose `talk to guest`, then “Have you had a chance to talk with anyone lately?” The guest replies, “I asked the clerk whether we should come back after closing.” The clerk tells the same exchange from their side.

To join the table yourself, type `south`, `south` and `west`, then wait. When the guest speaks, you're part of the exchange instead of overhearing it. Your journal reads “At the table, the guest asked the clerk whether we should come back after closing.”

Within reach of the table, `talk to the table` asks everyone there at once. Whoever has a memory that fits the question answers. If more than one person does, the more outgoing one speaks up. An introverted person who is the only one who knows lets someone else answer, but still tells you if you ask them by name. The outgoing level is hidden and comes from the town's seed. How someone feels moves it: a person weighed down by a heavy answer or embarrassed is a little less ready to speak up, and someone pleased is a little more ready. If nobody at the table knows and everyone there is introverted, nobody answers at all. Try `go run ./cmd/sloptown town -second-table -play -seed 1`, walk `south` twice, then `talk to the table` and ask about sounds: “Nobody at the table answers.” is followed by “Your face feels warm.” Being thanked works the other way. When the clerk says “Thanks for telling me.”, you feel a small glow of pleasure. Each feeling shows on the turn it starts and goes in the journal. Embarrassment fades a step every half hour and pleasure every hour, and the two cancel each other out. Company matters too. People speak more readily when most of those around them are familiar, and less readily with more than one stranger present. The guest and the clerk came together, so they know each other. On seed 12 the table is introverted and goes quiet for a stranger. Walk `north` twice and ask it about sounds, then `introduce yourself to guest` and `introduce yourself to clerk`. Ask again a while later and the clerk answers, “Nothing comes to mind.”

You start in the middle of the scale, neither introverted nor outgoing, and how you feel and who is around moves you along it. Each end offers its own ways to talk, and neither is better. On seed 1, after the silent table, you are introverted for the moment. `talk to the table` then offers “Quietly ask the clerk: …” instead of asking everyone: one person answers just you, nobody answers for them, and there is no silence to sit through. When you feel outgoing, for example after being thanked a few times, the table adds “Draw in the guest: …”. The quietest person there answers for themselves and is pleased to be included.

Right after the table speaks, you can cut in, unless you are feeling introverted. On seed 42, walk `south` twice and `wait` twice. The guest is asking the clerk about coming back after closing, and `talk to the table` adds “Cut in on the guest: …”. Whether it lands is a chance weighed by how ready each of you is to speak. If it lands, the guest stops to let you speak and the table answers. Someone talked over this way is irritated if they're outgoing enough, or embarrassed if introverted. If it doesn't land, the guest talks over you, nobody hears it, and your face feels warm.

You can see how other people feel in their faces while it lasts: “The guest's jaw is set.”, “The clerk is smiling.”, “The clerk's face is flushed.” or “The baker looks preoccupied.” If you were looking when it happened, your journal keeps what you saw, such as “I saw the guest's jaw tighten.” If you weren't, you missed it. Everyone in town follows the same rule. After the cut-in above, `look` shows the guest's set jaw.

It works the other way too. Someone at the table who is irritated, or very outgoing in the moment, sometimes talks over your question: “The guest talks over you, and nobody hears your question.” After the cut-in above, keep asking the table and the irritated guest will soon do it. Being talked over irritates you if you are outgoing enough (“You want to cut in.”) and embarrasses you if you are introverted. The guest and the clerk do it to each other too, but only while irritated. Talking over someone lets off a little steam, so the irritation moves from one to the other and fades rather than building up. Being talked over by someone you know well takes more to irritate you, so most tables settle after a couple of exchanges.

Someone irritated can also complain instead. When the guest or the clerk opens the table's talk while irritated, they say “Someone talked right over me earlier. It's still bothering me.” Complaining eases them, and more if they like the one listening, and they like the listener a little more for hearing it out. It can wear on the listener, though, and irritate them in turn, more likely the more complaining they've heard lately. Right after you hear someone at the table complain, `talk to the table` adds “Hear the guest out: …”. They calm down, thank you and like you more, but now and then it wears on you: “The complaining starts to wear on you.” When you are irritated yourself, the table adds “Complain to the guest: …” for each person there.

Not everything you hear is true. Now and then someone at the table makes up a rumor about the person they're talking to: “The baker told me they saw you sit down.” If you were close enough to hear it, it shows in `journal leads`. Ask the baker about it, and if they didn't see it the guest has lied, and you trust them less. Rumors can name you as well (“The player told me they saw you sit down.”), and if you overhear one you'll trust the teller less. Nobody will ask you about it, but you can tell the person who heard it: talking to them offers “Set the record straight: …”, and they'll trust the teller less. Anyone whose name is used in a lie, whether they overhear it or are asked about it, trusts and likes the teller less, and that includes the people you name in your own lies. Rumors travel, too: someone who can't check one may pass it on (“The guest told me the baker saw you sit down.”), and whoever passed on an untrue one is trusted a little less. You can make one up yourself: talking to anyone offers “Make up: …” lines, and “Pass on: …” for rumors you've heard. The listener will check with the person you named when they next meet, and if it's found out they trust you less. People they distrust make them less ready to speak.

Where someone sits on the scale changes slowly with what they do, and nothing announces it. Speaking up for a group while introverted, such as breaking a table's silence to say nothing comes to mind, moves them toward outgoing. Gardening with nobody else in view moves them toward introverted. On seed 1 the introverted table usually stays quiet, but walk `south` twice, `wait` three times and ask it about sounds, and one of them speaks up: “Nothing comes to mind.”

An outgoing person can also answer for someone else at the table. Type `south` and `south`, then wait 18 times until the porter sits down. Tell the clerk with `talk to clerk` and “I saw the porter sit down.” Then `talk to guest` and ask “What have you heard from other people?” The guest has nothing to say, so the clerk answers first: “You told me you saw the porter sit down.” Speaking up is a chance, not a rule: the clerk usually answers first, but ask again on a later turn and sometimes the guest is left to answer for themselves. The same history always gives the same answers. Either person at the table can open their talk, too. The more outgoing one is more likely to speak first, so over a long wait you may hear the clerk ask the guest about coming back after closing, and each of them retells it from their own side. [Second table checkpoint](docs/plans/phase-7.md#checkpoint-34-results)

### Visit the bakery workroom

Start a fresh save with `go run ./cmd/sloptown town -workroom -minute-clock=false -play -seed 42 -db workroom.sqlite`. Open the bakery door, walk east three times, then type `open workroom door`. On this seed the workroom is two steps south. Inside, try `close workroom door`, `open drawer` and `rest`. You can quit here and reopen the same save. To return to the street, open the workroom door, walk north twice and west three times. The room lies north of the main aisle on seeds with the opposite layout.

### Fill the workroom supply order

**Ask the baker.** Start a fresh seed-42 workroom, type `open bakery door` and `talk to baker`, then choose “Do you need anything for the workroom?” The baker asks for the dough scraper. Later, ask again after the baker collects it. The baker can confirm having it, and can thank you personally if they saw you leave it in the workbench drawer.

In a fresh seed-42 workroom, open the bakery door, then type `walk to workroom door`, `open workroom door`, `walk to drawer` and `examine order`. The slip asks for the dough scraper. Open the drawer, step north, walk to the crate, open it and take the scraper. Type `walk to drawer`, `put scraper in drawer` and `examine order` to check the delivery. Other seeds can ask for a grain scoop or flour sieve.

**Stay for the collection.** In a fresh workroom the baker checks the workbench near the end of each 32-turn shift. After delivering the scraper, close the drawer and wait nearby. The baker can open the drawer and pick up the tool on separate turns, work it along the bench, and put it back before leaving the room. You can also leave before the collection. When you return, the drawer tells you what is there now. To learn who took something you missed, you need a witness.

**Say hello after the pickup.** If the baker saw you put the requested tool in the drawer, introduce yourself to the baker, then choose “Hello.” after they collect it. The baker offers their number if you haven’t exchanged it in that direction yet. Type `journal people baker` to look it up. On seed 42, it’s extension 201 at the bakery phone.

### Export an illustrated journal

Type `export illustrated journal` or choose it with the arrows and Enter. Open `slop-town-journal.html` in a browser. The maps travel with the file, so you can copy it to another device and read it offline. Later exports use the next available filename.

Try exporting once while the crate is closed and again after you open it. The second book shows the top-down grid you saw when you discovered the contents. The open crate is `c`, each visible item adds a `*` on that square, and `?` marks a square you couldn’t see. Closing the lid again preserves that earlier view.

To make the same book from an existing save, choose a new output filename and run

```sh
go run ./cmd/sloptown journal -illustrated -db bakery.sqlite > my-bakery-visit.html
```

The planned graphical client can draw that same grid from straight above or at an isometric angle. [Town display plan](docs/plans/phase-7.md#the-full-town-display)

### Browse actions and walk to a destination

Start `go run ./cmd/sloptown town -practice -play -seed 42`. In an interactive terminal, press **Up** or **Down** to browse actions and **Enter** to choose. Escape restores what you were typing. You can use the arrows and Enter for numbered choices too. Typed commands and piped scripts still work.

Try `walk to the porter` from the starting street. When the crate is visible along a clear route, `walk to the crate` brings you within reach so you can open it. If two objects match, choose one by location. You can still choose a compass direction for an individual step.

Try `west` and then `walk to door` in a fresh seed-42 bakery without workers. The one-step return reads “You reach the bakery door.” Open your journal to see “I reached the bakery door.” You can then type `open it`. [Walking and journal examples](docs/plans/phase-7.md#checkpoint-17--describe-a-walks-arrival-once)

**Time passes one step at a time.** A three-square walk costs three ticks. Choosing `rest` or `wait` costs one tick each. Looking, browsing, cancelling, or asking to approach something already within reach costs none. Residents act after each step. If someone introduces themselves to you on the way, the walk pauses and gives you the turn. You can choose another action or select the destination again to continue.

To see a moving destination interrupt a walk, start a fresh seed-42 practice session. Wait three turns, step west, step north, then enter `walk to the baker`. You take one step before the baker slips out of sight. [Checkpoint results](docs/plans/phase-5.md#checkpoint-4-demo-controls)

### Meet the baker

```sh
go run ./cmd/sloptown town -resident -minute-clock=false -play -seed 42
```

Stay outside and type `wait` three times. On the first turn the baker opens the door from inside. On the second the baker steps into the doorway. On the third you see “You see the baker here.” If you open the door yourself, the baker can cross a turn sooner. Looking around and asking for available actions take no game time.

Keep waiting on the same spot. On turn 9 both workers reach the doorway. On turn 10 the porter sits down there while the baker walks back into the bakery. On turn 12 you can see the baker sitting at the back. The next turn the baker returns to prep. You can also type `rest` to sit for a turn. Your next step brings you back to your feet.

To save this visit, add `-db resident.sqlite` when starting. Use a fresh save or a new `-timeline NAME` alongside an existing bakery. Each timeline remembers the content it started with, so you can omit `-resident` when resuming.

In a new resident timeline, each worker has a seeded preference for where to take a break. To inspect the saved preferences after playing, run the read-only developer commands from the repository root.

```sh
go run ./cmd/sloptown profile -db resident.sqlite -actor town/baker
go run ./cmd/sloptown profile -db resident.sqlite -actor town/porter
```

In a second-table town (`-second-table`), `profile` also shows the person's hidden personality: outgoing, curious, careful, warm and nerves, each out of 10. A focused person stays embarrassed or irritated for longer, and a calm one for less. Each end of every trait does something: a warm person is liked sooner and a prickly one never lies, a careful person grows more from practice and an easygoing one shrugs off conflict, a curious person hears farther and someone set in their ways never spreads an unchecked rumor. `profile` also shows emotional endurance: how much listening, conflict and crowds a person can take before they've had enough of people. Being spoken to spends it, time to recover brings it back (introverts recover alone, outgoing people in company), and wearing out then recovering makes it grow. Your own starts higher on easy and lower on the hardest levels. Everyone also has a mood that moves over days: being pleased lifts it and being embarrassed, irritated or worn out lowers it. In good spirits people speak up more readily; low, they hold back and slights sting longer. You notice your own: “You're in good spirits.” or “You feel low.” It also lists how much that person likes and trusts each other person, out of 10. Both are one-way and hidden from players, and they move separately. Affection grows when someone pleases them, by thanking them, drawing them into the table's talk or hearing out a complaint. Trust grows when someone's word checks out: they describe something the listener saw too, or the witness confirms what they passed on. A made-up rumor that is found out costs two steps, and trust can go below zero into distrust. The person it named likes the teller a step less, too. Both fade when nothing renews them: affection a step every half day on town time, trust and distrust a step a day. The guest and the clerk have no rest preference, so for them `profile` shows only affection and trust, once there is some. `profile` also shows strength, out of 10: nobody can lift anything heavier than their strength, or carry more in all, so a sack of flour in the crate needs a strong back. Yours starts higher on easy and lower on the hardest levels, and kneading or lifting heavy things builds it. Intellect, out of 10, works the same way: a recipe book in the crate needs some to follow (`read book` once you're holding it), reading builds it, and from 6 you can ask people “What's been on your mind lately?” Charm, out of 10, is your way with people: from 6 you can say “I'm sorry if I upset you.” to someone whose irritation shows and ease it, from 7 the people you introduce yourself to like you a step from the start, and friendly words build it. Coordination, out of 10, is how deft your hands are: it makes a discreet take harder to spot, from 7 you set the clattering spoon down without a sound, and fine work such as discreet takes and harvesting builds it. Perception, out of 10, is how sharp your eyes and ears are: it decides how much witnesses notice, from 7 sounds carry a square farther, from 8 you spot someone crouching behind cover close by, and listening and examining build it. All five start higher on easy and lower on the hardest levels. The baker's and porter's work trains theirs too: a day at the prep bench builds the baker's strength and coordination, serving builds their charm, hauling builds the porter's strength, and watching the street their perception. Their work has outcomes, too: each day the baker bakes a batch whose quality depends on their strength, coordination and intellect (ask them “How's the bread today?”), and a porter strong enough to carry it brings in a new sack of flour when the crate runs out. You can also choose the size of town for a new second-table game with `-town village` (7 to 12 residents), `-town town` (13 to 24), `-town large` (150 to 200), `-town city` (250 to 420) or `-town N` (7 to 420): the seed makes the residents beyond the baker, porter, guest and clerk, each with a name, traits and stats of their own and a home to live in. A new town opens with a look at what the seed made: the town, a few things from the years before the story, some of its people and how you feel on arriving. Type `regenerate` to draw another town, or any command to begin in the one shown; from hard up there is no drawing another ([inner life](docs/plans/inner-life.md)). Their homes line the street south of the corner, odd numbers on the west side and even on the east, on a street the seed names, and in a town too big for one street, on side streets that branch off it, each with a name of its own; walk down it and you can knock on their front doors, but each is locked to everyone but whoever lives there. Once a day each of them comes out, walks up to the bakery, stays a while and goes home again, at times the seed picks, so you can meet them; they're written by name, such as “You see Kenji Kowalski to the south.” Some of them work in the town's businesses, such as a bookshop or a greengrocer's, which line the street too (`-businesses N` chooses how many). Go in during opening hours with `go into the bookshop`, and `go out` again. Every such town also has its law: a police station on the street, kept by police constables from the townsfolk, one or two in a village and more in a bigger town. One minds the desk and its phone from 8:00 to 18:00, and any others walk the streets on their shifts. From any phone, `call 999` or `call the police station` rings it ([law and combat](docs/plans/law-and-combat.md)). The seed also makes families: some townsfolk live alone, some are dating, some are married, and some have children, sharing a house and a family name. `census` shows who is married to whom. Knock on someone's front door and they'll let you in if they know you; introduce yourself first. The town changes as days go by: the baker's bread uses up the flour, so the porter brings more, a picked mint sprig wilts away after a day, and each morning a few people may want something; ask “Is there anything I can help you with?” to find out, and bring it within three days. Each day in your `journal` opens with a line from Shakespeare, and the developer tool `go run ./cmd/sloptown chronicle -db PATH` tells everything that happened in town, day by day. `go run ./cmd/sloptown beats -db PATH [-actor ID]` lists the moments one character's story could be about, from what they knew, with how much each mattered ([narration engine](docs/plans/narration-engine.md)). Add `-echo` to `-play` to print each command as it's read, so the output reads as a transcript of the session ([printouts](docs/printouts/README.md)). In a real terminal, play is laid out tidily: what you did first, then what you see grouped by place in bullets, with the places dimmed; `-pretty` turns this on anywhere, such as for a printout. The grid under each look is a map of what you can see, and `key` explains its symbols. `time` gives the clock, such as “4:57 (night)”. Once you've found out that someone lied to you, you can tell them so (“Ruth Ali doesn't remember seeing you at home last evening.”), and what they do depends on who they are. Townsfolk do the same ([depth](docs/plans/depth.md)). Type `story` for your day so far in a few lines, and `book` for your whole story as a book, in chapters after the Shakespeare play your days resemble (`export book` saves a copy, and `go run ./cmd/sloptown book -db PATH` prints a saved game's). Each game also takes one everyday word for waiting, greeting and asking what's new, drawn from the seed: one game says `chill` for wait, `howdy NAME` to introduce yourself and `what's good, NAME?` to ask what someone has seen, another `kick back`, `hi NAME` and `what's up, NAME?`. `help` names this game's words, and the plain commands always work too ([the words](cmd/sloptown/words.en.json)). Going to sleep looks back on the day, and your journal looks back on each day that has ended, in words that follow your mood and nature. `difficulty` names the town, and the developer tool `go run ./cmd/sloptown census -db PATH` lists who lives there. To see what bigger towns cost on your own machine, run the developer tool `go run ./cmd/sloptown measure`. To see whether a town holds together (work, homes, food and shops, day by day), run `go run ./cmd/sloptown balance -town 100 -days 3`. [Procedural towns](docs/plans/procedural-towns.md) Every new second-table town also has a quest: one resident keeps a keepsake, such as a pocket mirror, a compass or an old pocket watch, chosen by the seed, and wants something in return. Ask people “Is there anything I can help you with?”, type `tasks` to list what you've been asked for, and `give ITEM to NAME` to hand it over. Using it (`use compass`, say) then spends a minute showing you your own hidden numbers, as `profile` does.

### Try the endurance walk

Start a fresh seed-42 bakery with both workers.

```sh
go run ./cmd/sloptown town -practice -minute-clock=false -play -seed 42
```

Walk the following route three times, sitting down at the end of each circuit. Notice where you are when your legs start feeling tired.

```text
west
south
east
north
south
north
rest
```

When you sit after a tiring walk, you feel relieved. The feeling lingers for two more turns, or for about an hour on the minute clock. To see how it looks from the outside, start a fresh practice bakery with `-minute-clock=false` and wait at the shopfront. On turn 10 you can see the porter’s shoulders relax, and on turn 12 you can see the same change in the baker. Walk two steps south at the start and you’ll miss the baker’s break.

On the minute clock, the default for a new timeline, the same six-step circuit doesn't tire you. Tiredness builds over about an hour of walking, around 60 steps, instead of five. Walking the bakery for an hour and then sitting down still trains endurance the same way.

To keep the visit, add `-db practice.sqlite` when creating the timeline and use the same path when returning.

### Introduce yourself

In a fresh seed-42 `-practice -difficulty hard -play` session, where the workers don't know you yet, try these commands.

```text
south
actions
introduce yourself to the porter
wait
```

The porter remembers meeting you. On the next turn the porter introduces themselves to the baker at the shopfront. The baker then recognizes the porter. To experience an introduction as the listener, start another fresh session on hard and wait four turns at the shopfront. Your scene tells you who spoke to you and who you recognize.

### Inspect the residents' notebooks

In a new resident bakery, the porter starts on the street. The porter and the baker can each record seeing someone sit down, open a door or crate, or close one. To compare their accounts, start a fresh save and sit down outside, then walk inside and sit down again. The developer command `notebook` reads one character's sightings from the save. Reading costs no game time.

```sh
save_dir=$(mktemp -d)
save="$save_dir/notebooks.sqlite"
go run ./cmd/sloptown town -resident -minute-clock=false -seed 42 -db "$save" rest move east move east rest
go run ./cmd/sloptown notebook -db "$save" -actor town/porter
go run ./cmd/sloptown notebook -db "$save" -actor town/baker
```

Only the porter saw the player sit on the street at tick 1. Both workers saw the player sit in the prep area at tick 4. Each entry gives the sequence number of the event the character witnessed. [Phase 4 checkpoint results](docs/plans/phase-4.md#checkpoint-4-results)

### Save and replay the bakery

Use a fresh temporary directory for the reference walkthrough. Each command runs in a new process.

```sh
save_dir=$(mktemp -d)
save="$save_dir/bakery.sqlite"
go run ./cmd/sloptown town -db "$save" -seed 42 -batch pickup open "bakery door" move east move east open crate take "wooden spoon"
go run ./cmd/sloptown checkpoint -db "$save" -world bakery
go run ./cmd/sloptown town -db "$save" -batch return close crate move west move west close "bakery door" drop "wooden spoon"
go run ./cmd/sloptown town -db "$save"
go run ./cmd/sloptown replay -db "$save" -world bakery -from 10
```

The checkpoint records tick 5 at event sequence 10. Reopening after the return trip shows the spoon on the street. Replay verifies the next ten events and the final state at tick 10. Reuse a batch ID with the same ordered actions to retry after an interruption. Each action commits separately. A new invocation generates a fresh batch ID unless you supply one. Use `-timeline NAME` on all three subcommands for a separate history.

In `-play` mode, resume a saved batch by repeating its commands from the beginning with the same `-db` and `-batch`. When a command originally needed a numbered choice, enter the same number again. The terminal acknowledges each completed action. You can then continue with a new command.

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
