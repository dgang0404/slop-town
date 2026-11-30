# Getting through doorways and fast travel

Status: recorded 30 November 2026 from the owner's description. Nothing here is built yet. It follows the master design's movement rules (sections 7.4, 7.7 and 7.9).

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

## Questions for the owner

1. Is “go into NAME” or “go through NAME” the right wording, or should `enter NAME` work for every entrance?
2. Fast travel spends the walk's time. Should it be faster than walking on easy, for example half the time?
3. Does fast travel need a list of places the player has been, such as a `places` command, or is naming the place enough?
