# Working on Slop Town

Read the [master design](docs/design/Slop_Town_Master_Design_Revised_v7.docx) and [current Phase 5 plan](docs/plans/phase-5.md) before coding. The [Go decision](docs/decisions/0001-go-simulation.md) governs the implementation stack. Phase 5 covers hidden progression, emotion and directional relationships.

Keep simulation rules in `internal/simulation`. [Where this is going](docs/plans/end-goal.md) explains why: the simulation is what goes on inside people's heads, and it should be easy to carry into other games. Keep it free of display concerns, make new features work with people and places given from outside as well as seeded ones, and prefer reasoning about places (a street, a shop, within earshot) to exact squares. The simulation owns world state and must run offline. SQLite belongs in `internal/storage`. The terminal composes the two packages. Future UI and AI adapters submit proposals for the simulation to validate. Record accepted AI proposals as events.

Apply the same rules to players and NPCs. Allow missed encounters and independent relationships. Avoid forced plots, friendships and automatic progression feedback. Player-facing views consume only observations available to the character. Hidden mechanics, character statistics and world-wide diagnostics belong in developer tools.

Keep changes small and identify which package owns each behavior. Run `go test ./...` and the README smoke command when changing the fixture or persistence. Record checkpoint results and blockers in the phase plan. Discuss requirement changes or paid dependencies with the owner first.

For routine gameplay transcript checks, replay and read the base-game printout (`docs/printouts/town-42-base-game.md`). Replay additional scenarios when their specific behavior changes or when investigating a failure. Record which printouts were checked.
