# Getting through doorways and fast travel

Status: recorded 30 November 2026 from the owner's description. The one-command walk through a doorway is built, and `go home` is now a walk; see “Results”. Fast travel and `places` are not built yet. It follows the master design's movement rules (sections 7.4, 7.7 and 7.9).

## What the master design already says

- **Movement is walking.** “Movement is resolved through the grid, not by teleporting between rooms.” A named destination is walked one step at a time by pathfinding, and each step costs time (7.7).
- **Fast travel takes time.** “Fast travel advances simulation time and can be interrupted by en-route events” (7.4).
- **Interruptions.** A multi-step action is an intention that can be interrupted. The system pauses at a safe point, presents the event, and lets the player respond, continue or change plans (7.9).

## Through a doorway in one command

Today a doorway takes at least three commands: walk up to it, open it, then go through. The owner wants one.

- **One command.** From anywhere a character can see an entrance or exit, such as a door, a gap in a wall, a cave mouth or stairs, one command walks them up to it, opens it if it is closed, and takes them through to the other side. For example, “go into the bakery” from across the street, or “go through to the bedroom”.
- **Step by step.** It is still walking: each step takes its time, residents carry on, and the usual sight and sound rules apply on the way.
- **Interruptions.** If something happens on the way, such as someone speaking to the character or a door turning out to be locked, the trip pauses and the player gets choices to resolve it.
  - If the choice fits the trip, such as answering someone briefly or waiting a moment, the trip carries on afterwards.
  - If the choice goes somewhere else, such as following the person who spoke or turning back, the trip is dropped.
- **Same rules for everyone.** A resident going through a doorway uses the same steps and can be interrupted the same way.

`enter the bakery` already takes the last two steps in one command once the door is open. `go home` currently moves the player straight inside, which the master design rules out; it should become a walk to the home's entrance followed by going in, by the same rules.

## Fast travel

- **Where to.** A player can fast travel to the front of any entrance they have been through before, from anywhere in town, even from across it.
- **Players only.** Residents walk their own routes and don't fast travel.
- **Which levels.** Fast travel is for easy and medium only. Hard, super hard and the duper levels have none.
- **Still a walk.** Following the master design, fast travel spends the time the walk would take and can be interrupted on the way, by the rules above. It saves the player typing each step, not the town's time.

## Owner decisions (30 November 2026)

1. **Wording.** “go into NOUN”, such as “go into the bakery”.
2. **Faster on easy.** Fast travel on easy takes half the walk's time. On medium it takes the full time.
3. **`places`.** A `places` command lists the entrances the player has been through, to choose a fast-travel destination from.

## Results

### Through a doorway in one command (30 November 2026)

`go into the bakery`, `go into the workroom` and `go out to the street` each take one command (`ActionGoInto` in `internal/simulation/travel.go`). Each turn takes one step of the shortest route on the grid: open a shut door in the way, or move a square. The trip ends on the first square properly inside the place, past its doorway.
- **Like walking.** Every step is an ordinary move that takes its time and tires the walker. Residents carry on, and what the walker sees and hears changes as usual.
- **Pauses.** If someone speaks to the walker or introduces themselves, the trip stops with “You pause your walk.” The player chooses what to do. Typing the trip again picks it up from where it stopped; doing anything else leaves it.
- **Going home.** `go home` now walks the same way to the home's entrance, opening doors on the way, then goes in. The baker's basement is under the bakery, so from the street the walk goes through the bakery door. The refusals “Go out to the street first.” and “The basement is under the bakery. Go inside first.” are gone. `go into my home` and similar wordings mean the same.
- **Menus.** “What can I do here?” offers “go into the bakery” or “go out to the street” wherever they would work, including in the plain fixture bakery. `enter the bakery` still works as before.

Results:
- **Simulation.** In a seed-42 practice town, `go into the bakery` from the street took three turns: “You open the door.”, “You walk toward the bakery.”, “You go into the bakery.” A second trip was refused as already there. `go out to the street` took two turns and ended with “You step out onto the street.”, and the save restored. A trip into the crate was refused. Someone speaking to the walker, or introducing themselves, paused the trip, and a quiet turn let it go on. On super hard, `go home` from the street opened the bakery door and walked in before going down to the basement. [Simulation checks](../../internal/simulation/travel_test.go) · [Home checks](../../internal/simulation/home_test.go)
- **Terminal.** “go into the bakery” and “go out to the street” each ran as one command, and the menus offered them. On super hard `go home` walked through the bakery and ended with “You go down to the basement.” The parser maps “walk into the bakery”, “go into the shop” and “go into my apartment” to the right trips. [Terminal tests](../../cmd/sloptown/play_test.go) · [Home test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1010 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

