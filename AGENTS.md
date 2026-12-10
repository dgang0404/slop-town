# Working on Slop Town

Before coding, read [where this is going](docs/plans/end-goal.md) and the plan for the step you're working on. The work goes in this order: [law and combat](docs/plans/law-and-combat.md), then dropping old saves (below), then [food and sleep](docs/plans/food-and-sleep.md) from step 8. The [master design](docs/design/Slop_Town_Master_Design_Revised_v7.docx) is the background; look things up in it when a step needs it. The [Go decision](docs/decisions/0001-go-simulation.md) governs the implementation stack.

Keep simulation rules in `internal/simulation`. The simulation is what goes on inside people's heads, and it should be easy to carry into other games. Keep it free of display concerns, make new features work with people and places given from outside as well as seeded ones, and prefer reasoning about places (a street, a shop, within earshot) to exact squares. The simulation owns world state and must run offline. SQLite belongs in `internal/storage`. The terminal composes the two packages. Future UI and AI adapters submit proposals for the simulation to validate. Record accepted AI proposals as events.

Apply the same rules to players and NPCs. Allow missed encounters and independent relationships. Avoid forced plots, friendships and automatic progression feedback. Player-facing views consume only observations available to the character. Hidden mechanics, character statistics and world-wide diagnostics belong in developer tools.

Keep changes small and identify which package owns each behavior. Run `go test ./...` and the README smoke command when changing the fixture or persistence. Record results and blockers in the plan for the current step, and nowhere else. Discuss requirement changes or paid dependencies with the owner first.

Old saves: nothing is released yet, so old saves don't have to keep working. Until law and combat is done, new behaviour still checks the content version, as now. After it, one clean-up step removes the old version checks and the code paths only old saves used. Saves from before the clean-up then stop loading, and the printouts are recorded again. After that, keep version checks only where a change must not alter a save in progress.

For routine gameplay transcript checks, replay and read the base-game printout (`docs/printouts/town-42-base-game.md`). Replay additional scenarios when their specific behavior changes or when investigating a failure. Record which printouts were checked.
