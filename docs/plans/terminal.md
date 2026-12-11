# The terminal

Status: owner notes, 11 December 2026. Not planned in detail yet; it comes after [food and sleep](food-and-sleep.md). These are display changes, so they belong in `cmd/sloptown`, not the simulation.

## Collapsing repeated lines

A walk through a crowd prints a line for each person noticed: “You notice Zara Bianchi to the south, a familiar face (the curator at the museum).”, then the next. Lines like these should fold into one node the player can open, such as a count of the people noticed, with the full list inside.

## Choosing with the arrow keys

“What can I do here?” and the conversation menus list numbered options, and today the player types a number or copies a command. The player should also be able to move through the options with the arrow keys and press Enter. Typing should still work as it does now.
